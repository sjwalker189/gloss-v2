# Post-port edits of the Gloss crypto/internal/fips140: the service
# indicator lives in the runtime, per goroutine, reached through gloss/sys;
# fatal (the runtime's, by linkname in Go) panics.
import pathlib, sys

d = pathlib.Path(sys.argv[1])

def edit(name, pairs):
    f = d / name
    s = f.read_text()
    for old, new in pairs:
        if s.count(old) != 1:
            sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
        s = s.replace(old, new)
    f.write_text(s)

edit("indicator.gl", [
    ('import _ "unsafe" // for go:linkname\n', 'import "gloss/sys"\n'),
    ("//go:linkname getIndicator crypto/internal/fips140.getIndicator\nfn getIndicator() uint8\n",
     "fn getIndicator() uint8 { return sys.fipsIndicator() }\n"),
    ("//go:linkname setIndicator crypto/internal/fips140.setIndicator\nfn setIndicator(uint8)\n",
     "fn setIndicator(v uint8) { sys.setFIPSIndicator(v) }\n"),
])
edit("cast.gl", [
    ('\t_ "unsafe" // for go:linkname\n', ''),
    ("// fatal is [runtime.fatal], pushed via linkname.\n//\n//go:linkname fatal crypto/internal/fips140.fatal\nfn fatal(string)\n",
     "// fatal stops the program: a failed self-test.\nfn fatal(msg string) { panic(msg) }\n"),
])
