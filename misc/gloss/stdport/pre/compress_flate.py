# Pre-port edits of Go's compress/flate: remove the gotos that expandGoto
# can't (in Go, so Go's compiler checks the result).
import pathlib, shutil, sys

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

# huffmanBlock is a state machine of two states that jump to each other:
# a loop whose first pass may start copying.
edit("inflate.go", """	switch f.stepState {
	case stateInit:
		goto readLiteral
	case stateDict:
		goto copyHistory
	}

readLiteral:
	// Read literal and/or (length, distance) according to RFC section 3.2.3.
	{
""", """	copying := f.stepState == stateDict
	for {
	if !copying {
	// Read literal and/or (length, distance) according to RFC section 3.2.3.
""")
edit("inflate.go", """				f.stepState = stateInit
				return
			}
			goto readLiteral
""", """				f.stepState = stateInit
				return
			}
			continue
""")
edit("inflate.go", """		f.copyLen, f.copyDist = length, dist
		goto copyHistory
	}

copyHistory:
	// Perform a backwards copy according to RFC section 3.2.3.
	{
""", """		f.copyLen, f.copyDist = length, dist
	}
	copying = false

	// Perform a backwards copy according to RFC section 3.2.3.
	{
""")
edit("inflate.go", """			f.stepState = stateDict
			return
		}
		goto readLiteral
	}
}
""", """			f.stepState = stateDict
			return
		}
	}
	}
}
""")

# Gloss has no pointers into local arrays: make them slices (which don't
# escape, so they stay on the stack).
edit("huffman_code.go", "	var levels [maxBitsLimit]levelInfo\n", "	levels := make([]levelInfo, maxBitsLimit)\n")
edit("huffman_code.go", "	var leafCounts [maxBitsLimit][maxBitsLimit]int32\n", "	leafCounts := make([][maxBitsLimit]int32, maxBitsLimit)\n")

# hcode's set would hide Ref's set (which the port uses for *h = v).
edit("huffman_code.go", "func (h *hcode) set(", "func (h *hcode) setCode(")
edit("huffman_code.go", ".set(uint16(i), 1)", ".setCode(uint16(i), 1)")
