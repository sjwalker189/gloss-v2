# Post-port edits of the Gloss crypto/internal/constanttime: Go's compiler
# replaces boolToUint8 by an instruction (an intrinsic); Gloss reinterprets
# the bool's byte, which has no branch either.
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "constant_time.gl"
s = f.read_text()
old = """// boolToUint8 is a compiler intrinsic.
// It returns 1 for true and 0 for false.
fn boolToUint8(b bool) uint8 {
	panic("unreachable; must be intrinsicified")
}"""
new = """// boolToUint8 returns 1 for true and 0 for false, without a branch (Go's
// compiler makes it an intrinsic).
fn boolToUint8(b bool) uint8 { return transmute(uint8) b }"""
if s.count(old) != 1:
    sys.exit("constant_time.gl: no boolToUint8 stub")
f.write_text(s.replace(old, new))
