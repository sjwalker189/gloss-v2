title: The smallest language that will do
tab: The first subset
search: The first of two subsets of Gloss for a rebuild that begins with nothing. It has the constructs that the running program needs and those that a library of fifty lines needs to print a number. The page gives this library and a grammar of a page as files, and says what each construct must mean.
chapter: L.2
place: 2
need: Required for whoever starts without a Gloss toolchain. With one, you may go to the whole language at once.

{{program The running program. It has about twenty lines, and they do not show what the program asks of a compiler.}}

This program is the first that your compiler has to run. A compiler for it alone could be small: one enum, one match, one loop, a sum of two floating-point numbers. But the last line of `main` calls `std.fmt`, and `fmt.println` stands on {{m plan.packages}} packages, with reflection, a memory with a collector, and tasks. Nearly the whole language occurs in them.

So the first language is not that of the running program and all it imports. It is that of the program, and of the least library that can take the place of `std.fmt`. This page gives this **subset**: its constructs, the library written in it, its grammar, and its meaning. The [[first compiler => Z.1]] of the last part is one for it.

## What the program needs

A **construct** is a form of the language that can be there or not: an enum, a `for` over a list, the operator `%`. [The table of constructs](constructs.md) has all of them, with a rule for each that finds it in a tree. In the running program the rules find these, and no others:

{{check planfirst-constructs program}}
| Part | Constructs |
| --- | --- |
| declarations | `import` `function` `parameter` `enum` `variant-with-names` |
| statements | `var` `assign-operator` `for-in` `last-value` |
| expressions | `fraction` `template` `arithmetic` `call` `member-of-package` `member-of-type` `list` |
| match | `match` `pattern-name` `pattern-variant` |

The only type that it names, besides its own, is `f64`. Two of these constructs reach out of the program: `member-of-package`, for `fmt.println`, and `template`, for `` `total ${total}` ``. Both are calls of a library. The compiler takes them out of the program before anything else looks at it:

1. A template becomes a sum of strings: its pieces of text, and for each `${x}` the call `number(x)`, if `x` is an `f64`. A piece of text with nothing in it is left out. `` `total ${total}` `` becomes `"total " + number(total)`.
2. `fmt.println(s)`, where `s` is a string, becomes `line(s)`. The import is then of no use, and is passed over.

These are not what the real compiler does. It turns a template into other calls, and compiles `fmt.println` like any function. But the program has the same meaning, and nothing after the front end changes when the real library takes over.

## The least library

`number` and `line` are the library. They are written in Gloss, in the subset that they define: the constructs that the program has not, and that are used here, belong to the first language for this reason alone.

```file plan/least.gl | What `fmt.println` does, for one string. `emit` is a call of the real library here, so that the file can be tried with the real compiler.
import std.fmt;

// emit writes s. It is the one function that this language cannot
// express: your compiler puts a call of the system here.
fn emit(s: string) {
	fmt.print(s);
}

// line writes s and the end of the line.
fn line(s: string) {
	emit(s + "\n");
}
```

In your compiler `emit` has no body. A call of it gives the system the address and the length of `s`, with file 1, the standard output: the system call `write`. Its number and its registers are different on [[macOS => S.1]] and on [[Linux => S.2]]. `write` may take only a part of the string, and gives the number of bytes that it took. Of one short line to a terminal or a file it takes all.

```file plan/least.gl | From a number to its text.
// digits returns n in decimal. n is not negative.
fn digits(n: int) string {
	if n < 10 {
		return "0123456789"[n:n + 1];
	}
	return digits(n / 10) + digits(n % 10);
}

// number returns the shortest text that is read as x again, or "?".
fn number(x: f64) string {
	// Only what is no number is unequal to itself.
	if x != x {
		return "?";
	}
	if x < 0.0 {
		return "-" + number(-x);
	}
	if x >= 1000000.0 {
		return "?";
	}
	if x < 0.0001 {
		if x != 0.0 {
			return "?";
		}
	}
	var scale = 1.0;
	for f64(int(x * scale + 0.5)) / scale != x {
		scale *= 10.0;
		if x * scale >= 1000000000000000.0 {
			return "?";
		}
	}
	val n = int(x * scale + 0.5);
	var place = int(scale);
	var out = digits(n / place);
	if place > 1 {
		out += ".";
	}
	for place > 1 {
		place = place / 10;
		out += digits(n / place % 10);
	}
	return out;
}
```

A floating-point number has to be printed so that its text is read as the same number again, and in as few digits as that allows: 15.14, and not 15.140000000000001. `number` finds this text by trying. Take *x* = 15.14:

1. `scale` is 1. *x* · 1, rounded to a whole number, is 15, and 15 / 1 is not *x*.
2. `scale` is 10. 151 / 10 is not *x*.
3. `scale` is 100. 1514 / 100 is *x*, so the digits are 1514, and the point stands before the last two.

The digits in front of the point are `n / place`. Each digit after it is found by dividing by ten less, and taking what is left over a ten.

**Why this is right.** `n` and `scale` are whole numbers below 2^53, or powers of ten up to 10^22, and an `f64` holds both exactly. The machine divides them with one rounding, to the nearest number that there is. Reading the text `15.14` means the same: the `f64` that is nearest to 1514 / 100. So the comparison asks just the right question. Every decimal number of 15 digits or less has an `f64` of its own, so no other text of that length can be meant, and the smallest `scale` gives the shortest one.

**When it ends.** `scale` grows with each turn, and the loop is left when `x * scale` reaches 10^15. That holds for every *x* from 0.0001 on. For 0 the first comparison already fits. What is no number, the result of 0.0 / 0.0, is below nothing and equal to nothing, so without the first test of `number` the loop would never end.

**What it cannot do.** `number` gives `?`, or `-?` for a negative one, where these reasons do not hold, or where the real library writes something else. That is so if the text needs more than 15 digits, such as that of 1.0 / 3.0; from 1,000,000 on, and below 0.0001 but for 0, where `std.fmt` writes a power of ten, `1e+06`; and for what is no number. For -0.0 it writes `0`, and `std.fmt` writes `-0`. For all other numbers it gives what `std.fmt` prints: the site's check compares 300,000 of them. [[The library's own algorithms => P.2]] do it for all.

This is the whole library. The running program, with the two replacements made by hand, needs nothing else:

```run | `main.gl` is the running program. The commands do what the compiler has to do with it: they drop the import, and put calls in place of the template and of `fmt.println`.
sed -e '/^import/d' -e 's/fmt.println(`total ${total}`)/line("total " + number(total))/' main.gl >plan/main.gl
tail -n 7 plan/main.gl
cd plan
gloss run least.gl main.gl
```

```output
fn main() {
	var total = 0.0;
	for s in [Shape.Circle(1.0), Shape.Rect(3.0, 4.0)] {
		total += area(s);
	}
	line("total " + number(total));
}
total 15.14
```

What the library adds to the subset:

{{check planfirst-constructs library}}
| Part | Constructs |
| --- | --- |
| statements | `val` `assign` `if` `for-condition` `return` |
| expressions | `whole-number` `string` `remainder` `sign` `equal` `order` `slice` |

And the types `int` and `string`. Together the first subset is 31 of the 165 constructs.

## Its grammar

This is the grammar of the subset, in [the notation of the whole one](../ref/grammar.md#the-notation). A parser for it needs no tables and one function for each rule. The lines that begin with `==` are headings.

```file plan/first.ebnf | Files, declarations and types. The names after a colon are the kinds of the nodes.
-- Copyright 2026 The Gloss Authors. The licence is in the file LICENSE.

== Sets of tokens

set Name = IDENT TYPEIDENT
set Number = INT FLOAT
set Compared = "==" "!=" "<" "<=" ">" ">="
set Changed = "=" "+=" "-=" "*=" "/="

== Files

SourceFile : SourceFile = { Import ";" } { EnumDecl | FnDecl }
Import : ImportDecl = "import" ImportPath
ImportPath : ImportPath = Name { "." Name }

EnumDecl : EnumDecl = "enum" TYPEIDENT "{" Variant ** "," "}"
Variant : Variant = TYPEIDENT [ "(" Param ** "," ")" ]

FnDecl : FnDecl = "fn" IDENT ParamList [ Type ] Block
ParamList : ParamList = "(" Param ** "," ")"
Param : Param = IDENT ":" Type
Type : NameType = Name
```

```file plan/first.ebnf | Statements.
== Statements

Block : Block = "{" { Statement statementEnd } "}"
statementEnd = ";" | &("}") | <L1>

Statement =
	  ReturnStmt
	| IfStmt
	| ForStmt
	| Declare
	| ChangeOrCall
ReturnStmt : ReturnStmt = "return" Expr
IfStmt : IfStmt = "if" Expr Block
ForStmt : ForStmt = "for" ( ForEach | Expr ) Block
ForEach : DeclareStmt = &(IDENT 'in') NewName 'in'/In Over
Over : RangeExpr = Expr
Declare : DeclareStmt = ( &('val' IDENT "=") 'val'/Val | "var" ) NewName "=" Expr
NewName : NameExpr = IDENT
ChangeOrCall = Expr ( Changed Expr ^AssignStmt | ^ExprStmt )
```

```file plan/first.ebnf | Expressions and match.
== Expressions

Expr = Sum { Compared Sum ^BinaryExpr }
Sum = Product { ( "+" | "-" ) Product ^BinaryExpr }
Product = Signed { ( "*" | "/" | "%" ) Signed ^BinaryExpr }
Signed = Minus | Operand
Minus : PrefixExpr = "-" Signed
Operand = Atom { ArgList ^CallExpr | "." Name ^FieldExpr | "[" Expr ":" Expr "]" ^SliceExpr }
ArgList : ArgList = "(" Arg ** "," ")"
Arg : Arg = Expr

Atom = Literal | Template | List | Match | NameUse
Literal : Literal = Number | STRING
Template : TemplateExpr = TEMPLATEHEAD Expr { TEMPLATEMIDDLE Expr } TEMPLATETAIL
List : ListExpr = "[" Expr ** "," "]"
NameUse : NameExpr = Name

== Match

Match : MatchExpr = "match" Expr "{" Arm ** "," "}"
Arm : MatchArm = Pattern "=>" ArmValue
ArmValue : ExprStmt = Expr
Pattern : VariantPat = TYPEIDENT [ "(" NewPart ** "," ")" ]
NewPart : BindPat = IDENT
```

Look-ahead is needed in two places. `'val' IDENT "="` begins a declaration, and anywhere else `val` is a name. After `for` a name with the word `in` behind it begins a loop over a list. `<L1>` is no look-ahead: it asks whether the token that was read last is a `}`, after which a statement needs no `;`.

It is a part of the whole grammar, and gives the same trees. The site's check reads the running program and the library with both. Two things are simpler than in the whole one, because the subset has nothing that would need them:

- The `{` after `if x` or `for x < y` always begins the block. In the whole language an expression may begin with `{` too, and the parser has to know that it stands [in the head of a statement](../ref/grammar.md#switches).
- `<` always compares. Nothing in the subset has type arguments.

The lexer is small too: names, whole numbers and fractions in decimal, strings with `\n`, templates, comments that run to the end of the line, and the operators and words that the rules name. The grammar only asks for a token `INT`, `FLOAT` or `STRING`. A lexer that also reads `0x1F`, `1_000`, other escapes and `/* */` does no harm, and nothing in the two files needs it. If you have written [the lexer](../lexer.md) in full, use it as it is.

### What the grammar cannot see

The grammar takes some programs that are not in the subset. For these you need [the patterns](constructs.md#the-patterns), or the checker says no.

{{check planfirst-both}}
| Statement | By the grammar | By the constructs |
| --- | --- | --- |
| `a = Shape.Circle(1.0);` | in | in |
| `a = b.c;` | in | out |
| `a = Point(1);` | in | out |
| `a = todo;` | in | out |
| `if a { f(); } else { g(); }` | out | out |
| `a = b && c;` | out | out |
| `a = b % 2;` | in | in |
| `a %= 2;` | out | out |
| `a = (b + c) * d;` | out | out |
| `a = b < c;` | in | in |
| `match a { Dot => b, _ => c }` | out | out |

`b.c` is read like `Shape.Circle`, and only the capital letter tells the two apart. There are no parentheses around an expression: neither file needs them.

## What it means

A checker for the subset is a table. There is no conversion between types but the two that are written as calls, and each literal has one type: a whole number is an `int`, a fraction an `f64`. In the whole language `var x: f64 = 3;` is right, and the 3 is an `f64`. The two files never use this.

| Form | Takes | Gives |
| --- | --- | --- |
| `a + b` | two of `int`, `f64` or `string`, of the same type | that type |
| `a - b`, `a * b`, `a / b` | two `int` or two `f64` | that type. For `int`, `/` cuts off the fraction |
| `a % b` | two `int` | `int`, what `/` leaves over |
| `-a` | `int` or `f64` | the same |
| `a == b`, `a != b`, `a < b` and so on | two `int` or two `f64` | a truth value, which only `if` and `for` take |
| `s[a:b]` | a `string` and two `int` | the bytes from `a` up to `b`, without `b`: a `string` that shares the memory |
| `int(x)`, `f64(x)` | `f64`, `int` | the other. `int` cuts off the fraction. A number that is too large gives the largest or the smallest `int`; `number` never asks for that |
| `[a, b]` | values of one type | a list, which only `for` takes |
| `f(a, b)` | a value for each parameter, of its type | the type after the parameters |
| `E.V(a, b)` | a value for each field of the variant | `E` |
| `match e { V(a) => x, ... }` | an enum, and an arm for each variant, each once | the type of the arms, which all have the same |

The rest, form by form:

- **A function** gives the value of its last expression, if there is no `;` after it, or that of a `return`. One without a type after the parameters gives nothing. A function may be used before it is declared, and may call itself: `digits` does.
- **Operands and arguments** are evaluated from left to right, before the operation or the call.
- **`if c`** runs its block if `c` is true. **`for c`** asks before each turn, the first too.
- **`for x in xs`** evaluates `xs` once, and runs its block for each value in order. `x` is a new variable in each turn.
- **`a += b`** is `a = a + b`, and the three others alike.
- **A variable** lives in its block. `var` can be changed. `val` cannot, and a first compiler may treat it like `var`. A name may not be declared twice in one block.
- **The names of a pattern** are new variables in their arm. They stand for the fields of the variant in their order.
- **A string** is an address and a length. `a + b` needs new memory for both. The running program and the library ask for less than 100 bytes in all, so a first runtime can hand out memory and never take it back.
- **An `int`** has 64 bits and starts again from below when it gets too large.

What a program in the subset can do wrong at run time is little: to divide an `int` by zero, to cut a string outside its bounds, and to call itself without end. The real runtime stops the program with a message then. The two files do neither, and a first compiler may leave the tests out, until it compiles programs that somebody else wrote.

## How to test your own

First the parser. `gloss run ./grammar -tree FILE`, in `docs/internals`, prints the tree of any file. Yours must give the same for `plan/least.gl` and for the running program. Both can be had from the site, as `code/plan/least.gl` and on this page.

Then the program. Without a released toolchain, the first line that it prints is the test. `total 15.14` needs the match, the loop, the enum in memory, the calls, and the library: a wrong register or a wrong slot gives another number. Three smaller programs find the place sooner. Let `main` call `line("a")`, which needs only the call of the system. Then `line(digits(1514))`, for calls that call themselves and sums of strings. Then `line(number(15.14))`, for the floating-point numbers.

With a toolchain, compile your own small programs in the subset with both, and compare what they print.
