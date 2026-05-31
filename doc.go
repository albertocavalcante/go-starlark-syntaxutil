// Package syntaxutil provides generic helpers for working with
// go.starlark.net/syntax AST nodes. It is pure Starlark — no Bazel,
// Buck2, Copybara, or Tilt knowledge — and consumed by tools that
// statically analyze any Starlark dialect.
//
// The helpers are intentionally narrow: keyword-argument extraction
// for call expressions, identifier name resolution for common Node
// shapes, load() collection, top-level dict-binding discovery, path
// classification, and source-span extraction. Each function does one
// thing.
//
// # Provenance
//
// Source positions are exposed via [ProvenanceFrom], which returns
// four named integers (start col/row, end col/row) rather than a
// Provenance struct. Each consumer wraps the coords into their own
// serialization shape (e.g., assay's report.Provenance carries JSON
// tags; go-bzlmod-ast may emit a different shape). This decouples
// the library's API from any consumer's wire format.
//
// # No-Bazel rule
//
// Bazel-specific predicates (IsBazelDepCall, IsRuleSymbol, etc.)
// belong in the consumer (assay/bzlwalk, go-bzlmod-ast). If a
// helper here mentions "Bazel" by name, it has drifted; file an
// issue.
package syntaxutil
