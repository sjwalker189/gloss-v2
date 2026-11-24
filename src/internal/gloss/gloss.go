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

// GoImportHeader rewrites the Gloss import forms in b, the package clause
// and imports of a Gloss file, into Go's, so that go/parser can read the
// imports: "p" as name becomes name "p", "p" as * becomes . "p", and
// "p" as { a, b } becomes _ "p"
// (go/build only needs the paths). Every byte keeps its offset, and
// newlines stay where they are, so positions in errors don't change. The
// result shares no memory with b.
func GoImportHeader(b []byte) []byte {
	out := make([]byte, len(b))
	copy(out, b)
	for i := 0; i < len(b); {
		c := b[i]
		switch {
		case c == '/' && i+1 < len(b) && b[i+1] == '/':
			for i < len(b) && b[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(b) && b[i+1] == '*':
			i += 2
			for i+1 < len(b) && !(b[i] == '*' && b[i+1] == '/') {
				i++
			}
			i += 2
		case c == '"' || c == '`':
			start := i
			i++
			for i < len(b) && b[i] != c {
				if c == '"' && b[i] == '\\' {
					i++
				}
				i++
			}
			i++ // closing quote
			if i > len(b) {
				return out
			}
			end := i
			k := skipBlanks(b, end)
			if k == end || k+2 >= len(b) || b[k] != 'a' || b[k+1] != 's' || !(isBlank(b[k+2]) || b[k+2] == '{' || b[k+2] == '*') {
				continue
			}
			m := skipBlanks(b, k+2)
			var name []byte
			stop := m
			if m < len(b) && b[m] == '*' {
				stop = m + 1
				name = []byte{'.'}
			} else if m < len(b) && b[m] == '{' {
				for stop < len(b) && b[stop] != '}' {
					stop++
				}
				if stop < len(b) {
					stop++
				}
				name = []byte{'_'}
			} else {
				for stop < len(b) && isIdentByte(b[stop]) {
					stop++
				}
				name = b[m:stop]
			}
			if len(name) == 0 {
				continue
			}
			w := start
			w += copy(out[w:], name)
			out[w] = ' '
			w++
			w += copy(out[w:], b[start:end])
			for ; w < stop; w++ {
				if b[w] == '\n' {
					out[w] = '\n'
				} else {
					out[w] = ' '
				}
			}
			i = stop
		default:
			i++
		}
	}
	return out
}

func isBlank(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }

func skipBlanks(b []byte, i int) int {
	for i < len(b) && isBlank(b[i]) {
		i++
	}
	return i
}

func isIdentByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_' || c >= 0x80
}

// PackageName returns the name of a Gloss package whose files have no
// package clause: main if it declares fn main, and otherwise the last
// element of its import path or directory, made an identifier
// (my-lexer is my_lexer).
func PackageName(path string, hasMain bool) string {
	if hasMain {
		return "main"
	}
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			path = path[i+1:]
			break
		}
	}
	b := []byte(path)
	for i, c := range b {
		if !isIdentByte(c) {
			b[i] = '_'
		}
	}
	if len(b) == 0 || '0' <= b[0] && b[0] <= '9' {
		b = append([]byte{'_'}, b...)
	}
	return string(b)
}

// HasPackageClause reports whether the Gloss source src starts, after
// comments and blank space, with a package clause.
func HasPackageClause(src []byte) bool {
	i := skipComments(src, 0)
	const kw = "package"
	return len(src)-i > len(kw) && string(src[i:i+len(kw)]) == kw && isBlank(src[i+len(kw)])
}

// DeclaresMain reports whether the Gloss source src declares a top-level
// function main: a line starting fn main(.
func DeclaresMain(src []byte) bool {
	for i := 0; i < len(src); {
		if hasPrefixAt(src, i, "fn main(") || hasPrefixAt(src, i, "fn main (") {
			return true
		}
		for i < len(src) && src[i] != '\n' {
			i++
		}
		i++
	}
	return false
}

func hasPrefixAt(b []byte, i int, s string) bool {
	return len(b)-i >= len(s) && string(b[i:i+len(s)]) == s
}

// skipComments returns the index of the first byte at or after i that
// isn't blank or in a comment.
func skipComments(b []byte, i int) int {
	for i < len(b) {
		switch {
		case isBlank(b[i]):
			i++
		case hasPrefixAt(b, i, "//"):
			for i < len(b) && b[i] != '\n' {
				i++
			}
		case hasPrefixAt(b, i, "/*"):
			i += 2
			for i < len(b) && !hasPrefixAt(b, i, "*/") {
				i++
			}
			i += 2
		default:
			return i
		}
	}
	return i
}
