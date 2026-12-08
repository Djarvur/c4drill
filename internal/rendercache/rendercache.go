// Package rendercache provides the per-figure render-skip cache: a manifest
// in the output directory records each figure's input hash and output hash,
// so a figure whose inputs are unchanged AND whose on-disk output is
// byte-identical to the recorded render skips the WASM layout call entirely
// (quick 261209-1kf). The cache fails open — a missing, corrupt or truncated
// manifest degrades to a full render, so it can cost time, never correctness.
package rendercache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Djarvur/c4drill/internal/graph"
	"github.com/Djarvur/c4drill/internal/output"
	"github.com/Djarvur/c4drill/internal/render"
)

// ManifestName is the manifest file the cache persists beside the figures.
const ManifestName = ".c4drill-render-cache.json"

// dirPermission is the permission for the cache directory.
const dirPermission = 0o750

// entry records one figure's cache decision inputs: the input hash of the
// figure's graph plus render parameters, and the output hash of the bytes the
// last render produced.
type entry struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

// Stats tracks the cache's decisions so callers (and tests) can prove the
// render CALL was skipped, not just the write.
type Stats struct {
	Skipped  int `json:"skipped"`
	Rendered int `json:"rendered"`
}

// Cache is the per-output-dir render-skip cache. Entries are keyed by the
// figure path relative to dir, so the manifest stays valid when the output
// tree moves.
type Cache struct {
	dir      string
	entries  map[string]entry
	dirty    bool
	skipped  int
	rendered int
}

// New loads the manifest from dir, returning a cache over it. ANY load error
// — missing file, corrupt JSON, wrong shape — yields an empty cache: the
// cache fails open and every figure renders through the full pipeline
// (quick 261209-1kf).
func New(dir string) *Cache {
	c := &Cache{
		dir:      dir,
		entries:  make(map[string]entry),
		dirty:    false,
		skipped:  0,
		rendered: 0,
	}

	data, err := os.ReadFile(c.manifestPath())
	if err != nil {
		return c
	}

	var loaded map[string]entry
	if err := json.Unmarshal(data, &loaded); err != nil {
		return c
	}

	c.entries = loaded

	return c
}

// figurePath composes the absolute figure path exactly as output.Writer.Write
// does, so manifest keys and written files always agree.
func figurePath(w *output.Writer, basename, unitPath, format string) string {
	return filepath.Join(w.BaseDir(), output.RelPath(basename, unitPath, format))
}

// SkipFigure reports whether the figure can skip its render: the recorded
// input hash must match the figure's current inputs AND the on-disk output
// must be byte-identical to the recorded render — a skip is therefore
// byte-equivalent to a render, and tampering or deletion self-heals into a
// re-render (quick 261209-1kf).
func (c *Cache) SkipFigure(w *output.Writer, g *graph.Graph, basename, unitPath, format string) bool {
	path := figurePath(w, basename, unitPath, format)

	e, ok := c.entries[c.key(path)]
	if !ok {
		return false
	}

	if e.Input != render.InputHash(g, format) {
		return false
	}

	//nolint:gosec // G304: the figure path is the caller-owned output path the writer itself targets
	disk, err := os.ReadFile(path)
	if err != nil {
		return false
	}

	sum := sha256.Sum256(disk)
	if hex.EncodeToString(sum[:]) != e.Output {
		return false
	}

	c.skipped++

	return true
}

// RecordFigure records a freshly rendered figure: the input hash of its
// inputs and the output hash of the rendered bytes. Recomputing both is
// cheap relative to the render it follows.
func (c *Cache) RecordFigure(w *output.Writer, g *graph.Graph, basename, unitPath, format string, data []byte) {
	path := figurePath(w, basename, unitPath, format)

	sum := sha256.Sum256(data)

	c.entries[c.key(path)] = entry{
		Input:  render.InputHash(g, format),
		Output: hex.EncodeToString(sum[:]),
	}

	c.dirty = true
	c.rendered++
}

// Flush persists the manifest atomically (create-temp-then-rename in the
// cache dir). It is a no-op when clean: Flush is dirty if and only if at
// least one figure rendered, so an all-skip run leaves the manifest — and
// its mtime — untouched.
func (c *Cache) Flush() error {
	if !c.dirty {
		return nil
	}

	if err := os.MkdirAll(c.dir, dirPermission); err != nil {
		return fmt.Errorf("create cache dir: %w", err)
	}

	data, err := json.MarshalIndent(c.entries, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}

	tmp, err := os.CreateTemp(c.dir, ManifestName+".*")
	if err != nil {
		return fmt.Errorf("create manifest temp file: %w", err)
	}

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()

		return fmt.Errorf("write manifest temp file: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close manifest temp file: %w", err)
	}

	if err := os.Rename(tmp.Name(), c.manifestPath()); err != nil {
		return fmt.Errorf("rename manifest into place: %w", err)
	}

	return nil
}

// Stats returns the cache's decision counters.
func (c *Cache) Stats() Stats {
	return Stats{
		Skipped:  c.skipped,
		Rendered: c.rendered,
	}
}

// manifestPath returns the manifest's location beside the figures.
func (c *Cache) manifestPath() string {
	return filepath.Join(c.dir, ManifestName)
}

// key maps an absolute figure path to its manifest key, relative to the cache
// dir; the raw path is the error fallback so a pathological input still gets
// a stable key.
func (c *Cache) key(absPath string) string {
	rel, err := filepath.Rel(c.dir, absPath)
	if err != nil {
		return absPath
	}

	return rel
}
