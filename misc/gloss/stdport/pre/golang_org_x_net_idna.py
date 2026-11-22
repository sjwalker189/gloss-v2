# Pre-port edits of golang.org/x/net/idna: joinStates is an array literal
# with indexed elements (stateStart: {joiningL: ...}), which Gloss's list
# literals don't have; a function fills the table instead.
import pathlib, re, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if f.name.endswith("_test.go"):
        continue
    s = f.read_text()
    if "var joinStates = [][numJoinTypes]joinState{" in s:
        start = s.index("var joinStates = [][numJoinTypes]joinState{")
        end = s.index("\n}\n", start) + 3
        lines = ["var joinStates = makeJoinStates()", "",
                 "func makeJoinStates() [][numJoinTypes]joinState {",
                 "\tt := make([][numJoinTypes]joinState, stateFAIL+1)"]
        row = None
        for line in s[start:end].splitlines()[1:]:
            line = line.split("//")[0].strip()
            m = re.match(r"^(\w+): \{$", line)
            if m:
                row = m.group(1)
                continue
            m = re.match(r"^(\w+):\s+(\w+),$", line)
            if m and row:
                lines.append(f"\tt[{row}][{m.group(1)}] = {m.group(2)}")
        lines += ["\treturn t", "}", ""]
        s = s[:start] + "\n".join(lines) + s[end:]
    (out / f.name).write_text(s)
