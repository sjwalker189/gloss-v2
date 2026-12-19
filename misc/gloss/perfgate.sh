#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# perfgate.sh runs the two performance gates against the release that
# misc/gloss/perf/anchor pins, with the anchor's limits: compile time
# (misc/gloss/compiletime.sh) and the speed of built programs
# (misc/gloss/runtime.sh). It fetches the pinned release
# (misc/gloss/fetch-bootstrap.sh) when the cache doesn't have it.
#
#	misc/gloss/perfgate.sh [compile|runtime]
set -euo pipefail
root=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
# shellcheck source=/dev/null
. "$root/misc/gloss/perf/anchor"
dir=$(GLOSS_BOOTSTRAP_TAG=$pin "$root/misc/gloss/fetch-bootstrap.sh")
which=${1:-all}
status=0
if [ "$which" = all ] || [ "$which" = compile ]; then
	bash "$root/misc/gloss/compiletime.sh" -max "$compile_max" -spent "$compile_spent" "$dir" || status=1
fi
if [ "$which" = all ] || [ "$which" = runtime ]; then
	# The anchor's allowances for this platform: runtime_allow_linux_amd64.
	case $(uname -m) in
	x86_64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) arch=$(uname -m) ;;
	esac
	allow=runtime_allow_$(uname -s | tr '[:upper:]' '[:lower:]')_$arch
	bash "$root/misc/gloss/runtime.sh" -max "$runtime_max" -each "$runtime_each" -allow "${!allow:-}" -spent "$runtime_spent" "$dir" "$pin" || status=1
fi
exit $status
