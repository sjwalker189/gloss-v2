# The Gloss language reference

This defines the language. [Gloss by Example](byexample) teaches
it, [Your first hour](first-hour.md) gets a program running, and the
standard library has [its own reference](reference).

Every program here is run by `tools/bin/refcheck` on each change to
the compiler, so what the reference shows is what the compiler does: a
program must compile and print the output shown after it, and one
shown as an error must be refused with that error.

1. [Source text](#source-text)
2. [Packages and programs](#packages-and-programs)
3. [Types](#types)
4. [Declarations](#declarations)
5. [Expressions](#expressions)
6. [Statements](#statements)
7. [Patterns](#patterns)
8. [Generics](#generics)
9. [Errors and missing values](#errors-and-missing-values)
10. [Tasks, channels and the context](#tasks-channels-and-the-context)
11. [Elements](#elements)
12. [Compile-time forms and attributes](#compile-time-forms-and-attributes)
13. [Unsafe and foreign code](#unsafe-and-foreign-code)
14. [Not in 1.0](#not-in-10)

## Source text

A Gloss source file is UTF-8 text in a file whose name ends in `.gl`. A
file whose name ends in `_test.gl` is part of its package only when
the package is tested.

### White space and comments

Spaces, tabs, carriage returns, line breaks, form feeds and vertical
tabs separate tokens and mean nothing else: a statement may be broken
across lines anywhere between tokens, and a line break does not end one.
Any other space of Unicode's, such as a no-break space, is an error
outside strings and comments. So is a byte order mark (U+FEFF), but at
the start of a file, where it is ignored.

A comment is `//` to the end of the line, or `/*` to the next `*/`.
Block comments do not nest. A comment directly above a declaration is
its documentation.

```gloss
import std.fmt;

// add returns the sum of a and b.
fn add(a: int, b: int) int {
	return a /* the first */ + b; // the second
}

fn main() {
	val total = add(
		1,
		2,
	)
	+ 3;
	fmt
		.println(total);
}
```

```output
6
```

### Semicolons

A statement ends with `;`. One that ends with a block (`if`, `for`,
`match`, a function declaration) needs no `;` after the block. The
fields of a struct, the variants of an enum and the arms of a `match`
are separated by `,`.

The last expression of a block may be left without a `;`: it is then
the block's value ([Blocks as values](#blocks-as-values)).

```gloss
import std.fmt;

fn main() {
	val total = 1 +
		2 +
		3;
	val words = ["a", "b", "c"]
		.map(w => w + "!")
		.collect();
	fmt.println(total, words);
}
```

```output
6 [a! b! c!]
```

A file whose statements end with line breaks is an error:

```gloss-error
import std.fmt

fn main() {
	fmt.println("no semicolons")
}
```

```output
this file ends its statements with line breaks: Gloss ends them with ;
```

### Names

A name is a letter or `_` followed by letters, digits and `_`. A letter
is any Unicode letter, and a digit any Unicode decimal digit. Names are
case-sensitive.

```gloss-error
fn main() {
	val price€ = 3;
	val greeting = “hello”;
}
```

```output
€ (U+20AC) is not a letter or a digit, and cannot be in a name
“ (U+201C) is no quote of a program: a string is between two "
```

By convention a type, an enum's variant and an exported constant start
with an upper-case letter and everything else with a lower-case one.
The standard library follows this without exception.

For a function, a method and a field it is only a convention. `pub fn
Div` and `fn div` are both allowed, `pub` or not, and so are a method
`Get`, a field `Name` and an element's tag `Card`.

Every name is written as it is declared: a function, a method, a type,
a constant, a variable, a field of a struct or of a variant's payload,
in its own package and in every package that imports it. Names that
differ in case are different names, and a name written in another case
than its declaration's is an error that gives the name to write. The
prelude's names are no exception (`Some`, `Ok`, `Err`, `inspect`), nor
are `std.c`'s (`c.int`, `c.malloc`) and `std.unsafe`'s (`unsafe.sizeof`).

```gloss
// file: main.gl
import std.fmt;

import shapes;
import shapes.{Area};

fn main() {
	val s = shapes.Square.New(3);
	fmt.println(shapes.Div(8, 2), shapes.half(8), Area(s), s.Side(), s.corners());
	val t = shapes.Square(Label: "two", sides: 4);
	fmt.println(t.Label, t.sides);
}
// file: shapes/shapes.gl
pub struct Square {
	side: int,
	pub Label: string,
	pub sides: int,
}

impl Square {
	pub fn New(side: int) Square { Square(side: side, Label: "new") }
	pub fn Side(self) int { self.side }
	pub fn corners(self) int { 4 }
}

pub fn Div(a: int, b: int) int { a / b }

pub fn half(a: int) int { Div(a, 2) }

pub fn Area(s: Square) int { s.Side() * s.Side() }
```

```output
4 4 9 3 4
two 4
```

```gloss-error
// file: main.gl
import std.fmt;

import figures;

fn main() {
	val s = figures.Square(Width: 3, url: "s");
	fmt.println(figures.div(8, 2), figures.Half(8), s.side(), s.Sides());
	fmt.Println([1, 2].Map(x => x + 1).collect());
	fmt.println(s.Url, figures.urlMax);
}
// file: figures/figures.gl
pub struct Square {
	pub width: int,
	pub URL: string,
}

pub const URLMax = 2048;

impl Square {
	pub fn Side(self) int { self.width }
	pub fn sides(self) int { 4 }
}

pub fn Div(a: int, b: int) int { a / b }

pub fn half(a: int) int { Div(a, 2) }
```

```output
write width, not Width
write URL, not url
write figures.Div, not figures.div
write figures.half, not figures.Half
write Side, not side
write sides, not Sides
write fmt.println, not fmt.Println
write map, not Map
write URL, not Url
write figures.URLMax, not figures.urlMax
```

The same holds inside the package that declares the names:

```gloss-error
struct Point {
	x: int,
	Y: int,
}

enum Shape {
	Circle(Radius: f64),
	Dot,
}

const Limit = 10;

fn scale(p: Point, k: int) Point { Point(x: p.x * k, Y: p.Y * k) }

fn main() {
	val p = Scale(Point(X: 1, y: 2), limit);
	_ = p.X;
	val q: point = p;
	match Shape.Dot {
		Circle(radius: r) => _ = r,
		Dot => _ = q,
	}
}
```

```output
write scale, not Scale
write x, not X
write Y, not y
write Limit, not limit
write Point, not point
write Radius, not radius
```

A pattern's bare name is a constant only by the constant's own name:
beside `const Limit`, the pattern `limit` binds a new name.

An interface's method is implemented by a method of the same name as
declared: `run` does not implement `Run`. Two functions of a package,
or two methods of a type, whose names differ only in the case of the
first letter cannot both be declared if the lower-case one is `pub`
(they are exported under one name); a type and a function may differ so
(`struct Lexer`, `pub fn lexer`), and then nothing else is called `Lexer_`,
nor is a second `pub` function `lexer_`.

The program goes by the same names when it runs. `v.(I)`, and an arm
of `match typeof(v)` that names an interface, ask whether the type `v`
holds has the interface's methods as they are declared, in whichever
packages the two are: where the compiler would refuse the assignment,
the assertion fails.

```gloss
// file: main.gl
import std.fmt;

import shapes;

struct Exact {}

impl Exact {
	pub fn Sides(self) int { 4 }
}

struct Lower {}

impl Lower {
	pub fn sides(self) int { 3 }
}

fn main() {
	for v in List<any>([Exact(), Lower(), shapes.Square()]) {
		val _, sided = v.(shapes.Sided);
		val _, lower = v.(interface { pub fn sides(self) int; });
		fmt.println(sided, lower, shapes.count(v));
	}
}
// file: shapes/shapes.gl
pub interface Sided {
	fn Sides(self) int;
}

pub struct Square {}

impl Square {
	pub fn Sides(self) int { 4 }
}

pub fn count(v: any) int {
	match typeof(v) {
		Sided => v.Sides(),
		_ => 0,
	}
}
```

```output
true false 4
false true 0
true false 4
```

The method of `error`, and those of the interfaces of the packages
below the standard library, are the ones written without a capital
letter: `pub fn error(self) string` implements `error`, and a method
`Error` is another method, which does not.

```gloss-error
struct Failure {}

impl Failure {
	pub fn Error(self) string { "failed" }
}

fn main() {
	val _: error = Failure();
}
```

```output
Failure does not implement error: missing method error (it has Error: a method is named as it is declared)
```

The methods the standard library looks for in a value when the program
runs are found the same way: `string` (by `fmt`, `${x}`, `inspect` and
a panic's message), `format`, `debugString`, and an error's `unwrap`,
`is` and `as`. A method `String` or `Unwrap` is another method, which
they do not call. A value that is printed is not assigned to
`fmt.Stringer`, so no assignment is there for the compiler to refuse:
it warns instead where such a method is declared, `String is not the
method fmt and ${} call: that is string`, if it has the signature the
library looks for and the type doesn't have `string` as well. The
program builds, and prints the value's fields.

A method declared with a capital letter is linked under its name
followed by `~`, and a `pub` method declared without one under its
name with a capital letter: `main.T.Get~` is `fn Get` in a stack
trace, and `main.T.Get` is `pub fn get`.

A `pub` function named as a [predeclared](#predeclared-names) function
or type (`pub fn max`, `pub fn int`) does not hide it in its own
package: there the bare name stays the predeclared one, and nothing
names the package's own function. Declaring one is a warning, given
for the packages of the project that is built and not for those it
depends on (below), and using
it in its package is an error, whether as a call that the predeclared
one doesn't take, as a value or as `Max(xs)`. Other packages write it as
declared, `slices.max(xs)`. A package that needs the function itself
puts its body in a private one, which both it and the `pub` one call;
otherwise give it another name.

```gloss-error
pub fn max(xs: List<int>) int {
	var most = xs[0];
	for x in xs {
		most = max(most, x);
	}
	return most;
}

fn main() {
	_ = max([1, 5, 3]);
}
```

```output
warning: max is the predeclared function inside this package, which cannot call its own pub fn max: rename it, or put its body in a private function for the package to call
max is the predeclared function inside this package, which cannot call its own pub fn max: rename the function, or call a private function that has its body
```

The warning is for who can rename the function. `gloss` prints it for
the packages of the projects it is asked to build, and for every member
of their [workspace](packages.md), one that another member depends on
by path included. It prints none for a package of a project that they
depend on, by path or from git, unless that package is itself named on
the command line. The language server shows it by the same rule, for
the project of the folder that is open. The error is an error in every
package.

A method or a field may have such a name: it is always written after a
dot. A `pub` type named as a predeclared function (`pub enum max`) has
its name where a type is written, `fn f(m: max)`, and nowhere else in
its package: that is a warning too, and `max.A` or `max(n: 1)` there an
error. A type named as a predeclared type hides it. So does anything
named as what the prelude declares, which every file imports: `inspect`,
`Option`, `Result`, `Some`, `None`, `Ok` and `Err` are the package's own
in a package that declares them, without a warning.

The toolchain's own packages that were translated from Go, and the
runtime's, keep Go's names and find them by either case of the first
letter. No other package does. What those packages have for each other and
for the compiler has names that start with `Gloss_`, `pub` or not: no
program can use one.

For a `pub` constant or package variable the convention is a rule: it
starts with an upper-case letter (`math.Pi`), and one declared
otherwise is an error where it is declared.

```gloss-error
pub const limit = 10;

fn main() {
	_ = limit;
}
```

```output
name the pub constant Limit: constants and package variables start with a capital letter
```

`_` alone is the blank name. Assigning to it discards a value, and as a
pattern it matches anything and binds nothing. A declaration of that name
is checked, and declares nothing.

### Keywords

These words are reserved:

```gloss-part
as        break     case      clone     const     continue  default
defer     echo      else      enum      extern    fn        for
foreign   if        import    interface is        match     matches
mut       package   pub       range     return    struct    switch
type      unsafe    var       yield
```

`switch`, `case`, `default`, `range` and `mut` belong to no construct:
`match` replaced `switch`, `for x in xs` replaced `range`, and a method
that changes its receiver takes `&self`, where it was a `mut fn`.

`val`, `in`, `impl`, `loop`, `self`, `Self`, `typeof`, `select` and
`opaque` (before `struct`, `enum` or `type`) are
keywords only where the grammar expects them, and are ordinary names
elsewhere. `true`, `false` and `nil` are literals.

A reserved word cannot name a variable, a parameter, a constant or a
type. It can name what is written after a dot: a field, a method, or
a package's function (`input.type`, `errors.is`).

```gloss-error
fn main() {
	val break = 1;
}
```

```output
break is a reserved word, and cannot name a variable, a parameter, a constant or a type
```

In its own package such a function is called as any other,
`matches(a, b)`, unless its name has another meaning before a `(`: `fn`,
`if`, `interface`, `mut`, `pub`, `range`, `struct` and `switch` name a
function only where another package can write it after a dot. One that
is not `pub`, or is in a program's main package, could not be called, and
is an error. After the words that an expression may follow, such as
`return` and `yield`, a `<` starts an element: there a generic function so
named is called without type arguments, `yield(1)`, and with them after a
dot, `gen.yield<int>(1)`.

A statement that starts with `break`, `const`, `continue`, `defer`, `enum`,
`for`, `return`, `type` or `var` is always the statement of that word. A
function so named is called where an expression stands, `_ = defer(1);`.

```gloss-error
fn range(n: int) int { n }

fn main() {}
```

```output
range is a reserved word, and names a function only after a dot, in another package: make the function pub, or give it another name
```

### Integer literals

Decimal digits, or a prefix and digits: `0x` hexadecimal, `0o` octal,
`0b` binary. The prefix is in lower case. A decimal literal other than
`0` does not start with a `0`, which some languages read as octal: `010`
is an error. One `_` may stand between two digits. An integer literal is
an untyped constant: it takes the type its context needs, and `int` when
nothing says otherwise.

### Floating-point literals

Digits with a fraction (`1.5`), an exponent (`1e9`, `2.5e-3`), or both.
The `.` must be followed by a digit, so `1.method()` calls a method on
the integer 1. A hexadecimal literal with an exponent, a power of 2 after
`p`, is one too, and may have a fraction: `0x1p-2` is 0.25 and `0x1.8p1` is 3.
A floating-point literal is an untyped constant that becomes `f64` when
nothing says otherwise. There are no imaginary literals.

```gloss
import std.fmt;

fn main() {
	fmt.println(1_000_000, 0xff, 0o17, 0b1010);
	fmt.println(1.5, 1e3, 2.5e-3, 0x1.8p1);
	val small: u8 = 200;
	val ratio: f32 = 1;
	fmt.println(small, ratio);
}
```

```output
1000000 255 15 10
1.5 1000 0.0025 3
200 1
```

What starts with a digit and is none of these is an error at the literal:

```gloss-error
import std.fmt;

fn main() {
	fmt.println(0b12, 010, 0x1.8, 1__000, 2i, 12px);
}
```

```output
0b12 is not a number: a binary number's digits are 0 and 1
010 starts with a 0: write 0o10 for an octal number, or 10
0x1.8 has no exponent: a hexadecimal number with a fraction needs one, 0x1.8p0
1__000 has a _ that is not between two digits
2i is not a number: Gloss has no imaginary numbers
12px is not a number, and a name does not start with a digit
```

A constant that does not fit the type it is given is an error:

```gloss-error
fn main() {
	val small: u8 = 300;
	_ = small;
}
```

```output
300
```

### Character literals

One character or one escape between single quotes, `'a'`, is the number
of that Unicode code point, of type `rune`. The escapes are a string's
([String literals](#string-literals)); `'\xhh'` and `'\ooo'` are the number
written. No character, or more than one, is an error, as is a line
break.

```gloss
import std.fmt;

fn main() {
	val a = 'a';
	val nl: rune = '\n';
	fmt.println(a, nl, 'é', '\u00e9', '\'', 'a' + 1);
	fmt.println(string(a), string('a' + 1), inspect(a));
	val b: u8 = 'a';
	fmt.println(b);
}
```

```output
97 10 233 233 39 98
a b 97
97
```

```gloss-error
fn main() {
	val s = 'ab';
}
```

```output
'ab' is not one character
```

### String literals

A string between double quotes may span lines, its line breaks part of
it, and may contain these escapes:

| Escape | Meaning |
|---|---|
| `\n` `\r` `\t` | line feed, carriage return, tab |
| `\\` `\"` `\'` | a backslash, a double quote, a single quote |
| `\a` `\b` `\f` `\v` | bell, backspace, form feed, vertical tab |
| `\xhh` | the byte with the two-digit hexadecimal value `hh` |
| `\ooo` | the byte with the three-digit octal value `ooo`, at most `377` |
| `\uhhhh` `\Uhhhhhhhh` | the code point with that four- or eight-digit hexadecimal value, in UTF-8 |

A character literal has the same ones. Any other escape is an error: a
`\` before a line break too, and a `\u` or `\U` of a surrogate (`D800` to
`DFFF`) or of more than `10FFFF`.

```gloss
import std.fmt;

fn main() {
	fmt.println("\x41\101\u00e9\U0001F600", len("\000"), "two
lines");
	fmt.println('a', '\n', '\'', '\u00e9');
}
```

```output
AAé😀 1 two
lines
97 10 39 233
```

```gloss-error
fn main() {
	val s = "\u{1F600}";
	_ = s;
}
```

```output
has an escape that is not one
```

### Template literals

A string between backticks is taken as written, with no escapes, and
may span lines. Inside it `${expr}` is replaced by the text of the
expression's value, as `fmt.println` would print it. `\${` is a literal
`${`.

```gloss
import std.fmt;

fn main() {
	val name = "Ada";
	val n = 3;
	fmt.println("tab:\there");
	fmt.println(`${name} has ${n * 2} items`);
	fmt.println(`no escapes: \n, and a literal \${n}`);
}
```

```output
tab:	here
Ada has 6 items
no escapes: \n, and a literal ${n}
```

## Packages and programs

A package is a directory of `.gl` files, and its name is the
directory's (`my-lexer/` is `my_lexer`). In a project (a directory with
a `gloss.toml`, [packages.md](packages.md)) it is the last element of
the package's path: the project `acme/ui` is named `ui` wherever its
directory is. The files of a package share
one scope: a declaration in one file is visible in all of them, in any
order.

A file may begin with a package clause, `package name;`, before its
imports. It gives the package that name in place of the directory's,
and the files of a directory that have one must say the same. Most
packages leave it out.

A program is a package that declares a function `main` with no
parameters and no result. It starts by setting the package-level
variables of every package it uses, each package after the ones it
imports, and then calls `main`; when `main` returns, the program ends
with status 0.

A package may declare functions named `init`, any number of them,
with no parameters and no result. They run once, in the order they
are written, after the package's variables are set and before the
packages that import it start. `init` is not a name: nothing can
call it.

```gloss
import std.fmt;

var ready = note("variables");

fn note(s: string) bool {
	fmt.println(s);
	true
}

fn init() {
	fmt.println("init", ready);
}

fn main() {
	fmt.println("main");
}
```

```output
variables
init true
main
```

### Imports

An import names a package by a dotted path. A path starts with one of
three things:

- `std`, the standard library: `std.fmt`, `std.crypto.sha256`, and
  `std.ui.html` and `std.sys.os` for the packages under `gloss/ui` and
  `gloss/sys`, and `std.prelude` for the prelude, `gloss/prelude`.
- The owner of a dependency, as in `acme.ui` and `acme.ui.forms`: a
  package of another project, by that project's name and its directory
  below that project's `lib/`. The importing package's project must
  list that project in the `[dependencies]` of its `gloss.toml`
  ([packages.md](packages.md)).
- A package of the importing project, by its path from the project's
  root, the directory of its `gloss.toml`: `import server;`,
  `import tools.gen;`. The project's own `lib/` is its name without the
  owner: in a project `acme/app`, `import app;` is `lib/` and
  `import app.forms;` is `lib/forms`. A program without a `gloss.toml`
  has as its root the highest directory above the file that still has
  `.gl` files.

Each segment is an identifier. A keyword may be one after the first
(`import app.match as m;`), and not the first: a directory `match` at a
project's root can't be imported until it is renamed, or moved into
`lib/`.

Imports come before a file's other declarations, and bind names in
that file only. Every form binds the path's last segment (or its `as`
name), so `html.Div` works after any import of `std.ui.html`.

| Form | Binds |
|---|---|
| `import std.text;` | `text`: its `pub` names are `text.name` |
| `import std.text as t;` | `t` in its place |
| `import std.math.{sqrt, Pi};` | `math`, and the names listed without a qualifier |
| `import std.slices.*;` | `slices`, and every `pub` name of the package without a qualifier |
| `import std.os as _;` | nothing: the package is only linked in and set up |

`as` only renames a package: `.{ }` and `.*` take no `as`. A path's
last segment names one package per file, so importing `std.os` and
`std.sys.os` is an error until one has an `as`; the same package may be
imported in two forms. When names clash, a local beats a name imported
by `.{ }`, which beats one imported by `.*` (a local that hides an
imported package gets a warning), and a name that two `.*` imports
both export is an error only where it is used, also if the language has
the name. Two things of one name in the lists of two `.{ }` are an error,
and so is a package or a name of a `.{ }` that is called as a declaration
of the importing package is, in whichever of its files: give the package
another name with `as`, and leave the name out of the list. (Of a `.*`, the
package's own declaration is the one meant.)

```gloss-error
import std.math;
import std.text.{split};

fn math() int { 1 }
fn split(s: string) string { s }

fn main() {}
```

```output
math is the name of a declaration of this package, which the import hides: write import std.math as another name
split is the name of a declaration of this package, which the import hides: leave it out here, and write text.split
```

`gloss fmt` leaves imports as they are; `glosstool imports` writes them
one a line in three groups, a blank line between them: the standard
library's, dependencies', then the project's own, each sorted by path,
a plain import before the `.{ }` and `.*` of the same path.

Gloss before 1.0 wrote the path as a string, `import "fmt";`,
`import "gloss/ui/html" as { Div };`, `import "./shapes";`, and several
in a group, `import ( "fmt"; "os" )`. That form is not part of Gloss 1:
each such import is a compile error that names the dotted import to
write, or says why its path has none.

```gloss-error
import "fmt";
import "math" as { sqrt };

fn main() {
	fmt.println(sqrt(4.0));
}
```

```output
string imports are no longer part of Gloss: write import std.fmt; (glosstool imports rewrites a file's imports)
string imports are no longer part of Gloss: write import std.math.{sqrt}; (glosstool imports rewrites a file's imports)
```

`glosstool imports -w` rewrites a file's imports, and the language
server offers the same rewrite as the error's quick fix
([migrating.md](migrating.md), section 12). The packages below the
standard library, once written `"golang/P"`, are `std.runtime.P`, and
the runtime itself `std.runtime`. Only a foreign import still names
what it imports with a string, a C library and no package:
`foreign import libc "system:c";` ([Unsafe and foreign code](#unsafe-and-foreign-code)).

Packages may not import each other in a cycle.

```gloss
// file: main.gl
import std.fmt;
import std.math.{sqrt};
import std.text as t;

import shapes;

fn main() {
	val s = shapes.Square(side: 3);
	fmt.println(t.toUpper(shapes.describe(s)), sqrt(s.area()));
}
// file: shapes/shapes.gl
import std.fmt;

pub struct Square {
	pub side: f64,
}

impl Square {
	pub fn area(self) f64 { self.side * self.side }
}

pub fn describe(s: Square) string {
	return fmt.sprint("a square of ", inner(s));
}

fn inner(s: Square) f64 { s.side }
```

```output
A SQUARE OF 3 3
```

### Visibility

A package-level declaration, a field of a struct and a method are
private to their package unless marked `pub`. The case of a name has
nothing to do with it. The variants of a `pub` enum are all visible.

Outside its package a private type cannot be named, a private
function called, a private field read or set, or a private method
called. A struct with a private field can therefore be made only by
its own package, which is how a package keeps a rule about its values.

```gloss-error
// file: main.gl
import std.fmt;

import shapes;

fn main() {
	val h: shapes.Hidden = shapes.make();
	val c = shapes.Circle(r: 1.0, id: 7);
	fmt.println(shapes.inner(), c.id, c.check(), h);
}
// file: shapes/shapes.gl
pub struct Circle {
	pub r: f64,
	id: int,
}

impl Circle {
	fn check(self) bool { self.r > 0.0 }
}

struct Hidden {
	n: int,
}

pub fn make() Hidden { Hidden(n: inner()) }

fn inner() int { 1 }
```

```output
Hidden is not pub in package shapes
id is a private field of shapes.Circle: only package shapes can set it
inner is not pub in package shapes
id is a private field of shapes.Circle
check is a private method of shapes.Circle
```

A value of a private type can still reach another package, as the
result of a `pub` function; that package can hold and pass it on, and
cannot name its type.

### Opaque types

`opaque` before a `pub` struct, enum or new type (`type T U`) keeps
the making of its values to its own package. Other packages can name
the type, hold, pass and compare its values, read its `pub` fields and
call its `pub` methods, but they cannot:

- construct it, `T(...)`, `{...}` or a tuple where a `T` is expected, or
  convert to or from it (but it goes into an interface, and into a
  union that has it, as any value does);
- declare a variable of it without a value, or leave out a field of
  it when constructing a struct that holds one (its zero value is the
  package's to make);
- name or match an opaque enum's variants;
- give an untyped constant where an opaque new type is wanted.

Its values come from the package's functions, so the package can keep
a rule about them however its fields are marked. An alias cannot be
opaque, and nor can a type that isn't `pub`.

```gloss-error
// file: main.gl
import std.fmt;

import server;

fn main() {
	val s = server.Server(host: "localhost", port: 8080);
	var t: server.Server;
	val st = server.State.Idle;
	val id: server.Id = 7;
	fmt.println(s, t, st, id);
}
// file: server/server.gl
pub opaque struct Server {
	host: string,
	port: int,
}

pub opaque enum State {
	Idle,
	Busy(n: int),
}

pub opaque type Id int;
```

```output
server.Server is opaque: only package server can make one, so it can't be constructed here
t needs a value: server.Server is opaque: only package server can make one, so it has no zero value here
server.State is opaque: only package server can make one, so its variant Idle can't be named here
server.Id is opaque: only package server can make one, so the constant 7 can't become one here
```

```gloss
// file: main.gl
import std.fmt;

import server;

fn main() {
	val s = server.new();
	fmt.println(s.address(), s.state() == server.idle());
}
// file: server/server.gl

pub opaque struct Server {
	host: string,
	port: int,
	state: State,
}

pub opaque enum State {
	Idle,
	Busy(n: int),
}

pub fn new() *Server { &Server(host: "localhost", port: 8080, state: State.Idle) }

pub fn idle() State { State.Idle }

impl Server {
	pub fn address(self) string { self.host + ":" + self.port.toString() }

	pub fn state(self) State { self.state }
}
```

```output
localhost:8080 true
```

### Tests

A file whose name ends in `_test.gl` holds a package's tests. It is
part of the package, and sees its private names, but is compiled only
by `gloss test`. A test file may instead begin `package name_test;`
and be a package of its own, which imports the one it tests and sees what
any importer does.

`gloss test` runs the functions of these forms, each declared at the
start of a line:

```gloss-part
pub fn testName(t: *testing.T) { }      // a test
pub fn benchmarkName(b: *testing.B) { } // a benchmark, with -bench
pub fn fuzzName(f: *testing.F) { }      // a fuzz target, with -fuzz
pub fn exampleName() { }                // an example, if it ends with an // Output: comment
pub fn testMain(m: *testing.M) { }      // runs in place of the tests, and calls m.run()
```

The letter after `test`, `benchmark`, `fuzz` or `example` is not a
lower-case one: `testing(t)` is not a test.

### Scopes

Names are looked up from the innermost block outwards: the block, the
blocks and function around it, the file's imports, the package, and
last the predeclared names ([Predeclared names](#predeclared-names)),
which a `pub` function of the package does not hide
([Names](#names)).
A name is in scope from the end of its declaration to the end of its
block; package-level names are in scope everywhere in the package.

A block may declare a name an outer block has, and the same block may
declare a `val` or `var` name again: the new name hides the old one
from there on, and may have another type. A type is declared once in a
block, and a function's parameters, named results and type parameters
have different names.

```gloss
import std.fmt;

fn main() {
	val n = "42";
	val n = len(n);
	{
		val n = f64(n) * 1.5;
		fmt.println(n);
	}
	fmt.println(n);
}
```

```output
3
2
```

A local name that is declared and never used is an error. `_` takes a
value that is not wanted.

### Predeclared names

These are in scope in every file.

| | |
|---|---|
| Types | `bool` `string` `int` `i8` `i16` `i32` `i64` `uint` `u8` `u16` `u32` `u64` `f32` `f64` `float` `byte` `rune` `any` `error` `void` `comparable` `List` `Map` `Array` `Option` `Result` |
| Values | `true` `false` `nil` `None` `Some` `Ok` `Err` `context` |
| Functions | `len` `cap` `append` `copy` `clear` `delete` `make` `min` `max` `panic` `recover` `print` `println` `inspect` `typeof` `transmute` |

`clone`, `matches`, `echo` and `todo` are operators
([Operators](#operators)). The methods every list, map, string,
`Option` and `Result` has come from the prelude, package `gloss/prelude`,
which every file imports without saying so.

```gloss
import std.fmt;

fn main() {
	var xs: List<int> = make(List<int>, 2, 8);
	xs = append(xs, 5, 7);
	fmt.println(xs, len(xs), cap(xs), min(3, 1, 2), max(1.5, 2));
	val ys = make(List<int>, 2);
	fmt.println(copy(ys, xs[2:]), ys);
	var m: Map<string, int> = {"a": 1, "b": 2};
	delete(m, "a");
	fmt.println(m, len(m));
	clear(m);
	fmt.println(len(m), inspect("a"), inspect(Some(1)));
	val o: ?int = None;
	val r: Result<int, string> = Err("no");
	val e: ?error = nil;
	fmt.println(o, r, e == nil, true && !false);
}
```

```output
[0 0 5 7] 4 8 1 2
2 [5 7]
map[b:2] 1
0 "a" Some(1)
None Err(no) true true
```

## Types

Every value has one type, known when the program is compiled. Two
types are the same type when they are the same named type, or are
written the same way from the same types: `List<int>` is one type
wherever it is written, and so is `(int, string)`.

A type declared with `struct`, `enum`, `interface` or `type T U` is a
*named type*, different from every other type. `type A = T` declares
an *alias*, a second name for the same type.

### Zero values

A variable declared without a value holds its type's zero value:

| Type | Zero value |
|---|---|
| a number | `0` |
| `bool` | `false` |
| `string` | `""` |
| `List<T>`, `Map<K, V>` | `nil`, which is empty |
| `Array<T, N>`, a tuple, a struct | each element or field its zero value |
| `Option<T>` | `None` |
| an enum | its first variant, with a zero payload |
| an interface, a function | `nil` |
| a union with `nil` | `nil` |

So a variable of a function type or an interface may be declared without a
value, and is `nil` until it is given one: calling it, or a method of it,
panics.

The default of a struct's field is no part of the struct's zero value:
`var o: Options;`, a field of the type `Options` that is left out, an
element of `make(List<Options>, 2)` and `m[k]` of a missing key all hold
zeros. `Options()` has the defaults ([Structs](#structs)).

A pointer `*T`, a `sync.Channel`, a `Result` and a union without `nil`
have no zero value, and nor has a type declared from one of these
(`type Parsed Result<int, string>`), a struct, array or tuple that holds one,
an enum whose first variant does, and an [opaque type](#opaque-types)
outside its package, as many of the standard library are
(`sync.Guarded`, `regex.Regex`, `net.Conn`): their functions make them. Wherever a program would come by a value of such a type
that nothing gave it, it is refused:

- a variable or a named result without a value. Only a local variable
  that is itself a `Result` or a union may be declared without one, and
  be given it before it is read; the compiler follows every path to check;
- a field that a construction leaves out and that has no default, in
  `T(f: v)`, `{f: v}`, `T(...v)`, a variant's payload or an element, and
  `T()`;
- `make(List<T>, n)`, `clear(xs)`, and a list or array literal with fewer
  elements than it needs. `make(List<T>, 0, n)` makes a list to append to;
- `m[k]`, which gives something for a missing key: `m.get(k)` is an
  `Option`;
- `v` of `val v, ok = x.(T)`, read where `ok` is not known to be `true`.
  It is known in `if ok { }`, on the right of `ok &&` and `!ok ||`, and
  after an `if !ok { }` that leaves the block; both must be `val`s.

A generic function or type that makes a value of its type parameter `T`
in one of these ways, `T()` or `var x: T;`, or by giving `T` to another
that does, cannot be given such a type.

What only the running program shows panics. `xs[i:j]` with `j` beyond
`len(xs)`, for which the capacity may have room, does if `xs` has elements
of such a type, or of a type parameter's; and a function whose result
has such a type cannot return after a recovered panic
([Panics](#panics)).

```gloss
import std.fmt;

fn main() {
	var i: int;
	var s: string;
	var xs: List<int>;
	var o: ?int;
	var t: (int, bool);
	fmt.println(i, s == "", xs == nil, len(xs), o, t);
}
```

```output
0 true true 0 None (0, false)
```

```gloss-error
struct Node {
	next: *Node,
}

fn main() {
	var n: Node;
	_ = n;
}
```

```output
Node has no zero value (it holds a pointer)
```

```gloss-error
import std.fmt;

struct Link {
	name: string,
	to: *int,
}

enum Step {
	Go(link: Link),
	Stop,
}

var last: Result<int, string>;

fn first<T>(xs: List<T>) T {
	return if len(xs) > 0 { xs[0] } else { T() };
}

fn show(m: Map<string, *int>, x: any) {
	val link: Link = {name: "a"};
	val steps = make(List<Step>, 3);
	val p, ok = x.(*int);
	fmt.println(link.name, len(steps), *m["a"], *p, ok);
	fmt.println(*first([p]));
}

fn main() {}
```

```output
Result<int, string> has no zero value: give last a value
missing field to: *int has no zero value
Step has no zero value (its first variant, Go, holds a pointer); make it empty
m["a"]: *int has no zero value, so a missing key has no value; use m.get("a"), an Option
p may have no value here: *int has no zero value: read it where ok is known to be true
*int has no zero value, and it is given as T to first, which makes a value of T from nothing
```

### Booleans

`bool` has the values `true` and `false`.

### Numbers

| Type | Values |
|---|---|
| `i8` `i16` `i32` `i64` | signed integers of that many bits, in two's complement |
| `u8` `u16` `u32` `u64` | unsigned integers of that many bits |
| `int`, `uint` | 64 bits, signed and unsigned: types of their own, not aliases of `i64` and `u64` |
| `f32`, `f64` | IEEE 754 floating point |
| `float` | an alias of `f64` |
| `byte` | an alias of `u8` |
| `rune` | an alias of `i32`: a Unicode code point |

There are no implicit conversions between numeric types: `T(x)`
converts ([Conversions](#conversions)). There are no complex numbers.

```gloss
import std.fmt;

fn main() {
	var a: int = 7;
	val b: i64 = i64(a);
	var c: u8 = 250;
	var f: float = 2.5;
	val r: rune = 'x';
	val by: byte = 1;
	fmt.println(a, b, c + 10, f64(a) * f, i32(r) == r, u8(by) == by);
	fmt.println(int(f), int(-f), u8(a) << 7, i64(a) * b);
}
```

```output
7 7 4 17.5 true true
2 -2 128 49
```

```gloss-error
fn main() {
	val a: int = 7;
	val b: i64 = a;
	val c: f64 = a;
	_, _ = b, c;
}
```

```output
cannot use a (constant of type int) as i64 value in declaration
cannot use a (constant of type int) as f64 value in declaration
```

### Strings

A `string` is an immutable sequence of bytes, by convention UTF-8
text. `len(s)` is its length in bytes; `s[i]` is the byte at `i`, a
`u8`; `s[i:j]` is the string of bytes `i` up to `j`. `+` joins two
strings, and `==`, `<` and the rest compare them byte by byte. A
`for` over a string gives the code points and where each starts
([For](#for)).

`string(bytes)` and `List<u8>(s)` convert between a string and its
bytes, `string(runes)` and `List<rune>(s)` between a string and its
code points, each copying; `string(r)` of a `rune` is that code point
in UTF-8.

```gloss
import std.fmt;

fn main() {
	val s = "héllo";
	fmt.println(len(s), s[0], s[1:3], s + "!", s < "i");
	fmt.println(len(List<rune>(s)), string(List<u8>(s)[:1]), string('é'));
}
```

```output
6 104 é héllo! true
5 h é
```

### Lists

A `List<T>` is a growable sequence of `T`. It is a reference to
storage: assigning a list or passing it shares its elements, so a
change through one is seen through the other. The zero list is `nil`,
which has no elements and can be appended to.

A list literal `[a, b, c]` makes a new list. Its element type is the
expected one if the context gives one, and otherwise comes from its
elements: the first typed element gives the others their type, which
they must fit, and untyped constants together take their default (`[1,
2.5]` is a `List<f64>`).
`[]` needs a type from its context. `...xs` inside a literal puts in
the elements of the list `xs`; `xs...` is only for a call's last
argument.

`xs[i]` is the element at `i`, counting from 0, and can be assigned
to; `xs[i:j]` is the list of elements `i` up to `j`, sharing storage
with `xs`, and either bound may be left out. `j` may be beyond the
length, up to `cap(xs)`, if the elements have a zero value, which those
hold that were never set ([Zero values](#zero-values)). An index outside
the list panics. `len(xs)` is the number of elements. `xs.push(v)` appends
through a variable, and `append(xs, v...)` returns the longer list.

A list that `pop`, `removeAt`, `remove`, `removeRange`, `retain`,
`compactBy` or `clear` makes shorter keeps its storage, and gives up the
places at its end. Another list over the same storage reads a zero value
there, or, if the elements have none, one of the elements that the list
has or had. That element stays in memory with the storage: `xs = []` lets
go of both.

Lists are not compared with `==`, but for a list against `nil`;
`matches(a, b)` compares them element by element.

```gloss
import std.fmt;

fn main() {
	var xs = [1, 2, 3];
	val same = xs;
	same[0] = 10;
	xs.push(4);
	val tail = xs[2:];
	val all = [0, ...xs, 5];
	fmt.println(xs, same, tail, all, len(all));
	var none: List<string>;
	none.push("first");
	fmt.println(none, matches(xs, [10, 2, 3, 4]));
}
```

```output
[10 2 3 4] [10 2 3] [3 4] [0 10 2 3 4 5] 6
[first] true
```

### Arrays

An `Array<T, N>` holds exactly `N` elements of `T` in place, where
`N` is a constant integer expression, or a constant parameter
([Constant parameters](#constant-parameters)). It is a value: assigning or
passing one copies its elements. `Array<T, N>([a, b, c])` makes one
from a list literal, `Array<T, _>([...])` takes `N` from the literal,
and a list literal where an array is expected is an array. Arrays are
indexed and sliced as lists are (a slice of an array is a list sharing
its elements), and arrays of comparable elements are compared with
`==`.

```gloss
import std.fmt;

fn main() {
	val a = Array<int, 3>([1, 2, 3]);
	var b = a;
	b[0] = 9;
	val c: Array<u8, 1 << 2> = [1, 2, 3, 4];
	fmt.println(a, b, a == b, len(c), c[1:3]);
}
```

```output
[1 2 3] [9 2 3] false 4 [2 3]
```

### Maps

A `Map<K, V>` maps keys of type `K` to values of type `V`. `K` must
be comparable with `==`. Like a list, a map is a reference: assigning
one shares its entries.

A map literal is `{k: v, ...}`, and every entry has a key. Its types are the expected ones, or
come from its entries as a list literal's do; `{}` needs a type from
its context.

`m[k]` is the value at `k`, or `V`'s zero value when `k` is absent;
`val v, ok = m[k]` also says whether it was present, and `m.get(k)`
gives an `Option<V>`. `m[k] = v` sets an entry and `delete(m, k)`
removes one. `m[k]` is a value and no variable, since a map moves its
entries: it has no address, `&m[k]`, a field or an element of it cannot be
assigned to, and a `&self` method cannot be called on it or on a part of
it. Change a copy, and store that. `len(m)` is the number of entries. The zero map is `nil`:
it reads as empty, and the first write to a `nil` map held in a
variable, a field or an element allocates it.

A `for` over a map visits its entries in no particular order, which
may differ from one run to the next.

```gloss
import std.fmt;

fn main() {
	val ages = {"ada": 36, "bob": 41};
	ages["cy"] = 7;
	delete(ages, "bob");
	val v, ok = ages["bob"];
	fmt.println(len(ages), ages["ada"], v, ok, ages.get("cy"), ages.get("dee"));
	var counts: Map<rune, int>;
	for r in "hello" {
		counts[r]++;
	}
	fmt.println(counts['l']);
}
```

```output
2 36 0 false Some(7) None
2
```

```gloss-error
fn main() {
	val m: Map<List<int>, string> = {};
	_ = m;
}
```

```output
List<int> cannot be a map's key
```

```gloss-error
struct Count {
	n: int,
}

impl Count {
	fn next(&self) int { self.n++; self.n }
}

fn main() {
	val m: Map<string, Count> = {"a": Count(n: 1)};
	val p = &m["a"];
	m["a"].n = 2;
	val n = m["a"].next();
	_, _ = p, n;
}
```

```output
cannot take the address of m["a"]: m["a"] is a map's value, not a variable: change a copy of it, and store that in the map
cannot assign to m["a"].n: m["a"] is a map's value, not a variable: change a copy of it, and store that in the map
cannot call &self method next on m["a"]: m["a"] is a map's value, not a variable: change a copy of it, and store that in the map
```

### Tuples

A tuple type `(A, B)` holds one value of each of its types, in order. Its
elements have no names; a struct's fields do.
`(a, b)` makes one, `t.0` and `t.1` are its elements (`t.0.1` is an
element of the tuple `t.0`), and `(a,)` is a tuple of one. A tuple is a value: assigning copies it. Tuples of
comparable types are compared with `==`.

Where a tuple type is expected each element of a literal converts to
its element's type as it would alone: `(2.0, 'a')` is an `(int, u8)`.

A tuple is taken apart by naming its elements without parentheses:
`val a, b = t`. A function with several results returns a tuple
([Functions](#functions)).

```gloss
import std.fmt;

fn main() {
	val t = (1, "one", true);
	val n, name, _ = t;
	var pair: (string, int) = ("a", 1);
	pair.1 = 2;
	fmt.println(t.0, n, name, pair, t == (1, "one", true));
	val nested = ((1, 2), 3);
	fmt.println(nested.0.1);
}
```

```output
1 1 one (a, 2) true
2
```

`void` is the type with one value, `void()`: the result of a function
that returns nothing, and the `T` of a `Result<void, E>`. `()`, a tuple
of nothing, is another way to write both the type and its value.

### Structs

A struct is a named collection of fields.

```gloss-part
struct Name {
	field: Type,
	pub field: Type,
	field: Type = default,
}
```

A struct value is made by calling the type: `T(a, b)` gives every
field in order, and `T(f: a, g: b)` gives fields by name, in any
order, the rest taking their defaults. A field's default is the value
written after `=` in its declaration, evaluated each time it is
needed, and otherwise the zero value of its type. (In a generic struct
it cannot depend on the type parameters, and it cannot make a value that
needs the same default again.) The two forms do not mix. Where the context expects the struct type, the name may be left
out: `{f: a}` or `{a, b}`, which gives every field too. `{}` is `T()`.

`T(...v, f: a)` copies into the new value each field of the struct `v`
that `T` has by the same name; later fields and spreads win over
earlier ones, and a field that nothing gives has its default. `v` may be a pointer to a struct; anything else is an
error, and so is a field of another type that no later one sets.

`v.f` reads a field and, for a variable, can be assigned to. A struct
is a value: assigning or passing one copies its fields. Structs whose
fields are all comparable are compared with `==`, field by field.

A field may be named by a keyword. `struct { ... }` without a name is
an anonymous struct type, the same type wherever it is written with
the same fields: their names, types, tags and `pub`, in one order. A field
that is not `pub` belongs to its package, so with one the struct is another
type in each package that writes it.

```gloss
import std.fmt;

struct Options {
	name: string,
	retries: int = 3,
	tags: List<string> = ["web"],
}

struct Point {
	x: int,
	y: int,
}

fn origin() Point { return {x: 0, y: 0}; }

fn main() {
	val o = Options(name: "api");
	val p = Options(...o, retries: 5);
	var a = Point(1, 2);
	val b = a;
	a.x = 10;
	fmt.println(o, p, a, b, origin() == Point(), a == b);
}
```

```output
{api 3 [web]} {api 5 [web]} {10 2} {1 2} true false
```

### Enums

An enum is a named type whose values are each one of its variants. A
variant has no payload, a positional payload, or a payload of named
fields.

```gloss-part
enum Name {
	Plain,
	Positional(Type, Type),
	Named(field: Type, field: Type),
	@default Marked,
}
```

`Name.Variant` and `Name.Variant(...)` make a value; where the context
expects the enum, the `Name.` may be left out. A payload with named
fields is given by name or in order, and fields left out are zero, if
their types have a zero value.
`Name()` is the variant marked `@default`, and is an error for an enum
that marks none. A variant has no number or other value of its own.

A payload is reached only by matching ([Patterns](#patterns)). Enums
whose payloads are comparable are compared with `==`: the same variant
with equal payloads. An enum does not convert to a number.

An enum may hold itself in a variant other than its first: the
compiler keeps such a variant behind a pointer it manages.

```gloss
import std.fmt;

enum Shape {
	Empty,
	Circle(r: f64),
	Rect(w: f64, h: f64),
}

enum Expr {
	Num(int),
	Add(Expr, Expr),
}

fn eval(e: Expr) int {
	match e {
		Num(n) => n,
		Add(a, b) => eval(a) + eval(b),
	}
}

fn main() {
	val s = Shape.Circle(r: 1.5);
	var t: Shape = Rect(w: 2, h: 3);
	var zero: Shape;
	fmt.println(s == Shape.Circle(r: 1.5), t == s, zero == Shape.Empty);
	fmt.println(eval(Add(Num(1), Add(Num(2), Num(3)))));
}
```

```output
true false true
6
```

### Options

`Option<T>`, also written `?T`, is the prelude's enum of `Some(T)`
and `None`: a value that may be missing. Its zero value is `None`.
[Errors and missing values](#errors-and-missing-values) gives its
operators.

```gloss
import std.fmt;

fn find(xs: List<string>, want: string) ?int {
	for i, x in xs {
		if x == want {
			return Some(i);
		}
	}
	return None;
}

fn main() {
	val xs = ["a", "b"];
	var zero: Option<int>;
	fmt.println(find(xs, "b"), find(xs, "z"), zero);
	if val Some(i) = find(xs, "a") {
		fmt.println("at", i);
	}
	fmt.println(find(xs, "z") ?? -1, find(xs, "b").isSome());
}
```

```output
Some(1) None None
at 0
-1 true
```

### Pointers

A `*T` points to a variable of type `T`. `&x` is a pointer to the
variable, field or element `x`, and `&T(...)` makes a new value and
points to it, as `&` of any other expression that is no variable does
(`&(a + b)`, `&f()`). `*p` is the variable pointed to; `p.f` and `p.m()` reach
through the pointer without it. Pointers are compared with `==`: equal
when they point to the same variable.

A `*T` always points to something: there is no nil pointer and no
pointer arithmetic. A pointer that may be missing is a `?*T`, which is
stored as the pointer alone. A `*T` goes wherever a `?*T` is expected,
without `Some`.

A `?*T` variable that has been tested against `None` is a `*T` where
the test says it is present: in the block of `if p != None`, after
`if p == None { return; }`, in the body of `for p != None`, and on the
right of `p != None &&`. Behind an `if` or a `match` it is one if every
branch that gets there has left it so. Assigning to it ends that. A path
such as `p.next` and a variable of the package are narrowed too, until
something may run other code or store through a pointer: a call, a
pipeline, a template or `echo` (which call `string` methods), an
element, a `yield`, a loop over an iterator, a default value. So is a
local that a function in the body assigns to, or that `&` points to.
Within a function in the body, and the block of a `defer`, which run at
another time, nothing is narrowed yet.

```gloss
import std.fmt;

struct Node {
	value: int,
	next: ?*Node,
}

fn sum(list: ?*Node) int {
	var total = 0;
	var p = list;
	for p != None {
		total += p.value;
		p = p.next;
	}
	return total;
}

fn main() {
	var count = 1;
	val p = &count;
	*p += 1;
	val list = &Node(value: 1, next: Some(&Node(value: 2, next: None)));
	fmt.println(count, p == &count, sum(list), sum(None));
}
```

```output
2 true 3 0
```

```gloss-error
fn main() {
	var p: *int = nil;
	_ = p;
}
```

```output
nil is not a pointer
```

### Function types

`fn(A, B) R` is the type of a function taking an `A` and a `B` and
returning an `R`; `fn(A)` returns nothing, and `fn() (R, S)` returns
two results. Parameters may be named in the type, all of them, which
changes nothing. The zero value is `nil`, and calling it panics. Function
values are compared only with `nil`.

```gloss
import std.fmt;

fn apply(f: fn(int, int) int, a: int, b: int) int {
	return f(a, b);
}

fn divmod(a: int, b: int) (int, int) {
	return a / b, a % b;
}

fn main() {
	val add: fn(a: int, b: int) int = (a, b) => a + b;
	val both: fn(int, int) (int, int) = divmod;
	val log: fn(string) = s => { fmt.println("log:", s); };
	var later: ?fn() int = None;
	fmt.println(apply(add, 2, 3), later.isNone());
	val q, r = both(7, 2);
	fmt.println(q, r);
	log("done");
	later = Some(() => 4);
	if val Some(f) = later {
		fmt.println(f());
	}
}
```

```output
5 true
3 1
log: done
4
```

### Interfaces

An interface is a named set of methods. A type *implements* it when
it has those methods, with no declaration needed, and a value of such
a type can then be assigned to a variable of the interface type, which
holds the value together with its type.

```gloss-part
interface Name {
	fn method(self, x: Type) Result;
	fn withDefault(self) Result { body }
	Other;
}
```

A method written with a body is a *default*: a type that declares
`impl Name for T` gets it without writing it ([Methods](#methods)).
A parameter of a method may have a default value, as a function's
([Functions](#functions)): a call through the interface that leaves the
argument out evaluates it, and so does one of a method that a type got
from the interface. A type's own method has the defaults written there, or
none. So the static type of what the method is called on decides, and not
the type of the value in the interface. In a generic interface a default
value is a constant or the type parameter's zero value, `T()`.
Naming another interface includes its methods.

`any` is the interface with no methods: every value can be assigned
to it. `error` is the interface with one method, `error() string`.

The zero value of an interface is `nil`. Two interface values are
equal when they hold the same type and equal values; comparing ones
that hold a type without `==` panics.

`v.(T)` is the `T` held by the interface value `v`, and panics if it
holds another type; `val x, ok = v.(T)` reports that instead. When `T`
is an interface, it is `v` as a `T`, if the type `v` holds implements
`T` ([by its methods' names as declared](#names)).
`match typeof(v)` chooses by the type held ([Match](#match)).
`typeof(v)` is written only there, as a match's subject: it is not a
value, and `inspect(v)` is the text of what `v` holds.

```gloss
import std.fmt;

interface Shape {
	fn area(self) f64;
}

struct Square {
	side: f64,
}

impl Square {
	fn area(self) f64 { self.side * self.side }
}

fn describe(v: any) string {
	match typeof(v) {
		int => fmt.sprint("the number ", v + 1),
		Shape => fmt.sprint("a shape of area ", v.area()),
		_ => "something else",
	}
}

fn main() {
	val s: Shape = Square(side: 2);
	val sq, ok = s.(Square);
	fmt.println(s.area(), sq.side, ok);
	fmt.println(describe(41), describe(s), describe("text"));
}
```

```output
4 2 true
the number 42 a shape of area 4 something else
```

```gloss
import std.fmt;

interface Log {
	fn line(self, text: string, level: int = 1) string;
	fn blank(self, n: int = 2) string { self.line("", n) }
}

struct Plain {}

impl Log for Plain {
	fn line(self, text: string, level: int = 9) string { `[${level}]${text}` }
}

fn main() {
	val p = Plain();
	val l: Log = p;
	fmt.println(p.line("a"), l.line("a"), p.blank(), l.blank(3));
}
```

```output
[9]a [1]a [2] [3]
```

An interface may also list types, `~int | ~f64`, where `~T` means
every type declared from `T`. Such an interface, one that includes it, and
one with `comparable` are only constraints on a type parameter
([Generics](#generics)). A constraint is the type of no value: it is an error
as the type of a variable, a field, a parameter, a result or an element, as a
type argument, and in a conversion or a test. It may stand after `type`, which
gives it another name.

```gloss-error
import std.cmp;

interface Number { ~int | ~f64; }

struct Range {
	low: cmp.Ordered,
}

fn sum(xs: List<Number>) f64 { 0 }

fn main() {}
```

```output
cmp.Ordered is a constraint, and no value's type: it says what a type parameter may stand for, <T cmp.Ordered>
Number is a constraint, and no value's type: it says what a type parameter may stand for, <T Number>
```

### Unions

A union type `A | B` holds a value of one of its member types. The
order of the members does not matter, and `nil` may be a member. A
value of a member type goes wherever the union is expected. A constant
is of its own type's member (an `int`, for `1`) if that is one that
can hold it, and otherwise of the first member that can. An alias of a
union stands for its members in another; a type declared from one
(`type U A | B;`) is a member of its own. A type that is named twice is one
member, a union of one member is that type (`int | int` is `int`), and
`nil` alone makes no union.

`v is T` reports whether the union `v` holds a `T` (or, `v is nil`,
holds nothing). Where a test of a variable is known to have passed
the variable has the member type: in the block of `if v is T` and on
the right of `v is T &&`. A `match` on a union names its member types,
and in each arm the value has that type ([Match](#match)).

The variable is a **copy** there, of the member that the test has found.
What is written to a copy would be lost, so nothing of it can be changed
where it has the member type: not the name, a field or an element in it,
its address cannot be taken, nor a method called on it that takes
`&self`. What a pointer or a list in it leads to can change. To change the
value, change a variable of its own (`var own = v;`), and assign to `v`
where it has the union's type again, behind the block or in an `else`. It
is the same with a name in an arm of `match typeof(v)`, whatever the type
of `v` is.

A union with `nil` has the zero value `nil`; another has none. Unions
of comparable types are compared with `==`.

```gloss
import std.fmt;

type ID = int | string;
type JSON f64 | string | bool | List<JSON> | Map<string, JSON> | nil;

fn show(id: ID) string {
	if id is int && id < 0 {
		return "nobody";
	}
	match id {
		int => fmt.sprint("#", id + 0),
		string => "@" + id,
	}
}

fn depth(j: JSON) int {
	match j {
		List<JSON> => 1 + j.map(depth).reduce((a, b) => max(a, b), 0),
		_ => 0,
	}
}

fn main() {
	fmt.println(show(7), show(-1), show("ada"), depth([1.0, [true, [nil]]]));
}
```

```output
#7 nobody @ada 3
```

```gloss-error
fn main() {
	var id: int | string = 1;
	if id is int {
		id += 1;
	}
}
```

```output
cannot assign to id: id is a copy here, the int that the test has found in it, and the change would be lost: change a variable of your own (var own = id;), and assign to id behind the block
```

### Type declarations

`type Name T;` declares a new named type with the same values as
`T`. It has none of `T`'s methods and does not mix with `T` without a
conversion; untyped constants still become it. `type Name = T;`
declares an alias: the same type under another name. Both may take
type parameters.

```gloss
import std.fmt;

type Celsius f64;
type Pair<T any> = (T, T);

impl Celsius {
	pub fn string(self) string { fmt.sprintf("%.1f°C", f64(self)) }
}

fn main() {
	val c: Celsius = 21.5;
	val p: Pair<int> = (1, 2);
	fmt.println(c, f64(c) * 2, p.0 + p.1);
}
```

```output
21.5°C 43 3
```

### Conversions

`T(x)` converts `x` to the type `T`:

- between numeric types. An integer converted to a narrower one keeps
  its low bits. A float converted to an integer drops the fraction,
  and out of range gives the nearest value the type has: its maximum,
  its minimum, or 0 for a NaN;
- between a named type and the type it was declared from, or two types
  declared from the same one;
- between `string` and `List<u8>` or `List<rune>`, and from a `rune`
  to a `string`;
- to an interface the value's type implements, and to a union the
  type is a member of.

A constant converted to a type must fit it. Where the type is a type
parameter it must fit each type that may stand for it, and the result
is no constant: `T(7) / T(2)` is 3 for an `int` and 3.5 for an `f64`.

`transmute(T) x` is the bits of `x` read as a `T` of the same size;
neither type may hold a pointer. (The size of an enum or a union is the
compiler's to choose, and it has no such conversion.)

```gloss
import std.fmt;

fn main() {
	var big = 1e10;
	var f = 2.9;
	var n = 300;
	fmt.println(int(f), int(-f), i8(big), u8(-f), u8(n), f64(n) / 7);
	fmt.printf("%#x\n", transmute(u64) 1.0);
}
```

```output
2 -2 127 0 44 42.857142857142854
0x3ff0000000000000
```

## Declarations

### Variables

```gloss-part
val name = value;
val name: Type = value;
var name = value;
var name: Type;
val a, b = value, value;
val a, b = tuple;
```

`val` and `var` declare a name in a function. A `var` may be assigned
again and a `val` may not. That is all `val` promises: it fixes the
name, not what the value holds, so the fields of a struct held in a
`val` and the elements of a list held in one can still be changed.

The type is the one written, or else the type of the value; an
untyped constant gives its default type ([Constants](#constants)).
A `var` with a type and no value holds the zero value
([Zero values](#zero-values)).

Several names take several values, or the elements of one tuple, such
as the results of a call. No two of them are the same, but for `_`.
Each `val` and `var` in a function is written by itself: a group, `var ( a = 1; b = 2; );`, is for package level.

A `val` whose value is a constant expression is itself a constant: it
may give an array its length. One whose address the function takes, by
`&x` or by a `&self` method of it, called or taken as a value, is not:
it is a variable of the constant's default type, and like any other
`val` it holds what is stored through the pointer. (In an arm of a `match`
whose pattern is its name, it is the constant that the pattern tests, and
has no address.)

```gloss
import std.fmt;

fn main() {
	val x = 1;
	val p = &x;
	*p = 3;
	fmt.println(x);
}
```

```output
3
```

At package level a variable is declared with `var`, optionally `pub`.
Package-level variables are set before `main` runs, each after the
ones its value uses, whatever order they are written in. A value
uses a variable if it names it, or names a function of the package
that does, whether or not the function is called then. In
`var a, b = v, w` each has its own place, by its own value. A variable
whose value uses the variable itself, or two that use each other,
have no such order and are an error; a function `init`, which runs
after the package's variables are set, can give such a variable its
value. What belongs to a function or a type counts with it: the default
values of its parameters or fields, and for a method that a type has
from an interface the interface's. A value that becomes one of an
interface, an `any` or a `${v}` among them, may have its methods called by
whoever gets it, so the variables that these use, and those of what the
value holds, are set before as well. Where that is not possible, since they
need the variable themselves, they may be read as their zero value; if one
has none, a `*T` for instance, it is an error. Make such a variable a `?*T`
that `init` sets.

```gloss
import std.fmt;

var total = base * 2;
var base = 21;

struct Point {
	x: int,
	y: int,
}

fn main() {
	val p = Point(1, 2);
	p.x = 10;
	var n: int;
	n += total;
	val q, r = n / 5, n % 5;
	val size = 2 + 1;
	var grid: Array<int, size>;
	fmt.println(p, n, q, r, len(grid));
}
```

```output
{10 2} 42 8 2 3
```

```gloss-error
var limit = clamp(10);

fn clamp(n: int) int {
	if n > limit { limit } else { n }
}

fn main() {}
```

```output
initialization cycle: the value of limit uses limit itself
```

```gloss-error
fn main() {
	val x = 1;
	x = 2;
}
```

```output
cannot assign to x: it is declared with val
```

### Constants

```gloss-part
const Name = value;
const Name: Type = value;
```

`const` declares a constant at package level. Its value is a constant
expression: literals, other constants, operators, conversions, and
`len` of a constant string, worked out when the program is compiled.

A constant declared without a type, like a literal, is *untyped*. An
untyped numeric constant has no size: it is exact, however large, and
takes the type its use needs, which must be able to hold it: beside a
`u64` it is a `u64`, which `-1` and `^7` are not (`x &^ 7` clears
bits). Beside or as a `T ~int | ~f64` it must be a value of each type that
`T` may be: `x == 2.0` and `return 2.0` are right, and `x == 2.5` is not. In `1 << n` with a variable `n` the 1 takes the type of its place
too, which must be one of whole numbers, and all that a type parameter
may be: `f64(int(1) << n)`, not `f64(1 << n)`, and `T(int(1) << n)` for a
`T ~int | ~f64`. A `u8` can't hold the 300 of `u8(300 << n)`, or the -1 of
`u8(-1 << n)`, whatever `n` is. In `string(1 << n)` it is an `int`. Where
nothing gives a type, an integer constant is an `int`, a
floating-point one an `f64`, a character a `rune`, a string a
`string` and a boolean a `bool`.

A constant is a value and not a variable: it has no address. `&K` is
an error, as is calling a `&self` method on it or taking one as a
value (`K.grow`), for a constant of another package (`&math.Pi`), a
type's own (`&i8.Max`) and a constant parameter too. Point to a
variable that has its value: `var v = K;` and `&v`, or a `val` of it,
which is a variable once its address is taken
([Variables](#variables)).

```gloss
import std.fmt;

const Big = 1 << 100;
const Small = Big >> 98;
const Limit: i8 = 100;
const Greeting = "hello, " + "world";

fn main() {
	var a: u8 = Small;
	var b: f32 = Small;
	fmt.println(a, b, Big / 1e29, Limit, len(Greeting));
}
```

```output
4 4 12.676506002282293 100 12
```

```gloss-error
import std.math;

const Limit = 100;

fn main() {
	val p = &Limit;
	val q = &math.Pi;
	_, _ = p, q;
}
```

```output
cannot take the address of Limit: Limit is a constant: point to a variable that has its value (var v = Limit; then &v)
cannot take the address of math.Pi: math.Pi is a constant
```

A `const` whose value is not a constant expression (a call of a
function, a list, a map, a struct or an enum value) is a **computed
constant**. Its value is worked out once, when the program starts,
with the package's variables and in the same order
([Packages and programs](#packages-and-programs)). After that nothing
changes it: the name cannot be assigned, nor a field or an element
reached through it, nor its address taken, nor a method called on it
that takes `&self`, nor an array sliced, since the slice shares its
elements (`var v = Table;` and `v[:]`). It is how a package names an error, a table or a
default value.

A computed constant is a value of the running program, so it cannot
be used where the compiler needs a number, as the length of an array
is. A list or map copied out of one (`var mine = Primes;`) still
refers to the same elements, as any copy of a list does; `clone`
makes a separate one.

```gloss
import std.errors;
import std.fmt;

struct Point {
	x: int,
	y: int,
}

const ErrEmpty = errors.new("empty");
const Primes = [2, 3, 5, 7];
const Origin = Point(x: 0, y: 0);
const Total = sum(Primes);

fn sum(xs: List<int>) int {
	var n = 0;
	for x in xs {
		n += x;
	}
	n
}

fn first(xs: List<int>) Result<int, error> {
	if len(xs) == 0 {
		return Err(ErrEmpty);
	}
	Ok(xs[0])
}

fn main() {
	fmt.println(first([]) == Err(ErrEmpty), first(Primes), Origin, Total);
}
```

```output
true Ok(2) {0 0} 17
```

```gloss-error
import std.errors;

const ErrEmpty = errors.new("empty");
const Primes = [2, 3, 5, 7];
const Size = len(Primes);

var table: Array<int, Size>;

fn main() {
	ErrEmpty = errors.new("other");
	Primes[0] = 1;
	Primes.push(11);
	val p = &Primes;
}
```

```output
array length Size is not a constant integer
cannot assign to ErrEmpty: ErrEmpty is a constant
cannot assign to Primes[0]: Primes is a constant
cannot call &self method push on Primes: Primes is a constant
cannot take the address of Primes: Primes is a constant
```

### Functions

```gloss-part
fn name(param: Type, param: Type = default, rest: ...Type) Result {
	body
}
```

A function has parameters, and a result type or none. Each parameter
has its type after its name, `a: int, b: int`: names don't share one. The
body's last expression, written without a `;`, is the result
([Blocks as values](#blocks-as-values)); `return value;` returns from
anywhere. A function with a result must give one on every path.

**Parameters** are immutable: a function cannot assign to a parameter
or to a field of one. It changes a caller's variable through a
pointer, and what a list or map parameter refers to is shared with
the caller.

A trailing parameter may have a **default**, an expression evaluated
by each call that leaves the argument out. Every parameter after one
with a default has one too.

The last parameter may be **variadic**, `name: ...T`: the call gives
any number of `T`s, which the function receives as a `List<T>`.
`...xs` in a call passes the list `xs` as those arguments.

A **call** gives its arguments in order, or all by name in any order:
`f(a: 1, b: 2)`. `:name` is short for `name: name`. A call with names
may leave out any parameter that has a default. `...t` in a call
gives the elements of the tuple `t` as arguments.

A function with several **results** has a tuple as its result type,
and `return a, b;` returns one. The call is used as a tuple, or its
results are named apart: `val q, r = divmod(7, 2);`. A result that is a
union does not become a wider one on the way, in an assignment, a `return`
or an argument: `val a, b = f();` first, then use `a`. A call, or a
pipeline into a function, that is the one argument of a function that
takes several gives it each of its results: `f(divmod(7, 2))` is
`f(3, 1)`. So it is with a function whose one parameter is variadic,
unless that takes tuples. No default is used beside them.

```gloss
import std.fmt;

fn divmod(a: int, b: int) (int, int) {
	return a / b, a % b;
}

fn greet(name: string, greeting: string = "hello", times: int = 1) string {
	var out = "";
	for _ in times {
		out += greeting + " " + name + "! ";
	}
	out
}

fn sum(base: int, rest: ...int) int {
	var total = base;
	for n in rest {
		total += n;
	}
	total
}

fn main() {
	val q, r = divmod(17, 5);
	val both = divmod(17, 5);
	fmt.println(q, r, both.0, divmod(...both));
	fmt.println(greet("ada"), greet("bob", "hi"), greet(times: 2, name: "cy"));
	val name = "dee";
	fmt.println(greet(:name), sum(1), sum(1, 2, 3), sum(1, ...[4, 5]));
}
```

```output
3 2 3 (1, 1)
hello ada!  hi bob!  hello cy! hello cy! 
hello dee!  1 6 10
```

```gloss-error
fn bump(n: int) {
	n = n + 1;
}

fn main() {
	bump(1);
}
```

```output
cannot assign to n: parameter n is immutable
```

Functions are declared at package level or in an `impl`, in any
order, and may call themselves and each other. Inside a function, a
function is a value made by an arrow function.

### Arrow functions

```gloss-part
(a: Type, b: Type) => expression
(a: Type, b: Type) => { statements }
x => expression
```

An arrow function is a function value. Where the context gives its
type (an argument for a parameter of function type, a variable
declared with one), the parameter types are left out, and it may name
fewer parameters than the type has. Its result type is that of its
body.

It is a closure: it uses the variables in scope where it is written,
and those variables live as long as it does. Each time round a loop
is a new set of the loop's variables.

```gloss
import std.fmt;

fn counter() fn() int {
	var n = 0;
	return () => {
		n++;
		n
	};
}

fn apply<T, U any>(xs: List<T>, f: fn(T) U) List<U> {
	var out: List<U> = [];
	for x in xs {
		out.push(f(x));
	}
	out
}

fn main() {
	val next = counter();
	next();
	val double = (x: int) => x * 2;
	var each: List<fn() int> = [];
	for i in 3 {
		each.push(() => i * 10);
	}
	fmt.println(next(), double(21), apply([1, 2], x => fmt.sprint("#", x)), each[0](), each[2]());
}
```

```output
2 42 [#1 #2] 0 20
```

### Methods

```gloss-part
impl Type {
	fn method(self, param: Type) Result { body }
	fn changing(&self, param: Type) { body }
	fn static(param: Type) Self { body }
}
```

An `impl` block gives a type its functions. A type may have several
blocks, in any files of its package.

A function whose first parameter is `self` is a **method**, called on
a value: `v.method(a)`. `self` is that value, immutable like any
parameter. With `&self` the method works on the variable it is called
on and can change it; it is called on something that has an address: a
variable, a field or element of one, or through a pointer. The address
is taken by the call. A new value, `Foo(1)` or what a call returns, is a
variable of its own for this if the method has a result: `Foo(1).set("a")
.inc()` makes a value in steps, and a change that the last result doesn't
have is gone. Without a result nothing would be left of the call, and it
is an error. A map's value `m[k]` is no such variable, whatever the method
returns.

A function without `self` is **static**, called on the type:
`Type.static(a)`. In an `impl`, `Self` is the block's type.

A private field and a `pub` method may have one name: `v.size` is the
field and `v.size()` calls the method. A field and a method that are
both `pub`, or both private, need two names.

A method named `string`, taking `self` and returning a `string`, is
how the `fmt` package prints the value.

`v.method` without a call is a function value bound to `v`, and
`Type.method` is the method as a function whose first parameter is
the value. An `&self` method is a function of a pointer, written
`(*Type).method`: `Type.method` is an error for one.

```gloss
import std.fmt;

struct Rect {
	width: int,
	height: int,
}

impl Rect {
	fn square(side: int) Self {
		Self(width: side, height: side)
	}

	fn area(self) int { self.width * self.height }

	fn scale(&self, by: int) {
		self.width *= by;
		self.height *= by;
	}

	pub fn string(self) string {
		fmt.sprint(self.width, "x", self.height)
	}
}

fn main() {
	val r = Rect.square(2);
	r.scale(3);
	val area = r.area;
	val grid = [Rect(1, 1)];
	grid[0].scale(5);
	fmt.println(r, area(), Rect.area(r), grid);
}
```

```output
6x6 36 36 [5x5]
```

```gloss-error
struct Counter {
	n: int,
}

impl Counter {
	fn bump(self) {
		self.n++;
	}
}

fn main() {}
```

```output
receiver self is immutable: take &self to change it
```

### Implementing an interface

A type implements an interface by having its methods; nothing need be
declared. `impl Interface for Type { ... }` declares it, which does
two things: the compiler checks there that the type implements the
interface, and the type gets the interface's default methods that it
does not write itself. The block may hold methods of the interface.

```gloss
import std.fmt;

interface Shape {
	fn area(self) f64;
	fn name(self) string { "shape" }
	fn describe(self) string {
		fmt.sprint(self.name(), " of area ", self.area())
	}
}

struct Square {
	side: f64,
}

impl Shape for Square {
	fn area(self) f64 { self.side * self.side }
	fn name(self) string { "square" }
}

struct Blob {}

impl Shape for Blob {
	fn area(self) f64 { 1.5 }
}

fn main() {
	val shapes: List<Shape> = [Square(side: 2), Blob()];
	for s in shapes {
		fmt.println(s.describe());
	}
}
```

```output
square of area 4
shape of area 1.5
```

```gloss-error
interface Shape {
	fn area(self) f64;
}

struct Blob {}

impl Shape for Blob {}

fn main() {}
```

```output
Blob does not implement Shape: missing method area
```

### Extension methods

An `impl` may name a type its package does not declare: a built-in
type, a type of another package, one instance of a generic type
(`impl Door<Open>`), or every instance that meets a constraint
(`impl<T Number> List<T>`). Its methods are *extension methods*.

An extension method is called like any other, in the files of the
package that declares it and in files that import that package. An
extension method with the name of a field or method the type has
itself is an error: the type's own would always be the one found.
Calling a name that two imported packages both add to a type is an
error.

```gloss
import std.fmt;

interface Number { ~int | ~f64; }

impl string {
	fn shout(self) string { self + "!" }
}

impl<T Number> List<T> {
	fn total(self) T {
		var t: T;
		for x in self {
			t += x;
		}
		t
	}
}

fn main() {
	fmt.println("hello".shout(), [1, 2, 3].total(), [0.5, 0.25].total());
}
```

```output
hello! 6 0.75
```

### Overload sets

`fn name = { f, g, h }` names a set of functions. A call of the name
calls the one member whose parameters the arguments fit, chosen when
the program is compiled; the members stay ordinary functions. A set is
declared at package level, and is no member of a type.

```gloss
import std.fmt;

fn showInt(n: int) string { fmt.sprint("int ", n) }
fn showText(s: string) string { "text " + s }
fn showPair(a: int, b: int) string { fmt.sprint("pair ", a, ",", b) }

fn show = { showInt, showText, showPair }

fn main() {
	fmt.println(show(1), show("one"), show(1, 2));
}
```

```output
int 1 text one pair 1,2
```

## Expressions

### Operators

From the loosest binding to the tightest. Operators on one row bind
equally and group from the left.

| Operators | |
|---|---|
| `\|\|` `??` | or; an Option's value or a default |
| `&&` | and |
| `==` `!=` `<` `<=` `>` `>=` `is` | comparison; a union's member type |
| `\|>` | pipeline |
| `+` `-` `\|` `^` | sum, difference, bitwise or, bitwise exclusive or |
| `*` `/` `%` `<<` `>>` `&` `&^` | product, quotient, remainder, shifts, bitwise and, bit clear |
| `-x` `+x` `!x` `^x` `&x` `*x` `clone x` | prefix: negation, not, bitwise complement, address, pointer's variable, deep copy |
| `x.f` `x?.f` `x[i]` `x[i:j]` `x(args)` `x?` `x.(T)` | postfix |

`echo` takes everything after it as its operand: `echo n * 2` prints
and is `n * 2`.

The two operands of an arithmetic operator, a comparison or a bitwise
operator have the same type, which is the type of the result (`bool`
for a comparison). An untyped constant takes the other operand's
type. Nothing else converts: an `int` and an `i64` do not mix.

```gloss-error
fn main() {
	var a: int = 1;
	var b: i64 = 2;
	_ = a + b;
}
```

```output
mismatched types int and i64
```

**Integers.** `+`, `-` and `*` wrap round on overflow, in two's
complement. `/` drops the fraction, rounding toward zero, and `%` is
the remainder of that division, with the sign of the left operand;
dividing by zero panics. `x << n` and `x >> n` shift by `n` bits,
where `n` is any integer, of any type (in `b << (1 << m)` the 1 is an
`int`, whatever `b` is); a shift by the type's width or more gives 0
(or -1, shifting a negative number right, which keeps the sign), and
a negative count panics.

**Floats.** `+`, `-`, `*` and `/` follow IEEE 754: dividing by zero
gives an infinity or a NaN, not a panic. There is no `%` of floats.

**Strings.** `+` joins two strings.

**Comparison.** `==` and `!=` compare two values of one comparable
type: numbers, strings, booleans, pointers, and the tuples, arrays,
structs, enums, unions and Options made of them. Lists, maps and
functions compare only with `nil`. `<`, `<=`, `>` and `>=` order
numbers and strings.

**Logic.** `a && b` and `a || b` evaluate `b` only when `a` does not
decide the result.

```gloss
import std.fmt;

fn main() {
	var a: i8 = 127;
	a++;
	var n = 70;
	var one = 1;
	var zero = 0.0;
	fmt.println(a, 7 / 2, -7 / 2, -7 % 3, one << n, -8 >> 1, 6 &^ 2, 6 ^ 3, ^1);
	fmt.println(1 / zero, 1 + 2 * 3, 1 | 2 & 3, 1 < 2 && !(2 < 1), "a" + "b" < "b");
}
```

```output
-128 3 -3 -1 0 -4 4 5 -2
+Inf 7 3 true true
```

**Order.** Operands are evaluated from left to right, and the arguments
of a call in the order they are written in, given by name or not. Each
has its value before the next is evaluated: in `n + f()` an `n` that `f`
changes is the one from before, as it is in `f(n, { n = 5; n })` and in
`n += f()`. A receiver is an operand too: if `m` takes its receiver as
`self`, then `x.m`, called or not, copies the value there, also when `x`
is a pointer to it or of a type parameter. The place that is assigned to,
indexed or sliced is no operand, but its indexes are: `xs[i] = f()` works
out `i`, calls `f`, and then stores into the `xs` there is by then.

```gloss
import std.fmt;

var n = 1;

fn next() int {
	n += 1;
	return n;
}

fn main() {
	fmt.println(n + next(), n, [n, next(), n]);
	var xs = [0, 0, 0, 0, 0];
	xs[n] = next();
	n += next();
	fmt.println(xs, n);
}
```

```output
3 2 [2 3 3]
[0 0 0 4 0] 9
```

### Deep copies and comparison

`clone x` is a copy of `x` that shares nothing changeable with it:
lists, maps and what pointers point to are copied all the way down.
Strings and functions are shared.

`matches(a, b)` reports whether two values of one type are equal all
the way down: lists and maps by their contents, pointers by what they
point to. It compares types `==` cannot. The two are of one type, and a
constant has the other's, whichever of them comes first. `matches<any>(a,
b)` compares values of any types.

```gloss
import std.fmt;

struct Team {
	name: string,
	members: List<string>,
}

fn main() {
	val a = Team(name: "red", members: ["ada"]);
	val shared = a;
	val copy = clone a;
	shared.members[0] = "bob";
	fmt.println(a.members, copy.members, matches(a, shared), matches(a, copy));
}
```

```output
[bob] [ada] true false
```

### Pipelines

`x |> f` is `f(x)`. With arguments the value goes first, `x |> f(a)`
being `f(x, a)`, unless `_` places it: `x |> f(a, _)` is `f(a, x)`,
and `x |> _.m(a)` is `x.m(a)`. What is piped into may be
a method of a value, `x |> v.m(a)` being `v.m(x, a)`, and may have type
arguments: `x |> f<int>(a)`, `x |> v.m<int>(a)`. `x |> T` is the
conversion `T(x)`.

A pipeline into a function is that call in everything: its defaults, its
variadic parameter, what is inferred and converted, and what must stand in
an `unsafe` block. It differs in this:

- What is piped is one value. If `pair()` has two results, `f(pair())`
  gives `f` two arguments ([Functions](#functions)), and `pair() |> f` gives
  it one, a tuple.
- What is piped is evaluated first, as it is written first, also where `_`
  puts it behind other arguments, and where the `v` of `x |> v?.m(a)` is
  `None`.
- Its type is known before `f`'s, so an empty list, `[] |> f`, has none.
- The other arguments are written in order, without names and without
  `...`.

```gloss
import std.fmt;

fn double(n: int) int { n * 2 }
fn clamp(lo: int, x: int, hi: int) int { min(max(x, lo), hi) }

fn main() {
	fmt.println(3 |> double |> clamp(0, _, 5), [1, 2] |> _.map(double) |> _.collect());
	fmt.println(pair());
	pair() |> fmt.println;
}

fn pair() (int, int) { (1, 2) }
```

```output
5 [2 4]
1 2
(1, 2)
```

### Tracing and placeholders

`echo x` prints `x` in Gloss syntax, with its file and line, to
standard error, and is `x`. `todo`, or `todo "why"`, stands for code
not yet written: it has whatever type its place needs, and reaching
it panics. The compiler warns about each `echo` and `todo`.
`inspect(x)` is the text `echo` prints for `x`.

```gloss
import std.fmt;

struct Point {
	x: int,
	y: int,
}

fn area(p: Point) int {
	todo "areas"
}

fn main() {
	val p = Point(x: 1, y: 2);
	fmt.println(inspect(p), inspect("a"), inspect([1, 2]), inspect(Some(p.x)));
	if p.x > 1 {
		fmt.println(area(p));
	}
}
```

```output
Point(x: 1, y: 2) "a" [1, 2] Some(1)
```

### Blocks as values

A block's value is its last expression, when that is written without
a `;`. This is what makes these expressions:

- `{ statements; value }`, a block;
- `if c { a } else { b }`, whose branches have one type, and which
  needs its `else`;
- `match v { p => a, q => b }`, whose arms have one type, and which
  must cover every value ([Match](#match));
- `loop { ... break value; ... }`, whose value is that of the `break`
  that ends it.

A function's body is such a block: its last expression is its result.
A block that ends in a statement, or in an expression with its `;`,
has no value. A branch or an arm that ends in one that leaves it
(`return`, `break`, `continue`, a `panic`) needs none.

```gloss
import std.fmt;

fn sign(n: int) int {
	if n < 0 {
		-1
	} else if n == 0 {
		0
	} else {
		1
	}
}

fn main() {
	val n = 42;
	val size = {
		val tens = n / 10;
		if tens > 3 { "big" } else { "small" }
	};
	var k = 1;
	val over = loop {
		k *= 3;
		if k > 50 {
			break k;
		}
	};
	fmt.println(sign(-5), sign(0), size, over);
}
```

```output
-1 0 big 81
```

```gloss-error
fn main() {
	val x = if true { 1 };
	_ = x;
}
```

```output
an if without an else has no value: add an else
```

## Statements

A block is statements between braces, run in order. A declaration in
it ([Variables](#variables)) lasts to its end. An expression is a
statement when it is a call or another expression that does
something: a value computed and dropped, `1 + 2;`, is an error.

### Assignment

```gloss-part
place = value;
a, b = value, value;
place += value;
place++;
```

A place is a `var` name, a field of a place, an element of a list,
array or map, or `*p`. `=` stores a value of the place's type in it.
With several places, every value is evaluated before any is stored,
so `a, b = b, a` swaps; one tuple on the right is taken apart.

`x op= v` is `x = x op v` for an arithmetic or bitwise operator, with
`x` evaluated once. `x++` and `x--` change one place, by 1. Assignments
are statements, and have no value.

```gloss
import std.fmt;

fn main() {
	var a, b = 1, 2;
	a, b = b, a + b;
	var xs = [1, 2, 3];
	xs[0], xs[2] = xs[2], xs[0];
	xs[1] *= 10;
	var s = "a";
	s += "b";
	a++;
	fmt.println(a, b, xs, s);
}
```

```output
3 3 [3 20 1] ab
```

### If

```gloss-part
if condition { ... } else if condition { ... } else { ... }
if statement; condition { ... }
if val pattern = value { ... } else { ... }
```

The condition is a `bool`, written without parentheses; the braces
are required. A statement before the condition, usually a
declaration, runs first, and its names are in scope in every branch.

`if val pattern = value` runs its block when the value matches the
pattern ([Patterns](#patterns)), with the pattern's names bound in
that block only. It takes no further condition: test one inside the
block.

```gloss
import std.fmt;

fn find(xs: List<string>, x: string) ?int {
	for i, y in xs {
		if y == x {
			return Some(i);
		}
	}
	None
}

fn main() {
	val names = ["ada", "bob"];
	if val n = len(names); n > 1 {
		fmt.println("several:", n);
	} else {
		fmt.println("at most one:", n);
	}
	if val Some(i) = find(names, "bob") {
		fmt.println("bob is at", i);
	}
	if val Some(i) = find(names, "cy") {
		fmt.println("cy is at", i);
	} else {
		fmt.println("no cy");
	}
}
```

```output
several: 2
bob is at 1
no cy
```

### For

```gloss-part
for condition { ... }
for init; condition; post { ... }
for name in sequence { ... }
for a, b in sequence { ... }
for val pattern = value { ... }
for { ... }
loop { ... }
```

`for condition` runs its block while the condition holds, and
`for init; condition; post` runs `init` once and `post` after each
turn. `for val pattern = value` runs while the value, evaluated
afresh each turn, matches. `for` alone and `loop` run until a `break`
or `return`; a `loop` may be used as a value
([Blocks as values](#blocks-as-values)).

`for ... in` visits the parts of a value:

| Over | One name | Two names |
|---|---|---|
| an integer `n` | 0 up to `n - 1` | |
| a list or array | each element | its index and the element |
| a string | each code point | the byte index it starts at, and the code point |
| a map | each key | the key and its value |
| a channel | each value received, until it is closed | |
| an `Iterator<T>` | each value | when `T` is a tuple of two, its two elements |

The names are new variables for each turn. A list is visited as it
was when the loop began: elements appended during the loop are not
visited.

`break` ends the innermost loop and `continue` starts its next turn.
A loop may have a label, `name: for ...`, and `break name` and
`continue name` then apply to that loop from inside another. A
`break` in a `match` arm ends the loop around the match.

```gloss
import std.fmt;

fn main() {
	var n = 0;
	for n < 3 {
		n++;
	}
	for var i = 0; i < 3; i++ {
		n += i;
	}
	for i in 3 {
		n += i;
	}
	for i, x in [10, 20] {
		n += i * x;
	}
	for i, r in "hé!" {
		fmt.print(i, ":", string(r), " ");
	}
	fmt.println(n);
	var next: ?int = Some(3);
	for val Some(k) = next {
		fmt.print(k, " ");
		next = if k > 1 { Some(k - 1) } else { None };
	}
	rows: for i in 3 {
		for j in 3 {
			if j == 2 {
				continue rows;
			}
			if i == 2 {
				break rows;
			}
			fmt.print(i, "-", j, " ");
		}
	}
	fmt.println();
}
```

```output
0:h 1:é 3:! 29
3 2 1 0-0 0-1 1-0 1-1 
```

### Generators

A function whose result type is `Iterator<T>` and whose body uses
`yield` is a generator: calling it returns an iterator, and the body
runs as a `for ... in` asks for values, stopping at each `yield` until
the next is wanted. When the loop ends early the generator's body ends
there too.

- `yield value;` gives the next value, of type `T`.
- `yield ...xs;` gives each value of `xs`, an `Iterator<T>` or a
  `List<T>`, in turn: a generator built from others.
- `return;` ends the generator. It has no value: a generator's values
  are the ones it yields.

An iterator also has the prelude's lazy methods (`map`, `filter`,
`take`, `collect` and the rest), and an `Iterator<(K, V)>` is the
iterator of pairs that `for k, v in` takes apart.

```gloss
import std.fmt;

fn fib() Iterator<int> {
	var a, b = 1, 1;
	loop {
		yield a;
		a, b = b, a + b;
	}
}

fn pairs(xs: List<string>) Iterator<(string, int)> {
	for x in xs {
		yield (x, len(x));
	}
}

fn framed(n: int) Iterator<int> {
	yield 0;
	yield ...fib().take(n);
	yield ...[-1, -2];
}

fn upTo(limit: int) Iterator<int> {
	for n in fib() {
		if n > limit {
			return;
		}
		yield n;
	}
}

fn main() {
	for n in fib() {
		if n > 20 {
			break;
		}
		fmt.print(n, " ");
	}
	for word, n in pairs(["a", "bcd"]) {
		fmt.print(word, "=", n, " ");
	}
	fmt.println(fib().filter(n => n % 2 == 0).take(3).collect());
	fmt.println(framed(4).collect(), upTo(10).collect());
}
```

```output
1 1 2 3 5 8 13 a=1 bcd=3 [2 8 34]
[0 1 1 2 3 -1 -2] [1 1 2 3 5 8]
```

`Iterator<T>` is [opaque](#opaque-types): generators make iterators,
as do the prelude's `iter()` and lazy methods of lists, maps, sets and
strings. A function value is not an iterator, and no `for` goes over
one: nothing would make it stop at a `break`. An iterator is not
called, and there is no zero iterator (a variable of the type needs a
value).

```gloss-error
fn next() int {
	yield 1;
}

fn main() {}
```

```output
yield gives the next value of an iterator
```

```gloss-error
fn ones() Iterator<int> {
	return fn(emit: fn(int) bool) {
		for emit(1) {}
	};
}

fn main() {}
```

```output
Iterator<int> is opaque: a generator makes one
```

```gloss-error
fn visit(emit: fn(int) bool) {
	_ = emit(1) && emit(2);
}

fn main() {
	for n in visit {
		_ = n;
	}
}
```

```output
a function is no iterator
```

```gloss-error
fn words() Iterator<string> {
	yield ...[1, 2];
}

fn main() {}
```

```output
yield ...[1, 2] gives int values, and the generator's are string
```

### Match

```gloss-part
match value {
	pattern => expression,
	pattern | pattern => expression,
	pattern if condition => expression,
	pattern => { statements },
	_ => expression,
}
```

`match` evaluates its value once, tries each arm's pattern from the
top ([Patterns](#patterns)), and runs the first arm that matches and
whose `if` condition, if it has one, holds. Only that arm runs: there
is no falling through.

A match must be **exhaustive**: for every possible value some arm
without a condition must match. The compiler checks this for an enum
(every variant), a union (every member type), a `bool` (both values),
an `Option` and `Result`, a list (every length) and tuples of those,
and names a case that is missing. It looks into their parts, however
deep, so `(Some(true), _)` and `(None, _)` leave `(Some(false), true)`
out. Any other type (a number, a string, a struct, an interface such as
`error`, a pointer) needs a `_` arm or an arm that is a bare name, and a
constant's name counts for no case, whatever its value is. Where the arms
test so many parts in so many combinations that the compiler can't tell in
time whether one is missing, it says so, and asks for a `_` arm.

An arm that no value can get to is an error: whatever it matches, the
arms without a condition before it match already, one of them or several
together. The constants are compared by their values, and an arm that names
an interface, in a `match typeof(v)`, takes every type that implements it.
A `_` at the end is no error, though the arms before it may leave nothing:
it stands for what is not expected. (Behind an arm that is a `_` or a bare
name itself it is one.) Where the arms combine in too many ways to tell in
time, nothing is said.

```gloss-error
import std.fmt;

fn show(o: ?bool, n: int) {
	match n {
		1 | 2 => fmt.println("few"),
		2 => fmt.println("two"),
		_ => fmt.println("other"),
		3 => fmt.println("three"),
	}
	match o {
		Some(true) => fmt.println("yes"),
		Some(false) => fmt.println("no"),
		Some(b) => fmt.println(b),
		None => fmt.println("unknown"),
		_ => fmt.println("never"),
	}
}

fn main() {}
```

```output
this arm is never reached: the arm 1 | 2 before it matches all that it does
this arm is never reached: the arm _ before it matches every value
this arm is never reached: the arms before it match all that it does
```

As a statement, an arm is an expression, a statement or a block. As
a value ([Blocks as values](#blocks-as-values)), the arms' values
have one type, or all go where the context's type is expected; an arm
that leaves (`return`, `break`, `continue`, `panic`), or a block that
ends so, needs no value. Braces around one expression are a block there
too: `1 => { 2 }` gives 2. With a `:`, a `,` or a `...`, or with nothing
in them, they are a struct or a map as elsewhere.

```gloss
import std.fmt;

enum Light {
	Red,
	Green,
	Flashing(times: int),
}

fn next(l: Light) Light {
	match l {
		Red => Green,
		Green => Flashing(times: 2),
		Flashing(n) if n > 1 => Flashing(times: n - 1),
		Flashing(_) => Red,
	}
}

fn describe(n: int) string {
	match n {
		0 => "none",
		1 | 2 => "few",
		big if big > 100 => "lots",
		_ => "some",
	}
}

fn main() {
	var l = Light.Red;
	for _ in 4 {
		l = next(l);
	}
	fmt.println(l == Light.Red, describe(0), describe(2), describe(50), describe(500));
}
```

```output
true none few some lots
```

```gloss-error
enum Light {
	Red,
	Green,
}

fn name(l: Light) string {
	match l {
		Red => "red",
	}
}

fn main() {}
```

```output
match on Light is not exhaustive: missing case Green
```

**Matching on a type.** A match on a union names its member types, or
the name of another union for all of its types,
and `match typeof(v)` names the types an interface value `v` may
hold, with `_` for the rest. In an arm that names one type, the value
matched has that type. A field that holds a union is matched with
`match typeof(s.state)`, and `s.state` has the arm's type until something
may have changed it: an assignment to `s` or a call, for a variable or
behind a pointer. It is read, not assigned to in part.

```gloss
import std.fmt;

type Value = int | string | List<string> | nil;

fn describe(v: Value) string {
	match v {
		nil => "nothing",
		int => fmt.sprint("number ", v * 2),
		string => "text " + v,
		List<string> => fmt.sprint(len(v), " items"),
	}
}

fn kind(v: any) string {
	match typeof(v) {
		bool => if v { "yes" } else { "no" },
		int | i64 => "an integer",
		_ => "something",
	}
}

fn main() {
	fmt.println(describe(21), describe("hi"), describe(["a"]), describe(nil));
	fmt.println(kind(true), kind(7), kind("x"));
}
```

```output
number 42 text hi 1 items nothing
yes an integer something
```

```gloss
import std.fmt;

struct Failed { code: int }
struct Job { name: string, state: Failed | string | nil }

fn show(j: Job) string {
	match typeof(j.state) {
		Failed => `${j.name} failed with ${j.state.code}`,
		string => j.name + " is " + j.state,
		nil => j.name,
	}
}

fn main() {
	fmt.println(show(Job(name: "copy", state: Failed(code: 2))));
	fmt.println(show(Job(name: "sort", state: "running")));
}
```

```output
copy failed with 2
sort is running
```

### Defer

`defer call;` and `defer { ... }` run the call or block when the
function around them returns, by a `return`, by reaching its end or
by a panic. Deferred work runs in the reverse of the order it was
deferred in. The receiver and the arguments of a deferred call are
evaluated at the `defer`, not when it runs.

```gloss
import std.fmt;

fn work(n: int) int {
	defer fmt.println("first deferred, last run");
	var i = 1;
	defer fmt.println("deferred with i =", i);
	i = 2;
	defer {
		fmt.println("the block sees i =", i);
	}
	if n > 0 {
		return n * 2;
	}
	fmt.println("the end of work");
	return 0;
}

fn main() {
	fmt.println(work(1));
	fmt.println(work(0));
}
```

```output
the block sees i = 2
deferred with i = 1
first deferred, last run
2
the end of work
the block sees i = 2
deferred with i = 1
first deferred, last run
0
```

### Return

`return;` leaves a function without a result, `return value;` leaves
one with it, and `return a, b;` one with several. The value goes
where the function's result type is expected, so a struct, list or
enum variant may be written in its short form.

```gloss
import std.fmt;

struct Point {
	x: int,
	y: int,
}

enum Shape {
	Dot,
	Circle(r: f64),
}

fn log(s: string) {
	if s == "" {
		return;
	}
	fmt.println(s);
}

fn origin() Point {
	return {x: 0, y: 0};
}

fn shape(r: f64) Shape {
	if r == 0 {
		return .Dot;
	}
	return .Circle(r: r);
}

fn minmax(xs: List<int>) (int, int) {
	var lo = xs[0];
	var hi = xs[0];
	for x in xs {
		lo = min(lo, x);
		hi = max(hi, x);
	}
	return lo, hi;
}

fn evens() List<int> {
	return [2, 4];
}

fn main() {
	log("");
	log("logged");
	val lo, hi = minmax([3, 1, 2]);
	fmt.println(origin(), shape(0), shape(1.5), lo, hi, evens());
}
```

```output
logged
{0 0} Shape.Dot Shape.Circle(r: 1.5) 1 3 [2 4]
```

### Panics

`panic(value)` stops the function and each function that called it,
running their deferred work on the way, and ends the program with
the value and a trace of the calls. Indexing outside a list, dividing
an integer by zero, a failed `v.(T)` and `expect` on a `None` or
`Err` panic in the same way.

`recover()` in deferred work stops a panic in progress and returns
its value; otherwise it returns `nil`. The function that deferred the work
then returns normally to its caller:

- a named result is what its variable holds by then;
- a result without a name is what `return` gave it, if the panic came after
  that, in other deferred work. Else it is its zero value, also where the
  panic came from the operand of the `return` itself;
- if a result's type has no zero value ([Zero values](#zero-values)), the
  function does not return, whether a `return` was reached or not: it panics
  again.

For such a result have a variable outside of it hold the result, as the
last example does. A generic function panics again too if its result is of a
type parameter's type and the `recover()` is in a function that it defers,
and not in the `defer` itself. A panic is for a mistake in the program. A
failure the program expects is a `Result`
([Errors and missing values](#errors-and-missing-values)).

```gloss
import std.fmt;

fn attempt(f: fn()) (outcome: string) {
	defer {
		if val problem = recover(); problem != nil {
			outcome = fmt.sprint("recovered: ", problem);
		}
	}
	defer fmt.println("leaving");
	f();
	return "fine";
}

fn main() {
	var zero = 0;
	fmt.println(attempt(() => {}));
	fmt.println(attempt(() => { fmt.println(1 / zero); }));
}
```

```output
leaving
fine
leaving
recovered: runtime error: integer divide by zero
```

What the caller gets:

```gloss
import std.fmt;

fn before(n: int) int {
	defer { _ = recover(); }
	return 1 / n;
}

fn after() int {
	defer { _ = recover(); }
	defer { panic("late"); }
	return 7;
}

fn named(n: int) (r: int) {
	defer { _ = recover(); }
	r = 4;
	return 1 / n;
}

fn main() {
	fmt.println(before(0), after(), named(0));
}
```

```output
0 7 4
```

A panic made into a `Result`. The function that recovers is the inner one,
which has no result:

```gloss
import std.fmt;

fn guarded(f: fn() int) Result<int, string> {
	var result: Result<int, string> = Err("did not end");
	val run = () => {
		defer {
			if val problem = recover(); problem != nil {
				result = Err(fmt.sprint(problem));
			}
		}
		result = Ok(f());
	};
	run();
	return result;
}

fn main() {
	var zero = 0;
	fmt.println(guarded(() => 7), guarded(() => 1 / zero));
}
```

```output
Ok(7) Err(runtime error: integer divide by zero)
```

## Patterns

A pattern tests a value and names its parts. Patterns appear in the
arms of a `match`, in `if val` and `for val`, and, where they cannot
fail, in `val` and `var`.

| Pattern | Matches | Binds |
|---|---|---|
| `_` | anything | nothing |
| `name` | anything | the value, as `name` |
| a literal: `0`, `"go"`, `'a'`, `true`, `nil` | a value equal to it | |
| a constant's name | a value equal to the constant, by `==` | |
| `Variant` | that variant of an enum, with any payload | |
| `Variant(p, q)` | that variant, its payload matching `p` and `q` in order | what `p` and `q` bind |
| `Variant(field: p)` | that variant, the named field matching `p`; fields left out are not tested, and the two forms do not mix | what `p` binds |
| `(p, q)` | a tuple whose elements match | what `p` and `q` bind |
| `[p, q]` | a list of exactly two elements that match | what `p` and `q` bind |
| `[p, ...rest, q]` | a list of at least two; `...` alone names nothing | the middle as a list, `rest` |
| `p \| q` | what either matches | nothing: the alternatives bind no names |
| a type's name, as a whole arm of a match on a union or on `typeof(v)` | a value of that type | |

A name in a pattern is a new `val`, unless it is the name of a
variant of the enum being matched or of a constant, which is tested
instead. The constant may be a computed one
([Constants](#constants)), such as a package's error, if `==`
compares its type. A constant that has a type is compared only with
a value of that type, as with `==`: `Y` of a `const Y: i32` is an error
where the value is an `int`. A name that starts with a capital letter is never
a new `val`: it is a variant or a constant, or an error. A variable
is not tested by a pattern; a condition does that, `x if x == limit`.
Patterns nest to any depth, and give each name once. An enum's variants are written without
the enum's name, or after it: `Tree.Leaf`, `Tree<int>.Leaf`. The name,
and the type arguments if there are any, must be those of the value's
type.

Where a part of the value is a union, a literal or a constant there is
compared with it, as `==` does, and a name is given the union. A variant
that holds nothing, of an enum among the union's types, is written with
its enum's name: `Some(Color.Red)` of a `?(Color | int)`. A type
is only tested by a whole arm, so `Some(int)` is an error: name the
part, and match on it. (The whole value of an `if val` or a `for val`
is not tested for a type or, if it is a union, a constant: write
`if v is int` or `if v == Limit`.)

```gloss
import std.fmt;

fn describe(o: ?(int | string)) string {
	match o {
		Some(0) => "zero",
		Some("") => "empty",
		Some(v) => match v {
			int => fmt.sprint("the number ", v),
			string => "the text " + v,
		},
		None => "nothing",
	}
}

fn main() {
	fmt.println(describe(Some(0)), describe(Some(5)), describe(Some("go")), describe(None));
	if val Some(0) = Option<int | string>.Some(0) {
		fmt.println("zero too");
	}
}
```

```output
zero the number 5 the text go nothing
zero too
```

```gloss-error
enum Tree<T any> { Leaf, Node(T) }

fn empty(o: ?Tree<int>) bool {
	if val Some(Tree<int>.Leaf) = o {
		return true;
	}
	match o {
		Some(Tree<string>.Leaf) => true,
		_ => false,
	}
}

fn main() {}
```

```output
Tree<string>.Leaf can't match a value of type Tree<int>: it names a variant of Tree<string>
```

```gloss-error
fn number(o: ?(int | string)) bool {
	match o {
		Some(int) => true,
		_ => false,
	}
}

fn main() {}
```

```output
int is a type, which only a whole arm tests for: name the value here, and match on it
```

```gloss
import std.errors;
import std.fmt;

const ErrEmpty = errors.new("empty");
const Limit = 3;

fn describe(r: Result<int, error>) string {
	match r {
		Ok(Limit) => "at the limit",
		Ok(n) if n > Limit => "over",
		Ok(n) => `under by ${Limit - n}`,
		Err(ErrEmpty) => "nothing there",
		Err(e) => e.error(),
	}
}

fn main() {
	fmt.println(describe(Ok(3)), describe(Ok(9)), describe(Ok(1)));
	fmt.println(describe(Err(ErrEmpty)), describe(Err(errors.new("broken"))));
}
```

```output
at the limit over under by 2
nothing there broken
```

`val a, b = t` takes a tuple apart and `val [x, ...rest] = xs` a
list; the second panics if the list has too few elements. A variant
cannot be taken apart this way, since it may not be the one the value
holds: use `if val` or `match`. A struct is not taken apart by a
pattern.

```gloss
import std.fmt;

enum Event {
	Key(rune),
	Click(x: int, y: int),
	Quit,
}

fn describe(e: Event) string {
	match e {
		Key('q') | Quit => "quit",
		Key(r) => fmt.sprint("key ", string(r)),
		Click(x: 0, y: y) => fmt.sprint("left edge at ", y),
		Click(x, y) => fmt.sprint("click ", x, ",", y),
	}
}

fn total(xs: List<int>) int {
	match xs {
		[] => 0,
		[x, ...rest] => x + total(rest),
	}
}

fn classify(o: ?(int, string)) string {
	match o {
		Some((0, _)) => "zero",
		Some((n, name)) if n < 0 => "negative " + name,
		Some((_, name)) => name,
		None => "nothing",
	}
}

fn main() {
	fmt.println(describe(Key('q')), describe(Key('x')), describe(Click(x: 0, y: 4)), describe(Click(2, 3)));
	val [first, ...others] = [1, 2, 3];
	fmt.println(total([1, 2, 3]), first, others, classify(Some((-1, "minus"))), classify(None));
}
```

```output
quit key x left edge at 4 click 2,3
6 1 [2 3] negative minus nothing
```

```gloss-error
enum Side {
	Left(int),
	Right(int),
}

fn value(s: Side) int {
	match s {
		Left(n) | Right(n) => n,
	}
}

fn main() {}
```

```output
the alternatives of | bind no names
```

## Generics

A function, a struct, an enum, a type declaration and an `impl` may
take **type parameters**, written in angle brackets after the name.
Each has a **constraint**, which says what types it may stand for and
so what the code may do with its values.

```gloss-part
fn name<T Constraint, U Constraint>(x: T) U { ... }
fn name<N const int, B const bool>(xs: Array<T, N>) { ... }
struct Name<T Constraint> { field: T }
enum Name<T Constraint> { Variant(T) }
type Name<T Constraint> = (T, T);
impl<T> Name<T> { ... }
impl<T Constraint> Name<T> { ... }
```

### Constraints

| Constraint | Types allowed | What the code may do |
|---|---|---|
| `any`, or none written | every type | assign, pass, store, `clone`, `matches`, `match typeof(x)` |
| `comparable` | types with `==` | also `==` and `!=`, and use as a map's key |
| an interface of methods | types that implement it | also call those methods |
| types, `int \| f64` | those types | also the operators all of them have |
| `~int \| ~f64` | those types and every type declared from them | the same |

A parameter whose constraint is one declared type, `I Iterator<int>`,
stands for that type alone, and its values have that type's fields and
methods.

A `T` limited to `int | string` stands for `int` or for `string`, and not
for the union: a value of type `T` is no `int | string`, and one of the
union, or an `int`, is no `T`.

The type arguments of a function, a type and an alias must satisfy the
constraints, wherever they are written or worked out. A type parameter
passed on as one (the `T` of a field `Set<T>`) must have a constraint
that implies the other: every type it may stand for must satisfy it.
A constraint may name the parameters before it and those of the type
around it: the method `put<L List<T>>` of a `Box<int>` takes a
`List<int>`. It may name the type it is a constraint of, too:
`struct Rec<T Less<Rec<T>>>` holds a `T` that is compared with such a
`Rec`. An alias, `type A<T C> = ...`, can't be named so.

An interface may list types in its body, `interface Number { ~int |
~f64; }`, to name such a constraint, and may combine them with
methods and with other interfaces. A type parameter is not a constraint,
nor one of what an interface is made of: `<T U>` and `interface L<T> { T }`
are errors. It may be one of several types that are listed, `<U int | T, T>`,
but no parameter's list may lead back to the parameter itself, `<T int |
T>`. `nil` is not a type, and `~int | nil` is an error. Package `cmp` declares `Ordered`,
the types with `<`.

```gloss
import std.cmp;
import std.fmt;

interface Number { ~int | ~f64; }

type Meters f64;

fn sum<T Number>(xs: List<T>) T {
	var total: T;
	for x in xs {
		total += x;
	}
	total
}

fn largest<T cmp.Ordered>(xs: List<T>) ?T {
	var best = xs.first()?;
	for x in xs {
		if x > best {
			best = x;
		}
	}
	Some(best)
}

fn indexOf<T comparable>(xs: List<T>, want: T) ?int {
	for i, x in xs {
		if x == want {
			return Some(i);
		}
	}
	None
}

fn main() {
	fmt.println(sum([1, 2, 3]), sum([Meters(1.5), Meters(2)]));
	fmt.println(largest(["pear", "fig"]), largest(List<int>([])), indexOf([3, 5], 5));
}
```

```output
6 3.5
Some(pear) None Some(1)
```

Each set of type arguments a program gives a generic is an
**instance** of it. A generic that needs an instance of itself for a
larger type, and that one for a larger type still (`f<T>` that calls
`f<List<T>>`), has no end of them and is an error.

Code that does more with a value than its constraint allows is an
error where it is written, not where the function is used:

```gloss-error
fn same<T any>(a: T, b: T) bool {
	a == b
}

fn main() {}
```

```output
operator == not defined on T, which may be any type
```

So is `==` on a type made of `T`, such as `?T`, `(T, int)` or a struct
with a field of it, and a map with it for a key. (A `*T` is a pointer,
and every pointer has `==`. `o.isNone()` asks of any `?T` whether it
is `None`.)

```gloss-error
fn present<T any>(o: ?T) bool {
	o != None
}

struct Seen<T any> {
	at: Map<(T, int), bool>,
}

fn main() {}
```

```output
operator != not defined on Option<T>, as T may be any type: constrain it, T comparable
a map's key is compared with ==, which is not defined on (T, int), as T may be any type
```

```gloss-error
interface Number { ~int | ~f64; }

fn double<T Number>(x: T) T { x + x }

fn main() {
	_ = double("a");
}
```

```output
string does not satisfy Number
```

```gloss-error
struct Set<T comparable> {
	items: Map<T, bool>,
}

struct Tagged<T any> {
	tags: Set<List<string>>,
	seen: Set<T>,
}

fn main() {}
```

```output
List<string> is not comparable
T does not satisfy comparable: it may be a type without ==
```

### Type arguments

A generic type is used with its type arguments, `Stack<int>`. A
generic function is called with them, `first<string>(xs)`, or without:
the compiler then works each out from the arguments, from the type
the result is wanted as, and from the results of arrow functions
passed to it. A struct's are worked out from the fields given, and a
variant's from the type expected. What cannot be worked out must be
written. Some may be written and the rest worked out, `pair<int>(1, "a")`
or `pair<int, _>(1, "a")`; more than there are type parameters is an error.

Without a call, `first<string>` is the function for that type as a
value, and so is a method's, `v.convert<int>`. Where a function type is
expected its type arguments may be left out: they are those that make it
one of that type.

`<` after a name starts type arguments only when what follows reads
as types up to a `>` and the token after that can follow a value: `(`,
`)`, `]`, `{`, `}`, `.`, `?.`, `,`, `;`, `:`, `=>` or `|>`. Otherwise it
is less-than. So `f(a < b, c > (d))` calls `f` with one argument, and
`f(a < b, c > d)` with two. In brackets a `>` or a `>>` with no `<` of
its own there is an operator, if the name before the first `<` starts
with a capital letter, as a type's does: `Array<int, min(N >> 1, 8)>(xs)`
has a computed length, and `f(a < min(b >> 1, 8), c > (d))` two
comparisons.

```gloss
import std.fmt;

struct Pair<A any, B any> {
	first: A,
	second: B,
}

impl<A, B> Pair<A, B> {
	fn swap(self) Pair<B, A> {
		Pair(first: self.second, second: self.first)
	}

	fn mapFirst<C any>(self, f: fn(A) C) Pair<C, B> {
		Pair(first: f(self.first), second: self.second)
	}
}

enum Tree<T any> {
	Leaf,
	Node(Tree<T>, T, Tree<T>),
}

fn size<T any>(t: Tree<T>) int {
	match t {
		Leaf => 0,
		Node(l, _, r) => size(l) + 1 + size(r),
	}
}

fn zero<T any>() T {
	var z: T;
	z
}

fn main() {
	val p = Pair(first: 1, second: "one");
	val t: Tree<int> = Node(Leaf, 1, Node(Leaf, 2, Leaf));
	val n: f64 = zero();
	val negate = p.mapFirst<int>;
	val leaves: fn(Tree<int>) int = size;
	fmt.println(p.swap(), p.mapFirst(n => n > 0), size(t), n, zero<string>() == "", 1 < 2);
	fmt.println(negate(n => -n), leaves(t));
}
```

```output
{one 1} {true one} 2 0 true true
{-1 one} 2
```

```gloss-error
fn zero<T any>() T {
	var z: T;
	z
}

fn main() {
	_ = zero();
}
```

```output
cannot infer T
```

Each use of a generic function or type with different type arguments
is a different function or type: `Stack<int>` and `Stack<string>`
share nothing but their source.

### Constant parameters

A type parameter written `N const int` or `B const bool` stands for a
constant, not a type. Its argument is a constant expression of that
type, an `int` one not negative: `Vec<3>`, `Ring<string, size * 2>`,
`describe<32, true>()`. As with types, each different constant makes
a different type or function: `Vec<3>` and `Vec<4>` are not the same
type, and a `Vec<4>` is not accepted where a `Vec<3>` is wanted.

In the code it is a parameter of, the name is a value of its type. It
is not a constant expression there (it may not be a `const`'s value,
nor a `match` arm's pattern), but the compiler knows it in each
instance, so a loop to `N` has a fixed count and an `if` on a `bool`
parameter costs nothing. `Array<T, N>` may have an `int` parameter,
and only the parameter itself, for its length; the parameter is then
worked out from an array argument's length. An `impl` names the
type's constant parameters as it does its others, `impl<T, N>`.

```gloss
import std.fmt;

struct Matrix<R const int, C const int> {
	rows: Array<Array<f64, C>, R>,
}

impl<R, C> Matrix<R, C> {
	fn transpose(self) Matrix<C, R> {
		var out: Matrix<C, R>;
		for r in R {
			for c in C {
				out.rows[c][r] = self.rows[r][c];
			}
		}
		out
	}
}

fn sum<N const int>(xs: Array<int, N>) int {
	var total = 0;
	for i in N {
		total += xs[i];
	}
	total
}

fn name<Bits const int, Signed const bool>() string {
	if Signed { `i${Bits}` } else { `u${Bits}` }
}

const size = 2;

fn main() {
	val m = Matrix<size, 3>(rows: [[1, 2, 3], [4, 5, 6]]);
	fmt.println(m.transpose().rows);
	fmt.println(sum(Array<int, 4>([1, 2, 3, 4])), sum<size>([5, 6]));
	fmt.println(name<32, true>(), name<8, false>());
}
```

```output
[[1 4] [2 5] [3 6]]
10 11
i32 u8
```

```gloss-error
struct Vec<N const int> {
	at: Array<f64, N>,
}

fn dot<N const int>(a: Vec<N>, b: Vec<N>) f64 { 0.0 }

fn main() {
	_ = dot(Vec<3>(at: [1, 2, 3]), Vec<4>(at: [1, 2, 3, 4]));
}
```

```output
as Vec<3> value in argument to dot
```

```gloss-error
fn buffer<N const int>() {
	var extra: Array<u8, N + 1>;
	_ = extra;
}

fn main() {}
```

```output
array length N + 1 is not a constant integer
```

## Errors and missing values

Gloss has no exceptions and no nil pointers. A value that may be
missing is an `Option`, and an operation that may fail returns a
`Result`. Both are enums of the prelude.

```gloss-part
enum Option<T> { None, Some(T) }
enum Result<T, E> { Ok(T), Err(E) }
```

`?T` is `Option<T>`. `Ok()` is `Ok(void())`, for a
`Result<void, E>`. `E` is any type; the standard library uses
`error`, the interface with one method, `error() string`, and so any
type with that method is an error.

Both are taken apart by `match` and `if val`, and have these
operators:

| Operator | On | Value |
|---|---|---|
| `x?` | an `Option` | the `Some`'s value; on `None`, the function returns `None` |
| `x?` | a `Result` | the `Ok`'s value; on `Err(e)`, the function returns `Err(e)` |
| `x?.f`, `x?.m()` | an `Option` | `None` when `x` is, else `Some` of the field or call; an Option inside is not wrapped again |
| `x ?? d` | an `Option` | the `Some`'s value, else `d`, which is evaluated only then; `d` may itself be an Option, and then so is the whole |

They are of the prelude's `Option` and `Result`, and of a type declared
from one of them (`type Found ?int`). An enum of a program that has a
`Some` and a `None` too, or an `Ok` and an `Err`, is one like any other,
and none of the operators takes it: match on it.

`x?` may be used only in a function that can return the failure (so not
in the value of a package variable, or a default value):
for an `Option`, one returning an `Option`; for a `Result<T, E>`, one
returning a `Result` whose error type an `E` goes into, or an
`error`. An error of a type with an `error` method goes into a
`Result<_, error>`.

Their methods include `isSome`, `isNone`, `isOk`, `isErr`, `map`,
`unwrap(default)`, which gives the value or the default, and
`expect(message)`, which gives the value or panics.

```gloss
import std.fmt;

struct User {
	name: string,
	manager: ?*User,
}

enum ParseError {
	Empty,
	NotANumber(string),
}

impl ParseError {
	pub fn error(self) string {
		match self {
			Empty => "nothing to parse",
			NotANumber(s) => "not a number: " + s,
		}
	}
}

fn parse(s: string) Result<int, ParseError> {
	if s == "" {
		return Err(Empty);
	}
	match int.parse(s) {
		Ok(n) => Ok(n),
		Err(_) => Err(NotANumber(s)),
	}
}

fn sum(a: string, b: string) Result<int, error> {
	Ok(parse(a)? + parse(b)?)
}

fn bossName(u: *User) ?string {
	val boss = u.manager?;
	Some(boss.name)
}

fn main() {
	val ada = &User(name: "ada", manager: None);
	val bob = &User(name: "bob", manager: Some(ada));
	fmt.println(bossName(bob), bossName(ada), bob.manager?.name ?? "nobody", ada.manager?.manager?.name);
	fmt.println(sum("1", "2"), sum("1", "x"), sum("", "2"));
	fmt.println(parse("7").unwrap(0), parse("x").unwrap(0), parse("x").isErr(), parse("7").map(n => n * 2));
	match parse("") {
		Ok(n) => fmt.println("parsed", n),
		Err(Empty) => fmt.println("empty"),
		Err(NotANumber(s)) => fmt.println("bad:", s),
	}
}
```

```output
Some(ada) None ada None
Ok(3) Err(not a number: x) Err(nothing to parse)
7 0 true Ok(14)
empty
```

```gloss-error
fn half(n: int) ?int {
	if n % 2 == 0 { Some(n / 2) } else { None }
}

fn quarter(n: int) int {
	half(half(n)?)?
}

fn main() {}
```

```output
? of an Option returns None from the function, which returns int
```

A function may also return an `error` as the last of several results,
`(T, error)`, with `nil` for success; `?` on such a call returns the
error if there is one and gives the rest. `Result` is the usual form.

## Tasks, channels and the context

Concurrency is in the standard library, package `sync`; the language
adds only the `context`.

`sync.spawn(f)` runs the function `f` in a new task, a lightweight
thread the runtime schedules over the machine's cores, and returns a
`Task<T>`, where `T` is `f`'s result; `task.wait()` waits for the
result. A program ends when `main` returns, whatever tasks are still
running.

`sync.Channel<T>()` makes a channel that passes values of `T` between
tasks: `send` waits until a `receive` takes the value, unless the
channel was made with a buffer that has room. `receive` gives an
`Option`, `None` once the channel is closed and empty, and `for v in
channel` receives until then. `sync.select` waits on several channel
operations at once. (The `select` statement is of the runtime's own
packages only, and a case there cannot receive into a union or a `?*T`
that the channel's values would have to become.)

Tasks share the variables they capture. Access to a shared variable
from two tasks, one of them writing, must be guarded:
`sync.guard(value)` keeps a value behind a lock, and atomic counters
need none.

```gloss
import std.fmt;
import std.sync;

fn main() {
	val squares = [1, 2, 3].map(n => sync.spawn(() => n * n)).collect();
	fmt.println(squares.map(t => t.wait()).collect());

	val jobs = sync.Channel<int>();
	val total = sync.guard(0);
	val worker = sync.spawn(() => {
		for n in jobs {
			total.change(t => { *t += n; });
		}
	});
	for n in 4 {
		jobs.send(n);
	}
	jobs.close();
	worker.wait();
	fmt.println(total.get(), jobs.receive());
}
```

```output
[1 4 9]
6 None
```

### The context

Every task has a `context`, a predeclared value carrying a logger, a
deadline, a `done` channel and a map of values. A function reads it
without it being passed. Assigning to one of its fields changes it
for the rest of that function and for everything the function calls,
and the change is undone when the function returns, however it
returns. Nothing points into the context: `&context.deadline`, and a
`&self` method on a part of it, are errors. A task starts with the context of the task that spawned it.

```gloss
import std.fmt;

struct Tagged {
	tag: string,
}

impl Tagged {
	pub fn print(self, v: ...any) {
		fmt.println(self.tag, fmt.sprint(v...));
	}
}

fn handle(path: string) {
	context.logger = Tagged(tag: "[" + path + "]");
	work();
}

fn work() {
	context.log("working");
}

fn main() {
	work();
	handle("/a");
	fmt.println(context.logger == nil);
}
```

```output
[/a] working
true
```

## Elements

An element is an expression in the style of JSX, for building trees
of interface nodes with the `gloss/ui` packages.

```gloss-part
<Tag attribute="text" attribute={expression} flag>children</Tag>
<Tag attribute={expression} />
<>children</>
```

The tag is a name in scope. If it names a struct type, the element
is a value of that type with the attributes as its fields; if it
names a function, the element is a call with the attributes as its
labeled arguments. A field or parameter without an attribute has its
default value, and it is an error to leave out a parameter that has
none. A variadic parameter gets no arguments from an element. No
attribute is given twice, and `children` is one if there is something
between the tags. What is between the tags is given as the field or
parameter named `children`: text, nested elements, and `{expression}`
for any value, or for a list whose elements are all children. An
attribute without a value is `true`. Each attribute is written with its
name: an element takes no spread, `{...props}`. `<>...</>` groups
children without a tag of its own.

Parts of an element are evaluated in functions of their own: an
`{expression}` between the tags, an attribute that is followed as it
changes, as those of `gloss/ui`'s elements, and what a function's
attributes are given, with the attributes of the elements between its tags.
A `return`, an `x?` or a `yield` there can't leave the function around the
element, nor a `break` or `continue` the loop, and each is an error. So is
a `defer`, which would run at the end of the part and not of that function.
Write it before the element: `val n = x?;` and `<Div>{n}</Div>`. In an
arrow function written there all of them have their usual meaning.

```gloss
import std.fmt;
import std.ui.html.*;

fn badge(label: string, children: List<Node>) Node {
	return <Span class="badge">{label}: {children}</Span>;
}

fn main() {
	val items = ["one", "two"];
	val page = <Div id="app">
		<Input type="search" disabled />
		<badge label="new"><Em>hi</Em></badge>
		<Ul>{items.map(s => <Li>{s}</Li>)}</Ul>
		<>{len(items)} items</>
	</Div>;
	fmt.println(renderToString(page));
}
```

```output
<div id="app"><input type="search" disabled><span class="badge">new: <em>hi</em></span><ul><li>one</li><li>two</li></ul>2 items</div>
```

## Compile-time forms and attributes

`#build expression` as the first thing in a file, on a line of its own,
says when the file is part of its package: a boolean expression over tags, of which the
operating system (`darwin`, `linux`) and architecture (`arm64`,
`amd64`) are always set, and `ignore` never is. A file is also
limited by its name: `name_linux.gl`, `name_arm64.gl`,
`name_linux_amd64.gl`. A file has one `#build` line at most, and a
`#build` without an expression is an error.

`#embed("path")` is the contents of a file of the package's
directory, read when the program is compiled: a string constant, or
a `List<u8>` where one is expected. Its argument is a string literal. A
change to the file is a change to the program: the next `gloss build`
compiles it again.

An attribute is `@name` or `@name(arguments)` before a declaration:

| Attribute | On | Meaning |
|---|---|---|
| `@default` | a variant | the variant `Enum()` makes |
| `@default(value)` | a type declaration | the value `Type()` makes |
| `@open` | a `pub` struct or enum | it may gain fields or variants in a later version |
| `@deprecated("use x")` | a function, method, type, constant or variable | it works, and its uses in other packages are warned of |
| `@noinline` | a function | calls to it are never inlined |
| `@linkname("pkg.name")` | a function or variable, in a file that imports `unsafe` | it is the other package's symbol |

A package that others import marks with `@open` the structs and enums
it means to add to. Another package's match on an `@open` enum needs
a `_` arm (and a pattern `Some(_)` where it is within an option), and it
constructs an `@open` struct with its fields named,
so neither stops compiling when the variant or the field arrives. The
package that declares the type is held to neither.

```gloss-error
// file: main.gl
import std.fmt;

import events;

fn main() {
	val e = events.Event.Opened;
	val what = match e {
		Opened => "opened",
		Closed => "closed",
	};
	fmt.println(what, events.Options("log", 3));
}
// file: events/events.gl
@open
pub enum Event {
	Opened,
	Closed,
}

@open
pub struct Options {
	pub name: string,
	pub retries: int = 0,
}
```

```output
match on events.Event needs a _ arm: events.Event is @open, and may gain variants
events.Options is @open, and may gain fields: name the ones given, events.Options(name: ...)
```

`@deprecated` says what to use instead. The name goes on working; the
compiler warns of each use of it in another package, without failing,
and an editor strikes it out.

```gloss
// file: main.gl
import std.fmt;

import old;

fn main() {
	fmt.println(old.size("abc"), old.length("abc"));
}
// file: old/old.gl
@deprecated("use length")
pub fn size(s: string) int { length(s) }

pub fn length(s: string) int { len(s) }
```

```output
3 3
```

The runtime has further attributes for its own functions. A struct
field may be followed by a backquoted string of `key:"value"` tags,
which libraries read by reflection: `cli:"short=v"`. The standard
library's codecs (`json`, `toml`, `csv`, `sql`, `config` and the
queries and forms of `url` and `http`) name a field exactly as it is
declared unless a tag names it: `pub Title` is `"Title"` in JSON,
`pub url` is `"url"`, and `` pub Title: string `json:"title"` `` is
`"title"`. The private fields of a struct are left out, and so is a field
with the tag `` `codec:"-"` ``: decoding gives them their zero value, and
is an error if one has none.

## Unsafe and foreign code

Everything above is memory-safe: no program written in it reads
memory it was not given. A file with `import std.unsafe;` may step
outside that, inside `unsafe { }` blocks.

`rawptr` is a pointer to anything, which may be `nil`. Making one
from a `*T`, passing it and comparing it are safe; reading or writing
through it (`*(*T)(p)`), `unsafe.add`, `unsafe.slice`,
`unsafe.string` and calls of foreign functions must be inside an
`unsafe` block. `unsafe.sizeof`, `alignof` and `offsetof` are
constants and need no block; their operand is measured, not evaluated,
so it may be `T()` of a struct with no zero value.

```gloss
import std.fmt;
import std.unsafe;

fn sum(p: rawptr, n: int) i32 {
	var total: i32 = 0;
	unsafe {
		for i in n {
			total += *(*i32)(unsafe.add(p, i * 4));
		}
	}
	total
}

fn main() {
	val xs = List<i32>([1, 2, 3, 4]);
	fmt.println(sum(rawptr(&xs[0]), len(xs)), unsafe.sizeof(xs[0]));
}
```

```output
10 4
```

**Foreign functions.** `foreign import name "system:lib";` names a C
library (`system:c` is the system's libc; anything else is a path),
and a `foreign name { fn ...; }` block declares functions of it, with
the C types of package `c`. They are called in `unsafe` blocks,
directly, with C's calling convention; no C compiler is involved.

`extern struct` declares a struct with C's layout, whose fields are C
types; `extern` goes before nothing else, and `foreign` only before an
import or a block. `export fn` declares a function C can call by that name, from
any thread; `c.funcptr(f)` is its address.

```gloss
import std.c;
import std.fmt;
import std.unsafe;

foreign import libc "system:c";

foreign libc {
	fn strlen(s: c.cstring) c.size_t;
	fn abs(n: c.int) c.int;
}

fn main() {
	var n: c.size_t;
	var m: c.int;
	unsafe {
		n = strlen(c.cstring("hello"));
		m = abs(-7);
	}
	fmt.println(n, m);
}
```

```output
5 7
```

## Not in 1.0

These are designed or reserved, and the compiler does not accept
them: `goto`, complex numbers, and patterns that take a struct apart.
