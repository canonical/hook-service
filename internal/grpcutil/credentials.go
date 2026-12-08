// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package grpcutil

import (
	"context"
	"errors"
	"sync"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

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
	capture := &tokenCapture{}
	return context.WithValue(ctx, tokenCaptureKey{}, capture), capture
}

// Credentials implements credentials.PerRPCCredentials using a TokenProvider.
type Credentials struct {
	provider   TokenProvider
	tlsEnabled bool
}

var _ credentials.PerRPCCredentials = (*Credentials)(nil)

// NewCredentials constructs gRPC PerRPCCredentials backed by provider.
func NewCredentials(provider TokenProvider, tlsEnabled bool) *Credentials {
	return &Credentials{
		provider:   provider,
		tlsEnabled: tlsEnabled,
	}
}

// GetRequestMetadata obtains a bearer token and attaches it to gRPC metadata.
func (c *Credentials) GetRequestMetadata(ctx context.Context, _ ...string) (map[string]string, error) {
	capture, _ := ctx.Value(tokenCaptureKey{}).(*tokenCapture)
	clearCapture := func() {
		if capture != nil {
			capture.set("")
		}
	}

	if c.provider == nil {
		clearCapture()
		return nil, status.Error(codes.Unavailable, "token provider is nil")
	}

	tok, err := c.provider.Token(ctx)
	if err != nil {
		clearCapture()
		if ctx.Err() != nil {
			return nil, status.FromContextError(ctx.Err()).Err()
		}
		return nil, mapTokenError(err)
	}

	if capture != nil {
		capture.set(tok)
	}

	return map[string]string{
		"authorization": "Bearer " + tok,
	}, nil
}

// RequireTransportSecurity reports whether transport security (TLS) is required.
func (c *Credentials) RequireTransportSecurity() bool {
	return c.tlsEnabled
}

// redactedError wraps an error with a gRPC status code while preserving
// both gRPC status extraction (GRPCStatus) and Go error unwrapping (Unwrap).
type redactedError struct {
	code codes.Code
	msg  string
	err  error
}

// Error returns the gRPC status error message.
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

// mapTokenError converts token acquisition errors into gRPC status errors while
// preserving the underlying error chain for Unwrap(). Errors that do not implement
// credentialsRejectedError use a generic fallback message so raw upstream bodies
// cannot leak through gRPC status errors.
func mapTokenError(err error) error {
	code := codes.Unavailable
	msg := "token acquisition failed"

	var rejectedErr credentialsRejectedError
	if errors.As(err, &rejectedErr) {
		if rejectedErr.CredentialsRejected() {
			code = codes.Unauthenticated
		}
		msg = err.Error()
	}

	return &redactedError{
		code: code,
		msg:  msg,
		err:  err,
	}
}
