# Post-port edits of the Gloss strings package (after pre/strings.py and
# glosstool port): what Gloss expresses differently, and the API.
#
#	python3 strings.py GLOSSDIR
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])

def edit(name, old, new, count=1):
    f = d / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

# Go's internals through gloss/sys.
for f in d.glob("*.gl"):
    s = f.read_text()
    s = s.replace("bytealg.maxLen", "sys.maxLen()")
    s = re.sub(r"\bbytealg\.", "sys.", s)
    s = s.replace('"internal/bytealg"', '"gloss/sys"')
    s = s.replace("stringslite.clone(", "stringslite.duplicate(")
    f.write_text(s)
edit("builder.gl", "		b.addr = (Ref[Builder])(abi.noEscape(unsafe.Pointer(b)))", "		b.addr = sys.noEscape(b)")
edit("builder.gl", "	return unsafe.String(unsafe.SliceData(b.buf), len(b.buf))", "	return sys.bytesString(b.buf)")
edit("builder.gl", '\t"internal/abi"\n', "")
edit("builder.gl", '\t"unsafe"\n', "")

# utf8.runeLen returns an Option.
edit("strings.gl", "			width = utf8.runeLen(c)\n", "			width = utf8.runeLen(c).unwrap(1) // c is a valid rune\n")

# replace.gl: values and Refs instead of pointers.
edit("replace.gl", "		r := ByteReplacer([])\n", "		r := ByteReplacer()\n")
edit("replace.gl", "			r[o] = n\n		}\n		return &r\n	}", "			r[o] = n\n		}\n		return Ref(r)\n	}")
edit("replace.gl", "		r.replacements[o] = []byte(n)\n\n	}\n	return &r\n}", "		r.replacements[o] = []byte(n)\n\n	}\n	return Ref(r)\n}")
edit("replace.gl", "	root TrieNode\n", "	root Ref[TrieNode]\n")
edit("replace.gl", "	r := Ref(GenericReplacer())\n", "	r := Ref(GenericReplacer(root: Ref(TrieNode())))\n")
edit("replace.gl", "	node := &r.root\n", "	node := r.root\n")
edit("replace.gl", "!(ignoreRoot && node == &r.root)", "!(ignoreRoot && node == r.root)")
edit("replace.gl", "	*w = append(*w, p...)\n", "	w.set(append(w.get(), p...))\n")
edit("replace.gl", "	*w = append(*w, s...)\n", "	w.set(append(w.get(), s...))\n")
edit("replace.gl", "	buf := make(AppendSliceWriter, 0, len(s))\n	r.writeString(&buf, s)\n	return string(buf)",
     "	buf := Ref(make(AppendSliceWriter, 0, len(s)))\n	r.writeString(buf, s)\n	return string(buf.get())")
edit("replace.gl", "string([o])", "string([]byte([o]))")

# The splitters return Lists.
for f in d.glob("*.gl"):
    s = f.read_text()
    s = re.sub(r"^(pub fn \w+\(.*\)) \[\]string \{", r"\1 List[string] {", s, flags=re.M)
    f.write_text(s)

(d / "api.gl").write_text('''// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package strings

import (
	"gloss/sys"
	"internal/stringslite"
)

// The functions that wrap one search call the layer below directly, which
// keeps them within the inlining budget.

// found is Some(i) for an index i >= 0, and None for -1.
fn found(i int) Option[int] {
	if i < 0 {
		return None
	}
	return Some(i)
}

// index returns the index of the first instance of substr in s, or None
// if substr is not present in s.
pub fn index(s, substr string) Option[int] { return found(stringslite.index(s, substr)) }

// indexByte returns the index of the first instance of c in s, or None if
// c is not present in s.
pub fn indexByte(s string, c byte) Option[int] { return found(sys.indexByteString(s, c)) }

// indexRune returns the index of the first instance of the Unicode code
// point r, or None if rune is not present in s. If r is utf8.runeError,
// it returns the first instance of any invalid UTF-8 byte sequence.
pub fn indexRune(s string, r rune) Option[int] { return found(rawIndexRune(s, r)) }

// indexAny returns the index of the first instance of any Unicode code
// point from chars in s, or None if no Unicode code point from chars is
// present in s.
pub fn indexAny(s, chars string) Option[int] { return found(rawIndexAny(s, chars)) }

// indexFunc returns the index of the first Unicode code point satisfying
// f(c), or None if none do.
pub fn indexFunc(s string, f fn(rune) bool) Option[int] { return found(rawIndexFunc(s, f)) }

// lastIndex returns the index of the last instance of substr in s, or
// None if substr is not present in s.
pub fn lastIndex(s, substr string) Option[int] { return found(rawLastIndex(s, substr)) }

// lastIndexByte returns the index of the last instance of c in s, or None
// if c is not present in s.
pub fn lastIndexByte(s string, c byte) Option[int] { return found(sys.lastIndexByteString(s, c)) }

// lastIndexAny returns the index of the last instance of any Unicode code
// point from chars in s, or None if no Unicode code point from chars is
// present in s.
pub fn lastIndexAny(s, chars string) Option[int] { return found(rawLastIndexAny(s, chars)) }

// lastIndexFunc returns the index of the last Unicode code point
// satisfying f(c), or None if none do.
pub fn lastIndexFunc(s string, f fn(rune) bool) Option[int] { return found(rawLastIndexFunc(s, f)) }

// cut slices s around the first instance of sep, returning the text
// before and after sep, or None if sep does not appear in s.
pub fn cut(s, sep string) Option[(string, string)] {
	if i := stringslite.index(s, sep); i >= 0 {
		return Some((s[:i], s[i+len(sep):]))
	}
	return None
}

// cutLast slices s around the last instance of sep, returning the text
// before and after sep, or None if sep does not appear in s.
pub fn cutLast(s, sep string) Option[(string, string)] {
	if before, after, ok := rawCutLast(s, sep); ok {
		return Some((before, after))
	}
	return None
}

// cutPrefix returns s without the provided leading prefix string, or None
// if s doesn't start with prefix. If prefix is the empty string, it
// returns Some(s).
pub fn cutPrefix(s, prefix string) Option[string] {
	if after, ok := rawCutPrefix(s, prefix); ok {
		return Some(after)
	}
	return None
}

// cutSuffix returns s without the provided ending suffix string, or None
// if s doesn't end with suffix. If suffix is the empty string, it returns
// Some(s).
pub fn cutSuffix(s, suffix string) Option[string] {
	if before, ok := rawCutSuffix(s, suffix); ok {
		return Some(before)
	}
	return None
}
''')
