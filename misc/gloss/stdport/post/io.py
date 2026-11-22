# Post-port edits of the Gloss io package (see strings.py): the errors and
# the interfaces are Go's (through gloss/sys), so that Go's readers and
# Gloss code agree on io.eof, and functions taking readers and writers are
# the same types in Gloss and Go.
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])

def edit(name, old, new, count=1):
    f = d / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

for name, var, sysvar in [("io.gl", 'eof = errors.new("EOF")', "eof = sys.ioEOF"),
                          ("io.gl", 'errUnexpectedEOF = errors.new("unexpected EOF")', "errUnexpectedEOF = sys.ioErrUnexpectedEOF"),
                          ("io.gl", 'errShortWrite = errors.new("short write")', "errShortWrite = sys.ioErrShortWrite"),
                          ("io.gl", 'errShortBuffer = errors.new("short buffer")', "errShortBuffer = sys.ioErrShortBuffer"),
                          ("io.gl", 'errNoProgress = errors.new("multiple Read calls return no data or error")', "errNoProgress = sys.ioErrNoProgress"),
                          ("pipe.gl", 'errClosedPipe = errors.new("io: read/write on closed pipe")', "errClosedPipe = sys.ioErrClosedPipe")]:
    edit(name, var, sysvar)
s = (d / "io.gl").read_text()
s = s.replace('import (\n\t"errors"\n', 'import (\n\t"errors"\n\t"gloss/sys"\n', 1)
for name in ['Reader', 'Writer', 'Closer', 'Seeker', 'ReadWriter', 'ReadCloser', 'WriteCloser', 'ReadWriteCloser', 'ReadSeeker', 'ReadSeekCloser', 'WriteSeeker', 'ReadWriteSeeker', 'ReaderFrom', 'WriterTo', 'ReaderAt', 'WriterAt', 'ByteReader', 'ByteScanner', 'ByteWriter', 'RuneReader', 'RuneScanner', 'StringWriter']:
    pat = re.compile(r"pub type %s interface \{.*?\n\}" % name, re.S)
    if not pat.search(s):
        sys.exit("io.gl: interface %s not found" % name)
    s = pat.sub("pub type %s = sys.Io%s" % (name, name), s)
(d / "io.gl").write_text(s)
s = (d / "pipe.gl").read_text()
s = s.replace('import (\n\t"errors"\n', 'import (\n\t"gloss/sys"\n', 1)
(d / "pipe.gl").write_text(s)
