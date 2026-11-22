# Post-port edits of the Gloss text/template: Gloss has no complex
# numbers, so complex constants (parse.NumberNode's real and imag parts)
# become Go values through gloss/sys.
import pathlib, re, sys

f = pathlib.Path(sys.argv[1]) / "exec.gl"
s = f.read_text()

def edit(old, new, count=1):
    global s
    if s.count(old) != count:
        sys.exit(f"exec.gl: {s.count(old)} matches of {old[:60]!r}")
    s = s.replace(old, new)

edit("reflect.valueOf(constant.complex128)", "sys.complexValue(constant.real, constant.imag)")
edit("value.setComplex(n.complex128)", "sys.setComplex(value, n.real, n.imag)")
if '"gloss/sys"' not in s:
    s = s.replace("import (\n", 'import (\n\t"gloss/sys"\n', 1)
f.write_text(s)
