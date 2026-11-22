# Post-port edits of the Gloss hash/crc32: the slicing tables' first table
# is used in place, and Go's hardware CRC32 comes from gloss/sys.
import pathlib, sys

d = pathlib.Path(sys.argv[1])

def edit(name, old, new, count=1):
    f = d / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

edit("crc32_generic.gl", "	simplePopulateTable(poly, &t[0])", "	t[0] = simpleMakeTable(poly).get()")
edit("crc32_generic.gl", "	return simpleUpdate(crc_, &tab[0], p_)", """	crc_ = ^crc_
	for _, v := range p_ {
		crc_ = tab[0][byte(crc_)^v] ^ (crc_ >> 8)
	}
	return ^crc_""")
(d / "crc32_otherarch.gl").unlink()
(d / "arch.gl").write_text('''// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package crc32

import "gloss/sys"

// Go computes CRC32 with the machine's instructions on these
// architectures; gloss/sys provides that, and elsewhere the slicing-by-8
// code here runs.

const haveArch = sys.goarch == "amd64" || sys.goarch == "arm64" || sys.goarch == "ppc64le" || sys.goarch == "s390x" || sys.goarch == "loong64"

fn archAvailableIEEE() bool                    { return haveArch }
fn archInitIEEE()                              {}
fn archUpdateIEEE(crc uint32, p []byte) uint32 { return sys.crc32UpdateIEEE(crc, p) }

fn archAvailableCastagnoli() bool                    { return haveArch }
fn archInitCastagnoli()                              {}
fn archUpdateCastagnoli(crc uint32, p []byte) uint32 { return sys.crc32UpdateCastagnoli(crc, p) }
''')
