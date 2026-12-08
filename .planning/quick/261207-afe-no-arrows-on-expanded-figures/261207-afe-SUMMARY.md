---
phase: quick-261207-afe
plan: 01
subsystem: rendering
tags: [c4, graphviz, dot, view-generation, deep-links, compound-edges]
requires:
  - phase: quick-260831-01u
    provides: root-compact guard (a)/(b), visible-cluster rendering the fix builds on
provides:
  - AFE-01 — compact C1 root resolves deep links to the nearest visible unit; CTX-02 chain unfolding is C2/C3-only
  - AFE-02 — builder node-endpoint invariant (rendersAsClusterEntry drop guard in buildEdges walkers)
  - AFE-03 — converter compound machinery removed (no ltail/lhead/compound=true anywhere)
  - Regenerated deepcross golden + re-specced COMPAT-01 lock + README/skills root-rule wording
affects: [view generation, graph builder, dot/svg converter, goldens, docs]
tech-stack:
  added: []
  patterns:
    - "arrow-endpoint invariant: edges with cluster-rendered endpoints are dropped at the builder, never re-anchored"
key-files:
  created: []
  modified:
    - internal/view/scope.go
    - internal/view/scope_test.go
    - internal/view/integration_test.go
    - internal/graph/builder.go
    - internal/graph/builder_test.go
    - internal/render/converter.go
    - internal/render/integration_test.go
    - cmd/c4drill/root_test.go
    - cmd/c4drill/testdata/deepcross.dot
    - README.adoc
    - skill/SKILL.md
    - plugins/c4drill/skills/c4drill-toml/SKILL.md
    - plugins/c4drill/opencode/skills/c4drill-toml/SKILL.md
key-decisions:
  - "C1 root is a context view at cluster granularity: deep targets live on drill-downs; issue #23 frame-anchoring replaced by dropping cluster-endpoint edges (aggregates draw between nearest visible nodes)"
  - "ensureDeepLinkChain kept for C2/C3 (registerDeepLinkChains + cross-link resolvers); only the resolveBoundaryLink call was removed"
patterns-established:
  - "rendersAsClusterEntry/entryRendersAsCluster: single predicate for cluster-render dispatch and the edge drop guard"
requirements-completed: [AFE-01-ROOT-NO-UNFOLD, AFE-02-NODE-ENDPOINTS-ONLY, AFE-03-NO-FRAME-ARROWS, AFE-04-C2C3-UNTouched]
duration: 15min
completed: 2026-12-07
status: complete
---

# Quick Task 261207-afe: No Arrows on Expanded Figures Summary

**C1 root renders expanded clusters only for author-declared expansions; every arrow is node-to-node (builder drop guard), and the issue-#23 compound ltail/lhead machinery is deleted from the converter.**

## Performance

- **Duration:** ~15 min (2026-12-07T18:45:59Z → 19:00:20Z)
- **Tasks:** 4/4
- **Files modified:** 13
- **Full suite:** `go test ./... -count=1` — 19 packages ok, 0 failures

## Accomplishments

- **AFE-01:** `resolveBoundaryLink` no longer calls `ensureDeepLinkChain` — deep links at the compact C1 root resolve to the nearest visible unit (top-level box or visible subunit of an author-declared expansion). Guard (a), D-13 length semantics, mirror skip, and boundary node creation unchanged. Remaining `ensureDeepLinkChain` call sites are C2/C3 only (`registerDeepLinkChains`, `addResolvedCrossLink`, `addResolvedCrossLinkFrom`).
- **AFE-02:** new `rendersAsClusterEntry`/`entryRendersAsCluster` predicate factored out of the cluster dispatch (pure refactor at `buildC1ViewGraph`/`placeInternalEntry`) and reused as a drop guard in `processOutgoingLinks`/`processIncomingLinks`: an edge whose drawn source or target renders as a cluster is dropped at all levels.
- **AFE-03:** converter reverted to plain nodeMap endpoint lookup — `clusterIndex`, `firstNodeIn`, `resolveEndpoint`, the `compound=true` graph flag, and `ltail`/`lhead` emission (incl. the rank-reverse cluster swap) are gone. No other package referenced the removed helpers.
- **AFE-04:** all C2/C3 chain tests untouched and green (`TestGenerateC2View_DeepCrossLinkTargetChain`, `TestGenerateC3View_DeepLinkTargetsAttachAtTrueUnit`, `TestViewAncestorChainInvariant`, C2/C3 unfold marks).
- **TDD:** every requirement landed RED first (`556ed24` view RED, `ea01a31` graph/render RED), then GREEN (`64c72b3`, `be3ea73`).

## Task Commits

1. **Task 1: AFE-01 — C1 root stops unfolding deep-link chains** — `556ed24` (test RED) + `64c72b3` (fix GREEN)
2. **Task 2: AFE-02/03 — node-endpoint invariant + compound machinery removal** — `ea01a31` (test RED) + `be3ea73` (fix GREEN)
3. **Task 3: Goldens and end-to-end locks** — `efaae70` (test + regenerated golden)
4. **Task 4: Docs — nesting-context wording** — `08d9727` (docs)

## Files Created/Modified

- `internal/view/scope.go` — CTX-02 block removed from `resolveBoundaryLink`; rewritten comment records the owner directive
- `internal/view/scope_test.go` — new `TestGenerateC1View_ActorDeepLinkResolvesToCollapsedBox`; `DeepLinkTargetKeepsContainerChain` re-specced as `DeepLinkTargetResolvesToCollapsedAncestor`; expandedC1Model family re-specced; `ExternalLinkNoChain` extended as the universal no-chain lock
- `internal/view/integration_test.go` — `NoNestedBoundaryPollution` (5 top-level units only, deep links → linuxSystem), `VisibleSubunitEdges`/`VisibleSubunitExploreLink` (subunit = node, explore URL on node), `C1EdgeResolution` (system box carries the aggregated externaldb link)
- `internal/graph/builder.go` — `rendersAsClusterEntry`/`entryRendersAsCluster` + drop guards in both link walkers
- `internal/graph/builder_test.go` — new `TestBuildEdges_DropsClusterEndpointEdges` + `TestBuildEdges_NodeEndpointInvariant` (+ shared `clusterEndpointView`, `deepClusterFixture`, `deepCrossFixture`, `edgePairs` helpers); `DeepLinkTargetRendersInsideUnfoldedCluster` re-specced as `DeepLinkTargetResolvesToCollapsedNode`; `TestC1RootStaysCompactOnDeepCrossFixture` re-derived (visible subunits as nodes, endpoints depicted AND node-rendered); `TestBuildGraph_ExpandedClusterRendersNestedSubClusters` and the `TestClusterReferenceURL_RenderedDOT` deep-link subtest re-specced to collapsed-node shapes
- `internal/render/converter.go` — compound machinery deleted (see AFE-03)
- `internal/render/integration_test.go` — issue-#23 regression re-specced: aggregated edge draws `s.edge -> s.aaa` node pair; negative asserts for `ltail`/`lhead`/`compound=true`
- `cmd/c4drill/root_test.go` — `TestCompat01_ValidTomlAllCollapsed`: one collapsed app node, `user -> app`, single content-wrapper cluster
- `cmd/c4drill/testdata/deepcross.dot` — regenerated golden (eyeballed, below)
- `README.adoc`, `skill/SKILL.md`, both plugin SKILL.md copies — root rule bullet (v1.28) + C2/C3 scoping of true-target links

## deepcross Golden Eyeball (no blind re-baselining)

Structural diff old → new golden:

- **Gone:** chain clusters `"cluster_actors.identity"`, `"cluster_yic.pipeline"`, `"cluster_yic.pipeline.ingest"`, `"cluster_yic.pipeline.store"`; the one `lhead="cluster_yic.pipeline.store"` compound edge; the `compound=true` graph attribute; chain leaf nodes (sessionMgr, tokenApi, ingest.api, warehouse).
- **Kept/added:** author-expanded clusters only (`cluster_actors`, `cluster_yic`) + invisible `cluster___content` wrapper; the expanded units' direct visible subunits now render as collapsed nodes with 🔍 + drill URLs (`actors.identity`, `actors.audit`, `yic.pipeline`); top-level boundary nodes unchanged (webUser, mobileUser, adminCli, metricsScraper).
- **Edges: exactly six, all node↔node, zero ltail/lhead/compound:**
  - `webUser -> actors.identity`, `mobileUser -> actors.identity` (deep links resolve to the visible box)
  - `actors.identity -> actors.audit` (within-cluster aggregate of tokenApi→ledger)
  - `actors.audit -> yic.pipeline` (aggregate of archive→ingest.api)
  - `yic.pipeline -> adminCli` (linkFrom source resolves to the visible box)
  - `metricsScraper -> yic.pipeline`
- Matches `TestC1RootStaysCompactOnDeepCrossFixture`'s re-derived expected node set (7 nodes) and the code-derived resolution walk.

## Reporter Model Eyeball (multinode.c4d, read-only input outside repo)

`go run ./cmd/c4drill .../multinode.c4d -f dot -o /tmp/mn`, then grepped the root DOT:

- `grep -c "ltail\|lhead\|compound" /tmp/mn/multinode.dot` → **0**
- Root edges — exactly the six must_haves arrows, all box↔box:
  - `actors.user -> server1.mgmt`
  - `actors.admin -> server1.mgmt`
  - `server1.mgmt -> server1.gpu`
  - `server1.mgmt -> server2.gpu`
  - `server1.gpu -> rdmalink`
  - `server2.gpu -> rdmalink`
- Root clusters: `cluster_actors`, `cluster_server1`, `cluster_server2` (author-expanded only) + content wrapper. `server1.gpu` and `server2.gpu` render as collapsed NODES (symmetric, with 🔍 affordance) — the unauthorized mgmt/gpu chain unfoldings are gone.

## Decisions Made

- Followed the plan's design decision: CTX-02 at the C1 root superseded; issue #23 intent (aggregates must not vanish) preserved via nearest-visible-node pairing, its frame-anchoring mechanism removed.
- README/skills annotate the new root rule as **v1.28** (mirroring the `(v1.21)`/`(v1.22)` section qualifiers; last shipped release is v1.27.0).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - blocking] Additional chain-pinned tests outside the plan's re-spec list**
- **Found during:** Task 2 (`go test ./internal/graph/` after the builder change)
- **Issue:** `TestBuildGraph_ExpandedClusterRendersNestedSubClusters` and the `TestClusterReferenceURL_RenderedDOT` "chain-unfolded cluster" subtest pin the removed C1 chain-cluster shapes; they fail until re-specced (the plan's list named only the two builder tests and the render #23 test).
- **Fix:** re-specced both to the AFE-01 shapes — iam renders as a collapsed node with 🔍 + node explore URL; the reference-URL subtest now pins node-side drill-down-wins precedence on the deep-linked collapsed node.
- **Files modified:** `internal/graph/builder_test.go`
- **Verification:** `go test ./internal/graph/ ./internal/render/ -count=1` green; full suite green.
- **Committed in:** `be3ea73`

**2. [Rule 1 - bug] Plan's hand-derived deepcross edge list was partially imprecise**
- **Found during:** Task 3 (golden regeneration)
- **Issue:** the plan's expected list named `.ingest`/`.store`-suffixed endpoints (e.g. `yic.pipeline→yic.pipeline.store`); those units are not visible at the fixed root, and a `yic.pipeline→yic.pipeline.store` edge would violate the very invariant being shipped.
- **Fix:** kept the actual, code-derived six-edge set (documented above); the invariant (all node↔node, zero compound) and the compactness contract hold exactly as specified.
- **Files modified:** none beyond the planned golden.
- **Verification:** golden diff eyeball + `TestDeeplinkRootCompactGolden` + `TestC1RootStaysCompactOnDeepCrossFixture`.
- **Committed in:** `efaae70`

**3. [Rule 3 - blocking] TestCompat01 assert quoting**
- **Found during:** Task 3
- **Issue:** first RED run showed the DOT emits `user -> app` (bare identifier), not `user -> "app"`.
- **Fix:** assert string adjusted; all other new asserts passed unchanged on first run.
- **Committed in:** `efaae70`

**Total deviations:** 3 auto-fixed (2× Rule 3, 1× Rule 1). **Impact:** no scope creep — all fixes were required to land the planned contract with green suites.

## Issues Encountered

None beyond the deviations above. Baseline at HEAD f27a4e8 was fully green before work started; working tree was clean except the untracked plan directory.

## Accepted Trade-off (for the owner, from gray_areas)

- Per-agent arrows (mgmt→nodeagent/kubelet/worker) no longer appear at the C1 root. If wanted, declare the expansion authorially (e.g. `gpu` box with `expanded: [kubelet, nodeagent, worker]`) — arrows to those children then render legally node↔node.
- The stale header comment in the reporter's multinode.c4d describing per-agent length hints needs an author-side wording update (file lives outside this repo; not touched).

## User Setup Required

None.

## Next Phase Readiness

- Full suite green at `08d9727`; ready for the release/docs flow (README already carries the v1.28 qualifier).
- No stubs introduced; no threat-surface changes (rendering logic only, no new inputs/endpoints).

## Self-Check: PASSED

- Files: all 13 modified files exist on disk and are committed.
- Commits: `556ed24`, `64c72b3`, `ea01a31`, `be3ea73`, `efaae70`, `08d9727` all present on master (verified via `git log f27a4e8..HEAD`).
- Full suite re-run at final HEAD: 19 ok / 0 fail.

---
*Quick task: 261207-afe*
*Completed: 2026-12-07*
