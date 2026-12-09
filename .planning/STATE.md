---
gsd_state_version: 1.0
milestone: v1.18
milestone_name: Bold Subject Boundary
status: Awaiting next milestone
last_updated: "2026-12-09T01:56:00.000Z"
last_activity: 2026-12-09 — Quick task 261209-1kf shipped (product release v1.30.0): per-figure render-skip cache — unchanged figures skip the go-graphviz WASM layout entirely
progress:
  total_phases: 1
  completed_phases: 1
  total_plans: 2
  completed_plans: 2
  percent: 100
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-09-03)

**Core value:** Transform simple TOML architecture descriptions into professional C4 diagrams without manual drawing.
**Current focus:** Milestone complete

## Current Position

Phase: Milestone v1.18 complete
Plan: —
Status: Awaiting next milestone
Last activity: 2026-12-09 — Quick task 261209-1kf: per-figure render-skip cache — unchanged figures skip the go-graphviz WASM layout entirely (e2e: unchanged schema → zero renders, manifest mtime unchanged; one-line edit → exactly the 2 ground-truth figures re-rendered)

## Performance Metrics

**Velocity (carry-forward):**

- v1.11: 1 phase (34), 4 plans. v1.12: 1 phase (35), 9 plans. v1.13: 1 phase (36), 6 plans. v1.14: 1 phase (37), 7 plans. v1.15: 2 phases (37, 38), 13 plans + 1 validated quick task. v1.16: 1 phase (39), 3 plans. v1.17: 3 phases (40-42), 5 plans — first fully parallel multi-phase milestone (3 planners + 3 executors concurrent), single day.

| Phase | Plans | Notes |
|-------|-------|-------|
| 38 | 38-01: 3 tasks, ~35m. 38-02: 3 tasks, ~30m. 38-03: 3 tasks, ~30m. 38-04: 3 tasks, ~35m. 38-05: 2 tasks, ~30m. 38-06: 3 tasks, ~10m | TDD RED→GREEN per plan; 38-04 = matrix + goldens + visual checkpoint; 38-05 = docs + sync + fixture; 38-06 = release v1.22.0 |
| Phase 39 P01 | 15min | 3 tasks | 5 files |
| Phase 39 P02 | 12min | 2 tasks | 2 files |
| Phase 39 P03 | 10min | 3 tasks | 4 files |
| Phase 42 P01 | 4min | 3 tasks | 2 files |
| Phase 41 P01 | 25 min | 3 tasks | 6 files |
| Phase 40 P01 | 17min | 3 tasks | 3 files |
| Phase 41 P02 | 8 min | 2 tasks | 2 files |
| Phase 40 P02 | 12min | 2 tasks | 2 files |

## Accumulated Context

### Decisions

Decisions are logged in PROJECT.md Key Decisions table (v1.15 phase-level decisions preserved in milestones/v1.15-ROADMAP.md archive).

### Pending Todos

See .planning/todos/pending/. (v1.16's `--edges` feature todo shipped with v1.16; v1.17 scope comes from GitHub issues #42/#41/#38, not todos)

### Blockers/Concerns

None open. (v1.15 concerns — WRAP golden churn, LBL-03 legend pin — resolved at close; see milestones/v1.15-ROADMAP.md.)

### Quick Tasks Completed

| # | Description | Date | Commit | Status | Directory |
|---|-------------|------|--------|--------|-----------|
| 261209-1kf | Per-figure render-skip cache: render.InputHash (sha256 over engine token + format + LabelRatio + graph JSON), rendercache.Cache fail-open manifest (.c4drill-render-cache.json) — skip iff input hash matches AND disk output byte-identical; CLI processView + GUI exportView wired through the same helper, png/plantuml excluded in v1; EE8 anchors green unmodified; e2e: unchanged schema → zero renders (manifest mtime unchanged), one-line edit → exactly the 2 ground-truth figures (v1.30) | 2026-12-09 | 385561f | Complete | [261209-1kf-per-figure-render-skip-cache](./quick/261209-1kf-per-figure-render-skip-cache/) |
| 261208-ee8 | Stable SVG output: deterministic figure enumeration via m.UnitOrder, a_graph0_N id canonicalization (byte-stable SVG across processes), write-only-if-changed output.Writer (CLI + GUI export); anchored by debug session svg-regen-all RED tests; e2e: unchanged schema → 0 rewrites, 1-line edit → 2/6 (v1.29) | 2026-12-08 | 7eb53d3 | Complete | [261208-ee8-stable-svg-output](./quick/261208-ee8-stable-svg-output/) |
| 261207-afe | No arrows on expanded figures (owner directive 07.12.2026): C1 root stops unfolding CTX-02 deep-link chains (author-declared expansions only), builder drops cluster-endpoint edges, converter compound ltail/lhead machinery removed; deepcross golden re-pinned, README/skills root rule (v1.28) | 2026-12-07 | 08d9727 | Complete | [261207-afe-no-arrows-on-expanded-figures](./quick/261207-afe-no-arrows-on-expanded-figures/) |
| 261016-mxp | Raise c4d parse budget 10x (valid ~110KB models tripped the hardcoded 1M pigeon bound), add --max-expressions flag (0 = uncapped), make the budget error name the limit and the flag; restore DSL-native line extraction on the named-parse (check/render) error path | 2026-10-16 | 605a892 | Complete | [261016-mxp-raise-c4d-parse-budget-and-add-flag](./quick/261016-mxp-raise-c4d-parse-budget-and-add-flag/) |
| 260831-01u | Fix three rendering bugs from todos/pending: root diagram bloated by ancestor wrapping (bisect: ships in v1.21.0 CTX-02/CTX-03, not b2447da), --no-labels narrowed to edge labels only, edge merge made flag-invariant via builder-assigned Edge.Name | 2026-08-30 | 72afbbb | Needs Review (2 human items) | [260831-01u-fix-three-rendering-bugs-from-todos-pend](./quick/260831-01u-fix-three-rendering-bugs-from-todos-pend/) |

## Deferred Items

Items acknowledged and deferred at milestone close on 2026-09-03 (v1.17): 7 open audit items — 5 pre-dating v1.17 (carried from v1.16 close), 2 produced by phase 42 (both human-only, not automatable in a CLI agent).

| Category | Item | Status | Deferred At |
|----------|------|--------|-------------|
| todo | add CLI flag to override edge routing style (--edges) — feature request | ✅ RESOLVED — shipped in v1.16 (GEDGE-03..08, release v1.23.0) | v1.15 close |
| debug | docs-drift-orphan-rule-testdata — doc/fixture drift around orphan rule VAL-01 | acknowledged open at v1.16 close (2026-08-31) | v1.15 close |
| debug | knowledge-base — stale note, status unknown | acknowledged open at v1.16 close (2026-08-31) | v1.15 close |
| quick_task | 260828-qbx-render-queue-units-as-horizontal-pipe-sh — audit status "missing"; work shipped (queue pipes, v1.19–v1.20 review) | bookkeeping gap acknowledged at v1.16 close | v1.16 close |
| quick_task | 260828-tgf-fix-pipe-end-cap-right-side-must-render- — audit status "missing"; work shipped with pipes render | bookkeeping gap acknowledged at v1.16 close | v1.16 close |
| quick_task | 260831-01u-fix-three-rendering-bugs-from-todos-pend — audit status "missing"; work shipped, verified, retro'd | bookkeeping gap acknowledged at v1.16 close | v1.16 close |
| uat | 42-HUMAN-UAT.md — desktop-window Wails smoke (launch GUI, exercise RPC) — human-only by design; automatable gates all green | acknowledged open at v1.17 close (2026-09-03) | v1.17 close |
| verification | 42-VERIFICATION.md — human_needed (same desktop smoke scenario) | acknowledged open at v1.17 close (2026-09-03) | v1.17 close |

## Session Continuity

Last session: 2026-09-07T07:46:07.881Z
Stopped at: Phase 43 complete, milestone v1.18 finished — ready for complete-milestone
Resume file: None

## Operator Next Steps

- Start the next milestone with /gsd-new-milestone
