# Post-port edits of the Gloss log: program counters are sys.PC (Gloss has
# no uintptr), and sys finds their files and lines.
import pathlib, re, sys

f = pathlib.Path(sys.argv[1]) / "log.gl"
s = f.read_text()

def edit(old, new, count=1):
    global s
    if s.count(old) != count:
        sys.exit(f"log.gl: {s.count(old)} matches of {old[:60]!r}")
    s = s.replace(old, new)

edit("pc uintptr", "pc sys.PC", 2)
edit("""			fs := runtime.callersFrames([pc])
			f, _ := fs.next()
			file = f.file
			if file == "" {
				file = "???"
			}
			line = f.line
""", """			file, line = sys.pcFileLine(pc)
			if file == "" {
				file = "???"
			}
""")
s = re.sub(r'(?m)^import \(\n', 'import (\n\t"gloss/sys"\n', s, count=1)
f.write_text(s)
