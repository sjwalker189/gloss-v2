title: Constants: exact values
tab: Values of constants
chapter: 2.9
place: 1
need: Required.
search: How the Gloss checker keeps the value of a constant while a program is compiled. It gives the forms that a value can have, whole numbers of any length, exact fractions and numbers with 512 bits, how literals become values, and the arithmetic, the bits, the shifts and the comparisons of values.

{{dump types :: 154 :: 165 | 3.14 | What the checker notes of the first arm of `area`. Of the two operands only `3.14` has a value before the program runs.}}

`3.14` cannot be stored. The machine's numbers with 64 bits are sums of powers of two, and 3.14 is no such sum. The nearest is 3.140000000000000124. A program that adds 0.1 and 0.2 in such numbers gets 0.30000000000000004.

The compiler need not calculate like that. It has time, and it can use as many digits as it likes. So in Gloss `0.1 + 0.2 == 0.3` is true, and `1 << 70 >> 60` is 1024 though no integer type holds `1 << 70`. An expression whose value the compiler works out in this way is a **constant**, and to work it out is [[constant folding]]. Only where the program stores the result is it rounded, once.

What comes in is an expression of [the tree](../tree/views.md). What goes out are its type and its value, or a message. This page has the values and what is done with them. [The next](numbers.md) has the arithmetic of long numbers below it. [The third](types.md) has the types, and the procedure that goes through an expression. [The fourth](taking.md) says which types can take which value, [the fifth](messages.md) how the messages are worded, and [the last](declared.md) how `const` and `val` name a constant.

## What is a constant

These expressions are constants, and no others are:

- a number, a character, `true`, `false`, and a string, unless it has a `${` in it;
- the name of a constant;
- `T.Min` and `T.Max` of an integer type `T`, and `T.Max` and `T.SmallestNonzero` of a floating-point type, where `T` is one of [the types with a size](taking.md#ranges) and none that a program declares;
- a constant in parentheses, and an operator with constant operands;
- `T(x)` of a constant `x`, where `T` is a type of numbers, strings or bools;
- `len(s)` of a constant string, and `len(a)` and `cap(a)` of an array or of a pointer to one, whatever is in it;
- `min` and `max`, if all arguments are constants that have [no type yet](types.md#types-without-a-size);
- `unsafe.sizeof`, `alignof` and `offsetof`, if the front end can work the layout out: [[2.11]].

{{check consts-gives}}
| Expression | Type | Value |
|---|---|---|
| `0.1 + 0.2 == 0.3` | untyped bool | `true` |
| `1 << 70 >> 60` | untyped int | `1024` |
| `len("é")` | int | `2` |
| `u8.Max` | u8 | `255` |
| `max(3, 7)` | untyped int | `7` |
| `max(u8(3), 7)` | u8 | none |
| `"abc"[0]` | u8 | none |

A value that is not constant is no mistake. The expression has a type and no value, and the program works it out.

## The forms of a value

A value is one of these. The last column has the compiler's own names, from `internal/go/constant`.

| Form | Fields | What it holds | In the source |
|---|---|---|---|
| Truth | `b` | `true` or `false` | `boolVal` |
| Text | `s` | bytes, of any length | `stringVal` |
| Whole | `neg`, `n` | a whole number: its sign, and its size as a [natural number](numbers.md#natural-numbers) of any length | `int64Val`, `intVal` |
| Fraction | `neg`, `n`, `d` | exactly `n / d` | `ratVal` |
| Rounded | `neg`, `m`, `e` | `0.m * 2^e`: a number with [512 bits](numbers.md#numbers-with-512-bits) | `floatVal` |
| Lost | | nothing: the number was too large to be kept, and [an error](#a-lost-number) follows | `unknownVal` |

The source has a second form for whole numbers that an `i64` holds. It saves memory and changes no result.

These hold for every value:

1. Zero has no sign: `neg` is false.
2. A Fraction is in lowest terms, and `d` is 1 or more. Zero is 0/1.
3. In a Rounded number the first bit of `m` is 1. Zero has no `m`, and its `e` is 0.
4. A Fraction with `d` = 1 stays a Fraction. `2.0` is the Fraction 2/1, and only [a question for a whole number](#whether-a-number-is-whole) makes a Whole of it.
5. No Rounded number becomes a Fraction or a Whole again by arithmetic. Its last bits may be wrong, and an exact form would hide that.

The form is not the type. `max(1.5, 2)` is an untyped float with the value Whole 2, and `f64(1)` an `f64` with the value Whole 1. The type says which operators there are and what may be stored, and the form only how the number is kept.

## From a literal to a value

The lexer has found [the token](../lexer-numbers.md) and reported a number that is written wrongly. Such a literal has no value and gets no second message. A character is the Whole number of [its code point](../lexer-strings.md#characters). A string is the Text of its bytes with the [escapes](../lexer-strings.md#escapes) replaced, and one between backquotes loses its carriage returns and has `${` for `\${`.

A token of the kind `Int` is a Whole. Take away each `_`, and [read the digits](numbers.md#digits) in the base that the prefix says.

A token of the kind `Float` is a Fraction if its exponent is small, and Rounded if it is not. A fraction is exact, but `1e-100000` as one would have a denominator of 332,193 bits, and every operation with it would be slow.

```pseudo | The value of a Float. bits(x) is how many binary digits x has, and round, multiply, divide and five are on the next page.
float(text):
    take away each _
    digits <- those of the mantissa,
              without the dot
    f <- how many stand after the dot
    x <- the exponent, or 0
    if x is no i64: return Lost
    m <- digits as a natural number
    if m = 0: return Fraction 0/1
    -- the number is m * 2^two * 5^fives
    if text starts with 0x:
        two <- x - 4 * f
        fives <- 0
    else:
        two <- x - f
        fives <- x - f
    e <- bits(m) + two
    if e < -2^31 or e > 2^31 - 1:
        return Lost
    r <- 0.m * 2^e, all bits of m kept
    if fives < 0:
        r <- divide(r, five(-fives))
    else if fives > 0:
        r <- multiply(r, five(fives))
    else:
        r <- round(r)
    if r is Lost: return Lost
    if r = 0: return Fraction 0/1
    if r.e <= -4096 or r.e >= 4096:
        return r
    return the Fraction
        m * 2^two * 5^fives,
        in lowest terms
```

`r` is worked out for every literal, but for most it only decides the form: the Fraction is made from `m` again, exactly. `five(n)` is 5^n [with 576 bits](numbers.md#powers-of-five).

A Lost literal is an error at the literal: `1e700000000 is a larger number than the compiler keeps`. The message says "larger" for `1e-3000000000` too, where it is wrong. `1e-700000000` is no error: `e` is in range, the division gives a number below 2^(-2^31), and that is 0.

{{check consts-gives}}
| Expression | Type | Value | Why |
|---|---|---|---|
| `0x1F` | untyped int | `31` | |
| `'a'` | untyped rune | `97` | |
| `3.14` | untyped float | `157/50` | 314/100 in lowest terms |
| `2.0` | untyped float | `2` | the Fraction 2/1, which is shown as 2 |
| `0x1p-3` | untyped float | `1/8` | |
| `0x1p4094 * 3 / 3 == 0x1p4094` | untyped bool | `true` | `e` is 4095: still a Fraction |
| `0x1p4095` | untyped float | `0x.8p+4096` | Rounded: 0.5 * 2^4096 |
| `1e-700000000` | untyped float | `0` | too small for a Rounded number |
| `0e99999999999` | untyped float | `0` | the exponent of 0 does not matter |
| `1e700000000` | refused | `larger number than the compiler keeps` | |
| `0e99999999999999999999` | refused | `larger number than the compiler keeps` | but it has to be an `i64` |

A Rounded value is shown as `0x.Mp+E`: `M` in hexadecimal after the point, and the power of two in decimal.

One limit of the source is left out above. If the literal has more than a million digits after its dot, or so many that `two` is below -10^7, the source keeps the Rounded number, though its `e` may be small.

## Arithmetic

Two numbers of different forms are first brought to the wider one: Whole, then Fraction, then Rounded. A Whole becomes `n / 1`, or is [rounded](numbers.md#rounding) to 512 bits. A Fraction becomes Rounded by one division, `divide(n, d)`, with all bits of `n` and `d`.

```pseudo | a op b for two numbers of one form, and for Text. whole says that the type is one of whole numbers. The signs are as usual: a difference is a sum with the second sign turned, and a product is negative if one of the two is. b is not 0 in a division.
calc(op, a, b, whole):
    if both are Text:
        return a.s followed by b.s
    widen the narrower one
    if both are Whole:
        + - *  : the exact result
        / whole: the quotient, cut off
                 towards 0
        /      : fraction(a.n, b.n)
        %      : the remainder, with
                 the sign of a
        & | ^ &^ : see below
    if both are Fractions:
        + : fraction(
              a.n * b.d + b.n * a.d,
              a.d * b.d)
        - : likewise
        * : fraction(a.n * b.n, a.d * b.d)
        / : fraction(a.n * b.d, a.d * b.n)
    if both are Rounded:
        + - * / : the exact result,
                  rounded to 512 bits

fraction(n, d):
    divide both by gcd(n, d)
    if bits(n) < 4096 and bits(d) < 4096:
        return the Fraction n/d
    return divide(n, d)     -- Rounded
```

`/` is the one operator that needs to know the type. `7 / 2` is 3, and `7 / 2.0` is 3.5. In the second the type is an untyped float, so the two Wholes 7 and 2 would give 7/2 even if both literals had no dot, as in `max(7, 1.0) / max(2, 1.0)`.

The test for 4096 bits is made after each operation, and only there. A literal may be longer: `1e-1233` is a Fraction, with a denominator of 4096 bits. `-1e-1233` is Rounded, since the minus is an operation, and `fraction` is called for it too. A plus sign is none.

{{check consts-gives}}
| Expression | Type | Value | Why |
|---|---|---|---|
| `7 / 2` | untyped int | `3` | |
| `-7 / 2` | untyped int | `-3` | cut off towards 0 |
| `-7 % 3` | untyped int | `-1` | the sign of the left one |
| `7 % -3` | untyped int | `1` | |
| `7 / 2.0` | untyped float | `7/2` | |
| `max(7, 1.0) / max(2, 1.0)` | untyped float | `7/2` | Wholes, in a type of fractions |
| `1 / 3.0 * 3` | untyped float | `1` | no rounding on the way |
| `1e2000 / 1e1999` | untyped float | `0x.ap+4` | 10, as a Rounded number |
| `1e2000 / 3 * 3 == 1e2000` | untyped bool | `true` | rounded twice, and right by luck |
| `1e1234 * 7 / 7 - 1e1234` | untyped float | `0` | |

### A Lost number

The exponent of a Rounded number has 32 bits. A result below that range is 0, and one above it is Lost. A Lost number is never an operand: the literal is an error, and so is the operator whose result is Lost, by [the procedure](types.md#the-procedure) of the third page. The compiler of today has the error for literals only, and goes on with a Lost result. What comes of that is among [its faults](messages.md#what-the-compiler-does-wrongly).

## The bits of whole numbers

`&`, `|`, `^`, `&^` and the shifts see a whole number as an endless row of bits, the lowest first. A number of 0 or more has zeros without end behind its last one. A negative number `-x` is the row of `x - 1` with every bit turned, as in the registers of a machine, so it has ones without end. Then `-1` is all ones, and no width has to be chosen.

```pseudo | The operators on bits of two Wholes. A stored row is a pair: neg, and a natural number t whose bits are turned if neg is true.
stored(x):
    if x.neg: return true, x.n - 1
    return false, x.n

bitwise(op, a, b):
    na, ta <- stored(a)
    nb, tb <- stored(b)
    neg <- na op nb
    for each digit i of 32 bits,
            up to the longer of ta, tb:
        x <- ta[i], turned if na
        y <- tb[i], turned if nb
        z <- x op y
        t[i] <- z, turned if neg
    if neg: return -(t + 1)
    return t

invert(a, type):          -- ^a and ~a
    if type has a size and no sign:
        return bitwise(&, -a - 1,
                       greatest of type)
    return -a - 1

shift(a, left, n):
    -- >> of a natural number drops bits
    if left: return a * 2^n
    if not a.neg: return a.n >> n
    return -(((a.n - 1) >> n) + 1)
```

A digit that `ta` or `tb` does not have counts as 0. For the two bools of `neg <- na op nb` the operators mean the same as for one bit: `x &^ y` is `x and not y`. The operator `^` before one operand and `~` are the same. In a type without a sign `^x` is the greatest number less `x`. The box says it with `&` for the sake of an `x` that is too large for its type, which there is after an error in a declaration.

A shift to the right rounds down, and a division rounds towards 0. So `-7 >> 1` is -4 and `-7 / 2` is -3.

{{check consts-gives}}
| Expression | Type | Value |
|---|---|---|
| `-5 & 3` | untyped int | `3` |
| `-5 \| 3` | untyped int | `-5` |
| `-5 ^ 3` | untyped int | `-8` |
| `-5 &^ 3` | untyped int | `-8` |
| `5 &^ -2` | untyped int | `1` |
| `^5` | untyped int | `-6` |
| `^u8(5)` | u8 | `250` |
| `^i8(5)` | i8 | `-6` |
| `-7 >> 1` | untyped int | `-4` |
| `-1 >> 1000` | untyped int | `-1` |

How far a constant may be shifted is [a question of the operator](types.md#shifts), and not of the value.

## Comparing

Numbers are widened as for arithmetic and compared exactly. Fractions are compared by `a.n * b.d` and `b.n * a.d`. Text is compared byte by byte, and if one is the beginning of the other the shorter one is less. Truths are equal or not.

The widening can lose something here. `1e2000 + 1` is the same Rounded number as `1e2000`.

## Whether a number is whole

`2.0` can be an `int`, and `2.5` cannot. So the value is asked for the Whole number that it is. For a Whole and for a Fraction the answer is exact: a Fraction is whole if `d` is 1.

A Rounded number may have been whole before its last bits were rounded away. `1e1300 * 7 / 7 / 1e1300` should be 1 and may come out as 1 with a wrong last bit. So the last 4 of the 512 bits are not trusted:

```pseudo | The Whole number that a Rounded r is, or none.
towhole(r):
    if r.e <= -4096 or r.e >= 4096:
        return none
    try three numbers in this order:
        r
        r cut off after 508 bits
        r with 508 bits, away from 0
          if there was anything behind
        if it is 0 or bits(m) <= e:
            -- no bit after the point
            return it as a Whole
    return none
```

`bits(m) <= e` says that all bits of `0.m` have moved to the left of the point, if `m` has no zeros at its end. A number of 2^4095 and more is never whole here. Otherwise `u8(1e400000000)` would make a number of 160 megabytes to find that it is too large.

{{check consts-gives}}
| Expression | Type | Value | Why |
|---|---|---|---|
| `int(3e1300 / 7 / 1e1299 * 7)` | int | `30` | the last bit was wrong |
| `int(1e-1300 * 1e1300)` | int | `1` | |
| `int(2.5)` | refused | `cannot convert 2.5 to int: truncated` | |

The 4 is a number that has worked. An error can grow beyond four bits in a long calculation, and then a number that should be whole is refused.

## Why not simply f64

A compiler that folds with the machine's own `f64` is simpler, and wrong in three ways. Its results depend on the order of the operations. `0.1 + 0.2 == 0.3` is false for it, and a table of constants written as `1.0 / 3` has a last bit that a reader does not expect. And `1 << 64 - 1` needs 64 bits without a sign while `-1` needs a sign, so one machine type is not enough even for whole numbers.

The limits, 512 bits and 4096, come from Go's compiler, whose package this is. They could be others.

**In a first version** leave Rounded out. Keep every number that is not whole as a Fraction, and refuse a literal whose exponent is beyond 4096 bits. None of the {{m constsarea.all}} constants in {{m constsarea.packages}} packages of the tree, the runtime and the mathematics of the library among them, is Rounded. Whole numbers above 64 bits cannot be left out: to work out `1 << 64 - 1` a number of 65 bits is needed on the way.
