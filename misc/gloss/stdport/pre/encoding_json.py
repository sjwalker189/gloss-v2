# Pre-port edits of Go's encoding/json: the anonymous struct that hides a
# reader's other methods is a named type, which Gloss can give the
# forwarding method of its embedded Reader.
import pathlib, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)

f = out / "v2_stream.go"
s = f.read_text()
old = "struct{ io.Reader }{r}"
if s.count(old) != 1:
    sys.exit(f"v2_stream.go: {s.count(old)} matches of {old!r}")
s = s.replace(old, "readerOnly{r}")
s += "\n// readerOnly hides the methods of a Reader other than Read.\ntype readerOnly struct{ io.Reader }\n"
f.write_text(s)
