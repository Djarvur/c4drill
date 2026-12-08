package output_test

import (
	"path/filepath"
	"testing"

	"github.com/Djarvur/c4drill/internal/output"
	"github.com/stretchr/testify/assert"
)

// TestRelPath pins the two output layouts Write computes, extracted as a
// package function so the render-skip cache and the writer share ONE path
// computation — manifest keys and written files can never disagree
// (quick 261209-1kf).
func TestRelPath(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "multi.svg", output.RelPath("multi", "", "svg"),
		"C1 (empty unitPath) lands flat at {basename}.{format}")

	assert.Equal(t, filepath.Join("multi", "sys", "db.svg"),
		output.RelPath("multi", "sys.db", "svg"),
		"C2/C3 dotted paths become directory hierarchies under {basename}")
}
