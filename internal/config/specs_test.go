// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kelseyhightower/envconfig"
)

func TestPublishingModeValues(t *testing.T) {
	if PublishingModeNoop != "noop" {
		t.Errorf("PublishingModeNoop = %q, want %q", PublishingModeNoop, "noop")
	}
	if PublishingModePlatform != "platform" {
		t.Errorf("PublishingModePlatform = %q, want %q", PublishingModePlatform, "platform")
	}
	if PublishingModeStandalone != "standalone" {
		t.Errorf("PublishingModeStandalone = %q, want %q", PublishingModeStandalone, "standalone")
	}
}

func TestParsePublishingMode(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    PublishingMode
		wantErr bool
	}{
		{name: "empty defaults to noop", raw: "", want: PublishingModeNoop},
		{name: "whitespace defaults to noop", raw: "  	\n ", want: PublishingModeNoop},
		{name: "noop", raw: "noop", want: PublishingModeNoop},
		{name: "NOOP uppercase trimmed", raw: "  NOOP \n", want: PublishingModeNoop},
		{name: "platform", raw: "platform", want: PublishingModePlatform},
		{name: "Platform mixed case", raw: " Platform ", want: PublishingModePlatform},
		{name: "standalone", raw: "standalone", want: PublishingModeStandalone},
		{name: "STANDALONE uppercase", raw: "	STANDALONE\n", want: PublishingModeStandalone},
		{name: "unrecognized mode", raw: "hybrid", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePublishingMode(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParsePublishingMode(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParsePublishingMode(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseScopes(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{name: "empty", raw: "", want: []string{}},
		{name: "whitespace only", raw: "   	\n", want: []string{}},
		{name: "comma separated", raw: "openid,profile,email", want: []string{"openid", "profile", "email"}},
		{name: "space separated", raw: "openid profile email", want: []string{"openid", "profile", "email"}},
		{name: "mixed commas and whitespace", raw: " openid,  profile 	, email ", want: []string{"openid", "profile", "email"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseScopes(tt.raw)
			if !slices.Equal(got, tt.want) {
				t.Errorf("ParseScopes(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestFederatedServiceNameDefault(t *testing.T) {
	t.Setenv("DSN", "postgres://localhost/test")

	specs := new(EnvSpec)
	if err := envconfig.Process("", specs); err != nil {
		t.Fatalf("envconfig.Process() error = %v", err)
	}

	if specs.FederatedServiceName != DefaultFederatedServiceName {
		t.Errorf("FederatedServiceName = %q, want %q", specs.FederatedServiceName, DefaultFederatedServiceName)
	}
	if DefaultFederatedServiceName != "hook-service" {
		t.Errorf("DefaultFederatedServiceName = %q, want %q", DefaultFederatedServiceName, "hook-service")
	}
}

func TestFederatedServiceNameConfigured(t *testing.T) {
	t.Setenv("DSN", "postgres://localhost/test")
	t.Setenv("FEDERATED_SERVICE_NAME", "portal")

	specs := new(EnvSpec)
	if err := envconfig.Process("", specs); err != nil {
		t.Fatalf("envconfig.Process() error = %v", err)
	}

	if specs.FederatedServiceName != "portal" {
		t.Errorf("FederatedServiceName = %q, want %q", specs.FederatedServiceName, "portal")
	}
}

func TestPermissionsTopic(t *testing.T) {
	tests := []struct {
		name                 string
		federatedServiceName string
		want                 string
	}{
		{
			name:                 "default name reproduces the existing topic",
			federatedServiceName: DefaultFederatedServiceName,
			want:                 "permissions.hook-service",
		},
		{
			name:                 "portal name",
			federatedServiceName: "portal",
			want:                 "permissions.portal",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PermissionsTopic(tt.federatedServiceName); got != tt.want {
				t.Errorf("PermissionsTopic(%q) = %q, want %q", tt.federatedServiceName, got, tt.want)
			}
		})
	}
}

func TestValidateFederatedServiceName(t *testing.T) {
	tests := []struct {
		name                 string
		federatedServiceName string
		wantErr              bool
	}{
		{
			name:                 "default name",
			federatedServiceName: "hook-service",
			wantErr:              false,
		},
		{
			name:                 "portal name",
			federatedServiceName: "portal",
			wantErr:              false,
		},
		{
			name:                 "dots underscores and digits allowed",
			federatedServiceName: "svc_1.a-b",
			wantErr:              false,
		},
		{
			name:                 "empty",
			federatedServiceName: "",
			wantErr:              true,
		},
		{
			name:                 "whitespace only",
			federatedServiceName: "   ",
			wantErr:              true,
		},
		{
			name:                 "tab only",
			federatedServiceName: "\t",
			wantErr:              true,
		},
		{
			name:                 "trailing space",
			federatedServiceName: "portal ",
			wantErr:              true,
		},
		{
			name:                 "internal space",
			federatedServiceName: "hook service",
			wantErr:              true,
		},
		{
			name:                 "slash",
			federatedServiceName: "hook/service",
			wantErr:              true,
		},
		{
			name:                 "longest name yielding a legal topic",
			federatedServiceName: strings.Repeat("a", MaxTopicNameLength-len("permissions.")),
			wantErr:              false,
		},
		{
			name:                 "name one character too long for a legal topic",
			federatedServiceName: strings.Repeat("a", MaxTopicNameLength-len("permissions.")+1),
			wantErr:              true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFederatedServiceName(tt.federatedServiceName)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateFederatedServiceName(%q) error = %v, wantErr %v", tt.federatedServiceName, err, tt.wantErr)
			}
		})
	}
}

func TestValidateKafkaBrokers(t *testing.T) {
	tests := []struct {
		name    string
		brokers []string
		wantErr bool
	}{
		{
			name:    "empty slice",
			brokers: []string{},
			wantErr: false,
		},
		{
			name:    "nil slice",
			brokers: nil,
			wantErr: false,
		},
		{
			name:    "valid single broker",
			brokers: []string{"localhost:9092"},
			wantErr: false,
		},
		{
			name:    "valid multiple brokers",
			brokers: []string{"kafka-1:9092", "kafka-2:9092", "10.0.0.1:9094"},
			wantErr: false,
		},
		{
			name:    "valid with whitespace",
			brokers: []string{" localhost:9092 "},
			wantErr: false,
		},
		{
			name:    "invalid missing port",
			brokers: []string{"localhost"},
			wantErr: true,
		},
		{
			name:    "invalid empty host",
			brokers: []string{":9092"},
			wantErr: true,
		},
		{
			name:    "invalid format",
			brokers: []string{"http://localhost:9092"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateKafkaBrokers(tt.brokers)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateKafkaBrokers() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestKafkaSecurityEnvSpecDefaults(t *testing.T) {
	_ = t.Context()
	t.Setenv("DSN", "postgres://localhost/test")

	specs := new(EnvSpec)
	if err := envconfig.Process("", specs); err != nil {
		t.Fatalf("envconfig.Process() error = %v", err)
	}

	if specs.KafkaAuthType != KafkaAuthTypeNone {
		t.Errorf("KafkaAuthType = %q, want %q", specs.KafkaAuthType, KafkaAuthTypeNone)
	}
	if specs.KafkaOAuthAudience != DefaultKafkaOAuthAudience {
		t.Errorf("KafkaOAuthAudience = %q, want %q", specs.KafkaOAuthAudience, DefaultKafkaOAuthAudience)
	}
	if len(specs.KafkaOAuthScopes) != 0 {
		t.Errorf("KafkaOAuthScopes = %v, want empty", specs.KafkaOAuthScopes)
	}
	if specs.KafkaTLSEnabled {
		t.Error("KafkaTLSEnabled should default to false")
	}
	if specs.KafkaTLSInsecureSkipVerify {
		t.Error("KafkaTLSInsecureSkipVerify should default to false")
	}

	t.Run("comma-separated scopes parsing", func(t *testing.T) {
		t.Setenv("KAFKA_OAUTH_SCOPES", "openid,profile,email")
		var customSpecs EnvSpec
		if err := envconfig.Process("", &customSpecs); err != nil {
			t.Fatalf("envconfig.Process() error = %v", err)
		}
		if len(customSpecs.KafkaOAuthScopes) != 3 {
			t.Fatalf("len(KafkaOAuthScopes) = %d, want 3", len(customSpecs.KafkaOAuthScopes))
		}
		if customSpecs.KafkaOAuthScopes[0] != "openid" || customSpecs.KafkaOAuthScopes[1] != "profile" || customSpecs.KafkaOAuthScopes[2] != "email" {
			t.Errorf("KafkaOAuthScopes = %v, want [openid profile email]", customSpecs.KafkaOAuthScopes)
		}
	})
}

func TestValidateKafkaSecurity(t *testing.T) {
	ctx := t.Context()
	if ctx.Err() != nil {
		t.Fatal("expected test context to be active")
	}

	tests := []struct {
		name          string
		specs         *EnvSpec
		wantErr       bool
		expectedErrIs []error
	}{
		{
			name:    "nil specs succeeds",
			specs:   nil,
			wantErr: false,
		},
		{
			name: "default none auth type succeeds",
			specs: &EnvSpec{
				KafkaAuthType: KafkaAuthTypeNone,
			},
			wantErr: false,
		},
		{
			name: "empty auth type defaults to none and succeeds",
			specs: &EnvSpec{
				KafkaAuthType: "",
			},
			wantErr: false,
		},
		{
			name: "oauthbearer with valid credentials succeeds",
			specs: &EnvSpec{
				KafkaAuthType:          KafkaAuthTypeOAuthBearer,
				KafkaOAuthTokenURL:     "https://hydra.example.com/oauth2/token",
				KafkaOAuthClientID:     "hook-client",
				KafkaOAuthClientSecret: "secret-val",
			},
			wantErr: false,
		},
		{
			name: "oauthbearer with missing token url fails",
			specs: &EnvSpec{
				KafkaAuthType:          KafkaAuthTypeOAuthBearer,
				KafkaOAuthClientID:     "hook-client",
				KafkaOAuthClientSecret: "secret-val",
			},
			wantErr:       true,
			expectedErrIs: []error{ErrMissingOAuthTokenURL},
		},
		{
			name: "oauthbearer with missing client id fails",
			specs: &EnvSpec{
				KafkaAuthType:          KafkaAuthTypeOAuthBearer,
				KafkaOAuthTokenURL:     "https://hydra.example.com/oauth2/token",
				KafkaOAuthClientSecret: "secret-val",
			},
			wantErr:       true,
			expectedErrIs: []error{ErrMissingOAuthClientID},
		},
		{
			name: "oauthbearer with missing client secret fails",
			specs: &EnvSpec{
				KafkaAuthType:      KafkaAuthTypeOAuthBearer,
				KafkaOAuthTokenURL: "https://hydra.example.com/oauth2/token",
				KafkaOAuthClientID: "hook-client",
			},
			wantErr:       true,
			expectedErrIs: []error{ErrMissingOAuthClientSecret},
		},
		{
			name: "oauthbearer with all credentials missing joins all errors",
			specs: &EnvSpec{
				KafkaAuthType: KafkaAuthTypeOAuthBearer,
			},
			wantErr: true,
			expectedErrIs: []error{
				ErrMissingOAuthTokenURL,
				ErrMissingOAuthClientID,
				ErrMissingOAuthClientSecret,
			},
		},
		{
			name: "oauthbearer uppercase (OAUTHBEARER) with valid credentials succeeds",
			specs: &EnvSpec{
				KafkaAuthType:          "OAUTHBEARER",
				KafkaOAuthTokenURL:     "https://hydra.example.com/oauth2/token",
				KafkaOAuthClientID:     "hook-client",
				KafkaOAuthClientSecret: "secret-val",
			},
			wantErr: false,
		},
		{
			name: "oauthbearer with leading and trailing whitespace and newline succeeds",
			specs: &EnvSpec{
				KafkaAuthType:          "  OAuthBearer \n",
				KafkaOAuthTokenURL:     "https://hydra.example.com/oauth2/token",
				KafkaOAuthClientID:     "hook-client",
				KafkaOAuthClientSecret: "secret-val",
			},
			wantErr: false,
		},
		{
			name: "none auth type with whitespace and uppercase succeeds",
			specs: &EnvSpec{
				KafkaAuthType: " NONE \n",
			},
			wantErr: false,
		},
		{
			name: "unsupported auth type fails",
			specs: &EnvSpec{
				KafkaAuthType: "scram-sha-512",
			},
			wantErr:       true,
			expectedErrIs: []error{ErrUnsupportedKafkaAuthType},
		},
		{
			name: "unsupported auth type with whitespace fails and trims error output",
			specs: &EnvSpec{
				KafkaAuthType: "  kerberos \n",
			},
			wantErr:       true,
			expectedErrIs: []error{ErrUnsupportedKafkaAuthType},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_ = t.Context()
			err := ValidateKafkaSecurity(tt.specs)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateKafkaSecurity() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				return
			}

			// Validate with errors.AsType[T] (Go 1.26+)
			if secErr, ok := errors.AsType[*KafkaSecurityError](err); !ok || secErr == nil {
				t.Errorf("expected error to be of type *KafkaSecurityError, got: %T (%v)", err, err)
			}

			// Validate all expected sentinel errors via errors.Is
			for _, expectedTarget := range tt.expectedErrIs {
				if !errors.Is(err, expectedTarget) {
					t.Errorf("expected errors.Is(err, %v) to be true, got err = %v", expectedTarget, err)
				}
			}
		})
	}
}

func TestNormalizeKafkaAuthType(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty string", raw: "", want: KafkaAuthTypeNone},
		{name: "whitespace only", raw: "   \t\n", want: KafkaAuthTypeNone},
		{name: "lowercase none", raw: "none", want: KafkaAuthTypeNone},
		{name: "uppercase NONE with whitespace", raw: "  NONE  ", want: KafkaAuthTypeNone},
		{name: "canonical lowercase oauthbearer", raw: "oauthbearer", want: KafkaAuthTypeOAuthBearer},
		{name: "uppercase IANA OAUTHBEARER", raw: "OAUTHBEARER", want: KafkaAuthTypeOAuthBearer},
		{name: "mixed case with whitespace and newline", raw: " \tOAuthBearer\n", want: KafkaAuthTypeOAuthBearer},
		{name: "unsupported custom mechanism", raw: " SCRAM-SHA-512 ", want: "scram-sha-512"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeKafkaAuthType(tt.raw); got != tt.want {
				t.Errorf("NormalizeKafkaAuthType(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestEnvSpecRedaction(t *testing.T) {
	specs := &EnvSpec{
		Port:                     8080,
		LogLevel:                 "debug",
		ApiToken:                 "api-secret-123",
		OpenfgaApiToken:          "fga-secret-456",
		SalesforceConsumerKey:    "sf-consumer-key-xyz",
		SalesforceConsumerSecret: "sf-secret-789",
		DSN:                      "postgres://appuser:dbpass123@localhost:5432/hookdb?sslmode=disable",
		ReplicaDSN:               "postgres://repuser:reppass456@replica.example.com:5433/hookdb?sslmode=disable",
		KafkaOAuthClientID:       "oauth-client-id-abc",
		KafkaOAuthClientSecret:   "oauth-client-secret-def",
		KafkaOAuthAudience:       "kafka",
		ServiceClientID:          "svc-client-id-ghi",
		ServiceClientSecret:      "svc-client-secret-jkl",
	}

	rawSecrets := []string{
		"api-secret-123",
		"fga-secret-456",
		"sf-secret-789",
		"oauth-client-secret-def",
		"svc-client-secret-jkl",
		"dbpass123",
		"reppass456",
	}

	formats := []struct {
		name   string
		format string
	}{
		{name: "%v", format: "%v"},
		{name: "%+v", format: "%+v"},
		{name: "%s", format: "%s"},
		{name: "%#v", format: "%#v"},
	}

	for _, fmtCase := range formats {
		t.Run(fmtCase.name, func(t *testing.T) {
			output := fmt.Sprintf(fmtCase.format, specs)

			for _, secret := range rawSecrets {
				if strings.Contains(output, secret) {
					t.Errorf("format %s leaked secret %q in output: %s", fmtCase.name, secret, output)
				}
			}

			if !strings.Contains(output, "******") {
				t.Errorf("format %s missing masked placeholder %q: %s", fmtCase.name, "******", output)
			}
			if !strings.Contains(output, "xxxxx") {
				t.Errorf("format %s missing URL password redaction %q: %s", fmtCase.name, "xxxxx", output)
			}
			if !strings.Contains(output, "oauth-client-id-abc") {
				t.Errorf("format %s should retain non-sensitive KafkaOAuthClientID", fmtCase.name)
			}
			if !strings.Contains(output, "appuser") {
				t.Errorf("format %s should retain DSN username", fmtCase.name)
			}
		})
	}
}

func TestEnvSpecRedactionEmpty(t *testing.T) {
	specs := &EnvSpec{}
	output := fmt.Sprintf("%v", specs)
	if strings.Contains(output, "******") {
		t.Errorf("empty EnvSpec should not contain masked placeholder, got: %s", output)
	}
}

func TestEnvSpecRedactionNil(t *testing.T) {
	var specs *EnvSpec
	if got := fmt.Sprintf("%v", specs); got != "<nil>" {
		t.Errorf("fmt.Sprintf(%%v, nil) = %q, want %q", got, "<nil>")
	}
	if got := fmt.Sprintf("%+v", specs); got != "<nil>" {
		t.Errorf("fmt.Sprintf(%%+v, nil) = %q, want %q", got, "<nil>")
	}
	if got := specs.String(); got != "<nil>" {
		t.Errorf("nil specs.String() = %q, want %q", got, "<nil>")
	}
	if got := fmt.Sprintf("%#v", specs); got != "(*config.EnvSpec)(nil)" {
		t.Errorf("fmt.Sprintf(%%#v, nil) = %q, want %q", got, "(*config.EnvSpec)(nil)")
	}
}

func TestRedactDSN(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
		want string
	}{
		{
			name: "empty DSN",
			dsn:  "",
			want: "",
		},
		{
			name: "whitespace DSN",
			dsn:  "   ",
			want: "",
		},
		{
			name: "postgres URL with password",
			dsn:  "postgres://user:secret@localhost:5432/db?sslmode=disable",
			want: "postgres://user:xxxxx@localhost:5432/db?sslmode=disable",
		},
		{
			name: "postgres URL without user info",
			dsn:  "postgres://localhost:5432/db",
			want: "postgres://localhost:5432/db",
		},
		{
			name: "postgres URL without password",
			dsn:  "postgres://user@localhost:5432/db",
			want: "postgres://user@localhost:5432/db",
		},
		{
			name: "non-URL raw connection string",
			dsn:  "host=localhost port=5432 user=foo password=secret",
			want: "******",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := redactDSN(tt.dsn); got != tt.want {
				t.Errorf("redactDSN(%q) = %q, want %q", tt.dsn, got, tt.want)
			}
		})
	}
}

// TestKafkaBrokerList asserts that blank entries are dropped and addresses trimmed, so
// that a single normalized list drives both the deployment mode and the publisher.
func TestKafkaBrokerList(t *testing.T) {
	tests := []struct {
		name    string
		brokers []string
		want    []string
	}{
		{
			name:    "nil slice yields an empty list",
			brokers: nil,
			want:    []string{},
		},
		{
			name:    "empty string entry is dropped",
			brokers: []string{""},
			want:    []string{},
		},
		{
			name:    "whitespace-only entry is dropped",
			brokers: []string{"   ", "\t\n"},
			want:    []string{},
		},
		{
			name:    "surrounding whitespace is trimmed",
			brokers: []string{" localhost:9092 "},
			want:    []string{"localhost:9092"},
		},
		{
			name:    "usable entries survive alongside blanks",
			brokers: []string{"", "kafka-1:9092", "  ", "kafka-2:9092"},
			want:    []string{"kafka-1:9092", "kafka-2:9092"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			specs := &EnvSpec{KafkaBrokers: tt.brokers}
			got := specs.KafkaBrokerList()
			if !slices.Equal(got, tt.want) {
				t.Errorf("KafkaBrokerList() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestValidate asserts which misconfigurations block startup in each publishing mode:
// the federated service name and publishing mode are always checked; transport settings
// are validated only for the active mode.
func TestValidate(t *testing.T) {
	validStandalone := func() *EnvSpec {
		return &EnvSpec{
			FederatedServiceName:            DefaultFederatedServiceName,
			PermissionsPublishingMode:       string(PublishingModeStandalone),
			AuthorizationServiceGRPCAddress: "localhost:9091",
			AuthorizationServiceGRPCTimeout: DefaultAuthorizationServiceGRPCTimeout,
			AuthorizationServiceGRPCWorkers: DefaultAuthorizationServiceGRPCWorkers,
			ServiceTokenURL:                 "https://hydra.example.com/oauth2/token",
			ServiceClientID:                 "hook-client",
			ServiceClientSecret:             "hook-secret",
		}
	}

	tests := []struct {
		name       string
		specs      *EnvSpec
		wantErr    string
		notWantErr []string
		targetErr  error
	}{
		{
			name: "valid default noop configuration",
			specs: &EnvSpec{
				FederatedServiceName: DefaultFederatedServiceName,
			},
		},
		{
			name: "valid explicit noop configuration",
			specs: &EnvSpec{
				FederatedServiceName:      DefaultFederatedServiceName,
				PermissionsPublishingMode: "noop",
			},
		},
		{
			name: "valid platform configuration",
			specs: &EnvSpec{
				FederatedServiceName:      "portal",
				PermissionsPublishingMode: "platform",
				KafkaBrokers:              []string{"localhost:9092"},
			},
		},
		{
			name:  "valid standalone configuration",
			specs: validStandalone(),
		},
		{
			name: "unrecognized publishing mode rejected",
			specs: &EnvSpec{
				FederatedServiceName:      DefaultFederatedServiceName,
				PermissionsPublishingMode: "hybrid",
			},
			wantErr: "invalid permissions publishing mode",
		},
		{
			name: "empty federated service name",
			specs: &EnvSpec{
				FederatedServiceName: "",
			},
			wantErr: "invalid federated service configuration",
		},
		{
			name: "whitespace-only federated service name",
			specs: &EnvSpec{
				FederatedServiceName: "   ",
			},
			wantErr: "invalid federated service configuration",
		},
		{
			name: "federated service name with invalid characters",
			specs: &EnvSpec{
				FederatedServiceName: "hook service",
			},
			wantErr: "invalid federated service configuration",
		},
		{
			name: "platform mode missing brokers rejected",
			specs: &EnvSpec{
				FederatedServiceName:      DefaultFederatedServiceName,
				PermissionsPublishingMode: "platform",
			},
			wantErr: "KAFKA_BROKERS must be configured",
		},
		{
			name: "platform mode broker address without a port",
			specs: &EnvSpec{
				FederatedServiceName:      DefaultFederatedServiceName,
				PermissionsPublishingMode: "platform",
				KafkaBrokers:              []string{"localhost"},
			},
			wantErr: "invalid kafka configuration",
		},
		{
			name: "unsupported auth type in platform mode",
			specs: &EnvSpec{
				FederatedServiceName:      DefaultFederatedServiceName,
				PermissionsPublishingMode: "platform",
				KafkaBrokers:              []string{"localhost:9092"},
				KafkaAuthType:             "kerberos",
			},
			wantErr:   "invalid kafka security configuration",
			targetErr: ErrUnsupportedKafkaAuthType,
		},
		{
			name: "oauthbearer missing credentials in platform mode",
			specs: &EnvSpec{
				FederatedServiceName:      DefaultFederatedServiceName,
				PermissionsPublishingMode: "platform",
				KafkaBrokers:              []string{"localhost:9092"},
				KafkaAuthType:             KafkaAuthTypeOAuthBearer,
			},
			wantErr:   "invalid kafka security configuration",
			targetErr: ErrMissingOAuthTokenURL,
		},
		{
			name: "incomplete kafka oauthbearer in noop mode is inert",
			specs: &EnvSpec{
				FederatedServiceName: DefaultFederatedServiceName,
				KafkaAuthType:        KafkaAuthTypeOAuthBearer,
			},
		},
		{
			name: "unsupported kafka auth type in standalone mode is inert",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.KafkaAuthType = "kerberos"
				return s
			}(),
		},
		{
			name: "invalid service name rejected even in noop mode",
			specs: &EnvSpec{
				FederatedServiceName: "hook service",
				KafkaAuthType:        KafkaAuthTypeOAuthBearer,
			},
			wantErr: "invalid federated service configuration",
		},
		{
			name: "standalone missing grpc address rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCAddress = "   "
				return s
			}(),
			wantErr: "AUTHORIZATION_SERVICE_GRPC_ADDRESS is required",
		},
		{
			name: "standalone malformed grpc address rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCAddress = "localhost"
				return s
			}(),
			wantErr: "invalid AUTHORIZATION_SERVICE_GRPC_ADDRESS",
		},
		{
			name: "standalone non-numeric grpc port rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCAddress = "authz:abc"
				return s
			}(),
			wantErr: "invalid AUTHORIZATION_SERVICE_GRPC_ADDRESS",
		},
		{
			name: "standalone out-of-range grpc port rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCAddress = "authz:99999"
				return s
			}(),
			wantErr: "invalid AUTHORIZATION_SERVICE_GRPC_ADDRESS",
		},
		{
			name: "standalone zero grpc port rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCAddress = "authz:0"
				return s
			}(),
			wantErr: "invalid AUTHORIZATION_SERVICE_GRPC_ADDRESS",
		},
		{
			name: "standalone negative grpc port rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCAddress = "authz:-1"
				return s
			}(),
			wantErr: "invalid AUTHORIZATION_SERVICE_GRPC_ADDRESS",
		},
		{
			name: "standalone unix socket grpc address rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCAddress = "unix:/tmp/sock"
				return s
			}(),
			wantErr: "invalid AUTHORIZATION_SERVICE_GRPC_ADDRESS",
		},
		{
			name: "standalone missing service token url rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.ServiceTokenURL = ""
				return s
			}(),
			wantErr: "SERVICE_TOKEN_URL is required",
		},
		{
			name: "standalone malformed service token url rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.ServiceTokenURL = "ftp://hydra.example.com/token"
				return s
			}(),
			wantErr: "invalid SERVICE_TOKEN_URL",
		},
		{
			name: "standalone unparseable service token url rejected without echoing raw url",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.ServiceTokenURL = "https://user:super-secret@hydra.example.com:badport/oauth2/token"
				return s
			}(),
			wantErr:    "invalid SERVICE_TOKEN_URL",
			notWantErr: []string{"super-secret", "user:super-secret"},
		},
		{
			name: "standalone service token url with userinfo rejected without echoing secret",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.ServiceTokenURL = "https://svc-user:top-secret-pw@hydra.example.com/oauth2/token"
				return s
			}(),
			wantErr:    "must not contain userinfo",
			notWantErr: []string{"svc-user", "top-secret-pw"},
		},
		{
			name: "standalone service token url with username-only userinfo rejected without echoing userinfo",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.ServiceTokenURL = "https://bearer-secret-token@hydra.example.com/oauth2/token"
				return s
			}(),
			wantErr:    "must not contain userinfo",
			notWantErr: []string{"bearer-secret-token"},
		},
		{
			name: "standalone service token url with empty hostname rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.ServiceTokenURL = "http://:4444/oauth2/token"
				return s
			}(),
			wantErr: "invalid SERVICE_TOKEN_URL",
		},
		{
			name: "standalone scheme-less service token url with credentials rejected without echoing secret",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.ServiceTokenURL = "svc-user:top-secret-pw@hydra.example.com/oauth2/token"
				return s
			}(),
			wantErr:    "invalid SERVICE_TOKEN_URL",
			notWantErr: []string{"svc-user", "top-secret-pw"},
		},
		{
			name: "standalone missing client id rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.ServiceClientID = "  "
				return s
			}(),
			wantErr: "SERVICE_CLIENT_ID is required",
		},
		{
			name: "standalone missing client secret rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.ServiceClientSecret = ""
				return s
			}(),
			wantErr: "SERVICE_CLIENT_SECRET is required",
		},
		{
			name: "standalone non-positive timeout rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCTimeout = 0
				return s
			}(),
			wantErr: "AUTHORIZATION_SERVICE_GRPC_TIMEOUT must be positive",
		},
		{
			name: "standalone timeout exceeding upper bound rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCTimeout = 5*time.Minute + time.Second
				return s
			}(),
			wantErr: "AUTHORIZATION_SERVICE_GRPC_TIMEOUT must not exceed",
		},
		{
			name: "standalone non-positive workers rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCWorkers = -1
				return s
			}(),
			wantErr: "AUTHORIZATION_SERVICE_GRPC_WORKERS must be positive",
		},
		{
			name: "standalone workers exceeding upper bound rejected",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCWorkers = 65
				return s
			}(),
			wantErr: "AUTHORIZATION_SERVICE_GRPC_WORKERS must not exceed",
		},
		{
			name: "standalone accepts upper bound values",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.AuthorizationServiceGRPCAddress = "authz:65535"
				s.AuthorizationServiceGRPCTimeout = 5 * time.Minute
				s.AuthorizationServiceGRPCWorkers = 64
				return s
			}(),
		},
		{
			name: "standalone accepts http token url and trims whitespace",
			specs: func() *EnvSpec {
				s := validStandalone()
				s.PermissionsPublishingMode = "  STANDALONE \n"
				s.AuthorizationServiceGRPCAddress = " localhost:9091 "
				s.ServiceTokenURL = "http://localhost:4444/oauth2/token"
				s.AuthorizationServiceGRPCTimeout = 2 * time.Second
				return s
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.specs)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() unexpected error = %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected an error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.wantErr)
			}
			for _, forbidden := range tt.notWantErr {
				if strings.Contains(err.Error(), forbidden) {
					t.Errorf("error %q unexpectedly leaked %q", err.Error(), forbidden)
				}
			}
			if tt.targetErr != nil && !errors.Is(err, tt.targetErr) {
				t.Errorf("expected errors.Is match for %v, got %v", tt.targetErr, err)
			}
		})
	}
}

// TestValidateNil asserts that a nil configuration is not treated as invalid, leaving
// the caller's own sourcing error to surface instead of a misleading validation error.
func TestValidateNil(t *testing.T) {
	if err := Validate(nil); err != nil {
		t.Errorf("Validate(nil) = %v, want nil", err)
	}
}
