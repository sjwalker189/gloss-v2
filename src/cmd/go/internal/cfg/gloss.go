// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cfg

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"cmd/go/internal/fsys"
)

// Gloss reports whether the command runs as gloss rather than go (bin/gloss
// is a link to bin/go). As gloss it speaks of Gloss and a module's file is
// gloss.mod (with gloss.sum next to it); as go it is Go's command, which
// builds Go itself.
var Gloss = isGloss(os.Args[0])

func isGloss(arg0 string) bool {
	name := strings.TrimSuffix(filepath.Base(arg0), ".exe")
	return strings.HasPrefix(name, "gloss")
}

// isGlossRoot reports whether dir is a Gloss tree, with the prelude's
// source in src/gloss/core.
func isGlossRoot(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, "src", "gloss", "core"))
	return err == nil && fi.IsDir()
}

// ToolName is the command's own name: "gloss" or "go".
func ToolName() string {
	if Gloss {
		return "gloss"
	}
	return "go"
}

// ModFileNames returns the names of the files that make a directory a
// module root, preferred first. As gloss, gloss.mod is preferred and go.mod
// still works, so existing modules keep building.
func ModFileNames() []string {
	if Gloss {
		return []string{"gloss.mod", "go.mod"}
	}
	return []string{"go.mod"}
}

// ModFileIn returns the module file of dir: the first of ModFileNames that
// exists there (through the overlay), or else the preferred name, for a
// module file still to be created.
func ModFileIn(dir string) string {
	path := modFileIn(dir)
	if Gloss && filepath.Base(path) == "go.mod" {
		if fi, err := fsys.Stat(path); err == nil && !fi.IsDir() {
			usingGoMod.Store(true) // an existing go.mod module
		}
	}
	return path
}

func modFileIn(dir string) string {
	for _, name := range ModFileNames() {
		path := filepath.Join(dir, name)
		if fi, err := fsys.Stat(path); err == nil && !fi.IsDir() {
			return path
		}
	}
	return filepath.Join(dir, ModFileNames()[0])
}

var usingGoMod atomic.Bool

// UsingGlossMod reports whether, running as gloss, the command's messages
// should say gloss.mod and gloss.sum for go.mod and go.sum: unless it is
// working in a module that has a go.mod.
func UsingGlossMod() bool { return Gloss && !usingGoMod.Load() }

// HasModFile reports whether dir is a module root: it has a module file.
func HasModFile(dir string) bool {
	for _, name := range ModFileNames() {
		if fi, err := fsys.Stat(filepath.Join(dir, name)); err == nil && !fi.IsDir() {
			return true
		}
	}
	return false
}

// IsModFileName reports whether a file of this name is a module or
// checksum file (go.mod, go.sum, gloss.mod, gloss.sum).
func IsModFileName(name string) bool {
	switch name {
	case "go.mod", "go.sum", "gloss.mod", "gloss.sum":
		return true
	}
	return false
}
