// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package permissions_test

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
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/canonical/hook-service/internal/config"
	"github.com/canonical/hook-service/internal/logging"
	"github.com/canonical/hook-service/internal/monitoring"
	"github.com/canonical/hook-service/internal/permissions"
	"github.com/canonical/hook-service/internal/testhelpers"
	"github.com/canonical/hook-service/internal/tracing"
)

type captureIngestionServer struct {
	v1.UnimplementedPermissionIngestionServiceServer

	mu         sync.Mutex
	envelopes  []*v1.PermissionUpdateEnvelope
	tokens     []string
	failFirst  atomic.Bool
	rejectOnce atomic.Bool
}

func (s *captureIngestionServer) IngestPermissionUpdate(
	ctx context.Context,
	req *v1.PermissionUpdateEnvelope,
) (*v1.IngestPermissionUpdateResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	auth := md.Get("authorization")
	if len(auth) != 1 || !strings.HasPrefix(auth[0], "Bearer ") || len(strings.TrimPrefix(auth[0], "Bearer ")) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing bearer token")
	}

	if s.rejectOnce.CompareAndSwap(true, false) {
		return nil, status.Error(codes.Unauthenticated, "simulated signing key rotation")
	}
	if s.failFirst.CompareAndSwap(true, false) {
		return nil, status.Error(codes.Internal, "simulated transient storage error")
	}

	s.mu.Lock()
	s.envelopes = append(s.envelopes, req)
	s.tokens = append(s.tokens, strings.TrimPrefix(auth[0], "Bearer "))
	s.mu.Unlock()

	return &v1.IngestPermissionUpdateResponse{}, nil
}

func TestGRPCPublisherWithHydraIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	hydraEnv := testhelpers.SetupHydra(t)
	clientID, clientSecret := testhelpers.CreateHydraClient(t, hydraEnv, "hook-standalone-test-client")

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	srvImpl := &captureIngestionServer{}
	srvImpl.rejectOnce.Store(true)
	srvImpl.failFirst.Store(true)
	grpcSrv := grpc.NewServer()
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, srvImpl)
	go func() { _ = grpcSrv.Serve(lis) }()
	t.Cleanup(grpcSrv.Stop)

	pub, err := permissions.NewPublisher(t.Context(), &permissions.Config{
		Mode:        config.PublishingModeStandalone,
		ServiceName: "hook-service",
		Standalone: &permissions.StandaloneConfig{
			Address:            lis.Addr().String(),
			Timeout:            5 * time.Second,
			Workers:            1,
			TLSEnabled:         false,
			TokenURL:           hydraEnv.PublicURL + "/oauth2/token",
			ClientID:           clientID,
			ClientSecret:       clientSecret,
			InvalidateCooldown: time.Nanosecond,
		},
	}, tracing.NewNoopTracer(), monitoring.NewNoopMonitor("test", logging.NewNoopLogger()), logging.NewNoopLogger())
	if err != nil {
		t.Fatalf("NewPublisher(standalone) error = %v", err)
	}
	t.Cleanup(func() { _ = pub.Close() })

	if err := pub.PublishWrite(t.Context(), "user:alice", "member", "group:eng"); err != nil {
		t.Fatalf("PublishWrite() error = %v", err)
	}
	if err := pub.PublishDelete(t.Context(), "user:bob", "member", "group:eng"); err != nil {
		t.Fatalf("PublishDelete() error = %v", err)
	}

	// Close drains both envelopes cleanly.
	if err := pub.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	srvImpl.mu.Lock()
	defer srvImpl.mu.Unlock()
	if len(srvImpl.envelopes) != 2 {
		t.Fatalf("received %d envelopes, want 2", len(srvImpl.envelopes))
	}
	for i, env := range srvImpl.envelopes {
		if env.GetService() != "hook-service" {
			t.Errorf("envelope %d Service = %q, want hook-service", i, env.GetService())
		}
		if srvImpl.tokens[i] == "" {
			t.Errorf("envelope %d had empty bearer token", i)
		}
	}
}

func TestGRPCPublisherCustomCATLSIntegration(t *testing.T) {
	// Custom-CA TLS OAuth2 token endpoint (SetupHydra serves plain HTTP).
	oauthSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "custom-ca-jwt",
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	defer oauthSrv.Close()

	tokenCAFile := filepath.Join(t.TempDir(), "token-ca.pem")
	tokenCAPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: oauthSrv.Certificate().Raw})
	if err := os.WriteFile(tokenCAFile, tokenCAPEM, 0o600); err != nil {
		t.Fatalf("os.WriteFile(tokenCAFile) error = %v", err)
	}

	// Custom-CA TLS gRPC ingestion server.
	grpcCAFile, grpcCert := generateTestCert(t)
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	srvImpl := &captureIngestionServer{}
	grpcSrv := grpc.NewServer(grpc.Creds(credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{grpcCert},
		MinVersion:   tls.VersionTLS12,
	})))
	v1.RegisterPermissionIngestionServiceServer(grpcSrv, srvImpl)
	go func() { _ = grpcSrv.Serve(lis) }()
	t.Cleanup(grpcSrv.Stop)

	pub, err := permissions.NewPublisher(t.Context(), &permissions.Config{
		Mode:        config.PublishingModeStandalone,
		ServiceName: "portal",
		Standalone: &permissions.StandaloneConfig{
			Address:      lis.Addr().String(),
			Timeout:      5 * time.Second,
			Workers:      2,
			TLSEnabled:   true,
			TLSCAFile:    grpcCAFile,
			TokenURL:     oauthSrv.URL,
			TokenCAFile:  tokenCAFile,
			ClientID:     "cid",
			ClientSecret: "csecret",
		},
	}, tracing.NewNoopTracer(), monitoring.NewNoopMonitor("test", logging.NewNoopLogger()), logging.NewNoopLogger())
	if err != nil {
		t.Fatalf("NewPublisher(standalone TLS) error = %v", err)
	}
	t.Cleanup(func() { _ = pub.Close() })

	if err := pub.PublishWrite(t.Context(), "user:carol", "member", "group:tls"); err != nil {
		t.Fatalf("PublishWrite() error = %v", err)
	}
	if err := pub.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	srvImpl.mu.Lock()
	defer srvImpl.mu.Unlock()
	if len(srvImpl.envelopes) != 1 {
		t.Fatalf("received %d envelopes, want 1", len(srvImpl.envelopes))
	}
	if srvImpl.envelopes[0].GetService() != "portal" {
		t.Errorf("Service = %q, want portal", srvImpl.envelopes[0].GetService())
	}
	if srvImpl.tokens[0] != "custom-ca-jwt" {
		t.Errorf("token = %q, want custom-ca-jwt", srvImpl.tokens[0])
	}
}

func generateTestCert(t *testing.T) (string, tls.Certificate) {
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
