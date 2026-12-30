// Copyright (c) 2026 Visvasity LLC

package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/visvasity/cli"
)

// Generate writes the static pages of the site.
type Generate struct {
	monorepo string
	ref      string
	out      string
	repo     string
	branch   string
}

func (c *Generate) Purpose() string {
	return "Writes the static pages of the go.visvasity.net site"
}

func (c *Generate) Description() string {
	return `
PURPOSE

Write the static pages that serve the go.visvasity.net import paths.

DESCRIPTION

Every module in the monorepo has an import path under go.visvasity.net. The go
command finds the repository for such a path by requesting
https://go.visvasity.net/PATH?go-get=1 and reading the go-import tag of the
page. Every page names the root of the monorepo, so that the go command finds
each module in the directory that matches the rest of its import path.

A static host can only answer paths that have a page, so the command writes an
index.html for every package directory in the monorepo, for every module path,
and for every directory above them. It reads the committed tree of a revision
(-ref), not the working tree, so that the site matches what is published.

The command replaces the index.html files it wrote before and removes those
whose path is no longer in the monorepo. It leaves every other file in the
output directory alone, such as the CNAME and .nojekyll files that GitHub
Pages needs.

Run the command again whenever a package directory is added to or removed
from the monorepo.

EXAMPLES

go run . generate -monorepo ~/code/visvasity/monorepo
go run . generate -monorepo ~/code/visvasity/monorepo -ref import -out /tmp/site`
}

func (c *Generate) Command() (string, *flag.FlagSet, cli.CmdFunc) {
	fset := new(flag.FlagSet)
	fset.StringVar(&c.monorepo, "monorepo", "", "Directory of a monorepo checkout. Required.")
	fset.StringVar(&c.ref, "ref", "master", "Git revision of the monorepo to read.")
	fset.StringVar(&c.out, "out", "docs", "Directory to write the pages into. It is created when missing. GitHub Pages serves the docs directory of a branch.")
	fset.StringVar(&c.repo, "repo", "https://github.com/visvasity/monorepo", "URL of the published monorepo. The go-import tag names it.")
	fset.StringVar(&c.branch, "branch", "master", "Branch of the published monorepo. The go-source tag links to its files.")
	return "generate", fset, cli.CmdFunc(c.Run)
}

func (c *Generate) Run(ctx context.Context, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("generate takes no arguments: %w", cli.ErrUsage)
	}
	if c.monorepo == "" {
		return fmt.Errorf("-monorepo is required: %w", cli.ErrUsage)
	}

	files, err := treeFiles(ctx, c.monorepo, c.ref)
	if err != nil {
		return err
	}
	modules, err := modulePaths(ctx, c.monorepo, c.ref, files)
	if err != nil {
		return err
	}
	paths := pagePaths(files, modules)

	want := make(map[string]bool, len(paths))
	for _, p := range paths {
		file := filepath.Join(c.out, filepath.FromSlash(p), "index.html")
		want[file] = true
		var page bytes.Buffer
		if err := writePage(&page, p, c.repo, c.branch); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file, page.Bytes(), 0o644); err != nil {
			return err
		}
	}
	removed, err := removeStalePages(c.out, want)
	if err != nil {
		return err
	}
	slog.Info("wrote the site", "dir", c.out, "pages", len(paths), "removed", removed, "ref", c.ref)
	return nil
}

// removeStalePages removes the index.html files under dir that are not in
// want, and the directories that this leaves empty. It returns the number of
// files removed.
func removeStalePages(dir string, want map[string]bool) (int, error) {
	var stale, dirs []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			dirs = append(dirs, p)
		} else if d.Name() == "index.html" && !want[p] {
			stale = append(stale, p)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	for _, p := range stale {
		if err := os.Remove(p); err != nil {
			return 0, err
		}
	}
	// Deeper directories come later in the walk, so removing them in reverse
	// order empties a parent before it is tried.
	for i := len(dirs) - 1; i > 0; i-- {
		entries, err := os.ReadDir(dirs[i])
		if err != nil {
			return 0, err
		}
		if len(entries) == 0 {
			if err := os.Remove(dirs[i]); err != nil {
				return 0, err
			}
		}
	}
	return len(stale), nil
}
