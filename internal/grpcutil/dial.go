// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package grpcutil

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/canonical/hook-service/internal/tlsutil"
)

// DialConfig holds connection, TLS, service config, and token-provider settings for dialing a gRPC service.
type DialConfig struct {
	Address       string
	TLSEnabled    bool
	TLSCAFile     string
	ServiceConfig string
	TokenProvider TokenProvider
}

// Dial creates a lazy gRPC ClientConn configured with PerRPCCredentials backed by
// cfg.TokenProvider, Unauthenticated token-cache invalidation + single retry,
// OpenTelemetry gRPC stats instrumentation, optional TLS with dedicated CA pool,
// optional default service config, and any caller-supplied extraOpts.
func Dial(cfg *DialConfig, extraOpts ...grpc.DialOption) (*grpc.ClientConn, error) {
	if cfg == nil {
		return nil, errors.New("invalid gRPC dial config: nil")
	}
	if cfg.TokenProvider == nil {
		return nil, errors.New("invalid gRPC dial config: nil token provider")
	}

	transportCreds, err := buildTransportCredentials(cfg.TLSEnabled, cfg.TLSCAFile)
	if err != nil {
		return nil, err
	}

	opts := make([]grpc.DialOption, 0, 5+len(extraOpts))
	opts = append(opts,
		grpc.WithTransportCredentials(transportCreds),
		grpc.WithPerRPCCredentials(NewCredentials(cfg.TokenProvider, cfg.TLSEnabled)),
		grpc.WithChainUnaryInterceptor(unauthenticatedRetryInterceptor(cfg.TokenProvider)),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if sc := strings.TrimSpace(cfg.ServiceConfig); sc != "" {
		opts = append(opts, grpc.WithDefaultServiceConfig(sc))
	}
	opts = append(opts, extraOpts...)

	conn, err := grpc.NewClient(strings.TrimSpace(cfg.Address), opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC client for %s: %v", cfg.Address, err)
	}

	return conn, nil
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
		pool, err := tlsutil.LoadCertPool(trimmed, "grpc tls")
		if err != nil {
			return nil, fmt.Errorf("invalid gRPC TLS configuration: %v", err)
		}
		tlsConfig.RootCAs = pool
	}

	return credentials.NewTLS(tlsConfig), nil
}

// unauthenticatedRetryInterceptor compares-and-invalidates the cached token when
// the server responds with codes.Unauthenticated and retries the unary RPC once if
// invalidation succeeded or another worker already refreshed the token. Token-acquisition
// failures (no token captured) and tokens within the invalidation cooldown window are
// not retried to avoid hammering the token endpoint on persistent auth failures.
func unauthenticatedRetryInterceptor(provider TokenProvider) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		capCtx, capture := withTokenCapture(ctx)
		err := invoker(capCtx, method, req, reply, cc, opts...)
		if status.Code(err) == codes.Unauthenticated {
			usedToken := capture.get()
			if usedToken == "" || !provider.InvalidateIfMatch(usedToken) {
				return err
			}
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		return err
	}
}
