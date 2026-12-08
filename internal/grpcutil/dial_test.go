// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package grpcutil

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/canonical/hook-service/internal/oauth"
)

type testIngestionServer struct {
	v1.UnimplementedPermissionIngestionServiceServer
	handler func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error)
}

func (s *testIngestionServer) IngestPermissionUpdate(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
	return s.handler(ctx, req)
}

func TestDialPlaintextAndUnauthenticatedRetry(t *testing.T) {
	var tokenCount atomic.Int32
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := tokenCount.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tok-" + string(rune('0'+n)),
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	defer oauthSrv.Close()

	var (
		rpcCalls atomic.Int32
		authMu   sync.Mutex
		seenAuth []string
	)
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			md, _ := metadata.FromIncomingContext(ctx)
			auth := md.Get("authorization")
			authHeader := ""
			if len(auth) > 0 {
				authHeader = auth[0]
			}
			authMu.Lock()
			seenAuth = append(seenAuth, authHeader)
			authMu.Unlock()
			if rpcCalls.Add(1) == 1 {
				return nil, status.Error(codes.Unauthenticated, "key rotated")
			}
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	ts, err := oauth.NewTokenSource(t.Context(), &oauth.TokenSourceConfig{
		TokenURL:           oauthSrv.URL,
		ClientID:           "cid",
		ClientSecret:       "csecret",
		InvalidateCooldown: time.Nanosecond,
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("oauth.NewTokenSource() error = %v", err)
	}

	conn, err := Dial(&DialConfig{
		Address:       lis.Addr().String(),
		TLSEnabled:    false,
		TLSCAFile:     filepath.Join(t.TempDir(), "ignored-when-plaintext.pem"),
		TokenProvider: ts,
	})
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	client := v1.NewPermissionIngestionServiceClient(conn)
	if _, err := client.IngestPermissionUpdate(t.Context(), &v1.PermissionUpdateEnvelope{Service: "hook-service"}); err != nil {
		t.Fatalf("IngestPermissionUpdate() error = %v", err)
	}
	if rpcCalls.Load() != 2 {
		t.Errorf("rpcCalls = %d, want 2 (initial Unauthenticated + 1 retry)", rpcCalls.Load())
	}
	if tokenCount.Load() != 2 {
		t.Errorf("tokenCount = %d, want 2 (cached invalidated on Unauthenticated)", tokenCount.Load())
	}
	authMu.Lock()
	gotAuth := slices.Clone(seenAuth)
	authMu.Unlock()
	wantAuth := []string{"Bearer tok-1", "Bearer tok-2"}
	if !slices.Equal(gotAuth, wantAuth) {
		t.Errorf("captured authorization headers = %v, want %v", gotAuth, wantAuth)
	}
}

func TestDialUnauthenticatedCooldownSkipsRetry(t *testing.T) {
	var tokenCount atomic.Int32
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := tokenCount.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tok-" + string(rune('0'+n)),
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	defer oauthSrv.Close()

	var rpcCalls atomic.Int32
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			rpcCalls.Add(1)
			return nil, status.Error(codes.Unauthenticated, "misconfigured audience")
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	ts, err := oauth.NewTokenSource(t.Context(), &oauth.TokenSourceConfig{
		TokenURL:     oauthSrv.URL,
		ClientID:     "cid",
		ClientSecret: "csecret",
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("oauth.NewTokenSource() error = %v", err)
	}

	conn, err := Dial(&DialConfig{
		Address:       lis.Addr().String(),
		TLSEnabled:    false,
		TokenProvider: ts,
	})
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	client := v1.NewPermissionIngestionServiceClient(conn)
	_, err = client.IngestPermissionUpdate(t.Context(), &v1.PermissionUpdateEnvelope{Service: "hook-service"})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("status.Code(err) = %v, want Unauthenticated", status.Code(err))
	}
	if rpcCalls.Load() != 1 {
		t.Errorf("rpcCalls = %d, want 1 (recently minted token must not be invalidated/retried within cooldown)", rpcCalls.Load())
	}
	if tokenCount.Load() != 1 {
		t.Errorf("tokenCount = %d, want 1 (cooldown must prevent hammering token endpoint)", tokenCount.Load())
	}
}

type spyTokenProvider struct {
	mu                sync.Mutex
	currentToken      string
	invalidatedInputs []string
	evicted           bool
}

func (p *spyTokenProvider) setToken(tok string) {
	p.mu.Lock()
	p.currentToken = tok
	p.mu.Unlock()
}

func (p *spyTokenProvider) Token(_ context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.currentToken, nil
}

func (p *spyTokenProvider) InvalidateIfMatch(token string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.invalidatedInputs = append(p.invalidatedInputs, token)
	if token != "" && p.currentToken != token {
		return true
	}
	p.evicted = true
	p.currentToken = ""
	return true
}

func TestDialUnauthenticatedCapturesStaleTokenAcrossRotation(t *testing.T) {
	spy := &spyTokenProvider{currentToken: "tok-1"}

	var (
		rpcCalls atomic.Int32
		authMu   sync.Mutex
		seenAuth []string
	)
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			md, _ := metadata.FromIncomingContext(ctx)
			authHeader := ""
			if auth := md.Get("authorization"); len(auth) > 0 {
				authHeader = auth[0]
			}
			authMu.Lock()
			seenAuth = append(seenAuth, authHeader)
			authMu.Unlock()

			if rpcCalls.Add(1) == 1 {
				// Simulate another worker rotating the provider to tok-2 while this RPC was in flight with tok-1.
				spy.setToken("tok-2")
				return nil, status.Error(codes.Unauthenticated, "stale token")
			}
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	conn, err := Dial(&DialConfig{
		Address:       lis.Addr().String(),
		TLSEnabled:    false,
		TokenProvider: spy,
	})
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	client := v1.NewPermissionIngestionServiceClient(conn)
	if _, err := client.IngestPermissionUpdate(t.Context(), &v1.PermissionUpdateEnvelope{Service: "hook-service"}); err != nil {
		t.Fatalf("IngestPermissionUpdate() error = %v", err)
	}

	spy.mu.Lock()
	gotInvalidated := slices.Clone(spy.invalidatedInputs)
	gotEvicted := spy.evicted
	gotCurrent := spy.currentToken
	spy.mu.Unlock()

	if !slices.Equal(gotInvalidated, []string{"tok-1"}) {
		t.Errorf("InvalidateIfMatch inputs = %v, want [tok-1]", gotInvalidated)
	}
	if gotEvicted || gotCurrent != "tok-2" {
		t.Errorf("provider state after InvalidateIfMatch(tok-1): evicted=%v currentToken=%q, want evicted=false currentToken=%q", gotEvicted, gotCurrent, "tok-2")
	}

	authMu.Lock()
	gotAuth := slices.Clone(seenAuth)
	authMu.Unlock()
	wantAuth := []string{"Bearer tok-1", "Bearer tok-2"}
	if !slices.Equal(gotAuth, wantAuth) {
		t.Errorf("captured authorization headers = %v, want %v", gotAuth, wantAuth)
	}
}

func TestDialPropagatesTraceparent(t *testing.T) {
	prevTP := otel.GetTracerProvider()
	prevProp := otel.GetTextMapPropagator()
	tp := sdktrace.NewTracerProvider()
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
		otel.SetTracerProvider(prevTP)
		otel.SetTextMapPropagator(prevProp)
	})

	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"trace-tok","token_type":"bearer","expires_in":3600}`))
	}))
	defer oauthSrv.Close()

	var seenTraceparent atomic.Value
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			if md, ok := metadata.FromIncomingContext(ctx); ok {
				if tpHeader := md.Get("traceparent"); len(tpHeader) > 0 {
					seenTraceparent.Store(tpHeader[0])
				}
			}
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	ts, err := oauth.NewTokenSource(t.Context(), &oauth.TokenSourceConfig{
		TokenURL:     oauthSrv.URL,
		ClientID:     "cid",
		ClientSecret: "csecret",
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("oauth.NewTokenSource() error = %v", err)
	}

	conn, err := Dial(&DialConfig{
		Address:       lis.Addr().String(),
		TLSEnabled:    false,
		TokenProvider: ts,
	})
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	ctx, span := tp.Tracer("grpcutil-test").Start(t.Context(), "test-rpc")
	defer span.End()

	client := v1.NewPermissionIngestionServiceClient(conn)
	if _, err := client.IngestPermissionUpdate(ctx, &v1.PermissionUpdateEnvelope{Service: "hook-service"}); err != nil {
		t.Fatalf("IngestPermissionUpdate() error = %v", err)
	}

	gotTraceparent, _ := seenTraceparent.Load().(string)
	wantTraceID := span.SpanContext().TraceID().String()
	if !strings.Contains(gotTraceparent, wantTraceID) {
		t.Errorf("traceparent = %q, want it to contain trace ID %q", gotTraceparent, wantTraceID)
	}
}

func TestDialDoesNotRetryTokenEndpoint401(t *testing.T) {
	var tokenHits atomic.Int32
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
	}))
	defer oauthSrv.Close()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	ts, err := oauth.NewTokenSource(t.Context(), &oauth.TokenSourceConfig{
		TokenURL:     oauthSrv.URL,
		ClientID:     "bad-cid",
		ClientSecret: "bad-secret",
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("oauth.NewTokenSource() error = %v", err)
	}

	conn, err := Dial(&DialConfig{
		Address:       lis.Addr().String(),
		TLSEnabled:    false,
		TokenProvider: ts,
	})
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	client := v1.NewPermissionIngestionServiceClient(conn)
	_, err = client.IngestPermissionUpdate(t.Context(), &v1.PermissionUpdateEnvelope{Service: "hook-service"})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("status.Code(err) = %v, want Unauthenticated", status.Code(err))
	}
	if got := tokenHits.Load(); got != 1 {
		t.Errorf("tokenHits = %d, want 1 (must not retry token-endpoint 401)", got)
	}
}

func TestDialTLSWithCustomCA(t *testing.T) {
	caFile, serverCert := generateSelfSignedCert(t)

	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tls-grpc-tok",
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	defer oauthSrv.Close()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer(grpc.Creds(credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{serverCert},
		MinVersion:   tls.VersionTLS12,
	})))
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			md, _ := metadata.FromIncomingContext(ctx)
			if got := md.Get("authorization"); len(got) != 1 || got[0] != "Bearer tls-grpc-tok" {
				return nil, status.Errorf(codes.Unauthenticated, "unexpected auth %v", got)
			}
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	ts, err := oauth.NewTokenSource(t.Context(), &oauth.TokenSourceConfig{
		TokenURL:     oauthSrv.URL,
		ClientID:     "cid",
		ClientSecret: "csecret",
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("oauth.NewTokenSource() error = %v", err)
	}

	conn, err := Dial(&DialConfig{
		Address:       lis.Addr().String(),
		TLSEnabled:    true,
		TLSCAFile:     caFile,
		TokenProvider: ts,
	})
	if err != nil {
		t.Fatalf("Dial(TLS) error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	client := v1.NewPermissionIngestionServiceClient(conn)
	if _, err := client.IngestPermissionUpdate(t.Context(), &v1.PermissionUpdateEnvelope{Service: "hook-service"}); err != nil {
		t.Fatalf("IngestPermissionUpdate(TLS) error = %v", err)
	}

	t.Run("untrusted CA rejects server certificate", func(t *testing.T) {
		wrongCAFile, _ := generateSelfSignedCert(t)
		badConn, err := Dial(&DialConfig{
			Address:       lis.Addr().String(),
			TLSEnabled:    true,
			TLSCAFile:     wrongCAFile,
			TokenProvider: ts,
		})
		if err != nil {
			t.Fatalf("Dial(wrong CA) error = %v", err)
		}
		defer func() { _ = badConn.Close() }()

		badClient := v1.NewPermissionIngestionServiceClient(badConn)
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		_, err = badClient.IngestPermissionUpdate(ctx, &v1.PermissionUpdateEnvelope{Service: "hook-service"})
		if err == nil {
			t.Fatal("expected TLS verification error with untrusted CA, got nil")
		}
		if status.Code(err) != codes.Unavailable {
			t.Errorf("status.Code(err) = %v, want Unavailable (err=%v)", status.Code(err), err)
		}
	})

	t.Run("missing TLSCAFile fails when TLSEnabled is true", func(t *testing.T) {
		_, err := Dial(&DialConfig{
			Address:       lis.Addr().String(),
			TLSEnabled:    true,
			TLSCAFile:     filepath.Join(t.TempDir(), "missing.pem"),
			TokenProvider: ts,
		})
		if err == nil {
			t.Fatal("expected error for missing TLSCAFile, got nil")
		}
	})

	t.Run("nil DialConfig fails", func(t *testing.T) {
		if _, err := Dial(nil); err == nil {
			t.Fatal("expected error for nil DialConfig, got nil")
		}
	})

	t.Run("nil TokenProvider fails", func(t *testing.T) {
		if _, err := Dial(&DialConfig{Address: lis.Addr().String()}); err == nil {
			t.Fatal("expected error for nil TokenProvider, got nil")
		}
	})

	t.Run("invalid ServiceConfig fails", func(t *testing.T) {
		if _, err := Dial(&DialConfig{
			Address:       lis.Addr().String(),
			ServiceConfig: "{not-valid-json",
			TokenProvider: ts,
		}); err == nil {
			t.Fatal("expected error for invalid ServiceConfig, got nil")
		}
	})
}

func TestDialServiceConfigRetryAndExtraOpts(t *testing.T) {
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"retry-tok","token_type":"bearer","expires_in":3600}`))
	}))
	defer oauthSrv.Close()

	var rpcAttempts atomic.Int32
	var seenUserAgent atomic.Value
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			if md, ok := metadata.FromIncomingContext(ctx); ok {
				if ua := md.Get("user-agent"); len(ua) > 0 {
					seenUserAgent.Store(ua[0])
				}
			}
			if rpcAttempts.Add(1) <= 2 {
				return nil, status.Error(codes.Unavailable, "transient unavailable")
			}
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	ts, err := oauth.NewTokenSource(t.Context(), &oauth.TokenSourceConfig{
		TokenURL:     oauthSrv.URL,
		ClientID:     "cid",
		ClientSecret: "sec",
	}, nil, nil, nil)
	if err != nil {
		t.Fatalf("oauth.NewTokenSource() error = %v", err)
	}

	retryServiceConfig := fmt.Sprintf(`{
		"methodConfig": [{
			"name": [{
				"service": %q,
				"method": "IngestPermissionUpdate"
			}],
			"waitForReady": true,
			"retryPolicy": {
				"maxAttempts": 3,
				"initialBackoff": "0.05s",
				"maxBackoff": "0.2s",
				"backoffMultiplier": 2.0,
				"retryableStatusCodes": ["UNAVAILABLE"]
			}
		}]
	}`, v1.PermissionIngestionService_ServiceDesc.ServiceName)

	conn, err := Dial(&DialConfig{
		Address:       lis.Addr().String(),
		TLSEnabled:    false,
		ServiceConfig: retryServiceConfig,
		TokenProvider: ts,
	}, grpc.WithUserAgent("custom-test-agent"))
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	client := v1.NewPermissionIngestionServiceClient(conn)
	if _, err := client.IngestPermissionUpdate(t.Context(), &v1.PermissionUpdateEnvelope{Service: "hook-service"}); err != nil {
		t.Fatalf("IngestPermissionUpdate() error = %v, want nil after retries", err)
	}
	if got := rpcAttempts.Load(); got != 3 {
		t.Errorf("rpcAttempts = %d, want 3 (2 UNAVAILABLE + 1 success)", got)
	}
	ua, _ := seenUserAgent.Load().(string)
	if !strings.Contains(ua, "custom-test-agent") {
		t.Errorf("user-agent = %q, want it to contain %q", ua, "custom-test-agent")
	}
}

type sequenceTokenProvider struct {
	mu          sync.Mutex
	calls       int
	invalidated []string
	tokenErr    error
}

func (p *sequenceTokenProvider) Token(_ context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	if p.calls == 1 {
		return "tok-attempt-1", nil
	}
	return "", p.tokenErr
}

func (p *sequenceTokenProvider) InvalidateIfMatch(token string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.invalidated = append(p.invalidated, token)
	return true
}

func TestDialServiceConfigRetryClearsCaptureOnTokenFailure(t *testing.T) {
	var rpcAttempts atomic.Int32
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			rpcAttempts.Add(1)
			return nil, status.Error(codes.Unavailable, "transient unavailable")
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	provider := &sequenceTokenProvider{
		tokenErr: &stubRejectedError{rejected: true, msg: "token rejected"},
	}

	retryServiceConfig := fmt.Sprintf(`{
		"methodConfig": [{
			"name": [{
				"service": %q,
				"method": "IngestPermissionUpdate"
			}],
			"waitForReady": true,
			"retryPolicy": {
				"maxAttempts": 2,
				"initialBackoff": "0.02s",
				"maxBackoff": "0.05s",
				"backoffMultiplier": 2.0,
				"retryableStatusCodes": ["UNAVAILABLE"]
			}
		}]
	}`, v1.PermissionIngestionService_ServiceDesc.ServiceName)

	conn, err := Dial(&DialConfig{
		Address:       lis.Addr().String(),
		TLSEnabled:    false,
		ServiceConfig: retryServiceConfig,
		TokenProvider: provider,
	})
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	client := v1.NewPermissionIngestionServiceClient(conn)
	_, err = client.IngestPermissionUpdate(t.Context(), &v1.PermissionUpdateEnvelope{Service: "hook-service"})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("status.Code(err) = %v, want Unauthenticated", status.Code(err))
	}
	if got := rpcAttempts.Load(); got != 1 {
		t.Errorf("rpcAttempts = %d, want 1 (attempt 2 should fail in GetRequestMetadata before hitting server)", got)
	}
	provider.mu.Lock()
	calls := provider.calls
	invalidated := append([]string(nil), provider.invalidated...)
	provider.mu.Unlock()
	if calls != 2 {
		t.Errorf("Token() calls = %d, want 2 (initial + service-config retry; interceptor must not retry)", calls)
	}
	if len(invalidated) != 0 {
		t.Errorf("InvalidateIfMatch called with %v, want no invalidation after token-fetch failure", invalidated)
	}
}

func generateSelfSignedCert(t *testing.T) (string, tls.Certificate) {
	t.Helper()

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("ecdsa.GenerateKey() error = %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("x509.CreateCertificate() error = %v", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatalf("x509.MarshalECPrivateKey() error = %v", err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	caFile := filepath.Join(t.TempDir(), "grpc-ca.pem")
	if err := os.WriteFile(caFile, certPEM, 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatalf("tls.X509KeyPair() error = %v", err)
	}
	return caFile, cert
}
