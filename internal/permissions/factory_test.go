// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package permissions

import (
	"testing"
	"time"

	"github.com/canonical/hook-service/internal/config"
	"github.com/canonical/hook-service/internal/kafka"
	"github.com/canonical/hook-service/internal/logging"
	"github.com/canonical/hook-service/internal/monitoring"
	"github.com/canonical/hook-service/internal/tracing"
)

func TestNewPublisherModeSelection(t *testing.T) {
	tracer := tracing.NewNoopTracer()
	logger := logging.NewNoopLogger()
	monitor := monitoring.NewNoopMonitor("test", logger)

	t.Run("nil config returns error", func(t *testing.T) {
		if _, err := NewPublisher(t.Context(), nil, tracer, monitor, logger); err == nil {
			t.Fatal("expected error for nil config, got nil")
		}
	})

	t.Run("noop mode returns NoopPublisher", func(t *testing.T) {
		pub, err := NewPublisher(t.Context(), &Config{Mode: config.PublishingModeNoop}, tracer, monitor, logger)
		if err != nil {
			t.Fatalf("NewPublisher(noop) error = %v", err)
		}
		defer func() { _ = pub.Close() }()
		if _, ok := pub.(*NoopPublisher); !ok {
			t.Errorf("got %T, want *NoopPublisher", pub)
		}
		if err := pub.PublishWrite(t.Context(), "u", "r", "o"); err != nil {
			t.Errorf("NoopPublisher.PublishWrite() error = %v", err)
		}
		if err := pub.PublishDelete(t.Context(), "u", "r", "o"); err != nil {
			t.Errorf("NoopPublisher.PublishDelete() error = %v", err)
		}
		if err := pub.PublishOperations(t.Context()); err != nil {
			t.Errorf("NoopPublisher.PublishOperations() error = %v", err)
		}
	})

	t.Run("platform mode returns Kafka PermissionPublisher", func(t *testing.T) {
		pub, err := NewPublisher(t.Context(), &Config{
			Mode:        config.PublishingModePlatform,
			ServiceName: "hook-service",
			Kafka: &kafka.Config{
				Brokers:     []string{"localhost:9092"},
				ServiceName: "hook-service",
				Topic:       "permissions.hook-service",
			},
		}, tracer, monitor, logger)
		if err != nil {
			t.Fatalf("NewPublisher(platform) error = %v", err)
		}
		defer func() { _ = pub.Close() }()
		if _, ok := pub.(*kafka.PermissionPublisher); !ok {
			t.Errorf("got %T, want *kafka.PermissionPublisher", pub)
		}
	})

	t.Run("standalone mode returns GRPCPublisher", func(t *testing.T) {
		pub, err := NewPublisher(t.Context(), &Config{
			Mode:        config.PublishingModeStandalone,
			ServiceName: "portal",
			Standalone: &StandaloneConfig{
				Address:      "localhost:9091",
				Timeout:      5 * time.Second,
				Workers:      2,
				TLSEnabled:   false,
				TokenURL:     "http://localhost:4444/oauth2/token",
				ClientID:     "cid",
				ClientSecret: "csecret",
			},
		}, tracer, monitor, logger)
		if err != nil {
			t.Fatalf("NewPublisher(standalone) error = %v", err)
		}
		defer func() { _ = pub.Close() }()
		if _, ok := pub.(*GRPCPublisher); !ok {
			t.Errorf("got %T, want *GRPCPublisher", pub)
		}
	})

	t.Run("standalone mode missing config returns error", func(t *testing.T) {
		if _, err := NewPublisher(t.Context(), &Config{Mode: config.PublishingModeStandalone}, tracer, monitor, logger); err == nil {
			t.Fatal("expected error for missing standalone config, got nil")
		}
	})

	t.Run("unsupported mode returns error", func(t *testing.T) {
		if _, err := NewPublisher(t.Context(), &Config{Mode: "hybrid"}, tracer, monitor, logger); err == nil {
			t.Fatal("expected error for unsupported mode, got nil")
		}
	})
}
