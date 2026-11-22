# Pre-port edits of Go's net/url: URL's unexported joinPath collides with
# JoinPath once lower-camel.
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        s = f.read_text()
        s = s.replace("func (u *URL) joinPath(", "func (u *URL) joinPathElems(")
        s = re.sub(r"\b(u|url)\.joinPath\(", r"\1.joinPathElems(", s)
        (out / f.name).write_text(s)
