# Post-port edits of the Gloss flag: strconv's NumError says why with a
# NumErrorKind instead of an error value.
import pathlib, sys

d = pathlib.Path(sys.argv[1])
f = d / "flag.gl"
s = f.read_text()

def edit(old, new, count=1):
    global s
    if s.count(old) != count:
        sys.exit(f"flag.gl: {s.count(old)} matches of {old[:60]!r}")
    s = s.replace(old, new)

edit("""	if ne.err == strconv.errSyntax {
		return errParse
	}
	if ne.err == strconv.errRange {
		return errRange
	}
	return err
""", """	return switch ne.kind {
	case Syntax: errParse
	case Range: errRange
	default: err
	}
""")
f.write_text(s)
