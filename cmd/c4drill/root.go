// Package main provides the CLI entry point for c4drill.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Djarvur/c4drill/internal/c4d"
	"github.com/Djarvur/c4drill/internal/graph"
	"github.com/Djarvur/c4drill/internal/include"
	"github.com/Djarvur/c4drill/internal/model"
	"github.com/Djarvur/c4drill/internal/output"
	"github.com/Djarvur/c4drill/internal/parser"
	"github.com/Djarvur/c4drill/internal/peer"
	"github.com/Djarvur/c4drill/internal/render"
	"github.com/Djarvur/c4drill/internal/rendercache"
	"github.com/Djarvur/c4drill/internal/template"
	"github.com/Djarvur/c4drill/internal/validator"
	"github.com/Djarvur/c4drill/internal/view"
	"github.com/spf13/cobra"
)

// Static errors for better error handling.
var (
	errInvalidFormat    = errors.New("invalid format: must be dot, svg, html, png, or plantuml")
	errInvalidEdges     = errors.New("invalid edges: must be straight, spline, square, or ortho")
	errValidationFailed = errors.New("validation failed")
	errGenerateView     = errors.New("failed to generate view")
	errBuildGraph       = errors.New("failed to build graph")
	errUnsupportedExt   = errors.New("unsupported input extension")
)

const (
	formatDot  = "dot"
	formatSVG  = "svg"
	formatHTML = "html"
	formatPNG  = "png"
	// formatPlantUML is the -f value; the files it writes carry the
	// .puml extension C4-PlantUML users expect (issue #25), so the writer
	// is called with pumlExt instead of the flag value.
	formatPlantUML = "plantuml"
	pumlExt        = "puml"
)

// Accepted input extensions (D-27): dispatch is extension-based and fails
// closed — .toml -> TOML front-end, .c4d -> C4D front-end, anything else is a
// hard parse error naming the accepted extensions (no content sniffing).
const (
	extToml = ".toml"
	extC4d  = ".c4d"
)

//nolint:gochecknoglobals // Cobra flags require package-level variables for PersistentFlags registration
var (
	format     string
	outputDir  string
	expanded   bool
	plain      bool
	noColors   bool
	noStyles   bool
	noLength   bool
	noRank     bool
	noLabels   bool
	labelRatio float64
	edges      string
	version    = "dev"
)

// rootLong is the root command's long help: input dispatch (D-27), output
// layout, and usage examples.
const rootLong = `Generate C4 architecture diagrams from TOML or C4D definitions.

Input dispatch is by extension (D-27): .toml files parse through the TOML
front-end, .c4d files through the C4D DSL front-end — both render directly
through the full pipeline (C4D is a first-class authoring format, D-29).
Any other extension is a hard error.

Supports C1 (Context), C2 (Container), and C3 (Component) level diagrams
with drill-down navigation between levels.

Examples:
  c4drill architecture.toml
  c4drill architecture.c4d
  c4drill architecture.toml -o ./docs/diagrams
  c4drill architecture.toml -f dot -o ./output
  c4drill architecture.toml -f png -o ./output
  c4drill architecture.toml -f plantuml -o ./output

Output:
  - C1 diagram: {basename}.{format}
  - C2 diagrams: {basename}/{system}.{format}
  - C3 diagrams: {basename}/{system}/{container}.{format}
  For -f png each raster also gains a sibling .html doc carrying the
  clickable navigation (breadcrumb, drill-down, references) a bare PNG
  cannot hold. For -f plantuml the files are written with the .puml
  extension: C4-PlantUML sources whose drill-down links point at the
  sibling .svg files, so plantuml -tsvg output stays clickable.`

// NewRootCmd creates the root command for c4drill.
// It configures flags, validation, and the main execution function.
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "c4drill <input.toml|input.c4d>",
		Short:        "Generate C4 architecture diagrams from TOML and C4D",
		Long:         rootLong,
		Version:      version,
		Args:         cobra.MaximumNArgs(1),
		RunE:         runRoot,
		SilenceUsage: true,
	}

	cmd.PersistentFlags().StringVarP(&format, "format", "f", formatSVG,
		"Output format (dot|svg|html|png|plantuml)")
	cmd.PersistentFlags().StringVarP(&outputDir, "output", "o", "",
		"Output directory (default: same as input file)")
	cmd.PersistentFlags().BoolVar(&expanded, "expanded", false,
		"Generate all-expanded diagram showing all units")
	cmd.PersistentFlags().BoolVar(&plain, "plain", false,
		"Ignore author-custom formatting: default unit/edge styling, spacing and ranking, plain-text labels")
	cmd.PersistentFlags().StringVar(&edges, "edges", "",
		"Override edge routing style for every generated diagram (straight|spline|square|ortho)")
	cmd.PersistentFlags().BoolVar(&noColors, "no-colors", false,
		"Suppress colouring only: author unit/link colors and kind-derived edge colours")
	cmd.PersistentFlags().BoolVar(&noStyles, "no-styles", false,
		"Suppress line styles only: author unit/link style overrides")
	cmd.PersistentFlags().BoolVar(&noLength, "no-length", false,
		"Suppress link spacing only: link length no longer sets minlen")
	cmd.PersistentFlags().BoolVar(&noRank, "no-rank", false,
		"Suppress ranking hints only: link rank reverse/equal ignored")
	cmd.PersistentFlags().BoolVar(&noLabels, "no-labels", false,
		"Suppress edge label text only: nodes, clusters and the legend keep their labels")
	cmd.PersistentFlags().Float64Var(&labelRatio, "label-ratio", 0,
		"Width:height ratio for unit labels (default: 1.6, credit card proportions)")
	// Bound directly to the c4d package knob: every parse path in the
	// process (render, check, fmt, convert, serve/LSP, [[include]]
	// resolution) reads it, so one inherited persistent flag covers all
	// subcommands without threading a parameter through the pipeline.
	cmd.PersistentFlags().Uint64Var(&c4d.MaxExpressions, "max-expressions", c4d.MaxExpressions,
		"Cap pigeon expression evaluations when parsing .c4d input; 0 disables the cap")

	// Subcommands (Plan 35-07): convert between TOML and C4D formats.
	cmd.AddCommand(newConvertCmd())

	// Subcommands (Plan 35-08): format both authoring formats in place.
	cmd.AddCommand(newFMTCmd())

	// Subcommand (issue #32): the language server the editor plugins and the
	// GUI app consume.
	cmd.AddCommand(newServeCmd())

	// Subcommand (issue #41): render-free model validation.
	cmd.AddCommand(newCheckCmd())

	return cmd
}

// runRoot is the main execution function for the root command.
// It validates flags early, then orchestrates the full pipeline.
func runRoot(cmd *cobra.Command, args []string) error {
	// Show help if no input file provided
	if len(args) == 0 {
		if err := cmd.Help(); err != nil {
			return fmt.Errorf("show help: %w", err)
		}

		return nil
	}

	// Validate flags early (before file I/O)
	if err := validateOutputFlags(); err != nil {
		return err
	}

	// Set label ratio for word-wrapping
	render.LabelRatio = getLabelRatio()

	inputPath := args[0]

	// Default output directory to input file's directory
	outDir := resolveOutDir(inputPath)

	// Stages 1→2: parse (extension dispatch), resolve includes, expand
	// templates, resolve relative peers, validate — the render pipeline
	// front-half, shared with the check subcommand through ONE helper (D-02)
	// so the stage order, the stage-prefixed errors, and the validation
	// error surface cannot drift between check and render (D-03).
	m, err := parseValidatedModel(cmd, inputPath)
	if err != nil {
		return err
	}

	// Derive basename from input file
	basename := deriveBasename(inputPath)

	// Create output writer
	writer := output.NewWriter(outDir)

	// The per-figure render-skip cache: a figure whose inputs are unchanged
	// AND whose on-disk output is byte-identical to the recorded render skips
	// the WASM layout call entirely (quick 261209-1kf).
	rc := rendercache.New(outDir)
	defer func() { _ = rc.Flush() }() // cache persistence is an optimization, never a correctness requirement

	// Handle --expanded mode (skip normal C1/C2/C3 generation)
	if expanded {
		return processExpandedView(m, basename, writer)
	}

	// Collect all expanded unit paths (C1 + expanded C2/C3)
	expandedPaths := collectExpandedPaths(m)

	// Stage 3-6: Generate all views and write
	for _, unitPath := range expandedPaths {
		if err := processView(m, unitPath, basename, writer, rc); err != nil {
			return err
		}
	}

	return nil // Success - silent per spec
}

// parseValidatedModel runs the shared pipeline front-half (stages 1→2, D-02)
// both the render root command and the check subcommand call — ONE
// implementation so check reports exactly what render reports (D-03):
//
// Stage 1: Parse — extension dispatch (D-27): .toml -> TOML front-end,
// .c4d -> C4D front-end so a .c4d document renders directly through the
// rest of the pipeline unchanged (D-29). Unknown extensions fail closed
// with a hard error naming the accepted ones — no fallback parsing.
//
// Stage 1a: Resolve includes (Phase 32; runs FIRST — before
// template.Expand and Validate). Walks every [[include]] directive,
// recursively ParseFile+merges the transitively-included files into one
// *parser.Model per D-09/D-10/D-11/INC-08. A no-op (returns m unchanged)
// when the model has no [[include]] — guaranteeing no regression for
// single-file input. Pipeline ordering is load-bearing: include must run
// before template.Expand so templates defined in included files are visible
// to [[use]] in the entry file (XC-02).
//
// Stage 1.5: Expand templates (Phase 31; runs after Parse, before
// peer.Resolve + Validate). Turns every [[use]] instantiation into a
// concrete, parametrized unit subtree drained into m.Units/m.UnitOrder,
// producing a model structurally indistinguishable from a hand-authored
// one. A no-op (returns m unchanged) when the model has no templates —
// guaranteeing no regression for hand-authored-only input. Pipeline
// ordering: Parse -> template.Expand -> peer.Resolve -> Validate.
//
// Stage 1.6: Resolve relative peers (Phase 30; runs after
// template.Expand, before Validate). Rewrites every bare Link.Peer to an
// absolute dotted path so the validator sees only absolute paths. A miss
// at root is a hard error naming the peer + host.
//
// Stage 2: Validate — on failure the errors are printed on
// cmd.OutOrStderr() (the render writer choice) and errValidationFailed is
// returned; on success the validated model is returned for the callers'
// stage 3+. Render-only concerns (validateOutputFlags, render.LabelRatio)
// stay with the render caller (D-05) — check never touches them.
func parseValidatedModel(cmd *cobra.Command, inputPath string) (*parser.Model, error) {
	m, err := parseInput(inputPath)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}

	if m, err = include.Resolve(m, filepath.Dir(inputPath), inputPath); err != nil {
		return nil, fmt.Errorf("include: %w", err)
	}

	m, err = template.Expand(m)
	if err != nil {
		return nil, fmt.Errorf("expand: %w", err)
	}

	if err := peer.Resolve(m); err != nil {
		return nil, fmt.Errorf("resolve peers: %w", err)
	}

	valErrors := validator.Validate(m)
	if len(valErrors) > 0 {
		validator.ReportErrors(valErrors, cmd.OutOrStderr())

		return nil, errValidationFailed
	}

	return m, nil
}

// parseInput parses the input file through the front-end its extension
// selects (D-27): .toml -> TOML front-end, .c4d -> C4D front-end (D-29 — a
// .c4d document parses straight into the Model hub the pipeline consumes).
// Any other extension is a hard error naming the accepted ones; the caller
// prefixes all failures with the parse stage name.
//
//nolint:wrapcheck // runRoot wraps the returned error with the parse: stage prefix
func parseInput(inputPath string) (*parser.Model, error) {
	switch ext := filepath.Ext(inputPath); ext {
	case extToml:
		return parser.ParseFile(inputPath)
	case extC4d:
		return c4d.ParseFile(inputPath)
	default:
		return nil, fmt.Errorf("%w %q (accepted: %s, %s)", errUnsupportedExt, ext, extToml, extC4d)
	}
}

// resolveOutDir defaults the output directory to the input file's directory.
func resolveOutDir(inputPath string) string {
	if outputDir != "" {
		return outputDir
	}

	return filepath.Dir(inputPath)
}

// deriveBasename strips the extension from the input file name, falling back
// to "diagram" for dotfiles with no basename.
func deriveBasename(inputPath string) string {
	basename := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	if basename == "" {
		return "diagram"
	}

	return basename
}

// collectExpandedPaths returns all unit paths that need diagrams.
// Always includes "" for C1, plus paths for any unit that has subunits.
// Units are auto-detected (any unit with subunits gets a sub-diagram).
// This can be overridden by properties.expanded or per-unit expanded lists.
func collectExpandedPaths(m *parser.Model) []string {
	// Preallocate with capacity for C1 + expanded units
	paths := make([]string, 0, 1+len(m.Units))
	paths = append(paths, "") // Always include C1

	// Deterministic figure order per m.UnitOrder (front-end authoring order);
	// render order feeds the WASM engine's process-global object counter
	// (quick 261208-ee8) — the previous m.Units map range permuted it per
	// process, so untouched figures churned bytes across runs.
	for _, name := range m.UnitOrder {
		unit := m.Units[name]
		if unit == nil {
			continue
		}

		paths = append(paths, collectExpandableUnitPaths(name, unit)...)
	}

	return paths
}

// collectExpandableUnitPaths recursively collects paths of units that should have sub-diagrams.
// A unit gets a sub-diagram if it has subunits (auto-detect).
func collectExpandableUnitPaths(parentPath string, unit *model.Unit) []string {
	var paths []string

	// Auto-detect: any unit with subunits should have a sub-diagram
	if len(unit.Subunits) > 0 {
		paths = append(paths, parentPath)

		// Recurse into subunits (they may also have subunits)
		var subOrder []string
		if len(unit.SubunitOrder) > 0 {
			subOrder = unit.SubunitOrder
		} else {
			for subName := range unit.Subunits {
				subOrder = append(subOrder, subName)
			}
		}

		for _, subName := range subOrder {
			subUnit := unit.Subunits[subName]
			if subUnit == nil {
				continue
			}

			subPath := parentPath + "." + subName
			paths = append(paths, collectExpandableUnitPaths(subPath, subUnit)...)
		}
	}

	return paths
}

// processView generates a view, builds graph, renders, and writes.
func processView(m *parser.Model, unitPath, basename string, writer *output.Writer, rc *rendercache.Cache) error {
	// Generate appropriate view based on path
	var v *view.View

	switch {
	case unitPath == "":
		v = view.GenerateC1View(m)
	case isC2Path(unitPath):
		v = view.GenerateC2View(m, unitPath)
	default:
		v = view.GenerateC3View(m, unitPath)
	}

	if v == nil {
		return fmt.Errorf("%w: %q", errGenerateView, unitPath)
	}

	applyRenderFlags(v)

	// Build graph with navigation
	g := graph.BuildGraphWithPath(v, unitPath, basename, format)
	if g == nil {
		return fmt.Errorf("%w: %q", errBuildGraph, unitPath)
	}

	// Render-skip guard (quick 261209-1kf): the figure on disk is already
	// byte-identical to what these inputs produce, so neither the layout
	// call nor the write is needed. png and plantuml figures keep full
	// renders in v1 — a png figure writes TWO files (the raster plus its
	// sibling HTML navigation doc), so skipping on the raster alone could
	// leave a deleted sibling unrecovered, and plantuml writes through its
	// own .puml layout.
	if skipUnchangedFigure(rc, writer, g, basename, unitPath, format) {
		return nil
	}

	// Render with output directory for icon extraction (SVG/HTML use the same
	// graphviz SVG pipeline; HTML post-processes the bytes into a wrapper doc;
	// PNG renders the raster and additionally writes its HTML navigation doc)
	var (
		data []byte
		err  error
	)

	switch format {
	case formatSVG:
		data, err = render.RenderSVGWithOutput(g, writer.BaseDir())
	case formatHTML:
		data, err = render.RenderHTML(g)
	case formatPNG:
		return writePNGView(g, basename, unitPath, writer)
	case formatPlantUML:
		return writePlantUMLView(g, basename, unitPath, writer)
	default:
		data, err = render.Render(g, format)
	}

	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	// Write
	if err := writer.Write(basename, unitPath, format, data); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	rc.RecordFigure(writer, g, basename, unitPath, format, data)

	return nil
}

// skipUnchangedFigure reports whether the render can be skipped for the
// figure: the cache holds a matching manifest entry whose recorded output is
// byte-identical to the file on disk. png and plantuml figures are excluded —
// they fan out through multi-file helpers whose sibling artifacts a
// single-file skip could strand (quick 261209-1kf).
func skipUnchangedFigure(
	rc *rendercache.Cache, writer *output.Writer, g *graph.Graph, basename, unitPath, format string,
) bool {
	if format == formatPNG || format == formatPlantUML {
		return false
	}

	return rc.SkipFigure(writer, g, basename, unitPath, format)
}

// applyRenderFlags threads the CLI's render flags onto every generated view:
// --plain (PLAIN-01/PLAIN-02), the granular switches (KEY-01), --no-labels
// (LBL-02) and --edges as the invocation-global override (D-03) — the
// builder applies it after the plain zeroing, so explicit user intent
// survives --plain (D-05/GEDGE-06).
func applyRenderFlags(v *view.View) {
	v.Plain = plain
	v.NoColors = noColors
	v.NoStyles = noStyles
	v.NoLength = noLength
	v.NoRank = noRank
	v.NoLabels = noLabels
	v.EdgesOverride = edges
}

// writePlantUMLView renders the diagram as a C4-PlantUML source document
// (issue #25) and writes it with the .puml extension — the flag value is
// "plantuml" but the artifact is what C4-PlantUML users and toolchains
// expect. The document carries the drill-down links on the element macros'
// $link parameter, so the plain-text file needs no sibling doc: converting
// it with plantuml -tsvg produces SVGs whose nodes are real anchors pointing
// at the sibling .svg files.
func writePlantUMLView(g *graph.Graph, basename, unitPath string, writer *output.Writer) error {
	data, err := render.RenderPlantUML(g)
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	if err := writer.Write(basename, unitPath, pumlExt, data); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

// writeExpandedPlantUMLView is writePlantUMLView for the --expanded single
// diagram: {basename}.expanded.puml.
func writeExpandedPlantUMLView(g *graph.Graph, basename string, writer *output.Writer) error {
	data, err := render.RenderPlantUML(g)
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	if err := writer.WriteExpanded(basename, pumlExt, data); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

// writePNGView renders the diagram as a PNG raster (issue #26) and writes it
// together with its sibling HTML navigation doc — a bare PNG cannot carry
// hyperlinks, so the .html page is the clickable layer (breadcrumb,
// drill-down, references) over the image. The doc embeds the PNG by the file
// name output.PNGImageName computes from the same layout the writer uses.
func writePNGView(g *graph.Graph, basename, unitPath string, writer *output.Writer) error {
	pngData, err := render.RenderPNG(g)
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	htmlDoc, err := render.RenderHTMLForPNG(g, output.PNGImageName(basename, unitPath))
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	if err := writer.Write(basename, unitPath, formatPNG, pngData); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	if err := writer.Write(basename, unitPath, formatHTML, htmlDoc); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

// writeExpandedPNGView is writePNGView for the --expanded single diagram:
// the raster is written to {basename}.expanded.png with its sibling
// {basename}.expanded.html navigation doc (image-only — the expanded graph
// carries no navigation data).
func writeExpandedPNGView(g *graph.Graph, basename string, writer *output.Writer) error {
	pngData, err := render.RenderPNG(g)
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	htmlDoc, err := render.RenderHTMLForPNG(g, output.ExpandedPNGImageName(basename))
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	if err := writer.WriteExpanded(basename, formatPNG, pngData); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	if err := writer.WriteExpanded(basename, formatHTML, htmlDoc); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

// processExpandedView generates a single all-expanded diagram showing all units.
// This is used for the --expanded flag which produces a single file with nested clusters.
func processExpandedView(m *parser.Model, basename string, writer *output.Writer) error {
	// Generate expanded view with all units at all nesting levels
	v := view.GenerateExpandedView(m)
	if v == nil {
		return fmt.Errorf("%w: expanded view", errGenerateView)
	}

	// PLAIN-01: --plain x --expanded — the expanded view gets the flag too
	// (BuildExpandedGraph copies View.Plain into Graph.Opts.Plain).
	// KEY-01: the granular switches thread the same way. LBL-02: --no-labels.
	// EDGES: --edges threads as the invocation-global override (D-03) here too
	// (D-05/GEDGE-06: survives --plain).
	v.Plain = plain
	v.NoColors = noColors
	v.NoStyles = noStyles
	v.NoLength = noLength
	v.NoRank = noRank
	v.NoLabels = noLabels
	v.EdgesOverride = edges

	// Build graph with nested clusters (no navigation for expanded view)
	g := graph.BuildExpandedGraph(v)
	if g == nil {
		return fmt.Errorf("%w: expanded graph", errBuildGraph)
	}

	// Render with icon extraction for SVG format; PNG gains its HTML doc
	var (
		data []byte
		err  error
	)

	switch format {
	case formatSVG:
		data, err = render.RenderSVGWithOutput(g, writer.BaseDir())
	case formatPNG:
		return writeExpandedPNGView(g, basename, writer)
	case formatPlantUML:
		return writeExpandedPlantUMLView(g, basename, writer)
	default:
		data, err = render.Render(g, format)
	}

	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	// Write to {basename}.expanded.{format}
	if err := writer.WriteExpanded(basename, format, data); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

// isC2Path checks if the path refers to a C2 (container) level unit.
func isC2Path(path string) bool {
	// C2 if the path has only one segment (no dots)
	return !strings.Contains(path, ".")
}

// validEdgesStyle reports whether s is one of the four edge-routing enum
// values (GEDGE-03). "square" is the documented ortho alias (GEDGE-02) —
// the enum is unchanged by the --edges flag.
func validEdgesStyle(s string) bool {
	return s == "straight" || s == "spline" || s == "square" || s == "ortho"
}

// validateOutputFlags validates the enum-valued output flags early, before any
// file I/O: --format and --edges both fail loudly naming the offending value
// (D-02). For --edges this is the ONLY loud gate — the render converter treats
// unknown styles as "unset", so an unvalidated value would be silently
// swallowed (GEDGE-04: no silent fallback).
func validateOutputFlags() error {
	if format != formatDot && format != formatSVG && format != formatHTML && format != formatPNG &&
		format != formatPlantUML {
		return fmt.Errorf("%w: %q", errInvalidFormat, format)
	}

	if edges != "" && !validEdgesStyle(edges) {
		return fmt.Errorf("%w: %q", errInvalidEdges, edges)
	}

	return nil
}

// getLabelRatio returns the label ratio from CLI flag, env var, or default.
// Priority: CLI flag > C4DRILL_LABEL_RATIO env var > default (1.6).
func getLabelRatio() float64 {
	if labelRatio > 0 {
		return labelRatio
	}

	if envVal := os.Getenv("C4DRILL_LABEL_RATIO"); envVal != "" {
		if v, err := strconv.ParseFloat(envVal, 64); err == nil && v > 0 {
			return v
		}
	}

	return 1.6
}
