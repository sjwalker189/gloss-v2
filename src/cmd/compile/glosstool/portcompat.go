// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// The Go APIs whose Gloss versions differ. glosstool port translates a
// call of one into a call of a helper with Go's signature, built on the
// Gloss API, which it writes into compat.gl; or into the Gloss name.

import (
	"fmt"
	"sort"
	"strings"
)

type compatEntry struct {
	sys    string // the gloss/sys name of Go's value, if Gloss has none
	rename string // the Gloss name, if only the name changed
	helper string // the helper's name, if the signature changed
	text   string // the helper's declaration (%s is the helper's name)
}

// indexHelper is the helper for a function that returns Option[int]
// where Go returns an index or -1.
func indexHelper(pkg, gloss, params, args string) compatEntry {
	return compatEntry{helper: pkg + strings.ToUpper(gloss[:1]) + gloss[1:],
		text: "fn %s(" + params + ") int { return " + pkg + "." + gloss + "(" + args + ").unwrap(-1) }"}
}

var compatTable = map[string]compatEntry{}

func init() {
	for _, pkg := range []string{"strings", "bytes"} {
		seq := "string"
		if pkg == "bytes" {
			seq = "[]byte"
		}
		sub := seq
		chars := "string"
		for name, sig := range map[string][2]string{
			"Index":         {"s, sep " + sub, "s, sep"},
			"LastIndex":     {"s, sep " + sub, "s, sep"},
			"IndexByte":     {"s " + seq + ", c byte", "s, c"},
			"LastIndexByte": {"s " + seq + ", c byte", "s, c"},
			"IndexRune":     {"s " + seq + ", r rune", "s, r"},
			"IndexAny":      {"s " + seq + ", chars " + chars, "s, chars"},
			"LastIndexAny":  {"s " + seq + ", chars " + chars, "s, chars"},
			"IndexFunc":     {"s " + seq + ", f fn(rune) bool", "s, f"},
			"LastIndexFunc": {"s " + seq + ", f fn(rune) bool", "s, f"},
		} {
			compatTable[pkg+"."+name] = indexHelper(pkg, lowerCamel(name), sig[0], sig[1])
		}
		compatTable[pkg+".Cut"] = compatEntry{helper: pkg + "Cut", text: "fn %s(s, sep " + seq + ") (" + seq + ", " + seq + ", bool) {\n\tif Some((before, after)) := " + pkg + ".cut(s, sep) {\n\t\treturn before, after, true\n\t}\n\treturn s, " + zeroOf(seq) + ", false\n}"}
		compatTable[pkg+".CutLast"] = compatEntry{helper: pkg + "CutLast", text: "fn %s(s, sep " + seq + ") (" + seq + ", " + seq + ", bool) {\n\tif Some((before, after)) := " + pkg + ".cutLast(s, sep) {\n\t\treturn before, after, true\n\t}\n\treturn s, " + zeroOf(seq) + ", false\n}"}
		compatTable[pkg+".CutPrefix"] = compatEntry{helper: pkg + "CutPrefix", text: "fn %s(s, prefix " + seq + ") (" + seq + ", bool) {\n\tif Some(after) := " + pkg + ".cutPrefix(s, prefix) {\n\t\treturn after, true\n\t}\n\treturn s, false\n}"}
		compatTable[pkg+".CutSuffix"] = compatEntry{helper: pkg + "CutSuffix", text: "fn %s(s, suffix " + seq + ") (" + seq + ", bool) {\n\tif Some(before) := " + pkg + ".cutSuffix(s, suffix) {\n\t\treturn before, true\n\t}\n\treturn s, false\n}"}
		compatTable[pkg+".Clone"] = compatEntry{rename: "duplicate"}
		compatTable[pkg+".Map"] = compatEntry{rename: "mapRunes"}
	}
	compatTable["slices.Clone"] = compatEntry{rename: "duplicate"}
	compatTable["maps.Clone"] = compatEntry{rename: "duplicate"}
	compatTable["slices.Index"] = compatEntry{helper: "slicesIndex", text: "fn %s[S ~[]E, E comparable](s S, v E) int { return slices.index(s, v).unwrap(-1) }"}
	compatTable["slices.IndexFunc"] = compatEntry{helper: "slicesIndexFunc", text: "fn %s[S ~[]E, E any](s S, f fn(E) bool) int { return slices.indexFunc(s, f).unwrap(-1) }"}
	for _, m := range []string{"Max", "Min"} {
		compatTable["slices."+m] = compatEntry{helper: "slices" + m, text: "fn %s[S ~[]E, E cmp.Ordered](x S) E {\n\tif Some(v) := slices." + strings.ToLower(m) + "(x) {\n\t\treturn v\n\t}\n\tpanic(\"slices." + m + ": empty list\")\n}"}
		compatTable["slices."+m+"Func"] = compatEntry{helper: "slices" + m + "Func", text: "fn %s[S ~[]E, E any](x S, cmp fn(a, b E) int) E {\n\tif Some(v) := slices." + strings.ToLower(m) + "Func(x, cmp) {\n\t\treturn v\n\t}\n\tpanic(\"slices." + m + "Func: empty list\")\n}"}
	}
	compatTable["unicode/utf8.RuneLen"] = compatEntry{helper: "utf8RuneLen", text: "fn %s(r rune) int { return utf8.runeLen(r).unwrap(-1) }"}
	compatTable["unicode/utf16.RuneLen"] = compatEntry{helper: "utf16RuneLen", text: "fn %s(r rune) int { return utf16.runeLen(r).unwrap(-1) }"}
	for name, t := range map[string]string{"Atoi": "int", "ParseBool": "bool"} {
		params, args := "s string", "s"
		compatTable["strconv."+name] = compatEntry{helper: "strconv" + name, text: "fn %s(" + params + ") (" + t + ", error) {\n\tv, err := strconv." + lowerCamel(name) + "(" + args + ").get()\n\tif err != nil {\n\t\treturn v, err\n\t}\n\treturn v, nil\n}"}
	}
	for name, sig := range map[string][3]string{
		"ParseInt":   {"s string, base int, bitSize int", "s, base, bitSize", "int64"},
		"ParseUint":  {"s string, base int, bitSize int", "s, base, bitSize", "uint64"},
		"ParseFloat": {"s string, bitSize int", "s, bitSize", "float64"},
	} {
		compatTable["strconv."+name] = compatEntry{helper: "strconv" + name, text: "fn %s(" + sig[0] + ") (" + sig[2] + ", error) {\n\tv, err := strconv." + lowerCamel(name) + "(" + sig[1] + ").get()\n\tif err != nil {\n\t\treturn v, err\n\t}\n\treturn v, nil\n}"}
	}
	compatTable["strconv.Unquote"] = compatEntry{helper: "strconvUnquote", text: "fn %s(s string) (string, error) {\n\tif Some(u) := strconv.unquote(s) {\n\t\treturn u, nil\n\t}\n\treturn \"\", errors.new(\"invalid syntax\")\n}"}
	compatTable["strconv.ErrRange"] = compatEntry{sys: "strconvErrRange"}
	compatTable["strconv.ErrSyntax"] = compatEntry{sys: "strconvErrSyntax"}
	compatTable["errors.AsType"] = compatEntry{helper: "errorsAsType", text: "fn %s<E error>(err error) (E, bool) {\n\tif Some(e) := errors.as<E>(err) {\n\t\treturn e, true\n\t}\n\tvar zero E\n\treturn zero, false\n}"}
	compatTable["errors.As"] = compatEntry{helper: "errorsAs", text: "fn %s<E error>(err error, target *E) bool {\n\tif Some(e) := errors.as<E>(err) {\n\t\t*target = e\n\t\treturn true\n\t}\n\treturn false\n}"}
	compatTable["errors.Unwrap"] = compatEntry{helper: "errorsUnwrap", text: "fn %s(err error) error {\n\tif Some(e) := errors.unwrap(err) {\n\t\treturn e\n\t}\n\treturn nil\n}"}
	compatTable["strconv.UnquoteChar"] = compatEntry{helper: "strconvUnquoteChar", text: "fn %s(s string, quote byte) (rune, bool, string, error) {\n\tif Some(r) := strconv.unquoteChar(s, quote) {\n\t\tvalue, multibyte, tail := r\n\t\treturn value, multibyte, tail, nil\n\t}\n\treturn 0, false, \"\", errors.new(\"invalid syntax\")\n}"}
	compatTable["strconv.QuotedPrefix"] = compatEntry{helper: "strconvQuotedPrefix", text: "fn %s(s string) (string, error) {\n\tif Some(q) := strconv.quotedPrefix(s) {\n\t\treturn q, nil\n\t}\n\treturn \"\", errors.new(\"invalid syntax\")\n}"}
	compatTable["container/heap.Init"] = compatEntry{rename: "heapify"}
}

func zeroOf(t string) string {
	if t == "string" {
		return `""`
	}
	return "nil"
}

// compatFile returns the source of compat.gl for the helpers used.
func compatFile(pkgName string, used map[string]compatEntry) string {
	if len(used) == 0 {
		return ""
	}
	var names []string
	for n := range used {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by glosstool port. Edit as needed.\n\n// The Go APIs used here whose Gloss versions differ, with Go's signatures.\n\npackage %s\n\nimport (\n", pkgName)
	imports := map[string]bool{}
	for _, n := range names {
		for _, imp := range []string{"strings", "bytes", "slices", "cmp", "unicode/utf8", "unicode/utf16", "strconv", "errors"} {
			short := imp[strings.LastIndex(imp, "/")+1:]
			if strings.Contains(used[n].text, short+".") {
				imports[imp] = true
			}
		}
	}
	var imps []string
	for imp := range imports {
		imps = append(imps, imp)
	}
	sort.Strings(imps)
	for _, imp := range imps {
		fmt.Fprintf(&b, "\t%q\n", imp)
	}
	b.WriteString(")\n\n")
	for _, n := range names {
		e := used[n]
		fmt.Fprintf(&b, "// %s is Go's %s.\n"+e.text+"\n\n", e.helper, n, e.helper)
	}
	return b.String()
}
