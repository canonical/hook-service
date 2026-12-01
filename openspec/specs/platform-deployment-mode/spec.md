## Purpose

Allow one `hook-service` build to serve multiple deployment topologies (`noop`, `platform`, and `standalone`) and federated service identities (such as `hook-service` or `portal`) via runtime configuration.

This capability settles three questions that do not depend on a future per-group authorization model: how a deployment selects its permission publishing transport, how it is told which identity and destination to use, and how an operator determines which mode a running instance is in. Under the current coarse-grained RBAC model, group management behavior is untouched and emits no runtime permission events in any mode.

Key decisions:

- **Explicit three-way publishing mode (`PERMISSIONS_PUBLISHING_MODE`)**: Mode is selected explicitly via `PERMISSIONS_PUBLISHING_MODE` with values `noop` (default, discarding publisher), `platform` (Kafka publisher), and `standalone` (Authorization Service gRPC publisher), aligning terminology with `authorization-service#116` and `tenant-service#208`. Alternative rejected: deriving mode from `KAFKA_BROKERS` presence, which conflated "publishing disabled" with `standalone` and could not represent three modes cleanly.
- **Single federated service identity (`FEDERATED_SERVICE_NAME`)**: A single configuration value determines `envelope.Service` in both `platform` and `standalone` modes and the Kafka topic (`permissions.<federated-service-name>`) in `platform` mode. Alternative rejected: independent values for identity and destination, which permits combinations that disagree and fail asynchronously inside Authorization Service.
- **Destination carried as publisher state**: Telemetry reports the derived destination rather than a fixed constant.
- **Mode-aware advisories**: Non-default federated service names in `noop` mode and inactive transport settings in any mode produce startup warnings without blocking startup. Using the default `hook-service` name in `platform` or `standalone` mode does not warn.
- **Operational reporting**: The active mode (`noop`, `platform`, or `standalone`) is reported at startup and on `GET /api/v0/status`.

Non-goals:

- Publishing runtime permission events for group creation, update, deletion, or membership changes.
- Defining Portal's group authorization model, route rules, or schema.
- Any change to group management behavior, API requests/responses (other than `GET /api/v0/status` `mode`), or stored data.
- Deriving or exposing group object naming.

Breaking changes:
- Mode selection is no longer derived from `KAFKA_BROKERS` presence. Deployments publishing to Kafka MUST set `PERMISSIONS_PUBLISHING_MODE=platform` alongside `KAFKA_BROKERS`.
- `GET /api/v0/status` now reports `"mode": "noop"` when permission publishing is disabled; `"standalone"` now denotes Authorization Service gRPC publishing.

## Requirements

### Requirement: Permission publishing mode configuration
**BREAKING**: Replaces broker-derived `DeploymentMode` (`platform` / `standalone`) with explicit `PERMISSIONS_PUBLISHING_MODE` (`PublishingMode`: `noop` default, `platform`, `standalone`) and updates `GET /api/v0/status` `mode` accordingly.

The system SHALL select the active permission publishing mode explicitly from `PERMISSIONS_PUBLISHING_MODE` supporting `noop` (default when unset or empty), `platform` (Kafka), and `standalone` (Authorization Service gRPC), and SHALL fail startup if an unrecognized mode or incomplete mode-specific configuration is provided.

#### Scenario: Default noop mode requires no external broker or listener
- **WHEN** `hook-service` starts with `PERMISSIONS_PUBLISHING_MODE` unset, empty, whitespace-only, or set to `noop` (case-insensitively with optional surrounding whitespace)
- **THEN** the active mode is `noop`
- **THEN** a discarding publisher is initialized without requiring Kafka or Authorization Service gRPC configuration
- **THEN** startup succeeds

#### Scenario: Mode value normalized case-insensitively
- **WHEN** `hook-service` starts with `PERMISSIONS_PUBLISHING_MODE` set with differing case or surrounding whitespace, such as `"  STANDALONE \n"` or `" Platform "`
- **THEN** the value is trimmed and lowercased and treated as the corresponding mode

#### Scenario: Platform mode active with valid Kafka configuration
- **WHEN** `hook-service` starts with `PERMISSIONS_PUBLISHING_MODE=platform` and valid `KAFKA_BROKERS` (and valid Kafka security settings if enabled)
- **THEN** the active mode is `platform`
- **THEN** the Kafka event publisher is initialized against the configured brokers and the derived destination `permissions.<federated-service-name>`
- **THEN** startup succeeds

#### Scenario: Standalone mode active with valid gRPC and OAuth2 configuration
- **WHEN** `hook-service` starts with `PERMISSIONS_PUBLISHING_MODE=standalone` and valid `AUTHORIZATION_SERVICE_GRPC_ADDRESS`, `SERVICE_TOKEN_URL`, `SERVICE_CLIENT_ID`, and `SERVICE_CLIENT_SECRET`
- **THEN** the active mode is `standalone`
- **THEN** the gRPC event publisher is initialized without requiring Kafka configuration
- **THEN** startup succeeds

#### Scenario: Unrecognized mode rejected at startup
- **WHEN** `hook-service` starts with an unrecognized `PERMISSIONS_PUBLISHING_MODE` value
- **THEN** startup fails with a configuration error identifying the invalid mode

#### Scenario: Missing or invalid mode-specific configuration rejected at startup
- **WHEN** `hook-service` starts with `PERMISSIONS_PUBLISHING_MODE=platform` and missing or malformed `KAFKA_BROKERS`, OR starts with `PERMISSIONS_PUBLISHING_MODE=standalone` and missing/whitespace-only/malformed `AUTHORIZATION_SERVICE_GRPC_ADDRESS` (not valid `host:port`), missing/whitespace-only/malformed `SERVICE_TOKEN_URL` (not a valid `http`/`https` URL with host), missing/whitespace-only `SERVICE_CLIENT_ID` or `SERVICE_CLIENT_SECRET`, or non-positive timeout/worker values
- **THEN** startup fails with a configuration error identifying the missing or invalid field
- **THEN** no partially initialized publisher is left in place

#### Scenario: No runtime group CRUD events published in any mode
- **WHEN** any group is created, updated, or deleted, or users are added to or removed from a group, in `noop`, `platform`, or `standalone` mode
- **THEN** no runtime permission event is published by group CRUD handlers under the coarse-grained RBAC model
- **THEN** the operation's behavior, response, and stored result are unchanged

### Requirement: Destination and declared identity derived from the federated service name
The system SHALL derive the declared event service identity (`envelope.Service`) in both `platform` and `standalone` modes, and the Kafka topic (`permissions.<federated-service-name>`) in `platform` mode, from a single configured `FEDERATED_SERVICE_NAME` value, so that identity and destination cannot be configured to disagree.

#### Scenario: Default federated service name
- **WHEN** no federated service name is configured
- **THEN** the name defaults to `hook-service`
- **THEN** in `platform` mode the Kafka destination is `permissions.hook-service` and the publisher declares its identity as `hook-service`
- **THEN** in `standalone` mode the publisher declares its identity as `hook-service`

#### Scenario: Portal federated service name
- **WHEN** the federated service name is configured as `portal`
- **THEN** in `platform` mode the Kafka destination is `permissions.portal` and the publisher declares its identity as `portal`
- **THEN** in `standalone` mode the publisher declares its identity as `portal`

#### Scenario: Empty federated service name rejected
- **WHEN** the federated service name is configured as an empty or whitespace-only value
- **THEN** startup fails with an error identifying the invalid name
- **THEN** no destination is derived from it

#### Scenario: Federated service name yielding an unusable destination rejected
- **WHEN** the federated service name contains characters that are not permitted in a destination name, or is long enough that the derived destination exceeds the maximum permitted length
- **THEN** startup fails with an error identifying the invalid name
- **THEN** the failure occurs at startup rather than asynchronously at the broker

#### Scenario: Name validated regardless of the active mode
- **WHEN** the federated service name is invalid in `noop`, `platform`, or `standalone` mode
- **THEN** startup still fails, because an invalid name is a configuration error whether or not the active mode consumes it

#### Scenario: Telemetry reports the configured destination
- **WHEN** a publish is attempted in `platform` mode
- **THEN** the trace span for that publish reports the derived topic destination
- **THEN** it does not report the default destination when a non-default federated service name is configured

### Requirement: Active mode reported to operators
The system SHALL report the active publishing mode (`noop`, `platform`, or `standalone`) at startup and on the status endpoint (`GET /api/v0/status`), so that the behavior of a running instance can be determined without access to its configuration.

#### Scenario: Noop mode reported
- **WHEN** `hook-service` starts in `noop` mode
- **THEN** the startup log states that `noop` mode is active and that permission event publishing is disabled
- **THEN** the status endpoint reports `mode` as `noop`

#### Scenario: Platform mode reported
- **WHEN** `hook-service` starts in `platform` mode
- **THEN** the startup log states that `platform` mode is active and names the federated service name, the derived destination, and the configured brokers
- **THEN** the status endpoint reports `mode` as `platform`

#### Scenario: Standalone mode reported
- **WHEN** `hook-service` starts in `standalone` mode
- **THEN** the startup log states that `standalone` mode is active and names the federated service name, the Authorization Service gRPC address, TLS status, timeout, and worker count
- **THEN** the status endpoint reports `mode` as `standalone`

#### Scenario: Reported mode matches the initialized publisher
- **WHEN** the status endpoint reports an active mode
- **THEN** that mode reflects the publisher selected at startup rather than a value read from the environment when the endpoint is served

### Requirement: Mode-aware startup configuration warnings
The system SHALL warn at startup when mode-irrelevant publisher settings are configured or when a non-default federated service name is configured in `noop` mode, and SHALL NOT warn for using the default federated service name in `platform` or `standalone` mode.

#### Scenario: Named deployment in noop mode warned
- **WHEN** `hook-service` starts in `noop` mode with a non-default federated service name
- **THEN** a warning is logged stating that a named deployment is configured while publishing is disabled
- **THEN** startup succeeds and the active mode is `noop`

#### Scenario: Default federated service name in active modes produces no name warning
- **WHEN** `hook-service` starts in `platform` or `standalone` mode with the default federated service name (`hook-service`)
- **THEN** no disagreement warning is logged for the federated service name

#### Scenario: Inactive transport settings warned once per inactive transport
- **WHEN** `hook-service` starts in `noop` mode with Kafka (`KAFKA_BROKERS` or `KAFKA_*`) and/or standalone gRPC (`AUTHORIZATION_SERVICE_*` / `SERVICE_*`) settings configured, OR in `platform` mode with standalone gRPC settings configured, OR in `standalone` mode with Kafka settings configured
- **THEN** one aggregate warning is logged per inactive transport group noting that those settings are ignored in the active mode
- **THEN** startup succeeds
