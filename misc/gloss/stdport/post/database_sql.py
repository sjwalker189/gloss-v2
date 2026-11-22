# Post-port edits of the Gloss database/sql: strconv's NumError says why
# with unwrap() (Go's Err field).
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "convert.gl"
s = f.read_text()
if s.count("return ne.err\n") != 1:
    sys.exit("convert.gl: ne.err not found")
s = s.replace("return ne.err\n", "return ne.unwrap()\n")
f.write_text(s)
