title: Constants: messages
tab: Messages about constants
chapter: 2.9
place: 5
need: Optional. A checker needs the places of its errors and a reason. The exact words matter only to whoever compares messages with the compiler's.
search: Every message of the Gloss checker about a wrong constant, with its place. It says how a value is written in a message, in full or with six digits, how an operand is named, and why the last digit of a message must not depend on the machine.

{{check consts-gives}}
| Expression | Type | Message |
|---|---|---|
| `u8(1) + 1e20` | refused | `mismatched types untyped float and u8: 100000000000000000000 overflows u8` |
| `u8(1e20)` | refused | `cannot convert 1e+20 to u8: overflows u8` |
| `f32(1) + 1e40` | refused | `mismatched types untyped float and f32: 1e+40 overflows f32` |
| `Small(1) + 300` | refused | `mismatched types untyped int and Small: 300 overflows u8` |
| `Small(300)` | refused | `cannot convert 300 to Small: overflows Small` |

The first two rows have the same number, once in full and once short. The last two have the same type, once by its name and once as the type under it. There is no deep reason for either, so here are the rules.

## How a value is written

A value has two texts. **In full** a Whole is its decimal digits, and so is a Fraction that is a whole number. A Rounded number is `0x.Mp+E`: the digits of `0.M` in hexadecimal without zeros at the end, and the power of two in decimal with its sign. **Short** is the same for a Whole, and at most six digits for every Fraction and every Rounded number, whole or not.

| Where V stands | Text |
|---|---|
| `V overflows T`, if `T` is a type of whole numbers | in full |
| `V overflows T`, if `T` is `f32` or `f64` | short |
| `cannot convert V to X` | short, for every `X` |
| `constant V overflows X`, from an operator | short; for a type of whole numbers the value is a Whole |

`V overflows T` is the reason that [`fits`](taking.md#ranges) returns, and stands in many messages. The third row does not use that reason but words its own. A Rounded number in full is rare: `u8(1) + 100 * (1e1300 / 1e1299)` says `0x.fap+10 overflows u8`.

The form of a value decides, and not its type. `f32.Max` and `f64.Max` are [Fractions](taking.md#ranges), so they are short: `f32.Max * 2` says `6.80565e+38`.

{{check consts-says}}
| Value | Short |
|---|---|
| `2.5` | `2.5` |
| `1e30 / 1` | `1e+30` |
| `100000.5` | `100000.5` |
| `1000000.5` | `1.0000005e+06` |
| `1234567.5` | `1.23457e+06` |
| `0.00001` | `1e-05` |
| `1 / 3.0` | `0.333333` |
| `f32.Max * 1.0` | `3.40282e+38` |
| `1e2000 / 3` | `3.33333e+1999` |

```pseudo | The short text of a Fraction or a Rounded number. A Fraction is made Rounded first. The sign is put before the text.
say(v):
    x <- nearest f64
    if v = 0: return "0"
    if x is too large, or 0:
        return beyond(v)
    digits, t <- the first 6 decimal
        digits of x, to the nearest, in
        the middle to the even one; t is
        the power of ten of the first one
    s <- written(digits, t)
    if s has a "." or v is whole:
        return s
    -- it looks whole, and is not
    digits, t <- the fewest digits whose
        nearest f64 is x
    return written(digits, t)

written(digits, t):
    drop the zeros at the end of digits
    if t < -4 or t >= 6:
        d.ddde+tt : with the sign always,
        and two digits of t or more;
        no "." if there is one digit
    else:
        the digits with the point where it
        belongs, zeros up to the units,
        no "." if nothing comes after it
```

"v is whole" asks for a number without any bit after the point, and nothing is forgiven here. The digits of `x` are found with natural numbers: `x` is a fraction with a power of two in it. `written` gives `3.5e+38`, `1e-05`, `0.0001` and `100000`. The second attempt is for a value such as 100000.5, whose first six digits would say 100000.

Outside the range of an `f64` the text is worked out with logarithms:

```pseudo | The short text of a Rounded number 0.m * 2^e beyond f64. All numbers are f64, and each line rounds once.
beyond(v):
    c <- 3fd34413509f79ff, log10 of 2
    d <- e * c
    t <- d, without its fraction
    p <- d - t
    x <- 0.m * 10^p
    if x < 1 - 0.0000005:
        x <- x * 10, t <- t - 1
    else if x >= 10:
        x <- x / 10, t <- t + 1
    return x with 6 digits, "e", and t
      with its sign, no zeros before it
```

`c` is given by its bits. It is the `f64` nearest to the logarithm, and not the quotient of the `f64` of two others, which is one step off. `x` may end as 0.57 and not as 5.7, if `e` is negative: `-0.570801e-1109` is a real message.

**Round the product by itself.** `d` is a number of its own, and the difference is taken from what is left after rounding. In the source it says `f64(f64(e) * c)`, for a product in a conversion is never joined with what follows. Without the conversion a back end for arm64 makes one instruction of the product and the difference, which rounds once, and one for amd64 makes two. With an `e` of 2,000,000,000 the product has nine digits before its point, and its rounding reaches the sixth digit of the text in about one number of a hundred. Then a compiler on a Mac and one on a PC have different messages for one program, and nobody would look for the reason here.

{{check consts-says}}
| Value | Short |
|---|---|
| `0x1p2000000000` | `2.12796e+602059991` |
| `0x1p767000000` | `4.7236e+230890006` |
| `0x1p-207000000` | `0.789871e-62313209` |
| `1e2000` | `1e+2000` |

Neither way is the more exact one: the first number begins with 2.1279548.

## How an operand is named

`CODE` is the operand as it is written, with its parentheses and without the spaces around it. `WHAT` says what it is:

| WHAT | The operand |
|---|---|
| `untyped int constant` | everything of an untyped type, even if it has no value, as `1 << n` |
| `constant of type u8` | typed, with a value |
| `variable of type int` | typed, without a value, and with a place in memory: a variable, a computed constant, an element, a field. Parentheses change nothing |
| `value of type u8` | every other one |

`X` and `Y` are types by the name they have in the program, so `Small` and not `u8`; `rune` is written `i32`, `byte` `u8` and `float` `f64`, by [[2.1]]. `T` is the basic type *under* a type. `mismatched types X and Y` has the types in the order of the source, unless a value does not fit: then the untyped one comes first.

## Every message

The list is complete for the expressions of these pages, and for a constant where a type is wanted. A name that nobody declared, or that is declared twice, is a matter of [[scopes => 2.6]]. In the samples `n` is an `int` variable, and "start" is the first byte of the operand or of the expression that has the operator or the conversion in it.

{{check consts-messages}}
| Sample | Message | Place |
|---|---|---|
| `!1` | `operator ! needs a bool, not X` | operator |
| `-"a"` | `operator OP needs a number, not X` | operator |
| `^1.5` | `operator OP needs an integer, not X` | operator |
| `1 && true` | `operator OP needs bool operands, not X and Y` | operator |
| `"a" - "b"` | `operator OP not defined on X` | operator |
| `1 == "a"` | `mismatched types X and Y` | operator |
| `u8(1) + "a"` | `mismatched types X and Y: cannot use Y constant as X value` | operator |
| `"a" + u8(1)` | `mismatched types X and Y: cannot use X constant as Y value` | operator |
| `u8(1) + 300` | `mismatched types X and Y: V overflows T` | operator |
| `u8(1) & -8` | `mismatched types X and Y: V overflows T (to clear bits, write &^ W)` | operator |
| `1 / 0` | `division by zero` | operator |
| `1.0 << 2` | `shift of X by Y: both must be integers` | operator |
| `1 << -1` | `cannot shift by CODE: a shift's count is not negative` | count |
| `1 << 200000` | `cannot shift a constant left by CODE: that is more bits than the compiler keeps` | count |
| `n << (1 << 64)` | `cannot shift by CODE: it overflows u64` | count |
| `u8(200) + 100` | `constant V overflows X` | start |
| `1e700000000` | `CODE is a larger number than the compiler keeps` | start |
| `1e600000000 * 1e600000000` | `CODE is a larger number than the compiler keeps` | start |
| `1e-3000000000` | `CODE is nearer to 0 than the compiler keeps` | start |
| `1.5 * (1 << n)` | `SHIFT can't have the type X: only whole numbers are shifted: write X(int(A) OP B)` | operand |
| `var x: f64 = 1 << n` | `SHIFT can't have the type X: only whole numbers are shifted: write X(int(A) OP B)` | start |
| `u8(300 << n)` | `cannot use CODE as X, the type it takes in this shift: V overflows T` | constant |
| `bool(1)` | `cannot convert X to Y` | start |
| `u8(300)` | `cannot convert V to X: overflows X` | start |
| `u8(2.5)` | `cannot convert V to X: truncated` | start |
| `len(1)` | `len takes a string, a list, an array or a map: CODE (WHAT) is not one` | argument |
| `max(true)` | `max takes numbers or strings: CODE (WHAT) is not one` | argument |
| `min(u8(1), i8(2))` | `mismatched types X and Y in call to min` | argument |
| `min(u8(1), 300)` | `cannot use CODE (V overflows T) as X value in argument to min` | argument |
| `min(u8(1), "a")` | `cannot use CODE (WHAT) as X value in argument to min` | argument |
| `var x: u8 = 300` | `cannot use CODE (V overflows T) as X value in declaration` | start |
| `var x: u8 = 2.5` | `cannot use CODE (WHAT) as X value in declaration` | start |
| `var x: int \| string = 1 << 70` | `cannot use CODE (V overflows T) as X value in declaration: the constant has type T there` | start |
| `var x: u8 \| string = 300` | `cannot use CODE as X value in declaration: none of its types can hold it` | start |
| `var x = 1 << 70` | `constant V overflows T: nothing gives CODE another type here` | start |

- In `X and Y in call to min` the `X` is the type of the first typed argument, and if there is none that of the first one. `min(1, "a")` has this message too.
- The hint with `&^` is given for `&` with a negative untyped constant beside a type of whole numbers. `W` is `^` of the constant: `h & ^7` is written `h &^ 7`.
- `SHIFT` is the shift without the parentheses around it, and `A` and `B` are its operands. The place is that of the operand with its parentheses.
- "argument to min" and "declaration" name [the place](taking.md#a-value-where-a-type-is-wanted). A package's `const` has three messages more, which are [with its procedure](declared.md#in-which-order).
