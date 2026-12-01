// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"net/url"
	"strings"
)

// Warnings returns operator advisories for a configuration that is valid but likely
// unintended. A warning never blocks startup; Validate owns that. The order is stable
// so startup logs and tests are deterministic.
//
// Advisories are mode-aware: settings that a mode cannot act on are reported once per
// inactive transport group, rather than as per-setting diagnostics that only make sense
// where the setting is actually consumed.
func Warnings(specs *EnvSpec) []string {
	if specs == nil {
		return nil
	}

	mode, err := specs.PublishingMode()
	if err != nil {
		return nil
	}

	switch mode {
	case PublishingModeNoop:
		return noopWarnings(specs)
	case PublishingModePlatform:
		return platformWarnings(specs)
	case PublishingModeStandalone:
		return standaloneWarnings(specs)
	default:
		return nil
	}
}

// noopWarnings reports settings that noop mode will never act on because permission
// publishing is disabled.
func noopWarnings(specs *EnvSpec) []string {
	var warnings []string

	if specs.FederatedServiceName != "" && specs.FederatedServiceName != DefaultFederatedServiceName {
		warnings = append(warnings, fmt.Sprintf(
			"Federated service name %q is configured while running in %s mode; permission event publishing is disabled",
			specs.FederatedServiceName, PublishingModeNoop,
		))
	}

	if specs.hasKafkaSettings() {
		warnings = append(warnings, fmt.Sprintf(
			"Kafka settings are configured but ignored while running in %s mode; permission event publishing is disabled",
			PublishingModeNoop,
		))
	}

	if specs.hasStandaloneSettings() {
		warnings = append(warnings, fmt.Sprintf(
			"Standalone gRPC/OAuth2 settings are configured but ignored while running in %s mode; permission event publishing is disabled",
			PublishingModeNoop,
		))
	}

	return warnings
}

// platformWarnings reports Kafka broker security settings that are contradictory or
// weaken transport protection, plus any ignored standalone gRPC settings.
func platformWarnings(specs *EnvSpec) []string {
	var warnings []string

	if specs.hasStandaloneSettings() {
		warnings = append(warnings, fmt.Sprintf(
			"Standalone gRPC/OAuth2 settings are configured but ignored while running in %s mode",
			PublishingModePlatform,
		))
	}

	if specs.KafkaTLSEnabled {
		if specs.KafkaTLSInsecureSkipVerify {
			warnings = append(warnings,
				"Kafka broker TLS certificate verification is disabled (KAFKA_TLS_INSECURE_SKIP_VERIFY=true); broker certificates will not be validated")
		}
		return warnings
	}

	if NormalizeKafkaAuthType(specs.KafkaAuthType) == KafkaAuthTypeOAuthBearer {
		warnings = append(warnings,
			"Kafka SASL/OAUTHBEARER authentication is enabled without TLS (KAFKA_TLS_ENABLED=false); OAuth tokens will be transmitted in plaintext (SASL_PLAINTEXT)")
	}
	if strings.TrimSpace(specs.KafkaTLSCAFile) != "" {
		warnings = append(warnings,
			"KAFKA_TLS_CA_FILE is configured but KAFKA_TLS_ENABLED is false; broker TLS is disabled and the CA file will be ignored")
	}
	if specs.KafkaTLSInsecureSkipVerify {
		warnings = append(warnings,
			"KAFKA_TLS_INSECURE_SKIP_VERIFY is enabled but KAFKA_TLS_ENABLED is false; broker TLS is disabled and this setting will be ignored")
	}

	return warnings
}

// standaloneWarnings reports gRPC/OAuth2 transport security advisories and any ignored
// Kafka settings.
func standaloneWarnings(specs *EnvSpec) []string {
	var warnings []string

	if specs.hasKafkaSettings() {
		warnings = append(warnings, fmt.Sprintf(
			"Kafka settings are configured but ignored while running in %s mode",
			PublishingModeStandalone,
		))
	}

	if !specs.AuthorizationServiceTLSEnabled {
		warnings = append(warnings,
			"Authorization Service gRPC TLS is disabled (AUTHORIZATION_SERVICE_TLS_ENABLED=false); bearer tokens will be transmitted in plaintext")
		if strings.TrimSpace(specs.AuthorizationServiceTLSCAFile) != "" {
			warnings = append(warnings,
				"AUTHORIZATION_SERVICE_TLS_CA_FILE is configured but AUTHORIZATION_SERVICE_TLS_ENABLED is false; gRPC TLS is disabled and the CA file will be ignored")
		}
	}

	if tokenURL := strings.TrimSpace(specs.ServiceTokenURL); tokenURL != "" {
		if parsed, err := url.Parse(tokenURL); err == nil && strings.EqualFold(parsed.Scheme, "http") {
			if strings.TrimSpace(specs.ServiceTokenCAFile) != "" {
				warnings = append(warnings,
					"SERVICE_TOKEN_URL uses plaintext http://; OAuth2 client credentials will be transmitted in plaintext and SERVICE_TOKEN_CA_FILE will be ignored")
			} else {
				warnings = append(warnings,
					"SERVICE_TOKEN_URL uses plaintext http://; OAuth2 client credentials will be transmitted in plaintext")
			}
		}
	}

	return warnings
}
