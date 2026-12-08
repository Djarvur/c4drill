package render

import (
	"fmt"
	"regexp"
)

// stableGraphIDRe matches the SVG object ids GraphViz's emitter assigns to
// the anchor groups of an unnamed graph: id="a_graph0_N". The numeric suffix
// N is a per-process global object counter living in the go-graphviz WASM
// heap — it survives gv.Close() and advances with every render in the
// process (observed a_graph0_0 ↔ a_graph0_1 across two renders of the same
// figure, with the name segment constant because converter.go never calls
// SetName), so the emitted bytes must be canonicalized at the source
// (quick 261208-ee8).
//
//nolint:gochecknoglobals // compiled once, like wasmMutex (render.go)
var stableGraphIDRe = regexp.MustCompile(`a_graph0_\d+`)

// applyStableGraphIDs renumbers every a_graph0_N object id in SVG bytes to a
// per-figure ordinal (a_graph0_0, a_graph0_1, ...) in order of first
// appearance; a repeated old id maps to the same ordinal on every occurrence.
// Bytes not matching the pattern pass through untouched. render() applies it
// to the final SVG byte form, after applyPipeRendering, so every consumer
// (RenderSVG, RenderHTML, CLI, GUI) inherits byte-stable ids in one place.
func applyStableGraphIDs(data []byte) []byte {
	renumbered := make(map[string]string)

	return stableGraphIDRe.ReplaceAllFunc(data, func(match []byte) []byte {
		old := string(match)
		if mapped, ok := renumbered[old]; ok {
			return []byte(mapped)
		}

		mapped := fmt.Sprintf("a_graph0_%d", len(renumbered))
		renumbered[old] = mapped

		return []byte(mapped)
	})
}
