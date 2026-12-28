---
name: watchdog-auth
description: >-
  Run a focused read-only Authentication Watchdog audit on Hook Service
  changes. Use when auditing `pkg/authentication/`, `pkg/hooks/`, `internal/http/`, `internal/salesforce/`.
---

# Hook Service — Authentication Watchdog Skill

1. Load the canonical audit checklist from [watchdog-auth.md](../../agents/watchdog-auth.md) and `.omp/WATCHDOG.md`.
2. Inspect the current diff (`git diff` / `git diff origin/main...HEAD`) across `pkg/authentication/`, `pkg/hooks/`, `internal/http/`, `internal/salesforce/`.
3. Either run the audit via `invoke_subagent` with `TypeName: "watchdog-auth"` (read-only, `Model: "pro"`), or via `swarm` pinned to `claude-opus-5-5-high` when a swarm is active.
4. Return findings grouped by `blocker` / `concern` / `nit` anchored to exact `file:symbol` paths, or `CLEAN` when compliant.
