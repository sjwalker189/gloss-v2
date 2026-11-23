# Post-port edits of the Gloss math/big: the vector arithmetic is Go's
# assembly, through gloss/sys/math/big, where Go makes it reachable (rshVU, and
# addMulVVWW but for z == x and a == 0, stay pure Gloss: copying x to z
# to use Go's addMulVVW costs more than it saves).
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "arith_decl_pure.gl"
s = f.read_text()

def edit(old, new):
    global s
    if s.count(old) != 1:
        sys.exit(f"arith_decl_pure.gl: {s.count(old)} matches of {old[:60]!r}")
    s = s.replace(old, new)

edit("return addVV_g(z, x, y)", "return mathbigsys.bigAddVV(z, x, y)")
edit("return subVV_g(z, x, y)", "return mathbigsys.bigSubVV(z, x, y)")
edit("return lshVU_g(z, x, s)", "return mathbigsys.bigLshVU(z, x, s)")
edit("return mulAddVWW_g(z, x, y, r)", "return mathbigsys.bigMulAddVWW(z, x, y, r)")
edit("""	return addMulVVWW_g(z, x, y, m, a)""", """	if a == 0 && len(z) > 0 && len(x) > 0 && &z[0] == &x[0] {
		return mathbigsys.bigAddMulVVW(z, y, m)
	}
	return addMulVVWW_g(z, x, y, m, a)""")
s = s.replace("package big\n", 'package big\n\nimport mathbigsys "gloss/sys/math/big"\n', 1)
f.write_text(s)
