# Post-port edits of the Gloss io package (see strings.py).
import pathlib, sys

d = pathlib.Path(sys.argv[1])

def edit(name, old, new, count=1):
    f = d / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

# The errors are Go's values (gloss/sys), so Go's readers and Gloss code
# agree on io.eof.
for name, var, sysvar in [("io.gl", 'eof = errors.new("EOF")', "eof = sys.ioEOF"),
                          ("io.gl", 'errUnexpectedEOF = errors.new("unexpected EOF")', "errUnexpectedEOF = sys.ioErrUnexpectedEOF"),
                          ("io.gl", 'errShortWrite = errors.new("short write")', "errShortWrite = sys.ioErrShortWrite"),
                          ("io.gl", 'errShortBuffer = errors.new("short buffer")', "errShortBuffer = sys.ioErrShortBuffer"),
                          ("io.gl", 'errNoProgress = errors.new("multiple Read calls return no data or error")', "errNoProgress = sys.ioErrNoProgress"),
                          ("pipe.gl", 'errClosedPipe = errors.new("io: read/write on closed pipe")', "errClosedPipe = sys.ioErrClosedPipe")]:
    edit(name, var, sysvar)
s = (d / "io.gl").read_text()
s = s.replace('import (\n\t"errors"\n', 'import (\n\t"errors"\n\t"gloss/sys"\n', 1)
(d / "io.gl").write_text(s)
s = (d / "pipe.gl").read_text()
s = s.replace('import (\n\t"errors"\n', 'import (\n\t"gloss/sys"\n', 1)
(d / "pipe.gl").write_text(s)

# Embedded fields are named fields with forwarding methods.
edit("io.gl", """type NopCloserImpl struct {
	Reader
}""", """type NopCloserImpl struct {
	r Reader
}

pub fn (c NopCloserImpl) read(p []byte) (int, error) { return c.r.read(p) }""")
edit("io.gl", """type NopCloserWriterTo struct {
	Reader
}""", """type NopCloserWriterTo struct {
	r Reader
}

pub fn (c NopCloserWriterTo) read(p []byte) (int, error) { return c.r.read(p) }""")
edit("io.gl", "	return c.Reader.(WriterTo).writeTo(w)", "	return c.r.(WriterTo).writeTo(w)")

# The discard pool holds Refs of buffers.
edit("io.gl", """		b := make([]byte, 8192)
		return &b""", """		return Ref(make([]byte, 8192))""")
edit("io.gl", "		readSize, err = r.read(*bufp)", "		readSize, err = r.read(bufp.get())")

# pipe: a named mutex field; the writer holds a Ref of its reader.
edit("pipe.gl", """	sync.Mutex // guards following
	err        error""", """	mu  sync.Mutex // guards err
	err error""")
s = (d / "pipe.gl").read_text()
s = s.replace("	a.lock()\n	defer a.unlock()\n", "	a.mu.lock()\n	defer { a.mu.unlock() }\n")
(d / "pipe.gl").write_text(s)
edit("pipe.gl", "pub type PipeReader struct{ pipe }", "pub type PipeReader struct{ pipe PipeImpl }")
edit("pipe.gl", "pub type PipeWriter struct{ r PipeReader }", "pub type PipeWriter struct{ r Ref[PipeReader] }")
edit("pipe.gl", """	pw := Ref(PipeWriter(r: PipeReader(pipe: PipeImpl(
		wrCh: make(chan []byte),
		rdCh: make(chan int),
		done: make(chan struct{}),
	))))
	return &pw.r, pw""", """	pr := Ref(PipeReader(pipe: PipeImpl(
		wrCh: make(chan []byte),
		rdCh: make(chan int),
		done: make(chan struct{}),
	)))
	return pr, Ref(PipeWriter(r: pr))""")
