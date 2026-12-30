// Copyright (c) 2026 Visvasity LLC

// Command go.visvasity.net generates the static site that serves the
// go.visvasity.net import paths of the modules in the Visvasity monorepo.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/visvasity/cli"
)

func main() {
	if err := cli.Run(context.Background(), []cli.Command{new(Generate)}, os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "go.visvasity.net: %v\n", err)
		if errors.Is(err, cli.ErrUsage) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
