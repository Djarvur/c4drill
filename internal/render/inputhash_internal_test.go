package render

import (
	"encoding/json"
	"testing"

	"github.com/Djarvur/c4drill/internal/c4d"
	"github.com/Djarvur/c4drill/internal/graph"
	"github.com/Djarvur/c4drill/internal/peer"
	"github.com/Djarvur/c4drill/internal/validator"
	"github.com/Djarvur/c4drill/internal/view"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// renderCacheFixture is the multi-system fixture from
// cmd/c4drill/expanded_order_test.go extended with per-unit expanded lists
// mirroring examples/cloud-system's structure: sys expands db and db expands
// pg, so pg is visible from BOTH the sys C2 figure (inside db's cluster) and
// the sys.db C3 figure (quick 261209-1kf). Without the expansion the leaf
// rename below would only reach the C3 figure — the collapsed-container
// visibility the cloud-system ground truth documents needs the author-declared
// expansion.
const renderCacheFixture = `sys: system "S" {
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

// renderCacheFixturePgRenamed is renderCacheFixture with pg's display name
// changed — the minimal edit visible from every figure that shows pg.
const renderCacheFixturePgRenamed = `sys: system "S" {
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

// renderCacheFixturePlusSys4 is renderCacheFixture with an extra top-level
// unit appended, linked only to the already-external ext — the validator
// rejects fully unlinked units, and a link into an existing subtree would
// leak the edit into that subtree's figures. The pair stays invisible from
// every non-C1 figure: the C1 context diagram is the only figure whose input
// set includes all top-level units.
const renderCacheFixturePlusSys4 = renderCacheFixture + `sys4: system "S4" {
  -> ext
}
`

// buildSysFigureGraph parses src and builds the sys figure through the same
// construction path the CLI uses (c4d.Parse -> peer.Resolve ->
// view.GenerateC2View -> graph.BuildGraphWithPath), mirroring
// cmd/c4drill/expanded_order_test.go.
func buildSysFigureGraph(t *testing.T, src string) *graph.Graph {
	t.Helper()

	m, err := c4d.Parse([]byte(src))
	require.NoError(t, err, "parse fixture")

	require.NoError(t, peer.Resolve(m), "peer.Resolve")
	require.Empty(t, validator.Validate(m), "fixture must validate clean")

	v := view.GenerateC2View(m, "sys")
	require.NotNil(t, v, "GenerateC2View(sys)")

	g := graph.BuildGraphWithPath(v, "sys", "multi", "svg")
	require.NotNil(t, g, "BuildGraphWithPath(sys)")

	return g
}

// figureGraphJSON wraps the graph for musttag-clean JSON marshaling in test
// equality checks.
type figureGraphJSON struct {
	Graph *graph.Graph `json:"graph"`
}

// graphJSON renders the graph's deterministic JSON form for equality checks.
func graphJSON(t *testing.T, g *graph.Graph) string {
	t.Helper()

	//nolint:musttag // the Graph is deliberately untagged pure data; its JSON form is the comparison basis
	out, err := json.Marshal(figureGraphJSON{Graph: g})
	require.NoError(t, err, "marshal graph")

	return string(out)
}

// TestInputHash_SameInputsStable pins the cache-key foundation: hashing the
// same graph twice with the same format and label ratio returns the identical
// hex string — anything less and the manifest could never hit.
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestInputHash_SameInputsStable(t *testing.T) {
	g := buildSysFigureGraph(t, renderCacheFixture)

	first := InputHash(g, "svg")
	second := InputHash(g, "svg")

	assert.Equal(t, first, second,
		"hashing the same graph twice must return the identical hex string")
	assert.Len(t, first, 64, "sha256 hex encoding is 64 characters")
}

// TestInputHash_VisibleUnitEditChangesHash pins edit sensitivity: two models
// that differ by a unit visible from the figure produce different graphs and
// therefore different input hashes — the skip guard must not fire.
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestInputHash_VisibleUnitEditChangesHash(t *testing.T) {
	base := buildSysFigureGraph(t, renderCacheFixture)
	edited := buildSysFigureGraph(t, renderCacheFixturePgRenamed)

	require.NotEqual(t, graphJSON(t, base), graphJSON(t, edited),
		"the pg rename must reach the sys figure's graph (sanity: the edit is visible)")

	assert.NotEqual(t, InputHash(base, "svg"), InputHash(edited, "svg"),
		"a visible-unit edit must flip the input hash")
}

// TestInputHash_UnrelatedSubtreeEditKeepsHash pins requirement (a) at the
// hash level: an edit outside figure P's input set (a top-level unit appended
// elsewhere, linked only to an already-external unit) leaves P's graph and
// hash unchanged.
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestInputHash_UnrelatedSubtreeEditKeepsHash(t *testing.T) {
	base := buildSysFigureGraph(t, renderCacheFixture)
	plus := buildSysFigureGraph(t, renderCacheFixturePlusSys4)

	require.Equal(t, graphJSON(t, base), graphJSON(t, plus),
		"appending sys4 must not reach the sys figure's graph (sanity: the edit is outside its input set)")

	assert.Equal(t, InputHash(base, "svg"), InputHash(plus, "svg"),
		"an edit outside the figure's input set must keep its hash")
}

// TestInputHash_FormatAndRatioAreInputs pins that the format and the
// effective label ratio participate in the key: the same graph hashed under
// two formats or two ratios must produce different hashes.
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestInputHash_FormatAndRatioAreInputs(t *testing.T) {
	g := buildSysFigureGraph(t, renderCacheFixture)

	assert.NotEqual(t, InputHash(g, "svg"), InputHash(g, "html"),
		"the format is part of the cache key")

	prev := LabelRatio
	defer func() { LabelRatio = prev }()

	LabelRatio = 1.6
	lowRatio := InputHash(g, "svg")

	LabelRatio = 2.0
	highRatio := InputHash(g, "svg")

	assert.NotEqual(t, lowRatio, highRatio,
		"the effective label ratio is part of the cache key")
}

// TestEngineToken_NonEmpty pins that the engine version proxy resolves: the
// token is the go-graphviz module version from build info, so it must be a
// non-empty string (the exact value is not pinned — it must survive library
// upgrades, where a new engine version invalidates the whole cache once,
// which is the safe direction).
//
//nolint:paralleltest // WASM engine has concurrency issues
func TestEngineToken_NonEmpty(t *testing.T) {
	assert.NotEmpty(t, engineToken(),
		"the engine token must resolve to a non-empty version string")
}
