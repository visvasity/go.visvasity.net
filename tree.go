// Copyright (c) 2026 Visvasity LLC

package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"path"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"
)

// treeFiles returns the paths of all files in revision ref of the Git
// repository in dir.
func treeFiles(ctx context.Context, dir, ref string) ([]string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "ls-tree", "-r", "-z", "--name-only", ref).Output()
	if err != nil {
		return nil, fmt.Errorf("could not list the files of %s in %s: %w", ref, dir, gitError(err))
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

// modulePaths returns the module path that each go.mod file among files
// declares in revision ref of the Git repository in dir.
func modulePaths(ctx context.Context, dir, ref string, files []string) ([]string, error) {
	var gomods []string
	var stdin bytes.Buffer
	for _, f := range files {
		if path.Base(f) == "go.mod" {
			gomods = append(gomods, f)
			fmt.Fprintf(&stdin, "%s:%s\n", ref, f)
		}
	}
	if len(gomods) == 0 {
		return nil, nil
	}

	// One cat-file process reads every go.mod file, each one as a header
	// line "<object> blob <size>" followed by its contents and a newline.
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "cat-file", "--batch")
	cmd.Stdin = &stdin
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("could not read the go.mod files of %s in %s: %w", ref, dir, gitError(err))
	}
	r := bufio.NewReader(bytes.NewReader(out))
	var paths []string
	for _, f := range gomods {
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("could not read %s: %w", f, err)
		}
		fields := strings.Fields(header)
		if len(fields) != 3 || fields[1] != "blob" {
			return nil, fmt.Errorf("could not read %s: unexpected git cat-file output %q", f, header)
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil {
			return nil, fmt.Errorf("could not read %s: unexpected git cat-file output %q", f, header)
		}
		data := make([]byte, size+1)
		if _, err := io.ReadFull(r, data); err != nil {
			return nil, fmt.Errorf("could not read %s: %w", f, err)
		}
		p := modfile.ModulePath(data[:size])
		if p == "" {
			return nil, fmt.Errorf("%s declares no module path", f)
		}
		paths = append(paths, p)
	}
	return paths, nil
}

// gitError adds the standard error output of a failed git command to err.
func gitError(err error) error {
	if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) > 0 {
		return fmt.Errorf("%w: %s", err, bytes.TrimSpace(ee.Stderr))
	}
	return err
}
