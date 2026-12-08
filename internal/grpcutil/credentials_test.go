// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package grpcutil

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/canonical/hook-service/internal/oauth"
)

type stubRejectedError struct {
	rejected bool
	msg      string
}

func (e *stubRejectedError) Error() string {
	return e.msg
}

func (e *stubRejectedError) CredentialsRejected() bool {
	return e.rejected
}

func TestCredentialsErrorMappingAndRedaction(t *testing.T) {
	const secret = "super-secret-value-999"

	t.Run("401 maps to Unauthenticated without leaking secret or body", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"bad secret ` + secret + `"}`))
		}))
		defer srv.Close()

		ts, err := oauth.NewTokenSource(t.Context(), &oauth.TokenSourceConfig{
			TokenURL:     srv.URL,
			ClientID:     "cid",
			ClientSecret: secret,
		}, nil, nil, nil)
		if err != nil {
			t.Fatalf("oauth.NewTokenSource() error = %v", err)
		}

		creds := NewCredentials(ts, false)
		if creds.RequireTransportSecurity() {
			t.Error("expected RequireTransportSecurity() == false")
		}

		_, err = creds.GetRequestMetadata(t.Context())
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if status.Code(err) != codes.Unauthenticated {
			t.Errorf("status.Code(err) = %v, want Unauthenticated", status.Code(err))
		}
		if strings.Contains(err.Error(), secret) {
			t.Errorf("error leaked secret: %s", err.Error())
		}
	})

	t.Run("500 maps to Unavailable", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "internal failure", http.StatusInternalServerError)
		}))
		defer srv.Close()

		ts, err := oauth.NewTokenSource(t.Context(), &oauth.TokenSourceConfig{
			TokenURL:     srv.URL,
			ClientID:     "cid",
			ClientSecret: secret,
		}, nil, nil, nil)
		if err != nil {
			t.Fatalf("oauth.NewTokenSource() error = %v", err)
		}

		creds := NewCredentials(ts, true)
		if !creds.RequireTransportSecurity() {
			t.Error("expected RequireTransportSecurity() == true")
		}

		_, err = creds.GetRequestMetadata(t.Context())
		if status.Code(err) != codes.Unavailable {
			t.Errorf("status.Code(err) = %v, want Unavailable", status.Code(err))
		}
	})

	t.Run("redactedError preserves Unwrap for errors.Is", func(t *testing.T) {
		err := mapTokenError(context.DeadlineExceeded)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("expected errors.Is(err, context.DeadlineExceeded) == true, got false (%v)", err)
		}
		if status.Code(err) != codes.Unavailable {
			t.Errorf("status.Code(err) = %v, want Unavailable", status.Code(err))
		}
	})

	t.Run("nil provider returns Unavailable", func(t *testing.T) {
		creds := NewCredentials(nil, false)
		_, err := creds.GetRequestMetadata(t.Context())
		if status.Code(err) != codes.Unavailable {
			t.Errorf("status.Code(err) = %v, want Unavailable", status.Code(err))
		}
	})

	t.Run("credentialsRejectedError interface controls status code mapping", func(t *testing.T) {
		tests := []struct {
			name     string
			err      error
			wantCode codes.Code
			wantMsg  string
		}{
			{
				name:     "rejected true maps to Unauthenticated",
				err:      &stubRejectedError{rejected: true, msg: "invalid client"},
				wantCode: codes.Unauthenticated,
				wantMsg:  "invalid client",
			},
			{
				name:     "wrapped rejected true maps to Unauthenticated",
				err:      fmt.Errorf("token fetch failed: %w", &stubRejectedError{rejected: true, msg: "bad credentials"}),
				wantCode: codes.Unauthenticated,
				wantMsg:  "token fetch failed: bad credentials",
			},
			{
				name:     "rejected false maps to Unavailable",
				err:      &stubRejectedError{rejected: false, msg: "upstream error"},
				wantCode: codes.Unavailable,
				wantMsg:  "upstream error",
			},
			{
				name:     "unsanitized error without interface uses generic message",
				err:      errors.New("raw response body with " + secret),
				wantCode: codes.Unavailable,
				wantMsg:  "token acquisition failed",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got := mapTokenError(tt.err)
				if status.Code(got) != tt.wantCode {
					t.Errorf("status.Code(got) = %v, want %v", status.Code(got), tt.wantCode)
				}
				if !strings.Contains(got.Error(), tt.wantMsg) {
					t.Errorf("error = %q, want containing %q", got.Error(), tt.wantMsg)
				}
				if strings.Contains(got.Error(), secret) {
					t.Errorf("error leaked secret: %s", got.Error())
				}
				if !errors.Is(got, tt.err) {
					t.Errorf("expected errors.Is(got, tt.err) == true")
				}
			})
		}
	})
}

type failingTokenProvider struct {
	err error
}

func (p *failingTokenProvider) Token(context.Context) (string, error) {
	return "", p.err
}

func (p *failingTokenProvider) InvalidateIfMatch(string) bool {
	return false
}

func TestCredentialsClearsCaptureOnError(t *testing.T) {
	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name     string
		provider TokenProvider
		baseCtx  context.Context
	}{
		{
			name:     "nil provider clears stale capture",
			provider: nil,
			baseCtx:  t.Context(),
		},
		{
			name:     "token fetch error clears stale capture",
			provider: &failingTokenProvider{err: &stubRejectedError{rejected: true, msg: "bad credentials"}},
			baseCtx:  t.Context(),
		},
		{
			name:     "canceled context error clears stale capture",
			provider: &failingTokenProvider{err: context.Canceled},
			baseCtx:  canceledCtx,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, capture := withTokenCapture(tt.baseCtx)
			capture.set("stale-tok")

			creds := NewCredentials(tt.provider, false)
			if _, err := creds.GetRequestMetadata(ctx); err == nil {
				t.Fatal("expected error, got nil")
			}
			if got := capture.get(); got != "" {
				t.Errorf("capture.get() = %q, want empty string after error", got)
			}
		})
	}
}
