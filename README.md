# go-starlark-syntaxutil

Generic helpers for working with `go.starlark.net/syntax` AST
nodes. Pure-Starlark; no Bazel knowledge. Shared by any Go tool
that statically analyzes `.bzl` / `BUILD` / `MODULE.bazel` /
`BUCK` / Copybara / Tilt source.

## What's here

- **`kwarg.go`** — keyword-argument extraction for
  `*syntax.CallExpr`. `KeywordArg` returns the value expression
  for a kwarg by name; typed variants
  (`StringKeywordArg`, `BoolKeywordArg`, `IntKeywordArg`,
  `StringListKeywordArg`, `IdentListKeywordArg`) handle the
  common literal shapes. `PositionalStrings` returns every
  positional string literal in source order.
- **`ident.go`** — `IdentName` returns the trailing identifier
  of common `syntax.Node` shapes (Ident, DotExpr, ParenExpr).
- **`loads.go`** — `CollectLoads` builds a map of local names
  to their `(path, original_symbol)` import via `load()`.
- **`loadpath.go`** — `ResolveLoadedFile` normalizes a load
  path (`:foo.bzl`, `//pkg:bar.bzl`) against a caller's
  relative path.
- **`topdict.go`** — `CollectTopLevelDictBindings` scans a
  file's top-level `IDENT = {...}` bindings.
- **`paths.go`** — `IsTestOrExamplePath` is a heuristic
  classifier for file paths that traverse `test/`, `tests/`,
  `examples/`, `vendor/`, `third_party/` etc.
- **`provenance.go`** — `ProvenanceFrom` returns the four
  coordinates (`startCol`, `startRow`, `endCol`, `endRow`)
  of a `syntax.Node`. Returns raw ints; callers wrap into
  their own serialization struct.

## Why it exists

Three near-term Go consumers of `go.starlark.net/syntax`
(`assay`, `go-bzlmod-ast`, `starlark-go-bazel`) were each
reinventing the same kwarg + ident + load extraction helpers.
This library is the deduplicated home. It depends only on
`go.starlark.net`.

## Status

Pre-tag. Pseudo-versioned (`v0.0.0-YYYYMMDDhhmmss-<sha>`) until
a second consumer adopts and the API surface settles. Then
tagged at `v0.1.0`.

## Usage

```go
import "github.com/albertocavalcante/go-starlark-syntaxutil"

// In your AST walker:
doc := syntaxutil.StringKeywordArg(call, "doc")
providers := syntaxutil.IdentListKeywordArg(call, "providers")
```

## Layout decisions

- **No `Provenance` struct.** `ProvenanceFrom` returns coords as
  named integers; each consumer wraps into their own struct
  (with JSON tags, helper methods, etc.). Decouples the lib's
  API from any consumer's serialization shape.
- **No Bazel-specific helpers.** `IsBazelDepCall`, `IsRuleCall`,
  etc. live in consumers (assay/bzlwalk, go-bzlmod-ast). This
  library stays pure Starlark.

## Conventions

Following the portfolio standard (per
[`memory/feedback_go_project_conventions.md`](https://github.com/albertocavalcante/...)):

- Go 1.26.0
- `tools.go.mod` split for golangci-lint + gotestsum + shfmt
- `.golangci.toml` (TOML v2)
- Justfile with `check` / `dev` recipes; `just install-tools`
  bootstraps `just` + `shellcheck` via hermetic installers
- Forgejo primary at `git.alberto.engineer/adsc/go-starlark-syntaxutil`,
  GitHub mirror at `github.com/albertocavalcante/go-starlark-syntaxutil`
- MIT 2026

## License

MIT.
