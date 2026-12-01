## Context

See `proposal.md` for motivation and scope. On `main`, `hook-service` derives `config.DeploymentMode` (`platform` or `standalone`) solely from whether `KAFKA_BROKERS` is non-empty, keeps `PermissionPublisherInterface`, `Operation`, `NoopPublisher`, and `PermissionPublisher` inside `internal/kafka/`, and wires the publisher into `pkg/groups.Service` in standby mode (no runtime CRUD callers yet).

`authorization-service#116` introduced `v1.PermissionIngestionService/IngestPermissionUpdate` over gRPC with Hydra JWT authentication, and `tenant-service#208` established the reference pattern for `PERMISSIONS_PUBLISHING_MODE` (`noop` | `platform` | `standalone`), `internal/permissions/`, and `internal/grpcutil/`.

## Goals / Non-Goals

**Goals:**
- Align `hook-service`'s publishing modes, configuration schema, gRPC publisher, and OAuth2 client-credentials dialing with `tenant-service#208`.
- Preserve `FEDERATED_SERVICE_NAME` (default `"hook-service"`, e.g. `"portal"`) as the single source of truth for `envelope.Service` (both active modes) and Kafka topic (`platform` mode).
- Support custom CA certificate files (`AUTHORIZATION_SERVICE_TLS_CA_FILE`, `SERVICE_TOKEN_CA_FILE`) in `standalone` mode, matching `hook-service`'s existing Kafka TLS/OAuth CA isolation pattern.
- Unify envelope construction (100-op chunking, OTel `correlation_id`, per-envelope `idempotency_key`) and `permission_events_total{result, stage}` metrics (counting envelopes) across Kafka and gRPC publishers.

**Non-Goals:**
- Adding runtime `Publish*` calls in `pkg/groups/service.go`.
- Refactoring `internal/kafka/sasl/` or modifying `KAFKA_OAUTH_*` / `KAFKA_TLS_*` behavior.
- Enforcing strict cross-envelope per-object ordering across concurrent gRPC workers (accepted risk matching `tenant-service#208`).
- Database schema modifications (none required).

## Architecture Overview

```mermaid
flowchart LR
    CMD["cmd/serve.go"] --> CFG["internal/config<br/>PERMISSIONS_PUBLISHING_MODE<br/>FEDERATED_SERVICE_NAME"]
    CFG --> STATUS["GET /api/v0/status<br/>{mode: noop|platform|standalone}"]
    CFG --> FAC["internal/permissions.NewPublisher"]
    FAC -->|noop| NOOP["permissions.NoopPublisher"]
    FAC -->|platform| KAF["internal/kafka.PermissionPublisher<br/>(Kafka + optional SASL/OAUTHBEARER)"]
    FAC -->|standalone| GRPC["permissions.GRPCPublisher<br/>(bounded queue 1024 + N workers)"]
    GRPC --> ENV["internal/permissions/envelope<br/>(Operation, BuildEnvelopes)"]
    KAF --> ENV
    GRPC --> UTIL["internal/grpcutil.Dial<br/>(Hydra OAuth2 PerRPCCredentials + retries + custom CA)"]
    KAF --> KT[("Kafka Topic:<br/>permissions.<federated_service_name>")]
    UTIL --> AS["authorization-service<br/>PermissionIngestionService/IngestPermissionUpdate"]
```

## Decisions

### 1. Explicit `PERMISSIONS_PUBLISHING_MODE` replacing broker-derived `DeploymentMode` with `PublishingMode`
- **Choice**:
  - Rename `config.DeploymentMode` (`ModePlatform`, `ModeStandalone`) to `config.PublishingMode` (`PublishingModeNoop`, `PublishingModePlatform`, `PublishingModeStandalone`) and add `PERMISSIONS_PUBLISHING_MODE` normalized via `strings.ToLower(strings.TrimSpace(...))` (empty or whitespace-only defaults to `PublishingModeNoop`). Provide `ParsePublishingMode(raw string) (PublishingMode, error)` returning an error for unrecognized values.
  - Update `GET /api/v0/status` to report `noop`, `platform`, or `standalone` directly.
- **Validation & scope parsing**:
  - `SERVICE_TOKEN_SCOPES` is stored as a `string` and split via `config.ParseScopes` (comma- or whitespace-separated, matching `tenant-service#208`).
  - In `standalone` mode, `Validate(specs)` rejects empty/whitespace-only or invalid `host:port` `AUTHORIZATION_SERVICE_GRPC_ADDRESS`, empty/whitespace-only or non-`http`/`https` `SERVICE_TOKEN_URL` (missing scheme or host), empty/whitespace-only `SERVICE_CLIENT_ID` / `SERVICE_CLIENT_SECRET`, and non-positive `AUTHORIZATION_SERVICE_GRPC_TIMEOUT` or `AUTHORIZATION_SERVICE_GRPC_WORKERS`.
  - In `config.Warnings(specs)`:
    - `noop`: warn on non-default `FEDERATED_SERVICE_NAME`; emit one aggregate warning if any Kafka setting (including `KAFKA_BROKERS`) is set, and one aggregate warning if any standalone gRPC/OAuth setting is set.
    - `platform`: keep existing Kafka TLS/SASL warnings; emit one aggregate warning if standalone gRPC/OAuth settings are set; no warning for default `FEDERATED_SERVICE_NAME`.
    - `standalone`: warn if `AUTHORIZATION_SERVICE_TLS_ENABLED=false` (plaintext bearer tokens), if `AUTHORIZATION_SERVICE_TLS_CA_FILE` is set while TLS is disabled, if `SERVICE_TOKEN_URL` uses `http://` (plaintext client secret / ignored `SERVICE_TOKEN_CA_FILE`), and one aggregate warning if Kafka settings (including `KAFKA_BROKERS`) are set; no warning for default `FEDERATED_SERVICE_NAME`.
- **Rationale**: Renaming `DeploymentMode` → `PublishingMode` forces a compile error at every existing caller that previously passed `ModeStandalone` to mean "disabled", preventing silent semantic bugs. Clean break avoids ambiguous fallback behavior when `KAFKA_BROKERS` is set without a mode.
- **Alternatives considered**:
  - Keeping `ModeStandalone` name while changing its semantics: rejected because stale test/call sites would compile silently with inverted behavior.
  - Keeping broker-derived fallback: rejected as unnecessary complexity for a clean break.

### 2. Acyclic package layout: `internal/permissions/envelope` + `internal/permissions` + `internal/grpcutil`
- **Choice**:
  - Create a zero-internal-dependency leaf package `internal/permissions/envelope` owning `Operation` and `BuildEnvelopes(ctx, serviceName, ops)` (`MaxOperationsPerEnvelope = 100`, `SchemaVersion = "1"`), while `EventRecorder` (`IncPermissionEvents(result, stage string, n int) error`) lives in `internal/monitoring`.
  - `BuildEnvelopes` splits operations into chunks of at most 100, sets `Service` to `FEDERATED_SERVICE_NAME`, attaches the active OTel trace ID as `CorrelationId` when valid, and preserves `hook-service`'s existing per-chunk `idempotency_key` format (`<subject>:<relation>:<object>:<op>:<messageID>` for single-op chunks; `<firstObject>:batch:<sha256[:16]>:<messageID>` for multi-op chunks, with a fresh UUID `messageID` per chunk). Each chunk's key is unique and stays identical across gRPC/Kafka retries.
  - Create `internal/permissions/` owning `Publisher`, `type Operation = envelope.Operation` (re-exported alias so external packages only import `internal/permissions`), `Config`, `NewPublisher(ctx, cfg, tracer, monitor, logger)` factory, `NoopPublisher`, `GRPCPublisher`, and sentinel errors `ErrPublisherClosed` and `ErrQueueFull`.
  - Keep `internal/kafka/` focused on the Kafka backend (`PermissionPublisher`, `NewKafkaWriter`, `tls.go`, `sasl/`), importing only `internal/permissions/envelope` (no cycle). Remove `internal/kafka/noop.go` and remove the empty-brokers noop branch from `kafka.NewPublisher` (returning an error if brokers are empty) so `permissions.NewPublisher` is the sole mode-selecting factory.
  - Keep `pkg/web/router.go` accepting the consumer-scoped `groups_api.PermissionPublisherInterface` (per `go-coding-standards` §5).
  - Create `internal/grpcutil/` matching `tenant-service#208`: `Credentials`, `TokenSource` (`oauth2/clientcredentials` with `AuthStyleInHeader`, explicit 5s HTTP timeout), single-flight token fetch coalescing tied to the publisher's root `drainCtx`, per-RPC `ctx.Done()` cancellation, unary `codes.Unauthenticated` cache-invalidation + single retry interceptor, and `Dial` (lazy `grpc.NewClient`, keepalive parameters matching `internal/tenants/grpc.go`, and gRPC service config with `waitForReady: true` and retries on `UNAVAILABLE` and `INTERNAL` up to 3 attempts with exponential backoff).
- **Rationale**: Follows `go-coding-standards` §3 (keep `cmd/` thin and backend construction in `internal/`) while completely eliminating the `internal/permissions` ↔ `internal/kafka` circular import.
- **Alternatives considered**:
  - Putting the mode-selecting factory in `cmd/`: rejected per `go-coding-standards` §3 (backend construction belongs in `internal/`).
  - Putting `GRPCPublisher` in `internal/kafka/`: rejected because gRPC publishing is unrelated to Kafka.
  - Reusing `internal/kafka/sasl/tokensource.go` for gRPC: rejected because `grpcutil` needs per-RPC `ctx.Done()` isolation, `codes.Unauthenticated` invalidation, and `oauth2.RetrieveError` → gRPC status mapping aligned with `tenant-service`.

### 3. Custom CA certificate support in `internal/grpcutil`
- **Choice**: Extend `grpcutil.DialConfig` and `grpcutil.TokenSourceConfig` with optional `TLSCAFile` (`AUTHORIZATION_SERVICE_TLS_CA_FILE`) and `TokenCAFile` (`SERVICE_TOKEN_CA_FILE`). When TLS is enabled (`TLSCAFile`) or `SERVICE_TOKEN_URL` uses `https://` (`TokenCAFile`), load PEM bytes into a dedicated `x509.NewCertPool()` with `tls.VersionTLS12` minimum (mirroring `internal/kafka/tls.go` and `internal/kafka/sasl/http.go`). When empty, fall back to system root CAs. When `AUTHORIZATION_SERVICE_TLS_ENABLED=false`, `TLSCAFile` is not loaded (unreadable file does not fail startup).
- **Rationale**: `hook-service` deployments already rely on dedicated CA files for internal PKI; supporting them now prevents a later breaking config gap and sets the pattern `tenant-service` will adopt.

### 4. Asynchronous `GRPCPublisher` worker pool, context ownership, and bounded shutdown drain
- **Choice**:
  - `cmd/serve.go` passes a cancellable root lifecycle context (no `context.Background()` inside `internal/`, complying with `AGENTS.md` §4.1) into `permissions.NewPublisher(ctx, ...)`. `GRPCPublisher` derives its internal `drainCtx, drainCancel := context.WithCancel(parentCtx)` and passes `drainCtx` to `grpcutil` for shared OAuth2 token fetches so `Close()` aborts in-flight token HTTP requests after the drain deadline.
  - `PublishWrite` / `PublishDelete` / `PublishOperations` return `nil` immediately for empty `ops`. Otherwise they build chunked envelopes (≤ 100 ops each) and enqueue them non-blockingly (`select { case ch <- item: default: drop }`) onto a single shared bounded channel (`1024` envelopes).
  - **Return-value contract on drop/closed**: `GRPCPublisher` returns `ErrPublisherClosed` when closed and `ErrQueueFull` (wrapping/reporting the count of chunks already enqueued if a multi-chunk batch hit capacity mid-way) when full, never blocking and incrementing `permission_events_total{result="failure", stage="write"}` for each dropped envelope. Note: `NoopPublisher` always returns `nil`, while closed `KafkaPublisher` returns `kafka-go`'s writer-closed error.
  - A pool of `AUTHORIZATION_SERVICE_GRPC_WORKERS` (default `5`) goroutines consumes the channel. Each worker derives its per-RPC context from `drainCtx` with the caller's OpenTelemetry `SpanContext` copied via `trace.ContextWithSpanContext(drainCtx, spanCtx)` and bounded by `AUTHORIZATION_SERVICE_GRPC_TIMEOUT` (default `5s`).
  - `closed` state and channel sends are guarded by `sync.RWMutex`; `Close()` is wrapped in `sync.Once`, marks closed, closes the queue channel, and enforces a `10s` total close budget (`8s` graceful drain + `2s` post-cancel worker-exit wait). If the `8s` graceful drain window expires, `Close()` calls `drainCancel()`, waits up to `2s` for worker goroutines to exit (draining/counting any un-sent envelopes as `delivery` errors), and then closes the gRPC `ClientConn`, returning any close error.
  - **Shutdown budget**: `cmd/serve.go` drains HTTP and gRPC servers in parallel (15s cap), then runs `defer publisher.Close()` (10s cap), then `dbClient.Close()` and `logger.Sync()` (~25s worst-case, fitting within Kubernetes' default 30s `terminationGracePeriodSeconds`). (`internal/tracing.Tracer` has no `Shutdown()` method in `hook-service`.)

### 5. Observability & Security
- **Metrics**: Add `IncPermissionEvents(result, stage string, n int) error` (backed by Prometheus `CounterVec` `permission_events_total{result, stage}`, counting **envelopes**) on `prometheus.Monitor`, adapted via `monitoring.EventRecorder` so mocks remain clean. Record `stage="write"` on enqueue drops/errors and `stage="delivery"` on RPC completion (by 1) and Kafka `Completion` callback (by `len(messages)`). Note that with Kafka `RequiredAcks=RequireNone`, Kafka `delivery/success` reflects socket write completion rather than broker ack. Retain existing `SetDependencyAvailability` on Kafka.
- **Tracing**: Start spans (`permissions.GRPCPublisher.PublishOperations` / worker delivery span) with `rpc.system=grpc`, `rpc.service=PermissionIngestionService`, and `permission.operation_count`.
- **Security**:
  - Redact `SERVICE_CLIENT_SECRET` in `EnvSpec.displayCopy()` (`String()` / `GoString()`).
  - Redact `SERVICE_CLIENT_SECRET` and raw bearer tokens from OAuth2 `RetrieveError` logs/errors using a wrapper struct that preserves `Unwrap()` (per `go-coding-standards` §6).
  - Enforce `MinVersion: tls.VersionTLS12` on both gRPC TLS and OAuth2 HTTP client TLS configs.
  - `PerRPCCredentials.RequireTransportSecurity()` returns `tlsEnabled`.
  - Map HTTP 400/401 `oauth2.RetrieveError` to `codes.Unauthenticated` and transient token fetch errors to `codes.Unavailable`.

## Risks / Trade-offs

- **[Accepted Risk] No cross-envelope per-object ordering guarantee in `standalone` gRPC mode**: Because `AUTHORIZATION_SERVICE_GRPC_WORKERS` (default `5`) workers consume from a single shared channel without object-key sharding (matching `tenant-service#208`), rapid back-to-back updates to the same tuple (e.g., `PublishWrite` immediately followed by `PublishDelete`) or chunks of a single large batch can arrive at Authorization Service out of order. → **Accepted trade-off**: Keeps the publisher simple and aligned with `tenant-service#208`; current `hook-service` publisher is in standby mode, and if strict per-object ordering is later required under Portal's model, workers can be sharded by object key hash without changing external configuration or specs.
- **[Risk] Breaking config change for existing `platform` deployments**: Deployments relying solely on `KAFKA_BROKERS` without `PERMISSIONS_PUBLISHING_MODE=platform` will start in `noop` mode (with a startup warning about ignored Kafka settings). → **Mitigation**: Document clearly in `README.md`, `start.sh`, `AGENTS.md`, and release notes; emit an explicit startup warning in `noop` mode when `KAFKA_BROKERS` or `KAFKA_*` settings are present.
- **[Risk] Bounded queue drops & partial multi-chunk enqueue under prolonged Authorization Service outage**: A 1024-envelope buffer (~102,400 operations max) drops new envelopes if `authorization-service` is unreachable longer than the queue can absorb, and a multi-chunk batch may partially enqueue before hitting `ErrQueueFull`. → **Mitigation**: Non-blocking drop protects service memory and request latency; drops are logged, reported via `ErrQueueFull`, and counted in `permission_events_total{result="failure", stage="write"}`.
- **[Risk] Plaintext bearer tokens / client secrets in local dev**: `AUTHORIZATION_SERVICE_TLS_ENABLED` defaults to `false` and `http://` `SERVICE_TOKEN_URL` is permitted for local dev ergonomics. → **Mitigation**: Emit explicit startup warnings whenever `standalone` mode runs with gRPC TLS disabled or an `http://` token URL.

## Migration Plan

1. Update deployment configuration/charms that publish to Kafka to set `PERMISSIONS_PUBLISHING_MODE=platform`.
2. For non-Kafka deployments, set `PERMISSIONS_PUBLISHING_MODE=standalone` with `AUTHORIZATION_SERVICE_GRPC_ADDRESS`, `SERVICE_TOKEN_URL`, `SERVICE_CLIENT_ID`, `SERVICE_CLIENT_SECRET` (and TLS/CA settings in production).
3. Update any monitoring checks inspecting `GET /api/v0/status` `mode` to expect `noop`, `platform`, or `standalone`.
4. Rollback: revert binary and remove `PERMISSIONS_PUBLISHING_MODE` env var (no database migrations involved).
