// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bufio"
	"io"
	"log"
	"os"
	"regexp"
	"strings"
	"sync"

	"cmd/go/internal/base"
	"cmd/go/internal/cfg"
)

// glossNames makes the command speak as gloss when it runs as gloss: its
// usage lines and description, and, through glossStderr, its messages.
func glossNames() {
	base.Go.UsageLine = "gloss"
	base.Go.Long = `Gloss is a tool for managing Gloss source code.`
	var rename func(c *base.Command)
	rename = func(c *base.Command) {
		if rest, ok := strings.CutPrefix(c.UsageLine, "go "); ok {
			c.UsageLine = "gloss " + rest
		}
		for _, sub := range c.Commands {
			rename(sub)
		}
	}
	for _, c := range base.Go.Commands {
		rename(c)
	}
	glossStderr()
}

var (
	glossDone  chan struct{}
	glossPipe  *os.File
	glossFlush = func() {}
)

// glossStderr makes os.Stderr a filter that rewrites the command's
// messages with glossText. The command's own output goes through it; the
// programs it runs for the user (gloss run, gloss tool) write to the real
// standard error (base.OrigStderr). base.Exit and a return from main flush
// it.
func glossStderr() {
	r, w, err := os.Pipe()
	if err != nil {
		return
	}
	orig := os.Stderr
	base.OrigStderr = orig
	os.Stderr = w
	log.SetOutput(w)
	done := make(chan struct{})
	go func() {
		defer close(done)
		br := bufio.NewReader(r)
		for {
			line, err := br.ReadString('\n')
			if line != "" {
				io.WriteString(orig, glossText(line))
			}
			if err != nil {
				return
			}
		}
	}()
	var once sync.Once
	glossFlush = func() {
		once.Do(func() {
			w.Close()
			<-done
			os.Stderr = orig
		})
	}
	base.AtExit(glossFlush)
}

// goCommand matches a go command suggested in a message: go mod tidy,
// 'go help gopath', ...
var goCommand = regexp.MustCompile(`(^|[\s'"(])go (bug|build|clean|doc|env|fix|fmt|generate|get|help|install|list|mod|run|telemetry|test|tool|version|vet|work)\b`)

// glossText rewrites one line of the command's output for gloss.
// localPkg matches the import path of a local directory's package.
var localPkg = regexp.MustCompile(`_/[^\s:"']+`)

func glossText(line string) string {
	if rest, ok := strings.CutPrefix(line, "go: "); ok {
		line = "gloss: " + rest
	}
	line = goCommand.ReplaceAllString(line, "${1}gloss $2")
	if strings.Contains(line, "_/") {
		// A local directory's package, _/abs/dir: as ./dir.
		line = localPkg.ReplaceAllStringFunc(line, base.GlossPath)
	}
	if cfg.UsingGlossMod() {
		line = strings.ReplaceAll(line, "go.mod", "gloss.mod")
		line = strings.ReplaceAll(line, "go.sum", "gloss.sum")
	}
	return line
}
