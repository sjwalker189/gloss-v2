# Post-port edits of the Gloss io/fs: PathError is Go's (through
# gloss/sys), so that errors from Go's os match it.
import pathlib, re, sys

f = pathlib.Path(sys.argv[1]) / "fs.gl"
s = f.read_text()
start = s.index("// PathError records an error")
end = s.index("\n}\n", s.index("pub fn (e Ref[PathError]) timeout() bool {")) + 3
s = s[:start] + """// PathError records an error and the operation and file path that caused
// it. It is Go's fs.PathError, so that the errors of Go's os are
// PathErrors too.
pub type PathError = sys.FsPathError
""" + s[end:]
s = s.replace("import (\n", 'import (\n\t"gloss/sys"\n', 1)
f.write_text(s)
