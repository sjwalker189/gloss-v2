# Pre-port edits of Go's regexp/syntax: pass slices and maps instead of
# pointers to them (Gloss has no field addresses).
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

# cleanClass sorts its slice in place and returns the merged prefix.
s = (out / "parse.go").read_text()
s = s.replace("cleanClass(&re.Rune)", "cleanClass(re.Rune)").replace("cleanClass(&p.tmpClass)", "cleanClass(p.tmpClass)")
s = s.replace("func cleanClass(rp *[]rune) []rune {", "func cleanClass(rp []rune) []rune {")
s = s.replace("	sort.Sort(ranges{rp})\n\n	r := *rp\n", "	sort.Sort(ranges{rp})\n\n	r := rp\n")
s = s.replace("type ranges struct {\n	p *[]rune\n}", "type ranges struct {\n	p []rune\n}")
s = s.replace("	p := *ra.p\n", "	p := ra.p\n").replace("	return len(*ra.p) / 2\n", "	return len(ra.p) / 2\n")
(out / "parse.go").write_text(s)

# The printing flags map is made up front.
s = (out / "regexp.go").read_text()
s = s.replace("flags *map[*Regexp]printFlags", "flags map[*Regexp]printFlags")
s = s.replace("""	if *flags == nil {
		*flags = make(map[*Regexp]printFlags)
	}
	(*flags)[start] = f
	(*flags)[last] |= flagOff // maybe start==last""", """	flags[start] = f
	flags[last] |= flagOff // maybe start==last""")
s = s.replace("""	var flags map[*Regexp]printFlags
	must, cant := calcFlags(re, &flags)""", """	flags := map[*Regexp]printFlags{}
	must, cant := calcFlags(re, flags)""")
(out / "regexp.go").write_text(s)

# Unexported methods whose names the exported ones take once lower-camel.
for name in ["prog.go", "regexp.go", "compile.go", "parse.go", "simplify.go"]:
    f = out / name
    if not f.exists():
        continue
    s = f.read_text()
    s = s.replace("func (i *Inst) op() InstOp {", "func (i *Inst) opMerged() InstOp {")
    s = re.sub(r"\bi\.op\(\)", "i.opMerged()", s)
    s = s.replace("func (re *Regexp) capNames(", "func (re *Regexp) capNamesInto(")
    s = re.sub(r"\b(re|sub)\.capNames\(", r"\1.capNamesInto(", s)
    f.write_text(s)
