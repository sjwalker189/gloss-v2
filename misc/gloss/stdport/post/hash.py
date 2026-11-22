# Post-port edits of the Gloss hash: its interfaces are Go's (through
# gloss/sys), so that hashes made by Gloss and Go packages (crypto's) are
# interchangeable, and func() hash.Hash means the same in both.
import pathlib, re, sys

f = pathlib.Path(sys.argv[1]) / "hash.gl"
s = f.read_text()
for name in ["Hash", "Hash32", "Hash64", "Cloner", "XOF"]:
    pat = re.compile(r"pub type %s interface \{.*?\n\}" % name, re.S)
    if len(pat.findall(s)) != 1:
        sys.exit("hash.gl: interface %s not found" % name)
    s = pat.sub("pub type %s = sys.Hash%s" % (name, name), s)
s = s.replace('import "io"\n', 'import "gloss/sys"\n', 1)
f.write_text(s)
