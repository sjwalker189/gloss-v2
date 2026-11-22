# Post-port edits of the Gloss encoding/gob: the complex number helpers
# are gloss/sys's (see pre/encoding_gob.py).
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])
(d / "complex.gl").unlink()
for f in d.glob("*.gl"):
    s = f.read_text()
    o = s
    s = re.sub(r"\b(complexParts|setComplex|complex128Ptr|complexSamples)\(", r"sys.\1(", s)
    if s != o:
        if '"gloss/sys"' not in s:
            s = s.replace("import (\n", 'import (\n\t"gloss/sys"\n', 1)
        f.write_text(s)
