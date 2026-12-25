// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

document.querySelectorAll("table.trace").forEach(function (table) {
	var rows = table.tBodies[0].rows, heads = table.tHead.rows[0].cells, at = -1;
	if (rows.length < 3) return;
	var bar = document.createElement("div");
	bar.className = "step";
	var back = document.createElement("button"), on = document.createElement("button"), said = document.createElement("span");
	back.textContent = "Back";
	on.textContent = "Step";
	said.setAttribute("aria-live", "polite");
	function go(to) {
		if (at >= 0) rows[at].className = "";
		at = to;
		if (at >= 0) rows[at].className = "now";
		back.disabled = at < 0;
		on.disabled = at === rows.length - 1;
		var words = at < 0 ? rows.length + " steps" : "Step " + (at + 1) + " of " + rows.length + ": ";
		// The state, which a narrow screen may not show beside the row.
		for (var i = 1; at >= 0 && i < heads.length - 1; i++) {
			words += (i > 1 ? ", " + heads[i].textContent + " " : "") + rows[at].cells[i].textContent;
		}
		said.textContent = words;
	}
	back.onclick = function () { go(at - 1); };
	on.onclick = function () { go(at + 1); };
	bar.append(back, on, said);
	table.parentNode.before(bar);
	go(-1);
});
