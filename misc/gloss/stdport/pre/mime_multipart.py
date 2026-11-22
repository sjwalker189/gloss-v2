# Pre-port edits of Go's mime/multipart: the local type writerOnly (which
# hides a file's ReadFrom) moves to package level, where Gloss can give it
# the forwarding method of its embedded Writer.
import pathlib, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)

f = out / "formdata.go"
s = f.read_text()
old = "\t\t\ttype writerOnly struct{ io.Writer }\n"
assert s.count(old) == 1
s = s.replace(old, "")
s += "\n// writerOnly hides the ReadFrom method of a Writer.\ntype writerOnly struct{ io.Writer }\n"
f.write_text(s)
