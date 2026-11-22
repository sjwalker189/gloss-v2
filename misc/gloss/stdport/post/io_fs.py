# Post-port edits of the Gloss io/fs: its interfaces, FileMode,
# WalkDirFunc and PathError are Go's (through gloss/sys), so that Go's os
# and Gloss code share files, file systems and their errors. The functions
# (walkDir, glob, sub, ...) are Gloss.
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])

def alias(name, pattern, typ):
    f = d / name
    s = f.read_text()
    pat = re.compile(pattern, re.S)
    if len(pat.findall(s)) != 1:
        sys.exit(f"{name}: {len(pat.findall(s))} matches of {pattern!r}")
    s = pat.sub(f"pub type {typ} = sys.Fs{typ}", s)
    if '"gloss/sys"' not in s:
        if "import (\n" in s:
            s = s.replace("import (\n", 'import (\n\t"gloss/sys"\n', 1)
        else:
            s = re.sub(r"(?m)^(package \w+\n)", r'\1\nimport "gloss/sys"\n', s, count=1)
    f.write_text(s)

for name, typ in [("fs.gl", "FS"), ("fs.gl", "File"), ("fs.gl", "DirEntry"), ("fs.gl", "ReadDirFile"), ("fs.gl", "FileInfo"),
                  ("glob.gl", "GlobFS"), ("readdir.gl", "ReadDirFS"), ("readfile.gl", "ReadFileFS"), ("readlink.gl", "ReadLinkFS"),
                  ("stat.gl", "StatFS"), ("sub.gl", "SubFS")]:
    alias(name, r"pub type %s interface \{.*?\n\}" % typ, typ)
alias("fs.gl", r"pub type FileMode uint32", "FileMode")
alias("walk.gl", r"pub type WalkDirFunc fn\(path string, d DirEntry, err error\) error", "WalkDirFunc")

# FileMode's methods are Go's.
f = d / "fs.gl"
s = f.read_text()
for m in ["string() string", "isDir() bool", "isRegular() bool", "perm() FileMode", "Type() FileMode"]:
    pat = re.compile(r"(?:// [^\n]*\n)*pub fn \(m FileMode\) %s \{.*?\n\}\n\n?" % re.escape(m), re.S)
    if len(pat.findall(s)) != 1:
        sys.exit(f"fs.gl: FileMode.{m} not found")
    s = pat.sub("", s)

# PathError is Go's.
start = s.index("// PathError records an error")
end = s.index("\n}\n", s.index("pub fn (e Ref[PathError]) timeout() bool {")) + 3
s = s[:start] + """// PathError records an error and the operation and file path that caused
// it. It is Go's fs.PathError, so that the errors of Go's os are
// PathErrors too.
pub type PathError = sys.FsPathError
""" + s[end:]
f.write_text(s)

# The Go interfaces were what used time.
f = d / "fs.gl"
s = f.read_text()
if "time." not in s:
    s = s.replace('\t"time"\n', "", 1)
f.write_text(s)
