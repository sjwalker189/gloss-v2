# Pre-port edits of Go's container/heap: Init is heapify (init is special).
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        s = f.read_text()
        s = re.sub(r'(?<![.\w])Init\b', 'Heapify', s)
        (out / f.name).write_text(s)
