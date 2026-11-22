# Post-port edits of the Gloss math/rand/v2: Gloss has no uintptr.
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "rand.gl"
s = f.read_text()
assert s.count(" | ~uintptr") == 1
s = s.replace(" | ~uintptr", "")
f.write_text(s)
