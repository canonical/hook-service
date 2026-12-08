## Purpose

Enable `hook-service` to publish `PermissionUpdateEnvelope` messages directly to the Authorization Service `PermissionIngestionService/IngestPermissionUpdate` gRPC endpoint in `standalone` mode without requiring a Kafka broker, authenticated via Ory Hydra OAuth2 client-credentials bearer tokens.

Goals:
- Support non-Kafka standalone deployments aligned with `authorization-service#116` and `tenant-service#208`.
- Keep permission publishing asynchronous and non-blocking so gRPC latency or token endpoint stalls never impact request latency.
- Support custom CA truststores for both the Authorization Service gRPC endpoint and the OAuth2 token endpoint.
- Preserve standby operation (wired into application lifecycle and `groups.Service` without emitting runtime events from group CRUD under coarse-grained RBAC).

Non-goals:
- Adding runtime `Publish*` calls to group CRUD handlers.
- Replacing or altering Kafka (`platform`) publishing or `KAFKA_OAUTH_*` authentication.
- Guaranteeing strict cross-envelope per-object ordering across concurrent gRPC workers (accepted risk matching `tenant-service#208`).

Key decisions:
- **Explicit three-way mode (`PERMISSIONS_PUBLISHING_MODE`)**: Uses `noop` (default), `platform`, and `standalone` to align with `tenant-service` and `authorization-service`. Alternative rejected: deriving mode from `KAFKA_BROKERS` and `AUTHORIZATION_SERVICE_GRPC_ADDRESS` presence, which creates ambiguous dual-configured states.
- **Dedicated `SERVICE_*` OAuth2 credentials**: Uses `SERVICE_TOKEN_URL`, `SERVICE_CLIENT_ID`, `SERVICE_CLIENT_SECRET`, `SERVICE_TOKEN_SCOPES`, and `SERVICE_TOKEN_CA_FILE` alongside `AUTHORIZATION_SERVICE_*` gRPC settings, matching `tenant-service` and `sso-service` while leaving `KAFKA_OAUTH_*` untouched. Alternative rejected: overloading `KAFKA_OAUTH_*`, which couples Kafka-specific audience settings to gRPC ingestion.
- **Bounded async worker pool with single shared queue**: Non-blocking enqueue onto a bounded channel (1024 envelopes) drained by configurable workers (default 5) with a bounded 10s shutdown close budget (8s graceful drain + 2s post-cancel worker-exit wait). Alternative rejected: synchronous RPCs on the request path (adds latency and failure coupling) or per-object sharded queues (unnecessary complexity; cross-envelope ordering is an accepted non-guarantee).
- **Custom CA support ahead of `tenant-service`**: `AUTHORIZATION_SERVICE_TLS_CA_FILE` and `SERVICE_TOKEN_CA_FILE` load isolated `x509.CertPool` truststores with TLS 1.2 minimum, matching `hook-service`'s existing Kafka TLS/OAuth CA conventions.

Breaking changes: None introduced by this capability itself (mode migration breaking changes are documented in `platform-deployment-mode`).

## ADDED Requirements

### Requirement: Standalone gRPC permission publishing with OAuth2 bearer authentication
In `standalone` mode, the system SHALL asynchronously dispatch `PermissionUpdateEnvelope` messages to the Authorization Service `PermissionIngestionService/IngestPermissionUpdate` gRPC endpoint, authenticating every outgoing RPC with an OAuth2 client-credentials bearer JWT in the `authorization` request metadata header and automatically refreshing tokens before expiry.

#### Scenario: Outgoing gRPC permission update includes valid Bearer JWT
- **WHEN** a write, delete, or batch permission publish is invoked in `standalone` mode
- **THEN** the call returns immediately without blocking on network transmission
- **THEN** a background worker obtains a bearer access token via the OAuth2 client-credentials flow, attaches it in the outgoing gRPC `authorization` metadata header using the `Bearer` scheme, and invokes `IngestPermissionUpdate` with `service` set to the configured federated service name

#### Scenario: Empty operation batch is a no-op
- **WHEN** a batch publish is invoked with zero operations
- **THEN** the call returns without error and enqueues no envelopes

#### Scenario: Valid OAuth2 access token is reused and refreshed on expiry or authentication rejection
- **WHEN** multiple envelopes are dispatched while the cached access token remains valid
- **THEN** the system reuses the cached token without re-querying the token endpoint
- **THEN** when the cached token expires or Authorization Service responds with `Unauthenticated`, the system invalidates the cached token, fetches a fresh token automatically, and retries an `Unauthenticated` RPC once with the fresh token

#### Scenario: Concurrent token fetches are coalesced and respect per-RPC deadlines
- **WHEN** multiple workers concurrently require a fresh OAuth2 token
- **THEN** the system coalesces concurrent fetches onto a single in-flight token request bound to the publisher lifecycle
- **THEN** if an RPC context expires before the token request completes, that RPC fails promptly with its context error without cancelling the shared fetch for other waiters

#### Scenario: Large operation batches are chunked into bounded envelopes with trace correlation
- **WHEN** a batch publish is called with more than 100 operations
- **THEN** the system splits the operations into multiple `PermissionUpdateEnvelope` messages of at most 100 operations each
- **THEN** each envelope carries the active trace ID as `correlation_id` when tracing context is present, a unique `message_id`, and a per-envelope `idempotency_key` preserved across retries

#### Scenario: Transient gRPC failures are retried safely
- **WHEN** `IngestPermissionUpdate` returns `Unavailable` or `Internal`
- **THEN** the gRPC client retries the RPC with exponential backoff up to 3 total attempts while preserving the same `idempotency_key`

#### Scenario: Lazy connection allows startup when Authorization Service is temporarily unreachable
- **WHEN** `hook-service` starts in `standalone` mode while Authorization Service is not yet reachable
- **THEN** startup succeeds without blocking on an initial network dial, and worker RPCs connect and retry when envelopes are dispatched

#### Scenario: Full queue or closed publisher drops envelopes non-blockingly and reports error
- **WHEN** the bounded in-memory envelope queue is full or the publisher is closed
- **THEN** the publish call does not block, stops enqueueing remaining chunks, returns an error identifying the closed or full-queue condition (reporting partial enqueue count if earlier chunks of a multi-chunk batch were already queued), and records failed envelope writes in `permission_events_total`

#### Scenario: Pending gRPC permission updates are flushed on shutdown
- **WHEN** the publisher is closed during service shutdown (`SIGTERM`/`SIGINT`) in `standalone` mode
- **THEN** the system stops accepting new envelopes, closes within a bounded 10-second total budget by draining queued envelopes across workers for up to 8 seconds, cancels remaining in-flight RPCs and token requests if the graceful drain window expires, waits up to 2 seconds for workers to exit, records any un-drained envelopes as delivery errors, and closes the underlying gRPC connection
- **THEN** closing an already closed publisher completes without error

### Requirement: Standalone gRPC TLS and custom CA configuration
The system SHALL support configuring TLS and dedicated CA certificate files for both the Authorization Service gRPC connection (`AUTHORIZATION_SERVICE_TLS_ENABLED`, `AUTHORIZATION_SERVICE_TLS_CA_FILE`) and the OAuth2 token endpoint (`SERVICE_TOKEN_CA_FILE`), and SHALL warn when credentials or bearer tokens are sent over plaintext.

#### Scenario: TLS enabled with custom CA certificate files
- **WHEN** `hook-service` starts in `standalone` mode with `AUTHORIZATION_SERVICE_TLS_ENABLED=true`, `AUTHORIZATION_SERVICE_TLS_CA_FILE`, and `SERVICE_TOKEN_CA_FILE` pointing to valid PEM files
- **THEN** the gRPC connection and OAuth2 token HTTP client each validate server certificates against their respective dedicated CA certificate pools with a minimum TLS version of 1.2

#### Scenario: Unreadable or invalid CA certificate file fails startup
- **WHEN** `hook-service` starts in `standalone` mode with `AUTHORIZATION_SERVICE_TLS_CA_FILE` (when TLS is enabled) or `SERVICE_TOKEN_CA_FILE` (when `SERVICE_TOKEN_URL` uses `https://`) pointing to a missing, unreadable, or invalid PEM file
- **THEN** publisher initialization fails at startup with an error identifying the offending CA file

#### Scenario: Plaintext gRPC emits startup security warning
- **WHEN** `hook-service` starts in `standalone` mode with `AUTHORIZATION_SERVICE_TLS_ENABLED=false`
- **THEN** a startup warning is logged noting that bearer tokens will be transmitted over plaintext gRPC
- **THEN** startup succeeds

#### Scenario: Plaintext OAuth2 token URL emits startup security warning
- **WHEN** `hook-service` starts in `standalone` mode with an `http://` `SERVICE_TOKEN_URL`
- **THEN** a startup warning is logged noting that OAuth2 client credentials will be transmitted in plaintext (and that `SERVICE_TOKEN_CA_FILE` is ignored if set)
- **THEN** startup succeeds

#### Scenario: CA file configured while gRPC TLS is disabled emits warning
- **WHEN** `hook-service` starts in `standalone` mode with `AUTHORIZATION_SERVICE_TLS_ENABLED=false` and `AUTHORIZATION_SERVICE_TLS_CA_FILE` set
- **THEN** a startup warning is logged noting that the gRPC CA file is ignored while TLS is disabled
- **THEN** an unreadable or unparsable `AUTHORIZATION_SERVICE_TLS_CA_FILE` does not fail startup, because it is never loaded
- **THEN** startup succeeds

### Requirement: Standalone credential protection
The system SHALL protect OAuth2 client secrets and bearer tokens from leaking in configuration dumps, logs, and error messages.

#### Scenario: Client secret redacted in logged configuration
- **WHEN** service configuration is formatted for debug logging
- **THEN** `SERVICE_CLIENT_SECRET` is masked and never written in plaintext

#### Scenario: OAuth2 authentication failures do not leak secrets or raw tokens
- **WHEN** the OAuth2 token endpoint rejects client credentials or returns an error response
- **THEN** the error logged or returned does not contain `SERVICE_CLIENT_SECRET` or raw bearer tokens while preserving error unwrapping for callers

### Requirement: Permission publishing telemetry
The system SHALL emit Prometheus counters (`permission_events_total` labeled by `result` and `stage`, counting envelopes) and OpenTelemetry trace spans for `standalone` gRPC publishing.

#### Scenario: Delivery outcome increments permission event counter
- **WHEN** a background worker finishes dispatching an envelope over gRPC
- **THEN** the system increments `permission_events_total{result="success", stage="delivery"}` by 1 on success or `permission_events_total{result="failure", stage="delivery"}` by 1 on failure

#### Scenario: Publish records OpenTelemetry gRPC span attributes
- **WHEN** a permission update is published and delivered in `standalone` mode
- **THEN** trace spans record the gRPC target service and operation count
