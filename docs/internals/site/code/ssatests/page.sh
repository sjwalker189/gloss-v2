#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# page.sh DUMP...: a page of HTML with the dumps side by side
cat <<'END'
<!doctype html><meta charset="utf-8"><title>SSA</title>
<style>td { vertical-align: top } i { font-style: normal }
.on { background: gold }</style>
<table><tr>
END
for f in "$@"; do
	echo "<td><h2>$f</h2><pre>"
	sed -e 's/&/\&amp;/g' -e 's/</\&lt;/g' \
		-e 's/\([^a-zA-Z0-9_]\)\([vb][0-9][0-9]*\)/\1<i class="\2">\2<\/i>/g' "$f"
	echo '</pre></td>'
done
cat <<'END'
</tr></table><script>
onclick = e => {
	const name = e.target.className.split(' ')[0];
	if (!/^[vb]\d+$/.test(name)) return;
	for (const x of document.getElementsByClassName(name))
		x.classList.toggle('on');
};
</script>
END
