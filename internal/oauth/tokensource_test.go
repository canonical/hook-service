// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package oauth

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

	"golang.org/x/oauth2"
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
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewTokenSource() error = %v", err)
	}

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
			tokens[idx] = tok
		}(i)
	}

	<-firstStarted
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

	cached, err := ts.Token(t.Context())
	if err != nil {
		t.Fatalf("cached Token() error = %v", err)
	}
	if cached != "tok-1" || hits.Load() != 1 {
		t.Fatalf("expected cached tok-1 with 1 hit, got %q (%d hits)", cached, hits.Load())
	}

	ts.Invalidate()
	fresh, err := ts.Token(t.Context())
	if err != nil {
		t.Fatalf("fresh Token() error = %v", err)
	}
	if fresh != "tok-2" || hits.Load() != 2 {
		t.Fatalf("expected tok-2 with 2 hits, got %q (%d hits)", fresh, hits.Load())
	}
}

func TestTokenSourceDoesNotFollowRedirects(t *testing.T) {
	var targetHits atomic.Int32
	targetSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "should-not-reach",
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	defer targetSrv.Close()

	redirectSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, targetSrv.URL, http.StatusTemporaryRedirect)
	}))
	defer redirectSrv.Close()

	ts, err := NewTokenSource(t.Context(), &TokenSourceConfig{
		TokenURL:     redirectSrv.URL,
		ClientID:     "cid",
		ClientSecret: "csecret",
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewTokenSource() error = %v", err)
	}

	_, err = ts.Token(t.Context())
	if err == nil {
		t.Fatal("expected error when token endpoint returns 307 redirect, got nil")
	}
	if targetHits.Load() != 0 {
		t.Errorf("redirect target received %d hits, want 0 (Basic Auth must not be replayed on redirect)", targetHits.Load())
	}
}

func TestTokenSourceErrorSanitizationAndPanicRecovery(t *testing.T) {
	const secret = "super-secret-value-999"

	t.Run("401 returns TokenError without leaking secret or body", func(t *testing.T) {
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
		}, nil, nil, nil)
		if err != nil {
			t.Fatalf("NewTokenSource() error = %v", err)
		}

		_, err = ts.Token(t.Context())
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if strings.Contains(err.Error(), secret) {
			t.Errorf("error leaked secret: %s", err.Error())
		}
		var tokenErr *TokenError
		if !errors.As(err, &tokenErr) {
			t.Fatalf("expected *TokenError, got %T", err)
		}
		if tokenErr.StatusCode != http.StatusUnauthorized {
			t.Errorf("StatusCode = %d, want %d", tokenErr.StatusCode, http.StatusUnauthorized)
		}
		var retrieveErr *oauth2.RetrieveError
		if !errors.As(err, &retrieveErr) {
			t.Errorf("expected errors.As(err, *oauth2.RetrieveError) == true")
		}
	})

	t.Run("sanitizeTokenError preserves Unwrap for errors.Is", func(t *testing.T) {
		err := sanitizeTokenError(context.DeadlineExceeded, secret)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("expected errors.Is(err, context.DeadlineExceeded) == true, got false (%v)", err)
		}
	})

	t.Run("panic inside fetcher is recovered and returned as error", func(t *testing.T) {
		ts, err := NewTokenSource(t.Context(), &TokenSourceConfig{
			TokenURL:     "http://localhost:4444/oauth2/token",
			ClientID:     "cid",
			ClientSecret: secret,
		}, nil, nil, nil)
		if err != nil {
			t.Fatalf("NewTokenSource() error = %v", err)
		}
		ts.fetcher = func(ctx context.Context) (*oauth2.Token, error) {
			panic("boom")
		}

		_, err = ts.Token(t.Context())
		if err == nil {
			t.Fatal("expected error from recovered panic, got nil")
		}
		if !strings.Contains(err.Error(), "panic during oauth2 token fetch") {
			t.Errorf("error = %q, want containing panic message", err.Error())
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
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewTokenSource() error = %v", err)
	}

	tok, err := ts.Token(t.Context())
	if err != nil {
		t.Fatalf("Token() over TLS with custom CA error = %v", err)
	}
	if tok != "tls-tok" {
		t.Errorf("Token = %q, want tls-tok", tok)
	}

	t.Run("missing CA file fails for https token URL", func(t *testing.T) {
		_, err := NewTokenSource(t.Context(), &TokenSourceConfig{
			TokenURL:    tlsSrv.URL,
			TokenCAFile: filepath.Join(t.TempDir(), "missing.pem"),
		}, nil, nil, nil)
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
		}, nil, nil, nil)
		if err == nil {
			t.Fatal("expected error for invalid PEM, got nil")
		}
	})

	t.Run("unreadable TokenCAFile is ignored for http token URL", func(t *testing.T) {
		_, err := NewTokenSource(t.Context(), &TokenSourceConfig{
			TokenURL:    "http://localhost:4444/oauth2/token",
			TokenCAFile: filepath.Join(t.TempDir(), "missing.pem"),
		}, nil, nil, nil)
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

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ts, err := NewTokenSource(t.Context(), &TokenSourceConfig{
		TokenURL:     srv.URL,
		ClientID:     "cid",
		ClientSecret: "sec",
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewTokenSource() error = %v", err)
	}
	ts.now = func() time.Time { return now }

	if ts.InvalidateIfMatch("tok-1") {
		t.Fatal("InvalidateIfMatch() on empty cache = true, want false")
	}

	tok1, err := ts.Token(t.Context())
	if err != nil || tok1 != "tok-1" {
		t.Fatalf("first Token() = %q, %v; want tok-1", tok1, err)
	}

	if !ts.InvalidateIfMatch("stale-tok-0") {
		t.Fatal("InvalidateIfMatch(mismatched) = false, want true so caller can retry with newer cached token")
	}
	tokStill, err := ts.Token(t.Context())
	if err != nil || tokStill != "tok-1" {
		t.Fatalf("after mismatched InvalidateIfMatch, Token() = %q, %v; want tok-1", tokStill, err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d, want 1", hits.Load())
	}

	now = now.Add(DefaultInvalidateCooldown - time.Second)
	if ts.InvalidateIfMatch("tok-1") {
		t.Fatal("InvalidateIfMatch() within cooldown = true, want false")
	}
	tokCooldown, err := ts.Token(t.Context())
	if err != nil || tokCooldown != "tok-1" {
		t.Fatalf("after cooldown-suppressed InvalidateIfMatch, Token() = %q, %v; want tok-1", tokCooldown, err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits after cooldown-suppressed invalidate = %d, want 1", hits.Load())
	}

	now = now.Add(time.Second)
	if ts.InvalidateIfMatch("") {
		t.Fatal("InvalidateIfMatch(\"\") with cached token = true, want false")
	}
	tokAfterEmpty, err := ts.Token(t.Context())
	if err != nil || tokAfterEmpty != "tok-1" {
		t.Fatalf("after empty InvalidateIfMatch, Token() = %q, %v; want tok-1", tokAfterEmpty, err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits after empty InvalidateIfMatch = %d, want 1", hits.Load())
	}

	if !ts.InvalidateIfMatch("tok-1") {
		t.Fatal("InvalidateIfMatch() after cooldown = false, want true")
	}
	if !ts.InvalidateIfMatch("tok-1") {
		t.Fatal("second InvalidateIfMatch(tok-1) while cache is empty = false, want true for concurrent workers with same evicted token")
	}
	if ts.InvalidateIfMatch("other-tok") {
		t.Fatal("InvalidateIfMatch(other-tok) while cache is empty = true, want false")
	}
	if ts.InvalidateIfMatch("") {
		t.Fatal("InvalidateIfMatch(\"\") while cache is empty = true, want false")
	}

	tok2, err := ts.Token(t.Context())
	if err != nil || tok2 != "tok-2" {
		t.Fatalf("after matching InvalidateIfMatch, Token() = %q, %v; want tok-2", tok2, err)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits = %d, want 2", hits.Load())
	}

	if ts.InvalidateIfMatch("tok-2") {
		t.Fatal("InvalidateIfMatch(tok-2) immediately after refresh = true, want false")
	}
}

func TestTokenSourceConcurrentInvalidateIfMatchCoalesces(t *testing.T) {
	var hits atomic.Int32
	fetch2Started := make(chan struct{})
	releaseFetch2 := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 2 {
			close(fetch2Started)
			<-releaseFetch2
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":"tok-%d","token_type":"bearer","expires_in":3600}`, n)
	}))
	defer srv.Close()

	var (
		clockMu sync.Mutex
		now     = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	)
	ts, err := NewTokenSource(t.Context(), &TokenSourceConfig{
		TokenURL:     srv.URL,
		ClientID:     "cid",
		ClientSecret: "sec",
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewTokenSource() error = %v", err)
	}
	ts.now = func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}

	tok1, err := ts.Token(t.Context())
	if err != nil || tok1 != "tok-1" {
		t.Fatalf("initial Token() = %q, %v; want tok-1", tok1, err)
	}

	clockMu.Lock()
	now = now.Add(DefaultInvalidateCooldown)
	clockMu.Unlock()

	if !ts.InvalidateIfMatch("tok-1") {
		t.Fatal("first worker InvalidateIfMatch(tok-1) = false, want true")
	}

	const workers = 5
	var wg sync.WaitGroup
	retryFlags := make([]bool, workers)
	gotTokens := make([]string, workers)
	gotErrs := make([]error, workers)

	// First worker triggers the in-flight tok-2 fetch.
	retryFlags[0] = true
	wg.Add(1)
	go func() {
		defer wg.Done()
		gotTokens[0], gotErrs[0] = ts.Token(t.Context())
	}()

	<-fetch2Started

	// Concurrent workers whose in-flight RPCs failed with tok-1 arrive while tok-2 fetch is in flight.
	var invalidatedWG sync.WaitGroup
	for i := 1; i < workers; i++ {
		invalidatedWG.Add(1)
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			retryFlags[idx] = ts.InvalidateIfMatch("tok-1")
			invalidatedWG.Done()
			if !retryFlags[idx] {
				return
			}
			gotTokens[idx], gotErrs[idx] = ts.Token(t.Context())
		}(i)
	}

	invalidatedWG.Wait()
	close(releaseFetch2)
	wg.Wait()

	for i := range workers {
		if !retryFlags[i] {
			t.Errorf("worker %d InvalidateIfMatch(tok-1) = false, want true", i)
		}
		if gotErrs[i] != nil {
			t.Errorf("worker %d Token() error = %v", i, gotErrs[i])
		}
		if gotTokens[i] != "tok-2" {
			t.Errorf("worker %d Token() = %q, want tok-2", i, gotTokens[i])
		}
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("token endpoint hits = %d, want 2 (1 initial + 1 coalesced refresh)", got)
	}

	// After Invalidate(), lastInvalidatedToken is cleared so stale token no longer triggers retry.
	ts.Invalidate()
	if ts.InvalidateIfMatch("tok-1") {
		t.Fatal("InvalidateIfMatch(tok-1) after unconditional Invalidate() = true, want false")
	}
}

func TestTokenSourceConfigRedactsSecret(t *testing.T) {
	const secret = "super-secret-value"
	cfg := TokenSourceConfig{
		TokenURL:     "https://hydra.internal/oauth2/token",
		ClientID:     "cid",
		ClientSecret: secret,
	}

	for name, formatted := range map[string]string{
		"value %v":   fmt.Sprintf("%v", cfg),
		"value %+v":  fmt.Sprintf("%+v", cfg),
		"value %#v":  fmt.Sprintf("%#v", cfg),
		"ptr %v":     fmt.Sprintf("%v", &cfg),
		"ptr %+v":    fmt.Sprintf("%+v", &cfg),
		"ptr %#v":    fmt.Sprintf("%#v", &cfg),
		"String()":   cfg.String(),
		"GoString()": cfg.GoString(),
	} {
		if strings.Contains(formatted, secret) {
			t.Errorf("%s leaked ClientSecret: %s", name, formatted)
		}
	}
}

func TestNewTokenSourceNilConfig(t *testing.T) {
	ts, err := NewTokenSource(t.Context(), nil, nil, nil, nil)
	if err == nil {
		t.Fatal("NewTokenSource(nil) error = nil, want non-nil")
	}
	if ts != nil {
		t.Fatalf("NewTokenSource(nil) = %v, want nil", ts)
	}
}

func TestTokenErrorCredentialsRejected(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		want       bool
	}{
		{
			name:       "400 bad request",
			statusCode: http.StatusBadRequest,
			want:       true,
		},
		{
			name:       "401 unauthorized",
			statusCode: http.StatusUnauthorized,
			want:       true,
		},
		{
			name:       "403 forbidden",
			statusCode: http.StatusForbidden,
			want:       false,
		},
		{
			name:       "500 internal server error",
			statusCode: http.StatusInternalServerError,
			want:       false,
		},
		{
			name:       "zero status code",
			statusCode: 0,
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &TokenError{StatusCode: tt.statusCode}
			if got := err.CredentialsRejected(); got != tt.want {
				t.Errorf("TokenError{StatusCode: %d}.CredentialsRejected() = %v, want %v", tt.statusCode, got, tt.want)
			}
		})
	}
}
