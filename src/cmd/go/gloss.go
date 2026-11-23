// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"io"
	"log"
	"os"
	"strings"

	"cmd/go/internal/base"
)

// glossNames makes the command speak as gloss when it runs as gloss: its
// usage lines, its description, and the "go: " that starts its messages.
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
	log.SetOutput(glossWriter{os.Stderr})
}

// glossWriter rewrites the "go: " that starts a message to "gloss: ".
type glossWriter struct{ w io.Writer }

func (g glossWriter) Write(p []byte) (int, error) {
	if rest, ok := bytes.CutPrefix(p, []byte("go: ")); ok {
		if _, err := g.w.Write(append([]byte("gloss: "), rest...)); err != nil {
			return 0, err
		}
		return len(p), nil
	}
	return g.w.Write(p)
}
