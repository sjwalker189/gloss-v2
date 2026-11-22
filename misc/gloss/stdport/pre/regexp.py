# Pre-port edits of Go's regexp: remove goto (in Go, so Go's compiler
# checks the result).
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

# backtrack: the loop over a job's instructions (goto CheckAndLoop) is an
# inner loop; the first instruction skips the visit check (goto Skip).
s = (out / "backtrack.go").read_text()
old = """	for len(b.jobs) > 0 {"""
assert s.count(old) == 1
s = s.replace(old, """jobs:
	for len(b.jobs) > 0 {""")
old = """		goto Skip
	CheckAndLoop:
		if !b.shouldVisit(pc, pos) {
			continue
		}
	Skip:
"""
assert s.count(old) == 1
s = s.replace(old, """		first := true
	CheckAndLoop:
		for {
			if !first && !b.shouldVisit(pc, pos) {
				continue jobs
			}
			first = false
""")
# The body of the inner loop runs to the end of the job loop's body.
i = s.index("		first := true\n	CheckAndLoop:")
j = s.index("\n	}\n\n	return longest", i)
body = s[i:j]
body = body.replace("goto CheckAndLoop", "continue CheckAndLoop")
# Unlabeled continue in the switch meant the next job.
body = re.sub(r"(\n\t+)continue\n", r"\1continue jobs\n", body)
body = body + "\n\t\t\tcontinue jobs\n\t\t}"
s = s[:i] + body + s[j:]
# goto Match: the epilogue is a closure.
old = """Match:
	dstCap = append(dstCap, b.matchcap...)
	freeBitState(b)
	return dstCap
}"""
assert s.count(old) == 1
s = s.replace(old, """	return match()
}""")
s = s.replace("goto Match", "return match()")
# Define match before its first use: after b is made.
old = """	b := newBitState()
	i, end := b.inputs.init(nil, ib, is)"""
assert s.count(old) == 1, "newBitState"
s = s.replace(old, """	b := newBitState()
	match := func() []int {
		dstCap = append(dstCap, b.matchcap...)
		freeBitState(b)
		return dstCap
	}
	i, end := b.inputs.init(nil, ib, is)""")
(out / "backtrack.go").write_text(s)

# exec: add's goto Again is a loop around its body.
s = (out / "exec.go").read_text()
old = """func (m *machine) add(q *queue, pc uint32, pos int, cap []int, cond *lazyFlag, t *thread) *thread {
Again:
"""
assert s.count(old) == 1
i = s.index(old)
j = s.index("\n}\n", i)
body = s[i + len(old):j]
body = body.replace("goto Again", "continue")
body = "\n".join("\t" + l if l else l for l in body.split("\n"))
s = s[:i] + "func (m *machine) add(q *queue, pc uint32, pos int, cap []int, cond *lazyFlag, t *thread) *thread {\n\tfor {\n" + body + "\n\t}\n}\n" + s[j + 3:]
# onepass's goto Return: the epilogue is a closure.
old = """Return:
	if !matched {
		freeOnePassMachine(m)
		return nil
	}

	dstCap = append(dstCap, m.matchcap...)
	freeOnePassMachine(m)
	return dstCap
}"""
assert s.count(old) == 1
s = s.replace(old, "	return finish()\n}")
s = s.replace("goto Return", "return finish()")
old = """	matched := false
	for i := range m.matchcap {"""
assert s.count(old) == 1
s = s.replace(old, """	matched := false
	finish := func() []int {
		if !matched {
			freeOnePassMachine(m)
			return nil
		}
		dstCap = append(dstCap, m.matchcap...)
		freeOnePassMachine(m)
		return dstCap
	}
	for i := range m.matchcap {""")
(out / "exec.go").write_text(s)

# The empty-width flags are passed by value (they are only read).
s = (out / "exec.go").read_text()
s = s.replace("nextCond *lazyFlag)", "nextCond lazyFlag)").replace("cond *lazyFlag, t *thread)", "cond lazyFlag, t *thread)")
s = s.replace("m.matchcap, &flag, nil)", "m.matchcap, flag, nil)").replace("pos+width, r, &flag)", "pos+width, r, flag)")
(out / "exec.go").write_text(s)

# mergeRuneSets' extend takes and returns the index (no pointers to
# locals).
s = (out / "onepass.go").read_text()
old = """	extend := func(newLow *int, newArray *[]rune, pc uint32) bool {
		if ix > 0 && (*newArray)[*newLow] <= merged[ix] {
			return false
		}
		merged = append(merged, (*newArray)[*newLow], (*newArray)[*newLow+1])
		*newLow += 2
		ix += 2
		next = append(next, pc)
		return true
	}"""
assert s.count(old) == 1, "extend"
s = s.replace(old, """	extend := func(newLow int, newArray *[]rune, pc uint32) (int, bool) {
		if ix > 0 && (*newArray)[newLow] <= merged[ix] {
			return newLow, false
		}
		merged = append(merged, (*newArray)[newLow], (*newArray)[newLow+1])
		newLow += 2
		ix += 2
		next = append(next, pc)
		return newLow, true
	}""")
s = s.replace("ok = extend(&lx, leftRunes, leftPC)", "lx, ok = extend(lx, leftRunes, leftPC)")
s = s.replace("ok = extend(&rx, rightRunes, rightPC)", "rx, ok = extend(rx, rightRunes, rightPC)")
(out / "onepass.go").write_text(s)

# Unexported methods whose names Ref's get and the exported methods take.
for f in out.glob("*.go"):
    s = f.read_text()
    s = s.replace("func (re *Regexp) get() *machine {", "func (re *Regexp) getMachine() *machine {")
    s = s.replace("func (re *Regexp) put(m *machine) {", "func (re *Regexp) putMachine(m *machine) {")
    s = re.sub(r"\bre\.get\(\)", "re.getMachine()", s)
    s = re.sub(r"\bre\.put\(", "re.putMachine(", s)
    s = s.replace("func (re *Regexp) find(", "func (re *Regexp) doFind(")
    s = re.sub(r"\bre\.find\(", "re.doFind(", s)
    s = s.replace("func (re *Regexp) replaceAll(", "func (re *Regexp) replaceMatches(")
    s = re.sub(r"\bre\.replaceAll\(", "re.replaceMatches(", s)
    s = s.replace("func (re *Regexp) expand(", "func (re *Regexp) expandTemplate(")
    s = re.sub(r"\bre\.expand\(", "re.expandTemplate(", s)
    f.write_text(s)
