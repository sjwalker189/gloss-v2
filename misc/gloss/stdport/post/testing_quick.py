# Post-port edits of the Gloss testing/quick: Gloss has no complex
# numbers; gloss/sys sets the complex values Go's types hold.
import pathlib, re, sys

f = pathlib.Path(sys.argv[1]) / "quick.gl"
s = f.read_text()
n = 0
def repl(m):
    global n
    n += 1
    return "sys.setComplex(v, %s, %s)" % (m.group(1), m.group(2))
s = re.sub(r"v\.setComplex\(complex\((float64\(randFloat32\(rand\)\)|randFloat64\(rand\)), (float64\(randFloat32\(rand\)\)|randFloat64\(rand\))\)\)", repl, s)
if n != 2:
    sys.exit(f"quick.gl: {n} complex values")
if '"gloss/sys"' not in s:
    s = s.replace("import (\n", 'import (\n\t"gloss/sys"\n', 1)
f.write_text(s)
