# Post-port edits of the Gloss crypto/subtle: Go's runtime switches the
# CPU's data-independent timing mode (DIT) per goroutine. The Gloss runtime
# doesn't yet, so WithDataIndependentTiming only runs f.
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "dit.gl"
s = f.read_text()
for old, new in [("fn setDITEnabled() bool\n", "fn setDITEnabled() bool { return false }\n"),
                 ("fn setDITDisabled()\n", "fn setDITDisabled() {}\n")]:
    if s.count(old) != 1:
        sys.exit(f"dit.gl: {s.count(old)} matches of {old!r}")
    s = s.replace(old, new)
f.write_text(s)
