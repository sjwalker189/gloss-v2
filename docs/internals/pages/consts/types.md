title: Constants: types and operators
tab: Types of constants
chapter: 2.9
place: 3
need: Required.
search: How the Gloss checker gives a constant expression its type. It explains the untyped types, how two operands agree on a type, the procedure for each operator, shifts, min, max and len.

```consts-steps | The checker's steps for four expressions, the operands first.
3.14 * 2
'a' + 1 == 98
1 << 3 + u8(250)
u8(200) + 100
```

In `3.14 * r` the literal is an `f64`, since `r` is one. In `var x: f32 = 3.14` the same literal is an `f32`. In `3.14 * 2` nothing says what it is. If each literal had a type of its own, one would have to write `f32(3.14)`, and `r * 2` would be an error, because 2 is an `int` and `r` is not.

So a literal has no type yet. It has a value, and a rough kind: a whole number, a fraction, a character, a string. A [[type => 2.1]] comes from what stands beside it, and if nothing does, a default is taken.

## Types without a size

Such an expression is an **untyped constant**, and has an *untyped type*. There are five for constants, and one for `nil`, which is no constant.

{{check consts-default}}
| Untyped type | Of | Default |
|---|---|---|
| `untyped bool` | `true`, and every comparison | `bool` |
| `untyped int` | `42` | `int` |
| `untyped rune` | `'a'` | `i32` |
| `untyped float` | `3.14` | `f64` |
| `untyped string` | `"a"` | `string` |

An untyped number has no size, so nothing overflows in it but the [limits of all values](values.md). `1 << 70` is a fine untyped int. It is an error only where it has to become an `int`.

All other types are **typed**: the basic types with a size, and types that a program declares over them, such as `type Small u8`. The type under a type is `u8` for both `u8` and `Small`. The rules for operators ask for the type under it, and two types are the same only if they are the same declaration. So `Small(3) + u8(2)` is refused, and `Small(3) + 2` is a `Small`.

A program cannot write an untyped type, but it can name such a constant: `const Big = 1 << 70` has the type untyped int.

## What is known of an expression

The checker keeps a small record for each expression, the **operand** ([[2.10]] has all of it). For constants three things matter:

- the type;
- the value, or none if it is not constant;
- whether the expression is **invalid**: a message has been given for it, and nothing is known.

An error leaves one of two things behind, and the difference decides which messages follow. If the type is certain, the operand keeps it and has no value: `u8(200) + 100` is wrong, and still a `u8`. If it is not, the operand is invalid. Whatever has an invalid operand is invalid too, without another message. So one mistake gives one message, and two mistakes in one expression give two.

## The procedure

```pseudo | The operand of an expression. error(at, text) gives a message, ends the procedure it stands in, and returns an invalid operand from it; if at and text are left out, the page on messages has them. message(...) gives one and goes on. hint is the type that the place of the expression expects, if any; it matters only for shifts.
check(e, hint):
    a literal: its value, untyped
    a name: what its declaration gave
    (x): check(x, hint)
    !x:
        x <- check(x, bool)
        if x is invalid: return it
        if x is no bool: error
        return not x, of x's type
    -x, +x, ^x, ~x:
        x <- check(x, hint)
        if x is invalid: return it
        if x is no number: error
        if ^ or ~, and x's type is
                not one of whole numbers:
            error
        if x has no value:
            return x's type, no value
        return typed(x's type, result)
    x op y: binary(op, x, y, hint)
    T(x): convert(T, x)
    len, min, max: see below

typed(type, v):
    -- for a result; at is where
    -- the whole expression begins
    if v is Lost: error(at)
    if type is untyped: return type, v
    if v does not fit type:
        message(at, "constant V
                     overflows type")
        return type, no value
    return type, v
```

`convert` and "fits" are on [the next page](taking.md), and [the one after it](messages.md#every-message) has the text and the place of every message. The steps for `-x` and the others on values are on [the first](values.md#arithmetic). A result is tested after each operator, so `u8(255) + 1 - 1` is an error at the sum.

For two operands:

```pseudo | An expression x op y. A type is of whole numbers, of numbers, of text or of truth by the type under it; untyped rune is one of whole numbers.
binary(op, x, y, hint):
    if op is && or ||:
        x <- check(x, bool)
        y <- check(y, bool)
        if one is invalid: return invalid
        if one is no bool: error
        if both have values:
            return untyped bool, x op y
        return x's type, no value
    if op is a comparison: hint <- none
    x <- check(x, hint)
    if op is << or >>:
        y <- check(y, none)
    else if x is valid and typed:
        y <- check(y, x's type)
    else: y <- check(y, hint)
    if one is invalid: return invalid
    if op is << or >>:
        return shift(op, x, y, hint)
    if one is an untyped int without a
            value, and the other one is
            of a type of fractions: error
    t <- common(x, y)
    if there is none: return invalid
    if op is a comparison:
        if op is not == and not !=, and
                t is truth: error
        if both have values:
            return untyped bool, x op y
        return untyped bool, no value
    if op is not defined on t: error
    if one has no value:
        return t, no value
    if op is / or %, and y = 0: error
    if t is one of whole numbers:
        x, y <- towhole(x), towhole(y)
        return typed(t, calc(op, x, y,
                             whole))
    return typed(t, calc(op, x, y))
```

Both sides are always checked, also of `false && x`, and the messages of both are given. The bool that a comparison gives says nothing of its operands, so neither of them gets the hint of the whole.

{{check consts-operators}}
| Operators | Defined on |
|---|---|
| `+` | numbers and text |
| `-` `*` `/` | numbers |
| `%` `&` `\|` `^` `&^` | whole numbers |
| `<` `<=` `>` `>=` | numbers and text |
| `==` `!=` | all five |

An untyped float is not one of the whole numbers here, whatever its value: `7.0 % 3` and `2.0 | 1` are refused.

A division by zero is found only if both operands have values. `n / 0` with a variable `n` is no error of the checker, and the program panics. The statement `n /= 0` is refused.

## Which type two operands get

```pseudo | The type of x and y together, or a message at the operator. The kinds of untyped types are number, string and bool.
common(x, y):
    if both are untyped:
        if their kinds differ: error
        return the later one of
            int, rune, float;
            else the type of x
    if both are typed:
        if they are not the same: error
        return it
    c <- the untyped one
    t <- the type of the other one
    whole <- c is an untyped float,
        t is one of whole numbers, and
        towhole(c) is not none
    if not whole and
            c's type cannot be a t: error
    if c's value does not fit t: error
    return t
```

{{check consts-becomes}}
| Untyped type | Can be |
|---|---|
| `untyped bool` | `bool` |
| `untyped string` | `string` |
| `untyped int` | every type of numbers |
| `untyped rune` | every type of numbers |
| `untyped float` | `f32`, `f64`, and a type of whole numbers if the value is whole |

The table names types without a size, and what is said of `bool` holds for every type with `bool` under it.

The untyped operand is tested before the operation: `u8(200) + 300` is refused because 300 is no `u8`, and not because 500 is none. The message says so. `u8(200) + 100` passes this test and fails at the result.

{{check consts-gives}}
| Expression | Type | Value |
|---|---|---|
| `'a' + 1` | untyped rune | `98` |
| `'a' * 1.0` | untyped float | `97` |
| `u8(5) + 2.0` | u8 | `7` |
| `2.0 + u8(5)` | u8 | `7` |
| `u8(5) + 'a'` | u8 | `102` |
| `f32(1) / 3` | f32 | `1/3` |
| `Small(3) + 2` | Small | `5` |
| `Small(3) == 3` | untyped bool | `true` |
| `Flag(true) && true` | untyped bool | `true` |
| `!Flag(true)` | Flag | `false` |

Here and below these declarations are in force: `type Small u8`, `type Flag bool`, and a variable `n` of the type `int`.

The value of a typed `f32` is not rounded. `f32(1) / 3` is a third, exactly, and `f32(0.1) == 0.1` is true, though no `f32` is 0.1. [The last page](declared.md#where-the-rounding-happens) says where it is rounded.

Beside a [[type parameter => 2.12]] an untyped constant must fit every type that the parameter's constraint lists. The result has no value, since each instance has its own.

## Shifts

In `x << y` the two operands do not have to agree. The result has the type of `x`, and `y` is only a count.

```pseudo | x << y and x >> y. at(y) is where the text of y begins. The least count that is refused is 2^17.
shift(op, x, y, hint):
    left <- op is <<
    if x or y is not of a type of
            whole numbers: error
    if y has a value:
        c <- towhole(y)
        if c < 0: error(at(y), ...)
        if x has a value:
            if left, x is not 0 and
                    c >= 2^17:
                error(at(y), ...)
        else if c > 2^64 - 1:
            error(at(y), ...)
    if both have values:
        c <- the smaller of c and 2^17
        return typed(x's type,
            shift(towhole(x), left, c))
    if x is typed:
        return x's type, no value
    if hint is a type of whole numbers:
        if x is no value of hint: error
        return hint, no value
    return untyped int, no value
```

The limit of 2^17 bits keeps the compiler from filling the memory for `1 << 1000000000`. It holds for one shift: `1 << 131071 << 131071` is taken. A shift to the right needs no limit, and since no value here has 2^17 bits after one shift, cutting the count off there changes nothing for it.

The last lines are for `1 << n`. The value of `1` is known, and that of `n` is not, so the program has to shift, in some integer type. It is the one that `1` would have in the place of the whole: in `var x: u8 = 1 << n` the shift is one of 8 bits. This is the only use of `hint` for constants, and the reason why it is handed down. With no hint, the shift is of an untyped int that has no value, and gets the default type, `int`, where it is used.

The constant has to be a value of the type that it takes: `var x: u8 = 300 << n` is an error, and so is `var x = (1 << 63) << n`. A shift without a type may get one later, in `u8(1) + (300 << n)` by the operand beside it. Then every constant that it is made of is tested at that place, here only the 300.

A fraction has no bits to shift. In `var x: f64 = 1 << n` and `1.5 * (1 << n)` the 1 would have to be an `f64`, and there is no such shift. In the terms of this chapter: an untyped int without a value cannot become a fraction, typed or not. So each place where a fraction is wanted asks for such an operand first: `binary` before `common`, and `give` and `convert` after they have found that an untyped int could be stored there.

{{check consts-gives}}
| Expression | Type | Value |
|---|---|---|
| `u8(1) << 7` | u8 | `128` |
| `1 << u8(7)` | untyped int | `128` |
| `'a' << 1` | untyped rune | `194` |
| `1 << n` | untyped int | none |
| `u8(1) << n` | u8 | none |
| `0 << 200000` | untyped int | `0` |
| `1 >> 99999999999999999999` | untyped int | `0` |

## len, min and max

`len(s)` of a text is an `int`: the number of bytes, or without a value if `s` has none. If the argument is of another kind the error leaves an invalid operand. If it was invalid already the result is an `int` without a value, for a length is an `int` in any case.

For `min` and `max` check all arguments, each with the hint of the call. If one is invalid, so is the result, without another message. Then:

```pseudo | min and max. The first error ends it; only give goes on with the next argument.
minmax(which, args):
    for each argument a:
        if a is neither number nor text:
            error(at a)
    t <- the type of the first typed one
    if there is one:
        for each argument a:
            if a is untyped:
                give(a, t)
            else if a's type is not t:
                error(at a)
        return t, no value
    for each argument a:
        if a is text and the first is
                not, or the other way:
            error(at a)
    if one has no value:
        return default of the first one's
               type, no value
    best <- the first
    for each later argument a:
        if a < best (for max: a > best):
            best <- a
    return the latest of int, rune, float
        among the types (for text: the
        first one's), the value of best
```

`give` is [on the next page](taking.md#a-value-where-a-type-is-wanted): it tests whether the constant can be stored in `t`. Of two equal values the first is taken. It shows only in the form: `min(1, 1.0)` is the Whole 1, and `min(1.0, 1)` the Fraction.

With a typed argument the result is not constant, even if all arguments are. `const N = max(u8(3), 7)` is refused with "is not constant". Nothing speaks against folding it. The compiler does not.
