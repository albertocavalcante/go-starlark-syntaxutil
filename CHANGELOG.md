# Changelog

All notable changes to go-starlark-syntaxutil are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Sections used per release (Keep-A-Changelog v1.1.0): Added, Changed,
Deprecated, Removed, Fixed, Security. Empty sections are omitted.

## [Unreleased]

This section accumulates changes until the first `v0.1.0` tag,
which lands when a second consumer adopts the library and the
API surface settles. Pseudo-versions
(`v0.0.0-YYYYMMDDhhmmss-<sha>`) carry development through then.

### Added

Initial scaffold + helpers ported from `assay/internal/syntaxutil`:

- `kwarg.go` — `KeywordArg`, `StringKeywordArg`, `BoolKeywordArg`,
  `IntKeywordArg`, `StringListKeywordArg`, `IdentListKeywordArg`,
  `PositionalStrings`
- `ident.go` — `IdentName`
- `loads.go` — `CollectLoads`, `ImportedSymbol`
- `loadpath.go` — `ResolveLoadedFile`
- `topdict.go` — `CollectTopLevelDictBindings`
- `paths.go` — `IsTestOrExamplePath`
- `provenance.go` — `ProvenanceFrom` (returns coords; no struct)

Origin: [`assay/docs/lib-carveout-plan.md`](https://github.com/albertocavalcante/assay/blob/main/docs/lib-carveout-plan.md)
covering the rationale + the wider three-lib carve-out
(go-starlark-syntaxutil + go-bzlmod-ast + downstream refactor).
