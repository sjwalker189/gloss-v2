# Pre-port edits of Go's fmt (in Go, so Go's compiler checks them).
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)

def edit(name, old, new, count=1):
    f = out / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

# The printer's buffer is a pointer, so that the formatter can share it
# (a Ref in Gloss, which has no field addresses).
for name in ["print.go", "errors.go"]:
    s = (out / name).read_text()
    s = s.replace("p.buf...", "(*p.buf)...")
    s = re.sub(r"(?<!\*)\bp\.buf(?![.\w])", "(*p.buf)", s)
    (out / name).write_text(s)
edit("print.go", "	buf buffer\n", "	buf *buffer\n")
edit("print.go", "	New: func() any { return new(pp) },", "	New: func() any { p := new(pp); p.buf = new(buffer); return p },")
edit("print.go", "	p.fmt.init(&(*p.buf))", "	p.fmt.init(p.buf)")

# Complex numbers are printed through complexParts (gloss/sys in Gloss),
# and not scanned: Gloss has none.
edit("print.go", "func (p *pp) fmtComplex(arg any, value reflect.Value, v complex128, size int, verb rune) {",
     "func (p *pp) fmtComplex(arg any, value reflect.Value, re, im float64, size int, verb rune) {")
s = (out / "print.go").read_text()
s = s.replace("real(v), size/2, verb)", "re, size/2, verb)").replace("imag(v), size/2, verb)", "im, size/2, verb)")
s = s.replace("""	case complex64:
		p.fmtComplex(arg, reflect.Value{}, complex128(f), 64, verb)
	case complex128:
		p.fmtComplex(arg, reflect.Value{}, f, 128, verb)
""", "")
s = s.replace("""	case reflect.Complex64:
		p.fmtComplex(nil, value, f.Complex(), 64, verb)
	case reflect.Complex128:
		p.fmtComplex(nil, value, f.Complex(), 128, verb)""", """	case reflect.Complex64:
		re, im := complexParts(f)
		p.fmtComplex(nil, value, re, im, 64, verb)
	case reflect.Complex128:
		re, im := complexParts(f)
		p.fmtComplex(nil, value, re, im, 128, verb)""")
s += """
// complexParts returns the real and imaginary parts of the complex number
// in v.
func complexParts(v reflect.Value) (float64, float64) {
	c := v.Complex()
	return real(c), imag(c)
}
"""
# uintptr values print through reflection.
s = re.sub(r"\tcase uintptr:\n\t\tp\.fmtInteger\(.*\n", "", s)
s = s.replace("	var u uintptr\n", "	var u uint64\n").replace("		u = uintptr(value.UnsafePointer())", "		u = uint64(value.Pointer())")
(out / "print.go").write_text(s)

s = (out / "scan.go").read_text()
s = s.replace("""	case *complex64:
		*v = complex64(s.scanComplex(verb, 64))
	case *complex128:
		*v = s.scanComplex(verb, 128)
""", "")
s = s.replace("""		case reflect.Complex64, reflect.Complex128:
			v.SetComplex(s.scanComplex(verb, v.Type().Bits()))
""", "")
i = s.index("// scanComplex converts")
j = s.index("\n}\n", s.index("func (s *ss) scanComplex(")) + 3
s = s[:i] + s[j:]
s = s.replace("""	case *uintptr:
		*v = uintptr(s.scanUint(verb, uintptrBits))
""", "")
s = s.replace("	uintptrBits = 32 << (^uintptr(0) >> 63)\n", "")

# errorHandler(&err): recover inline (recover must be called by the
# deferred function itself).
i = s.index("func errorHandler(errp *error) {")
j = s.index("\n}\n", i) + 3
s = s[:i] + """// scanRecovered returns the error of a scan's panic value e, or panics
// with e again if it isn't one.
func scanRecovered(e any) error {
	if se, ok := e.(scanError); ok { // catch local error
		return se.err
	}
	if eof, ok := e.(error); ok && eof == io.EOF { // out of input
		return eof
	}
	panic(e)
}
""" + s[j:]
s = s.replace("	defer errorHandler(&err)\n", """	defer func() {
		if e := recover(); e != nil {
			err = scanRecovered(e)
		}
	}()
""")
# Sscan's string readers.
s = s.replace("(*stringReader)(&str)", "newStringReader(str)")
s = s.replace("type stringReader string\n", """type stringReader string

func newStringReader(s string) *stringReader {
	r := stringReader(s)
	return &r
}
""")
# ss.token collides with Token once lower-camel.
s = s.replace("func (s *ss) token(", "func (s *ss) tokenBytes(")
s = re.sub(r"\bs\.token\(", "s.tokenBytes(", s)
(out / "scan.go").write_text(s)
