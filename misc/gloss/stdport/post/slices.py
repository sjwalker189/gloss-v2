# Post-port edits of the Gloss slices package (see strings.py).
#
#	python3 slices.py GLOSSDIR
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])

def edit(name, old, new, count=1):
    f = d / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

# Pointer comparisons go to gloss/sys.
s = (d / "slices.gl").read_text()
i = s.index("// overlaps reports whether")
j = s.index("\n}\n", s.index("fn startIdx")) + 3
s = s[:i] + """// overlaps reports whether the memory ranges a[:len(a)] and b[:len(b)] overlap.
fn overlaps[E any](a, b []E) bool { return sys.overlaps(a, b) }

// startIdx returns the index in haystack where the needle starts.
// prerequisite: the needle must be aliased entirely inside the haystack.
fn startIdx[E any](haystack, needle []E) int { return sys.startIdx(haystack, needle) }
""" + s[j:]
s = s.replace('\t"unsafe"\n', '\t"gloss/sys"\n')
(d / "slices.gl").write_text(s)

# The pivot heuristics count swaps through a Ref.
for name in ["zsortanyfunc.gl", "zsortordered.gl"]:
    s = (d / name).read_text()
    s = s.replace("\tvar (\n\t\tswaps int\n", "\tswaps := Ref(0)\n\tvar (\n")
    s = s.replace("&swaps", "swaps").replace("switch swaps {", "switch swaps.get() {")
    s = s.replace("*swaps++", "swaps.set(swaps.get() + 1)")
    (d / name).write_text(s)

edit("slices.gl", "	return append(S(), s...)", "	return append(make(S, 0, len(s)), s...)")
edit("sort.gl", """	*r ^= *r << 13
	*r ^= *r >> 7
	*r ^= *r << 17
	return uint64(*r)""", """	x := r.get()
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.set(x)
	return uint64(x)""")

(d / "api.gl").write_text('''// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package slices

import "cmp"

// index returns the index of the first occurrence of v in s, or None if
// not present.
pub fn index[S ~[]E, E comparable](s S, v E) Option[int] {
	for i := range s {
		if v == s[i] {
			return Some(i)
		}
	}
	return None
}

// indexFunc returns the first index i satisfying f(s[i]), or None if none
// do.
pub fn indexFunc[S ~[]E, E any](s S, f fn(E) bool) Option[int] {
	for i := range s {
		if f(s[i]) {
			return Some(i)
		}
	}
	return None
}

// min returns the minimal value in x, or None if x is empty. For
// floating-point numbers, min propagates NaNs (any NaN value in x forces
// the output to be NaN).
pub fn min[S ~[]E, E cmp.Ordered](x S) Option[E] {
	if len(x) == 0 {
		return None
	}
	return Some(rawMin(x))
}

// minFunc returns the minimal value in x, using cmp to compare elements,
// or None if x is empty. If there is more than one minimal element
// according to the cmp function, minFunc returns the first one.
pub fn minFunc[S ~[]E, E any](x S, cmp fn(a, b E) int) Option[E] {
	if len(x) == 0 {
		return None
	}
	return Some(rawMinFunc(x, cmp))
}

// max returns the maximal value in x, or None if x is empty. For
// floating-point E, max propagates NaNs (any NaN value in x forces the
// output to be NaN).
pub fn max[S ~[]E, E cmp.Ordered](x S) Option[E] {
	if len(x) == 0 {
		return None
	}
	return Some(rawMax(x))
}

// maxFunc returns the maximal value in x, using cmp to compare elements,
// or None if x is empty. If there is more than one maximal element
// according to the cmp function, maxFunc returns the first one.
pub fn maxFunc[S ~[]E, E any](x S, cmp fn(a, b E) int) Option[E] {
	if len(x) == 0 {
		return None
	}
	return Some(rawMaxFunc(x, cmp))
}
''')
