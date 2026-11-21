// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package gloss holds facts about Gloss source files that are shared by
// go/build, cmd/go and cmd/compile.
//
// Gloss source files use the ".gl" extension. They are compiled with Gloss
// semantics, while ".go" files keep exact Go semantics. Everywhere the
// toolchain discovers or classifies Go source files, it also accepts Gloss
// source files.
package gloss

// Ext is the file extension of Gloss source files.
const Ext = ".gl"

// IsGlossFile reports whether name is a Gloss source file.
func IsGlossFile(name string) bool {
	return hasSuffix(name, Ext)
}

// IsSourceExt reports whether ext (including the leading dot) is the
// extension of a Go or Gloss source file.
func IsSourceExt(ext string) bool {
	return ext == ".go" || ext == Ext
}

// IsSourceFile reports whether name is a Go or Gloss source file.
func IsSourceFile(name string) bool {
	return hasSuffix(name, ".go") || hasSuffix(name, Ext)
}

// IsTestFile reports whether name is a Go or Gloss test file
// (one ending in "_test.go" or "_test.gl").
func IsTestFile(name string) bool {
	return hasSuffix(name, "_test.go") || hasSuffix(name, "_test"+Ext)
}

// TrimSourceExt removes a trailing ".go" or ".gl" extension from name.
func TrimSourceExt(name string) string {
	if hasSuffix(name, ".go") {
		return name[:len(name)-len(".go")]
	}
	if hasSuffix(name, Ext) {
		return name[:len(name)-len(Ext)]
	}
	return name
}

// hasSuffix is strings.HasSuffix. This package has no dependencies so that
// low-level packages and the compiler bootstrap can import it.
func hasSuffix(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}
