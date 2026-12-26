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

// The page's own line in the contents is in view.
document.querySelectorAll(".side a[aria-current]").forEach(function (a) {
	var nav = a.closest("nav");
	if (a.offsetTop + a.offsetHeight > nav.clientHeight) nav.scrollTop = a.offsetTop - nav.clientHeight / 2;
});

// The tables made from the source: a row's first cell is a link to it,
// and one box narrows all of a page's.
(function () {
	var tables = Array.prototype.slice.call(document.querySelectorAll("table.rows"));
	var rows = [];
	tables.forEach(function (t) { rows.push.apply(rows, t.tBodies[0].rows); });
	rows.forEach(function (r) {
		var cell = r.cells[0], a = document.createElement("a");
		if (!r.id || cell.querySelector("a")) return;
		a.href = "#" + r.id;
		a.className = "own";
		a.append.apply(a, cell.childNodes);
		cell.append(a);
	});
	if (rows.length < 20) return;
	var bar = document.createElement("div"), box = document.createElement("input"), said = document.createElement("span");
	var words = null, wait = 0;
	bar.className = "filter";
	box.type = "search";
	box.placeholder = "Only rows with\u2026";
	box.setAttribute("aria-label", "Show only the rows with this text");
	said.setAttribute("aria-live", "polite");
	said.className = "count";
	function narrow() {
		var parts = box.value.toLowerCase().split(/\s+/).filter(Boolean), n = 0;
		if (!words) words = rows.map(function (r) { return r.textContent.toLowerCase(); });
		rows.forEach(function (r, i) {
			var on = parts.every(function (p) { return words[i].indexOf(p) >= 0; });
			r.hidden = !on;
			if (on) n++;
		});
		tables.forEach(function (t) {
			var none = !Array.prototype.some.call(t.tBodies[0].rows, function (r) { return !r.hidden; });
			t.parentNode.hidden = none;
			var h = t.parentNode.previousElementSibling;
			if (h && h.tagName === "H3") h.hidden = none;
		});
		said.textContent = parts.length ? n + " of " + rows.length : rows.length + " rows";
	}
	box.oninput = function () { clearTimeout(wait); wait = setTimeout(narrow, 80); };
	said.textContent = rows.length + " rows";
	bar.append(box, said);
	var first = tables[0].parentNode, before = first.previousElementSibling;
	if (before && before.tagName === "H3") first = before;
	first.before(bar);
	// A link to a row that is hidden shows it.
	window.addEventListener("hashchange", function () {
		var r = document.getElementById(decodeURIComponent(location.hash.slice(1)));
		if (r && r.hidden) { box.value = ""; narrow(); r.scrollIntoView(); }
	});
})();

// The search over titles, headings, terms and the rows of tables. Its
// two indexes are scripts of their own, loaded when a reader goes to the
// box and when three letters are typed: a page opened from a file may
// load scripts and nothing else.
document.querySelectorAll(".find").forEach(function (place) {
	var box = document.createElement("input"), list = document.createElement("ul"), said = document.createElement("span");
	box.type = "search";
	box.placeholder = "Search titles, terms, rows";
	box.setAttribute("aria-label", "Search the titles, headings, terms and table rows of the site");
	list.className = "found";
	said.className = "count";
	said.setAttribute("aria-live", "polite");
	place.append(box, said, list);
	function get(file, then) {
		var s = document.createElement("script");
		s.src = file;
		s.onload = then;
		document.head.append(s);
	}
	function load(then) {
		if (window.siteIndex) return then();
		get("search.js", then);
	}
	function rank(text, parts) {
		var t = text.toLowerCase(), whole = parts.join(" ");
		if (!parts.every(function (p) { return t.indexOf(p) >= 0; })) return 0;
		return t === whole ? 4 : t.indexOf(whole) === 0 ? 3 : (" " + t).indexOf(" " + whole) >= 0 ? 2 : 1;
	}
	// The address of a row, as the generator makes it (anchorId).
	function rowId(table, key) {
		return table + "." + key.replace(/[\x00-\x7f]/g, function (c) {
			return /[A-Za-z0-9_.-]/.test(c) ? c : "_" + (c < "\x10" ? "0" : "") + c.charCodeAt(0).toString(16);
		});
	}
	// How well a name fits: it is what is typed, begins with it, or has it
	// where a word begins.
	function fits(name, word) {
		var n = name.toLowerCase(), at = n.indexOf(word);
		if (n === word) return 13;
		for (; at > 0; at = n.indexOf(word, at + 1)) if (!/[a-z0-9]/.test(word[0]) || !/[a-z0-9]/.test(n[at - 1])) return 2;
		return at === 0 ? 5 : 0;
	}
	// The rows by their names: the key, and after a tab what the row shows
	// if that is something else. Their list is large, and comes with the
	// third letter.
	function findRows(word, hits) {
		window.siteRows.forEach(function (t) {
			if (typeof t[4] === "string") t[4] = t[4].split("\n");
			t[4].forEach(function (row) {
				var names = row.split("\t"), r = Math.max.apply(null, names.map(function (n) { return fits(n, word); }));
				if (r) hits.push([r, names[names.length - 1], t[1] + ".html#" + rowId(t[0], names[0]), "row of " + t[3]]);
			});
		});
	}
	function find() {
		var typed = box.value.trim().toLowerCase();
		if (typed.length < 3 || window.siteRows) return show();
		show();
		get("rows.js", function () { if (box.value.trim().toLowerCase() === typed) show(); });
	}
	function show() {
		var parts = box.value.toLowerCase().split(/\s+/).filter(Boolean), hits = [];
		list.textContent = "";
		said.textContent = "";
		if (!parts.length) return;
		window.siteIndex.pages.forEach(function (p) {
			var where = p[2] + (p[3] ? ", " + p[3] : ""), r = p[3] && p[3].toLowerCase() === parts[0] ? 5 : rank(p[1], parts);
			if (r) hits.push([r * 3 + 1, p[1], p[0] + ".html", where]);
			p[4].forEach(function (h) {
				var r = rank(h[1], parts);
				if (r) hits.push([r * 3, h[1], p[0] + ".html#" + h[0], p[1]]);
			});
		});
		window.siteIndex.terms.forEach(function (t) {
			var r = Math.max(rank(t[1], parts), t[2] ? Math.max.apply(null, t[2].split(", ").map(function (a) { return rank(a, parts); })) : 0);
			if (r) hits.push([r * 3 + 2, t[1], "glossary.html#" + t[0], t[3]]);
		});
		if (window.siteRows && parts.join(" ").length > 2) findRows(parts.join(" "), hits);
		// (Of two that fit alike, the shorter is nearer to what is typed.)
		hits.sort(function (a, b) { return b[0] - a[0] || a[1].length - b[1].length; });
		said.textContent = hits.length === 0 ? "Nothing found" : hits.length > 24 ? "The first 24 of " + hits.length : hits.length + " found";
		hits.slice(0, 24).forEach(function (h) {
			var li = document.createElement("li"), a = document.createElement("a"), s = document.createElement("span");
			a.textContent = h[1];
			a.href = h[2];
			s.textContent = h[3];
			li.append(a, s);
			list.append(li);
		});
	}
	box.onfocus = function () { load(function () {}); };
	box.oninput = function () { load(find); };
	box.onkeydown = function (e) {
		if (e.key === "Escape") { box.value = ""; find(); }
		if (e.key === "Enter" && list.querySelector("a")) location.href = list.querySelector("a").href;
	};
});
document.addEventListener("keydown", function (e) {
	if (e.key !== "/" || e.ctrlKey || e.metaKey || /^(INPUT|TEXTAREA)$/.test(document.activeElement.tagName)) return;
	document.querySelectorAll(".find input").forEach(function (box) {
		if (box.offsetParent) { e.preventDefault(); box.focus(); }
	});
});
