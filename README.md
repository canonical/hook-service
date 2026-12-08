# Hook Service

[![CI](https://github.com/canonical/hook-service/actions/workflows/ci.yaml/badge.svg)](https://github.com/canonical/hook-service/actions/workflows/ci.yaml)
[![codecov](https://codecov.io/gh/canonical/hook-service/graph/badge.svg?token=YOUR_TOKEN)](https://codecov.io/gh/canonical/hook-service)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/canonical/hook-service/badge)](https://securityscorecards.dev/viewer/?platform=github.com&org=canonical&repo=hook-service)
[![pre-commit](https://img.shields.io/badge/pre--commit-enabled-brightgreen?logo=pre-commit)](https://github.com/pre-commit/pre-commit)
[![Conventional Commits](https://img.shields.io/badge/Conventional%20Commits-1.0.0-%23FE5196?logo=conventionalcommits&logoColor=white)](https://conventionalcommits.org)
[![GitHub Release](https://img.shields.io/github/v/release/canonical/hook-service)](https://github.com/canonical/hook-service/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/canonical/hook-service.svg)](https://pkg.go.dev/github.com/canonical/hook-service)

This is the Canonical Identity Platform Hook Service used for handling Hydra Hooks and managing groups. It integrates with Ory Kratos for identity management, Ory Hydra for OAuth2/OIDC flows, and OpenFGA for fine-grained authorization. User group data is stored locally in PostgreSQL and can be bulk-imported from external sources (e.g. Salesforce) via the CLI.

## Environment Variables

The application is configured via environment variables.

| Variable | Description | Default |
|----------|-------------|---------|
| `OTEL_GRPC_ENDPOINT` | OTel gRPC endpoint for traces | |
| `OTEL_HTTP_ENDPOINT` | OTel HTTP endpoint for traces | |
| `TRACING_ENABLED` | Enable tracing | `true` |
| `LOG_LEVEL` | Log level (`debug`, `info`, `warn`, `error`) | `error` |
| `DEBUG` | Enable debug mode | `false` |
| `PORT` | HTTP server port | `8080` |
| `GRPC_PORT` | Native gRPC server port for internal groups mapping API | `9090` |
| `GRPC_MAX_CONCURRENT_STREAMS` | Max concurrent streams allowed per gRPC connection | `100` |
| `API_TOKEN` | Token for API authentication | |
| `OPENFGA_API_SCHEME` | OpenFGA API scheme | |
| `OPENFGA_API_HOST` | OpenFGA API host | |
| `OPENFGA_API_TOKEN` | OpenFGA API token | |
| `OPENFGA_STORE_ID` | OpenFGA store ID | |
| `OPENFGA_AUTHORIZATION_MODEL_ID` | OpenFGA authorization model ID | |
| `AUTHORIZATION_ENABLED` | Enable authorization middleware | `false` |
| `OPENFGA_WORKERS_TOTAL` | Total OpenFGA workers | `150` |
| `HOOK_MAX_CONCURRENT` | Max concurrent token hook requests processed by the worker pool | `150` |
| `AUTHENTICATION_ENABLED` | Enable JWT authentication for Groups/Authz APIs | `true` |
| `AUTHENTICATION_ISSUER` | Expected JWT issuer (e.g., `https://auth.example.com`) | |
| `AUTHENTICATION_JWKS_URL` | Optional explicit JWKS URL (overrides OIDC discovery) | |
| `AUTHENTICATION_ALLOWED_SUBJECTS` | Comma-separated list of allowed JWT subjects | |
| `AUTHENTICATION_REQUIRED_SCOPE` | Required scope for access (e.g., `hook-service:admin`) | |
| `DSN` | Database connection string (Required) | |
| `DB_MAX_CONNS` | Max DB connections | `25` |
| `DB_MIN_CONNS` | Min DB connections | `2` |
| `DB_MAX_CONN_LIFETIME` | Max DB connection lifetime | `1h` |
| `DB_MAX_CONN_IDLE_TIME` | Max DB connection idle time | `30m` |
| `REPLICA_DSN` | Replica database connection string (empty = primary-only) | |
| `REPLICA_DB_MAX_CONNS` | Max replica pool connections | `25` |
| `REPLICA_DB_MIN_CONNS` | Min replica pool connections | `2` |
| `REPLICA_DB_MAX_CONN_LIFETIME` | Max replica connection lifetime | `1h` |
| `REPLICA_DB_MAX_CONN_IDLE_TIME` | Max replica connection idle time | `30m` |
| `MAX_REPLICA_LAG_MS` | Max replication lag before falling back to primary | `1000` |
| `REPLICA_POOL_SIZE_MULTIPLIER` | Multiplier for sizing replica pool relative to primary pool | `1.0` |
| `PERMISSIONS_PUBLISHING_MODE` | Permission event publishing mode: `noop` (disabled), `platform` (Kafka), or `standalone` (Authorization Service gRPC) | `noop` |
| `KAFKA_BROKERS` | Comma-separated Kafka broker addresses (required when `PERMISSIONS_PUBLISHING_MODE=platform`) | |
| `FEDERATED_SERVICE_NAME` | This deployment's identity as known to Authorization Service. Derives the permission topic (`permissions.<name>`) in `platform` mode and the identity declared in each event in `platform` and `standalone` modes | `hook-service` |
| `KAFKA_AUTH_TYPE` | Kafka authentication mechanism: `none` or `oauthbearer` | `none` |
| `KAFKA_OAUTH_TOKEN_URL` | Ory Hydra OAuth2 token endpoint URL (required when `KAFKA_AUTH_TYPE=oauthbearer`) | |
| `KAFKA_OAUTH_CLIENT_ID` | OAuth2 client ID registered in Ory Hydra (required when `KAFKA_AUTH_TYPE=oauthbearer`) | |
| `KAFKA_OAUTH_CLIENT_SECRET` | OAuth2 client secret for Hydra authentication (required when `KAFKA_AUTH_TYPE=oauthbearer`) | |
| `KAFKA_OAUTH_SCOPES` | Comma-separated OAuth2 scopes requested from Hydra | |
| `KAFKA_OAUTH_AUDIENCE` | Target audience claim in the OAuth token, validated by Kafka | `kafka` |
| `KAFKA_OAUTH_CA_FILE` | Path to custom PEM CA certificate file for validating Ory Hydra TLS (defaults to system truststore) | |
| `KAFKA_TLS_ENABLED` | Enable TLS encryption on Kafka broker connections, required for `SASL_SSL` | `false` |
| `KAFKA_TLS_CA_FILE` | Path to custom PEM CA certificate file for validating Kafka broker TLS (defaults to system truststore) | |
| `KAFKA_TLS_INSECURE_SKIP_VERIFY` | Insecurely skip Kafka broker TLS certificate verification (testing only) | `false` |
| `AUTHORIZATION_SERVICE_GRPC_ADDRESS` | Authorization Service gRPC ingestion address `host:port` (required when `PERMISSIONS_PUBLISHING_MODE=standalone`) | |
| `AUTHORIZATION_SERVICE_GRPC_TIMEOUT` | Per-RPC timeout for gRPC permission ingestion calls | `5s` |
| `AUTHORIZATION_SERVICE_GRPC_WORKERS` | Concurrent background worker goroutines draining the gRPC envelope queue | `5` |
| `AUTHORIZATION_SERVICE_TLS_ENABLED` | Enable TLS on the Authorization Service gRPC connection. When `false`, bearer tokens are sent in plaintext (use only for local dev or mesh-terminated traffic) | `false` |
| `AUTHORIZATION_SERVICE_TLS_CA_FILE` | Path to custom PEM CA certificate file for validating Authorization Service gRPC TLS (defaults to system truststore) | |
| `SERVICE_TOKEN_URL` | Ory Hydra OAuth2 token endpoint URL for `standalone` gRPC Bearer JWTs (required when `PERMISSIONS_PUBLISHING_MODE=standalone`) | |
| `SERVICE_CLIENT_ID` | OAuth2 client ID for `standalone` gRPC Bearer JWTs (required when `PERMISSIONS_PUBLISHING_MODE=standalone`) | |
| `SERVICE_CLIENT_SECRET` | OAuth2 client secret for `standalone` gRPC Bearer JWTs (required when `PERMISSIONS_PUBLISHING_MODE=standalone`) | |
| `SERVICE_TOKEN_SCOPES` | Comma- or whitespace-separated OAuth2 scopes requested for `standalone` gRPC Bearer JWTs | |
| `SERVICE_TOKEN_CA_FILE` | Path to custom PEM CA certificate file for validating `SERVICE_TOKEN_URL` TLS (defaults to system truststore) | |

## Features

### Permission publishing modes

`hook-service` runs in one of three permission publishing modes, configured explicitly via `PERMISSIONS_PUBLISHING_MODE`:

| Mode | Selected when | Behaviour |
|---|---|---|
| `noop` (default) | `PERMISSIONS_PUBLISHING_MODE` is unset, empty, or `noop` | No permission events are published. Neither Kafka nor Authorization Service gRPC configuration is required. |
| `platform` | `PERMISSIONS_PUBLISHING_MODE=platform` | Publishes `PermissionUpdateEnvelope` messages asynchronously to Kafka topic `permissions.<FEDERATED_SERVICE_NAME>`. Requires `KAFKA_BROKERS`. |
| `standalone` | `PERMISSIONS_PUBLISHING_MODE=standalone` | Publishes `PermissionUpdateEnvelope` messages asynchronously to Authorization Service `PermissionIngestionService/IngestPermissionUpdate` over gRPC with Ory Hydra OAuth2 client-credentials Bearer JWTs. Does not require Kafka. |

The active mode is logged at startup and reported by `GET /api/v0/status` as the `mode` field (`noop`, `platform`, or `standalone`), so the behaviour of a running instance can be determined without access to its configuration.

`FEDERATED_SERVICE_NAME` defaults to `hook-service` (valid in both `platform` and `standalone` modes without warning) and can be overridden (for example, `portal`). Setting a non-default `FEDERATED_SERVICE_NAME` while running in `noop` mode emits a startup warning.

### Permission event publishing

`FEDERATED_SERVICE_NAME` determines where permission events are sent and how they identify themselves:

| `FEDERATED_SERVICE_NAME` | Topic | Declared identity |
|---|---|---|
| `hook-service` (default) | `permissions.hook-service` | `hook-service` |
| `portal` | `permissions.portal` | `portal` |

Events are protobuf-encoded `PermissionUpdateEnvelope` messages intended for consumption by Authorization Service to synchronise authorization state in OpenFGA. The schema is not redefined here: the generated types are imported from Authorization Service (`github.com/canonical/authorization-service/api/v1`), which owns the contract and consumes the events.

**No permission events are currently published.** The publisher is wired and configurable but has no callers: group creation, update, deletion, and membership changes do not emit events in any mode (`noop`, `platform`, or `standalone`). Publishing will be introduced once the per-group authorization model it should describe is defined.

> **Upgrading / Breaking Changes:** Mode selection is now explicit via `PERMISSIONS_PUBLISHING_MODE` (`noop`, `platform`, or `standalone`). Deployments that previously relied on setting `KAFKA_BROKERS` alone to enable Kafka publishing must now also set `PERMISSIONS_PUBLISHING_MODE=platform`. In addition, `GET /api/v0/status` now reports `"mode": "noop"` (instead of `"standalone"`) when permission publishing is disabled; `"standalone"` now means gRPC permission publishing without Kafka.

Delivery, when publishing is introduced, is asynchronous and decoupled from PostgreSQL transactions, so database operations succeed regardless of downstream availability. In `platform` mode (Kafka), publishing is fire-and-forget and delivery failures are reported through a background completion handler rather than to the caller. In `standalone` mode (gRPC), envelopes are enqueued onto a bounded queue drained by background workers; RPC delivery failures are logged and recorded as metrics asynchronously, while enqueueing returns `ErrQueueFull`, `PartialEnqueueError`, or `ErrPublisherClosed` to callers when the bounded queue is full or the publisher is closed.

### Kafka Authentication & TLS (SASL_SSL + OAUTHBEARER)

When operating in `platform` mode with `KAFKA_AUTH_TYPE=oauthbearer`, `hook-service` authenticates to Kafka brokers using the SASL/OAUTHBEARER mechanism (RFC 7628) over TLS (`SASL_SSL`). Authentication bearer tokens are acquired from Ory Hydra using OAuth2 client credentials (`grant_type=client_credentials`).

#### Deploying with Charmed Kafka & Ory Hydra

In production environments managed by Charmed Operators:

1. **Ory Hydra OAuth2 Client Registration**:
   Register a dedicated OAuth2 client in Ory Hydra for `hook-service`:
   - Grant types: `client_credentials`
   - Response types: `token`
   - Token endpoint auth method: `client_secret_basic`
   - Audience: `["kafka"]` (or matching `KAFKA_OAUTH_AUDIENCE`)

2. **Charmed Kafka Broker Configuration**:
   Configure Charmed Kafka with `oauthbearer` listener authentication:
   - Integrated with Ory Hydra (via charm relation or configuring Hydra's JWKS endpoint).
   - Set broker listener protocol to `SASL_SSL`.

3. **Hook Service Workload Configuration**:
   - `PERMISSIONS_PUBLISHING_MODE`: Set to `platform`.
   - `KAFKA_BROKERS`: Comma-separated broker addresses.
   - `KAFKA_AUTH_TYPE`: Set to `oauthbearer`.
   - `KAFKA_TLS_ENABLED`: Set to `true`.
   - `KAFKA_OAUTH_TOKEN_URL`: Ory Hydra token endpoint (e.g., `https://hydra.internal:4444/oauth2/token`).
   - `KAFKA_OAUTH_CLIENT_ID` and `KAFKA_OAUTH_CLIENT_SECRET`: Set to the registered client credentials.
   - `KAFKA_OAUTH_AUDIENCE`: Target audience (default `kafka`).

4. **CA Certificate Trust Isolation**:
   - When using custom internal CAs provisioned by Juju certificates charms:
     - CA certificate for Kafka brokers should be mounted and set via `KAFKA_TLS_CA_FILE`.
     - CA certificate for Ory Hydra should be mounted and set via `KAFKA_OAUTH_CA_FILE`.
   - The service builds isolated in-memory certificate pools (`x509.CertPool`) for Kafka and Hydra independently, preventing cross-domain trust contamination. If both services share the same root CA, both variables can point to the same file. When using public CAs, omit these variables to fall back to the system truststore.

5. **Token Lifecycle & Connection Recycling**:
   - Tokens are cached in memory using single-flight deduplication (`singleflight.Group`) and refreshed proactively when remaining validity is $\le 60$ seconds.
   - Transport connections recycle on `IdleTimeout: 5m`, allowing seamless socket re-dial with refreshed bearer tokens without in-band re-authentication.

**Monitoring metrics:**

| Metric | Type | Description |
|--------|------|-------------|
| `kafka_oauth_token_refresh_total` | Counter | Total Kafka OAuth token acquisitions/refreshes partitioned by `status` (`success` or `error`) |
| `kafka_oauth_token_expiry_seconds` | Gauge | Expiration timestamp of current Kafka OAuth bearer token in Unix seconds |


### JWT Authentication

The Groups and Authorization APIs (`/api/v0/authz`) are protected by JWT authentication middleware. When enabled, all requests to these endpoints must include a valid JWT token in the `Authorization` header.


**Configuration:**

- `AUTHENTICATION_ENABLED`: Set to `true` to enable JWT authentication (default: `true`)
- `AUTHENTICATION_ISSUER`: The expected JWT issuer URL. Used for OIDC metadata discovery to fetch JWKS or to verify the `iss` claim when using manual JWKS URL
- `AUTHENTICATION_JWKS_URL`: (Optional) Explicit JWKS URL. If set, fetches keys from this URL instead of using OIDC discovery
- `AUTHENTICATION_ALLOWED_SUBJECTS`: Comma-separated list of allowed JWT `sub` claims
- `AUTHENTICATION_REQUIRED_SCOPE`: (Optional) A specific scope that grants access (e.g., `hook-service:admin`)

**JWKS Configuration:**

The middleware supports two modes for fetching JWKS:
1. **OIDC Discovery** (default): Discovers JWKS URL from `{AUTHENTICATION_ISSUER}/.well-known/openid-configuration`
2. **Manual JWKS URL**: If `AUTHENTICATION_JWKS_URL` is set, fetches keys directly from that URL

Use manual JWKS URL when the issuer is not an OIDC provider or when OIDC discovery is not available.

**Authorization Logic:**

A request is authorized if **either**:
1. The JWT's `sub` claim matches one of the `AUTHENTICATION_ALLOWED_SUBJECTS`, OR
2. The JWT's `scope` or `scp` claim contains the `AUTHENTICATION_REQUIRED_SCOPE`

**Usage:**

```bash
# Include JWT token in Authorization header
curl -H "Authorization: Bearer <jwt-token>" http://localhost:8080/api/v0/authz/groups
```

### Database Replica Support

Read-only database queries (HTTP `GET`/`HEAD` requests) can be routed to a PostgreSQL read replica to reduce primary load. When `REPLICA_DSN` is empty, the service operates in primary-only mode with no behavior changes.

**Routing rules:**

- `GET`/`HEAD` requests are routed to the replica pool when configured and healthy
- All transactions (`WithTx`, `BeginTx`, `TxStatement`) always use the primary pool
- If replica replication lag exceeds `MAX_REPLICA_LAG_MS`, queries fall back to the primary with a logged warning
- gRPC and internal callers can opt into replica routing using `db.WithReadOnly(ctx)`

**Monitoring metrics:**

| Metric | Type | Description |
|--------|------|-------------|
| `hook_service_replica_queries_total` | Counter | Queries routed to the replica |
| `hook_service_replica_lag_ms` | Gauge | Current replication lag in milliseconds |
| `hook_service_primary_fallback_total` | Counter | Fallbacks to the primary pool |

### gRPC Groups Mapping API

A native gRPC server runs on `GRPC_PORT` (default `9090`) for internal service-to-service communication. It exposes server-streaming RPCs for querying user-to-group mappings with tenant-scoped filtering, secured by a JWT stream interceptor.

**Service:** `hook.groups.v1.GroupsMappingService`

| RPC | Request | Response | Description |
|-----|---------|----------|-------------|
| `GetGroupsForUser` | `user_id`, optional `tenant_id` | `stream GroupMapping` | Streams all groups for a user within a tenant |
| `GetUsersInGroup` | `group_id`, optional `tenant_id` | `stream UserMapping` | Streams all users in a group within a tenant |

**Streaming behavior:**

- Results are streamed one message at a time, maintaining O(1) memory per request
- Each database query is wrapped in a `context.WithTimeout` (30s default) to bound stream duration
- Client disconnect aborts the database cursor immediately via context cancellation
- All streams require a valid JWT in the `authorization` gRPC metadata (`Bearer <token>`)

**Proto definition:** `proto/hook/groups/v1/mapping.proto`

### Import Command

The `import` CLI command batch-imports user-group mappings from an external source into the local database. This decouples data ingestion from the token hook hot path.

```bash
# Import from Salesforce
hook-service import --driver salesforce --dsn "postgres://user:pass@host:5432/db" \
  --domain sf.example.com \
  --consumer-key KEY \
  --consumer-secret SECRET
```

Salesforce credentials can also be provided via environment variables (`SALESFORCE_DOMAIN`, `SALESFORCE_CONSUMER_KEY`, `SALESFORCE_CONSUMER_SECRET`). Flags take precedence over env vars.

| Flag | Description |
|------|-------------|
| `--driver` | Import driver (required, currently: `salesforce`) |
| `--dsn` | PostgreSQL connection string (required) |
| `--domain` | Salesforce domain |
| `--consumer-key` | Salesforce consumer key |
| `--consumer-secret` | Salesforce consumer secret |

## Development Setup

### Prerequisites

- Go 1.25+
- Make
- Docker
- Rockcraft (for building the container image)

### Build

To build the application binary:

```bash
make build
```

This produces a binary named `app` in the current directory.

### Container

To build the OCI image using Rockcraft:

```bash
rockcraft pack
```

This will produce a `.rock` file which can be imported into Docker.

### E2E Tests

The E2E tests are located in `tests/e2e` and run in a separate module to isolate test dependencies.

To run the E2E tests:

```bash
make test-e2e
```

This command will:
1. Switch to the `tests/e2e` directory.
2. Spin up the required environment (Postgres, Hydra, Kratos, OpenFGA) using Testcontainers.
3. Run the tests.

### Centralized Authorization End-to-End Testing

For comprehensive E2E testing of the Centralized Authorization architecture (Envoy Gateway, Authorization Service, STS, OpenFGA, and Hook Service with Kafka event streaming):

```bash
# Run the complete automated test suite (setup -> 45 tests -> teardown)
make authz-e2e

# Or run interactively for debugging
make authz-setup
make authz-test
make authz-down
```

For the complete architectural specification, multi-persona permission matrices, and verified test results (45/45 passed), see [`docs/CENTRALIZED_AUTHZ_E2E_TESTING.md`](docs/CENTRALIZED_AUTHZ_E2E_TESTING.md).

### Local Development Environment

You can start a full local development environment including dependencies:

```bash
make dev
# or
./start.sh
```

This starts Kratos, Hydra, OpenFGA, Postgres, and Mailslurper using `docker-compose.dev.yml`.

## Token Claims Configuration

The service adds user groups to OAuth2/OIDC tokens via the Hydra token hook. By default, Hydra would nest custom claims under an `ext` namespace. To ensure groups appear as a top-level claim in access tokens, the Hydra configuration includes:

```yaml
oauth2:
  allowed_top_level_claims:
    - groups
  mirror_top_level_claims: false
```

This configuration is set in `docker/hydra/hydra.yml` for local development. For production deployments, ensure your Hydra instance is configured with these settings to make the `groups` claim accessible at the top level of the token payload.

## Architecture Decision Records

Key technical decisions are documented in [`docs/adr/`](docs/adr/README.md).

## Security

Please see [SECURITY.md](https://github.com/canonical/hook-service/blob/main/SECURITY.md) for guidelines on reporting security issues.
