# Pre-port edits of Go's text/tabwriter: the unexported flush collides
# with Flush once lower-camel; the panic handler recovers inline.
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)
f = out / "tabwriter.go"
s = f.read_text()
s = s.replace("func (b *Writer) flush() (err error) {", "func (b *Writer) flushLines() (err error) {")
s = re.sub(r"\bb\.flush\(\)", "b.flushLines()", s)
i = s.index("func (b *Writer) handlePanic(err *error, op string) {")
j = s.index("\n}\n", i) + 3
body = s[i:j]
s = s[:i] + """// panicError returns the error of a write panic e (osError), or panics
// with e again.
func panicError(e any, op string) error {
	if nerr, ok := e.(osError); ok {
		return nerr.err
	}
	panic(fmt.Sprintf("tabwriter: panic during %s (%v)", op, e))
}
""" + s[j:]
s = re.sub(r"\tdefer b\.handlePanic\(&err, \"(\w+)\"\)\n", lambda m: '\tdefer func() {\n\t\tif e := recover(); e != nil {\n\t\t\tif "' + m.group(1) + '" == "Flush" {\n\t\t\t\tb.reset() // if Flush ran into a panic, we still need to reset\n\t\t\t}\n\t\t\terr = panicError(e, "' + m.group(1) + '")\n\t\t}\n\t}()\n', s)
f.write_text(s)
