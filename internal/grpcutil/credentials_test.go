// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package grpcutil

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestTokenSourceCachingCoalescingAndInvalidation(t *testing.T) {
	var hits atomic.Int32
	gate := make(chan struct{})
	firstStarted := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			close(firstStarted)
			<-gate
		}
		user, pass, ok := r.BasicAuth()
		if !ok || user != "cid" || pass != "csecret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tok-" + string(rune('0'+n)),
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	defer srv.Close()

	ts, err := NewTokenSource(t.Context(), &TokenSourceConfig{
		TokenURL:     srv.URL,
		ClientID:     "cid",
		ClientSecret: "csecret",
		Scopes:       []string{"read", "write"},
	})
	if err != nil {
		t.Fatalf("NewTokenSource() error = %v", err)
	}

	// Launch 5 concurrent callers while the first fetch is gated.
	const callers = 5
	var wg sync.WaitGroup
	tokens := make([]string, callers)
	errs := make([]error, callers)

	for i := range callers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			tok, err := ts.Token(t.Context())
			if err != nil {
				errs[idx] = err
				return
			}
			tokens[idx] = tok.AccessToken
		}(i)
	}

	<-firstStarted
	// Also test a caller with a short per-RPC deadline that expires without cancelling the shared fetch.
	shortCtx, cancelShort := context.WithTimeout(t.Context(), 15*time.Millisecond)
	defer cancelShort()
	if _, err := ts.Token(shortCtx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded for short RPC deadline, got %v", err)
	}

	close(gate)
	wg.Wait()

	for i := range callers {
		if errs[i] != nil {
			t.Fatalf("caller %d error = %v", i, errs[i])
		}
		if tokens[i] != "tok-1" {
			t.Errorf("caller %d token = %q, want tok-1", i, tokens[i])
		}
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("expected 1 coalesced token request, got %d", got)
	}

	// Subsequent call hits cache without hitting server.
	cached, err := ts.Token(t.Context())
	if err != nil {
		t.Fatalf("cached Token() error = %v", err)
	}
	if cached.AccessToken != "tok-1" || hits.Load() != 1 {
		t.Fatalf("expected cached tok-1 with 1 hit, got %q (%d hits)", cached.AccessToken, hits.Load())
	}

	// Invalidate forces a fresh token fetch.
	ts.Invalidate()
	fresh, err := ts.Token(t.Context())
	if err != nil {
		t.Fatalf("fresh Token() error = %v", err)
	}
	if fresh.AccessToken != "tok-2" || hits.Load() != 2 {
		t.Fatalf("expected tok-2 with 2 hits, got %q (%d hits)", fresh.AccessToken, hits.Load())
	}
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

		ts, err := NewTokenSource(t.Context(), &TokenSourceConfig{
			TokenURL:     srv.URL,
			ClientID:     "cid",
			ClientSecret: secret,
		})
		if err != nil {
			t.Fatalf("NewTokenSource() error = %v", err)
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

		ts, err := NewTokenSource(t.Context(), &TokenSourceConfig{
			TokenURL:     srv.URL,
			ClientID:     "cid",
			ClientSecret: secret,
		})
		if err != nil {
			t.Fatalf("NewTokenSource() error = %v", err)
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
		err := mapTokenError(context.DeadlineExceeded, secret)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("expected errors.Is(err, context.DeadlineExceeded) == true, got false (%v)", err)
		}
		if status.Code(err) != codes.Unavailable {
			t.Errorf("status.Code(err) = %v, want Unavailable", status.Code(err))
		}
	})
}

func TestTokenSourceCustomCA(t *testing.T) {
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tls-tok",
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	defer tlsSrv.Close()

	caPath := filepath.Join(t.TempDir(), "ca.pem")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: tlsSrv.Certificate().Raw})
	if err := os.WriteFile(caPath, certPEM, 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	ts, err := NewTokenSource(t.Context(), &TokenSourceConfig{
		TokenURL:     tlsSrv.URL,
		ClientID:     "cid",
		ClientSecret: "csecret",
		TokenCAFile:  caPath,
	})
	if err != nil {
		t.Fatalf("NewTokenSource() error = %v", err)
	}

	tok, err := ts.Token(t.Context())
	if err != nil {
		t.Fatalf("Token() over TLS with custom CA error = %v", err)
	}
	if tok.AccessToken != "tls-tok" {
		t.Errorf("AccessToken = %q, want tls-tok", tok.AccessToken)
	}

	t.Run("missing CA file fails for https token URL", func(t *testing.T) {
		_, err := NewTokenSource(t.Context(), &TokenSourceConfig{
			TokenURL:    tlsSrv.URL,
			TokenCAFile: filepath.Join(t.TempDir(), "missing.pem"),
		})
		if err == nil {
			t.Fatal("expected error for missing TokenCAFile, got nil")
		}
	})

	t.Run("invalid PEM fails for https token URL", func(t *testing.T) {
		badCA := filepath.Join(t.TempDir(), "bad.pem")
		_ = os.WriteFile(badCA, []byte("not a cert"), 0o600)
		_, err := NewTokenSource(t.Context(), &TokenSourceConfig{
			TokenURL:    tlsSrv.URL,
			TokenCAFile: badCA,
		})
		if err == nil {
			t.Fatal("expected error for invalid PEM, got nil")
		}
	})

	t.Run("unreadable TokenCAFile is ignored for http token URL", func(t *testing.T) {
		_, err := NewTokenSource(t.Context(), &TokenSourceConfig{
			TokenURL:    "http://localhost:4444/oauth2/token",
			TokenCAFile: filepath.Join(t.TempDir(), "missing.pem"),
		})
		if err != nil {
			t.Fatalf("expected nil error for http URL with missing TokenCAFile, got %v", err)
		}
	})
}

func TestTokenSourceInvalidateIfMatch(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":"tok-%d","token_type":"bearer","expires_in":3600}`, n)
	}))
	defer srv.Close()

	ts, err := NewTokenSource(t.Context(), &TokenSourceConfig{
		TokenURL:     srv.URL,
		ClientID:     "cid",
		ClientSecret: "sec",
	})
	if err != nil {
		t.Fatalf("NewTokenSource() error = %v", err)
	}

	tok1, err := ts.Token(t.Context())
	if err != nil || tok1.AccessToken != "tok-1" {
		t.Fatalf("first Token() = %v, %v; want tok-1", tok1, err)
	}

	// Mismatched token must not evict tok-1.
	ts.InvalidateIfMatch("stale-tok-0")
	tokStill, err := ts.Token(t.Context())
	if err != nil || tokStill.AccessToken != "tok-1" {
		t.Fatalf("after mismatched InvalidateIfMatch, Token() = %v, %v; want tok-1", tokStill, err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d, want 1", hits.Load())
	}

	// Matching token evicts tok-1 and fetches tok-2.
	ts.InvalidateIfMatch("tok-1")
	tok2, err := ts.Token(t.Context())
	if err != nil || tok2.AccessToken != "tok-2" {
		t.Fatalf("after matching InvalidateIfMatch, Token() = %v, %v; want tok-2", tok2, err)
	}
}

func TestTokenSourceConfigRedactsSecret(t *testing.T) {
	cfg := &TokenSourceConfig{
		TokenURL:     "https://hydra.internal/oauth2/token",
		ClientID:     "cid",
		ClientSecret: "super-secret-value",
	}
	if strings.Contains(cfg.String(), "super-secret-value") {
		t.Errorf("String() leaked ClientSecret: %s", cfg.String())
	}
	if strings.Contains(cfg.GoString(), "super-secret-value") {
		t.Errorf("GoString() leaked ClientSecret: %s", cfg.GoString())
	}
}
