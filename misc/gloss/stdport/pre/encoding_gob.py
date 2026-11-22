# Pre-port edits of Go's encoding/gob: Gloss has no complex numbers, so
# gob reaches complex values through helpers (complex.go), which the
# post-port edits replace by gloss/sys's; the complex array and slice fast
# paths go (the element-wise path encodes them). In Go, so Go's compiler
# and tests check the result.
import pathlib, re, shutil, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if not f.name.endswith("_test.go") and f.name not in ("debug.go", "dump.go"):
        shutil.copy(f, out / f.name)

def edit(name, old, new, count=1):
    f = out / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

def drop(name, pattern, count):
    f = out / name
    s = f.read_text()
    pat = re.compile(pattern, re.S | re.M)
    if len(pat.findall(s)) != count:
        sys.exit(f"{name}: {len(pat.findall(s))} matches of {pattern!r}")
    f.write_text(pat.sub("", s))

for name, prefix in [("enc_helpers.go", "enc"), ("dec_helpers.go", "dec")]:
    drop(name, r"^\treflect\.Complex(64|128): +%sComplex(64|128)(Array|Slice),\n" % prefix, 4)
    drop(name, r"^func %sComplex(64|128)(Array|Slice)\(.*?^}\n\n?" % prefix, 4)

edit("encode.go", """	c := v.Complex()
	if c != 0+0i || state.sendZero {
		rpart := floatBits(real(c))
		ipart := floatBits(imag(c))""", """	re, im := complexParts(v)
	if re != 0 || im != 0 || state.sendZero {
		rpart := floatBits(re)
		ipart := floatBits(im)""")
edit("decode.go", """	real := float32FromBits(state.decodeUint(), i.ovfl)
	imag := float32FromBits(state.decodeUint(), i.ovfl)
	value.SetComplex(complex(real, imag))""", """	re := float32FromBits(state.decodeUint(), i.ovfl)
	im := float32FromBits(state.decodeUint(), i.ovfl)
	setComplex(value, re, im)""")
edit("decode.go", """	real := float64FromBits(state.decodeUint())
	imag := float64FromBits(state.decodeUint())
	value.SetComplex(complex(real, imag))""", """	re := float64FromBits(state.decodeUint())
	im := float64FromBits(state.decodeUint())
	setComplex(value, re, im)""")
edit("type.go", """	tComplex   = bootstrapType("complex", (*complex128)(nil))""", """	tComplex   = bootstrapType("complex", complex128Ptr())""")
for v in ["complex64(0i)", "complex128(0i)", "[]complex64(nil)", "[]complex128(nil)"]:
    edit("type.go", "\tRegister(%s)\n" % v, "")
edit("type.go", "\tRegister([]bool(nil))\n", "\tRegister([]bool(nil))\n\tfor _, v := range complexSamples() {\n\t\tRegister(v)\n\t}\n")

(out / "complex.go").write_text("""// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gob

import "reflect"

// (The port replaces these by gloss/sys's.)

func complexParts(v reflect.Value) (float64, float64) {
	c := v.Complex()
	return real(c), imag(c)
}

func setComplex(v reflect.Value, re, im float64) { v.SetComplex(complex(re, im)) }

func complex128Ptr() any { return (*complex128)(nil) }

func complexSamples() []any {
	return []any{complex64(0i), complex128(0i), []complex64(nil), []complex128(nil)}
}
""")
