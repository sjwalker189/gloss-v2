title: The tables of the package unicode, given by a program
tab: Made: Unicode tables
chapter: R.36
place: 2
need: Reference. The program is run by the site's check, and its output is compared with the file of the runtime.
search: A program in Gloss that writes the tables of the package unicode from five files of the Unicode Character Database: categories, scripts, properties, upper and lower case, and which characters are equal when case does not count.

The largest table of the runtime says of every character whether it is a letter, a digit or a space, what its upper case is, and to which script it belongs. The facts are Unicode's: they are in text files at `https://www.unicode.org/Public/17.0.0/ucd/`, and five of them are enough. This program turns them into `runtime/lib/unicode/tables.gl`. The library's `std/lib/unicode/tables.gl` has the same tables, with a few names written in another way.

```text
curl -O https://www.unicode.org/Public/17.0.0/ucd/UnicodeData.txt
```

| File | Lines used | What is taken | SHA-256 |
| --- | --- | --- | --- |
| `UnicodeData.txt` | all; fields are split by `;` | 0: the character, 2: its category, 12, 13, 14: its upper, lower and title case | `2e1efc1dcb59c575eedf5ccae60f95229f706ee6d031835247d843c11d96470c` |
| `CaseFolding.txt` | those with C or S in field 1 | 0: a character, 2: what it becomes when case does not count | `ff8d8fefbf123574205085d6714c36149eb946d717a0c585c27f0f4ef58c4183` |
| `PropertyValueAliases.txt` | those with `gc` in field 0 | 1: a category, 2 and more: its other names | `64e9a5f76f7a1e8b5a47d6a1f9a26522a251208f5276bdfa1559dac7cf2e827a` |
| `Scripts.txt` | all | 0: a range of characters, 1: their script | `9f5e50d3abaee7d6ce09480f325c706f485ae3240912527e651954d2d6b035bf` |
| `PropList.txt` | all | 0: a range, 1: their property; the version, in the first line | `130dcddcaadaf071008bdfce1e7743e04fdfbc910886f017d9f9ac931d8c64dd` |

## Reading the files

The database has a line for each character, but for the large blocks of Chinese, Korean and private characters only one for the first and one for the last.

```file made/ucd.gl | What is read, and how.
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Prints the tables of the package unicode from five files of the Unicode
// Character Database, which are in the directory that it is given.

import std.fmt;
import std.fs;
import std.os;
import std.text;

const lastChar = 0x10ffff;

// A Char is what UnicodeData.txt and CaseFolding.txt say of a character;
// 0 is a mapping that they do not have.
struct Char {
	category: string = "", // "" if there is no such character
	upper: int = 0,
	lower: int = 0,
	title: int = 0,
	fold: int = 0,
}

// A Data is all that the tables need. Scripts and properties are lists of
// characters, in their order.
struct Data {
	version: string,
	chars: List<Char>,
	aliases: Map<string, string>,
	scripts: Map<string, List<int>>,
	properties: Map<string, List<int>>,
}

fn hex(s: string) int {
	return if s == "" { 0 } else { int.parse(s, 16).unwrap(-1) };
}

// fields is the lines of a file, less their comments, cut at each ;.
fn fields(file: string) List<List<string>> {
	var out: List<List<string>> = [];
	for l in fs.readText(file).expect(file).lines() {
		val data = l.cut("#").unwrap((l, "")).0;
		if data.trim() != "" {
			out.push(data.split(";").map(f => f.trim()).collect());
		}
	}
	return out;
}

// ranges reads a file whose lines are 0041..005A ; Name.
fn ranges(file: string) Map<string, List<int>> {
	var out: Map<string, List<int>> = {};
	for f in fields(file) {
		val first, last = f[0].cut("..").unwrap((f[0], f[0]));
		var all = out.get(f[1]).unwrap([]);
		for var c = hex(first); c <= hex(last); c++ {
			all.push(c);
		}
		out[f[1]] = all;
	}
	for _, all in out {
		all.sort();
	}
	return out;
}

fn read(dir: string) Data {
	var chars: List<Char> = [];
	for _ in lastChar + 1 {
		chars.push(Char());
	}
	var first = 0;
	for f in fields(fs.join(dir, "UnicodeData.txt")) {
		val c = hex(f[0]);
		// A line whose name ends so stands for all characters up to the
		// one of the next line.
		if f[1].endsWith(", First>") {
			first = c;
			continue;
		}
		for var i = if f[1].endsWith(", Last>") { first } else { c }; i <= c; i++ {
			chars[i] = Char(category: f[2], upper: hex(f[12]), lower: hex(f[13]), title: hex(f[14]));
		}
	}
	for f in fields(fs.join(dir, "CaseFolding.txt")) {
		if f[1] == "C" || f[1] == "S" {
			chars[hex(f[0])].fold = hex(f[2]);
		}
	}
	var aliases: Map<string, string> = {};
	for f in fields(fs.join(dir, "PropertyValueAliases.txt")) {
		if f[0] == "gc" {
			for name in f[2:] {
				aliases[name] = f[1];
			}
		}
	}
	val head = fs.readText(fs.join(dir, "PropList.txt")).expect("PropList.txt");
	val version = head.trimPrefix("# PropList-").cut(".txt").unwrap(("", "")).0;
	return Data(version: version, chars: chars, aliases: aliases, scripts: ranges(fs.join(dir, "Scripts.txt")), properties: ranges(fs.join(dir, "PropList.txt")));
}
```

## Ranges

A set of characters is a list of ranges, each with its first, its last and a step: in the Latin alphabets beyond ASCII upper and lower case take turns, so a step of 2 puts a hundred capital letters into one range. The rule is greedy: a range takes in the next character if the step stays the same, and a range of one takes any. A shorter list exists for some sets, and the file does not have it.

Characters up to 0xffff are in ranges of 6 bytes, and the others in ranges of 12.

```file made/ucd.gl | A set as ranges, and lists of names with their columns set as `gloss fmt` sets them.
// Counts for the comment at the end.
struct Counts {
	short: int = 0,
	long: int = 0,
}

// table prints a RangeTable of the characters, which are in order. Each
// range takes in the next character while the step stays the same, and
// what is above 0xffff has ranges of its own.
fn table(name: string, chars: List<int>, counts: *Counts) {
	var short, long: List<(int, int, int)> = [], [];
	for c in chars {
		val list = if c <= 0xffff { &short } else { &long };
		val n = len(*list);
		if n > 0 {
			val first, last, step = (*list)[n - 1];
			if first == last || c - last == step {
				(*list)[n - 1] = (first, c, c - last);
				continue;
			}
		}
		list.push((c, c, 1));
	}
	fmt.println(`
var ${name} = &RangeTable(`);
	for part in [("16", short, 4), ("32", long, 5)] {
		if len(part.1) == 0 {
			if part.0 == "16" {
				fmt.println("\tR16: List<Range16>([]),");
			}
			continue;
		}
		fmt.println(`	R${part.0}: List<Range${part.0}>([`);
		for r in part.1 {
			fmt.printf("\t\tRange%s(0x%0*x, 0x%0*x, %d),\n", part.0, part.2, r.0, part.2, r.1, r.2);
		}
		fmt.println("\t]),");
	}
	// How many of the ranges end below 0x100: a search can leave them out
	// for any other character.
	val latin = len(short.filter(r => r.1 <= 0xff).collect());
	if latin > 0 {
		fmt.println(`	LatinOffset: ${latin},`);
	}
	fmt.println(");");
	counts.short += len(short);
	counts.long += len(long);
}

fn widest(words: List<string>) int {
	return words.reduce((n, w) => max(n, len(w)), 0);
}

// names prints a map from names to other names, with the values in a
// column.
fn names(head: string, pairs: List<(string, string)>) {
	fmt.println("\n" + head + "({");
	val wide = widest(pairs.map(p => p.0).collect());
	for p in pairs {
		fmt.println(`	"${p.0}":${" ".repeat(wide - len(p.0) + 1)}${p.1},`);
	}
	fmt.println("});");
}

// A Named is a line of a group of variables: Lu = _Lu; // what it is.
struct Named {
	name: string,
	from: string,
	says: string,
}

// variables prints such a group. The comments of lines that follow one
// another stand in a column.
fn variables(list: List<Named>) {
	fmt.println("\n// These variables have type *RangeTable.\nvar (");
	val wide = widest(list.map(v => v.name).collect());
	for i, v in list {
		var column = 0;
		for var k = i; k < len(list) && list[k].says != ""; k++ {
			column = max(column, len(list[k].from));
		}
		for var k = i; k >= 0 && list[k].says != ""; k-- {
			column = max(column, len(list[k].from));
		}
		val start = `	${v.name}${" ".repeat(wide - len(v.name))} = _${v.from};`;
		fmt.println(if v.says == "" { start } else { `${start}${" ".repeat(column - len(v.from))} // ${v.says}` });
	}
	fmt.println(")");
}
```

## Categories, scripts and properties

Unicode gives each character one of 30 categories of two letters, and the first letter alone is the name of a larger set. `LC` is one more: the letters that have a case.

```file made/ucd.gl | The names of the categories in words.
const describes: Map<string, string> = {
	"Cc": "Other, control",
	"Cf": "Other, format",
	"Cn": "Other, not assigned",
	"Co": "Other, private use",
	"Cs": "Other, surrogate",
	"LC": "Letter, cased: Ll | Lt | Lu",
	"Ll": "Letter, lowercase",
	"Lm": "Letter, modifier",
	"Lo": "Letter, other",
	"Lt": "Letter, titlecase",
	"Lu": "Letter, uppercase",
	"Mc": "Mark, spacing combining",
	"Me": "Mark, enclosing",
	"Mn": "Mark, nonspacing",
	"Nd": "Number, decimal digit",
	"Nl": "Number, letter",
	"No": "Number, other",
	"Pc": "Punctuation, connector",
	"Pd": "Punctuation, dash",
	"Pe": "Punctuation, close",
	"Pf": "Punctuation, final quote",
	"Pi": "Punctuation, initial quote",
	"Po": "Punctuation, other",
	"Ps": "Punctuation, open",
	"Sc": "Symbol, currency",
	"Sk": "Symbol, modifier",
	"Sm": "Symbol, math",
	"So": "Symbol, other",
	"Zl": "Separator, line",
	"Zp": "Separator, paragraph",
	"Zs": "Separator, space",
};

// The variables with a name of their own, before those with the name of
// the category.
const wordy: Map<string, (string, string)> = {
	"C":  ("Other", "Other/C is the set of Unicode control, special, and unassigned code points, category C."),
	"L":  ("Letter", "Letter/L is the set of Unicode letters, category L."),
	"M":  ("Mark", "Mark/M is the set of Unicode mark characters, category M."),
	"N":  ("Number", "Number/N is the set of Unicode number characters, category N."),
	"P":  ("Punct", "Punct/P is the set of Unicode punctuation characters, category P."),
	"S":  ("Symbol", "Symbol/S is the set of Unicode symbol characters, category S."),
	"Z":  ("Space", "Space/Z is the set of Unicode space characters, category Z."),
	"Ll": ("Lower", "Lower is the set of Unicode lower case letters."),
	"Lt": ("Title", "Title is the set of Unicode title case letters."),
	"Lu": ("Upper", "Upper is the set of Unicode upper case letters."),
	"Nd": ("Digit", "Digit is the set of Unicode characters with the \"decimal digit\" property."),
};
```

```file made/ucd.gl | The three kinds of sets.
// categories gives the characters of each: of the 30 of the database, of
// those that begin with one letter, and of LC.
fn categories(d: Data) Map<string, List<int>> {
	var out: Map<string, List<int>> = {"LC": []};
	val add = (name: string, c: int) => {
		var all = out.get(name).unwrap([]);
		all.push(c);
		out[name] = all;
	};
	for c, x in d.chars {
		val name = if x.category == "" { "Cn" } else { x.category };
		add(name, c);
		add(name[:1], c);
		if ["Ll", "Lt", "Lu"].contains(name) {
			add("LC", c);
		}
	}
	return out;
}

fn sortedNames(m: Map<string, List<int>>) List<string> {
	return m.keys().collect().sortedBy(text.compare);
}

fn printCategories(d: Data, all: Map<string, List<int>>, counts: *Counts) {
	val list = sortedNames(all);
	names("// Categories is the set of Unicode category tables.\nvar Categories = Map<string, *RangeTable>", list.map(n => (n, n)).collect());
	names("// CategoryAliases maps category aliases to standard category names.\nvar CategoryAliases = Map<string, string>", d.aliases.keys().collect().sortedBy(text.compare).map(a => (a, `"${d.aliases[a]}"`)).collect());
	// The variables of a category stand together, and the categories in
	// the order of the first names.
	var groups: List<List<Named>> = [];
	for n in list {
		table("_" + n, all[n], counts);
		var group: List<Named> = [];
		if val Some((name, says)) = wordy.get(n) {
			group.push(Named(name: name, from: n, says: says));
		}
		group.push(Named(name: n, from: n, says: if len(n) == 1 { "" } else { `${n} is the set of Unicode characters in category ${n} (${describes[n]}).` }));
		groups.push(group);
	}
	var out: List<Named> = [];
	for g in groups.sortedBy((a, b) => text.compare(a[0].name, b[0].name)) {
		out.push(...g);
	}
	variables(out);
}

fn printSets(what: string, kind: string, all: Map<string, List<int>>, counts: *Counts) {
	var pairs: List<(string, string)> = [];
	var vars: List<Named> = [];
	val list = sortedNames(all);
	for n in list {
		pairs.push((n, n));
		vars.push(Named(name: n, from: n, says: `${n} is the set of Unicode characters ${if what == "script" { "in script" } else { "with property" }} ${n}.`));
		if n == "Sentence_Terminal" {
			// An older name.
			pairs.push(("STerm", n));
			vars.push(Named(name: "STerm", from: n, says: "STerm is an alias for Sentence_Terminal."));
		}
	}
	names(`// ${kind} is the set of Unicode ${what} tables.
var ${kind} = Map<string, *RangeTable>`, pairs);
	for n in list {
		table("_" + n, all[n], counts);
	}
	variables(vars.sortedBy((a, b) => text.compare(a.name, b.name)));
}
```

## Upper and lower case

A range of `CaseRanges` holds the distances from its characters to their upper, lower and title case. Where upper and lower case take turns there is no common distance, and the three numbers are a mark, `UpperLower`: the lowest bit of the number says which it is.

```file made/ucd.gl | Case, and the quick table for the first 256 characters.
// deltas is how far it is from a character to its upper, lower and title
// case.
fn deltas(d: Data, c: int) (int, int, int) {
	val x = d.chars[c];
	val by = (to: int) => if to == 0 { 0 } else { to - c };
	return by(x.upper), by(x.lower), by(x.title);
}

fn sameSteps(a: (int, int, int), b: (int, int, int)) bool {
	return a.0 == b.0 && a.1 == b.1 && a.2 == b.2;
}

// caseOf says which case a character has. One that is no letter but has
// a lower case, such as a Roman numeral, counts as upper case, and the
// other way round.
fn caseOf(d: Data, c: int) string {
	val x = d.chars[c];
	return match x.category {
		"Lu" => "upper",
		"Ll" => "lower",
		"Lt" => "title",
		_ => if x.lower != 0 { "upper" } else if x.upper != 0 { "lower" } else { "" },
	};
}

// printCaseRanges puts neighbours together that have the same case and
// the same three distances. In long stretches upper and lower case take
// turns, each a step from the other; they are one range too.
fn printCaseRanges(d: Data) {
	fmt.print(`
// CaseRanges is the table describing case mappings for all letters with
// non-self mappings.
var CaseRanges = _CaseRanges;
var _CaseRanges = List<CaseRange>([
`);
	val turns = (upper: int, lower: int) => caseOf(d, upper) == "upper" && caseOf(d, lower) == "lower" && sameSteps(deltas(d, upper), (0, 1, 0)) && sameSteps(deltas(d, lower), (-1, 0, -1));
	val together = (a: int, b: int) => {
		if caseOf(d, a) != caseOf(d, b) {
			return turns(a, b) || turns(b, a);
		}
		return caseOf(d, a) != "" && sameSteps(deltas(d, a), deltas(d, b));
	};
	for var c = 0; c <= lastChar; {
		val first = c;
		c++;
		if caseOf(d, first) == "" {
			continue;
		}
		for c <= lastChar && together(c - 1, c) {
			c++;
		}
		val by = deltas(d, first);
		if sameSteps(by, (0, 0, 0)) {
			continue;
		}
		val shown = if c - first > 1 && turns(first, first + 1) { "UpperLower, UpperLower, UpperLower" } else { `${by.0}, ${by.1}, ${by.2}` };
		fmt.printf("\tCaseRange(0x%04X, 0x%04X, d([%s])),\n", first, c - 1, shown);
	}
	fmt.println("]);");
}

// quoted is a character as its comment shows it.
fn quoted(c: int, category: string) string {
	val short = "abtnvfr";
	if c >= 7 && c <= 13 {
		return "'\\" + short[c - 7:c - 6] + "'";
	}
	if c == int('\'') || c == int('\\') {
		return "'\\" + string(rune(c)) + "'";
	}
	if category == "Cc" || category == "Cf" || category == "Zs" && c != 32 {
		return if c < 0x80 { fmt.sprintf("'\\x%02x'", c) } else { fmt.sprintf("'\\u%04x'", c) };
	}
	return "'" + string(rune(c)) + "'";
}

fn printLatin(d: Data) {
	fmt.println("var properties = Array<u8, MaxLatin1 + 1>({");
	for c in 256 {
		val category = d.chars[c].category;
		val flags = match category {
			"Cc" => "pC",
			"Cf" => "0", // the soft hyphen
			"Ll" => "pLl | pp",
			"Lu" => "pLu | pp",
			"Lo" => "pLo | pp",
			"Zs" => if c == 32 { "pZ | pp" } else { "pZ" },
			_ => `p${category[:1]} | pp`,
		};
		fmt.printf("\t0x%02X: %-9s // %s\n", c, flags + ",", quoted(c, category));
	}
	fmt.println("});");
}
```

## Equal but for case

`k`, `K` and the sign for kelvin, 0x212a, are equal when case does not count. `simpleFold` goes from each to the next in a circle. Most circles have two characters, and the lower case or the upper case leads from one to the other. The table has only the circles where it does not.

The last two maps are for a pattern such as `(?i)\p{Lu}`, which has to match a few characters outside of its set.

```file made/ucd.gl | The circles, and what they add to a set.
// orbits gives, for each character that is equal to others when case does
// not count, the next of them: a circle in the order of their numbers.
fn orbits(d: Data) Map<int, int> {
	var same: Map<int, List<int>> = {};
	for c, x in d.chars {
		if x.fold != 0 {
			same[x.fold] = same.get(x.fold).unwrap([x.fold]).concat([c]);
		}
	}
	var out: Map<int, int> = {};
	for _, all in same {
		val ring = all.sortedBy((a, b) => a - b);
		for i, c in ring {
			out[c] = ring[(i + 1) % len(ring)];
		}
	}
	return out;
}

// printFolds has the next character for ASCII. For the others it has the
// circles of more than two, and those where the lower case, or else the
// upper case, is not the next: 0x0130 is equal to itself only.
fn printFolds(d: Data, next: Map<int, int>) int {
	fmt.println("\nvar asciiFold = Array<u16, MaxASCII + 1>([");
	for c in 128 {
		fmt.printf("\t0x%04X,\n", next.get(c).unwrap(c));
	}
	fmt.println("]);\n\nvar caseOrbit = List<foldPair>([");
	var n = 0;
	val hard = (c: int) => {
		val x = d.chars[c];
		val easy = if x.lower != 0 { x.lower } else if x.upper != 0 { x.upper } else { c };
		return next.get(c).unwrap(c) != easy;
	};
	for c in lastChar + 1 {
		val to = next.get(c).unwrap(c);
		if hard(c) || hard(to) || next.get(to).unwrap(to) != c {
			fmt.printf("\tfoldPair(0x%04X, 0x%04X),\n", c, to);
			n++;
		}
	}
	fmt.println("]);");
	return n;
}

// printFoldSets has the characters outside of a set that are equal to one
// inside it when case does not count.
fn printFoldSets(what: string, all: Map<string, List<int>>, next: Map<int, int>, counts: *Counts) {
	var found: List<(string, List<int>)> = [];
	for n in sortedNames(all) {
		if n == "LC" {
			continue; // younger than this table, and left out of it
		}
		var inside: Map<int, bool> = {};
		for c in all[n] {
			inside[c] = true;
		}
		var out: Map<int, bool> = {};
		for c in all[n] {
			for var f = next.get(c).unwrap(c); f != c; f = next[f] {
				if inside.get(f).isNone() {
					out[f] = true;
				}
			}
		}
		if len(out) > 0 {
			found.push((n, out.keys().collect().sortedBy((a, b) => a - b)));
		}
	}
	val title = what[:1].toUpper() + what[1:];
	names(`// Fold${title} maps a ${what} name to a table of
// code points outside the ${what} that are equivalent under
// simple case folding to code points inside the ${what}.
// If there is no entry for a ${what} name, there are no such points.
var Fold${title} = Map<string, *RangeTable>`, found.map(f => (f.0, "fold" + f.0)).collect());
	for f in found {
		table("fold" + f.0, f.1, counts);
	}
}
```

```file made/ucd.gl | The whole file, in its order. The numbers at its end count what was printed.
fn main() {
	val d = read(os.args().first().expect("a directory"));
	var counts = Counts();
	fmt.print(`
// Version is the Unicode edition from which the tables are derived.
const Version = "${d.version}";
`);
	val all = categories(d);
	printCategories(d, all, &counts);
	printSets("script", "Scripts", d.scripts, &counts);
	printSets("property", "Properties", d.properties, &counts);
	printCaseRanges(d);
	printLatin(d);
	val next = orbits(d);
	val pairs = printFolds(d, next);
	printFoldSets("category", all, next, &counts);
	printFoldSets("script", d.scripts, next, &counts);
	fmt.println(`
// Range entries: ${counts.short} 16-bit, ${counts.long} 32-bit, ${counts.short + counts.long} total.
// Range bytes: ${counts.short * 6} 16-bit, ${counts.long * 12} 32-bit, ${counts.short * 6 + counts.long * 12} total.

// Fold orbit bytes: ${pairs} pairs, ${pairs * 4} bytes`);
}
```

## What holds this page

The program was run once with the five real files, on 26 December 2026, and gave the runtime's file byte for byte. They have 2.7 MB and are not in Gloss's tree, so the site's check cannot do that each time. It does something weaker: a second program makes five small files from the finished tables, with everything in them that the first one reads, and the first one has to give the tables again. So the check proves that the program follows the form of the file, down to the order and the ranges. It does not prove that a character is in the right set; if somebody changed the category of one in the file by hand, only the real files would show it.

```file made/unmake.gl | The way back: the five files as far as the tables know them.
// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Writes the five files that ucd.gl reads, from finished tables: the file
// tables.gl, and for upper, lower and title case the functions of the
// package unicode. They have only what those tables keep of the
// database. They are for trying ucd.gl without the real files.

import std.fmt;
import std.fs;
import std.os;
import std.regex;
import std.text;
import std.unicode;

const lastChar = 0x10ffff;

// entries is the names of a map in the file, "Lu": Lu.
fn entries(src: string, name: string) List<(string, string)> {
	val body = src.cut(`var ${name} = `).expect(name).1.cut("\n});").expect(name).0;
	return regex.must(`"(\w+)":\s+"?(\w+)"?,`).findAll(body).map(m => (m.groupAt(1).unwrap(""), m.groupAt(2).unwrap(""))).collect();
}

// members is the characters of a table in the file, as ranges.
fn members(src: string, name: string) List<(int, int)> {
	val body = src.cut(`var _${name} = &RangeTable(`).expect(name).1.cut("\n);").expect(name).0;
	var out: List<(int, int)> = [];
	for m in regex.must(`Range\d\d\(0x(\w+), 0x(\w+), (\d+)\)`).findAll(body) {
		val number = (i: int, base: int) => int.parse(m.groupAt(i).unwrap(""), base).expect("a number");
		val first, last, step = number(1, 16), number(2, 16), number(3, 10);
		if step == 1 {
			out.push((first, last));
		} else {
			for var c = first; c <= last; c += step {
				out.push((c, c));
			}
		}
	}
	return out;
}

// sets writes a file of ranges and names.
fn sets(src: string, name: string, file: string, head: string) {
	var b = text.Builder();
	b.add(head + "\n");
	for e in entries(src, name) {
		if e.0 != e.1 {
			continue; // STerm, the same table under another name
		}
		for r in members(src, e.0) {
			b.add(fmt.sprintf("%04X..%04X ; %s\n", r.0, r.1, e.0));
		}
	}
	fs.write(file, b.string()).expect(file);
}

fn main() {
	val src = fs.readText(os.args()[0]).expect("tables.gl");
	val dir = os.args()[1];
	fs.mkdir(dir).expect(dir);
	val version = src.cut("Version = \"").expect("a version").1.cut("\"").expect("a version").0;
	sets(src, "Scripts", fs.join(dir, "Scripts.txt"), "# Scripts");
	sets(src, "Properties", fs.join(dir, "PropList.txt"), `# PropList-${version}.txt`);

	var aliases = "";
	for e in entries(src, "CategoryAliases") {
		aliases += `gc ; ${e.1} ; ${e.0}` + "\n";
	}
	fs.write(fs.join(dir, "PropertyValueAliases.txt"), aliases).expect(dir);

	// The category of each character that has one.
	var category: List<string> = [];
	for _ in lastChar + 1 {
		category.push("");
	}
	for e in entries(src, "Categories") {
		val name = e.0;
		if len(name) == 2 && name != "LC" && name != "Cn" {
			for r in members(src, name) {
				for var c = r.0; c <= r.1; c++ {
					category[c] = name;
				}
			}
		}
	}
	val other = (c: int, to: rune) => if int(to) == c { "" } else { fmt.sprintf("%04X", int(to)) };
	val plain = (c: int) => unicode.toUpper(rune(c)) == rune(c) && unicode.toLower(rune(c)) == rune(c) && unicode.toTitle(rune(c)) == rune(c);
	var data, folds = text.Builder(), text.Builder();
	for var c = 0; c <= lastChar; c++ {
		if category[c] == "" {
			continue;
		}
		var last = c;
		for last < lastChar && category[last + 1] == category[c] && plain(last) && plain(last + 1) {
			last++;
		}
		if last > c + 1 {
			data.add(fmt.sprintf("%04X;<a range, First>;%s;;;;;;;;;;;;\n%04X;<a range, Last>;%s;;;;;;;;;;;;\n", c, category[c], last, category[c]));
			c = last;
			continue;
		}
		data.add(fmt.sprintf("%04X;;%s;;;;;;;;;;%s;%s;%s\n", c, category[c], other(c, unicode.toUpper(rune(c))), other(c, unicode.toLower(rune(c))), other(c, unicode.toTitle(rune(c)))));
	}
	for c in lastChar + 1 {
		// All of a circle fold to its lowest member.
		var least = c;
		for var f = unicode.simpleFold(rune(c)); int(f) != c; f = unicode.simpleFold(f) {
			least = min(least, int(f));
		}
		if least != c {
			folds.add(fmt.sprintf("%04X; C; %04X;\n", c, least));
		}
	}
	fs.write(fs.join(dir, "UnicodeData.txt"), data.string()).expect(dir);
	fs.write(fs.join(dir, "CaseFolding.txt"), folds.string()).expect(dir);
}
```

```run | The runtime's file, taken apart and made again.
gloss build -o unmake made/unmake.gl
gloss build -o ucd made/ucd.gl
./unmake "$ROOT/runtime/lib/unicode/tables.gl" small
./ucd small >tables.txt
sed '1,/^package /d' "$ROOT/runtime/lib/unicode/tables.gl" | cmp - tables.txt
```

For a new version of Unicode, run `ucd` on its files, put the head of the old file before the output, and look at the difference. A new property, script or category becomes a new name in the package. After it `isprint.gl` of [the page before](made-numbers.md#printable-characters) has to be run again.
