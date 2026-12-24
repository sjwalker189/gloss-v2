#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Compiles ui/lib/gui/shaders/gloss.glsl to the SPIR-V the Vulkan
# renderer embeds (shaders/*.spv), with glslang in a container.
set -e
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
docker build -q --platform linux/arm64 -t gloss-fonts:arm64 "$here" >/dev/null
docker build -q --platform linux/arm64 --build-arg ARCH=arm64 -t gloss-vulkan:arm64 "$here/vulkan" >/dev/null
docker run --rm --platform linux/arm64 -v "$root/ui/lib/gui/shaders":/s -w /s gloss-vulkan:arm64 sh -c '
set -e
c() { glslangValidator -V --target-env vulkan1.0 -S "$1" -D"$2" $3 gloss.glsl -o "$4.spv" >/dev/null || glslangValidator -V --target-env vulkan1.0 -S "$1" -D"$2" $3 gloss.glsl -o "$4.spv"; }
c vert VMAIN "" vmain
c frag FMAIN "" fmain
c frag FMAIN -DSPECIAL fmain_special
c frag FCOMPOSITE "" fcomposite
c frag FBACKDROP "" fbackdrop
c frag FBLUR "" fblur
ls -l *.spv'
