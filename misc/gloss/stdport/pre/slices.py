# Pre-port edits of Go's slices package (see strings.py).
#
#	python3 slices.py GODIR OUTDIR
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)

def rename(word, new):
    for f in out.glob("*.go"):
        s = f.read_text()
        f.write_text(re.sub(r'(?<![.\w])%s\b' % word, new, s))

rename("Clone", "Duplicate")
# Functions whose Gloss versions return Options (api.gl).
for name in ["IndexFunc", "Index", "MinFunc", "MaxFunc", "Min", "Max"]:
    rename(name, "raw" + name)
