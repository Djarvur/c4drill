---
phase: quick-261209-1kf
plan: 01
subsystem: render-pipeline
tags: [render-cache, sha256, input-hash, manifest, wasm-layout-skip, c4drill]

# Dependency graph
requires:
  - phase: quick-261208-ee8
    provides: byte-stable SVG output (UnitOrder enumeration, a_graph0_N canonicalization, write-only-if-changed output.Writer) — the write-side foundation this cache builds on
provides:
  - render.InputHash — per-figure cache key (sha256 over engine token + format + LabelRatio + graph JSON)
  - output.RelPath — the Write layout extracted as a package function shared by writer and cache
  - rendercache.Cache — fail-open per-figure render-skip manifest (.c4drill-render-cache.json) with SkipFigure/RecordFigure/Flush/Stats
  - CLI + GUI wiring through the same rendercache.Cache helper; png and plantuml figures keep full renders in v1
affects: [cmd/c4drill, internal/gui/app, any future incremental-render work]

# Tech tracking
tech-stack:
  added: []  # stdlib only — encoding/json, crypto/sha256, encoding/hex, sync, runtime/debug, os, path/filepath
  patterns:
    - "fail-open cache: any manifest load error degrades to a full render — the cache can cost time, never correctness"
    - "skip iff manifest input hash matches AND sha256(disk bytes) equals the recorded output — a skip is byte-equivalent to a render"
    - "Flush is dirty if and only if a figure rendered — the manifest mtime is the cross-process zero-render observable"

key-files:
  created:
    - internal/render/inputhash.go
    - internal/render/inputhash_internal_test.go
    - internal/output/relpath_test.go
    - internal/rendercache/rendercache.go
    - internal/rendercache/rendercache_test.go
    - cmd/c4drill/rendercache_wiring_test.go
    - internal/gui/app/export_rendercache_internal_test.go
  modified:
    - internal/output/writer.go
    - cmd/c4drill/root.go
    - internal/gui/app/export.go

key-decisions:
  - "Hash the graph (json.Marshal of the pure-data Graph) rather than re-deriving the cache-key input list — every ground-truth input (visible units, collapsed descendants, nav data, render flags, front-half results) materializes into the graph EE8 proved byte-stable"
  - "Engine version proxied by the go-graphviz module version from debug.ReadBuildInfo, resolved once per process via sync.Once; format and effective LabelRatio complete the key"
  - "png and plantuml figures excluded from the skip guard in v1 — png writes two files (raster + sibling HTML nav doc) so a raster-only skip could strand a deleted sibling, and plantuml writes through its own .puml layout"
  - "Test fixtures use per-unit expanded lists mirroring examples/cloud-system's structure — the raw multiSystemModel leaves collapsed containers without child names, so a leaf rename reaches only one figure there"

patterns-established:
  - "Manifest keys are figure paths relative to the cache dir, so the manifest stays valid when the output tree moves"
  - "Cache stats (Skipped/Rendered) double as test instrumentation proving the render CALL was skipped, not just the write"

requirements-completed: [1KF-01-INPUT-HASH, 1KF-02-RENDER-SKIP-CACHE, 1KF-03-CLI-GUI-WIRING]

# Metrics
duration: 33min
completed: 2026-12-09
---

# Quick Task 261209-1kf: Per-Figure Render-Skip Cache Summary

**Figures whose inputs are unchanged skip the go-graphviz WASM layout call entirely — sha256 input hash + byte-identical disk output gate the skip, backed by a fail-open .c4drill-render-cache.json manifest shared by CLI and GUI export.**

## Performance

- **Duration:** 33 min (01:22 – 01:55 local)
- **Started:** 2026-12-09T01:22:23+03:00
- **Completed:** 2026-12-09T01:55:50+03:00
- **Tasks:** 3/3
- **Files modified:** 10 (7 created, 3 modified)

## Accomplishments

- `render.InputHash`: sha256 over a JSON payload of {engine token, format, effective LabelRatio, graph} — any input change flips the hash; the engine token (go-graphviz module version from `debug.ReadBuildInfo`, resolved once per process) invalidates the whole cache once on engine upgrades, which is the safe direction.
- `internal/rendercache`: per-output-dir manifest mapping each figure's output path to {input hash, output hash}. SkipFigure requires the input hash to match AND sha256 of the on-disk bytes to equal the recorded output — a skip is provably byte-equivalent to a render, and tampering or deletion self-heals into a re-render. New fails open on any load error (missing/corrupt/truncated manifest = empty cache = full render). Flush is a clean no-op when nothing rendered (atomic create-temp-then-rename when dirty).
- CLI `processView` guards BEFORE the format switch (svg/html/dot figures; png/plantuml keep full renders in v1) and records after a successful Write; GUI `exportView` mirrors the guard through the SAME `rendercache.Cache` helper. EE8 anchors in `cmd/c4drill/expanded_order_test.go` stay green UNMODIFIED.
- E2E triple-run proof on a /tmp copy of examples/cloud-system (committed example untouched): unchanged second run performs ZERO renders — zero SVG mtime changes AND the manifest mtime unchanged (Flush no-op iff no figure rendered); the one-line pg edit re-renders exactly the 2 ground-truth figures.

## Task Commits

Each task was committed atomically:

1. **Task 1: 1KF-01 — input hash + shared path layout** — `4b95fb7` (fix)
2. **Task 2: 1KF-02 — rendercache package** — `151d826` (fix)
3. **Task 3: 1KF-03 — CLI + GUI wiring + e2e proof** — `385561f` (fix)

## Files Created/Modified

- `internal/render/inputhash.go` — InputHash + engineToken (sync.Once + debug.ReadBuildInfo)
- `internal/render/inputhash_internal_test.go` — hash stability, edit sensitivity/insensitivity, format+ratio inputs, engine token
- `internal/output/writer.go` — RelPath extracted; Write delegates to it (behavior identical, all writer tests green untouched)
- `internal/output/relpath_test.go` — pins the two output layouts
- `internal/rendercache/rendercache.go` — Cache: New (fail-open load), SkipFigure, RecordFigure, Flush (atomic, clean no-op), Stats
- `internal/rendercache/rendercache_test.go` — skip iff manifest+disk match; changed inputs/missing file/tampered file each force a render; per-figure manifest keys; fail-open on missing/corrupt/truncated manifests; clean-no-op Flush; stats
- `cmd/c4drill/root.go` — runRoot creates the Cache (deferred best-effort Flush); processView gains the cache param, the pre-switch guard and the post-Write record; skipUnchangedFigure/applyRenderFlags helpers extracted to stay under gocognit/funlen gates
- `cmd/c4drill/rendercache_wiring_test.go` — loop-level proof: second run skips all 5 figures; visible edit re-renders exactly 2; unrelated edit re-renders only C1
- `internal/gui/app/export.go` — Export creates the Cache (deferred Flush); exportView's default branch mirrors the CLI guard + record
- `internal/gui/app/export_rendercache_internal_test.go` — second export skips through the same helper, file list unchanged

## E2E Proof (Task 3 step 5 — /tmp copy of examples/cloud-system)

`go run`-equivalent (`./c4drill cloud-system.toml`) over the tmp copy; mtimes via `stat -f '%m %N'`.

**Run 1 (fresh — all 6 figures render, manifest written):**

```
1796770507 cloud-system.svg
1796770507 cloud-system/cloud.svg
1796770507 cloud-system/amazon.svg
1796770507 cloud-system/amazon/rds.svg
1796770507 cloud-system/amazon/sqs.svg
1796770507 cloud-system/amazon/lambdas.svg
1796770510 .c4drill-render-cache.json
```

**Run 2 (unchanged schema — ZERO renders, the conclusive proof):**

```
1796770507 cloud-system.svg            <- unchanged
1796770507 cloud-system/cloud.svg      <- unchanged
1796770507 cloud-system/amazon.svg     <- unchanged
1796770507 cloud-system/amazon/rds.svg <- unchanged
1796770507 cloud-system/amazon/sqs.svg <- unchanged
1796770507 cloud-system/amazon/lambdas.svg <- unchanged
1796770510 .c4drill-render-cache.json  <- unchanged (Flush no-op iff no figure rendered)
```

**Run 3 (one-line edit: PostgreSQL -> PostgreSQL16 in the pg unit name — exactly the 2 ground-truth figures re-render):**

```
1796770507 cloud-system.svg            <- skipped
1796770507 cloud-system/cloud.svg      <- skipped
1796770525 cloud-system/amazon.svg     <- RE-RENDERED (C2 parent carries the child)
1796770525 cloud-system/amazon/rds.svg <- RE-RENDERED (the C3 figure showing pg)
1796770507 cloud-system/amazon/sqs.svg <- skipped
1796770507 cloud-system/amazon/lambdas.svg <- skipped
1796770525 .c4drill-render-cache.json  <- advanced (dirty Flush: a figure rendered)
```

Counts match the ground truth exactly: 2 of 6 figures re-render on the visible edit, 0 on the unchanged run.

## Decisions Made

- **Hash the graph, not a re-derived input list.** The plan's ground truth enumerates five input classes; every one of them materializes into the `*graph.Graph` built by `BuildGraphWithPath` (nodes carry visible + collapsed-descendant names and descriptions, ExploreURL/Navigation carry the nav data, Opts carry the render flags, the graph exists only after the front half resolved). EE8 proved the graph byte-stable across processes, so `json.Marshal` is a deterministic serialization — hashing it captures all five classes at once.
- **png/plantuml exclusion.** A png figure writes TWO files (raster + sibling HTML navigation doc); skipping on the raster alone could leave a deleted sibling unrecovered. Plantuml writes through its own `.puml` layout, so the format-string path computation would target the wrong file. Both keep full renders in v1 (owner-fixed deferral, per the plan's gray areas).
- **Fixture adjustment for the wiring tests.** The raw `multiSystemModel` leaves collapsed containers without child names, so a pg rename reaches only ONE figure (sys.db) — not the two the plan expects. The tests use a variant with per-unit `expanded` lists mirroring cloud-system's structure (sys expands db, db expands pg), which reproduces the ground-truth 2-figure sensitivity exactly.
- **GUI test file name.** The plan names `export_rendercache_test.go`; the repo's testpackage linter (`.golangci.yml` skip-regexp `_internal_test\.go$`) requires internal-package test files to match that pattern, so the file is `export_rendercache_internal_test.go` (package `app`), following the `render_internal_test.go` precedent.

## Deviations from Plan

### Adjusted Test Expectations (plan facts vs fixture reality)

**1. "All 5 figures skip" after appending sys4 is unachievable — adjusted to 4 skips + C1 re-render.**
- **Found during:** Task 3 fixture verification (empirical graph-JSON comparison before writing the RED tests).
- **Issue:** The C1 context diagram's input set includes EVERY top-level unit (`GenerateC1View` iterates all of `modelUnitOrder`), so appending a top-level unit IS an edit to C1's input set — C1 legitimately re-renders. The plan's must-have truth ("an edit that does not affect figure P's input set does not re-render P") is consistent with this: sys4 is not "elsewhere" for C1.
- **Fix:** `TestProcessViewUnrelatedEditSkipsUnaffectedFigures` asserts the true behavior: exactly 1 figure renders (C1) and the 4 figures whose input set excludes sys4 skip. The plan's own requirement-(a) truth still holds end to end for those four.
- **Committed in:** `385561f`.

**2. "Rename pg re-renders 2 figures" needs a fixture with per-unit expansion.**
- **Found during:** Task 1/3 fixture verification.
- **Issue:** With the raw `multiSystemModel`, collapsed containers carry no child names — a pg rename changes only the sys.db figure (1 figure, not 2). The cloud-system ground truth produces 2 figures because its authors declared per-unit expanded lists (rds expands pg inside amazon's C2).
- **Fix:** The hash and wiring tests use a fixture variant with per-unit `expanded` lists mirroring cloud-system's structure; a pg rename then changes exactly the 2 figures the plan names (sys.db — the figure showing pg — and sys — the parent carrying the child). The plan's expected counts (2 render, 3 skip) are met exactly.
- **Committed in:** `4b95fb7` (hash level), `385561f` (loop level).

**3. "Unlinked sys4" cannot validate.**
- **Found during:** Task 1 RED run.
- **Issue:** The validator rejects fully unlinked units ("unit sys4 has no incoming or outgoing links"), so the plan's unlinked-unit edit is unrealizable in a valid model.
- **Fix:** The unrelated-edit fixture appends sys4 linked only to the already-external `ext` unit — the link stays outside every existing subtree, keeping the edit invisible from all non-C1 figures.
- **Committed in:** `4b95fb7`, `385561f`.

### Auto-fixed Issues

**1. [Rule 1 - Bug] json.Marshal error check (errchkjson).**
- **Found during:** Task 1 lint pass.
- **Issue:** The plan's blank-identifier Marshal contract leaves a NaN label ratio unhandled (float64 is errchkjson-unsafe); a nil payload would silently freeze the cache.
- **Fix:** Explicit error check degrading to a never-matching fail-open sentinel (`unhashableInput`) — the cache can cost time, never correctness.
- **Committed in:** `4b95fb7`.

---

**Total deviations:** 3 expectation adjustments + 1 auto-fix.
**Impact on plan:** All adjustments preserve the plan's intent and truths; the e2e outcomes match the plan's expected counts exactly (0 renders unchanged / 2 renders on the visible edit).

## Issues Encountered

- The repo's full `golangci-lint run ./...` gate has 52 PRE-EXISTING issues on master (linter-name drift: `.golangci.yml` disables the v1 name `exhaustruct` but golangci-lint v2.15 runs it as `exhaustruct_v5`, plus musttag inherently firing on the deliberately untagged `graph.Graph` the plan mandates marshaling). Per the scope boundary these are out of scope and NOT fixed; this task's own files contribute zero issues under the full gate, and both quick-task gates are clean:
  - `golangci-lint run --default=none --enable=gocognit,godox,prealloc,gosec,nolintlint ./...` — 0 issues.
  - `golangci-lint run --default=none --enable=gocognit,godox,prealloc ./...` — 0 issues.
- `internal/render/integration_test.go` was already unformatted on master (pre-existing; left untouched per the no-gofmt-unrelated-files constraint).

## Verification Summary

- `go test ./... -count=1` green, EE8 anchors in `cmd/c4drill/expanded_order_test.go` green UNMODIFIED (git status confirms the file untouched).
- Both lint gates clean (see above).
- E2E triple-run proof pasted above: zero renders on the unchanged second run (manifest mtime unchanged is the conclusive observable), exactly 2 ground-truth figures on the one-line edit.

## Next Phase Readiness

- Deferred by owner decision (plan gray areas): png figures (two-artifact skip check), --expanded single-diagram mode, manifest pruning of stale entries, regenerating committed example SVGs.
- Natural follow-up once the single-file path is proven in the field: extend the skip guard to png figures by checking BOTH artifacts' recorded outputs.

---
*Phase: quick-261209-1kf*
*Completed: 2026-12-09*

## Self-Check: PASSED

All 8 created files exist on disk; all 3 task commits (4b95fb7, 151d826, 385561f) present; EE8 anchors show zero diff vs base 76e95df and both anchor tests green unmodified; full suite green.
