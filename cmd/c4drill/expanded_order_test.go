package main

import (
	"testing"

	"github.com/Djarvur/c4drill/internal/c4d"
	"github.com/Djarvur/c4drill/internal/graph"
	"github.com/Djarvur/c4drill/internal/peer"
	"github.com/Djarvur/c4drill/internal/render"
	"github.com/Djarvur/c4drill/internal/validator"
	"github.com/Djarvur/c4drill/internal/view"
	"github.com/stretchr/testify/require"
)

// TDD RED tests for the "minimal edit regenerates ALL SVGs" debug session
// (.planning/debug/svg-regen-all.md). They pin the two properties any
// future incremental-render cache needs; both are currently violated.
//
// No t.Parallel(): the go-graphviz WASM engine has concurrency issues
// (same convention as internal/render/deterministic_test.go).

// multiSystemModel gives several expandable TOP-LEVEL units (sys, sys2,
// sys3 — each with subunits) so collectExpandedPaths' top-level loop over
// the m.Units map is exercised, plus one drill-down level under sys.db.
// Every nested unit needs a brace block (c4d grammar: Unit requires '{').
const multiSystemModel = `sys: system "S" {
  db: container "DB" {
    pg: component "PG" {
      -> sys.api
    }
  }
  api: container "API" {
  }
}
sys2: system "S2" {
  web: container "WEB" {
    -> sys.api
  }
}
sys3: system "S3" {
  queue: container "Q" {
    -> sys.api
  }
}
ext: personExternal "User" {
  -> sys.api
}
`

// TestCollectExpandedPathsStableOrder pins the figure ENUMERATION order:
// collectExpandedPaths iterates m.Units with a Go map range, whose order is
// randomized per process, so the render sequence of figures differs between
// runs. A stable, UnitOrder-derived sequence is the foundation for any
// cross-run byte comparison ("write only if changed"), because the
// go-graphviz WASM engine numbers emitted objects from a process-global
// counter — which figure gets which id depends on its position in this
// sequence (see TestFigureSVGByteStableAcrossRenders).
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestCollectExpandedPathsStableOrder(t *testing.T) {
	m, err := c4d.Parse([]byte(multiSystemModel))
	require.NoError(t, err, "parse multiSystemModel")

	first := collectExpandedPaths(m)

	// Sanity: every expandable unit is enumerated exactly once.
	require.Len(t, first, 5, "C1 + sys + sys.db + sys2 + sys3 (ext is not expandable)")
	require.Contains(t, first, "")
	require.Contains(t, first, "sys")
	require.Contains(t, first, "sys.db")
	require.Contains(t, first, "sys2")
	require.Contains(t, first, "sys3")

	// The property under test: repeated enumeration must yield the SAME
	// sequence. Map iteration order randomizes this today (root.go
	// collectExpandedPaths: `for name, unit := range m.Units`), permuting
	// the render order — and with it the a_graph0_N object ids each
	// figure's SVG carries — on every CLI invocation.
	for i := 1; i <= 10; i++ {
		require.Equal(t, first, collectExpandedPaths(m),
			"collectExpandedPaths call %d returned a different figure order — enumeration is map-order dependent", i)
	}
}

// TestFigureSVGByteStableAcrossRenders pins BYTES, not canonicalized bytes:
// rendering the same figure twice in one process must produce byte-identical
// SVG. Today it does not — the only divergence is the id="a_graph0_N" suffix
// (deterministic_test.go canonicalizes exactly this away and documents the
// cause: a per-process global counter in the go-graphviz WASM engine that
// advances with every render). Those ids reach the output file, so the same
// schema regenerates different bytes for untouched figures across runs —
// defeating any content-hash "skip unchanged" mitigation and producing
// spurious VCS diffs.
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestFigureSVGByteStableAcrossRenders(t *testing.T) {
	renderOnce := func() []byte {
		m, err := c4d.Parse([]byte(multiSystemModel))
		require.NoError(t, err, "parse multiSystemModel")

		require.NoError(t, peer.Resolve(m), "peer.Resolve")
		require.Empty(t, validator.Validate(m), "model must validate clean")

		v := view.GenerateC2View(m, "sys")
		require.NotNil(t, v, "GenerateC2View(sys)")

		g := graph.BuildGraphWithPath(v, "sys", "multi", "svg")
		require.NotNil(t, g, "BuildGraphWithPath(sys)")

		data, err := render.Render(g, "svg")
		require.NoError(t, err, "render svg")

		return data
	}

	first := renderOnce()
	second := renderOnce()

	// The C2 figure of sys carries drill-down/breadcrumb anchors
	// (db drills into sys/db.svg, breadcrumb up to multi.svg), so its SVG
	// contains a_graph0_N object ids — the WASM counter state that differs
	// between the two renders.
	require.Contains(t, string(first), "a_graph0_",
		"fixture must produce a figure with graphviz object ids (anchors)")

	require.Equal(t, string(first), string(second),
		"re-rendering the same figure must be byte-identical — a_graph0_N counter state leaks into SVG bytes")
}
