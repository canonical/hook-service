// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/kelseyhightower/envconfig"
)

// TestWarningsNoop asserts that settings noop mode cannot act on are reported once per
// inactive transport group, and that a clean noop configuration is silent.
func TestWarningsNoop(t *testing.T) {
	t.Setenv("DSN", "postgres://localhost/test")
	for _, key := range []string{
		"PERMISSIONS_PUBLISHING_MODE",
		"KAFKA_BROKERS",
		"KAFKA_AUTH_TYPE",
		"KAFKA_OAUTH_AUDIENCE",
		"AUTHORIZATION_SERVICE_GRPC_ADDRESS",
		"AUTHORIZATION_SERVICE_GRPC_TIMEOUT",
		"AUTHORIZATION_SERVICE_GRPC_WORKERS",
		"AUTHORIZATION_SERVICE_TLS_ENABLED",
		"AUTHORIZATION_SERVICE_TLS_CA_FILE",
		"SERVICE_TOKEN_URL",
		"SERVICE_CLIENT_ID",
		"SERVICE_CLIENT_SECRET",
		"SERVICE_TOKEN_SCOPES",
		"SERVICE_TOKEN_CA_FILE",
	} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("os.Unsetenv(%q) error = %v", key, err)
		}
	}
	defaultNoopSpecs := new(EnvSpec)
	if err := envconfig.Process("", defaultNoopSpecs); err != nil {
		t.Fatalf("envconfig.Process() error = %v", err)
	}

	const (
		nameWarning       = "Federated service name"
		kafkaWarning      = "Kafka settings are configured"
		standaloneWarning = "Standalone gRPC/OAuth2 settings are configured"
	)

	tests := []struct {
		name     string
		specs    *EnvSpec
		want     []string
		dontWant []string
	}{
		{
			name:     "clean noop from environment defaults is silent",
			specs:    defaultNoopSpecs,
			dontWant: []string{nameWarning, kafkaWarning, standaloneWarning},
		},
		{
			name: "named deployment in noop warns about the name only",
			specs: &EnvSpec{
				FederatedServiceName: "portal",
			},
			want:     []string{nameWarning},
			dontWant: []string{kafkaWarning, standaloneWarning},
		},
		{
			name: "kafka brokers in noop warns about ignored kafka settings",
			specs: &EnvSpec{
				FederatedServiceName: DefaultFederatedServiceName,
				KafkaBrokers:         []string{"localhost:9092"},
			},
			want:     []string{kafkaWarning},
			dontWant: []string{nameWarning, standaloneWarning},
		},
		{
			name: "kafka oauthbearer in noop warns about ignored kafka settings",
			specs: &EnvSpec{
				FederatedServiceName: DefaultFederatedServiceName,
				KafkaAuthType:        "OAUTHBEARER",
			},
			want:     []string{kafkaWarning},
			dontWant: []string{nameWarning, standaloneWarning},
		},
		{
			name: "standalone grpc address in noop warns about ignored standalone settings",
			specs: &EnvSpec{
				FederatedServiceName:            DefaultFederatedServiceName,
				AuthorizationServiceGRPCAddress: "localhost:9091",
			},
			want:     []string{standaloneWarning},
			dontWant: []string{nameWarning, kafkaWarning},
		},
		{
			name: "both kafka and standalone settings in noop produce one warning each",
			specs: &EnvSpec{
				FederatedServiceName:            DefaultFederatedServiceName,
				KafkaBrokers:                    []string{"localhost:9092"},
				KafkaTLSEnabled:                 true,
				AuthorizationServiceGRPCAddress: "localhost:9091",
				ServiceTokenURL:                 "https://hydra.example.com/oauth2/token",
			},
			want: []string{kafkaWarning, standaloneWarning},
		},
		{
			name: "default oauth audience and none auth type are silent",
			specs: &EnvSpec{
				FederatedServiceName: DefaultFederatedServiceName,
				KafkaOAuthAudience:   DefaultKafkaOAuthAudience,
				KafkaAuthType:        "  NONE \n",
			},
			dontWant: []string{nameWarning, kafkaWarning, standaloneWarning},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertWarnings(t, tt.specs, tt.want, tt.dontWant)
		})
	}
}

// TestWarningsPlatform asserts that platform mode reports Kafka broker security
// advisories and ignored standalone settings, without warning on default service name.
func TestWarningsPlatform(t *testing.T) {
	tests := []struct {
		name     string
		specs    *EnvSpec
		want     []string
		dontWant []string
	}{
		{
			name: "default service name in platform mode produces no name warning",
			specs: &EnvSpec{
				FederatedServiceName:      DefaultFederatedServiceName,
				PermissionsPublishingMode: string(PublishingModePlatform),
				KafkaBrokers:              []string{"localhost:9092"},
			},
			dontWant: []string{"default federated service name", "without TLS", "is false"},
		},
		{
			name: "standalone settings in platform mode warned",
			specs: &EnvSpec{
				FederatedServiceName:            "portal",
				PermissionsPublishingMode:       string(PublishingModePlatform),
				KafkaBrokers:                    []string{"localhost:9092"},
				AuthorizationServiceGRPCAddress: "localhost:9091",
			},
			want: []string{"Standalone gRPC/OAuth2 settings are configured"},
		},
		{
			name: "oauthbearer without tls warns about plaintext tokens",
			specs: &EnvSpec{
				FederatedServiceName:      "portal",
				PermissionsPublishingMode: string(PublishingModePlatform),
				KafkaBrokers:              []string{"localhost:9092"},
				KafkaAuthType:             KafkaAuthTypeOAuthBearer,
			},
			want: []string{"Kafka SASL/OAUTHBEARER authentication is enabled without TLS"},
		},
		{
			name: "tls ca file with tls disabled warns the file is ignored",
			specs: &EnvSpec{
				FederatedServiceName:      "portal",
				PermissionsPublishingMode: string(PublishingModePlatform),
				KafkaBrokers:              []string{"localhost:9092"},
				KafkaTLSCAFile:            "/path/to/ca.pem",
			},
			want: []string{"KAFKA_TLS_CA_FILE is configured but KAFKA_TLS_ENABLED is false"},
		},
		{
			name: "skip verify with tls disabled warns the setting is ignored",
			specs: &EnvSpec{
				FederatedServiceName:       "portal",
				PermissionsPublishingMode:  string(PublishingModePlatform),
				KafkaBrokers:               []string{"localhost:9092"},
				KafkaTLSInsecureSkipVerify: true,
			},
			want: []string{"KAFKA_TLS_INSECURE_SKIP_VERIFY is enabled but KAFKA_TLS_ENABLED is false"},
		},
		{
			name: "tls enabled with skip verify warns only about unverified certificates",
			specs: &EnvSpec{
				FederatedServiceName:       "portal",
				PermissionsPublishingMode:  string(PublishingModePlatform),
				KafkaBrokers:               []string{"localhost:9092"},
				KafkaAuthType:              KafkaAuthTypeOAuthBearer,
				KafkaTLSEnabled:            true,
				KafkaTLSInsecureSkipVerify: true,
			},
			want:     []string{"Kafka broker TLS certificate verification is disabled"},
			dontWant: []string{"without TLS", "is false"},
		},
		{
			name: "tls enabled with verification is silent",
			specs: &EnvSpec{
				FederatedServiceName:      "portal",
				PermissionsPublishingMode: string(PublishingModePlatform),
				KafkaBrokers:              []string{"localhost:9092"},
				KafkaAuthType:             KafkaAuthTypeOAuthBearer,
				KafkaTLSEnabled:           true,
			},
			dontWant: []string{"without TLS", "is false", "certificate verification is disabled"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertWarnings(t, tt.specs, tt.want, tt.dontWant)
		})
	}
}

// TestWarningsStandalone asserts that standalone mode warns on plaintext gRPC, ignored
// gRPC CA file, plaintext http:// token URL, and ignored Kafka settings, without warning
// on the default federated service name.
func TestWarningsStandalone(t *testing.T) {
	tests := []struct {
		name     string
		specs    *EnvSpec
		want     []string
		dontWant []string
	}{
		{
			name: "tls enabled with https token url and default service name is silent",
			specs: &EnvSpec{
				FederatedServiceName:            DefaultFederatedServiceName,
				PermissionsPublishingMode:       string(PublishingModeStandalone),
				AuthorizationServiceGRPCAddress: "localhost:9091",
				AuthorizationServiceTLSEnabled:  true,
				AuthorizationServiceTLSCAFile:   "/etc/certs/ca.crt",
				ServiceTokenURL:                 "https://hydra.internal:4444/oauth2/token",
				ServiceTokenCAFile:              "/etc/certs/hydra-ca.crt",
			},
			dontWant: []string{"plaintext", "ignored", "default federated service name"},
		},
		{
			name: "plaintext grpc warns about plaintext bearer tokens",
			specs: &EnvSpec{
				FederatedServiceName:            DefaultFederatedServiceName,
				PermissionsPublishingMode:       string(PublishingModeStandalone),
				AuthorizationServiceGRPCAddress: "localhost:9091",
				AuthorizationServiceTLSEnabled:  false,
				ServiceTokenURL:                 "https://hydra.internal:4444/oauth2/token",
			},
			want:     []string{"bearer tokens will be transmitted in plaintext"},
			dontWant: []string{"AUTHORIZATION_SERVICE_TLS_CA_FILE", "SERVICE_TOKEN_URL"},
		},
		{
			name: "grpc ca file with tls disabled warns about both plaintext and ignored ca file",
			specs: &EnvSpec{
				FederatedServiceName:            DefaultFederatedServiceName,
				PermissionsPublishingMode:       string(PublishingModeStandalone),
				AuthorizationServiceGRPCAddress: "localhost:9091",
				AuthorizationServiceTLSEnabled:  false,
				AuthorizationServiceTLSCAFile:   "/etc/certs/ca.crt",
				ServiceTokenURL:                 "https://hydra.internal:4444/oauth2/token",
			},
			want: []string{
				"bearer tokens will be transmitted in plaintext",
				"AUTHORIZATION_SERVICE_TLS_CA_FILE is configured but AUTHORIZATION_SERVICE_TLS_ENABLED is false",
			},
		},
		{
			name: "http token url warns about plaintext client credentials",
			specs: &EnvSpec{
				FederatedServiceName:            DefaultFederatedServiceName,
				PermissionsPublishingMode:       string(PublishingModeStandalone),
				AuthorizationServiceGRPCAddress: "localhost:9091",
				AuthorizationServiceTLSEnabled:  true,
				ServiceTokenURL:                 "http://localhost:4444/oauth2/token",
			},
			want:     []string{"SERVICE_TOKEN_URL uses plaintext http://"},
			dontWant: []string{"SERVICE_TOKEN_CA_FILE"},
		},
		{
			name: "http token url with token ca file warns about both plaintext and ignored ca file",
			specs: &EnvSpec{
				FederatedServiceName:            DefaultFederatedServiceName,
				PermissionsPublishingMode:       string(PublishingModeStandalone),
				AuthorizationServiceGRPCAddress: "localhost:9091",
				AuthorizationServiceTLSEnabled:  true,
				ServiceTokenURL:                 "http://localhost:4444/oauth2/token",
				ServiceTokenCAFile:              "/etc/certs/hydra-ca.crt",
			},
			want: []string{"SERVICE_TOKEN_URL uses plaintext http://", "SERVICE_TOKEN_CA_FILE will be ignored"},
		},
		{
			name: "kafka settings in standalone mode produce one aggregate warning",
			specs: &EnvSpec{
				FederatedServiceName:            DefaultFederatedServiceName,
				PermissionsPublishingMode:       string(PublishingModeStandalone),
				AuthorizationServiceGRPCAddress: "localhost:9091",
				AuthorizationServiceTLSEnabled:  true,
				ServiceTokenURL:                 "https://hydra.internal:4444/oauth2/token",
				KafkaBrokers:                    []string{"localhost:9092"},
				KafkaAuthType:                   KafkaAuthTypeOAuthBearer,
				KafkaTLSCAFile:                  "/path/to/ca.pem",
			},
			want:     []string{"Kafka settings are configured but ignored"},
			dontWant: []string{"SASL_PLAINTEXT", "KAFKA_TLS_CA_FILE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertWarnings(t, tt.specs, tt.want, tt.dontWant)
		})
	}
}

func TestWarningsNilAndInvalidMode(t *testing.T) {
	if got := Warnings(nil); got != nil {
		t.Errorf("Warnings(nil) = %v, want nil", got)
	}
	if got := Warnings(&EnvSpec{PermissionsPublishingMode: "invalid"}); got != nil {
		t.Errorf("Warnings(invalid mode) = %v, want nil", got)
	}
}

func TestWarningsNoopSuppressesPerSettingKafkaDiagnostics(t *testing.T) {
	specs := &EnvSpec{
		FederatedServiceName:       DefaultFederatedServiceName,
		KafkaAuthType:              KafkaAuthTypeOAuthBearer,
		KafkaTLSCAFile:             "/path/to/ca.pem",
		KafkaTLSInsecureSkipVerify: true,
	}

	got := Warnings(specs)
	if len(got) != 1 {
		t.Fatalf("expected exactly one aggregate warning, got %d: %v", len(got), got)
	}
	if !strings.Contains(got[0], "Kafka settings are configured") {
		t.Errorf("warning = %q, want the aggregate ignored-kafka notice", got[0])
	}
}

func assertWarnings(t *testing.T, specs *EnvSpec, want, dontWant []string) {
	t.Helper()

	got := Warnings(specs)
	contains := func(needle string) bool {
		return slices.ContainsFunc(got, func(warning string) bool {
			return strings.Contains(warning, needle)
		})
	}

	for _, needle := range want {
		if !contains(needle) {
			t.Errorf("expected a warning containing %q, got %v", needle, got)
		}
	}
	for _, needle := range dontWant {
		if contains(needle) {
			t.Errorf("did not expect a warning containing %q, got %v", needle, got)
		}
	}
}
