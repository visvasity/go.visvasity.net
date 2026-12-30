// Copyright (c) 2026 Visvasity LLC

package main

import (
	"path"
	"slices"
	"strings"
)

// importPrefix is the import path prefix that this site serves.
const importPrefix = "go.visvasity.net"

// pagePaths returns the paths below importPrefix that need a page, sorted,
// with "" for the site root.
//
// files lists the files of the monorepo tree, and modules lists the module
// path that each go.mod file in it declares. A page is needed for every
// package directory, for every module path (which differs from its directory
// for a major version suffix such as kv/v2) and for every directory above
// them, because the go command and the module proxy also look up prefixes of
// an import path.
func pagePaths(files []string, modules []string) []string {
	seen := map[string]bool{"": true}
	add := func(p string) {
		for ; p != "." && p != "" && !seen[p]; p = path.Dir(p) {
			seen[p] = true
		}
	}
	for _, f := range files {
		if strings.HasSuffix(f, ".go") && isPackageFile(f) {
			add(path.Dir(f))
		}
	}
	for _, m := range modules {
		if rest, ok := strings.CutPrefix(m, importPrefix+"/"); ok {
			add(rest)
		}
	}
	paths := make([]string, 0, len(seen))
	for p := range seen {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	return paths
}

// isPackageFile reports whether the go command would consider file f part of
// a package, which it does not for files under directories named testdata or
// vendor, or starting with a dot or an underscore.
func isPackageFile(f string) bool {
	dirs := strings.Split(path.Dir(f), "/")
	for _, d := range dirs {
		if d == "testdata" || d == "vendor" || strings.HasPrefix(d, ".") || strings.HasPrefix(d, "_") {
			return false
		}
	}
	return true
}
