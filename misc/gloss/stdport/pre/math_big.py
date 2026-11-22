# Pre-port edits of Go's math/big: the pure Go arithmetic (as with the
# math_big_pure_go tag) instead of the assembly's declarations.
import pathlib, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if f.name.endswith("_test.go") or f.name in ("arith_decl.go", "calibrate_graph.go"):
        continue
    shutil.copy(f, out / f.name)
f = out / "arith_decl_pure.go"
s = f.read_text()
s = s.replace("//go:build math_big_pure_go\n\n", "")
f.write_text(s)
