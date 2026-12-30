// Copyright (c) 2026 Visvasity LLC

package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestPagePaths(t *testing.T) {
	files := []string{
		".gitignore",
		"kv/go.mod",
		"kv/kv.go",
		"kv/internal/foo/foo.go",
		"kv/testdata/fixture/main.go",
		"kv/.hidden/x.go",
		"kv/_skip/x.go",
		"kv/vendor/a/a.go",
		"visvas/svcs/mirror-svc/main.go",
		"visvas/docs/README.md",
	}
	modules := []string{"go.visvasity.net/kv/v2", "github.com/other/module"}
	got := pagePaths(files, modules)
	want := []string{"", "kv", "kv/internal", "kv/internal/foo", "kv/v2", "visvas", "visvas/svcs", "visvas/svcs/mirror-svc"}
	if !slices.Equal(got, want) {
		t.Errorf("pagePaths() = %q, want %q", got, want)
	}
}

func TestWritePage(t *testing.T) {
	var b bytes.Buffer
	if err := writePage(&b, "kv/internal/foo", "https://github.com/visvasity/monorepo", "master"); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	for _, s := range []string{
		`<meta name="go-import" content="go.visvasity.net git https://github.com/visvasity/monorepo">`,
		`https://github.com/visvasity/monorepo/blob/master{/dir}/{file}#L{line}`,
		`url=https://pkg.go.dev/go.visvasity.net/kv/internal/foo`,
	} {
		if !strings.Contains(page, s) {
			t.Errorf("page does not contain %q:\n%s", s, page)
		}
	}
}
