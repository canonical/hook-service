// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package oauth

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
	"golang.org/x/sync/singleflight"

	"github.com/canonical/hook-service/internal/logging"
	"github.com/canonical/hook-service/internal/monitoring"
	"github.com/canonical/hook-service/internal/tlsutil"
	"github.com/canonical/hook-service/internal/tracing"
)

// DefaultTokenHTTPTimeout is the HTTP timeout applied to OAuth2 token endpoint requests.
const DefaultTokenHTTPTimeout = 5 * time.Second

// DefaultInvalidateCooldown is the minimum age of a cached token before
// InvalidateIfMatch evicts it on an Unauthenticated response.
const DefaultInvalidateCooldown = 30 * time.Second

// TokenSourceConfig configures an OAuth2 client-credentials token source.
type TokenSourceConfig struct {
	TokenURL           string
	ClientID           string
	ClientSecret       string
	Scopes             []string
	TokenCAFile        string
	HTTPTimeout        time.Duration
	InvalidateCooldown time.Duration
}

type tokenSourceConfigDisplay TokenSourceConfig

// String returns a string representation of TokenSourceConfig with ClientSecret redacted.
func (c TokenSourceConfig) String() string {
	disp := tokenSourceConfigDisplay(c)
	if disp.ClientSecret != "" {
		disp.ClientSecret = "******"
	}
	return fmt.Sprintf("%+v", disp)
}

// GoString returns a Go-syntax representation of TokenSourceConfig with ClientSecret redacted.
func (c TokenSourceConfig) GoString() string {
	disp := tokenSourceConfigDisplay(c)
	if disp.ClientSecret != "" {
		disp.ClientSecret = "******"
	}
	return strings.Replace(fmt.Sprintf("%#v", disp), "tokenSourceConfigDisplay", "TokenSourceConfig", 1)
}

// TokenError represents a sanitized OAuth2 token acquisition failure.
// It redacts client secrets and raw HTTP response bodies from Error() while
// preserving Unwrap() for callers inspecting underlying causes.
type TokenError struct {
	StatusCode int
	ErrorCode  string
	Msg        string
	Err        error
}

// Error returns the sanitized error message.
func (e *TokenError) Error() string {
	return e.Msg
}

// Unwrap returns the underlying error so errors.Is and errors.As continue to work.
func (e *TokenError) Unwrap() error {
	return e.Err
}

// CredentialsRejected reports whether the token endpoint rejected the client credentials.
func (e *TokenError) CredentialsRejected() bool {
	return e.StatusCode == http.StatusBadRequest || e.StatusCode == http.StatusUnauthorized
}

// TokenSource caches and refreshes OAuth2 client-credentials access tokens with
// single-flight fetch coalescing and compare-and-invalidate support.
type TokenSource struct {
	lifecycleCtx context.Context
	oauthCfg     clientcredentials.Config
	httpClient   *http.Client
	clientSecret string
	tokenURL     string
	clientID     string

	mu                   sync.RWMutex
	cached               *oauth2.Token
	fetchedAt            time.Time
	lastInvalidatedAt    time.Time
	lastInvalidatedToken string
	invalidateCooldown   time.Duration
	sfg                  singleflight.Group

	now     func() time.Time
	fetcher func(ctx context.Context) (*oauth2.Token, error)

	tracer  tracing.TracingInterface
	monitor monitoring.MonitorInterface
	logger  logging.LoggerInterface
}

// NewTokenSource constructs a TokenSource bound to lifecycleCtx.
// When TokenCAFile is non-empty and TokenURL uses https://, a dedicated x509.CertPool
// with TLS 1.2 minimum is loaded for the OAuth2 HTTP client.
func NewTokenSource(
	lifecycleCtx context.Context,
	cfg *TokenSourceConfig,
	tracer tracing.TracingInterface,
	monitor monitoring.MonitorInterface,
	logger logging.LoggerInterface,
) (*TokenSource, error) {
	if cfg == nil {
		return nil, errors.New("invalid oauth token source config: nil")
	}
	if tracer == nil {
		tracer = tracing.NewNoopTracer()
	}
	if logger == nil {
		logger = logging.NewNoopLogger()
	}
	if monitor == nil {
		monitor = monitoring.NewNoopMonitor("oauth", logger)
	}

	timeout := cfg.HTTPTimeout
	if timeout <= 0 {
		timeout = DefaultTokenHTTPTimeout
	}

	invalidateCooldown := cfg.InvalidateCooldown
	if invalidateCooldown <= 0 {
		invalidateCooldown = DefaultInvalidateCooldown
	}

	httpClient := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	if caFile := strings.TrimSpace(cfg.TokenCAFile); caFile != "" {
		if parsed, err := url.Parse(strings.TrimSpace(cfg.TokenURL)); err == nil && strings.EqualFold(parsed.Scheme, "https") {
			pool, err := tlsutil.LoadCertPool(caFile, "oauth token")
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

	oauthCfg := clientcredentials.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		TokenURL:     cfg.TokenURL,
		Scopes:       cfg.Scopes,
		AuthStyle:    oauth2.AuthStyleInHeader,
	}

	return &TokenSource{
		lifecycleCtx:       lifecycleCtx,
		oauthCfg:           oauthCfg,
		httpClient:         httpClient,
		clientSecret:       cfg.ClientSecret,
		tokenURL:           cfg.TokenURL,
		clientID:           cfg.ClientID,
		invalidateCooldown: invalidateCooldown,
		now:                time.Now,
		fetcher: func(ctx context.Context) (*oauth2.Token, error) {
			fetchCtx := context.WithValue(ctx, oauth2.HTTPClient, httpClient)
			return oauthCfg.Token(fetchCtx)
		},
		tracer:  tracer,
		monitor: monitor,
		logger:  logger,
	}, nil
}

// Token returns a valid cached access token or fetches a new one, coalescing concurrent
// fetches onto a single in-flight request while honoring per-RPC context deadlines.
func (ts *TokenSource) Token(ctx context.Context) (string, error) {
	ts.mu.RLock()
	cached := ts.cached
	ts.mu.RUnlock()
	if cached != nil && cached.Valid() {
		return cached.AccessToken, nil
	}

	ch := ts.sfg.DoChan("fetch", func() (result any, err error) {
		ts.mu.RLock()
		cached := ts.cached
		ts.mu.RUnlock()
		if cached != nil && cached.Valid() {
			return cached.AccessToken, nil
		}

		fetchCtx, span := ts.tracer.Start(ts.lifecycleCtx, "oauth.fetch_token")
		defer span.End()
		defer func() {
			if r := recover(); r != nil {
				result = nil
				panicErr := &TokenError{
					Msg: fmt.Sprintf("panic during oauth2 token fetch: %v", r),
				}
				err = panicErr
				span.RecordError(panicErr)
				span.SetStatus(codes.Error, panicErr.Error())
				ts.logger.Errorf("panic during oauth2 token fetch: %v", r)
			}
		}()

		span.SetAttributes(
			attribute.String("oauth.client_id", ts.clientID),
			attribute.String("oauth.token_url", ts.tokenURL),
		)

		tok, fetchErr := ts.fetcher(fetchCtx)
		if fetchErr != nil {
			sanitized := sanitizeTokenError(fetchErr, ts.clientSecret)
			span.RecordError(sanitized)
			span.SetStatus(codes.Error, "failed to fetch oauth2 token")
			ts.logger.Errorf("failed to acquire oauth2 token: %v", sanitized)
			return nil, sanitized
		}
		if tok == nil || tok.AccessToken == "" {
			emptyErr := &TokenError{Msg: "received empty oauth2 access token from provider"}
			span.RecordError(emptyErr)
			span.SetStatus(codes.Error, emptyErr.Error())
			ts.logger.Errorf("received empty oauth2 access token from provider")
			return nil, emptyErr
		}

		span.SetStatus(codes.Ok, "token acquired successfully")
		ts.logger.Debugf("successfully acquired oauth2 token")

		ts.mu.Lock()
		ts.cached = tok
		ts.fetchedAt = ts.now()
		ts.lastInvalidatedToken = ""
		ts.mu.Unlock()

		return tok.AccessToken, nil
	})

	select {
	case res := <-ch:
		if res.Err != nil {
			return "", res.Err
		}
		return res.Val.(string), nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Invalidate clears the cached access token unconditionally so the next Token call fetches a fresh one.
func (ts *TokenSource) Invalidate() {
	ts.mu.Lock()
	ts.cached = nil
	ts.fetchedAt = time.Time{}
	ts.lastInvalidatedAt = ts.now()
	ts.lastInvalidatedToken = ""
	ts.mu.Unlock()
}

// InvalidateIfMatch clears the cached access token if it still matches usedToken and
// is older than the configured invalidation cooldown. It returns true when the caller
// should retry (because the matching token was evicted, because another worker just
// evicted the same token and a refresh is in flight, or because another worker already
// refreshed the cache with a newer token), and false when eviction was suppressed by
// the cooldown or no matching token was cached/recently evicted.
func (ts *TokenSource) InvalidateIfMatch(usedToken string) bool {
	if usedToken == "" {
		return false
	}

	ts.mu.Lock()
	defer ts.mu.Unlock()

	now := ts.now()
	if ts.cached == nil {
		return ts.lastInvalidatedToken == usedToken
	}

	if ts.cached.AccessToken != usedToken {
		// Another worker already refreshed the token; caller may retry with the newer cached token.
		return true
	}

	if !ts.fetchedAt.IsZero() && now.Sub(ts.fetchedAt) < ts.invalidateCooldown {
		return false
	}
	if !ts.lastInvalidatedAt.IsZero() && now.Sub(ts.lastInvalidatedAt) < ts.invalidateCooldown {
		return false
	}

	ts.lastInvalidatedToken = ts.cached.AccessToken
	ts.cached = nil
	ts.fetchedAt = time.Time{}
	ts.lastInvalidatedAt = now
	return true
}

// sanitizeTokenError wraps err in a TokenError that redacts clientSecret and raw HTTP response bodies
// while preserving Unwrap() for underlying error inspection.
func sanitizeTokenError(err error, secret string) error {
	if err == nil {
		return nil
	}

	var retrieveErr *oauth2.RetrieveError
	if errors.As(err, &retrieveErr) {
		statusCode := 0
		if retrieveErr.Response != nil {
			statusCode = retrieveErr.Response.StatusCode
		}
		msg := fmt.Sprintf("oauth2 token request failed with status %d", statusCode)
		errCode := sanitizeSecret(retrieveErr.ErrorCode, secret)
		if errCode != "" {
			msg = fmt.Sprintf("%s (%s)", msg, errCode)
		}
		return &TokenError{
			StatusCode: statusCode,
			ErrorCode:  errCode,
			Msg:        msg,
			Err:        err,
		}
	}

	return &TokenError{
		Msg: fmt.Sprintf("failed to acquire oauth2 token: %s", sanitizeSecret(err.Error(), secret)),
		Err: err,
	}
}

// sanitizeSecret removes occurrences of secret from s.
func sanitizeSecret(s, secret string) string {
	if secret == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "[redacted]")
}
