# Pre-port edits of Go's maps package (see strings.py).
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)
s = (out / "maps.go").read_text()
s = re.sub(r'(?<![.\w])Clone\b', 'Duplicate', s)
(out / "maps.go").write_text(s)
