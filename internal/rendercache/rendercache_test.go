// rendercache_test.go pins the per-figure render-skip cache contract
// (quick 261209-1kf): a figure is skipped only when its recorded input hash
// matches AND the on-disk output is byte-identical to the recorded render;
// missing or corrupt manifests fail open to a full render.
package rendercache_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Djarvur/c4drill/internal/graph"
	"github.com/Djarvur/c4drill/internal/model"
	"github.com/Djarvur/c4drill/internal/output"
	"github.com/Djarvur/c4drill/internal/rendercache"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// figureGraph builds a small hand-built graph for hashing: InputHash works on
// any pure-data graph, so no model parsing is needed here. Every field is
// initialized explicitly so the fixtures carry no hidden zero-value surprises.
func figureGraph(title string, nodeIDs ...string) *graph.Graph {
	nodes := make([]*graph.Node, 0, len(nodeIDs))
	for _, id := range nodeIDs {
		nodes = append(nodes, &graph.Node{
			ID:           id,
			Label:        nil,
			Shape:        graph.ShapeRecord,
			Type:         model.TypeComponent,
			Style:        nil,
			IsExternal:   false,
			IsInCluster:  false,
			ExploreURL:   "",
			ReferenceURL: "",
		})
	}

	return &graph.Graph{
		Title:     title,
		Direction: "TB",
		EdgeStyle: "",
		Opts: graph.RenderOpts{
			Plain:    false,
			NoColors: false,
			NoStyles: false,
			NoLength: false,
			NoRank:   false,
			NoLabels: false,
		},
		Nodes:      nodes,
		Edges:      []*graph.Edge{},
		Clusters:   []*graph.Cluster{},
		Legend:     &graph.Legend{Entries: []graph.LegendEntry{}},
		Navigation: &graph.Navigation{BackLink: nil, Breadcrumbs: []graph.BreadcrumbItem{}},
	}
}

// recordAndFlush writes one figure through the CLI's flow — writer.Write,
// then RecordFigure, then Flush.
func recordAndFlush(t *testing.T, dir, unitPath string, g *graph.Graph, data []byte) {
	t.Helper()

	const basename = "multi"

	w := output.NewWriter(dir)
	require.NoError(t, w.Write(basename, unitPath, "svg", data), "write figure output")

	rc := rendercache.New(dir)
	rc.RecordFigure(w, g, basename, unitPath, "svg", data)
	require.NoError(t, rc.Flush(), "flush manifest")
}

// TestSkipFigure_MatchingManifestAndOutputSkips is the core constraint: a
// figure whose input hash matches the manifest AND whose output file on disk
// is byte-identical to the recorded render is NOT re-rendered.
func TestSkipFigure_MatchingManifestAndOutputSkips(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	data := []byte("rendered figure bytes")

	recordAndFlush(t, dir, "", figureGraph("Context", "sys"), data)

	fresh := rendercache.New(dir)
	w := output.NewWriter(dir)

	assert.True(t, fresh.SkipFigure(w, figureGraph("Context", "sys"), "multi", "", "svg"),
		"matching manifest entry plus byte-identical disk output must skip the render")
}

// TestSkipFigure_InputChangedRenders pins input-hash sensitivity: a graph
// differing by a visible unit must not skip.
func TestSkipFigure_InputChangedRenders(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	data := []byte("rendered figure bytes")

	recordAndFlush(t, dir, "", figureGraph("Context", "sys"), data)

	fresh := rendercache.New(dir)
	w := output.NewWriter(dir)

	assert.False(t, fresh.SkipFigure(w, figureGraph("Context", "sys", "sys2"), "multi", "", "svg"),
		"a graph differing by a visible unit must force a render")
}

// TestSkipFigure_OutputFileMissing pins self-healing: deleting the output
// file must force a re-render even though the manifest entry still matches.
func TestSkipFigure_OutputFileMissing(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	data := []byte("rendered figure bytes")

	recordAndFlush(t, dir, "", figureGraph("Context", "sys"), data)
	require.NoError(t, os.Remove(filepath.Join(dir, "multi.svg")), "delete figure output")

	fresh := rendercache.New(dir)
	w := output.NewWriter(dir)

	assert.False(t, fresh.SkipFigure(w, figureGraph("Context", "sys"), "multi", "", "svg"),
		"a missing output file must force a render")
}

// TestSkipFigure_OutputTampered pins the output-hash guard: appending bytes
// to the output file must force a re-render — a skip is byte-equivalent to a
// render, so tampering self-heals into a re-render.
func TestSkipFigure_OutputTampered(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	data := []byte("rendered figure bytes")

	recordAndFlush(t, dir, "", figureGraph("Context", "sys"), data)

	path := filepath.Join(dir, "multi.svg")
	//nolint:gosec // G304: test-owned temp-dir fixture path
	existing, err := os.ReadFile(path)
	require.NoError(t, err, "read figure output")
	//nolint:gosec // G304: test-owned temp-dir fixture path
	require.NoError(t, os.WriteFile(path, append(existing, []byte("tampered")...), 0o600), "tamper output")

	fresh := rendercache.New(dir)
	w := output.NewWriter(dir)

	assert.False(t, fresh.SkipFigure(w, figureGraph("Context", "sys"), "multi", "", "svg"),
		"a tampered output file must force a render")
}

// TestManifest_RecordsPerFigureHashes pins the manifest shape: two recorded
// figures persist as two output-path keys, each carrying its input hash.
func TestManifest_RecordsPerFigureHashes(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	recordAndFlush(t, dir, "", figureGraph("Context", "sys"), []byte("c1 bytes"))
	recordAndFlush(t, dir, "sys", figureGraph("Sys", "db"), []byte("c2 bytes"))

	//nolint:gosec // G304: test-owned temp-dir fixture path
	raw, err := os.ReadFile(filepath.Join(dir, rendercache.ManifestName))
	require.NoError(t, err, "read manifest")

	var manifest map[string]map[string]string
	require.NoError(t, json.Unmarshal(raw, &manifest), "manifest must be valid JSON")

	c1Key := "multi.svg"
	c2Key := filepath.Join("multi", "sys.svg")

	require.Contains(t, manifest, c1Key, "C1 figure key")
	require.Contains(t, manifest, c2Key, "C2 figure key")

	assert.NotEmpty(t, manifest[c1Key]["input"], "C1 entry carries its input hash")
	assert.NotEmpty(t, manifest[c2Key]["input"], "C2 entry carries its input hash")
	assert.NotEqual(t, manifest[c1Key]["input"], manifest[c2Key]["input"],
		"two different figures must not share an input hash")
}

// TestManifest_FailOpen pins the fail-open contract: a missing, corrupt or
// truncated manifest all yield an empty cache with zero skips — the cache can
// cost time, never correctness.
func TestManifest_FailOpen(t *testing.T) {
	t.Parallel()

	g := figureGraph("Context", "sys")
	data := []byte("rendered figure bytes")

	manifestBytes := func(t *testing.T, dir string) string {
		t.Helper()

		//nolint:gosec // G304: test-owned temp-dir fixture path
		raw, err := os.ReadFile(filepath.Join(dir, rendercache.ManifestName))
		require.NoError(t, err, "read manifest")

		return string(raw)
	}

	t.Run("missing manifest", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		w := output.NewWriter(dir)

		rc := rendercache.New(dir)
		assert.False(t, rc.SkipFigure(w, g, "multi", "", "svg"),
			"no manifest exists, so nothing can skip")
		assert.Zero(t, rc.Stats(), "zero decisions tracked")
	})

	t.Run("corrupt manifest", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		recordAndFlush(t, dir, "", g, data)
		valid := manifestBytes(t, dir)

		require.NoError(t, os.WriteFile(filepath.Join(dir, rendercache.ManifestName),
			[]byte("not json "+valid), 0o600), "corrupt the manifest")

		w := output.NewWriter(dir)
		rc := rendercache.New(dir)
		assert.False(t, rc.SkipFigure(w, g, "multi", "", "svg"),
			"a corrupt manifest must fail open to a full render")
		assert.Zero(t, rc.Stats(), "zero decisions tracked")
	})

	t.Run("truncated manifest", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		recordAndFlush(t, dir, "", g, data)
		valid := manifestBytes(t, dir)

		require.NoError(t, os.WriteFile(filepath.Join(dir, rendercache.ManifestName),
			[]byte(valid[:len(valid)/2]), 0o600), "truncate the manifest")

		w := output.NewWriter(dir)
		rc := rendercache.New(dir)
		assert.False(t, rc.SkipFigure(w, g, "multi", "", "svg"),
			"a truncated manifest must fail open to a full render")
		assert.Zero(t, rc.Stats(), "zero decisions tracked")
	})
}

// TestFlush_CleanNoop pins that a cache with no records writes no manifest —
// the observable the e2e proof uses: Flush is dirty if and only if at least
// one figure rendered, so an all-skip run leaves the manifest mtime alone.
func TestFlush_CleanNoop(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	rc := rendercache.New(dir)
	require.NoError(t, rc.Flush(), "flush a clean cache")

	_, err := os.Stat(filepath.Join(dir, rendercache.ManifestName))
	assert.True(t, os.IsNotExist(err), "a clean cache must not write a manifest")
}

// TestStats pins the decision counters: skips and renders are tracked per
// figure so tests and the e2e proof can assert the render CALL was skipped,
// not just the write.
func TestStats(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	w := output.NewWriter(dir)

	require.NoError(t, w.Write("multi", "", "svg", []byte("one")), "write first figure")
	require.NoError(t, w.Write("multi", "sys", "svg", []byte("two")), "write second figure")

	rc := rendercache.New(dir)

	rc.RecordFigure(w, figureGraph("Context", "sys"), "multi", "", "svg", []byte("one"))
	rc.RecordFigure(w, figureGraph("Sys", "db"), "multi", "sys", "svg", []byte("two"))
	require.NoError(t, rc.Flush(), "flush manifest")

	fresh := rendercache.New(dir)

	assert.True(t, fresh.SkipFigure(w, figureGraph("Context", "sys"), "multi", "", "svg"), "recorded figure skips")
	assert.False(t, fresh.SkipFigure(w, figureGraph("Changed", "sys"), "multi", "", "svg"), "changed figure renders")

	stats := fresh.Stats()
	assert.Equal(t, 1, stats.Skipped, "one figure skipped")
	assert.Equal(t, 0, stats.Rendered, "no renders in the second cache")
}
