package render

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// stableIDsSVGFixture mirrors the GraphViz SVG shapes applyStableGraphIDs
// targets: drill-down/breadcrumb anchor groups carry <g id="a_graph0_N">
// where N comes from the WASM process-global object counter, while node,
// edge and cluster ids (node1, edge4, a_clust3, a_node1) and text content
// never match the a_graph0_\d+ form.
const stableIDsSVGFixture = `<g id="graph0" class="graph">
<g id="a_graph0_7"><a xlink:href="../multi.svg">Context</a></g>
<g id="node1" class="node"><title>sys2</title>
<g id="a_node1"><a xlink:href="sys2.svg">S2</a></g>
</g>
<g id="a_graph0_2"><a xlink:href="sys/db.svg">DB</a></g>
<g id="a_graph0_7"><a xlink:href="sys/api.svg">API</a></g>
<g id="edge4" class="edge"><title>sys.db.pg&#45;&gt;sys.api</title></g>
<text>discussing a_graph0_ digits</text>
</g>`

// TestApplyStableGraphIDs pins the renumbering contract: a_graph0_N ids map
// to per-figure ordinals (a_graph0_0, a_graph0_1, ...) in order of FIRST
// appearance, a repeated old id maps to the SAME ordinal on every occurrence,
// and everything not matching a_graph0_\d+ passes through byte-for-byte.
func TestApplyStableGraphIDs(t *testing.T) {
	t.Parallel()

	out := string(applyStableGraphIDs([]byte(stableIDsSVGFixture)))

	// First-appearance ordinals: a_graph0_7 is the first anchor id seen, so
	// it becomes a_graph0_0; a_graph0_2 is the second, so it becomes
	// a_graph0_1 — regardless of the counter values the WASM heap assigned.
	assert.Contains(t, out, `<g id="a_graph0_0"><a xlink:href="../multi.svg">`,
		"first-seen old id (a_graph0_7) must renumber to ordinal 0")
	assert.Contains(t, out, `<g id="a_graph0_1"><a xlink:href="sys/db.svg">`,
		"second-seen old id (a_graph0_2) must renumber to ordinal 1")

	// A repeated old id maps to the SAME new id on every occurrence: the
	// second a_graph0_7 anchor also becomes a_graph0_0.
	assert.Equal(t, 2, strings.Count(out, `<g id="a_graph0_0"`),
		"both a_graph0_7 occurrences must map to the same ordinal")

	// The old counter-derived ids are gone entirely.
	assert.NotContains(t, out, "a_graph0_7")
	assert.NotContains(t, out, "a_graph0_2")

	// Non-matching ids pass through byte-for-byte: node/edge group ids and
	// the a_-prefixed node-anchor id (a_node1) keep their original form.
	assert.Contains(t, out, `<g id="node1" class="node">`)
	assert.Contains(t, out, `<g id="a_node1"><a xlink:href="sys2.svg">`)
	assert.Contains(t, out, `<g id="edge4" class="edge">`)

	// Prose carrying the a_graph0_ prefix without digits must not match.
	assert.Contains(t, out, `>discussing a_graph0_ digits<`)
}

// TestApplyStableGraphIDs_NoMatches verifies the zero-match fast path: bytes
// without a_graph0_\d+ ids come back unchanged.
func TestApplyStableGraphIDs_NoMatches(t *testing.T) {
	t.Parallel()

	in := []byte(`<g id="graph0" class="graph"><g id="node1"><title>q</title></g></g>`)
	assert.Equal(t, in, applyStableGraphIDs(in),
		"SVG bytes without graph object ids must pass through unchanged")
}
