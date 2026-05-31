package syntaxutil

import "go.starlark.net/syntax"

// ProvenanceFrom returns the source coordinates of a syntax node:
// the column and row of the span's start, and the column and row of
// the span's end. The file argument is returned verbatim — it's the
// caller's responsibility to pass the module-relative path (or
// whatever string they want to surface downstream).
//
// Returning four named ints (rather than a struct) decouples this
// library from any consumer's serialization shape. assay wraps the
// coords into report.Provenance with JSON tags; go-bzlmod-ast may
// emit a different shape. Each consumer owns its wire format.
func ProvenanceFrom(file string, n syntax.Node) (filePath string, startCol, startRow, endCol, endRow int) {
	start, end := n.Span()
	return file, int(start.Col), int(start.Line), int(end.Col), int(end.Line)
}
