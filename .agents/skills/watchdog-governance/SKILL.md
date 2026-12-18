---
name: watchdog-governance
description: >-
  Run a focused read-only OpenSpec & Commits Watchdog audit on Hook Service
  changes. Use when auditing `openspec/`, `.github/`, `AGENTS.md`, `rockcraft.yaml`.
---

# Hook Service — OpenSpec & Commits Watchdog Skill

1. Load the canonical audit checklist from [watchdog-governance.md](../../agents/watchdog-governance.md) and `.omp/WATCHDOG.md`.
2. Inspect the current diff (`git diff` / `git diff origin/main...HEAD`) across `openspec/`, `.github/`, `AGENTS.md`, `rockcraft.yaml`.
3. Either run the audit via `invoke_subagent` with `TypeName: "watchdog-governance"` (read-only, `Model: "flash"`), or via `swarm` pinned to `gemini-4-hydrogen-high` when a swarm is active.
4. Return findings grouped by `blocker` / `concern` / `nit` anchored to exact `file:symbol` paths, or `CLEAN` when compliant.
