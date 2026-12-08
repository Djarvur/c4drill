package main

import (
	"testing"

	"github.com/Djarvur/c4drill/internal/c4d"
	"github.com/Djarvur/c4drill/internal/output"
	"github.com/Djarvur/c4drill/internal/parser"
	"github.com/Djarvur/c4drill/internal/peer"
	"github.com/Djarvur/c4drill/internal/rendercache"
	"github.com/Djarvur/c4drill/internal/validator"
	"github.com/stretchr/testify/require"
)

// renderCacheWiringModel is multiSystemModel extended with per-unit expanded
// lists mirroring examples/cloud-system's structure (sys expands db, db
// expands pg), so pg is visible from BOTH the sys C2 figure and the sys.db C3
// figure — the ground-truth pattern the cloud-system fixture documents: a
// leaf edit re-renders the C3 figure itself plus the parent C2 that carries
// the child (quick 261209-1kf). The raw multiSystemModel leaves collapsed
// containers without child names, so a pg rename there reaches only one
// figure.
const renderCacheWiringModel = `sys: system "S" {
  expanded: [db]
  db: container "DB" {
    expanded: [pg]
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

// renderCacheWiringModelPgRenamed is renderCacheWiringModel with pg's display
// name changed — the minimal edit visible from both affected figures.
const renderCacheWiringModelPgRenamed = `sys: system "S" {
  expanded: [db]
  db: container "DB" {
    expanded: [pg]
    pg: component "PG2" {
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

// renderCacheWiringModelPlusSys4 is renderCacheWiringModel with one extra
// top-level unit appended, linked only to the already-external ext — the
// validator rejects fully unlinked units, and a link into an existing subtree
// would leak the edit into that subtree's figures. The pair stays invisible
// from every non-C1 figure: the C1 context diagram is the only figure whose
// input set includes ALL top-level units, so appending one is an edit to C1's
// input set and legitimately re-renders it.
const renderCacheWiringModelPlusSys4 = renderCacheWiringModel + `sys4: system "S4" {
  -> ext
}
`

// parseWiringModel parses and validates a c4d fixture through the same
// front-half stages runRoot applies.
func parseWiringModel(t *testing.T, src string) *parser.Model {
	t.Helper()

	m, err := c4d.Parse([]byte(src))
	require.NoError(t, err, "parse fixture")

	require.NoError(t, peer.Resolve(m), "peer.Resolve")
	require.Empty(t, validator.Validate(m), "fixture must validate clean")

	return m
}

// renderAllFigures runs the collectExpandedPaths loop over processView with a
// fresh cache in dir (the CLI's runRoot loop), flushes, and returns the
// cache's decision counters.
func renderAllFigures(t *testing.T, m *parser.Model, dir string) rendercache.Stats {
	t.Helper()

	format = formatSVG

	writer := output.NewWriter(dir)
	rc := rendercache.New(dir)

	for _, unitPath := range collectExpandedPaths(m) {
		require.NoError(t, processView(m, unitPath, "multi", writer, rc),
			"processView(%q)", unitPath)
	}

	require.NoError(t, rc.Flush(), "flush manifest")

	return rc.Stats()
}

// TestProcessViewLoopSkipsSecondRun is the conclusive render-skip proof at
// the loop level: the first run renders every figure (RecordFigure + Flush
// persist the manifest), and the second run over the SAME unchanged model
// with a fresh cache from the same dir must skip all five — the render CALL
// is skipped, not just the write.
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestProcessViewLoopSkipsSecondRun(t *testing.T) {
	m := parseWiringModel(t, renderCacheWiringModel)
	dir := t.TempDir()

	first := renderAllFigures(t, m, dir)
	require.Equal(t, 5, first.Rendered, "first run renders every figure")
	require.Equal(t, 0, first.Skipped, "nothing can skip on a fresh cache")

	second := renderAllFigures(t, m, dir)
	require.Equal(t, 5, second.Skipped, "second run skips every figure — inputs and disk bytes are unchanged")
	require.Equal(t, 0, second.Rendered, "no figure may render on the unchanged second run")
}

// TestProcessViewVisibleEditRerendersOnlyAffected pins edit granularity: a
// unit rename visible from figure P re-renders exactly the figures whose
// input hashes changed — the C3 figure showing pg plus the parent C2 that
// carries the child — while the three unrelated figures skip.
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestProcessViewVisibleEditRerendersOnlyAffected(t *testing.T) {
	m := parseWiringModel(t, renderCacheWiringModel)
	dir := t.TempDir()

	first := renderAllFigures(t, m, dir)
	require.Equal(t, 5, first.Rendered, "first run renders every figure")

	edited := parseWiringModel(t, renderCacheWiringModelPgRenamed)

	third := renderAllFigures(t, edited, dir)
	require.Equal(t, 2, third.Rendered,
		"exactly the two figures whose input set contains pg re-render "+
			"(sys.db — the figure showing pg — and sys — the parent carrying the child)")
	require.Equal(t, 3, third.Skipped, "the three figures outside pg's input set skip")
}

// TestProcessViewUnrelatedEditSkipsUnaffectedFigures pins requirement (a)
// end to end: an edit outside figure P's input set never re-renders P. The
// sys4 append touches only the C1 context diagram — the one figure whose
// input set includes every top-level unit — so exactly C1 re-renders while
// the other four figures skip.
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestProcessViewUnrelatedEditSkipsUnaffectedFigures(t *testing.T) {
	m := parseWiringModel(t, renderCacheWiringModel)
	dir := t.TempDir()

	first := renderAllFigures(t, m, dir)
	require.Equal(t, 5, first.Rendered, "first run renders every figure")

	plus := parseWiringModel(t, renderCacheWiringModelPlusSys4)

	third := renderAllFigures(t, plus, dir)
	require.Equal(t, 1, third.Rendered,
		"only the C1 context diagram re-renders — its input set includes every top-level unit, "+
			"so the appended sys4 is an edit to it")
	require.Equal(t, 4, third.Skipped, "the four figures whose input set excludes sys4 skip")
}
