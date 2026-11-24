// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"strings"

	"cmd/compile/internal/types2"
)

// A builtinDoc is the hover text of a predeclared name: its signature,
// written in Gloss, and what it does.
type builtinDoc struct {
	sig, doc string
}

// builtinDocs documents the predeclared functions and types.
var builtinDocs = map[string]builtinDoc{
	"append":  {"fn append<S ~[]E, E any>(s S, elems ...E) S", "Appends elems to the end of the slice s and returns the result, which shares s's array if it has room. `append(xs, ...ys)` appends a slice."},
	"cap":     {"fn cap(v Type) int", "The capacity of v: the length of a slice's array, an array's length, or a channel's buffer size."},
	"clear":   {"fn clear<T ~[]Type | ~map<K, V>>(t T)", "Deletes every entry of a map, or sets every element of a slice to its zero value."},
	"close":   {"fn close(c chan<T>)", "Closes a channel. In Gloss code, use `ch.close()` on a `sync.Channel`."},
	"complex": {"fn complex(r, i f64) complex128", "Makes a complex number from its real and imaginary parts."},
	"copy":    {"fn copy(dst, src []Type) int", "Copies elements from src to dst, as many as the shorter holds, and returns how many."},
	"delete":  {"fn delete(m map<K, V>, key K)", "Deletes the entry for key from the map m; does nothing if there is none."},
	"imag":    {"fn imag(c complex128) f64", "The imaginary part of c."},
	"len":     {"fn len(v Type) int", "The length of v: the bytes of a string, the elements of a slice, array or List, the entries of a map, or the values buffered in a channel."},
	"make":    {"fn make(t Type, size ...int) Type", "Makes a slice, map or channel of type t. `make([]T, n)` and `make([]T, n, cap)` make a slice of n zero values; `make(map<K, V>)` and `make(map<K, V>, n)` an empty map, with room for n entries. In Gloss a literal is usually simpler: `[]`, `{}`, `List<T>()`."},
	"max":     {"fn max<T cmp.Ordered>(x T, y ...T) T", "The largest of its arguments."},
	"min":     {"fn min<T cmp.Ordered>(x T, y ...T) T", "The smallest of its arguments."},
	"new":     {"fn new(T Type) *T", "Allocates a zero value of type T and returns a pointer to it. `&T()` does the same."},
	"panic":   {"fn panic(v any)", "Stops the normal running of the current goroutine: deferred functions run, and the program crashes unless a deferred call recovers. Prefer `Result` and `?` for errors a caller can handle."},
	"print":   {"fn print(args ...Type)", "Writes its arguments to standard error, for debugging the runtime. Use `fmt.print`, `echo` or `inspect` instead."},
	"println": {"fn println(args ...Type)", "Writes its arguments, separated by spaces, and a newline to standard error, for debugging the runtime. Use `fmt.println`, `echo` or `inspect` instead."},
	"real":    {"fn real(c complex128) f64", "The real part of c."},
	"recover": {"fn recover() any", "In a deferred function, stops a panic and returns the value passed to panic; otherwise returns nil."},
	"inspect": {"fn inspect(v any) string", "A representation of v in Gloss syntax, for debugging: strings quoted, `[a, b]`, `{k: v}`, `T(f: v)`, `Some(x)`, `(a, b)`."},
	"clone":   {"clone x", "A deep copy of x: slices, maps, pointers, structs, enums and tuples are copied; strings are shared, and channels and functions copied as references."},
	"matches": {"fn matches<T any>(a, b T) bool", "Reports whether a and b are deeply equal: by their contents, through slices, maps, pointers, structs, enums and tuples. A nil and an empty slice or map are equal."},
	"echo":    {"echo x", "Prints the source position and x, formatted by `inspect`, to standard error, and is x: `echo f(x)` can wrap any expression while debugging."},
	"todo":    {"todo \"message\"", "Marks unfinished code: it compiles anywhere a value or statement is expected, and panics with the message if it runs."},

	"void":       {"type void = struct{}", "The unit type, whose only value is `void()`. A function that can fail without a value returns `Result<void, E>`, and `Ok()` is `Ok(void())`."},
	"any":        {"type any = interface{}", "The interface every type implements."},
	"comparable": {"type comparable interface{ comparable }", "The constraint of the types whose values can be compared with == and !=, as map keys must be."},
	"error":      {"type error interface { fn error() string }", "The interface of errors: a value with an `error()` method describing what went wrong. Gloss functions that can fail return `Result<T, error>`."},
	"bool":       {"type bool", "The truth values `true` and `false`."},
	"string":     {"type string", "An immutable sequence of bytes, usually UTF-8 text. `s[i]` is a byte; `for r := range s` gives runes."},
	"int":        {"type int", "A signed integer, 64 bits on 64-bit platforms."},
	"uint":       {"type uint", "An unsigned integer, the size of int."},
	"byte":       {"type byte = u8", "An 8-bit unsigned integer; the elements of strings and []byte."},
	"rune":       {"type rune = i32", "A Unicode code point; a string's bytes are u8, its code points runes. (Gloss has no char.)"},
	"f64":        {"type f64", "A 64-bit IEEE 754 floating-point number."},
	"f32":        {"type f32", "A 32-bit IEEE 754 floating-point number."},
	"i8":         {"type i8", "A signed 8-bit integer."},
	"i16":        {"type i16", "A signed 16-bit integer."},
	"i32":        {"type i32", "A signed 32-bit integer."},
	"i64":        {"type i64", "A signed 64-bit integer."},
	"u8":         {"type u8", "An unsigned 8-bit integer."},
	"u16":        {"type u16", "An unsigned 16-bit integer."},
	"u32":        {"type u32", "An unsigned 32-bit integer."},
	"u64":        {"type u64", "An unsigned 64-bit integer."},
	"uintptr":    {"type uintptr", "An unsigned integer large enough to hold a pointer's bits."},
	"complex64":  {"type complex64", "A complex number with f32 parts."},
	"complex128": {"type complex128", "A complex number with f64 parts."},
	"true":       {"const true bool", "The true boolean value."},
	"false":      {"const false bool", "The false boolean value."},
	"nil":        {"nil", "The zero value of pointers, slices, maps, channels, functions and interfaces in Go code. Gloss pointers are never nil: an absent value is `None`."},
	"iota":       {"const iota int", "In a const declaration, the index of the current constant: 0, 1, 2, ..."},
}

// predeclaredDoc returns the hover text of the predeclared object obj, or
// "" if obj isn't predeclared.
func predeclaredDoc(obj types2.Object) string {
	if obj == nil || obj.Pkg() != nil {
		return ""
	}
	d, ok := builtinDocs[obj.Name()]
	if !ok {
		return ""
	}
	return "```gloss\n" + d.sig + "\n```\n" + d.doc
}

// docComment returns the doc comment of the declaration of obj: the
// comment lines right above it in its source file, without the //.
func docComment(obj types2.Object) string {
	if obj == nil || !obj.Pos().IsKnown() {
		return ""
	}
	file := obj.Pos().Base().Filename()
	if rest, ok := strings.CutPrefix(file, "$GOROOT"); ok {
		file = goroot() + rest
	}
	if !filepath.IsAbs(file) {
		return ""
	}
	src, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(src), "\n")
	l := int(obj.Pos().Line()) - 1
	if l <= 0 || l > len(lines) {
		return ""
	}
	// A method in a type's braces, or a variant, can have its comment
	// on the lines above it too.
	var doc []string
	for i := l - 1; i >= 0; i-- {
		t := strings.TrimSpace(lines[i])
		c, ok := strings.CutPrefix(t, "//")
		if !ok {
			break
		}
		doc = append(doc, strings.TrimPrefix(c, " "))
	}
	for i, j := 0, len(doc)-1; i < j; i, j = i+1, j-1 {
		doc[i], doc[j] = doc[j], doc[i]
	}
	return strings.Join(doc, "\n")
}
