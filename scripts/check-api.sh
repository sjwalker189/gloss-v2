#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-api.sh holds the tree to the API docs/compatibility.md promises:
# every pub name of gloss/std, the prelude and the names the compiler
# predeclares, with the types of internal packages that they re-export
# (json.Value is internal/codec's, the prelude's Option the runtime's).
# glosstool api lists them from the source, one declaration to a line,
# for every platform Gloss ships on whatever machine this runs on, and
# the listing is compared with the recorded one in api/:
#
#	api/1.0.txt     the API of 1.0: no line of it is removed or changed
#	api/next.txt    what has been added since, promised from the next
#	                minor release on
#	api/except.txt  recorded lines no longer held to, each with its reason
#
#	scripts/check-api.sh           # compare; fail on any difference
#	scripts/check-api.sh -record   # write what is added into api/next.txt
#	scripts/check-api.sh -freeze   # write api/1.0.txt anew, until v1.0.0 is tagged
#	scripts/check-api.sh -list     # print the tree's listing
#
# A line removed or changed fails, and so does a line added that is not
# recorded: an addition is promised for good, so it is made on purpose,
# with -record, and shows in the change that makes it. It takes about a
# second, and wants the tree's toolchain installed (scripts/install.sh).

set -eo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
# (The listing is of every platform: the target set here must not
# matter, and this keeps it from mattering to the build of the tool.)
unset GLOSS_OS GLOSS_ARCH

# What the promise covers. gloss/sys and gloss/ui are not in it. An
# internal package is no other tree's to import, but a type of one that
# a promised package re-exports or names is promised with its variants,
# fields and methods, so it is listed here by name: the prelude's
# Option, Result and ContextError are the runtime's internal/core's;
# the Value, Error and DecodeError of json, toml, csv, url and codec,
# and the Step of json's Parser, are internal/codec's; crypto/hash's
# Hash is crypto/internal/hashing's. -closed makes the listing fail
# when a promised declaration names a type that no listed one declares,
# so the next such type cannot be left out.
dirs=(
	std/lib/...
	prelude/lib
	runtime/lib/internal/core:Option,Result,ContextError
	std/lib/internal/codec:Value,Error,Step
	std/lib/crypto/internal/hashing:Hash
)
api=(gloss tool glosstool api -builtin -closed)

frozen=api/1.0.txt
next=api/next.txt
except=api/except.txt

case "$1" in
"")
	if ! "${api[@]}" -check "$frozen,$next" -except "$except" "${dirs[@]}"; then
		cat >&2 <<-'MSG'

			check-api.sh: the pub API differs from the one recorded in api/.
			  removed or changed: docs/compatibility.md promises that a program
			    written for Gloss 1.0 goes on compiling, so put the declaration
			    back as it was (a replacement is added beside it, and the old
			    name marked @deprecated("use x")).
			  added: record it on purpose with scripts/check-api.sh -record
			    and commit api/next.txt with the change.
			See "Holding to it" in docs/compatibility.md.
		MSG
		exit 1
	fi
	echo "check-api.sh: ok: the pub API is the recorded one ($(grep -cv -e '^#' -e '^$' "$frozen") lines of 1.0, $(grep -cv -e '^#' -e '^$' "$next" || true) added since)"
	;;
-record)
	"${api[@]}" -check "$frozen,$next" -except "$except" -record "$next" "${dirs[@]}"
	;;
-freeze)
	if git rev-parse -q --verify refs/tags/v1.0.0 >/dev/null; then
		echo "check-api.sh: v1.0.0 is tagged: api/1.0.txt is what it promised, and stays as it is" >&2
		exit 1
	fi
	{
		cat <<-'HEAD'
			# The pub API of Gloss 1.0, which docs/compatibility.md promises: one
			# declaration to a line, as glosstool api lists gloss/std, the prelude
			# and the predeclared names. scripts/check-api.sh fails if the tree
			# lacks a line of it or has one that says something else.
			#
			# Written by scripts/check-api.sh -freeze, which stops working when
			# v1.0.0 is tagged. Not edited by hand: from then on additions go to
			# next.txt, and a line that must go to except.txt.

		HEAD
		"${api[@]}" "${dirs[@]}"
	} >"$frozen.tmp"
	mv "$frozen.tmp" "$frozen"
	# What had been added is now part of it.
	sed -n '/^#/p' "$next" >"$next.tmp"
	mv "$next.tmp" "$next"
	echo "check-api.sh: wrote $frozen ($(grep -cv -e '^#' -e '^$' "$frozen") lines)"
	;;
-list)
	"${api[@]}" "${dirs[@]}"
	;;
*)
	echo "usage: check-api.sh [-record | -freeze | -list]" >&2
	exit 2
	;;
esac
