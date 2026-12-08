---
phase: quick-261208-ee8
plan: 01
subsystem: render
tags: [svg, determinism, graphviz, wasm, writer, mtime, caching]

# Dependency graph
requires:
  - phase: debug session svg-regen-all (2026-12-08)
    provides: root-cause ground truth (unconditional writes + a_graph0_N byte churn) and the two stably-RED TDD anchors
provides:
  - Deterministic figure enumeration via parser.Model.UnitOrder
  - Byte-stable SVG output (a_graph0_N canonicalized to per-figure ordinals in render())
  - Write-only-if-changed output.Writer (Write + WriteExpanded; GUI export inherits)
affects: [output writer consumers (CLI, GUI export), any future per-figure render-skip cache]

# Tech tracking
tech-stack:
  added: [] # stdlib only (regexp, bytes, os) — no new dependencies
  patterns: [SVG byte post-processing pass in render() (applyPipeRendering precedent), write-if-changed byte-compare guard in front of os.WriteFile]

key-files:
  created:
    - internal/render/stableids.go
    - internal/render/stableids_internal_test.go
  modified:
    - cmd/c4drill/expanded_order_test.go
    - cmd/c4drill/root.go
    - internal/render/render.go
    - internal/output/writer.go
    - internal/output/writer_test.go

key-decisions:
  - "Post-processing beats SetName for id stability: the observed divergence is the numeric suffix (WASM process-global object counter), not the name segment — SetName cannot reset that counter"
  - "writeIfChanged reads and byte-compares before every os.WriteFile; non-not-exists read errors fall through to WriteFile which reports the real error (fail-fast preserved)"
  - "GUI export needs no change: export.go writes diagram bytes exclusively through output.Writer"

patterns-established:
  - "Final-byte canonicalization site: render()'s `format == graphviz.SVG` block, after applyPipeRendering — every SVG/HTML consumer funnels through it"

requirements-completed: [EE8-01-DETERMINISTIC-ENUMERATION, EE8-02-STABLE-GRAPH-IDS, EE8-03-WRITE-IF-CHANGED]

# Metrics
duration: 4min
completed: 2026-12-08
---

# Quick Task 261208-ee8: Stable SVG Output Summary

**Minimal schema edits now rewrite only the figures whose bytes actually changed: deterministic UnitOrder enumeration, a_graph0_N id canonicalization, and a write-if-changed guard in output.Writer**

## Performance

- **Duration:** 4 min
- **Started:** 2026-12-08T10:13:19Z
- **Completed:** 2026-12-08T10:17:04Z
- **Tasks:** 3/3
- **Files modified:** 7 (2 created, 5 modified — one of them the RED anchor committed verbatim)

## Accomplishments

- **EE8-01:** `collectExpandedPaths` iterates `m.UnitOrder` (nil-safe lookup) instead of the `m.Units` map range — figure enumeration is identical on every call and in every process. `TestCollectExpandedPathsStableOrder` green (committed RED anchor, unmodified).
- **EE8-02:** `applyStableGraphIDs` renumbers `a_graph0_\d+` ids to per-figure ordinals in first-appearance order (repeated old ids map consistently; everything else passes through byte-for-byte), applied in `render()`'s SVG block after `applyPipeRendering`. `TestFigureSVGByteStableAcrossRenders` green (committed RED anchor, unmodified — raw byte equality, `a_graph0_` prefix retained); `TestDeterministicByteIdenticalOutput` green (its canonicalization is now a no-op).
- **EE8-03:** `writeIfChanged` (os.ReadFile + bytes.Equal guard) fronts both `os.WriteFile` sites in `Writer.Write`/`WriteExpanded` — unchanged diagrams keep their mtime. GUI export inherits automatically (verified: diagram bytes go only through output.Writer).
- **End-to-end proof (tmp copy of examples/cloud-system):** second consecutive CLI run on an unchanged schema touched ZERO output files; the debug session's one-line edit (PostgreSQL → PostgreSQL16) rewrote exactly 2 of 6 figures — the two whose bytes changed (ground truth match).
- Full suite `go test ./... -count=1` green; lint `golangci-lint run --default=none --enable=gocognit,godox,prealloc ./...` → 0 issues.

## Task Commits

Each task was committed atomically:

1. **Task 1: EE8-01 — commit RED anchors, deterministic figure enumeration** — two commits:
   - `05af24b` (test) — RED anchors committed VERBATIM as the first move
   - `dd5acfc` (fix) — UnitOrder enumeration
2. **Task 2: EE8-02 — stable SVG object ids** — `4a09576` (fix; includes the RED-first internal unit test + stableids.go + render.go wiring)
3. **Task 3: EE8-03 — write-only-if-changed, e2e proof, lint** — `7eb53d3` (fix; includes the three RED-first writer tests + writeIfChanged)

**Plan metadata:** not committed by the executor (orchestrator handles the docs commit).

_TDD trail: Task 1 RED verified before committing the anchors (both tests failed on the pre-fix tree); Task 2 unit test RED (undefined: applyStableGraphIDs) before stableids.go; Task 3 mtime tests RED (mtime advanced ~150µs on unconditional rewrite) before writeIfChanged. No anchor test was edited or weakened._

## Files Created/Modified

- `cmd/c4drill/expanded_order_test.go` — the debug session's two RED anchors, committed verbatim (`05af24b`); both now green unmodified
- `cmd/c4drill/root.go` — `collectExpandedPaths` iterates `m.UnitOrder`, nil-skip mirroring the nested loop; nested `collectExpandableUnitPaths` untouched (already SubunitOrder-deterministic)
- `internal/render/stableids.go` — NEW: `stableGraphIDRe` (`a_graph0_\d+`, nolint:gochecknoglobals per wasmMutex precedent) + `applyStableGraphIDs` (regexp ReplaceAllFunc, per-call old→ordinal map, ordinals by first appearance)
- `internal/render/stableids_internal_test.go` — NEW: pins ordinal renumbering (a_graph0_7→a_graph0_0, a_graph0_2→a_graph0_1), repeat-mapping (2 occurrences → same ordinal), pass-through (node/edge/a_node ids, `a_graph0_` prose without digits), zero-match fast path
- `internal/render/render.go` — `out = applyStableGraphIDs(out)` inside the existing `format == graphviz.SVG` block, after `applyPipeRendering`
- `internal/output/writer.go` — NEW unexported `writeIfChanged(fullPath, data)`: identical bytes on disk → return nil (mtime preserved); otherwise os.WriteFile with the existing error wrap. Used by both `Write` and `WriteExpanded` (MkdirAll blocks unchanged; `bytes` import added)
- `internal/output/writer_test.go` — 3 new tests (package output_test, t.Parallel, t.TempDir): same-bytes-twice mtime preservation for Write and WriteExpanded, different-bytes overwrite; `TestWriteExpanded_OverwritesExistingFile` untouched and green

## Decisions Made

- Followed the plan's owner-fixed choices exactly: post-processing canonicalization over SetName (ground truth: name segment constant, numeric suffix is the WASM process-global counter — SetName changes only the name segment); write-side byte-compare only (per-figure render-skip cache explicitly deferred); committed example SVGs NOT regenerated (one-time churn left as owner decision per gray_areas).

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

- One execution hiccup, no code impact: the first e2e `go run` was attempted after `cd /tmp/ee8-e2e` and failed with "go.mod file not found"; rerun from the repo root with the tmp path as argument, as the plan specifies.

## GUI Coverage Proof (Task 3 step 3)

`grep -rn "os.WriteFile" internal/gui/` — no diagram-byte writes; every hit is non-diagram data:

```
internal/gui/app/app_test.go:42:	require.NoError(t, os.WriteFile(filepath.Join(root, "demo.toml"), src, 0o600)) //nolint:gosec // temp-dir fixture
internal/gui/app/app_test.go:137:		require.NoError(t, os.WriteFile(filepath.Join(root, name), src, 0o600)) //nolint:gosec // temp-dir fixture
internal/gui/app/app.go:187:	if err := os.WriteFile(abs, []byte(text), 0o600); err != nil {
internal/gui/app/chat.go:209:	if err := os.WriteFile(path, data, 0o600); err != nil {
```

(app.go:187 saves the TOML source text from the editor; chat.go:209 writes chat data; the two test hits are fixtures.) `internal/gui/app/export.go` writes diagram bytes exclusively through `output.NewWriter` (line 82) → `writer.Write` (187, 245, 249) / `writer.WriteExpanded` (268, 288, 292) — the Writer fix covers the GUI with zero changes there.

## End-to-End Proof (Task 3 step 4)

Scenario: `cp -r examples/cloud-system /tmp/ee8-e2e` (committed examples untouched); `go run ./cmd/c4drill /tmp/ee8-e2e/cloud-system.toml` (default svg, outputs beside the input); mtimes via `stat -f '%m %N'`. Run 1 rewrites all 6 figures once (canonicalized ids differ from the committed example bytes — the anticipated one-time churn; `cloud-system.expanded.svg` is a control the plain run never writes).

**Table A — unchanged schema, run 1 → run 2: ZERO mtime changes**

| mtime (run 1) | mtime (run 2) | file |
|---|---|---|
| 1796724962 | 1796724962 | ./cloud-system.expanded.svg (control, never written) |
| 1796724963 | 1796724963 | ./cloud-system.svg |
| 1796724963 | 1796724963 | ./cloud-system/amazon.svg |
| 1796724963 | 1796724963 | ./cloud-system/amazon/lambdas.svg |
| 1796724963 | 1796724963 | ./cloud-system/amazon/rds.svg |
| 1796724963 | 1796724963 | ./cloud-system/amazon/sqs.svg |
| 1796724963 | 1796724963 | ./cloud-system/cloud.svg |

`diff` of the two snapshots: empty — ZERO output files touched.

**Table B — one-line edit (`name = "PostgreSQL"` → `"PostgreSQL16"` in `[amazon.rds.pg]`, tmp copy line 131), run 2 → run 3: exactly 2 of 6 figures rewritten**

| mtime (run 2) | mtime (run 3) | file | bytes |
|---|---|---|---|
| 1796724962 | 1796724962 | ./cloud-system.expanded.svg (control) | unchanged |
| 1796724963 | 1796724963 | ./cloud-system.svg | unchanged |
| 1796724963 | **1796724992** | ./cloud-system/amazon.svg | **changed** (85a2ab97 → b9f7bf69) |
| 1796724963 | 1796724963 | ./cloud-system/amazon/lambdas.svg | unchanged |
| 1796724963 | **1796724992** | ./cloud-system/amazon/rds.svg | **changed** (43f06b7e → f42e3bf8) |
| 1796724963 | 1796724963 | ./cloud-system/amazon/sqs.svg | unchanged |
| 1796724963 | 1796724963 | ./cloud-system/cloud.svg | unchanged |

Cross-check (plan-mandated): the shasum-diff set and the mtime-diff set are the SAME two files — mtime changes: 2, byte changes: 2, counts match. Matches the debug session's ground truth (amazon.svg: collapsed C2 container carries child names; amazon/rds.svg: the C3 figure itself).

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- All three measures shipped and pinned by tests; both debug-session anchors green unmodified.
- Deferred (owner decision, per plan gray_areas): per-figure render-skip cache (cache-key inputs enumerated in the debug report section (c); this task's byte-stability makes it a plain content comparison later) and one-time regeneration of committed example SVGs (id canonicalization makes fresh renders byte-differ from committed artifacts).

## Self-Check: PASSED

- Files exist: cmd/c4drill/expanded_order_test.go, cmd/c4drill/root.go, internal/render/stableids.go, internal/render/stableids_internal_test.go, internal/render/render.go, internal/output/writer.go, internal/output/writer_test.go — all FOUND
- Commits exist on master: 05af24b, dd5acfc, 4a09576, 7eb53d3 — all FOUND
- Working tree clean (no untracked/modified code files)

---
*Phase: quick-261208-ee8*
*Completed: 2026-12-08*
