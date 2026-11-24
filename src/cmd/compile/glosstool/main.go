// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Glosstool provides the Gloss formatter and language server. It is run
// by the gloss command:
//
//	gloss fmt [-l] [-w] files...   (go tool glosstool fmt ...)
//	gloss lsp                      (go tool glosstool lsp)
//
// It lives in cmd/compile so that it can use the compiler's Gloss parser
// and type checker.
package main

import (
	"bytes"
	"cmd/compile/internal/base"
	"cmd/compile/internal/types2"
	"flag"
	"fmt"
	"os"

	"cmd/compile/internal/syntax"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: glosstool fmt [-l] [-w] [files...]\n       glosstool fix [-tour] [-w] [files...]\n       glosstool port [-tests] [-o dir] godir\n       glosstool typeof [-w] [files...]\n       glosstool lsp\n")
	os.Exit(2)
}

func main() {
	types2.GlossSyntax = true // hover, completion and errors write map[K, V]
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "fmt":
		os.Exit(runFmt(os.Args[2:]))
	case "fix":
		os.Exit(runFix(os.Args[2:]))
	case "port":
		os.Exit(runPort(os.Args[2:]))
	case "idiom":
		os.Exit(runIdiom(os.Args[2:]))
	case "typeof":
		os.Exit(runTypeof(os.Args[2:]))
	case "v1":
		os.Exit(runV1(os.Args[2:]))
	case "lsp":
		// Standard output carries the protocol: whatever the compiler's
		// packages print goes to standard error instead, and their fatal
		// errors panic, which a request survives, rather than exit.
		protocol := os.Stdout
		os.Stdout = os.Stderr
		base.Flag.LowerH = 1
		if err := runLSP(os.Stdin, protocol); err != nil {
			fmt.Fprintln(os.Stderr, "glosstool lsp:", err)
			os.Exit(1)
		}
	default:
		usage()
	}
}

// runFmt formats the named Gloss files (or standard input).
func runFmt(args []string) int {
	fs := flag.NewFlagSet("fmt", flag.ExitOnError)
	list := fs.Bool("l", false, "list files whose formatting differs")
	write := fs.Bool("w", false, "write the result to the files")
	fs.Parse(args)

	if fs.NArg() == 0 {
		src, err := readAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		out, err := syntax.FormatGloss(src)
		if err != nil {
			fmt.Fprintln(os.Stderr, "<standard input>:", err)
			return 1
		}
		os.Stdout.Write(out)
		return 0
	}

	status := 0
	for _, file := range fs.Args() {
		src, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			status = 1
			continue
		}
		out, err := syntax.FormatGloss(src)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", file, err)
			status = 1
			continue
		}
		changed := !bytes.Equal(src, out)
		if *list && changed {
			fmt.Println(file)
		}
		if *write {
			if changed {
				if err := os.WriteFile(file, out, 0o666); err != nil {
					fmt.Fprintln(os.Stderr, err)
					status = 1
				}
			}
		} else if !*list {
			os.Stdout.Write(out)
		}
	}
	return status
}

func readAll(f *os.File) ([]byte, error) {
	var b bytes.Buffer
	_, err := b.ReadFrom(f)
	return b.Bytes(), err
}
