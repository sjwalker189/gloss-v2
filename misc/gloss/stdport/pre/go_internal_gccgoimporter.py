# Pre-port edits of Go's go/internal/gccgoimporter: the sentinel of an
# anonymous struct type is of a named one, which Gloss can give the
# forwarding methods of its embedded types.Type.
import pathlib, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)

f = out / "parser.go"
s = f.read_text()
old = "var reserved = new(struct{ types.Type })\n"
if s.count(old) != 1:
    sys.exit("parser.go: reserved not found")
s = s.replace(old, "var reserved = new(reservedType)\n\n// reservedType marks a reserved type map entry.\ntype reservedType struct{ types.Type }\n")
f.write_text(s)
