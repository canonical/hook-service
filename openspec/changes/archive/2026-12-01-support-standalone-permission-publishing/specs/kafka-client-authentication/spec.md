## MODIFIED Requirements

### Requirement: Kafka client configuration schema and validation
The system SHALL validate Kafka authentication and encryption environment variables at startup when `PERMISSIONS_PUBLISHING_MODE=platform` is active.

#### Scenario: Valid OAuthBearer configuration
- **WHEN** `PERMISSIONS_PUBLISHING_MODE=platform`, `KAFKA_BROKERS` is configured, `KAFKA_AUTH_TYPE=oauthbearer`, and valid `KAFKA_OAUTH_TOKEN_URL`, `KAFKA_OAUTH_CLIENT_ID`, and `KAFKA_OAUTH_CLIENT_SECRET` are provided
- **THEN** startup validation succeeds and the authenticated transport is initialized

#### Scenario: Missing required OAuthBearer credentials
- **WHEN** `PERMISSIONS_PUBLISHING_MODE=platform`, `KAFKA_AUTH_TYPE=oauthbearer`, and any of `KAFKA_OAUTH_TOKEN_URL`, `KAFKA_OAUTH_CLIENT_ID`, or `KAFKA_OAUTH_CLIENT_SECRET` is missing or empty
- **THEN** startup validation fails immediately with an error detailing the missing configuration parameters

#### Scenario: Unauthenticated default mode
- **WHEN** `PERMISSIONS_PUBLISHING_MODE=platform` and `KAFKA_AUTH_TYPE` is unset or set to `none`
- **THEN** startup validation succeeds and the publisher operates with unauthenticated transport

#### Scenario: Kafka validation bypassed in noop and standalone modes
- **WHEN** `hook-service` starts in `noop` mode or in `standalone` (gRPC) mode
- **THEN** Kafka security validation is bypassed and startup proceeds according to the active mode
- **THEN** startup succeeds even when `KAFKA_AUTH_TYPE=oauthbearer` is set without credentials, or an unsupported Kafka authentication type is set

#### Scenario: Unsupported authentication type in platform mode
- **WHEN** `PERMISSIONS_PUBLISHING_MODE=platform` and `KAFKA_AUTH_TYPE` is set to a value other than `none` or `oauthbearer`
- **THEN** startup validation fails immediately with an error naming the unsupported authentication type

#### Scenario: Authentication type matched case-insensitively
- **WHEN** `PERMISSIONS_PUBLISHING_MODE=platform` and `KAFKA_AUTH_TYPE` is set with differing case or surrounding whitespace, such as `"  OAUTHBEARER \n"`
- **THEN** the value is normalized and treated as the corresponding supported authentication type

### Requirement: Startup advisories for Kafka settings that will be ignored
The system SHALL report, at startup and without blocking it, Kafka authentication and TLS settings that the active mode will not act on or that weaken transport protection.

#### Scenario: Kafka security settings configured in noop or standalone mode
- **WHEN** `hook-service` starts in `noop` or `standalone` (gRPC) mode with any Kafka broker, authentication, or TLS setting configured away from its default
- **THEN** exactly one advisory covers them collectively, recording that Kafka settings are configured but ignored in the active mode
- **THEN** the per-setting Kafka TLS diagnostics are not reported, because no broker connection is attempted

#### Scenario: OAUTHBEARER configured without TLS
- **WHEN** `PERMISSIONS_PUBLISHING_MODE=platform`, `KAFKA_AUTH_TYPE=oauthbearer`, and `KAFKA_TLS_ENABLED=false`
- **THEN** an advisory records that OAuth tokens will be transmitted in plaintext over `SASL_PLAINTEXT`
- **THEN** startup succeeds

#### Scenario: Broker CA file configured with TLS disabled
- **WHEN** `PERMISSIONS_PUBLISHING_MODE=platform`, `KAFKA_TLS_CA_FILE` is set, and `KAFKA_TLS_ENABLED=false`
- **THEN** an advisory records that broker TLS is disabled and the CA file will be ignored
- **THEN** the unreadable or unparsable CA file does not fail startup, because it is never loaded

#### Scenario: Skip verify configured with TLS disabled
- **WHEN** `PERMISSIONS_PUBLISHING_MODE=platform`, `KAFKA_TLS_INSECURE_SKIP_VERIFY=true`, and `KAFKA_TLS_ENABLED=false`
- **THEN** an advisory records that broker TLS is disabled and the setting will be ignored

#### Scenario: Fully consistent security configuration
- **WHEN** `PERMISSIONS_PUBLISHING_MODE=platform`, `KAFKA_TLS_ENABLED=true`, certificate verification is enabled, and the authentication type is supported with complete credentials
- **THEN** no Kafka authentication or TLS advisory is reported
