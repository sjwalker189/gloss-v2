# Post-port edits of the Gloss hash/crc64: makeTable returns Refs of copies
# of the slicing tables' first tables (they are compared by value).
import pathlib, sys

d = pathlib.Path(sys.argv[1])
f = d / "crc64.gl"
s = f.read_text()

def edit(old, new, count=1):
    global s
    if s.count(old) != count:
        sys.exit(f"crc64.gl: {s.count(old)} matches of {old[:60]!r}")
    s = s.replace(old, new)

edit("""	slicing8TableISO = makeSlicingBy8Table(makeTable_(iso))
	slicing8TableECMA = makeSlicingBy8Table(makeTable_(ecma))""", """	slicing8TableISO = makeSlicingBy8Table(makeTable_(iso))
	slicing8TableECMA = makeSlicingBy8Table(makeTable_(ecma))
	isoTable = Ref(slicing8TableISO[0])
	ecmaTable = Ref(slicing8TableECMA[0])""")
edit("		return &slicing8TableISO[0]", "		return isoTable")
edit("		return &slicing8TableECMA[0]", "		return ecmaTable")
edit("// MakeTable returns a [Table]", """// isoTable and ecmaTable are the tables that makeTable returns for iso and
// ecma: the first tables of the slicing tables.
var isoTable, ecmaTable Ref[Table]

// MakeTable returns a [Table]""")
f.write_text(s)
