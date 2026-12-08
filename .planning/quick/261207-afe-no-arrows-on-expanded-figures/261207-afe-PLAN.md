---
phase: quick-261207-afe
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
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
autonomous: true
requirements: [AFE-01-ROOT-NO-UNFOLD, AFE-02-NODE-ENDPOINTS-ONLY, AFE-03-NO-FRAME-ARROWS, AFE-04-C2C3-UNTouched]
must_haves:
  truths:
    - "The C1 root renders expanded clusters ONLY for author-declared expansions (properties.expanded / unit.expanded); CTX-02 deep-link chains never unfold at the root — a deep link into a collapsed unit resolves to its nearest visible ancestor (proven on deepcross and on the reporter's multinode shape)"
    - "No generated view draws an edge whose logical endpoint renders as a cluster: buildEdges drops such links (invariant guard), and the converter emits no compound ltail/lhead edges — the issue-#23 first-node anchoring is removed, aggregated edges of collapsed subtrees draw between the nearest visible NODE pair instead (verified experimentally: 0 compound edges on multinode)"
    - "C2/C3 drill-down views keep the full nesting-context contract (registerDeepLinkChains, wrapping, true-target edges); their committed tests stay green unchanged"
    - "Reporter's model renders the root as: user→mgmt, admin→mgmt, mgmt→server1.gpu, mgmt→server2.gpu, server1.gpu→rdmalink, server2.gpu→rdmalink — all box↔box, both GPU-узлы collapsed and symmetric, zero ltail/lhead/compound in the DOT"
  artifacts:
    - path: "internal/view/scope.go"
      provides: "C1 boundary resolution without chain unfolding (ensureDeepLinkChain call removed from resolveBoundaryLink)"
    - path: "internal/graph/builder.go"
      provides: "rendersAsClusterEntry helper + drop guard in buildEdges (node-endpoint invariant, all levels)"
    - path: "internal/render/converter.go"
      provides: "compound-edge machinery removed (clusterIndex/firstNodeIn/resolveEndpoint reduced to node lookup; no compound=true, no ltail/lhead)"
    - path: "internal/view/scope_test.go"
      provides: "RED→GREEN: C1 deep link resolves to the collapsed box, no VisiblePaths/UnfoldChain at C1; re-specced C1 CTX-02 pins"
    - path: "internal/render/integration_test.go"
      provides: "Re-specced issue-#23 regression: aggregated edge draws between node pair s.edge→s.aaa, output contains no ltail/compound"
    - path: "cmd/c4drill/testdata/deepcross.dot"
      provides: "Regenerated compact-root golden pinning the new C1 semantics"
  key_links:
    - from: "internal/view/scope.go (resolveBoundaryLink)"
      to: "internal/graph/builder.go (buildEdges)"
      via: "resolved links land on node-rendered entries only after chain removal; builder guard is the mechanical backstop"
      pattern: "ensureDeepLinkChain|ResolvedLinks"
    - from: "internal/graph/builder.go (buildEdges guard)"
      to: "internal/render/converter.go (createEdges)"
      via: "no cluster-endpoint edge reaches the converter, so compound emission is dead code and gets deleted"
      pattern: "rendersAsClusterEntry|nodeMap\\["
---

<objective>
Owner directive (07.12.2026, multinode.c4d report): «все стрелки должны начинаться и заканчиваться на не-развёрнутых юнитах» — every drawn arrow must start and end on units rendered as nodes. The C1 root of
`docs/architecture/multinode/multinode.c4d` (yic-mn-arch-doc) violates this twice over:

1. **Unauthorized expansion.** CTX-02 deep-link chains unfold units the author never expanded: `server1.mgmt` becomes a cluster (to reveal `gateway` for `user→gateway`), `server2.gpu` becomes a cluster (to reveal `nodeagent`/`kubelet`/`worker` for the mgmt links). The author expanded exactly `actors, server1, server2` — one level.
2. **Frame-anchored arrows.** Edges whose logical endpoint is such a cluster (aggregates of hidden descendants: `rdma→rdmalink` on `server2.gpu`; `scheduler/registry/pool/clusterstatus/k3s/frontend→gpu-children` on `mgmt`) hit the issue-#23 converter path: anchored on the FIRST node inside the cluster (`firstNodeIn`) and clipped at the cluster frame via compound `ltail`. The rendered SVG shows 6 arrows growing out of the dashed frames of «Узел управления» and «GPU-узел», with false attribution (`nodeagent→rdmalink` where the model says `rdma→rdmalink`; `gateway→worker` where the model says `frontend→worker`).

Root cause verified experimentally on HEAD f27a4e8 (investigation session 2026-12-07): disabling ONLY the `ensureDeepLinkChain` call in `resolveBoundaryLink` (scope.go:375) yields 0 compound edges and exactly the six box↔box arrows listed in the truths — the compact, symmetric root the author's `expanded` list asks for. C2/C3 views of the same model are already clean (all edges node↔node): the artifact is C1-only, introduced by the CTX-02-at-root combination with the #23 anchoring.

Design decision (recorded): CTX-02 at the C1 root is superseded — the root is a context view at cluster granularity, deep targets live on the drill-downs (where CTX-02 keeps its full contract). Issue #23's intent ("aggregated edges must not vanish") is preserved by drawing them between the nearest visible NODE pair; its frame-anchoring mechanism is removed. An author who wants inner units visible at the root declares the expansion explicitly (`expanded`), after which arrows to those children are node↔node and legal.

Consequence for the reporter's model (accepted): the root aggregates mgmt→GPU relations into box-level arrows (`mgmt→server1.gpu`, `mgmt→server2.gpu`); the length hints on links to `nodeagent`/`kubelet`/`worker` no longer have per-agent arrows at the root (they were already inert there — D-13 strips length on resolved sources), and the header comment in multinode.c4d describing them will need a wording update by the author. The «GPU-узлы под узлом управления» placement survives via ordinary ranking.

Output: green `go test ./... -count=1` with RED→GREEN tests per requirement, regenerated deepcross golden, updated README nesting-context wording.
</objective>

<execution_context>
@/Users/nil/DiskD/W/Djarvur/c4drill/.zcode/get-shit-done/workflows/execute-plan.md
@/Users/nil/DiskD/W/Djarvur/c4drill/.zcode/get-shit-done/templates/summary.md
</execution_context>

<context>
Reporter's files (read-only, outside repo):
@/Users/nil/DiskD/W/yadro/yic-mn-arch-doc/docs/architecture/multinode/multinode.c4d
@/Users/nil/DiskD/W/yadro/yic-mn-arch-doc/docs/architecture/multinode/multinode.svg

Prior decisions this task supersedes or builds on:
@.planning/quick/260831-01u-fix-three-rendering-bugs-from-todos-pend/260831-01u-PLAN.md
@.planning/quick/260831-01u-fix-three-rendering-bugs-from-todos-pend/260831-01u-SUMMARY.md

Source (read once each; line numbers verified on HEAD f27a4e8):
@internal/view/scope.go
@internal/graph/builder.go
@internal/render/converter.go
@internal/view/scope_test.go
@internal/render/integration_test.go
@cmd/c4drill/root_test.go
</context>

<interfaces>
<!-- Key contracts the executor needs. Extracted from HEAD f27a4e8; no exploration needed. -->

From internal/view/scope.go — the C1 chain-unfolding site (AFE-01 target, line 374-378):
```go
// CTX-02: when the peer is a real model path strictly under the resolved
// depicted ancestor, register the ancestor chain as visible entries and
// point the edge at the TRUE target instead of the collapsed ancestor.
// fix 260831-01u (root-compact) guard (b): chains unfold only for genuine deep links
// — the source lives OUTSIDE the peer's top-level system. ...
if topLevelKey(resolvedSource) != topLevelKey(resolved) &&
    ensureDeepLinkChain(v, m, resolved, link.Peer) {
    resolvedLink.Peer = link.Peer
}
```
Guard (a) at scope.go:343-345 (`strings.HasPrefix(resolvedSource, resolved+".")` → skip) STAYS —
it suppresses edges into a peer's own depicted subtree and is chain-independent.
`ensureDeepLinkChain` itself STAYS — C2/C3 still call it (registerDeepLinkChains, addResolvedCrossLink/From).
`topLevelKey` stays (used by sortBoundaryNodes).

From internal/graph/builder.go — the edge walk where the invariant guard lands (AFE-02):
```go
// processOutgoingLinks, line 1363:
for _, link := range links {
    if !isTargetInView(v.Units, link.Peer) {
        continue
    }
    ...
```
Mirror site in processIncomingLinks (line 1417). Cluster-rendering predicate already exists in
dispatch form at builder.go:302 (`(entry.IsExpanded || entry.UnfoldChain) && len(entry.Unit.Subunits) > 0`)
and placeInternalEntry:196 — factor it into `rendersAsClusterEntry(v, path) bool` and reuse.

From internal/render/converter.go — the issue-#23 machinery to remove (AFE-03):
```go
clusterIndex (234-249), firstNodeIn (255-271), resolveEndpoint (279-299),
createEdges compound block (302-344): resolveEndpoint calls at 322-323,
compound flag 316/329, compound=true emission 337-341,
createEdge signature carries sourceCluster/targetCluster (ltail/lhead emission, incl. rank-reverse swap).
```
Revert to pre-dc5f4db shape: endpoints = nodeMap lookup; missing endpoint → skip (unchanged fallback).

Tests pinning current C1 chain behavior (re-spec list, verified on HEAD):
- cmd/c4drill/root_test.go:637-683 TestCompat01_ValidTomlAllCollapsed — asserts cluster_app,
  "app.api" node, user→app.api TRUE-target edge, 2 subgraph cluster_ count at C1.
- cmd/c4drill/root_test.go:1865 TestDeeplinkRootCompactGolden — deepcross.dot golden (regenerate).
- internal/view/scope_test.go — deepLinkChainModel family: ~610-625 (D-09 + chain registration),
  ~1460-1475 (worker.UnfoldChain — check level; C1 cases re-spec, C2/C3 stay),
  ~1592-1610 (linuxSystem.UnfoldChain + VisiblePaths), TestGenerateC1View_ExternalLinkNoChain
  (~1615+, trivially green after fix — keep as the no-chain lock).
- internal/view/integration_test.go:488 TestBuildGraphExpandedC1VisibleSubunitEdges — C1 CTX-02/03 graph asserts.
- internal/render/integration_test.go:243-325 TestIntegrationPartiallyExpandedChainKeepsCollapsedSubtreeEdges —
  the issue-#23 regression (asserts s.edge.gw cluster + anchored s.edge.gw.router→s.aaa + ltail).
</interfaces>

<tasks>

<task type="auto" tdd="true">
  <name>Task 1: AFE-01 — C1 root stops unfolding deep-link chains</name>
  <files>internal/view/scope.go, internal/view/scope_test.go, internal/view/integration_test.go</files>
  <behavior>
    - NEW test (RED first): a C1 view of a model with a cross-system deep link (external actor → collapsed-unit descendant) asserts the peer resolves to the nearest visible ancestor box (ResolvedLinks[0].Peer == the collapsed top-level/visible-subunit path), and that NO entry under that ancestor is registered in Units/VisiblePaths and NO entry carries UnfoldChain. On unfixed HEAD this fails (the chain registers + marks UnfoldChain today).
    - TestGenerateC1View_ExternalLinkNoChain stays green unchanged (becomes the universal lock — extend its comment: at C1 NO link ever chains).
    - Re-spec the C1 CTX-02 pins in scope_test.go (deepLinkChainModel family) and view/integration_test.go:488 to the new contract — deep link resolves to the visible box; the collapsed unit keeps HasSubunits + 🔍 affordance; no nested chain cluster at C1. C2/C3 chain tests (registerDeepLinkChains, C2/C3 unfold marks) stay green UNTOUCHED.
    - Guard (a) (scope.go:343) keeps its behavior; resolveBoundaryLink otherwise unchanged (D-13 length semantics, mirror skip, boundary node creation).
  </behavior>
  <action>
    TDD: write/flip the view tests first, commit RED, then fix, commit GREEN.

    1. scope.go resolveBoundaryLink: delete the CTX-02 block (lines ~368-378: the comment, the `topLevelKey(resolvedSource) != topLevelKey(resolved)` condition, the ensureDeepLinkChain call, the `resolvedLink.Peer = link.Peer` override). resolvedLink.Peer stays `resolved` (the nearest visible ancestor). Rewrite the surrounding comment: C1 resolves deep links to the nearest visible unit; chains are a C2/C3 contract (owner directive 07.12.2026 — arrows only on non-expanded units; the root shows author-declared expansions only).
    2. Do NOT touch: ensureDeepLinkChain, insertAdjacentToAncestor, registerDeepLinkChains, addResolvedCrossLink/addResolvedCrossLinkFrom, guard (a), topLevelKey. Verify with `grep -n "ensureDeepLinkChain" internal/view/scope.go` that remaining call sites are C2/C3 only (registerDeepLinkChains + the two cross-link resolvers).
    3. TestCompat01_ValidTomlAllCollapsed (cmd/c4drill/root_test.go) belongs to Task 3's golden pass but will already fail at this step if run — that is expected; the wave commits tests+fix together per file scope (run the full suite at wave end, Task 3).
  </action>
  <verify>
    <automated>cd /Users/nil/DiskD/W/Djarvur/c4drill && go test ./internal/view/ -count=1 && go build ./... </automated>
  </verify>
  <done>internal/view suite green; no C1 code path calls ensureDeepLinkChain; new RED→GREEN test committed; C2/C3 chain tests untouched and green.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: AFE-02/03 — node-endpoint invariant + compound machinery removal</name>
  <files>internal/graph/builder.go, internal/graph/builder_test.go, internal/render/converter.go, internal/render/integration_test.go</files>
  <behavior>
    - NEW builder test (RED first): a hand-built C1 view containing an edge whose source or target entry is cluster-rendered (IsExpanded or UnfoldChain, with subunits) asserts buildEdges DROPS that edge, and a companion test asserts every surviving edge endpoint is node-rendered (the invariant, expressed via the new helper).
    - Re-specced issue-#23 regression (render/integration_test.go:243): the aggregated collapsed-subtree edge still exists at graph level but as `s.edge -> s.aaa` (nearest visible NODE pair — after Task 1 the chain cluster s.edge.gw no longer exists at C1); SVG asserts change to `u&#45;&gt;s.edge` and `s.edge&#45;&gt;s.aaa`; ADD negative asserts: output contains no `ltail`, no `lhead`, no `compound=true`. Update the test's comments: #23's intent (no vanishing aggregates) preserved, frame anchoring superseded by the node-endpoint invariant (owner directive 07.12.2026).
    - Converter after cleanup produces byte-identical output for every graph whose edges are node-endpoint (all real graphs post-fix) — existing converter/renderer tests stay green.
  </behavior>
  <action>
    TDD: builder tests first (RED), then implement (GREEN).

    1. builder.go: add `rendersAsClusterEntry(v *view.View, path string) bool` (entry exists, `(IsExpanded || UnfoldChain) && len(Unit.Subunits) > 0`); reuse the same predicate at buildC1ViewGraph:302 and placeInternalEntry:196 (no behavior change — pure refactor). In processOutgoingLinks and processIncomingLinks, skip links where `rendersAsClusterEntry(v, path)` (drawn source) or `rendersAsClusterEntry(v, link.Peer)` (drawn target). Comment: the arrow-endpoint invariant — an expanded figure conveys containment; its relationships live on its own drill-down view; dropping (not re-anchoring) is the contract (arbitrary-child anchoring fabricates relations, issue #23 supersession).
    2. converter.go: reduce resolveEndpoint to a nodeMap lookup returning `(*cgraph.Node, "")` (or inline it); delete clusterIndex, firstNodeIn, the clusters parameter threading, the compound flag + `compound=true` emission, and the sourceCluster/targetCluster parameters + ltail/lhead emission in createEdge (incl. the rank-reverse swap). Keep the nil-endpoint skip. This reverts dc5f4db's converter hunk; the invariant guard in the builder is its principled replacement.
    3. Confirm no other package calls the removed converter helpers (grep clusterIndex/firstNodeIn/resolveEndpoint across repo).
  </action>
  <verify>
    <automated>cd /Users/nil/DiskD/W/Djarvur/c4drill && go test ./internal/graph/ ./internal/render/ -count=1 && go vet ./internal/... </automated>
  </verify>
  <done>Builder guard drops cluster-endpoint edges (test-proven); converter has no compound/ltail/lhead code path; graph+render suites green.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 3: Goldens and end-to-end locks</name>
  <files>cmd/c4drill/testdata/deepcross.dot, cmd/c4drill/root_test.go</files>
  <behavior>
    - deepcross.dot regenerated from the fixed binary and TestDeeplinkRootCompactGolden green against it. Expected shape (derive by hand, then diff): root clusters = actors, yic (author-expanded only) + content wrapper; edges webUser→actors.identity, mobileUser→actors.identity, adminCli←yic.pipeline.ingest, metricsScraper→yic.pipeline.store, actors.audit→yic.pipeline.ingest, yic.pipeline→yic.pipeline.store — all node↔node, zero ltail/compound.
    - TestCompat01_ValidTomlAllCollapsed re-specced: app renders as ONE collapsed node (`app\t[` present, NO `subgraph cluster_app`, no `app.api` node), edge `user -> "app"`, exactly 1 `subgraph cluster_` (the content wrapper), `Application 🔍` affordance kept.
    - Full `go test ./... -count=1` green.
  </behavior>
  <action>
    1. Re-spec TestCompat01 asserts (see behavior), run — RED is expected to cover only the chain-dependent asserts.
    2. Regenerate the golden: `go run ./cmd/c4drill testdata/deepcross.toml -f dot -o /tmp/golden && cp /tmp/golden/deepcross.dot testdata/` — eyeball the diff against the old golden (must show: chain clusters/nodes gone, edges re-paired to visible boxes, compound attributes gone; node set otherwise identical) and record the eyeball check in the summary (house rule: no blind re-baselining).
    3. Run the full suite; fix any remaining C1-chain-pinned asserts found outside the Task 1/2 re-spec list (expected: none).
    4. Reporter model eyeball (not committed — file lives outside the repo): `go run ./cmd/c4drill /Users/nil/DiskD/W/yadro/yic-mn-arch-doc/docs/architecture/multinode/multinode.c4d -f dot -o /tmp/mn` then grep the root DOT for `ltail|lhead|compound` (expect 0 matches) and list edges (expect exactly the six box↔box arrows from must_haves). Paste the result into the summary.
  </action>
  <verify>
    <automated>cd /Users/nil/DiskD/W/Djarvur/c4drill && go test ./... -count=1 && grep -c "ltail\|lhead\|compound" /tmp/mn/multinode.dot; test $(grep -c "ltail\|lhead\|compound" /tmp/mn/multinode.dot) -eq 0 </automated>
  </verify>
  <done>Full suite green; deepcross golden re-pinned with eyeballed diff; multinode root verified arrow-clean (six box↔box edges, zero compound).</done>
</task>

<task type="auto" tdd="false">
  <name>Task 4: Docs — nesting-context wording</name>
  <files>README.adoc, skill/SKILL.md, plugins/c4drill/skills/c4drill-toml/SKILL.md, plugins/c4drill/opencode/skills/c4drill-toml/SKILL.md</files>
  <behavior>
    - README "Nesting Context in Rendered Diagrams" (lines ~576-608): the "Deep links keep their target" bullet becomes C2/C3-scoped; add the root rule — the compact C1 resolves deep links to the nearest visible unit, renders expanded clusters only for author-declared expansions, and never draws an arrow to/from an expanded figure (aggregated relations draw between the nearest visible units; inner detail lives on the drill-down).
    - skill/SKILL.md + plugin copies: grep for chain/deep-link/nesting mentions; update only where they describe root-view behavior (expected: minor or none — the c4drill-toml skill documents authoring, not view generation).
  </behavior>
  <action>
    1. Edit README bullets; keep v-versioning convention (add "v1.28" qualifier if the release notes pattern requires — check how v1.22 was annotated and mirror).
    2. grep -in "chain\|deep link\|true target" skill/SKILL.md plugins/ — adjust only root-view claims.
  </action>
  <verify>
    <automated>cd /Users/nil/DiskD/W/Djarvur/c4drill && grep -n "Deep links keep their target" README.adoc && git diff --stat </automated>
  </verify>
  <done>README states the root rule and the C2/C3 scope of true-target edges; skills consistent; no behavior claims contradicted by tests.</done>
</task>

</tasks>

<gray_areas>
None blocking — design settled during investigation (owner directive is the invariant; experiment on HEAD confirms the fix surface). One accepted trade-off to surface in the summary for the owner: per-agent arrows (mgmt→nodeagent/kubelet/worker) no longer appear at the C1 root; if wanted, declare the expansion authorially (e.g. `gpu` box with `expanded: [kubelet, nodeagent, worker]`), which renders legal node↔node arrows — and the stale header comment in multinode.c4d about length hints needs an author-side wording update.
</gray_areas>
