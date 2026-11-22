# Pre-port edits of Go's container/list: rename the unexported methods
# whose names collide (remove/Remove) or are keywords (move).
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        s = f.read_text()
        s = re.sub(r'\bremove\(', 'removeElem(', s)
        s = re.sub(r'\bmove\(', 'moveElem(', s)
        (out / f.name).write_text(s)
