# The Gloss language reference

**In progress.** This defines the language; [Gloss by Example](../byexample)
teaches it. The sections present are complete; the list at the end says
which are still to be written.

Every program here is run by `misc/gloss/refcheck.py`, so what the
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

## Still to be written

Packages and imports; types (numbers, strings, lists, maps, tuples,
structs, enums, unions, options, pointers, functions, interfaces);
declarations (`val`, `var`, `const`, functions, `impl`); expressions
and operators; blocks as values; statements (`if`, `for`, `loop`,
`match`, `defer`, `return`); patterns; generics and constraints; error
handling (`Result`, `?`, `??`); tasks, channels and the implicit
context; attributes, `#build`, `unsafe` and `foreign`.
