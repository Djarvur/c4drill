package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Djarvur/c4drill/internal/output"
	"github.com/Djarvur/c4drill/internal/parser"
	"github.com/Djarvur/c4drill/internal/rendercache"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestExportViewSkipsOnSecondCall pins the GUI export's render-skip behavior
// through the SAME rendercache.Cache helper the CLI uses: the first export
// renders and records, and a second export over the same model, writer and
// output dir with a fresh cache skips the render CALL — the returned file
// list is unchanged and the stats show the figure skipped (quick 261209-1kf).
func TestExportViewSkipsOnSecondCall(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("testdata", "demo", "demo.toml"))
	require.NoError(t, err, "read demo fixture")

	m, err := parser.Parse(data)
	require.NoError(t, err, "parse demo fixture")

	dir := t.TempDir()
	w := output.NewWriter(dir)

	first := rendercache.New(dir)
	files1, err := exportView(m, "demo", RenderOptions{
		Target:      "",
		AllExpanded: false,
		Expanded:    nil,
		Legend:      nil,
	}, FormatSVG, w, first)
	require.NoError(t, err, "first export renders")
	require.NoError(t, first.Flush(), "flush manifest")

	second := rendercache.New(dir)
	files2, err := exportView(m, "demo", RenderOptions{
		Target:      "",
		AllExpanded: false,
		Expanded:    nil,
		Legend:      nil,
	}, FormatSVG, w, second)
	require.NoError(t, err, "second export skips")

	assert.Equal(t, files1, files2, "the returned file list is unchanged by the skip")

	stats := second.Stats()
	assert.Equal(t, 1, stats.Skipped, "the second export's figure is skipped")
	assert.Equal(t, 0, stats.Rendered, "no render may happen on the second export")
}
