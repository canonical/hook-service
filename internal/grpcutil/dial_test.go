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
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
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

	var rpcCalls atomic.Int32
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			md, _ := metadata.FromIncomingContext(ctx)
			auth := md.Get("authorization")
			attempt := rpcCalls.Add(1)
			if attempt == 1 {
				if len(auth) != 1 || auth[0] != "Bearer tok-1" {
					t.Errorf("attempt 1 auth = %v, want [Bearer tok-1]", auth)
				}
				return nil, status.Error(codes.Unauthenticated, "key rotated")
			}
			if len(auth) != 1 || auth[0] != "Bearer tok-2" {
				t.Errorf("attempt 2 auth = %v, want [Bearer tok-2]", auth)
			}
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	conn, _, err := Dial(t.Context(), &DialConfig{
		Address:    lis.Addr().String(),
		TLSEnabled: false,
		TLSCAFile:  filepath.Join(t.TempDir(), "ignored-when-plaintext.pem"),
		TokenSource: &TokenSourceConfig{
			TokenURL:     oauthSrv.URL,
			ClientID:     "cid",
			ClientSecret: "csecret",
		},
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

	conn, _, err := Dial(t.Context(), &DialConfig{
		Address:    lis.Addr().String(),
		TLSEnabled: false,
		TokenSource: &TokenSourceConfig{
			TokenURL:     oauthSrv.URL,
			ClientID:     "bad-cid",
			ClientSecret: "bad-secret",
		},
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

	conn, _, err := Dial(t.Context(), &DialConfig{
		Address:    lis.Addr().String(),
		TLSEnabled: true,
		TLSCAFile:  caFile,
		TokenSource: &TokenSourceConfig{
			TokenURL:     oauthSrv.URL,
			ClientID:     "cid",
			ClientSecret: "csecret",
		},
	})
	if err != nil {
		t.Fatalf("Dial(TLS) error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	client := v1.NewPermissionIngestionServiceClient(conn)
	if _, err := client.IngestPermissionUpdate(t.Context(), &v1.PermissionUpdateEnvelope{Service: "hook-service"}); err != nil {
		t.Fatalf("IngestPermissionUpdate(TLS) error = %v", err)
	}

	t.Run("missing TLSCAFile fails when TLSEnabled is true", func(t *testing.T) {
		_, _, err := Dial(t.Context(), &DialConfig{
			Address:    lis.Addr().String(),
			TLSEnabled: true,
			TLSCAFile:  filepath.Join(t.TempDir(), "missing.pem"),
			TokenSource: &TokenSourceConfig{
				TokenURL: oauthSrv.URL,
			},
		})
		if err == nil {
			t.Fatal("expected error for missing TLSCAFile, got nil")
		}
	})
}

func TestDialRetriesUnavailableAndSucceeds(t *testing.T) {
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"retry-tok","token_type":"bearer","expires_in":3600}`))
	}))
	defer oauthSrv.Close()

	var rpcAttempts atomic.Int32
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, &testIngestionServer{
		handler: func(ctx context.Context, req *v1.PermissionUpdateEnvelope) (*v1.IngestPermissionUpdateResponse, error) {
			if rpcAttempts.Add(1) <= 2 {
				return nil, status.Error(codes.Unavailable, "transient unavailable")
			}
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	})
	go func() { _ = grpcSrv.Serve(lis) }()
	defer grpcSrv.Stop()

	conn, _, err := Dial(t.Context(), &DialConfig{
		Address:    lis.Addr().String(),
		TLSEnabled: false,
		TokenSource: &TokenSourceConfig{
			TokenURL:     oauthSrv.URL,
			ClientID:     "cid",
			ClientSecret: "sec",
		},
	})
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
