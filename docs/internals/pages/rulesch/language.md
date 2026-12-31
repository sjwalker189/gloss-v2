title: What a rule says
tab: The rewrite language
chapter: 4.6
place: 1
need: Required.
search: The language of the rewrite rules of the Gloss compiler in full: how a file of rules is read, alternatives, names, types, numbers and symbols, conditions, results, rules for blocks, and exactly how a rule is matched with a value, with commutative operations tried in both orders.

```text
(Add64 (Const64 <t> [c]) (Add64 (Const64 <t> [d]) x)) => (Add64 (Const64 <t> [c+d]) x)
```

`3 + (4 + n)` is `7 + n`. The compiler knows some thousands of such facts, for whole numbers, for loads and stores, for the instructions of each machine. Written as code each would be twenty lines that take values apart, compare them and put new ones together, and one wrong index would be a wrong program. So they are written as **rules**, one line each: what a [[value]] looks like, `=>`, and what it becomes.

Even [[lowering => 4.16]], the step from general operations to those of a machine, is nothing but rules. `(Mul64F ...) => (FMULD ...)` is all there is to say about a product of two `f64` on arm64.

This page is the language. [The next one](driver.md) applies rules to a function, and [the last](compiler.md) turns them into code. The rules themselves are in the reference: [general ones](../ref/rules-generic.md), for [strings, lists and division](../ref/rules-parts.md), for [arm64](../ref/rules-arm64.md) and for [amd64](../ref/rules-amd64.md). That page R.15 says in short how to read a rule. Here is what a program needs. The code in the rules also reads fields and calls functions of the compiler: before you can read a whole file you need the two tables of [the page on helpers](helpers.md), of [what is read with a dot](helpers.md#what-else-the-code-reads) and of [the functions](helpers.md#all-functions).

## Reading a file

A file is read line by line.

1. A line that begins with `import ` names a package that the code in the rules uses. It is no rule.
2. From any other line, what follows the first `//` is dropped.
3. The line is added to the rule that is being read, with a space between. Every run of spaces and tabs becomes one space, and the ones just inside of parentheses go.
4. If the text now has as many `(` as `)`, has a `=>`, and does not end with it, it is a rule. Reading starts anew.

More `)` than `(`, or a second `=>`, is an error: a parenthesis was forgotten, and the rule ran into the next one.

A rule is cut at its first `=>`. What is before it is cut at its first `&&`: the **left side**, and the **condition**, if there is one. What follows the `=>` is the **result**. An `&&` in the result belongs to the code there.

## Alternatives

Most facts hold for 8, 16, 32 and 64 bits alike. A list such as `(8|16|32)` in the left side or in the result stands for one of its members.

{{check rulesch-expands}}
| Rule | Stands for |
| --- | --- |
| `(Sub(8\|16) x x) => (Const(8\|16) [0])` | `(Sub8 x x) => (Const8 [0])` `(Sub16 x x) => (Const16 [0])` |
| `(Not (Eq(8\|B) x y)) => (Neq(8\|B) x y)` | `(Not (Eq8 x y)) => (Neq8 x y)` `(Not (EqB x y)) => (NeqB x y)` |
| `((Eq\|Neq)8 s:(Sub8 x y) (Const8 [0])) && s.uses == 1 => ((Eq\|Neq)8 x y)` | `(Eq8 s:(Sub8 x y) (Const8 [0])) && s.uses == 1 => (Eq8 x y)` `(Neq8 s:(Sub8 x y) (Const8 [0])) && s.uses == 1 => (Neq8 x y)` |
| `(Or8 x (Const8 [c\|1])) => (Or8 x (Const8 [c\|1]))` | `(Or8 x (Const8 [c\|1])) => (Or8 x (Const8 [c\|1]))` |

- A list is `(`, two or more words with `|` between them, and `)`. A word has letters, digits and `_`.
- All lists of a rule go together: the first rule has the first member of each, the second the second. So they have the same length, and a rule with lists of 4 and 4 members is 4 rules, not 16. Lists of different lengths are an error.
- Between `[` and `]`, where Gloss code stands, `|` is Gloss's operator. A list counts only if there are as many `[` as `]` before it on its side of the rule.
- The condition is never changed. It holds for all alternatives as it stands.

The rules that come of one line stand in its place, in the order of the list. From here on a rule has no lists.

## Terms

The left side, the result and their arguments are **terms**.

```text
x                    a name
_                    anything
x:(Op ...)           an operation, and a name for its value
(Op <type> [number] {reference} arguments)
```

A term that begins with `(`, after a name and a colon if there are any, is an operation. The part between its parentheses is cut at the spaces that are not inside another bracket. The first piece is the operation. Of the others, one in `< >` is the type, one in `[ ]` the number, one in `{ }` the reference, and any other is an argument, in order. While a bracket is open, only brackets of its own kind are counted: a `<` between `(` and `)` means "less". The space after `x:` is no place to cut.

An operation is one of the [general ones](../ref/ops-general.md) or one of the machine that the file is for, without its prefix: `FMULD`. The number of arguments must be the operation's. If it takes [any number](../ref/ops.md#the-columns), the term says how many there are, or ends with `___`, which stands for any more. The two sets of names overlap nowhere today. If one did, the number of arguments would have to decide.

Two forms are not matched like the others:

- `(Op ...) => (Other ...)`, with three dots, is a **rename**. The operation is changed, and everything else stays. It has no condition, both operations keep the same kind of number and reference, and it is the only rule for `Op`.
- A term whose first word is a kind of block is a [rule for blocks](driver.md#rules-for-blocks).

## Names

The first time a name stands on the left side, it gets what stands there. Each further time, what stands there is compared with it, and the rule does not fit if they differ. The left side is read from the left to the right, a value before its arguments, and in a value its name, its type, its number, its reference, and then the arguments.

In the brackets stands a name, or any other code. Code is worked out, and compared. `[0]` fits a constant 0, and `[64-c]` fits if `c` has a value already and the sum is right.

What is compared, and when two are the same, depends on the place:

| Place | What a name gets | The same if |
| --- | --- | --- |
| an argument | the value | it is one and the same value. Two values that compute the same are not |
| `<t>` | the type | it is the same record. The types of whole numbers have one record each, and so has `*T` for each T. Two structs with the same fields have two |
| `[c]` | the number in `auxInt`, as the type that belongs to the operation | the numbers are equal in that type |
| `{s}` | the reference in `aux` | it is the same symbol, variable or type, or an equal text |

[Every operation says](../ref/ops.md#what-an-operation-keeps) what kind of number and reference it has. In a rule they have these types:

{{check rulesch-kinds}}
| Kind | `[c]` is | `{s}` is |
| --- | --- | --- |
| `Bool` | `bool` | |
| `Int8` | `i8` | |
| `Int16` | `i16` | |
| `Int32` | `i32` | |
| `Int64` | `i64` | |
| `Int128` | a number that is always 0 | |
| `UInt8` | `u8` | |
| `Float32` | `f32` | |
| `Float64` | `f64` | |
| `CCop` | an operation: a condition | |
| `FlagConstant` | four flags | |
| `ARM64BitField` | a field of bits | |
| `ARM64ConditionalParams` | a condition with flags | |
| `String` | | a text |
| `Sym` | | a symbol, a variable or nothing |
| `Call` | | a call |
| `Typ` | | a type |
| `SymOff` | `i32` | a symbol, a variable or nothing |
| `CallOff` | `i32` | a call |
| `SymValAndOff` | two numbers in one | a symbol, a variable or nothing |
| `TypSize` | `i64` | a type |
| `PanicBoundsC` | `i64` | a number |
| `PanicBoundsCC` | `i64` | two numbers |

This is more than a note on spelling. With `c` an `i8`, `c+d` wraps round at 8 bits, and `c < 0` asks for the sign of an `i8`. The number in `auxInt` always has 64 bits, with the sign extended, so to read it is to cut it, and to write it back is to extend it again. For a floating-point number the equality is that of floating-point numbers. So `[0]` fits -0 as well, and a rule that must not take it has to ask, as `(Neg64F (Const64F [c])) && c != 0` does. A NaN is equal to nothing, itself included.

Some names mean something from the start. `v` is the value that the rule is tried on. `b` is its block, or in a [rule for blocks](driver.md#rules-for-blocks) the block that the rule is tried on; in a result [after `@`](driver.md#the-result) it is the block that the code behind the `@` gives. `config` is what is known of the machine, `typ` the common types, as in `<typ.uInt64>`, and `fe` functions of the compiler around. A left side that gives one of these five to something else is an error. `true`, `false` and `nil` stand for themselves. An operation in code is `opConst64`, and one of a machine `opARM64Equal`.

## Code

The code in a rule is an expression of Gloss. An engine that reads the rules has to work these out, and no others:

- a name; a whole number, also as `0x7fff`; a text in quotes;
- `-x`, `!x` and `^x`, which turns over all bits;
- operators, from those that bind most to those that bind least: `* / % << >> & &^`, then `+ - | ^`, then `== != < <= > >=`, then `&&`, then `||`. Those of one line go from the left to the right;
- `x.y`, `x[i]`, `f(x, y)` and `x.f(y)`. In `PanicBoundsCC(cx:c, cy:d)` the names before the colons only repeat the order;
- `len(s)`, how many bytes a text has;
- `i8(x)` to `u64(x)`, `f32(x)` and `f64(x)`, which convert a number, and `ValAndOff(x)`. `int` is `i64`, and `uint` is `u64`.

A number written in a rule has no type of its own, and no limit. It takes that of the other operand: `1<<63` is the highest bit beside a `u64`, and beside an `f64` it is 2 to the power of 63. `/`, `%`, `>>` and `<` go by the type of the numbers, so those of a `u64` have no sign.

Three cases need care:

- **A shift has the type of its left side alone.** The count may have any type. If the left side is a number without a type, it takes the type that the whole shift is used as: in `1<<uint(8-c)-1 < d` that is the type of `d`, for `uint(8-c)` is only a count.
- **A count** of the whole width or more gives 0, or -1 for a negative number shifted to the right. A negative count of a type with a sign is an error, on which the compiler would stop. Most rules leave none: they ask for `c >= 0` before, or make the count a `u64`, in which -1 is very large. A few rely on the order instead. The rule for `((x >> c) & d) << e` shifts d by e and asks for `c >= e` only. But if e is negative, a rule above it has made 0 of the whole shift.
- **`f32(n)`** of a whole number is rounded once, to the nearest `f32`, and between two that are as near to the even one. By way of an `f64` some would be rounded twice. A floating-point number becomes a whole one only where a condition has asked before that it fits; its fraction is dropped.

{{check rulesch-gives}}
| Code | Value | Why |
| --- | --- | --- |
| `1<<3+1` | `9` | a shift binds more than a sum |
| `6 &^ 3` | `4` | 6 without the bits of 3 |
| `^i32(5)` | `-6` | all 32 bits turned over |
| `i64(-7) / 2` | `-3` | the fraction is dropped, toward 0 |
| `i64(-7) % 4` | `-3` | the sign of the left number |
| `i32(1) << u64(i64(-1))` | `0` | the count is very large |
| `i64(f32(i64(1152921573326323713)))` | `1152921642045800448` | see below |

The last number is 2^60 + 2^36 + 1, just above the middle between two `f32`. Rounded to an `f64` first it would be the middle, and then become 2^60.

## Matching

An operation can be [[commutative => operation]]. Then `(Add64 (Const64 [c]) x)` has to fit `n + 3` as well as `3 + n`, or every rule would be written twice. The first two arguments are tried as they stand and then exchanged, at every place of the left side where the operation is commutative. Three lines of the rules have three such places.

So there is more than one way to fit, and the first that works is taken. The condition is a part of it: if it does not hold, the search goes on with the next way. This decides whether a rule fits, and with which names:

```pseudo | Whether a rule fits. It starts with fit([(the left side, v)], no names), and gives names or nothing. `x's` is said of what stands in the function, `p's` of what stands in the rule.
fit(work, names):
    if work is empty:
        if there is no condition, or
                it holds with names:
            return names
        return nothing
    (p, x) <- the first of work
    rest <- work without it
    if p is _:
        return fit(rest, names)
    if p is a name:
        if names has p:
            if it is not x: return nothing
            return fit(rest, names)
        return fit(rest, names with p = x)
    if x's operation is not p's:
        return nothing
    if x has fewer arguments than p:
        return nothing
    if x has more, and p does not end
            with ___:
        return nothing
    if p has a name:
        names <- names with it = x
    for each that p has, of <type>,
            [number], {reference}:
        there <- what x has in that place
        if p says _: go on with the next
        if p says a name without a value:
            names <- names with it = there
        else if what p says is not the
                same as there:
            return nothing
    found <- fit(p's arguments with x's,
            and then rest, names)
    if found, or p's operation is not
            commutative:
        return found
    exchange the first two of x's
            arguments in those pairs
    return fit(the pairs, and then rest,
            names)
```

`names` is a list that is handed on and never changed, so what a failed attempt has added is forgotten with it.

{{rulesch-fit moved opt v14 (Add64 (Add64 i:(Const64 <t>) z) x) in running/rulesch.gl | The search for `(n + 3) + (by + 4)`. The rule moves the constant of an inner sum outwards. `v14` is the whole sum, `v11` the first of its two arguments. The constant is the second argument of `v11`, so the first order fails there and the exchanged one fits.}}

The order of the attempts matters where two ways fit with different names. With the inner sums of `(n + 3) + (by + 4)` exchanged the rule would fit too, and move the 4. Any choice gives right code. The compiler's own code needs this one.

**Conditions** may do something as well as ask. `clobber(m2, m3)` makes two values invalid and is always true. So it stands last, after everything that can fail, and a program must work out `a && b` from the left and stop at the first false.

## What this leaves out

A left side cannot say "either", "not", or "somewhere further up". What it cannot say is code: `x.op != opConst64`, or a function of the compiler such as `isSamePtr`. [[4.7]] has all of them. A rule cannot look at who uses a value either, only at how many use it. And it changes only the value it was tried on. What others see of the change, they see through that value.

A first version needs all of this page, but for `___` and the kinds of numbers that only machines have. It does not need all rules: [[4.14]] and [[4.16]] say which.
