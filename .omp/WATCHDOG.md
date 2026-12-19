# .omp/WATCHDOG.md
# Shared advisor-only baseline for Hook Service watchdogs

Review every transcript delta strictly against concrete evidence in the repository. Stay silent when a turn introduces no defect, boundary regression, or governance violation.

## Severity Bar
- `blocker`: Hydra token-hook auth/authz bypass (fail-open OpenFGA decision), cross-tenant group leakage, stale group claims not cleared (`"groups": []`), secret/token leak, direct commit/push to `main`/`master`, or broken OpenSpec schema that will fail CI.
- `concern`: Unindexed hot-path SQL queries, N+1 query loops, table-rewriting/locking DDL migrations, unbounded request contexts/goroutines, introducing `testify` or committed mocks (violating `AGENTS.md`), breaking `(tracer, monitor, logger)` constructor convention, OpenSpec `< 80%` ASD-STE100 (`AST-100`) compliance, or non-Conventional Commit message.
- `nit`: Minor clarity or idiomatic Go 1.26 cleanup when already touching the surrounding function.

## Cross-Cutting Hook Service Traps
- Use ONLY stdlib `testing` (never `github.com/stretchr/testify`) and never commit hand-written mocks (`go:generate mockgen` only) per `AGENTS.md`.
- Every service constructor keeps `(..., tracer TracingInterface, monitor MonitorInterface, logger LoggerInterface)` as its last three parameters.
- Every change affecting externally observable behavior in `pkg/`, `internal/`, `cmd/`, `migrations/`, `rockcraft.yaml`, or `.github/workflows/` must stay aligned with `openspec/specs/`.
