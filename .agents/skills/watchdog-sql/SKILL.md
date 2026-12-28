---
name: watchdog-sql
description: >-
  Run a focused read-only SQL & Migrations Watchdog audit on Hook Service
  changes. Use when auditing `migrations/`, `internal/storage/`, `internal/db/`, `internal/importer/`, `cmd/migrate.go`, `cmd/import.go`.
---

# Hook Service — SQL & Migrations Watchdog Skill

1. Load the canonical audit checklist from [watchdog-sql.md](../../agents/watchdog-sql.md) and `.omp/WATCHDOG.md`.
2. Inspect the current diff (`git diff` / `git diff origin/main...HEAD`) across `migrations/`, `internal/storage/`, `internal/db/`, `internal/importer/`, `cmd/migrate.go`, `cmd/import.go`.
3. Either run the audit via `invoke_subagent` with `TypeName: "watchdog-sql"` (read-only, `Model: "pro"`), or via `swarm` pinned to `gemini-4-neon-high` when a swarm is active.
4. Return findings grouped by `blocker` / `concern` / `nit` anchored to exact `file:symbol` paths, or `CLEAN` when compliant.
