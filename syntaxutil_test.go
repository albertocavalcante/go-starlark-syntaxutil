package syntaxutil_test

// Tests for the generic AST helpers. Ported from
// assay/internal/syntaxutil during Phase 0A of the lib carve-out.
// Assertions + behavior unchanged from the assay-side originals
// except for ProvenanceFrom which now returns named ints instead
// of a Provenance struct.

import (
	"testing"

	"go.starlark.net/syntax"

	syntaxutil "github.com/albertocavalcante/go-starlark-syntaxutil"
)

// parse is a tiny scaffolding helper — every test wants a
// *syntax.File from a literal source string. The filename is
// arbitrary; nothing in syntaxutil reads from disk.
func parse(t *testing.T, src string) *syntax.File {
	t.Helper()
	f, err := (&syntax.FileOptions{}).Parse("test.bzl", src, syntax.RetainComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return f
}

// ── IdentName ─────────────────────────────────────────────────────────

func TestIdentName(t *testing.T) {
	// Build representative nodes by parsing snippets and pulling
	// the relevant expression out. Easier and less brittle than
	// hand-constructing AST nodes.
	cases := []struct {
		src  string
		want string
	}{
		{`foo()`, "foo"},
		{`a.b()`, "b"},   // DotExpr — trailing name
		{`a.b.c()`, "c"}, // chained DotExpr
		{`(1+2)()`, ""},  // ParenExpr (or BinaryExpr) — unsupported shape
	}
	for _, tc := range cases {
		f := parse(t, tc.src)
		// The first top-level statement is an ExprStmt wrapping a CallExpr;
		// IdentName operates on the Fn.
		es, ok := f.Stmts[0].(*syntax.ExprStmt)
		if !ok {
			t.Fatalf("%q: expected ExprStmt", tc.src)
		}
		call, ok := es.X.(*syntax.CallExpr)
		if !ok {
			t.Fatalf("%q: expected CallExpr", tc.src)
		}
		if got := syntaxutil.IdentName(call.Fn); got != tc.want {
			t.Errorf("IdentName(%q) = %q, want %q", tc.src, got, tc.want)
		}
	}
}

// ── KeywordArg + typed variants ───────────────────────────────────────

func TestKeywordArg_BareForm(t *testing.T) {
	f := parse(t, `foo(name = "bar", count = 3)`)
	call := f.Stmts[0].(*syntax.ExprStmt).X.(*syntax.CallExpr)

	// Present kwarg: get the bound expression.
	if got := syntaxutil.KeywordArg(call, "name"); got == nil {
		t.Errorf("KeywordArg('name') = nil, expected the value expression")
	}
	// Absent kwarg.
	if got := syntaxutil.KeywordArg(call, "missing"); got != nil {
		t.Errorf("KeywordArg('missing') = %v, want nil", got)
	}
}

func TestStringKeywordArg(t *testing.T) {
	f := parse(t, `foo(name = "hello", number = 42, dynamic = x)`)
	call := f.Stmts[0].(*syntax.ExprStmt).X.(*syntax.CallExpr)

	if got := syntaxutil.StringKeywordArg(call, "name"); got != "hello" {
		t.Errorf("StringKeywordArg('name') = %q, want %q", got, "hello")
	}
	if got := syntaxutil.StringKeywordArg(call, "number"); got != "" {
		t.Errorf("non-literal string returns; got %q", got)
	}
	if got := syntaxutil.StringKeywordArg(call, "dynamic"); got != "" {
		t.Errorf("Ident value returns; got %q", got)
	}
	if got := syntaxutil.StringKeywordArg(call, "missing"); got != "" {
		t.Errorf("absent returns non-empty; got %q", got)
	}
}

func TestBoolKeywordArg(t *testing.T) {
	f := parse(t, `foo(yes = True, no = False, dynamic = flag, missing_arg = 0)`)
	call := f.Stmts[0].(*syntax.ExprStmt).X.(*syntax.CallExpr)

	if !syntaxutil.BoolKeywordArg(call, "yes") {
		t.Errorf("BoolKeywordArg('yes') = false, want true")
	}
	if syntaxutil.BoolKeywordArg(call, "no") {
		t.Errorf("BoolKeywordArg('no') = true, want false")
	}
	if syntaxutil.BoolKeywordArg(call, "dynamic") {
		t.Errorf("BoolKeywordArg('dynamic') = true (Ident isn't True literal)")
	}
	if syntaxutil.BoolKeywordArg(call, "absent") {
		t.Errorf("BoolKeywordArg('absent') = true, want false")
	}
}

func TestStringListKeywordArg(t *testing.T) {
	f := parse(t, `foo(items = ["a", "b", "c"], mixed = ["x", y, "z"], single = ["only"], scalar = "x")`)
	call := f.Stmts[0].(*syntax.ExprStmt).X.(*syntax.CallExpr)

	if got := syntaxutil.StringListKeywordArg(call, "items"); len(got) != 3 || got[0] != "a" || got[2] != "c" {
		t.Errorf("items = %v, want [a b c]", got)
	}
	// Mixed list — non-literal entries are skipped silently.
	if got := syntaxutil.StringListKeywordArg(call, "mixed"); len(got) != 2 {
		t.Errorf("mixed = %v, want literal-only prefix [x z]", got)
	}
	if got := syntaxutil.StringListKeywordArg(call, "scalar"); got != nil {
		t.Errorf("scalar = %v, want nil (not a list)", got)
	}
}

func TestIdentListKeywordArg(t *testing.T) {
	// `provides = [GoInfo, GoArchive]` is the canonical use — providers
	// referenced as bare Idents, not string literals.
	f := parse(t, `foo(idents = [Alpha, Beta, Gamma], mixed = [Alpha, "string", Beta], absent_test = "x")`)
	call := f.Stmts[0].(*syntax.ExprStmt).X.(*syntax.CallExpr)

	if got := syntaxutil.IdentListKeywordArg(call, "idents"); len(got) != 3 || got[0] != "Alpha" || got[2] != "Gamma" {
		t.Errorf("idents = %v, want [Alpha Beta Gamma]", got)
	}
	// Mixed list — string literal entry skipped silently; Ident-only
	// prefix preserved.
	if got := syntaxutil.IdentListKeywordArg(call, "mixed"); len(got) != 2 || got[0] != "Alpha" || got[1] != "Beta" {
		t.Errorf("mixed = %v, want Ident-only [Alpha Beta]", got)
	}
	// Non-list value — return nil.
	if got := syntaxutil.IdentListKeywordArg(call, "absent_test"); got != nil {
		t.Errorf("absent_test = %v, want nil (not a list)", got)
	}
	// Truly absent kwarg — return nil.
	if got := syntaxutil.IdentListKeywordArg(call, "absent"); got != nil {
		t.Errorf("absent = %v, want nil", got)
	}
}

// ── CollectLoads ──────────────────────────────────────────────────────

func TestCollectLoads(t *testing.T) {
	f := parse(t, `
load("@bazel_skylib//:lib.bzl", "string_flag", local_alias = "renamed_remote")
load(":sibling.bzl", "BASE")
`)
	loads := syntaxutil.CollectLoads(f)

	// Three local bindings expected.
	if got := len(loads); got != 3 {
		t.Fatalf("got %d loads, want 3 (%+v)", got, loads)
	}

	// Direct re-export: local name equals original.
	if imp, ok := loads["string_flag"]; !ok || imp.OriginalName != "string_flag" {
		t.Errorf("string_flag: got %+v", imp)
	}
	if imp := loads["string_flag"]; imp.ModulePath != "@bazel_skylib//:lib.bzl" {
		t.Errorf("string_flag module path: got %q", imp.ModulePath)
	}

	// Renamed import: local name differs from original.
	if imp, ok := loads["local_alias"]; !ok || imp.OriginalName != "renamed_remote" {
		t.Errorf("local_alias: got %+v", imp)
	}

	// Sibling .bzl in same package.
	if imp, ok := loads["BASE"]; !ok || imp.ModulePath != ":sibling.bzl" {
		t.Errorf("BASE: got %+v", imp)
	}
}

func TestCollectLoads_NilFile(t *testing.T) {
	if got := syntaxutil.CollectLoads(nil); len(got) != 0 {
		t.Errorf("nil file: got %v, want empty map", got)
	}
}

// ── CollectTopLevelDictBindings ───────────────────────────────────────

func TestCollectTopLevelDictBindings(t *testing.T) {
	f := parse(t, `
EMPTY = {}
ATTRS = {"name": attr.string()}
NUMBER = 42
MIXED, OTHER = 1, 2
CALL = some_func()

def _impl(ctx):
    LOCAL = {"x": 1}  # not top-level — must NOT be collected
`)
	dicts := syntaxutil.CollectTopLevelDictBindings(f)

	if _, ok := dicts["EMPTY"]; !ok {
		t.Errorf("EMPTY not collected")
	}
	if _, ok := dicts["ATTRS"]; !ok {
		t.Errorf("ATTRS not collected")
	}
	if _, ok := dicts["NUMBER"]; ok {
		t.Errorf("NUMBER (non-dict RHS) shouldn't be collected")
	}
	if _, ok := dicts["MIXED"]; ok {
		t.Errorf("MIXED (multi-LHS) shouldn't be collected")
	}
	if _, ok := dicts["CALL"]; ok {
		t.Errorf("CALL (function call RHS) shouldn't be collected")
	}
	if _, ok := dicts["LOCAL"]; ok {
		t.Errorf("LOCAL (inside def — not top-level) shouldn't be collected")
	}
}

func TestCollectTopLevelDictBindings_NilFile(t *testing.T) {
	if got := syntaxutil.CollectTopLevelDictBindings(nil); got != nil {
		t.Errorf("nil file: got %v, want nil", got)
	}
}

// ── ResolveLoadedFile ─────────────────────────────────────────────────

func TestResolveLoadedFile(t *testing.T) {
	cases := []struct {
		caller, load, want string
		ok                 bool
	}{
		// Same-package relative.
		{"pkg/sub/defs.bzl", ":foo.bzl", "pkg/sub/foo.bzl", true},
		// Absolute from workspace root.
		{"anywhere.bzl", "//pkg:foo.bzl", "pkg/foo.bzl", true},
		{"anywhere.bzl", "//pkg/sub:foo.bzl", "pkg/sub/foo.bzl", true},
		// Root-level file.
		{"anywhere.bzl", "//:foo.bzl", "foo.bzl", true},
		{"anywhere.bzl", "//foo.bzl", "foo.bzl", true},
		// Bazel 7+ canonical-local form.
		{"anywhere.bzl", "@//pkg:foo.bzl", "pkg/foo.bzl", true},
		// Canonical label of the main repository.
		{"pkg/a.bzl", "@@//pkg:foo.bzl", "pkg/foo.bzl", true},
		// Nothing may resolve outside the module.
		{"pkg/a.bzl", "//../../etc:x.bzl", "", false},
		{"pkg/a.bzl", "//pkg:../../../x.bzl", "", false},
		{"pkg/a.bzl", "@//../etc:x.bzl", "", false},
		{"pkg/a.bzl", "@@//..:x.bzl", "", false},
		{"a.bzl", ":../../x.bzl", "", false},
		{"pkg/a.bzl", "//:/etc/x.bzl", "", false},
		{"pkg/a.bzl", "///etc/x.bzl", "", false},
		{"pkg/a.bzl", "///etc:x.bzl", "", false},
		{"pkg/a.bzl", `//:..\..\x.bzl`, "", false},
		{"pkg/a.bzl", `//..\..:x.bzl`, "", false},
		{"../outside/a.bzl", ":x.bzl", "", false},
		{"/abs/a.bzl", ":x.bzl", "", false},
		{"pkg/a.bzl", "//pkg:.", "", false},
		// A Windows drive path is absolute there.
		{"p/a.bzl", "//:C:/x.bzl", "", false},
		{"a.bzl", "//:C:x.bzl", "", false},
		{"C:/p/a.bzl", ":x.bzl", "", false},
		{"pkg/a.bzl", "//.:x.bzl", "", false},
		// A caller path is cleaned before it is used.
		{"./pkg/a.bzl", ":x.bzl", "pkg/x.bzl", true},
		// External — bails.
		{"anywhere.bzl", "@external//pkg:foo.bzl", "", false},
		{"anywhere.bzl", "@@external//pkg:foo.bzl", "", false},
		// Unrecognized.
		{"anywhere.bzl", "just-a-string", "", false},
	}
	for _, tc := range cases {
		got, ok := syntaxutil.ResolveLoadedFile(tc.caller, tc.load)
		if got != tc.want || ok != tc.ok {
			t.Errorf("ResolveLoadedFile(%q, %q) = (%q, %v), want (%q, %v)",
				tc.caller, tc.load, got, ok, tc.want, tc.ok)
		}
	}
}

// ── IsTestOrExamplePath ───────────────────────────────────────────────

func TestIsTestOrExamplePath(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		// Curated test/example segments — anywhere in the path.
		{"test/foo.bzl", true},
		{"tests/foo.bzl", true},
		{"pkg/tests/foo.bzl", true},
		{"examples/foo.bzl", true},
		{"vendor/foo.bzl", true},
		{"third_party/foo.bzl", true},
		{"testdata/foo.bzl", true},
		// Backslash separators, on every platform.
		{`pkg\test\x.bzl`, true},
		{`pkg\sub\x.bzl`, false},
		{"e2e/foo.bzl", true},
		// NOT in the list — kept.
		{"tools/foo.bzl", false}, // tools/ is BFS-only, NOT macro filter
		{"internal/foo.bzl", false},
		{"private/foo.bzl", false},
		{"pkg/sub/foo.bzl", false},
		// Edge: substring match must NOT trigger (segment match only).
		{"notatest/foo.bzl", false},
		{"testing/foo.bzl", false},
	}
	for _, tc := range cases {
		if got := syntaxutil.IsTestOrExamplePath(tc.path); got != tc.want {
			t.Errorf("IsTestOrExamplePath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

// ── ProvenanceFrom ────────────────────────────────────────────────────

func TestProvenanceFrom(t *testing.T) {
	f := parse(t, "X = 1\n")
	stmt := f.Stmts[0]
	file, startCol, startRow, _, endRow := syntaxutil.ProvenanceFrom("path/file.bzl", stmt)

	if file != "path/file.bzl" {
		t.Errorf("file = %q", file)
	}
	if startRow != 1 || startCol != 1 {
		t.Errorf("start = (row=%d, col=%d), want (1, 1)", startRow, startCol)
	}
	// End row should also be 1 for the single-line assignment.
	if endRow != 1 {
		t.Errorf("endRow = %d, want 1", endRow)
	}
}
