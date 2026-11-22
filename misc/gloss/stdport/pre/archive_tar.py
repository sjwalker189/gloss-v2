# Pre-port edits of Go's archive/tar: the anonymous structs that hide a
# reader's WriteTo and a writer's ReadFrom are named types, which Gloss
# can give the forwarding methods of their embedded interfaces.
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

edit("writer.go", "struct{ io.Writer }{", "writerOnly{", 2)
edit("reader.go", "struct{ io.Reader }{", "readerOnly{", 2)
(out / "only.go").write_text("""// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tar

import "io"

// readerOnly hides the WriteTo method of a Reader.
type readerOnly struct{ io.Reader }

// writerOnly hides the ReadFrom method of a Writer.
type writerOnly struct{ io.Writer }
""")
