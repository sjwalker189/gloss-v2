# Pre-port edits of Go's go/types (in Go, so Go's compiler and tests check
# them): Gloss has no complex numbers, so keyVal keys complex constants by
# their parts; clone takes a *T rather than a type parameter P *T (Gloss
# can't dereference a type parameter).
import pathlib, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)

def edit(name, old, new, count=1):
    f = out / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

edit("expr.go", "\t\t\treturn complex(r, i)\n", "\t\t\treturn [2]float64{r, i}\n")
edit("predicates.go", "func clone[P *T, T any](p P) P {", "func clone[T any](p *T) *T {")
