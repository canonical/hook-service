## Why

`authorization-service` introduces a `standalone` ingestion mode exposing `PermissionIngestionService/IngestPermissionUpdate` over gRPC authenticated via Ory Hydra JWTs (`canonical/authorization-service#116`). To support deployments without Kafka and stay aligned with `tenant-service` (`canonical/tenant-service#208`), `hook-service` needs configurable `noop`, `platform` (Kafka), and `standalone` (gRPC) permission publishing modes (`canonical/hook-service#405`).

## What Changes

- **BREAKING**: Replace broker-derived `DeploymentMode` (`platform` / `standalone`) with explicit `PERMISSIONS_PUBLISHING_MODE` (`PublishingMode`: `noop` default, `platform` Kafka, `standalone` Authorization Service gRPC). Fail fast on unrecognized modes or incomplete mode-specific configuration.
- **BREAKING**: Update `GET /api/v0/status` `mode` field to report `noop`, `platform`, or `standalone` matching the initialized publisher.
- Preserve `FEDERATED_SERVICE_NAME` (default `"hook-service"`) for `envelope.Service` in both active modes, and drop the false-positive warning for using the default name in active modes.
- Add `standalone` gRPC and Hydra OAuth2 client-credentials configuration mirroring `tenant-service` (`AUTHORIZATION_SERVICE_GRPC_ADDRESS`, `AUTHORIZATION_SERVICE_GRPC_TIMEOUT`, `AUTHORIZATION_SERVICE_GRPC_WORKERS`, `AUTHORIZATION_SERVICE_TLS_ENABLED`, `SERVICE_TOKEN_URL`, `SERVICE_CLIENT_ID`, `SERVICE_CLIENT_SECRET`, `SERVICE_TOKEN_SCOPES`) plus custom CA support (`AUTHORIZATION_SERVICE_TLS_CA_FILE`, `SERVICE_TOKEN_CA_FILE`).
- Extract acyclic `internal/permissions/envelope` (shared 100-op chunking, OTel `correlation_id`, `EventRecorder`), `internal/permissions` (`NewPublisher`, `NoopPublisher`, `GRPCPublisher`), and `internal/grpcutil` (Hydra OAuth2 dialing + custom CA).

## Capabilities

### New Capabilities
- `standalone-grpc-permission-publishing`: Asynchronous gRPC permission publishing to Authorization Service with Hydra OAuth2 client-credentials bearer authentication, custom CA support, retries, and graceful shutdown drain.

### Modified Capabilities
- `platform-deployment-mode`: Explicit `PERMISSIONS_PUBLISHING_MODE` (`noop`, `platform`, `standalone`), updated `/api/v0/status` mode values, and revised startup warning rules.
- `authorization-service-kafka-permission-pipeline`: Select Kafka publisher via `PERMISSIONS_PUBLISHING_MODE=platform`, sharing 100-op chunking, `correlation_id`, and `permission_events_total` metrics.
- `kafka-client-authentication`: Trigger Kafka security validation and per-setting advisories on `PERMISSIONS_PUBLISHING_MODE=platform` rather than bare `KAFKA_BROKERS` presence.

## Non-goals

- Emitting runtime permission events from group CRUD handlers in `pkg/groups` (standby under coarse-grained RBAC).
- Changing `KAFKA_OAUTH_*` or `KAFKA_TLS_*` configuration.
- Backward-compatibility fallback from bare `KAFKA_BROKERS` to `platform` mode.

## Success Metrics

- `hook-service` starts cleanly in `noop`, `platform`, and `standalone` modes and rejects invalid/incomplete configurations at startup.
- Integration tests verify authenticated gRPC envelope delivery with live Hydra tokens and custom CA TLS.
- Zero regression on existing Kafka tests; `go test -race ./...` passes cleanly.

## Impact

- Affected packages: `internal/config`, `internal/permissions` (new), `internal/permissions/envelope` (new), `internal/grpcutil` (new), `internal/kafka`, `internal/monitoring/prometheus`, `pkg/groups`, `pkg/hooks`, `pkg/authorization`, `pkg/authentication`, `pkg/status`, `pkg/web`, `cmd`, `tests/e2e`.
- Dependencies: bump `github.com/canonical/authorization-service` to include `PermissionIngestionService` gRPC stubs.
