# Pre-port edits of Go's bufio: Reader's unexported reset collides with
# Reset once lower-camel.
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        s = f.read_text()
        s = s.replace("func (b *Reader) reset(buf []byte, r io.Reader)", "func (b *Reader) resetBuf(buf []byte, r io.Reader)")
        s = re.sub(r'\b(b|r)\.reset\(', r'\1.resetBuf(', s)
        (out / f.name).write_text(s)
