#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-cmd.sh runs every end-to-end test of the gloss command: the ones
# the package tests run (cmd/glossc/build's TestCmd..., which run the
# installed bin/gloss in directories and caches of their own), and with
# them the parts too slow for every push: the programs of the other
# systems, and building everything again.
#
#	scripts/check-cmd.sh          # all of them, once (about a minute)
#	scripts/check-cmd.sh -soak    # and gloss watch's ten times over, to
#	                              # find a test that fails only sometimes
#
# It needs the toolchain of this checkout installed (scripts/install.sh)
# and uses no network. It exits with 1 if a test fails.

set -eo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
if [ ! -x "$root/bin/gloss" ]; then
	echo "check-cmd.sh: no bin/gloss in $root: run scripts/install.sh" >&2
	exit 2
fi
GLOSS_CMD_TESTS=all gloss test -run '^TestCmd' cmd/glossc/build
if [ "$1" = -soak ]; then
	gloss test -run '^TestCmdWatch' -count 10 -timeout 30m cmd/glossc/build
fi
