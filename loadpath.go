package syntaxutil

import (
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

// ResolveLoadedFile normalizes a label-style load() module path
// against the calling file's location, returning the module-relative
// file path of the target. Returns ok=false for external loads (which
// can't be resolved without the external repo on disk) or for
// unrecognized syntaxes.
//
// A true result never leaves the module. ok is false when the package or
// target of the label is absolute, has a "..", "." or empty element, or
// contains a backslash or a colon. A caller path is cleaned first and,
// for a relative label, its directory is checked the same way.
//
// Forms handled (caller is "pkg/sub/defs.bzl"):
//
//	":foo.bzl"          -> "pkg/sub/foo.bzl"
//	":sub/foo.bzl"      -> "pkg/sub/sub/foo.bzl"
//	"//pkg:foo.bzl"     -> "pkg/foo.bzl"
//	"//pkg/sub:foo.bzl" -> "pkg/sub/foo.bzl"
//	"//:foo.bzl"        -> "foo.bzl"
//	"//foo.bzl"         -> "foo.bzl"
//	"@//pkg:foo.bzl"    -> "pkg/foo.bzl"
//	"@@//pkg:foo.bzl"   -> "pkg/foo.bzl"
//	"@external//..."    -> bail
//	"@@external//..."   -> bail
func ResolveLoadedFile(callerRelPath, loadPath string) (string, bool) {
	// "@//pkg:..." and the canonical "@@//pkg:..." name this module; treat
	// both as local.
	if strings.HasPrefix(loadPath, "@//") || strings.HasPrefix(loadPath, "@@//") {
		loadPath = strings.TrimLeft(loadPath, "@")
	}
	if strings.HasPrefix(loadPath, "@") {
		return "", false // external repository
	}

	var pkg, file string
	switch {
	case strings.HasPrefix(loadPath, "//"):
		rest := loadPath[2:]
		if before, after, ok := strings.Cut(rest, ":"); ok {
			pkg = before
			file = after
		} else {
			file = rest
		}
	case strings.HasPrefix(loadPath, ":"):
		callerDir := path.Dir(filepath.ToSlash(callerRelPath))
		if callerDir == "." {
			callerDir = ""
		}
		pkg = callerDir
		file = loadPath[1:]
	default:
		return "", false
	}

	if !isModulePath(file) || (pkg != "" && !isModulePath(pkg)) {
		return "", false
	}
	if pkg == "" {
		return file, true
	}
	return path.Join(pkg, file), true
}

// isModulePath reports whether p names something strictly below a directory.
// A backslash and a colon are refused because Windows reads them as a
// separator and a drive letter.
func isModulePath(p string) bool {
	return p != "." && fs.ValidPath(p) && !strings.ContainsAny(p, `\:`)
}
