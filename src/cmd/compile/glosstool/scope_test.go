// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"

	"cmd/compile/internal/base"
	"cmd/compile/internal/types2"
)

// TestImportedScopes looks up every name of the prelude and of common
// standard packages, as completion after pkg. does, which reads objects
// from export data that compiling a program never asks for.
func TestImportedScopes(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	base.Flag.LowerH = 1
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/scopes\n\ngo 1.27\n"), 0o666)
	paths := []string{preludePath, "fmt", "strings", "strconv", "math", "errors", "io", "os", "sort", "sync", "time", "bytes", "unicode", "slices", "maps", "iter", "bufio", "context", "regexp", "encoding/json", "net/http", "path/filepath", "reflect"}
	for i, p := range paths {
		paths[i] = glossStdPath(p)
	}
	resolveExports(dir, paths)
	imp := &exportImporter{dir: dir, packages: make(map[string]*types2.Package), gloss: true}
	for _, p := range paths {
		pkg, err := imp.Import(p)
		if err != nil {
			t.Errorf("import %s: %v", p, err)
			continue
		}
		for _, name := range pkg.Scope().Names() {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("%s.%s: panic: %v\n%s", p, name, r, debug.Stack())
					}
				}()
				pkg.Scope().Lookup(name)
			}()
		}
	}
}
