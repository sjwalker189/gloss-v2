// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package lspcmd implements the "gloss lsp" command.
package lspcmd

import (
	"context"
	"os"
	"os/exec"

	"cmd/go/internal/base"
)

var CmdLsp = &base.Command{
	UsageLine: "go lsp",
	Short:     "run the Gloss language server",
	Long: `
Lsp runs the Gloss language server, which speaks the Language Server
Protocol over standard input and output. It reports the errors of Gloss
packages and provides hover information, definitions, completion,
document symbols and formatting for Gloss (.gl) files.
	`,
	Run: runLsp,
}

func init() {
	base.AddChdirFlag(&CmdLsp.Flag)
}

func runLsp(ctx context.Context, cmd *base.Command, args []string) {
	c := exec.Command(base.Tool("glosstool"), append([]string{"lsp"}, args...)...)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		base.Fatalf("go lsp: %v", err)
	}
}
