# Post-port edits of golang.org/x/text/unicode/bidi: the openers list is
# reset by replacing it (Gloss's list keeps its init method private).
import pathlib, re, sys

f = pathlib.Path(sys.argv[1]) / "bracket.gl"
s = f.read_text()
t, n = re.subn(r"p\.openers\.[Ii]nit\(\)", "p.openers = list.new()", s)
if n != 1:
    sys.exit(f"bracket.gl: {n} matches of p.openers.init()")
f.write_text(t)
