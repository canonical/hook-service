// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package permissions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"

	"github.com/canonical/hook-service/internal/config"
	"github.com/canonical/hook-service/internal/grpcutil"
	"github.com/canonical/hook-service/internal/kafka"
	"github.com/canonical/hook-service/internal/logging"
	"github.com/canonical/hook-service/internal/monitoring"
	"github.com/canonical/hook-service/internal/oauth"
	"github.com/canonical/hook-service/internal/tracing"
)

// StandaloneConfig holds gRPC and OAuth2 client-credentials settings for standalone mode.
type StandaloneConfig struct {
	Address            string
	Timeout            time.Duration
	Workers            int
	TLSEnabled         bool
	TLSCAFile          string
	TokenURL           string
	ClientID           string
	ClientSecret       string
	Scopes             []string
	TokenCAFile        string
	InvalidateCooldown time.Duration
}

type standaloneConfigDisplay StandaloneConfig

// String returns a string representation of StandaloneConfig with ClientSecret redacted.
func (c StandaloneConfig) String() string {
	disp := standaloneConfigDisplay(c)
	if disp.ClientSecret != "" {
		disp.ClientSecret = "******"
	}
	return fmt.Sprintf("%+v", disp)
}

// GoString returns a Go-syntax representation of StandaloneConfig with ClientSecret redacted.
func (c StandaloneConfig) GoString() string {
	disp := standaloneConfigDisplay(c)
	if disp.ClientSecret != "" {
		disp.ClientSecret = "******"
	}
	return strings.Replace(fmt.Sprintf("%#v", disp), "standaloneConfigDisplay", "StandaloneConfig", 1)
}

// Config configures transport selection and backend settings for NewPublisher.
type Config struct {
	Mode        config.PublishingMode
	ServiceName string
	Kafka       *kafka.Config
	Standalone  *StandaloneConfig
}

// NewPublisher constructs the Publisher selected by cfg.Mode:
//   - PublishingModeNoop: NoopPublisher
//   - PublishingModePlatform: Kafka PermissionPublisher
//   - PublishingModeStandalone: gRPC GRPCPublisher with Hydra OAuth2 credentials
func NewPublisher(
	lifecycleCtx context.Context,
	cfg *Config,
	tracer tracing.TracingInterface,
	monitor monitoring.MonitorInterface,
	logger logging.LoggerInterface,
) (Publisher, error) {
	if cfg == nil {
		return nil, errors.New("invalid permissions publisher config: nil")
	}

	switch cfg.Mode {
	case config.PublishingModeNoop, "":
		return NewNoopPublisher(tracer, monitor, logger), nil
	case config.PublishingModePlatform:
		return kafka.NewPublisher(cfg.Kafka, tracer, monitor, logger)
	case config.PublishingModeStandalone:
		if cfg.Standalone == nil {
			return nil, errors.New("invalid standalone permissions configuration: nil")
		}
		drainCtx, drainCancel := context.WithCancel(lifecycleCtx)
		ts, err := oauth.NewTokenSource(drainCtx, &oauth.TokenSourceConfig{
			TokenURL:           cfg.Standalone.TokenURL,
			ClientID:           cfg.Standalone.ClientID,
			ClientSecret:       cfg.Standalone.ClientSecret,
			Scopes:             cfg.Standalone.Scopes,
			TokenCAFile:        cfg.Standalone.TokenCAFile,
			InvalidateCooldown: cfg.Standalone.InvalidateCooldown,
		}, tracer, monitor, logger)
		if err != nil {
			drainCancel()
			return nil, fmt.Errorf("failed to initialize oauth2 token source: %v", err)
		}

		conn, err := grpcutil.Dial(&grpcutil.DialConfig{
			Address:       cfg.Standalone.Address,
			TLSEnabled:    cfg.Standalone.TLSEnabled,
			TLSCAFile:     cfg.Standalone.TLSCAFile,
			ServiceConfig: ingestionServiceConfig(),
			TokenProvider: ts,
		})
		if err != nil {
			drainCancel()
			return nil, fmt.Errorf("failed to initialize standalone gRPC publisher: %v", err)
		}

		client := v1.NewPermissionIngestionServiceClient(conn)
		return newGRPCPublisherWithDrain(drainCtx, drainCancel, client, &GRPCPublisherOptions{
			ServiceName: cfg.ServiceName,
			Timeout:     cfg.Standalone.Timeout,
			Workers:     cfg.Standalone.Workers,
			Conn:        conn,
		}, tracer, monitor, logger), nil
	default:
		return nil, fmt.Errorf("unsupported permissions publishing mode %q", cfg.Mode)
	}
}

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
