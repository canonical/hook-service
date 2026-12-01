// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package permissions

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"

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

func TestStandaloneConfigRedactsSecret(t *testing.T) {
	const secret = "standalone-super-secret"
	cfg := StandaloneConfig{
		Address:      "authz.internal:9091",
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

func TestIngestionServiceConfig(t *testing.T) {
	raw := ingestionServiceConfig()

	var parsed struct {
		MethodConfig []struct {
			Name []struct {
				Service string `json:"service"`
				Method  string `json:"method"`
			} `json:"name"`
			WaitForReady bool `json:"waitForReady"`
			RetryPolicy  struct {
				MaxAttempts          int      `json:"maxAttempts"`
				RetryableStatusCodes []string `json:"retryableStatusCodes"`
			} `json:"retryPolicy"`
		} `json:"methodConfig"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("ingestionServiceConfig() produced invalid JSON: %v", err)
	}
	if len(parsed.MethodConfig) != 1 || len(parsed.MethodConfig[0].Name) != 1 {
		t.Fatalf("unexpected methodConfig structure: %+v", parsed.MethodConfig)
	}
	mc := parsed.MethodConfig[0]
	if got, want := mc.Name[0].Service, v1.PermissionIngestionService_ServiceDesc.ServiceName; got != want {
		t.Errorf("service = %q, want %q", got, want)
	}
	if got, want := mc.Name[0].Method, "IngestPermissionUpdate"; got != want {
		t.Errorf("method = %q, want %q", got, want)
	}
	if !mc.WaitForReady {
		t.Error("waitForReady = false, want true")
	}
	if mc.RetryPolicy.MaxAttempts != 3 {
		t.Errorf("maxAttempts = %d, want 3", mc.RetryPolicy.MaxAttempts)
	}
}
