# Pre-port edits of Go's net/http/internal/http2: the debug-only goroutine
# tracker reports a bad number with an error of its own message (Gloss's
# strconv.NumError has no Err field to build it with).
import pathlib, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go"):
        shutil.copy(f, out / f.name)

f = out / "gotrack.go"
s = f.read_text()
old = '\treturn n, &strconv.NumError{Func: "ParseUint", Num: string(s0), Err: err}\n'
if s.count(old) != 1:
    sys.exit("gotrack.go: NumError not found")
s = s.replace(old, '\treturn n, errors.New("strconv.ParseUint: parsing " + strconv.Quote(string(s0)) + ": " + err.Error())\n')
if '"errors"' not in s:
    s = s.replace("import (\n", 'import (\n\t"errors"\n', 1)
f.write_text(s)
