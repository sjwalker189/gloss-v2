# Pre-port edits of Go's strings package: restructure what glosstool port
# can't translate (goto, &local, keyed tables) and rename what collides
# with Gloss keywords, in Go, before porting.
#
#	python3 strings.py GODIR OUTDIR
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

# Names that are Gloss keywords, or collide once lowerCamel.
rename("Map", "MapRunes")
rename("Clone", "Duplicate")
edit("builder.go", "func (b *Builder) grow(n int) {", "func (b *Builder) growBuf(n int) {")
edit("builder.go", "		b.grow(n)", "		b.growBuf(n)")
for f in out.glob("*.go"):
    s = f.read_text()
    s = re.sub(r'\breplacer\b', 'replacerAlgo', s)
    f.write_text(s)

# IndexRune: goto next / goto fallback.
edit("strings.go", """			// Step backwards comparing bytes.
			for j := 1; j < len(rs); j++ {
				if s[i-j] != rs[last-j] {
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
			for j := 1; j < len(rs); j++ {
				if s[i-j] != rs[last-j] {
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
edit("strings.go", """		if sr|tr >= utf8.RuneSelf {
			goto hasUnicode
		}""", """		if sr|tr >= utf8.RuneSelf {
			return equalFoldUnicode(s[i:], t[i:])
		}""")
edit("strings.go", """	// Check if we've exhausted both strings.
	return len(s) == len(t)

hasUnicode:
	s = s[i:]
	t = t[i:]
	for _, sr := range s {""", """	// Check if we've exhausted both strings.
	return len(s) == len(t)
}

// equalFoldUnicode is EqualFold for strings that aren't all ASCII.
func equalFoldUnicode(s, t string) bool {
	for _, sr := range s {""")

# asciiSet: filled in place, passed by pointer.
edit("strings.go", """func makeASCIISet(chars string) (as asciiSet, ok bool) {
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
s = (out / "strings.go").read_text()
s = re.sub(r'if as, (\w+) := makeASCIISet\((\w+)\); \1 \{', r'if as := new(asciiSet); makeASCIISet(as, \2) {', s)
s = s.replace("&as", "as")
(out / "strings.go").write_text(s)

# asciiSpace: a keyed table, built at init.
edit("strings.go", "var asciiSpace = [256]uint8{'\\t': 1, '\\n': 1, '\\v': 1, '\\f': 1, '\\r': 1, ' ': 1}", """var asciiSpace = makeASCIISpace()

func makeASCIISpace() [256]uint8 {
	var t [256]uint8
	for _, c := range "\\t\\n\\v\\f\\r " {
		t[c] = 1
	}
	return t
}""")

# Reader.Reset: *r = Reader{...}.
edit("reader.go", "func (r *Reader) Reset(s string) { *r = Reader{s, 0, -1} }", "func (r *Reader) Reset(s string) { r.s, r.i, r.prevRune = s, 0, -1 }")

# Unexported helpers whose names the Gloss API takes.
rename("indexFunc", "indexFuncTruth")
rename("lastIndexFunc", "lastIndexFuncTruth")

# Functions whose Gloss versions return Options: the Go algorithms stay,
# unexported (rawIndex, ...), under pub wrappers (api.gl).
for name in ["IndexByte", "IndexRune", "IndexAny", "IndexFunc", "LastIndexAny", "LastIndexByte",
             "LastIndexFunc", "LastIndex", "Index", "CutPrefix", "CutSuffix", "CutLast", "Cut"]:
    rename(name, "raw" + name)

# Title is deprecated.
s = (out / "strings.go").read_text()
i = s.index("// Title returns a copy of the string s")
j = s.index("\n}\n", s.index("func Title(")) + 3
(out / "strings.go").write_text(s[:i] + s[j:])
