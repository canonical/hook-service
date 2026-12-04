// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package grpcutil

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

// DefaultTokenHTTPTimeout is the HTTP timeout applied to OAuth2 token endpoint requests.
const DefaultTokenHTTPTimeout = 5 * time.Second

// TokenSourceConfig configures an OAuth2 client-credentials token source.
type TokenSourceConfig struct {
	TokenURL     string
	ClientID     string
	ClientSecret string
	Scopes       []string
	TokenCAFile  string
	HTTPTimeout  time.Duration
}

type tokenSourceConfigDisplay TokenSourceConfig

// String returns a string representation of TokenSourceConfig with ClientSecret redacted.
func (c *TokenSourceConfig) String() string {
	if c == nil {
		return "<nil>"
	}
	disp := tokenSourceConfigDisplay(*c)
	if disp.ClientSecret != "" {
		disp.ClientSecret = "******"
	}
	return fmt.Sprintf("&%+v", disp)
}

// GoString returns a Go-syntax representation of TokenSourceConfig with ClientSecret redacted.
func (c *TokenSourceConfig) GoString() string {
	if c == nil {
		return "(*grpcutil.TokenSourceConfig)(nil)"
	}
	disp := tokenSourceConfigDisplay(*c)
	if disp.ClientSecret != "" {
		disp.ClientSecret = "******"
	}
	return strings.Replace(fmt.Sprintf("&%#v", disp), "tokenSourceConfigDisplay", "TokenSourceConfig", 1)
}

type tokenCaptureKey struct{}

type tokenCapture struct {
	mu    sync.Mutex
	token string
}

func (c *tokenCapture) set(tok string) {
	c.mu.Lock()
	c.token = tok
	c.mu.Unlock()
}

func (c *tokenCapture) get() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.token
}

func withTokenCapture(ctx context.Context) (context.Context, *tokenCapture) {
	cap := &tokenCapture{}
	return context.WithValue(ctx, tokenCaptureKey{}, cap), cap
}

type tokenFetchCall struct {
	done chan struct{}
	tok  *oauth2.Token
	err  error
}

// TokenSource caches and refreshes OAuth2 client-credentials access tokens with
// single-flight fetch coalescing and compare-and-invalidate support.
type TokenSource struct {
	lifecycleCtx context.Context
	oauthCfg     clientcredentials.Config
	httpClient   *http.Client
	clientSecret string

	mu       sync.Mutex
	cached   *oauth2.Token
	inflight *tokenFetchCall
}

// NewTokenSource constructs a TokenSource bound to lifecycleCtx.
// When TokenCAFile is non-empty and TokenURL uses https://, a dedicated x509.CertPool
// with TLS 1.2 minimum is loaded for the OAuth2 HTTP client.
func NewTokenSource(lifecycleCtx context.Context, cfg *TokenSourceConfig) (*TokenSource, error) {
	if cfg == nil {
		return nil, errors.New("invalid token source config: nil")
	}

	timeout := cfg.HTTPTimeout
	if timeout <= 0 {
		timeout = DefaultTokenHTTPTimeout
	}

	httpClient := &http.Client{Timeout: timeout}
	if caFile := strings.TrimSpace(cfg.TokenCAFile); caFile != "" {
		if parsed, err := url.Parse(strings.TrimSpace(cfg.TokenURL)); err == nil && strings.EqualFold(parsed.Scheme, "https") {
			pool, err := loadCertPool(caFile, "oauth token")
			if err != nil {
				return nil, err
			}
			var transport *http.Transport
			if base, ok := http.DefaultTransport.(*http.Transport); ok && base != nil {
				transport = base.Clone()
			} else {
				transport = &http.Transport{}
			}
			transport.TLSClientConfig = &tls.Config{
				RootCAs:    pool,
				MinVersion: tls.VersionTLS12,
			}
			httpClient.Transport = transport
		}
	}

	return &TokenSource{
		lifecycleCtx: lifecycleCtx,
		oauthCfg: clientcredentials.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			TokenURL:     cfg.TokenURL,
			Scopes:       cfg.Scopes,
			AuthStyle:    oauth2.AuthStyleInHeader,
		},
		httpClient:   httpClient,
		clientSecret: cfg.ClientSecret,
	}, nil
}

// Token returns a valid cached access token or fetches a new one, coalescing concurrent
// fetches onto a single in-flight request while honoring per-RPC context deadlines.
func (ts *TokenSource) Token(ctx context.Context) (*oauth2.Token, error) {
	ts.mu.Lock()
	if ts.cached != nil && ts.cached.Valid() {
		tok := ts.cached
		ts.mu.Unlock()
		return tok, nil
	}

	call := ts.inflight
	if call == nil {
		call = &tokenFetchCall{done: make(chan struct{})}
		ts.inflight = call
		go ts.runFetch(call)
	}
	ts.mu.Unlock()

	select {
	case <-call.done:
		return call.tok, call.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// runFetch executes a single token request under lifecycleCtx and publishes the result to
// all coalesced waiters.
func (ts *TokenSource) runFetch(call *tokenFetchCall) {
	fetchCtx := context.WithValue(ts.lifecycleCtx, oauth2.HTTPClient, ts.httpClient)
	tok, err := ts.oauthCfg.Token(fetchCtx)

	ts.mu.Lock()
	if err == nil {
		ts.cached = tok
	}
	if ts.inflight == call {
		ts.inflight = nil
	}
	call.tok = tok
	call.err = err
	close(call.done)
	ts.mu.Unlock()
}

// Invalidate clears the cached access token unconditionally so the next Token call fetches a fresh one.
func (ts *TokenSource) Invalidate() {
	ts.mu.Lock()
	ts.cached = nil
	ts.mu.Unlock()
}

// InvalidateIfMatch clears the cached access token only if it still matches usedToken,
// preventing a stale worker failure from evicting a fresh token fetched by another worker.
func (ts *TokenSource) InvalidateIfMatch(usedToken string) {
	ts.mu.Lock()
	if ts.cached != nil && (usedToken == "" || ts.cached.AccessToken == usedToken) {
		ts.cached = nil
	}
	ts.mu.Unlock()
}

// Credentials implements credentials.PerRPCCredentials using a TokenSource.
type Credentials struct {
	tokenSource  *TokenSource
	tlsEnabled   bool
	clientSecret string
}

var _ credentials.PerRPCCredentials = (*Credentials)(nil)

// NewCredentials constructs gRPC PerRPCCredentials backed by tokenSource.
func NewCredentials(tokenSource *TokenSource, tlsEnabled bool) *Credentials {
	secret := ""
	if tokenSource != nil {
		secret = tokenSource.clientSecret
	}
	return &Credentials{
		tokenSource:  tokenSource,
		tlsEnabled:   tlsEnabled,
		clientSecret: secret,
	}
}

// GetRequestMetadata obtains an OAuth2 bearer token and attaches it to gRPC metadata.
func (c *Credentials) GetRequestMetadata(ctx context.Context, _ ...string) (map[string]string, error) {
	tok, err := c.tokenSource.Token(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return nil, status.FromContextError(ctx.Err()).Err()
		}
		return nil, mapTokenError(err, c.clientSecret)
	}

	if cap, ok := ctx.Value(tokenCaptureKey{}).(*tokenCapture); ok && cap != nil {
		cap.set(tok.AccessToken)
	}

	return map[string]string{
		"authorization": "Bearer " + tok.AccessToken,
	}, nil
}

// RequireTransportSecurity reports whether transport security (TLS) is required.
func (c *Credentials) RequireTransportSecurity() bool {
	return c.tlsEnabled
}

// redactedError wraps an error with a sanitized gRPC status message while preserving
// both gRPC status extraction (GRPCStatus) and Go error unwrapping (Unwrap).
type redactedError struct {
	code codes.Code
	msg  string
	err  error
}

// Error returns the sanitized error message.
func (e *redactedError) Error() string {
	return status.New(e.code, e.msg).Err().Error()
}

// Unwrap returns the underlying error so errors.Is and errors.As continue to work.
func (e *redactedError) Unwrap() error {
	return e.err
}

// GRPCStatus returns the gRPC status carrying the mapped code and sanitized message.
func (e *redactedError) GRPCStatus() *status.Status {
	return status.New(e.code, e.msg)
}

// mapTokenError converts OAuth2 token acquisition errors into gRPC status errors
// without leaking client secrets or raw response bodies containing tokens.
func mapTokenError(err error, secret string) error {
	var retrieveErr *oauth2.RetrieveError
	if errors.As(err, &retrieveErr) {
		code := codes.Unavailable
		if retrieveErr.Response != nil &&
			(retrieveErr.Response.StatusCode == http.StatusBadRequest ||
				retrieveErr.Response.StatusCode == http.StatusUnauthorized) {
			code = codes.Unauthenticated
		}
		statusCode := 0
		if retrieveErr.Response != nil {
			statusCode = retrieveErr.Response.StatusCode
		}
		msg := fmt.Sprintf("oauth2 token request failed with status %d", statusCode)
		if retrieveErr.ErrorCode != "" {
			msg = fmt.Sprintf("%s (%s)", msg, sanitizeSecret(retrieveErr.ErrorCode, secret))
		}
		return &redactedError{
			code: code,
			msg:  msg,
			err:  err,
		}
	}

	return &redactedError{
		code: codes.Unavailable,
		msg:  fmt.Sprintf("failed to acquire oauth2 token: %s", sanitizeSecret(err.Error(), secret)),
		err:  err,
	}
}

// sanitizeSecret removes occurrences of secret from s.
func sanitizeSecret(s, secret string) string {
	if secret == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "[redacted]")
}

// loadCertPool reads PEM certificates from caFile into a dedicated x509.CertPool.
func loadCertPool(caFile, label string) (*x509.CertPool, error) {
	pemData, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s ca certificate file %q: %w", label, caFile, err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pemData) {
		return nil, fmt.Errorf("failed to parse %s ca certificates from %q: no valid PEM certificates found", label, caFile)
	}
	return pool, nil
}
