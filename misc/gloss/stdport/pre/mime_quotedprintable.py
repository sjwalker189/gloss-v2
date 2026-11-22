# Pre-port edits of Go's mime/quotedprintable: Writer's unexported write
# collides with Write once lower-camel.
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        s = f.read_text()
        s = s.replace("func (w *Writer) write(", "func (w *Writer) writeRaw(")
        s = re.sub(r"\bw\.write\(", "w.writeRaw(", s)
        (out / f.name).write_text(s)
