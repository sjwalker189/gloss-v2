// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckImmutable checks that the language server reports the errors of
// checks that read the types of expressions, which it gets in Info.Types
// rather than in the syntax as the compiler does.
func TestCheckImmutable(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/x\n\ngo 1.27\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	src := `package main

struct Foo {
	msg string

	fn set(msg string) {
		self.msg = msg
	}
}

fn reset(f Foo) {
	f.msg = ""
}

fn main() {
	Foo().set("x")
	reset(Foo())
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.gl"), []byte(src), 0o666); err != nil {
		t.Fatal(err)
	}
	s := &server{docs: map[string]string{}}
	ps := s.checkPackage(dir)
	var got []string
	for _, d := range ps.diags {
		got = append(got, d.msg)
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{
		"cannot assign to self.msg: receiver self is immutable",
		"cannot assign to f.msg: parameter f is immutable",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("diagnostics lack %q; got:\n%s", want, all)
		}
	}
}

// TestCheckGenerator checks that the language server, which checks
// without lowering, handles a generator ending in an infinite loop.
func TestCheckGenerator(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/x\n\ngo 1.27\n"), 0o666)
	src := "package main\n\nfn naturals() Seq<int> {\n\tn := 0\n\tfor {\n\t\tyield n\n\t\tn++\n\t}\n}\n\nfn main() { _ = naturals() }\n"
	os.WriteFile(filepath.Join(dir, "main.gl"), []byte(src), 0o666)
	s := &server{docs: map[string]string{}}
	ps := s.checkPackage(dir)
	for _, d := range ps.diags {
		t.Errorf("unexpected diagnostic: %s", d.msg)
	}
}

// TestPortV1 checks that glosstool port writes Gloss v1, which builds:
// keyword declarations, methods in braces, generics in <>.
func TestPortV1(t *testing.T) {
	bin := filepath.Join(goroot(), "bin", "gloss")
	if _, err := os.Stat(bin); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "go.mod"), []byte("module p\n\ngo 1.27\n"), 0o666)
	os.WriteFile(filepath.Join(src, "lib.go"), []byte(`package lib

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func Keys[K comparable, V any](m map[K]V) []K {
	var ks []K
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}
`), 0o666)
	out := t.TempDir()
	if s := runPort([]string{"-o", out, src}); s != 0 {
		t.Fatalf("port failed: %d", s)
	}
	b, _ := os.ReadFile(filepath.Join(out, "lib.gl"))
	for _, want := range []string{"pub struct Stack<T any> {", "pub mut fn push(v T)", "keys<K comparable, V any>(m map<K, V>)"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("ported source lacks %q:\n%s", want, b)
		}
	}
	os.WriteFile(filepath.Join(out, "gloss.mod"), []byte("module p\n\ngo 1.27\n"), 0o666)
	cmd := exec.Command(bin, "build", ".")
	cmd.Dir = out
	cmd.Env = append(os.Environ(), "GOROOT="+goroot())
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("ported package doesn't build: %v\n%s\n%s", err, msg, b)
	}
}
