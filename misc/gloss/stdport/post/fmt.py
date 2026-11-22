# Post-port edits of the Gloss fmt: complex numbers through gloss/sys.
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])
f = d / "print.gl"
s = f.read_text()
old = """fn complexParts(v reflect.Value) (float64, float64) {
	c := v.complex()
	return real(c), imag(c)
}"""
if old not in s:
    sys.exit("print.gl: complexParts not found")
s = s.replace(old, "fn complexParts(v reflect.Value) (float64, float64) { return sys.complexParts(v) }")
s = s.replace("import (\n", "import (\n\t\"gloss/sys\"\n", 1)
f.write_text(s)
