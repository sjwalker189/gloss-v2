# Pre-port edits of Go's net/http (in Go, so Go's compiler checks them):
# the anonymous structs that combine interfaces are named types, which
# Gloss can give the forwarding methods of their embedded interfaces.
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

edit("response.go", """			r1.Body = struct {
				io.Reader
				io.Closer
			}{""", """			r1.Body = readerCloser{""")
edit("transfer.go", """var nopCloserWriterToType = reflect.TypeOf(io.NopCloser(struct {
	io.Reader
	io.WriterTo
}{}))""", """var nopCloserWriterToType = reflect.TypeOf(io.NopCloser(readerWriterTo{}))""")
(out / "gloss_combined.go").write_text("""// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package http

import "io"

// readerCloser is a Reader and a separate Closer.
type readerCloser struct {
	io.Reader
	io.Closer
}

// readerWriterTo is a Reader and a WriterTo, for NopCloser's type that
// keeps WriteTo.
type readerWriterTo struct {
	io.Reader
	io.WriterTo
}
""")
