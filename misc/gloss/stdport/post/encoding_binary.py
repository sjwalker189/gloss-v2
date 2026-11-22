# Post-port edits of the Gloss encoding/binary: NativeEndian forwards to
# the machine's byte order (Gloss has no embedding to promote methods);
# Gloss has no complex numbers.
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])
for f in d.glob("native_endian_*.gl"):
    f.unlink()

methods = [("uint16", "b []byte", "uint16", "b"), ("putUint16", "b []byte, v uint16", "", "b, v"),
           ("appendUint16", "b []byte, v uint16", "[]byte", "b, v"), ("uint32", "b []byte", "uint32", "b"),
           ("putUint32", "b []byte, v uint32", "", "b, v"), ("appendUint32", "b []byte, v uint32", "[]byte", "b, v"),
           ("uint64", "b []byte", "uint64", "b"), ("putUint64", "b []byte, v uint64", "", "b, v"),
           ("appendUint64", "b []byte, v uint64", "[]byte", "b, v")]
out = ['''// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package binary

import "gloss/sys"

// A NativeEndianImpl is the machine's byte order: its methods are those of
// bigEndian or littleEndian (the choice is a constant, which the compiler
// folds).
type NativeEndianImpl struct{}

// nativeEndian is the native-endian implementation of ByteOrder and
// AppendByteOrder.
pub var nativeEndian NativeEndianImpl
''']
for name, params, res, args in methods:
    ret = "return " if res else ""
    out.append(f'''
pub fn (NativeEndianImpl) {name}({params}) {res} {{
	if sys.bigEndian {{
		{ret}bigEndian.{name}({args})
	}} else {{
		{ret}littleEndian.{name}({args})
	}}
}}
''')
(d / "native_endian.gl").write_text("".join(out).replace(") {\n\tif", ") {\n\tif").replace("bool)  {", "bool) {").replace(")  {", ") {"))

f = d / "binary.gl"
s = f.read_text()
s = s.replace(", reflect.complex64, reflect.complex128:", ":")
for _ in range(2):
    s = re.sub(r"\n\tcase reflect\.complex(64|128):\n(\t\t.*\n|\t\t\t.*\n)+?(?=\t(case|\}|default))", "\n", s)
f.write_text(s)
