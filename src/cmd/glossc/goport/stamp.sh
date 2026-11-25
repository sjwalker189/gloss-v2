#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# stamp.sh prints a hash of what the translations in cmd/glossc/goport
# are made from: the Go sources of the compiler, assembler, linker and go
# command, and glosstool.
# port.sh records it in SOURCES; install.sh installs glossc only if the
# translations are current.
set -euo pipefail
: "${GOROOT:?set GOROOT to the Gloss tree}"
cd "$GOROOT/src/cmd"
find compile/internal internal compile/glosstool asm link go -name '*.go' ! -name '*_test.go' -print0 |
	sort -z | xargs -0 shasum -a 256 | shasum -a 256 | cut -d' ' -f1
