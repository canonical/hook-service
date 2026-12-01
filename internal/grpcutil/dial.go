// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package grpcutil

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"
	"golang.org/x/oauth2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/status"
)

const (
	keepaliveTime    = 30 * time.Second
	keepaliveTimeout = 10 * time.Second
)

// ingestionServiceConfig builds the gRPC service config JSON for
// PermissionIngestionService/IngestPermissionUpdate from the generated proto descriptor
// (retries on UNAVAILABLE and INTERNAL are safe due to (service, idempotency_key)
// deduplication in Authorization Service).
func ingestionServiceConfig() string {
	return fmt.Sprintf(`{
		"methodConfig": [{
			"name": [{
				"service": %q,
				"method": "IngestPermissionUpdate"
			}],
			"waitForReady": true,
			"retryPolicy": {
				"maxAttempts": 3,
				"initialBackoff": "0.2s",
				"maxBackoff": "2s",
				"backoffMultiplier": 2.0,
				"retryableStatusCodes": ["UNAVAILABLE", "INTERNAL"]
			}
		}]
	}`, v1.PermissionIngestionService_ServiceDesc.ServiceName)
}

// DialConfig holds connection, TLS, and OAuth2 settings for dialing Authorization Service.
type DialConfig struct {
	Address     string
	TLSEnabled  bool
	TLSCAFile   string
	TokenSource *TokenSourceConfig
}

// Dial creates a lazy gRPC ClientConn configured with OAuth2 client-credentials
// PerRPCCredentials, Unauthenticated token-cache invalidation + single retry,
// keepalive parameters, optional TLS with dedicated CA pool, and retry policy.
func Dial(lifecycleCtx context.Context, cfg *DialConfig) (*grpc.ClientConn, *TokenSource, error) {
	if cfg == nil {
		return nil, nil, errors.New("invalid gRPC dial config: nil")
	}

	ts, err := NewTokenSource(lifecycleCtx, cfg.TokenSource)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to initialize oauth2 token source: %v", err)
	}

	transportCreds, err := buildTransportCredentials(cfg.TLSEnabled, cfg.TLSCAFile)
	if err != nil {
		return nil, nil, err
	}

	conn, err := grpc.NewClient(
		strings.TrimSpace(cfg.Address),
		grpc.WithTransportCredentials(transportCreds),
		grpc.WithPerRPCCredentials(NewCredentials(ts, cfg.TLSEnabled)),
		grpc.WithUnaryInterceptor(unauthenticatedRetryInterceptor(ts)),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                keepaliveTime,
			Timeout:             keepaliveTimeout,
			PermitWithoutStream: true,
		}),
		grpc.WithDefaultServiceConfig(ingestionServiceConfig()),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create gRPC client for %s: %v", cfg.Address, err)
	}

	return conn, ts, nil
}

// buildTransportCredentials builds TLS credentials (with optional dedicated CA pool)
// when tlsEnabled is true, or insecure credentials when false.
func buildTransportCredentials(tlsEnabled bool, caFile string) (credentials.TransportCredentials, error) {
	if !tlsEnabled {
		return insecure.NewCredentials(), nil
	}

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}
	if trimmed := strings.TrimSpace(caFile); trimmed != "" {
		pool, err := loadCertPool(trimmed, "grpc tls")
		if err != nil {
			return nil, fmt.Errorf("invalid gRPC TLS configuration: %v", err)
		}
		tlsConfig.RootCAs = pool
	}

	return credentials.NewTLS(tlsConfig), nil
}

// unauthenticatedRetryInterceptor compares-and-invalidates the cached OAuth2 token when
// the server responds with codes.Unauthenticated and retries the unary RPC once with a
// fresh token. Token-endpoint authentication failures (*oauth2.RetrieveError) are not
// retried to avoid doubling requests against Hydra when client credentials are invalid.
func unauthenticatedRetryInterceptor(ts *TokenSource) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		capCtx, cap := withTokenCapture(ctx)
		err := invoker(capCtx, method, req, reply, cc, opts...)
		if status.Code(err) == codes.Unauthenticated {
			var retrieveErr *oauth2.RetrieveError
			if errors.As(err, &retrieveErr) {
				return err
			}
			ts.InvalidateIfMatch(cap.get())
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		return err
	}
}
