## Quick 261209-1kf Per-Figure Render-Skip Cache (Shipped: 2026-12-09 — product release v1.30.0, tag on e914008)

Quick task (not a milestone). Owner decision following the svg-regen-all
resolution: beyond not REWRITING untouched SVGs (v1.29.0), also skip the
RENDER itself — the expensive go-graphviz WASM layout call — for figures
whose inputs are unchanged. Delivered: render.InputHash (sha256 over the
engine token via debug.ReadBuildInfo + format + effective LabelRatio + graph
JSON — the graph embodies every enumerated cache-key input), rendercache.Cache
(fail-open .c4drill-render-cache.json manifest; a skip requires input-hash
match AND byte-identical disk output, so a skip is provably byte-equivalent
to a render and tampering/deletion self-heal), and CLI+GUI wiring through one
shared helper (png and plantuml figures keep full renders in v1). E2e proof:
unchanged schema → zero renders (manifest mtime unchanged); the one-line
PostgreSQL edit re-renders exactly the 2 ground-truth figures. Deferred:
releasing as v1.30.0. See
[quick/261209-1kf-per-figure-render-skip-cache](./quick/261209-1kf-per-figure-render-skip-cache/).

---

## Quick 261208-ee8 Stable SVG Output (Shipped: 2026-12-08 — product release v1.29.0, PR #60, tag on 02b2517)

Quick task (not a milestone). User report: minimal schema-description edits
regenerated ALL SVGs. Root cause (debug session svg-regen-all): no
dirty-checking anywhere + byte nondeterminism (map-range figure order in
collectExpandedPaths, go-graphviz WASM process-global object counter leaking
into a_graph0_N ids). Delivered: deterministic figure enumeration via
parser.Model.UnitOrder, a_graph0_N id canonicalization in render()'s SVG
post-processing (byte-stable output across processes), and a write-if-changed
guard in output.Writer (CLI + GUI export inherit). E2E proof: unchanged schema
→ zero output files rewritten; one-line edit → exactly the 2/6 figures whose
bytes change. Deferred (owner decisions): per-figure render-skip cache;
one-time regeneration of committed example SVGs. See
[quick/261208-ee8-stable-svg-output](./quick/261208-ee8-stable-svg-output/).

---

## Quick 261016-mxp Parse Budget (Shipped: 2026-10-16 — product release v1.27.0)

Quick task (not a milestone). User report: valid single-file .c4d models around
110KB tripped pigeon's hardcoded 1M expression budget purely on volume — any
growth of the model failed to parse. Delivered: default budget 10x (10M), the
`--max-expressions` CLI flag (inherited by check/convert/fmt/serve; 0 =
uncapped), budget errors that name the limit and the flag, and named-parse
(check/render) error wrapping restored to DSL-native line extraction. See
[quick/261016-mxp-raise-c4d-parse-budget-and-add-flag](./quick/261016-mxp-raise-c4d-parse-budget-and-add-flag/).

---

## v1.16 Edge Style Override (Shipped: 2026-08-31 — product release v1.23.0)

## v1.18 Bold Subject Boundary (Shipped: 2026-09-10)

**Known deferred items at close:** 5 (all pre-existing — 2 debug notes, 3 quick-task bookkeeping gaps from earlier closes; see STATE.md Deferred Items). Product release tag: **v1.26.0** (merged via PR #43, 2026-09-07).

**Phases completed:** 1 phases, 2 plans, 5 tasks

**Key accomplishments:**

- NodeStyle.BorderWidth plumbing emits penwidth=3.0 on the subject boundary cluster of every non-expanded drill-down view (C2, C3, deep-link), surviving --plain/--no-styles, with zero collateral on other clusters, the C1 root, or --expanded goldens
- BOLD-03 closed: the full module suite passes with all 7 committed goldens byte-identical to v1.17 (zero re-baselines — the penwidth emphasis never touches an expanded/plain/nolabels render path), and PROJECT.md now documents the 'As of v1.18' semantic bold boundary

---

## v1.17 Issue Sweep (Shipped: 2026-09-03)

**Phases completed:** 3 phases, 5 plans, 8 tasks

**Stats:** 58 commits, 70 files (+5,312/−2,221), single day (2026-09-03); phases planned and executed fully in parallel. Product release tag: **v1.25.0**.

**Verification & UAT:** verifications 8/8 (phase 40), 4/4 (41), 7/7 (42); code reviews clean; UAT 13/13 automated checks passed. Known deferred items at close: 7 (2 pre-existing debug notes, 3 pre-existing quick-task bookkeeping items, 1 human-only desktop smoke, 1 human-needed verification — see STATE.md Deferred Items).

**Key accomplishments:**

- Sorted-key mirror synthesis in populateIncomingLinks makes repeated renders byte-identical (issue #42): validator unit pin + full-pipeline svg/dot/html byte-equality regression over the issue #42 reproducer
- Stable name-order sort of g.Edges at the buildEdges tail (D-03) guarantees edge insertion order — and GraphViz edge\<N\> ids — stay a pure function of model content at a second layer, with the full D-06/D-04 no-semantic-change gate green
- Frontend transport resolver now calls the Wails-generated window.go.main.desktop.Dispatch (matching the actually bound Go struct), developed RED-first with a binding-shape vitest suite; serve HTTP path byte-identical

---

**Phases completed:** 1 phase (39), 3 plans, 8 tasks

**Key accomplishments:**

- Invocation-global `--edges <style>` flag with loud enum validation that beats global and per-unit model edges and survives `--plain`, implemented TDD with zero golden churn
- GEDGE-07 matrix proving --edges × generation × --plain via RAW-dot splines assertions over a golden-free two-layer precedence fixture
- --edges documented across README and 3 byte-identical SKILL.md copies with the --plain delta stated explicitly, and milestone v1.16 shipped as published release v1.23.0 with 6 binaries

**Stats:** 29 commits 2026-08-31; +485/−2 Go across 5 files; ~50.3k LOC Go, all tests green. Verification 5/5 roadmap success criteria + 11/11 plan truths; UAT 7/7 (zero issues). Known deferred items at close: 5 (2 debug sessions + 3 quick-task bookkeeping gaps; see STATE.md Deferred Items)

---

## v1.15 Hierarchy Wrapping and Granular Keys (Shipped: 2026-08-30 — product releases v1.21.0 & v1.22.0)

**Phases completed:** 2 phases (37, 38), 13 plans (7 + 6), plus post-release quick task 260831-01u (3 TDD bug fixes)

**Stats:** 78 commits 2026-08-30 → 2026-08-31; 58 code files, +8061/−312; ~49.8k LOC Go, all tests green. Known deferred items at close: 3 (2 debug sessions + 1 feature todo — see STATE.md Deferred Items)

**Key accomplishments:**

- Phase 37 (v1.21.0): recursive cluster unfolding (`buildNestedCluster`), deep-link ancestor chains (`Entry.UnfoldChain` + `ensureDeepLinkChain`), cluster drill affordance (`Cluster.ExploreURL`), and the `--plain` CLI key threading (`View.Plain` → `Graph.Plain`) — CTX-01..03, PLAIN-01..04, DOC-01..03, REL-01.
- Phase 38 (v1.22.0): every depicted node renders inside its complete ancestor-container chain — boundary/sibling entries included, containers only, no extra nodes (WRAP-01..03); granular CLI switches (`--no-colors`/`--no-styles`/`--no-lengths`/`--no-ranks`) each suppressing one author-formatting aspect and composing with `--plain` (KEY-01..03); `--no-labels` (LBL-01..03, later narrowed — see below); KEY-03 switch matrix locked E2E across switch × view × format; real golden re-baseline for cross-container models.
- Quick task 260831-01u (post-release, RED→GREEN per bug): compact C1 root restored — bisection attributed the root flood to v1.21.0 CTX-02/03 whole-subtree unfolding (not b2447da WRAP), fixed with visible-paths-only unfolding + deep-link-only chains, pinned by new `deepcross` fixture/golden invariant; `--no-labels` narrowed to edge labels only (supersedes LBL-01's all-label semantics; goldens, matrix, docs re-baselined); edge identity made flag-invariant via builder-assigned `Edge.Name` — the converter's label-derived find-or-create had been silently merging parallel edges once labels were suppressed.
- CI hardening: all golangci-lint findings resolved (0 issues; gocognit splits per 0de124d precedent, godox reword, wsl_v5/testifylint mechanics); branch protection on master now requires Build/Lint/Test (strict, PR merges gated); long-standing Validate Examples asymmetry (open since 2026-08-14) fixed by force-adding the 11-nesting-context drill-down SVGs to `skill/`.

---

## Post-Milestone Design Review (Shipped: 2026-08-28, v1.19.0–v1.20.0)

**No GSD phase** — user-directed review of the freshly shipped v1.13 legend, plus one quick task (260828-qbx, TDD per workflow defaults).

**Key accomplishments:**

- Legend rebuilt (v1.19.0–v1.19.2): a framed, titled ("legend") floating node (`__c4drill_legend`, plaintext) that dot packs OUTSIDE an invisible `cluster___content` wrapper holding all content — the legend can never be mistaken for a diagram element, and the nav/title is no longer pushed down. Legend rows are text-in-the-colour-it-documents (swatch cells and stroke glyphs gone); only conventions actually present in the view are listed; db/queue labels carry their level ("system db" / "container db" / "component db", same for queue); no line-style rows; "box" rows take the content-derived border colour. GraphViz quirks pinned experimentally: clusters inherit the root graph label (explicit empty-label fix), `orientation` does not rotate `shape=cylinder`, `shape=tape` unavailable in the pinned build.
- Queue pipes (v1.20.0, quick task 260828-qbx): queue units render as horizontal cylinders via SVG post-processing (`internal/render/pipe.go`) inscribed in the node's box bbox so edge anchors hold; fill/stroke/dasharray preserved from the replaced outline; ╟╢ icon and `═╦╩═╦═══` label art removed; DOT keeps plain boxes (secondary format). Full TDD RED→GREEN; golden DOT byte-identical for non-queue fixtures.
- Plugin skill copies and all tracked example SVGs re-synced at every step (CI `diff -r` parity held throughout).

---

## v1.13 Edge Semantics and Legend (Shipped: 2026-08-28)

**Phases completed:** 1 phase (36), 6 plans

**Key accomplishments:**

- Unit `color`/`style`/`border` now actually render (nodes + clusters, luminance font rule, dotted borders) — the fields were parsed since v1.0 but silently dropped at render.
- `properties.edges` falls back into C2/C3 views so the global edge style (e.g. splines off) applies to every generated diagram; `square` = ortho alias implemented.
- `rank = "reverse"` — single-knob layout-rank reversal, canonical-DOT-equivalent to the old `<-` + `arrow="reverse"` dance; full arrow×rank matrix pinned.
- Link `kind` (read/write/read-write) colours edges #2E7D32/#C62828/#6A1B9A with explicit-color precedence; full dual-format surface (TOML + C4D grammar/emitters/canonsrc), corpus round-trips, template survival (not ${param}-substituted — documented).
- Collapsed edges keep kind identity: kind-derived colour (mixed → purple), style precedence solid>dashed>dotted, explicit-colour suppression to the default.
- Default-on upper-right legend (kind colours + style samples + custom lines in both formats, HTML-escaped), disable-able via `legend = false`; nil==true normalization keeps convert round-trips stable.
- BC-01: no-feature models source-stable; only golden re-baselined = multilevel.expanded.dot (legend label block). Release: v1.18.0.

---

## v1.11 Label Formatting Fixes (Shipped: 2026-08-10)

## v1.12 C4D DSL Alternative — Dual-Format Authoring (Shipped: 2026-08-17)

**Phases completed:** 1 phase, 9 plans, 25 tasks

**Key accomplishments:**

- Full C4D DSL — a D2-inspired brace-block alternative to TOML with full feature parity: pigeon PEG grammar (787 lines, committed generated parser, go:generate chain), typed comment/position-aware AST, and `c4d.Parse`/`ParseFile` front-end returning `*parser.Model` with DSL-native error positions and Levenshtein-suggested reserved-word errors (D-01..D-21).
- Composition surface completes both formats: `template name(params) { }` declarations with the full unit grammar, `use` in all three positions (top-level / unit-block / template-body), `include` with `once`, inline + one-per-line list forms, `${param}` tokens; TOML gains `[[unit.X.use]]` sugar and recursive template-body expansion with cycle detection + depth cap — the v1.10 template-nesting deferral is lifted (D-13..D-19).
- Bidirectional canonical-equivalent converters (`convert to-toml` / `to-c4d`) with validate-first two-parse emission, `--follow-includes` whole-graph migration rewriting include paths while preserving relative directory structure under `-o`, and a 29-fixture parity corpus with render equivalence (D-22..D-30).
- gofmt-style `fmt` subcommand for both formats: comment-preserving TOML formatting over the go-toml unstable API, author key-order preservation, `--check` CI gate, and a semantic safety gate (re-parse + model-equality before any write) (D-31..D-33).
- Docs surface: README.adoc `== C4D Format` section with side-by-side example, convert/fmt CLI reference, 12 render-parity-enforced example twins (~50% line reduction vs TOML), and the c4drill-toml skill extended to dual-format coverage with all plugin copies synced (D-34/D-35).
- Verification gap closure at close: 3 blockers fixed (converter representability gate + re-parse write gate, width/height parity, `-o` structure preservation for relative entry paths) — re-verified 24/24 truths, 12/12 UAT, 30/30 security threats closed (ASVS 1).
- Known deferred items at close: 2 (pre-existing v1.10 doc-drift debug-session artifacts — see STATE.md Deferred Items)

---

**Phases completed:** 1 phase, 4 plans, 28 commits

**Key accomplishments:**

- Edge labels now render as borderless HTML-table rectangles (the unit-label form): `[Technology]` row + word-wrapped Description, emitted via SetLabelHTML with the v1.9 golden's empty-label attribute preserved.
- wrapText breaks lines at word boundaries only — the splitLongWord character-level fallback is deleted; over-budget words emit unsplit on their own line (author may reword).
- Punctuation-aware tokenizer (UAT fix): `->`, `:`, `-`, `_` and all Unicode punctuation/symbols are break opportunities; separator runs attach trailing ("Multi-", "YUV420->") or leading ("[CGF"); punctuation rejoin inserts no space — in-budget output byte-identical.
- Self-consistent aspect-ratio sizing (UAT fix): closed-form quadratic labelMaxCharsForText replaces the fixed row-count model — edge and unit label rectangles approximate LabelRatio (measured edge label ≈1.84:1, was ≈0.2:1).
- Multilevel expanded-DOT golden re-baselined twice with documented label-only deltas; canonicalDOT (DI-1) enforcement intact; 12/12 test packages green.
- Known deferred items at close: 2 (pre-existing v1.10 debug-session artifacts — see STATE.md Deferred Items).

---

# Milestones

## v1.10 Model Composition (Shipped: 2026-08-08)

**Phases completed:** 6 phases, 13 plans, 35 tasks

**Key accomplishments:**

- Optional per-unit `reference` external-docs URL rendered as a clickable 📖 marker, wired through GraphViz's native URL attribute with a Safari-safe HTML shim that routes external links to a new tab.
- model.Humanize dumb camelCase splitter + parse-time Unit.Name fallback: omit `name` and get "Local IDP" from `localIDP`, with explicit `name =` always winning (zero new deps).
- README + skill/SKILL.md now document that `name` is optional with the dumb humanize rule, last-segment-only derivation, and the explicit-name escape hatch for acronyms like `gRPC`.
- Pure post-parse pass rewriting every Link.Peer from relative bare to absolute dotted path, implementing D-13/D-14/D-15/D-16 with a nearest-first ancestor walk-up and a hard error on miss-at-root.
- Connected the Phase 30 resolver to users: peer.Resolve now runs between Parse and Validate so authored bare peers resolve to absolute paths, with integration tests proving the ordering, the CLI error path, and corpus backward-compat.
- template.Expand turns every [[use]] into a concrete parametrized unit subtree via hand-rolled Unit.Clone (HS-1) + strings.NewReplacer substitution, with missing-param/duplicate-path hard errors and pipeline insertion before peer.Resolve
- IncludeDirective type + Model.Includes field landed so `[[include]]` array-of-tables route into the Model in document order with zero phantom units — the foundation Plan 02's resolver consumes.
- Recursive multi-file include resolver + per-field struct merge land as the pipeline's FIRST pre-processing pass (Stage 1a), delivering INC-01 through INC-10 and XC-02 — templates in included files flow through the merge so [[use]] in the entry file can instantiate them.
- Extracted the order-insensitive canonicalDOT comparator (DI-1) from internal/graph/builder_test.go into a reusable internal/testutil/canonical/ package, importable from any _test.go file — unblocking Plan 04's cross-package E2E goldens.
- Nine runnable TOML fixtures across four sets (06-templates, 07-relative-peer, 08-include, 09-composed) demonstrating all four v1.10 features; the composed set ships a hand-expanded single-file equivalent verified to canonicalize identical to its multi-file entry.
- README.md and skill/SKILL.md gain DOC-01 (omittable type with full inference tables) and DOC-02 (templates, include, relative-peer sections) matching the established Phase 28/29 style; SKILL.md also gains a Pipeline Ordering section explaining the load-bearing v1.10 composition pipeline.
- Two end-to-end tests in cmd/c4drill/root_test.go proving the four v1.10 features compose correctly through the full pipeline: XC-05 (composed multi-file ≡ hand-expanded single-file, canonicalDOT) and XC-01 (behavioral proof that include → template.Expand → peer.Resolve ordering is load-bearing, covering XC-02 and XC-03).

---

## v1.9 C3 Boundary Node Fix (Shipped: 2026-08-06)

**Phases completed:** 1 phases, 1 plans, 3 tasks

**Key accomplishments:**

- addResolvedBoundaryNode now stops its peer walk-up at the expanded container's parent, so C3 cross-container links surface the sibling container (e.g. mainSystem.rbac) as the boundary node instead of the parent system (mainSystem)

---

## v1.8 Proper C1/C2/C3 View Generation (Shipped: 2026-08-06)

**Phases completed:** 3 phases, 7 plans, 20 tasks

**Key accomplishments:**

- Pair-only edge dedup for resolved C1/C2/C3 views with first-wins attributes (D-01/D-03/D-06), binary penwidth 1.0/2.0 via new Edge.PenWidth (D-04), mirror-aware multiplicity counting (D-05), and a View.AllExpanded discriminator keeping --expanded byte-compatible with v1.7 (D-02/COMPAT-02)
- D-12 removal of the legacy recursive external-boundary path from GenerateExpandedView, D-02 activation of View.AllExpanded (restoring v1.7 dedup key and 2.0 penwidth in expanded mode), and D-13 minlen gating at all six resolved-link synthesis sites so length applies only to original-pair edges
- D-07..D-11 implemented: C1 links resolve to the deepest VISIBLE ancestor on BOTH sides — visible subunit entries (View.VisiblePaths + v.Units) inside expanded clusters receive subunit-level edges (D-07/D-09), within-cluster edges are recorded instead of dropped (D-10), parent edges are never duplicated (D-08), boxes follow the same rules (D-11), and BuildGraph skips VisiblePaths entries to prevent duplicate node IDs in DOT (Pitfall 5)
- D-07 graph-layer guard (expanded-but-empty units render as plain C1 nodes, no empty cluster box) plus 5 new regression tests locking VIEW-03/04/05 semantics — box and containerBox sub-diagram files at unit-key paths (D-01/D-02/D-03), per-unit expanded container clusters inside C2 boundary clusters (D-04), OR expansion precedence (D-05), silent ignore of unknown expanded entries (D-06), and personExternal actor boundary nodes in C2 (D-08)
- Committed sanitized 499-line multi-level TOML fixture (5 top-level units, 4-level nesting, cross-level length=3 link) and its CLI-generated 1041-line XDOT --expanded golden baseline, replacing the gitignored private saira fixture for CI-enforceable COMPAT-02 — with the pipeline's order-nondeterminism empirically characterized (semantic-stable, byte-unstable).
- Repointed the two private-fixture builder tests onto the committed public fixture, replaced the golden baseline comparison with an order-insensitive semantic canonicalizer (DI-1), locked D-04 (--expanded ignores properties.expanded), locked COMPAT-01 (all-collapsed C1), proved the multilevel 5-node C1 + C2/C3 end-to-end (ROADMAP SC4), and removed every "cyp-auth-infra" reference from .go files — COMPAT-01/COMPAT-02 are now enforceable in CI on fresh checkouts.
- Closed the three diagnosed UAT gaps that broke C2/C3 navigation: bidirectional explore URLs with a self-link guard, a clickable SVG navigation bar via GraphViz `<TD HREF>` HTML labels, and uniform `.svg` nav URLs across render formats — verified by a new end-to-end CLI regression (77/77 hrefs resolve).

---

## v1.7 Queue Label Fix & Visual Improvements (Shipped: 2026-03-29)

**Phases completed:** 8 phases (19–26, excluding skipped 24), 7 plans

**Stats:** 15,163 LOC Go, all tests passing

**Key accomplishments:**

- Queue units render with ASCII art graphic (═╦╩═╦═══) instead of broken rotated cylinder
- Helvetica font for all diagram elements
- Box labels with dashed borders, validation for mixed content, color by content type
- Link length attribute for edge spacing control
- Deterministic node/edge ordering
- Thicker edges (penwidth 2.0) for visual prominence
- TOML definition order preservation for nodes and edges

---

## v1.0 Initial Release (Shipped: 2026-03-10)

**Phases completed:** 6 phases, 16 plans

**Stats:** 9,624 LOC Go, 48 files, 28 feature commits

**Key accomplishments:**

- TOML parser with nested unit definitions and error handling
- C4 model validation with clear error messages and line numbers
- C1/C2/C3 view generation with collapsed/expanded rendering
- GraphViz DOT and SVG rendering via go-graphviz
- Interactive navigation with explore links, back-links, and breadcrumbs
- Production-ready Cobra CLI with help text and error handling

---
