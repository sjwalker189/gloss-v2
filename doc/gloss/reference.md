# The Gloss language reference

**In progress.** This defines the language; [Gloss by Example](../byexample)
teaches it. The sections present are complete; the list at the end says
which are still to be written.

Every program here is run by `misc/gloss/refcheck`, so what the
reference shows is what the compiler does: a block marked `gloss` must
compile and print the output that follows it, and one marked
`gloss-error` must be rejected with the error that follows it.

## Source text

A Gloss source file is UTF-8 text in a file whose name ends in `.gl`. A
file whose name ends in `_test.gl` is part of its package only when
the package is tested.

### White space and comments

Spaces, tabs, carriage returns and line breaks separate tokens and mean
nothing else: a statement may be broken across lines anywhere between
tokens, and a line break does not end one.

A comment is `//` to the end of the line, or `/*` to the next `*/`.
Block comments do not nest. A comment directly above a declaration is
its documentation.

### Semicolons

A statement ends with `;`. One that ends with a block (`if`, `for`,
`match`, a function declaration) needs no `;` after the block. The
fields of a struct, the variants of an enum and the arms of a `match`
are separated by `,`.

The last expression of a block may be left without a `;`: it is then
the block's value ([Blocks as values](#blocks-as-values)).

```gloss
import "fmt";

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
import "fmt"

fn main() {
	fmt.println("no semicolons")
}
```

```output
this file ends its statements with line breaks: Gloss ends them with ;
```

### Names

A name is a letter or `_` followed by letters, digits and `_`. A letter
is any Unicode letter. Names are case-sensitive.

By convention a type, an enum's variant and an exported constant start
with an upper-case letter and everything else with a lower-case one.
The standard library follows this without exception.

`_` alone is the blank name. Assigning to it discards a value, and as a
pattern it matches anything and binds nothing.

### Keywords

These words are reserved:

```gloss-part
as        break     case      clone     const     continue  default
defer     echo      else      enum      extern    fn        for
foreign   if        import    interface is        match     matches
mut       package   pub       range     return    struct    switch
type      unsafe    var       yield
```

`switch`, `case`, `default` and `range` belong to no construct:
`match` replaced `switch`, and `for x in xs` replaced `range`.

`val`, `in`, `impl`, `loop`, `self`, `Self`, `typeof` and `select` are
keywords only where the grammar expects them, and are ordinary names
elsewhere. `true`, `false` and `nil` are literals.

> The compiler today accepts most reserved words as the name of a
> variable (`val break = 1`), for the sake of code translated from Go;
> only `fn`, `if`, `interface`, `range`, `struct` and `switch` are
> refused there. A program should not rely on this: whether 1.0 refuses
> them all is an open decision.

### Integer literals

Decimal digits, or a prefix and digits: `0x` hexadecimal, `0o` octal,
`0b` binary. `_` may separate digits. An integer literal is an untyped
constant: it takes the type its context needs, and `int` when nothing
says otherwise.

### Floating-point literals

Digits with a fraction (`1.5`), an exponent (`1e9`, `2.5e-3`), or both.
The `.` must be followed by a digit, so `1.method()` calls a method on
the integer 1. A floating-point literal is an untyped constant that
becomes `f64` when nothing says otherwise.

```gloss
import "fmt";

fn main() {
	fmt.println(1_000_000, 0xff, 0o17, 0b1010);
	fmt.println(1.5, 1e3, 2.5e-3);
	val small: u8 = 200;
	val ratio: f32 = 1;
	fmt.println(small, ratio);
}
```

```output
1000000 255 15 10
1.5 1000 0.0025
200 1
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
of that Unicode code point, of type `rune`.

### String literals

A string between double quotes may span lines, its line breaks part of
it, and may contain these escapes:

| Escape | Meaning |
|---|---|
| `\n` `\r` `\t` | line feed, carriage return, tab |
| `\\` `\"` `\'` | a backslash, a double quote, a single quote |
| `\a` `\b` `\f` `\v` | bell, backspace, form feed, vertical tab |
| `\xhh` | the byte with the two-digit hexadecimal value `hh` |
| `\ooo` | the byte with the three-digit octal value `ooo` |
| `\uhhhh` `\Uhhhhhhhh` | the code point with that four- or eight-digit hexadecimal value, in UTF-8 |

Any other escape is an error.

```gloss
import "fmt";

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
import "fmt";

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
directory's (`my-lexer/` is `my_lexer`). The files of a package share
one scope: a declaration in one file is visible in all of them, in any
order. There is no `package` line.

A program is a package that declares a function `main` with no
parameters and no result. It starts by setting the package-level
variables of every package it uses, each package after the ones it
imports, and then calls `main`; when `main` returns, the program ends
with status 0.

### Imports

An import names a package by its path: a standard package by its name
(`"fmt"`, `"gloss/ui/html"`), and a package of the same program by its
path from the importing file's directory (`"./count"`, `"../util"`).
Imports come before a file's other declarations, and bind names in
that file only.

| Form | Binds |
|---|---|
| `import "text";` | `text`, the package's name: its `pub` names are `text.name` |
| `import "text" as t;` | `t` in its place |
| `import "math" as { sqrt, Pi };` | the names listed, used without a qualifier |
| `import "slices" as *;` | every `pub` name of the package, without a qualifier |
| `import "os" as _;` | nothing: the package is only linked in and set up |

Packages may not import each other in a cycle.

```gloss
// file: main.gl
import "fmt";
import "math" as { sqrt };
import "text" as t;
import "./shapes";

fn main() {
	val s = shapes.Square(side: 3);
	fmt.println(t.toUpper(shapes.describe(s)), sqrt(s.area()));
}
// file: shapes/shapes.gl
import "fmt";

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

```gloss-error
// file: main.gl
import "fmt";
import "./shapes";

fn main() {
	fmt.println(shapes.inner());
}
// file: shapes/shapes.gl
pub fn outer() int { inner() }

fn inner() int { 1 }
```

```output
inner
```

### Scopes

Names are looked up from the innermost block outwards: the block, the
blocks and function around it, the file's imports, the package, and
last the predeclared names ([Predeclared names](#predeclared-names)).
A name is in scope from the end of its declaration to the end of its
block; package-level names are in scope everywhere in the package.

A block may declare a name an outer block has, and the same block may
declare a `val` or `var` name again: the new name hides the old one
from there on, and may have another type.

```gloss
import "fmt";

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
`Option` and `Result` has come from the prelude, package `gloss/core`,
which every file imports without saying so.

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
| `Array<T, N>`, a tuple, a struct | each element or field its zero value, or its default ([Structs](#structs)) |
| `Option<T>` | `None` |
| an enum | its first variant, with a zero payload |
| an interface, a function | `nil` |
| a union with `nil` | `nil` |

A pointer `*T`, a `Result` and a union without `nil` have no zero
value, and nor has a struct, array or tuple that holds one. A local
variable of such a type must be given a value before it is read; the
compiler follows every path to check.

```gloss
import "fmt";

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
import "fmt";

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
elements: one typed element gives the others their type, and untyped
constants together take their default (`[1, 2.5]` is a `List<f64>`).
`[]` needs a type from its context. `...xs` inside a literal puts in
the elements of the list `xs`.

`xs[i]` is the element at `i`, counting from 0, and can be assigned
to; `xs[i:j]` is the list of elements `i` up to `j`, sharing storage
with `xs`, and either bound may be left out. An index outside the list
panics. `len(xs)` is the number of elements. `xs.push(v)` appends
through a variable, and `append(xs, v...)` returns the longer list.

Lists are not compared with `==`, but for a list against `nil`;
`matches(a, b)` compares them element by element.

```gloss
import "fmt";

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
`N` is a constant integer expression. It is a value: assigning or
passing one copies its elements. `Array<T, N>([a, b, c])` makes one
from a list literal, `Array<T, _>([...])` takes `N` from the literal,
and a list literal where an array is expected is an array. Arrays are
indexed and sliced as lists are (a slice of an array is a list sharing
its elements), and arrays of comparable elements are compared with
`==`.

```gloss
import "fmt";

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

A map literal is `{k: v, ...}`. Its types are the expected ones, or
come from its entries as a list literal's do; `{}` needs a type from
its context.

`m[k]` is the value at `k`, or `V`'s zero value when `k` is absent;
`val v, ok = m[k]` also says whether it was present, and `m.get(k)`
gives an `Option<V>`. `m[k] = v` sets an entry and `delete(m, k)`
removes one. `len(m)` is the number of entries. The zero map is `nil`:
it reads as empty, and the first write to a `nil` map held in a
variable, a field or an element allocates it.

A `for` over a map visits its entries in no particular order, which
may differ from one run to the next.

```gloss
import "fmt";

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

### Tuples

A tuple type `(A, B)` holds one value of each of its types, in order.
`(a, b)` makes one, `t.0` and `t.1` are its elements, and `(a,)` is a
tuple of one. A tuple is a value: assigning copies it. Tuples of
comparable types are compared with `==`.

A tuple is taken apart by naming its elements without parentheses:
`val a, b = t`. A function with several results returns a tuple
([Functions](#functions)).

```gloss
import "fmt";

fn main() {
	val t = (1, "one", true);
	val n, name, _ = t;
	var pair: (string, int) = ("a", 1);
	pair.1 = 2;
	fmt.println(t.0, n, name, pair, t == (1, "one", true));
}
```

```output
1 1 one (a, 2) true
```

`void` is the type with one value, `void()`: the result of a function
that returns nothing, and the `T` of a `Result<void, E>`.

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
needed, and otherwise the zero value of its type. The two forms do not
mix. Where the context expects the struct type, the name may be left
out: `{f: a}` or `{a, b}`.

`T(...v, f: a)` copies into the new value each field of the struct `v`
that `T` has by the same name; later fields and spreads win over
earlier ones.

`v.f` reads a field and, for a variable, can be assigned to. A struct
is a value: assigning or passing one copies its fields. Structs whose
fields are all comparable are compared with `==`, field by field.

A field may be named by a keyword. `struct { ... }` without a name is
an anonymous struct type, the same type wherever it is written with
the same fields.

```gloss
import "fmt";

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
fields is given by name or in order, and fields left out are zero.
`Name()` is the variant marked `@default`, and is an error for an enum
that marks none.

A payload is reached only by matching ([Patterns](#patterns)). Enums
whose payloads are comparable are compared with `==`: the same variant
with equal payloads. An enum does not convert to a number.

An enum may hold itself in a variant other than its first: the
compiler keeps such a variant behind a pointer it manages.

```gloss
import "fmt";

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

### Pointers

A `*T` points to a variable of type `T`. `&x` is a pointer to the
variable, field or element `x`, and `&T(...)` makes a new value and
points to it. `*p` is the variable pointed to; `p.f` and `p.m()` reach
through the pointer without it. Pointers are compared with `==`: equal
when they point to the same variable.

A `*T` always points to something: there is no nil pointer and no
pointer arithmetic. A pointer that may be missing is a `?*T`, which is
stored as the pointer alone. A `*T` goes wherever a `?*T` is expected,
without `Some`.

A `?*T` variable that has been tested against `None` is a `*T` where
the test says it is present: in the block of `if p != None`, after
`if p == None { return; }`, in the body of `for p != None`, and on the
right of `p != None &&`. Assigning to it ends that.

```gloss
import "fmt";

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
two results. Parameters may be named in the type, which changes
nothing. The zero value is `nil`, and calling it panics. Function
values are compared only with `nil`.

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
Naming another interface includes its methods.

`any` is the interface with no methods: every value can be assigned
to it. `error` is the interface with one method, `error() string`.

The zero value of an interface is `nil`. Two interface values are
equal when they hold the same type and equal values; comparing ones
that hold a type without `==` panics.

`v.(T)` is the `T` held by the interface value `v`, and panics if it
holds another type; `val x, ok = v.(T)` reports that instead.
`match typeof(v)` chooses by the type held ([Match](#match)).

```gloss
import "fmt";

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

An interface may also list types, `~int | ~f64`, where `~T` means
every type declared from `T`. Such an interface is only a constraint
on a type parameter ([Generics](#generics)).

### Unions

A union type `A | B` holds a value of one of its member types. The
order of the members does not matter, and `nil` may be a member. A
value of a member type goes wherever the union is expected.

`v is T` reports whether the union `v` holds a `T` (or, `v is nil`,
holds nothing). Where a test of a variable is known to have passed
the variable has the member type: in the block of `if v is T` and on
the right of `v is T &&`. A `match` on a union names its member types,
and in each arm the value has that type ([Match](#match)).

A union with `nil` has the zero value `nil`; another has none. Unions
of comparable types are compared with `==`.

```gloss
import "fmt";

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

### Type declarations

`type Name T;` declares a new named type with the same values as
`T`. It has none of `T`'s methods and does not mix with `T` without a
conversion; untyped constants still become it. `type Name = T;`
declares an alias: the same type under another name. Both may take
type parameters.

```gloss
import "fmt";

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

A constant converted to a type must fit it.

`transmute(T) x` is the bits of `x` read as a `T` of the same size;
neither type may hold a pointer.

```gloss
import "fmt";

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

## Still to be written

Packages and imports; types (numbers, strings, lists, maps, tuples,
structs, enums, unions, options, pointers, functions, interfaces);
declarations (`val`, `var`, `const`, functions, `impl`); expressions
and operators; blocks as values; statements (`if`, `for`, `loop`,
`match`, `defer`, `return`); patterns; generics and constraints; error
handling (`Result`, `?`, `??`); tasks, channels and the implicit
context; attributes, `#build`, `unsafe` and `foreign`.
