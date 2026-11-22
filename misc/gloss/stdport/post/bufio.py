# Post-port edits of the Gloss bufio: ReadWriter names its Reader and
# Writer and forwards their methods (Gloss has no embedding).
import pathlib, sys

d = pathlib.Path(sys.argv[1])
f = d / "bufio.gl"
s = f.read_text()

def edit(old, new):
    global s
    if s.count(old) != 1:
        sys.exit(f"bufio.gl: {s.count(old)} matches of {old[:60]!r}")
    s = s.replace(old, new)

forward = [
    ("reader", "peek", "n int", "([]byte, error)", "n"),
    ("reader", "discard", "n int", "(int, error)", "n"),
    ("reader", "read", "p []byte", "(int, error)", "p"),
    ("reader", "readByte", "", "(byte, error)", ""),
    ("reader", "unreadByte", "", "error", ""),
    ("reader", "readRune", "", "(rune, int, error)", ""),
    ("reader", "unreadRune", "", "error", ""),
    ("reader", "readSlice", "delim byte", "([]byte, error)", "delim"),
    ("reader", "readLine", "", "([]byte, bool, error)", ""),
    ("reader", "readBytes", "delim byte", "([]byte, error)", "delim"),
    ("reader", "readString", "delim byte", "(string, error)", "delim"),
    ("reader", "writeTo", "w io.Writer", "(int64, error)", "w"),
    ("writer", "flush", "", "error", ""),
    ("writer", "available", "", "int", ""),
    ("writer", "availableBuffer", "", "[]byte", ""),
    ("writer", "write", "p []byte", "(int, error)", "p"),
    ("writer", "writeByte", "c byte", "error", "c"),
    ("writer", "writeRune", "r rune", "(int, error)", "r"),
    ("writer", "writeString", "s string", "(int, error)", "s"),
    ("writer", "readFrom", "r io.Reader", "(int64, error)", "r"),
]
methods = "".join(f"\npub fn (rw ReadWriter) {m}({params}) {res} {{ return rw.{field}.{m}({args}) }}\n" for field, m, params, res, args in forward)
edit("""pub type ReadWriter struct {
	Ref[Reader]
	Ref[Writer]
}""", """pub type ReadWriter struct {
	pub reader Ref[Reader]
	pub writer Ref[Writer]
}

// The methods of a ReadWriter are those of its Reader and Writer (but
// size, reset and buffered, which both have).
""" + methods)
f.write_text(s)
