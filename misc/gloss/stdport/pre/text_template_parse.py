# Pre-port edits of Go's text/template/parse: Gloss has no complex
# numbers, so a complex constant's NumberNode holds its real and imaginary
# parts (Real, Imag) instead of a Complex128 (in Go, so Go's compiler and
# tests check the result).
import pathlib, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)

def edit(name, old, new, count=1):
    f = out / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

edit("node.go", "	Complex128 complex128 // The complex value.\n", "	Real, Imag float64    // The complex value's parts.\n")
edit("node.go", """		// fmt.Sscan can parse the pair, so let it do the work.
		if _, err := fmt.Sscan(text, &n.Complex128); err != nil {
			return nil, err
		}
		n.IsComplex = true
""", """		// re+imi or re-imi: the sign that isn't an exponent's.
		k := strings.LastIndexAny(text, "+-")
		for k > 0 && strings.ContainsRune("eEpP", rune(text[k-1])) {
			k = strings.LastIndexAny(text[:k], "+-")
		}
		if k <= 0 || text[len(text)-1] != 'i' {
			return nil, fmt.Errorf("illegal number syntax: %q", text)
		}
		re, err := strconv.ParseFloat(text[:k], 64)
		if err != nil {
			return nil, err
		}
		im, err := strconv.ParseFloat(text[k:len(text)-1], 64)
		if err != nil {
			return nil, err
		}
		n.IsComplex = true
		n.Real, n.Imag = re, im
""")
edit("node.go", "			n.Complex128 = complex(0, f)\n", "			n.Real, n.Imag = 0, f\n")
edit("node.go", "	n.IsFloat = imag(n.Complex128) == 0\n", "	n.IsFloat = n.Imag == 0\n")
edit("node.go", "		n.Float64 = real(n.Complex128)\n", "		n.Float64 = n.Real\n")

# defer t.recover(&err) sets a named result through a pointer: the
# deferred function recovers and assigns err itself.
edit("parse.go", """func (t *Tree) recover(errp *error) {
	e := recover()
	if e != nil {
		if _, ok := e.(runtime.Error); ok {
			panic(e)
		}
		if t != nil {
			t.stopParse()
		}
		*errp = e.(error)
	}
}""", """func (t *Tree) recovered(e any) error {
	if _, ok := e.(runtime.Error); ok {
		panic(e)
	}
	if t != nil {
		t.stopParse()
	}
	return e.(error)
}""")
edit("parse.go", "	defer t.recover(&err)\n", """	defer func() {
		if e := recover(); e != nil {
			err = t.recovered(e)
		}
	}()
""")
