// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package cmd

import (
	"slices"
	"testing"
	"time"

	"github.com/canonical/hook-service/internal/config"
	"github.com/canonical/hook-service/internal/kafka"
	"github.com/canonical/hook-service/internal/logging"
)

func TestPermissionsConfigMapping(t *testing.T) {
	t.Run("noop mode populates neither backend", func(t *testing.T) {
		cfg := permissionsConfig(&config.EnvSpec{
			FederatedServiceName: "hook-service",
		}, config.PublishingModeNoop)
		if cfg.Mode != config.PublishingModeNoop {
			t.Errorf("Mode = %q, want noop", cfg.Mode)
		}
		if cfg.Kafka != nil || cfg.Standalone != nil {
			t.Errorf("expected nil Kafka and Standalone configs in noop mode, got kafka=%v standalone=%v", cfg.Kafka, cfg.Standalone)
		}
		logPublishingMode(cfg, logging.NewNoopLogger())
	})

	t.Run("platform mode maps kafka config", func(t *testing.T) {
		cfg := permissionsConfig(&config.EnvSpec{
			FederatedServiceName: "portal",
			KafkaBrokers:         []string{" kafka-1:9092 ", ""},
			KafkaAuthType:        " OAUTHBEARER ",
			KafkaTLSEnabled:      true,
		}, config.PublishingModePlatform)
		if cfg.Kafka == nil {
			t.Fatal("expected non-nil Kafka config")
		}
		if cfg.Kafka.ServiceName != "portal" || cfg.Kafka.Topic != "permissions.portal" {
			t.Errorf("unexpected kafka identity/topic: %+v", cfg.Kafka)
		}
		if !slices.Equal(cfg.Kafka.Brokers, []string{"kafka-1:9092"}) {
			t.Errorf("Brokers = %v, want [kafka-1:9092]", cfg.Kafka.Brokers)
		}
		if cfg.Kafka.AuthType != kafka.AuthTypeOAuthBearer {
			t.Errorf("AuthType = %q, want oauthbearer", cfg.Kafka.AuthType)
		}
		logPublishingMode(cfg, logging.NewNoopLogger())
	})

	t.Run("standalone mode maps gRPC and OAuth2 config", func(t *testing.T) {
		cfg := permissionsConfig(&config.EnvSpec{
			FederatedServiceName:            "hook-service",
			AuthorizationServiceGRPCAddress: " authz:9091 ",
			AuthorizationServiceGRPCTimeout: 7 * time.Second,
			AuthorizationServiceGRPCWorkers: 8,
			AuthorizationServiceTLSEnabled:  true,
			AuthorizationServiceTLSCAFile:   " /etc/certs/authz.pem ",
			ServiceTokenURL:                 " https://hydra:4444/oauth2/token ",
			ServiceClientID:                 " cid ",
			ServiceClientSecret:             "secret",
			ServiceTokenScopes:              "openid, profile",
			ServiceTokenCAFile:              " /etc/certs/hydra.pem ",
		}, config.PublishingModeStandalone)
		if cfg.Mode != config.PublishingModeStandalone {
			t.Errorf("Mode = %q, want %q", cfg.Mode, config.PublishingModeStandalone)
		}
		if cfg.ServiceName != "hook-service" {
			t.Errorf("ServiceName = %q, want hook-service", cfg.ServiceName)
		}
		if cfg.Standalone == nil {
			t.Fatal("expected non-nil Standalone config")
		}
		if cfg.Standalone.Address != "authz:9091" || cfg.Standalone.Timeout != 7*time.Second || cfg.Standalone.Workers != 8 {
			t.Errorf("unexpected standalone gRPC config: %+v", cfg.Standalone)
		}
		if !cfg.Standalone.TLSEnabled {
			t.Error("TLSEnabled = false, want true")
		}
		if cfg.Standalone.TLSCAFile != "/etc/certs/authz.pem" || cfg.Standalone.TokenCAFile != "/etc/certs/hydra.pem" {
			t.Errorf("unexpected CA files: tls=%q token=%q", cfg.Standalone.TLSCAFile, cfg.Standalone.TokenCAFile)
		}
		if cfg.Standalone.TokenURL != "https://hydra:4444/oauth2/token" {
			t.Errorf("TokenURL = %q, want https://hydra:4444/oauth2/token", cfg.Standalone.TokenURL)
		}
		if cfg.Standalone.ClientID != "cid" {
			t.Errorf("ClientID = %q, want cid", cfg.Standalone.ClientID)
		}
		if cfg.Standalone.ClientSecret != "secret" {
			t.Errorf("ClientSecret = %q, want secret", cfg.Standalone.ClientSecret)
		}
		if !slices.Equal(cfg.Standalone.Scopes, []string{"openid", "profile"}) {
			t.Errorf("Scopes = %v, want [openid profile]", cfg.Standalone.Scopes)
		}
		logPublishingMode(cfg, logging.NewNoopLogger())
	})
}
