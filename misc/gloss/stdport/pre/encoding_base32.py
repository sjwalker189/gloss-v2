# Pre-port edits of Go's encoding/base32: the unexported decode method
# collides with Decode once lower-camel.
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        s = f.read_text()
        s = re.sub(r'\bdecode\(', 'decodeQuanta(', s)
        (out / f.name).write_text(s)
