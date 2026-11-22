# Post-port edits of the Gloss crypto/fips140: Go's runtime keeps a
# per-goroutine "bypass enforcement" flag for WithoutEnforcement. The Gloss
# runtime doesn't yet, so enforcement (GODEBUG=fips140=only) can't be
# bypassed.
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "enforcement.gl"
s = f.read_text()
for old, new in [("fn setBypass()\n", "fn setBypass() {}\n"),
                 ("fn isBypassed() bool\n", "fn isBypassed() bool { return false }\n"),
                 ("fn unsetBypass()\n", "fn unsetBypass() {}\n")]:
    if s.count(old) != 1:
        sys.exit(f"enforcement.gl: {s.count(old)} matches of {old!r}")
    s = s.replace(old, new)
f.write_text(s)
