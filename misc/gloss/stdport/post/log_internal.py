# Post-port edits of the Gloss log/internal: program counters are sys.PC
# (Gloss has no uintptr).
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "internal.gl"
s = f.read_text()
assert s.count("pc uintptr") == 1
s = s.replace("pc uintptr", "pc sys.PC")
s = s.replace("package internal\n", 'package internal\n\nimport "gloss/sys"\n', 1)
f.write_text(s)
