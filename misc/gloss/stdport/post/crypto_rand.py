# Post-port edits of the Gloss crypto/rand: Go's fatal is the runtime's,
# reached by linkname; a panic stands in.
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "rand.gl"
s = f.read_text()
old = "fn fatal(string)\n"
if s.count(old) != 1:
    sys.exit("rand.gl: no fatal stub")
f.write_text(s.replace(old, "fn fatal(msg string) { panic(msg) }\n"))
