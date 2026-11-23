// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cfg

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsGloss(t *testing.T) {
	for arg0, want := range map[string]bool{
		"/usr/local/gloss/bin/gloss": true,
		"gloss.exe":                  true,
		"gloss-wrapper.sh":           true,
		"/usr/local/go/bin/go":       false,
		"go.exe":                     false,
		"/tmp/go-build/cmd.test":     false,
	} {
		if got := isGloss(filepath.FromSlash(arg0)); got != want {
			t.Errorf("isGloss(%q) = %v, want %v", arg0, got, want)
		}
	}
}

func TestModFileIn(t *testing.T) {
	saved := Gloss
	defer func() { Gloss = saved }()
	dir := t.TempDir()

	Gloss = true
	if got := ModFileIn(dir); filepath.Base(got) != "gloss.mod" {
		t.Errorf("gloss, no module file: %s, want gloss.mod", got)
	}
	if HasModFile(dir) {
		t.Errorf("gloss: HasModFile with no module file")
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module m\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if got := ModFileIn(dir); filepath.Base(got) != "go.mod" {
		t.Errorf("gloss, go.mod only: %s, want go.mod", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module m\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if got := ModFileIn(dir); filepath.Base(got) != "gloss.mod" {
		t.Errorf("gloss, both: %s, want gloss.mod", got)
	}

	Gloss = false
	if got := ModFileIn(dir); filepath.Base(got) != "go.mod" {
		t.Errorf("go: %s, want go.mod", got)
	}
	os.Remove(filepath.Join(dir, "go.mod"))
	if HasModFile(dir) {
		t.Errorf("go: gloss.mod made a module root")
	}
}
