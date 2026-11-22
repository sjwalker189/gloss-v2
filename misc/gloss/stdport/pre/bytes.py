# Pre-port edits of Go's bytes package (see strings.py).
#
#	python3 bytes.py GODIR OUTDIR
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

def rename(word, new):
    for f in out.glob("*.go"):
        s = f.read_text()
        f.write_text(re.sub(r'(?<![.\w])%s\b' % word, new, s))

rename("Map", "MapRunes")
rename("Clone", "Duplicate")
edit("buffer.go", "func (b *Buffer) grow(n int) int {", "func (b *Buffer) growBuf(n int) int {")
s = (out / "buffer.go").read_text()
(out / "buffer.go").write_text(s.replace("b.grow(", "b.growBuf("))
rename("indexFunc", "indexFuncTruth")
rename("lastIndexFunc", "lastIndexFuncTruth")

# IndexRune: goto next / goto fallback.
edit("bytes.go", """			// Step backwards comparing bytes.
			for j := 1; j < n; j++ {
				if s[i-j] != b[last-j] {
					goto next
				}
			}
			return i - last
		next:
			fails++
			i++
			if (haveFastIndex && fails > bytealg.Cutover(i)) && i < len(s) ||
				(!haveFastIndex && fails >= 4+i>>4 && i < len(s)) {
				goto fallback
			}
		}
		return -1

	fallback:""", """			// Step backwards comparing bytes.
			matched := true
			for j := 1; j < n; j++ {
				if s[i-j] != b[last-j] {
					matched = false
					break
				}
			}
			if matched {
				return i - last
			}
			fails++
			i++
			if (haveFastIndex && fails > bytealg.Cutover(i)) && i < len(s) ||
				(!haveFastIndex && fails >= 4+i>>4 && i < len(s)) {
				break
			}
		}
		if i >= len(s) {
			return -1
		}
""")

# EqualFold: goto hasUnicode.
edit("bytes.go", """		if sr|tr >= utf8.RuneSelf {
			goto hasUnicode
		}""", """		if sr|tr >= utf8.RuneSelf {
			return equalFoldUnicode(s[i:], t[i:])
		}""")
edit("bytes.go", """	// Check if we've exhausted both strings.
	return len(s) == len(t)

hasUnicode:
	s = s[i:]
	t = t[i:]
	for len(s) != 0 && len(t) != 0 {""", """	// Check if we've exhausted both strings.
	return len(s) == len(t)
}

// equalFoldUnicode is EqualFold for byte slices that aren't all ASCII.
func equalFoldUnicode(s, t []byte) bool {
	for len(s) != 0 && len(t) != 0 {""")

# asciiSet: filled in place, passed by pointer.
edit("bytes.go", """func makeASCIISet(chars string) (as asciiSet, ok bool) {
	for i := 0; i < len(chars); i++ {
		c := chars[i]
		if c >= utf8.RuneSelf {
			return as, false
		}
		as[c] = true
	}
	return as, true
}""", """func makeASCIISet(as *asciiSet, chars string) bool {
	for i := 0; i < len(chars); i++ {
		c := chars[i]
		if c >= utf8.RuneSelf {
			return false
		}
		as[c] = true
	}
	return true
}""")
s = (out / "bytes.go").read_text()
s = re.sub(r'if as, (\w+) := makeASCIISet\((\w+)\); \1 \{', r'if as := new(asciiSet); makeASCIISet(as, \2) {', s)
s = s.replace("&as", "as")
(out / "bytes.go").write_text(s)

edit("bytes.go", "var asciiSpace = [256]uint8{'\\t': 1, '\\n': 1, '\\v': 1, '\\f': 1, '\\r': 1, ' ': 1}", """var asciiSpace = makeASCIISpace()

func makeASCIISpace() [256]uint8 {
	var t [256]uint8
	for _, c := range "\\t\\n\\v\\f\\r " {
		t[c] = 1
	}
	return t
}""")

edit("reader.go", "func (r *Reader) Reset(b []byte) { *r = Reader{b, 0, -1} }", "func (r *Reader) Reset(b []byte) { r.s, r.i, r.prevRune = b, 0, -1 }")

for name in ["IndexByte", "IndexRune", "IndexAny", "IndexFunc", "LastIndexAny", "LastIndexByte",
             "LastIndexFunc", "LastIndex", "Index", "CutPrefix", "CutSuffix", "CutLast", "Cut"]:
    rename(name, "raw" + name)

s = (out / "bytes.go").read_text()
i = s.index("// Title treats s as UTF-8-encoded bytes")
j = s.index("\n}\n", s.index("func Title(")) + 3
(out / "bytes.go").write_text(s[:i] + s[j:])
