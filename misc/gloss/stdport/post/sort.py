# Post-port edits of the Gloss sort package (see strings.py).
import pathlib, sys

d = pathlib.Path(sys.argv[1])

def edit(name, old, new, count=1):
    f = d / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

edit("sort.gl", """	*r ^= *r << 13
	*r ^= *r >> 7
	*r ^= *r << 17
	return uint64(*r)""", """	x := r.get()
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.set(x)
	return uint64(x)""")

# Reverse: a named field instead of an embedded Interface.
edit("sort.gl", """type reverse_ struct {
	// This embedded Interface permits Reverse to use the methods of
	// another Interface implementation.
	Interface
}

// Less returns the opposite of the embedded implementation's Less method.
fn (r reverse_) Less(i, j int) bool {
	return r.Interface.Less(j, i)
}

// Reverse returns the reverse order for data.
pub fn reverse(data Interface) Interface {
	return Ref(reverse_(data))
}""", """// A ReverseOrder is the reverse order of data.
type ReverseOrder struct {
	data Interface
}

pub fn (r ReverseOrder) len() int { return r.data.len() }

// less returns the opposite of data's less method.
pub fn (r ReverseOrder) less(i, j int) bool { return r.data.less(j, i) }

pub fn (r ReverseOrder) swap(i, j int) { r.data.swap(i, j) }

// reverse returns the reverse order for data.
pub fn reverse(data Interface) Interface {
	return ReverseOrder(data)
}""")

for name in ["zsortfunc.gl", "zsortinterface.gl"]:
    s = (d / name).read_text()
    s = s.replace("\tvar (\n\t\tswaps int\n", "\tswaps := Ref(0)\n\tvar (\n")
    s = s.replace("&swaps", "swaps").replace("switch swaps {", "switch swaps.get() {")
    s = s.replace("*swaps++", "swaps.set(swaps.get() + 1)")
    (d / name).write_text(s)

# Slice, SliceStable and SliceIsSorted reflect through gloss/sys.
s = (d / "slice.gl").read_text()
s = s.replace('"internal/reflectlite"', '"gloss/sys"')
s = s.replace("rv := reflectlite.valueOf(x)\n", "").replace("reflectlite.swapper(x)", "sys.swapper(x)")
s = s.replace("rv.len()", "sys.sliceLen(x)")
(d / "slice.gl").write_text(s)
