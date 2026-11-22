# Post-port edits of the Gloss go/build: runtime.GOROOT, deprecated and
# left out of the Gloss runtime, comes from gloss/sys.
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])
n = 0
for f in d.glob("*.gl"):
    s = f.read_text()
    s2, k = re.subn(r"\bruntime\.goroot\(\)", "sys.runtimeGOROOT()", s)
    if k:
        n += k
        if '"gloss/sys"' not in s2:
            s2 = s2.replace("import (\n", 'import (\n\t"gloss/sys"\n', 1)
        f.write_text(s2)
if n == 0:
    sys.exit("go/build: no runtime.goroot()")
