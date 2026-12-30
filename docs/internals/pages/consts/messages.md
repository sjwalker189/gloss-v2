title: Constants: messages and faults
tab: Messages about constants
chapter: 2.9
place: 5
need: Optional. A checker needs the places of its errors and a reason. The exact words matter only to whoever compares messages with the compiler's.
search: Every message of the Gloss checker about a wrong constant, with its place. It says how a value is written in a message, in full or with six digits, how an operand is named, why two machines can print a different last digit, and what the compiler of today does wrongly with constants.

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

```pseudo | The short text of a Rounded number 0.m * 2^e beyond f64. All numbers are f64, and each line rounds once but the third, which says how.
beyond(v):
    c <- 3fd34413509f79ff, log10 of 2
    t <- e * c, without its fraction
    p <- e * c - t, rounded once or twice
    x <- 0.m * 10^p
    if x < 1 - 0.0000005:
        x <- x * 10, t <- t - 1
    else if x >= 10:
        x <- x / 10, t <- t + 1
    return x with 6 digits, "e", and t
      with its sign, no zeros before it
```

`c` is given by its bits. It is the `f64` nearest to the logarithm, and not the quotient of the `f64` of two others, which is one step off. `x` may end as 0.57 and not as 5.7, if `e` is negative: `-0.570801e-1109` is a real message.

**The last digit depends on the machine.** The compiler's source has `d = e * c` and then `d - t`, and its own back end decides how that is done. For arm64 it makes one instruction of the product and the difference, which rounds once. For amd64 it makes two, and the product is rounded before the difference is taken. With an `e` of 2,000,000,000 the product has nine digits before its point, and its rounding reaches the sixth digit of the text in about one number of a hundred. So a compiler on a Mac and one on a PC can give a different message for one program:

{{check consts-machine}}
| Value | Rounded once | Rounded twice |
|---|---|---|
| `0x1p2000000000` | `2.12795e+602059991` | `2.12796e+602059991` |
| `0x1p767000000` | `4.72361e+230890006` | `4.7236e+230890006` |
| `0x1p-207000000` | `0.78987e-62313209` | `0.789871e-62313209` |
| `1e2000` | `1e+2000` | `1e+2000` |

Neither way is the more exact one: the first number begins with 2.1279548. That a compiler's output depends on its machine is a fault, though a harmless one. In your own, round the product on purpose: in Gloss `f64(e * c)` does that, for a product in a conversion is never joined with what follows.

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
- "argument to min" and "declaration" name [the place](taking.md#a-value-where-a-type-is-wanted). A package's `const` has three messages more, which are [with its procedure](declared.md#in-which-order).

## What the compiler does wrongly

These are faults of the compiler of today, and the check of this page fails when one is corrected. Do not copy them.

{{check consts-faults}}
| Expression | What should come of it | What the compiler does |
|---|---|---|
| `int(7.0) << 2` | `28` | `internal compiler error: invalid shift 7 << 2` |
| `^int(7.0)` | `-8` | `internal compiler error: invalid unary operation ^7` |
| `-u8(3.0)` | `constant -3 overflows u8` | `internal compiler error: -3 out of range for uint8` |
| `-(-u16(255.0))` | `constant -255 overflows u16` | gives `255` |
| `string(rune(65.0))` | `"A"` | `internal compiler error: InitConst unhandled OLITERAL string(unknown)` |
| `string(1 << 70)` | `"\uFFFD"` | `internal compiler error: InitConst unhandled OLITERAL string(unknown)` |
| `string(4294967361)` | `"\uFFFD"` | gives `A` |
| `1e600000000 * 1e600000000` | a message | `internal compiler error: unified: a constant of an unknown value not written yet` |
| `1e600000000 * 1e600000000 != 2` | a message | gives `false` |
| `f64(0x1p-2147483649)` | a number near 0 | `cannot convert 2.83831e-646456994 to f64: overflows f64` |
| `0x1p2147483646 + 0x1p-2147483640 == 0x1p2147483646` | `true` | gives `false` |
| `-9223372036854775808 / -1` | `9223372036854775808`, which no `int` holds | gives `-9223372036854775808` |
| `1.5 * (1 << n)` | a message | `invalid operation: 1 << n (shift of type float64)` |
| `u8(300 == 1 << n)` | `cannot convert untyped bool to u8` | `mismatched types untyped int and u8: 300 overflows u8` |
| `-min(1 / 0, 2)` | `division by zero` | `operator - needs a number, not invalid type` |
| `min(u8(1), 1 / 0) + 300` | `division by zero` | `mismatched types untyped int and u8: 300 overflows u8` |

Whoever compares messages has to know where each comes from:

- **Rows 1 to 5.** Where a Fraction becomes a value of a whole type, by a conversion or by `const A: u8 = 2.0`, the compiler leaves the Fraction as the value. The steps of these pages make it a Whole. `+`, `-`, `*`, `/` and comparisons with two operands are right all the same.
- **Rows 6 and 7.** The number of a character is taken from its lowest 32 bits, and one that no `i64` holds becomes no text at all. The same with a variable is right.
- **Rows 8 and 9.** A result that is Lost gives no message. `-x`, `+x`, `min`, `max` and a conversion to a type of numbers keep it. Another operator leaves its type without a value. A comparison with a Lost number is false, `!=` too. If a Lost value is left at the end, writing [[the unit => 3.5]] fails.
- **Row 10.** The exponent -2^31 is the least that a Rounded number has, and the rounding to an `f64` takes a number with it for infinity.
- **Row 11.** The sum of two numbers that are nearly 2^32 bits apart is a number of so many bits. The rounding counts them in 32 bits, finds few, and leaves all of them.
- **Row 12.** The quotient of the least `i64` by -1 is worked out in 64 bits. In a type with a size it is wrong in the same way.
- **Row 13.** It is refused, but late and in the words of the back end.
- **Row 14.** In `x op y` with a comparison only the left operand is without the hint. The right one gets the hint of the whole, unless the left one is typed. Among constants it takes a program that is wrong anyway to see it. With a `match` on the right a program that is right is refused: [[2.10]].
- **The last two rows** have the right message and then a second one. If an argument of `min` or `max` is invalid, the result takes the type of the first argument that is typed or invalid: here "invalid type", which the next operator does not know, and there `u8`.

Two more faults are only of wording. A literal that is too small, `1e-3000000000`, is called "a larger number", and the last digit of a number can depend on the machine, as [above](#how-a-value-is-written).
