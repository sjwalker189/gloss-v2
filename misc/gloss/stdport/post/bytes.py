# Post-port edits of the Gloss bytes package (see strings.py).
#
#	python3 bytes.py GLOSSDIR
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])

for f in d.glob("*.gl"):
    s = f.read_text()
    s = s.replace("bytealg.maxLen", "sys.maxLen()")
    s = re.sub(r"\bbytealg\.", "sys.", s)
    s = s.replace('"internal/bytealg"', '"gloss/sys"')
    s = s.replace('\t_ "unsafe" // for linkname\n', '')
    s = re.sub(r"utf8\.runeLen\((\w+)\)", r"utf8.runeLen(\1).unwrap(1)", s)
    # The splitters return Lists.
    s = re.sub(r"^(pub fn \w+\(.*\)) \[\]\[\]byte \{", r"\1 List[[]byte] {", s, flags=re.M)
    f.write_text(s)

(d / "api.gl").write_text('''// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package bytes

import "gloss/sys"

// The functions that wrap one search call the layer below directly, which
// keeps them within the inlining budget.

// found is Some(i) for an index i >= 0, and None for -1.
fn found(i int) Option[int] {
	if i < 0 {
		return None
	}
	return Some(i)
}

// index returns the index of the first instance of sep in s, or None if
// sep is not present in s.
pub fn index(s, sep []byte) Option[int] { return found(rawIndex(s, sep)) }

// indexByte returns the index of the first instance of c in b, or None if
// c is not present in b.
pub fn indexByte(b []byte, c byte) Option[int] { return found(sys.indexByte(b, c)) }

// indexRune interprets s as a sequence of UTF-8-encoded code points. It
// returns the byte index of the first occurrence in s of the given rune,
// or None if rune is not present in s. If r is utf8.runeError, it returns
// the first instance of any invalid UTF-8 byte sequence.
pub fn indexRune(s []byte, r rune) Option[int] { return found(rawIndexRune(s, r)) }

// indexAny interprets s as a sequence of UTF-8-encoded Unicode code
// points. It returns the byte index of the first occurrence in s of any
// of the Unicode code points in chars, or None if chars is empty or if
// there is no code point in common.
pub fn indexAny(s []byte, chars string) Option[int] { return found(rawIndexAny(s, chars)) }

// indexFunc interprets s as a sequence of UTF-8-encoded code points. It
// returns the byte index in s of the first Unicode code point satisfying
// f(c), or None if none do.
pub fn indexFunc(s []byte, f fn(rune) bool) Option[int] { return found(rawIndexFunc(s, f)) }

// lastIndex returns the index of the last instance of sep in s, or None
// if sep is not present in s.
pub fn lastIndex(s, sep []byte) Option[int] { return found(rawLastIndex(s, sep)) }

// lastIndexByte returns the index of the last instance of c in s, or None
// if c is not present in s.
pub fn lastIndexByte(s []byte, c byte) Option[int] { return found(sys.lastIndexByte(s, c)) }

// lastIndexAny interprets s as a sequence of UTF-8-encoded Unicode code
// points. It returns the byte index of the last occurrence in s of any of
// the Unicode code points in chars, or None if chars is empty or if there
// is no code point in common.
pub fn lastIndexAny(s []byte, chars string) Option[int] { return found(rawLastIndexAny(s, chars)) }

// lastIndexFunc interprets s as a sequence of UTF-8-encoded code points.
// It returns the byte index in s of the last Unicode code point
// satisfying f(c), or None if none do.
pub fn lastIndexFunc(s []byte, f fn(rune) bool) Option[int] { return found(rawLastIndexFunc(s, f)) }

// cut slices s around the first instance of sep, returning the text
// before and after sep, or None if sep does not appear in s. cut returns
// slices of the original slice s, not copies.
pub fn cut(s, sep []byte) Option[([]byte, []byte)] {
	if i := rawIndex(s, sep); i >= 0 {
		return Some((s[:i], s[i+len(sep):]))
	}
	return None
}

// cutLast slices s around the last instance of sep, returning the text
// before and after sep, or None if sep does not appear in s. cutLast
// returns slices of the original slice s, not copies.
pub fn cutLast(s, sep []byte) Option[([]byte, []byte)] {
	if before, after, ok := rawCutLast(s, sep); ok {
		return Some((before, after))
	}
	return None
}

// cutPrefix returns s without the provided leading prefix byte slice, or
// None if s doesn't start with prefix. If prefix is empty, it returns
// Some(s). cutPrefix returns slices of the original slice s, not copies.
pub fn cutPrefix(s, prefix []byte) Option[[]byte] {
	if after, ok := rawCutPrefix(s, prefix); ok {
		return Some(after)
	}
	return None
}

// cutSuffix returns s without the provided ending suffix byte slice, or
// None if s doesn't end with suffix. If suffix is empty, it returns
// Some(s). cutSuffix returns slices of the original slice s, not copies.
pub fn cutSuffix(s, suffix []byte) Option[[]byte] {
	if before, ok := rawCutSuffix(s, suffix); ok {
		return Some(before)
	}
	return None
}
''')
