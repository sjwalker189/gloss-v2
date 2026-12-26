title: Tables given by a program: numbers and printable characters
tab: Made: number tables
chapter: R.36
place: 1
need: Reference. The programs are run by the site's check, and their output is compared with the files of the runtime.
search: Programs in Gloss that print tables of the Gloss runtime: the 696 powers of ten with 128 bits that turn numbers into text, the 33 logarithms of the memory profile, and the ranges of printable characters.

Some files of the runtime hold nothing but a long table that follows from a short rule. For these the site prints the rule and not the table: a program in Gloss that writes the file. There are seven, on four pages.

| Program | Writes |
| --- | --- |
| `pow10.gl` | `internal/strconv/pow10tab.gl` |
| `log2.gl` | `fastlog2table.gl` |
| `isprint.gl` | `strconv/isprint.gl` |
| `bits.gl` | `math/bits/bits_tables.gl` |
| `ucd.gl`, on [the next page](made-unicode.md) | `unicode/tables.gl` |
| `malloc.gl`, on [the page after it](made-allocators.md) | `malloc_generated.gl`, `malloc_tables_generated.gl` |
| `preempt.gl`, on [the last](made-registers.md) | `preempt_arm64.s`, `preempt_amd64.s` and the two files with their structs |

The files were written by programs of Go's, which are not in Gloss's tree, and have been edited since. These programs are new, and give the files as they are now. Each prints what stands after the line `package`, or in assembly after the first comment, since the lines above it say where the file came from and are written by hand. Below each program are the commands that compare its output with the file, byte for byte, and the site's check runs them. [Size classes](size-classes.md) has an eighth table of this kind.

Two more kinds of files in the runtime were written by programs, and are not given here. `slices/zsortordered.gl` and `zsortanyfunc.gl` are the same sort twice, once with `<` and once with a function. `internal/runtime/gc/scan/expand_amd64.s` has 2,600 lines for processors with AVX-512, which make the collector faster and nothing else: without them it goes the way it goes on every other processor.

## Powers of ten

To print or to read a floating-point number, the runtime multiplies by a power of ten. It uses one multiplication of 64 by 128 bits, so it needs the first 128 bits of each power that a `f64` can meet, from 10^-348 to 10^347. The power p is `(hi * 2^64 - lo) / 2^s` for the shift s in the comment of its line, rounded up at the last bit. The subtraction makes the product cheaper to round: the program that uses the table looks at `lo` only if the bits from `hi` leave a doubt.

A positive power is a whole number, and its first 128 bits are cut from it. A negative one is 1 divided by a whole number, which is done by hand, one bit after another. Both need numbers of up to 1,157 bits, for which the program has four short functions.

```file made/pow10.gl | Numbers of any length: times ten, their length in bits, and one step of a division.
// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Prints the table pow10Tab: for each power of ten from 1e-348 to 1e347
// the first 128 bits of its binary digits, rounded up.

import std.fmt;

// timesTen multiplies a number, a list of its digits in base 2^32 with the
// lowest first.
fn timesTen(a: List<u32>) List<u32> {
	var out: List<u32> = [];
	var carry: u64 = 0;
	for d in a {
		carry += u64(d) * 10;
		out.push(u32(carry));
		carry >>= 32;
	}
	if carry > 0 {
		out.push(u32(carry));
	}
	return out;
}

// bitLength is how many bits a number has.
fn bitLength(a: List<u32>) int {
	var n = 32 * (len(a) - 1);
	for var top = a[len(a) - 1]; top > 0; top >>= 1 {
		n++;
	}
	return n;
}

fn bit(a: List<u32>, i: int) u64 {
	return if i < 0 || i >= 32 * len(a) { 0 } else { u64(a[i / 32] >> (i % 32) & 1) };
}

// step doubles r, takes d away if that can be done, and says whether.
fn step(r: *List<u32>, d: List<u32>) bool {
	var carry: u32 = 0;
	for i in len(d) {
		val digit = (*r)[i];
		(*r)[i] = digit << 1 | carry;
		carry = digit >> 31;
	}
	// (r was less than d, so what does not fit is more than d.)
	if carry == 0 {
		for var i = len(d) - 1; i >= 0; i-- {
			if (*r)[i] != d[i] {
				if (*r)[i] < d[i] {
					return false;
				}
				break;
			}
		}
	}
	var borrow: u64 = 0;
	for i in len(d) {
		val x = u64((*r)[i]) - u64(d[i]) - borrow;
		(*r)[i] = u32(x);
		borrow = x >> 63;
	}
	return true;
}
```

```file made/pow10.gl | The entry of one power, and the table.
// line prints the entry of 10^p from its first 128 bits, hi and lo, and
// whether all bits after them are zero. The table has hi and lo so that
// hi * 2^64 - lo is the number.
fn line(p: int, shift: int, hi: u64, lo: u64, exact: bool) {
	var up, down = hi, lo;
	if !exact {
		down++;
		if down == 0 {
			up++;
		}
	}
	if down != 0 {
		up++;
		down = -down;
	}
	fmt.printf("\tpmHiLo(0x%016x, 0x%016x), // 1e%d * 2**%d\n", up, down, p, shift);
}

fn main() {
	val least, most = -348, 347;
	fmt.print(`
const (
	pow10Min = ${least};
	pow10Max = ${most};
)

// pow10Tab holds 128-bit mantissas of powers of 10.
// The values are scaled so the high bit is always set.
var pow10Tab = Array<pmHiLo, ${most - least + 1}>([
`);
	var powers: List<List<u32>> = [[1]];
	for _ in -least {
		powers.push(timesTen(powers[len(powers) - 1]));
	}
	for var p = least; p <= most; p++ {
		var hi, lo: u64;
		if p >= 0 {
			// The highest 128 bits of 10^p.
			val a = powers[p];
			val n = bitLength(a);
			for i in 64 {
				hi = hi << 1 | bit(a, n - 1 - i);
				lo = lo << 1 | bit(a, n - 65 - i);
			}
			var exact = true;
			for i in max(n - 128, 0) {
				exact = exact && bit(a, i) == 0;
			}
			line(p, 128 - n, hi, lo, exact);
		} else {
			// 2^(n + 127) / d has 128 bits, if d has n and is no power of
			// two. They come one by one, as in a division by hand.
			val d = powers[-p];
			val n = bitLength(d);
			var r: List<u32> = d.map(_ => u32(0)).collect();
			r[(n - 1) / 32] = 1 << ((n - 1) % 32);
			for i in 128 {
				val one: u64 = if step(&r, d) { 1 } else { 0 };
				if i < 64 {
					hi = hi << 1 | one;
				} else {
					lo = lo << 1 | one;
				}
			}
			line(p, n + 127, hi, lo, false);
		}
	}
	fmt.println("]);");
}
```

```run | The program's output is what stands in the file after its head.
gloss run made/pow10.gl >pow10.txt
sed '1,/^package /d' "$ROOT/runtime/lib/internal/strconv/pow10tab.gl" | cmp - pow10.txt
```

## Logarithms

The memory profile takes a sample after a random number of bytes, and works the number out from a logarithm. It has to be fast and not exact: the exponent of the number gives the whole part, and the first five bits after it choose two neighbours in this table, between which the runtime goes in a straight line.

The last digits of the table are not those of the nearest numbers to the logarithms. They are what one way of working them out gives, and the program has to go the same way.

```file made/log2.gl | The logarithms of 1 to 2 in 32 steps.
// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Prints the table fastlog2Table: the logarithms to base 2 of 1, 1 + 1/32
// and so on up to 2.

import std.fmt;
import std.math;

// log2 is the logarithm of a number from 1 to 2, worked out from half of
// it. The product is rounded before 1 is added, which f64() asks for: on
// arm64 one instruction could do both and round once, and the last digits
// would be others than the table's.
fn log2(x: f64) f64 {
	return f64(math.log(x / 2) * (1 / math.Ln2)) + 1;
}

fn main() {
	val bits = 5;
	fmt.print(`
const fastlogNumBits = ${bits};

var fastlog2Table = Array<f64, 1 << fastlogNumBits + 1>([
`);
	for i in 1 << bits + 1 {
		val x = 1 + f64(i) / f64(1 << bits);
		fmt.println(`	${if x == 2 { 1.0 } else if x == 1 { 0.0 } else { log2(x) }},`);
	}
	fmt.println("]);");
}
```

```run
gloss run made/log2.gl >log2.txt
sed '1,/^package /d' "$ROOT/runtime/lib/fastlog2table.gl" | cmp - log2.txt
```

## Printable characters

`strconv.quote` leaves a printable character as it is and writes any other as an escape. The package `unicode` can tell the two apart, but every program would then carry its tables, so `strconv` has a list of its own. A range that is broken by a single character is kept whole, and the character goes into a second list. Characters above 0xffff are in two more lists, the second without its highest bit, so that it needs 16 bits for each. The last list has the spaces that `quoteToGraphic` leaves alone.

```file made/isprint.gl | The program asks `unicode` about every character.
// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Prints the tables of strconv that say which characters are printable.

import std.fmt;
import std.unicode;

// scan goes through the characters from first to last. It gives the
// first and the last of each range of printable ones, in turn, and the
// single characters inside the ranges that are not.
fn scan(first: int, last: int) (List<int>, List<int>) {
	val prints = (c: int) => c <= last && unicode.isPrint(rune(c));
	var ranges, holes: List<int> = [], [];
	var from = -1;
	for var c = first; c <= last + 1; c++ {
		if from >= 0 && !prints(c) {
			if prints(c + 1) {
				holes.push(c); // a hole is shorter than two more ranges
				continue;
			}
			ranges.push(from, c - 1);
			from = -1;
		}
		if from < 0 && prints(c) {
			from = c;
		}
	}
	return ranges, holes;
}

fn list(name: string, typ: string, xs: List<int>, digits: int, onLine: int, note: string = "") {
	fmt.println(`
var ${name} = List<${typ}>([${note}`);
	for i, x in xs {
		fmt.print(if i % onLine == 0 { "\t" } else { " " }, fmt.sprintf("0x%0*x,", digits, x), if i % onLine == onLine - 1 { "\n" } else { "" });
	}
	fmt.println("]);");
}

fn main() {
	val low, lowHoles = scan(0, 0xffff);
	val high, highHoles = scan(0x10000, 0x10ffff);
	val shorts = len(low) + len(lowHoles) + len(highHoles);
	fmt.print(`
// (${len(low)}+${len(lowHoles)}+${len(highHoles)})*2 + (${len(high)})*4 = ${shorts * 2 + len(high) * 4} bytes
`);
	list("isPrint16", "u16", low, 4, 2);
	list("isNotPrint16", "u16", lowHoles, 4, 1);
	list("isPrint32", "u32", high, 6, 2);
	list("isNotPrint32", "u16", highHoles.map(c => c - 0x10000).collect(), 4, 1, " // add 0x10000 to each entry");
	var graphic: List<int> = [];
	for c in 0x110000 {
		if unicode.isGraphic(rune(c)) && !unicode.isPrint(rune(c)) {
			graphic.push(c);
		}
	}
	fmt.print("\n// isGraphic lists the graphic runes not matched by IsPrint.");
	list("isGraphic", "u16", graphic, 4, 1);
}
```

```run
gloss run made/isprint.gl >isprint.txt
sed '1,/^package /d' "$ROOT/runtime/lib/strconv/isprint.gl" | cmp - isprint.txt
```

This program takes what `unicode` says for granted. Where that comes from is the subject of [the next page](made-unicode.md).

## The bits of a byte

The package `math.bits` counts and turns the bits of a number byte by byte, where the processor has no instruction for it, with four tables of 256 bytes: how many zeros a byte ends with, how many ones it has, its bits in the opposite order, and how many bits it needs. Each table is one text, so that it is data that nobody can change.

```file made/bits.gl | Four functions of a byte, each for all 256.
// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Prints the tables of the package math/bits.

import std.fmt;

fn ones(b: int) int {
	return if b == 0 { 0 } else { b & 1 + ones(b >> 1) };
}

fn length(b: int) int {
	return if b == 0 { 0 } else { 1 + length(b >> 1) };
}

fn zeros(b: int) int {
	return if b == 0 { 8 } else if b & 1 == 1 { 0 } else { 1 + zeros(b >> 1) };
}

fn turned(b: int) int {
	var out = 0;
	for i in 8 {
		out = out << 1 | b >> i & 1;
	}
	return out;
}

fn table(name: string, of: fn(int) int) {
	fmt.print("\nconst " + name + ` = "" +`);
	for b in 256 {
		if b % 16 == 0 {
			fmt.print("\n\t\"");
		}
		fmt.printf("\\x%02x", of(b));
		if b % 16 == 15 {
			fmt.print(if b < 255 { "\" +" } else { "\";\n" });
		}
	}
}

fn main() {
	table("ntz8tab", zeros);
	table("pop8tab", ones);
	table("rev8tab", turned);
	table("len8tab", length);
}
```

```run
gloss run made/bits.gl >bits.txt
sed '1,/^package /d' "$ROOT/runtime/lib/math/bits/bits_tables.gl" | cmp - bits.txt
```
