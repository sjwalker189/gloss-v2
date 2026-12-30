title: A prelude of your own
tab: A small prelude
chapter: P.1
place: 3
need: Optional. It is a way to start. The real prelude can be compiled as it is, once your compiler takes all of Gloss.
search: A prelude small enough to read at once, with which the real Gloss compiler compiles, links and runs programs. It begins with the one function that the running program needs and grows by options and results, lists, methods of numbers and strings, iterators and the context, with a program that uses all of it.

A new compiler cannot compile the real prelude for a long time. It has generics, reflection, channels and generators in it, and some four thousand lines. A program of a few lines needs almost nothing of that. So start with a small prelude, and let it grow with the compiler. The same can be done from the other side: put a prelude of your own under the real compiler, and see what it asks for.

This page does the second. All files on it are complete, and every command is run by the site's check.

## What the running program needs

`area` and `main` have an enum, a `match`, a list and a template with a number of the type `f64`. Of these only the last [calls the prelude](hooks.md#the-text-of-a-value). So this is a whole prelude:

```file prelude/prelude.gl | The first piece. It prints a number that is not negative, with two digits behind the point.
package prelude;

pub fn Gloss_strFloat64(v: f64) string {
	val n = i64(v * 100.0 + 0.5);
	digits(n / 100) + "." + digits(100 + n % 100)[1:]
}

// digits writes n, which is not below 0.
fn digits(n: i64) string {
	var s = "";
	var left = n;
	for {
		s = string(rune('0' + left % 10)) + s;
		left /= 10;
		if left == 0 {
			break;
		}
	}
	s
}
```

It is a poor function. It rounds to two places, and is wrong for numbers below 0 and for large ones. 15.14 is not exactly a number of the type `f64`: 3.14 and 12 added give a little more. Multiplied by 100 and rounded it is 1514 all the same, and that is enough for this program.

The program calls `fmt.println`, too. The `std.fmt` of the library cannot be used. It was compiled with the real prelude, and there is a mark in it that says so: each compiled package has a hash of what it shows to others, and in a package that imports it the hash is noted down. The linker compares the two and refuses, `fingerprint mismatch`. Whatever stands on the prelude has to be compiled again with the new one. So here is a small `fmt` with one function:

```file prelude/fmt.gl
package fmt;

import std.sys.host;

pub fn println(s: string) {
	_ = host.write(1, List<u8>(s + "\n"));
}
```

`std.sys.host` is below the prelude, so it does not know that there is another one.

Now everything can be put together. The [import configuration](../tree/front.md#where-the-imports-are) says to the compiler and the linker which file each package is in. It is made for the ordinary program first. `low` has the packages below the prelude, and `config` has these and the two new ones.

```run | From the files above to a program that runs.
gloss list -deps -export \
  -f '{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' \
  main.gl >all
grep -v 'packagefile gloss/[ps]' all >low
grep 'packagefile gloss/sys' all >>low
cp low config
echo 'packagefile gloss/prelude=prelude.a' >>config
echo 'packagefile gloss/std/fmt=fmt.a' >>config

"$T/glossc" -p gloss/prelude -importcfg low -pack \
  -o prelude.a prelude/prelude.gl
"$T/glossc" -p gloss/std/fmt -importcfg config -pack \
  -o fmt.a prelude/fmt.gl 2>warnings
"$T/glossc" -p main -importcfg config -pack -o main.a main.gl
"$T/glosslink" -importcfg config -o prog main.a
./prog
```

```output
total 15.14
```

`fmt.gl` gets a warning, for [`println` is a function of the language](messages.md#what-a-message-is) as well. The library's own `fmt` would get it, too, if it were outside of Gloss's tree.

The path in `-p gloss/prelude` is what makes the package a prelude. Nothing in the file does.

## Options and results

The next piece gives `?T`, `Some`, `None`, `Result`, `?` and `??`. The [enums must have this form](prelude.md#the-names-that-the-compiler-knows). The method is only an example of one.

```file prelude/prelude.gl
pub enum Option<T any> {
	None,
	Some(T),
}

pub enum Result<T, E any> {
	Ok(T),
	Err(E),
}

pub fn Some<T any>(v: T) Option<T> { return Some(v); }
pub fn Ok<T, E any>(v: T) Result<T, E> { return Ok(v); }
pub fn Err<T, E any>(e: E) Result<T, E> { return Err(e); }

impl<T> Option<T> {
	pub fn isSome(self) bool {
		match self {
			Some(_) => true,
			None => false,
		}
	}
}
```

In the real prelude the enums come from `internal/core`, because the runtime needs them as well. Here they are types of their own. An option that a package below the prelude returns would not be one of these, and no program on this page meets one.

## Methods for the types of the language

```file prelude/prelude.gl
pub type List<T any> List<T>;

impl<T> List<T> {
	pub fn first(self) Option<T> {
		if len(self) == 0 { None } else { Some(self[0]) }
	}

	pub fn push(&self, xs: ...T) {
		*self = append(*self, ...xs);
	}
}

pub type Map<K comparable, V any> Map<K, V>;

impl<K, V> Map<K, V> {
	pub fn get(self, k: K) Option<V> {
		if val v, ok = self[k]; ok {
			return Some(v);
		}
		None
	}
}

type Text string;

impl Text {
	pub fn size(self) int { len(self) }
}

type IntType int;

impl IntType {
	pub fn twice(self) int { int(self) * 2 }

	// A static function: int.one().
	pub fn one() int { 1 }
}
```

`size` and `twice` are in no real prelude. With this one, `"abc".size()` is right and `"abc".trim()` is refused. The methods belong to the prelude and not to the language.

## Iterators

```file prelude/prelude.gl
pub opaque type Iterator<T any> fn(fn(T) bool);

impl<T> Iterator<T> {
	pub fn collect(self) List<T> {
		var out: List<T> = [];
		for x in self {
			out.push(x);
		}
		out
	}
}

// A list where an iterator is expected.
pub fn Gloss_seqOf<T any>(xs: List<T>) Iterator<T> {
	for x in xs {
		yield x;
	}
}

// yield ...xs, for a list and for an iterator: whether all were wanted.
pub fn Gloss_yieldList<T any>(xs: List<T>, emit: fn(T) bool) bool {
	for x in xs {
		if !emit(x) {
			return false;
		}
	}
	true
}

pub fn Gloss_yieldAll<T any>(q: Iterator<T>, emit: fn(T) bool) bool {
	for x in q {
		if !emit(x) {
			return false;
		}
	}
	true
}

// for k, v in an iterator of pairs.
pub fn Gloss_pairs<K, V any>(q: Iterator<(K, V)>) fn(fn(K, V) bool) {
	return (emit: fn(K, V) bool) => {
		for p in q {
			val k, v = p;
			if !emit(k, v) {
				return;
			}
		}
	};
}
```

`Gloss_seqOf` is a [[generator => 3.8]]. The compiler makes the function of a function out of its body, so the type `fn(fn(T) bool)` is never written out by whoever makes an iterator. It is opaque so that nobody passes an ordinary function for one.

## The context, and the rest

```file prelude/prelude.gl
pub struct Context {
	pub depth: int,
}

var first: Context;
var current = &first;

pub fn Gloss_current() *Context { current }

pub fn Gloss_setContext(c: *Context) {
	current = c;
}

pub fn Gloss_strInt(v: i64) string {
	if v < 0 { "-" + digits(-v) } else { digits(v) }
}

pub fn Gloss_strBool(v: bool) string {
	if v { "true" } else { "false" }
}

pub fn Gloss_todo(msg: string) {
	panic(msg);
}

// The back end puts code of its own in the place of these calls, where it
// knows the type.
@noinline
pub fn Gloss_clone<T any>(x: T) T {
	panic("clone in generic code");
}

@noinline
pub fn Gloss_cmp<T any>(a: T, b: T) bool {
	panic("matches in generic code");
}
```

This context is one variable for the whole program. The real one is a field of each [[task => 8.8]], which two functions of the runtime read and write. The fields are the prelude's own affair. The compiler knows only the type's name.

`Gloss_clone` and `Gloss_cmp` only have to be there. The [back end replaces the calls](hooks.md#clone-and-matches), and it finds them only if they were not copied into their callers, so `@noinline` is needed. In generic code the calls remain, and there these two give up.

Still missing are `Gloss_str` and `Gloss_echo`, which take a value of any type apart and need reflection, and the texts of `f32` and of numbers without a sign.

A program that uses everything on this page:

```file prelude/main.gl
import std.fmt;

fn half(n: int) ?int {
	if n % 2 == 0 { Some(n / 2) } else { None }
}

fn quarter(n: int) ?int { half(half(n)?) }

fn parse(s: string) Result<int, string> {
	if s == "1" { Ok(1) } else { Err("no number: " + s) }
}

fn both(a: string, b: string) Result<int, string> {
	Ok(parse(a)? + parse(b)?)
}

fn upTo(n: int) Iterator<int> {
	for i in n {
		yield i;
	}
	yield ...[7, 8];
	if n > 2 {
		yield ...upTo(2);
	}
}

fn sum(q: Iterator<int>) int {
	var n = 0;
	for x in q {
		n += x;
	}
	n
}

fn named() Iterator<(string, int)> {
	yield ("a", 1);
	yield ("b", 2);
}

fn deeper() int {
	context.depth = context.depth + 1;
	inner()
}

fn inner() int { context.depth }

fn main() {
	fmt.println(`${quarter(12) ?? -1} ${quarter(6) ?? -1}`);
	match both("1", "x") {
		Ok(n) => fmt.println(`${n}`),
		Err(e) => fmt.println(e),
	}
	var xs = [1, 2];
	xs.push(3);
	fmt.println(`${xs.first() ?? 0} ${sum(xs)} ${sum(upTo(3))} ${len(upTo(2).collect())}`);
	for k, v in named() {
		fmt.println(`${k} ${v}`);
	}
	fmt.println(`${context.depth} ${deeper()} ${context.depth}`);
	fmt.println(`${"abc".size()} ${xs[0].twice()} ${int.one()}`);
	val m = {"a": 5};
	fmt.println(`${m.get("a") ?? 0} ${m.get("b").isSome()}`);
	val copy = clone xs;
	xs[0] = 9;
	fmt.println(`${copy[0]} ${matches(copy, xs)} ${matches(copy, [1, 2, 3])}`);
}
```

```run | The larger prelude in place of the first. Both packages above it are compiled again.
"$T/glossc" -p gloss/prelude -importcfg low -pack \
  -o prelude.a prelude/prelude.gl
"$T/glossc" -p gloss/std/fmt -importcfg config -pack \
  -o fmt.a prelude/fmt.gl 2>warnings
"$T/glossc" -p main -importcfg config -pack \
  -o main.a prelude/main.gl
"$T/glosslink" -importcfg config -o prog main.a
./prog
```

```output
3 -1
no number: x
1 6 34 4
a 1
b 2
0 1 0
3 2 1
5 false
1 false true
```

34 is the sum of 0, 1, 2, 7, 8 and 0, 1, 7, 8. In the line `0 1 0` the context is 1 inside of `deeper` and in what it calls, and 0 again after it.

## From here to the real one

Take the pieces in this order: numbers to text, options, lists, iterators, context. Each is a test of a part of your compiler, in the order in which the parts are written. A function that is wanted and missing [announces itself](prelude.md#if-a-name-is-missing).

The library is the reason to go further. `std` uses most of what the real prelude has, and none of it compiles against a smaller one. The prelude's own files need only `gloss/sys` and `internal/core` below them. [[P.4]] and [[P.5]] go through what is in them.

## How to test your own

Write a prelude with only the names that the pages of this chapter ask for, compile it and the program above with the real compiler, and compare the output. Then take out one declaration after another. Each time one of the packages has to be refused, and the message has to fit [the table](prelude.md#if-a-name-is-missing).
