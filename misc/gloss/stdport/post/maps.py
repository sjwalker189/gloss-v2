# Post-port edits of the Gloss maps package (see strings.py).
import pathlib, sys

d = pathlib.Path(sys.argv[1])
f = d / "maps.gl"
s = f.read_text()
i = s.index("// clone is implemented in the runtime package.")
j = s.index("fn clone(m any) any\n") + len("fn clone(m any) any\n")
s = s[:i] + s[j:].lstrip("\n")
s = s.replace("	return clone(m).(M)", "	return sys.cloneMap(m)")
s = s.replace('import (\n\t_ "unsafe"\n)\n', 'import "gloss/sys"\n')
f.write_text(s)
