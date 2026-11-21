#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# goequiv.bash checks that the Gloss toolchain compiles Go code exactly as
# the upstream Go toolchain it is based on: the assembly listings of the
# given packages (default: a representative set) must be identical.
#
# Usage: STOCK_GOROOT=/path/to/go1.27 misc/gloss/goequiv.bash [packages]

set -euo pipefail

: "${STOCK_GOROOT:?set STOCK_GOROOT to an upstream Go installation of the same version}"
GLOSS_GOROOT="$(cd "$(dirname "$0")/../.." && pwd)"
pkgs=("$@")
if [ ${#pkgs[@]} -eq 0 ]; then
	pkgs=(strings sort encoding/json net/http fmt go/types)
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

status=0
for p in "${pkgs[@]}"; do
	n="${p//\//_}"
	GOROOT="$STOCK_GOROOT" "$STOCK_GOROOT/bin/go" build -a -gcflags="$p=-S" "$p" 2>&1 | sed "s#$STOCK_GOROOT#GOROOT#g" >"$tmp/$n.stock"
	GOROOT="$GLOSS_GOROOT" "$GLOSS_GOROOT/bin/go" build -a -gcflags="$p=-S" "$p" 2>&1 | sed "s#$GLOSS_GOROOT#GOROOT#g" >"$tmp/$n.gloss"
	if cmp -s "$tmp/$n.stock" "$tmp/$n.gloss"; then
		echo "ok   $p ($(wc -l <"$tmp/$n.gloss") lines)"
	else
		echo "FAIL $p: assembly differs"
		diff "$tmp/$n.stock" "$tmp/$n.gloss" | head -20
		status=1
	fi
done
exit $status
