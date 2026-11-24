// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gloss

import "testing"

func TestFileNames(t *testing.T) {
	tests := []struct {
		name                string
		gloss, source, test bool
		trimmed             string
	}{
		{"main.gl", true, true, false, "main"},
		{"main.go", false, true, false, "main"},
		{"x_test.gl", true, true, true, "x_test"},
		{"x_test.go", false, true, true, "x_test"},
		{"x.c", false, false, false, "x.c"},
		{"gl", false, false, false, "gl"},
		{"x.glx", false, false, false, "x.glx"},
		{"dir.gl/x.s", false, false, false, "dir.gl/x.s"},
	}
	for _, tt := range tests {
		if got := IsGlossFile(tt.name); got != tt.gloss {
			t.Errorf("IsGlossFile(%q) = %v, want %v", tt.name, got, tt.gloss)
		}
		if got := IsSourceFile(tt.name); got != tt.source {
			t.Errorf("IsSourceFile(%q) = %v, want %v", tt.name, got, tt.source)
		}
		if got := IsTestFile(tt.name); got != tt.test {
			t.Errorf("IsTestFile(%q) = %v, want %v", tt.name, got, tt.test)
		}
		if got := TrimSourceExt(tt.name); got != tt.trimmed {
			t.Errorf("TrimSourceExt(%q) = %q, want %q", tt.name, got, tt.trimmed)
		}
	}
}

func TestIsSourceExt(t *testing.T) {
	for ext, want := range map[string]bool{".go": true, ".gl": true, ".c": false, "": false, "gl": false} {
		if got := IsSourceExt(ext); got != want {
			t.Errorf("IsSourceExt(%q) = %v, want %v", ext, got, want)
		}
	}
}

func TestGoImportHeader(t *testing.T) {
	tests := []struct{ in, want string }{
		{`package p; import "fmt"`, `package p; import "fmt"`},
		{`import "fmt" as format`, `import format "fmt"   `},
		{"import (\n\t\"strings\" as { toUpper,\n\trepeat }\n\t\"os\" // c\n)", "import (\n\t_ \"strings\"            \n         \n\t\"os\" // c\n)"},
		{`import "a" // "b" as c`, `import "a" // "b" as c`},
		{"import \"a\" as _", "import _ \"a\"   "},
		{`import "strings" as *`, `import . "strings"   `},
	}
	for _, tt := range tests {
		if got := string(GoImportHeader([]byte(tt.in))); got != tt.want {
			t.Errorf("GoImportHeader(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestPackageName(t *testing.T) {
	for _, tc := range []struct {
		path    string
		hasMain bool
		want    string
	}{
		{"_/home/ada/app/syntax", false, "syntax"},
		{"_/home/ada/app", true, "main"},
		{"/home/ada/my-lexer", false, "my_lexer"},
		{"gloss/std/time", false, "time"},
		{"2d", false, "_2d"},
	} {
		if got := PackageName(tc.path, tc.hasMain); got != tc.want {
			t.Errorf("PackageName(%q, %v) = %q, want %q", tc.path, tc.hasMain, got, tc.want)
		}
	}
}

func TestPackageClause(t *testing.T) {
	for _, tc := range []struct {
		src             string
		clause, hasMain bool
	}{
		{"package main\n\nfn main() {}\n", true, true},
		{"// A comment.\n/* another */\npackage syntax\n", true, false},
		{"import \"fmt\"\n\nfn main() {\n}\n", false, true},
		{"pub fn lexer() {}\n\nfn mainly() {}\n", false, false},
		{"packages := 1\n", false, false},
	} {
		if got := HasPackageClause([]byte(tc.src)); got != tc.clause {
			t.Errorf("HasPackageClause(%q) = %v, want %v", tc.src, got, tc.clause)
		}
		if got := DeclaresMain([]byte(tc.src)); got != tc.hasMain {
			t.Errorf("DeclaresMain(%q) = %v, want %v", tc.src, got, tc.hasMain)
		}
	}
}
