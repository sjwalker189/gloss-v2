title: Constants: long numbers
tab: Long numbers
chapter: 2.9
place: 2
need: Required. Numbers with 512 bits can wait: see the page before.
search: The arithmetic under the constants of the Gloss compiler. Natural numbers of any length with addition, multiplication, long division and the greatest common divisor, numbers with 512 bits and their rounding, the nearest f64 and f32 of a fraction, and how a value is written in a message.

```bits 64 40091eb851eb851f | 3.14 as an `f64`. The 52 bits at the end are what is left of 157/50 after the first bit, rounded.
63 sign = 0
62-52 exponent = 10000000000 : 1024, which stands for 2^1
51-0 *rest = 1001000111101011100001010001111010111000010100011111 : 0.57 * 2^52, to the nearest
```

[The page before](values.md) asks for sums, products and quotients of numbers that no register holds, and for the machine's number that is nearest to a fraction. This page has these procedures. They know nothing of types or of expressions. If your language comes with whole numbers of any length, take those, and read on at [numbers with 512 bits](#numbers-with-512-bits).

## Natural numbers

A **natural number** is a list of digits to the base 2^32, the lowest first, with no 0 at its end. Zero is the empty list. Each digit is a `u32`, and the steps between are done in 64 bits. The compiler's own digits have 64 bits and need assembly for the products; the results are the same.

A sum goes from the lowest digit up and carries what is over 32 bits. A difference `a - b` borrows, and is only asked for if `a` is not less than `b`. To compare two numbers compare their lengths, and if these are equal the digits from the highest down. A shift moves whole digits and then the rest of the bits. `bits(a)` is the number of binary digits, and 0 for zero.

```pseudo | a * b. low is the lower half of 64 bits, high the upper one.
multiply(a, b):
    c <- len(a) + len(b) digits, all 0
    for i from 0 below len(a):
        carry <- 0
        for j from 0 below len(b):
            s <- a[i] * b[j] + c[i+j]
                 + carry
            c[i+j] <- low(s)
            carry <- high(s)
        c[i + len(b)] <- carry
    drop the zeros at the end of c
```

`s` never overflows: (2^32 - 1)^2 + 2 * (2^32 - 1) is 2^64 - 1.

## Division

Division is the hard one. It is done as on paper: guess a digit of the quotient, multiply, subtract, and take the next. On paper one guesses well from the first digits of both numbers. A program has to know how wrong the guess can be.

The guess is made from the first two digits of what is left and the first digit of the divisor. If the first bit of the divisor is 1, this guess is never too small and at most 2 too large. So both numbers are first shifted until that is so, which does not change the quotient. A look at one more digit of each finds nearly every guess that is too large. The last case shows after the subtraction, as a result below zero, and is put right by adding the divisor back once.

```pseudo | The quotient of a and b, cut off, and the remainder. b is not 0. All numbers on the way fit 64 bits, those marked signed with a sign.
divmod(a, b):
    if a < b: return 0, a
    if b has one digit:
        r <- 0
        for i from len(a) - 1 down to 0:
            x <- r * 2^32 + a[i]
            q[i] <- x / b[0]
            r <- x mod b[0]
        return q, r
    s <- the 0 bits that b[last]
         begins with
    v <- b << s
    u <- a << s, with zeros added
         until it has len(a) + 1 digits
    n <- len(v)
    for j from len(u) - n - 1 down to 0:
        x <- u[j+n] * 2^32 + u[j+n-1]
        g <- x / v[n-1]
        r <- x mod v[n-1]
        while g >= 2^32 or g * v[n-2] >
                r * 2^32 + u[j+n-2]:
            g <- g - 1
            r <- r + v[n-1]
            if r >= 2^32: break
        carry, borrow <- 0, 0
        for i from 0 below n:
            p <- g * v[i] + carry
            carry <- high(p)
            d <- u[j+i] - low(p) - borrow
                              -- signed
            borrow <- 1 if d < 0, else 0
            u[j+i] <- d + borrow * 2^32
        d <- u[j+n] - carry - borrow
        borrow <- 1 if d < 0, else 0
        u[j+n] <- d + borrow * 2^32
        if borrow = 1:
            g <- g - 1
            add v to u[j] ... u[j+n],
                and forget the last carry
        q[j] <- g
    return q, u >> s
```

The returned lists lose the zeros at their ends. The last correction is needed for about one digit in two thousand million when the numbers are random, so a test with random numbers never reaches it. This division does: `a` is 2^127 and `b` is 2^95 + 1, with the digits 1, 0 and 2^31. The first guess is 1, the look at one more digit finds nothing wrong with it, and only the subtraction shows that it should be 0.

The greatest common divisor is Euclid's: replace `a, b` by `b, a mod b` until `b` is 0, and `a` is the answer.

## Digits

To read digits to a base, start with 0 and for each digit multiply by the base and add it. To write a natural number in decimal, divide it by 10^9 again and again. Each remainder is nine digits, the last ones first, with zeros in front in every group but the first. For numbers of 4096 bits that is fast enough. The compiler splits longer ones in halves.

## Numbers with 512 bits

A number whose exponent is large is kept as `0.m * 2^e` with a sign. `m` is a natural number of at most 512 bits, read as the bits after a point: `0.m` is `m / 2^bits(m)`, at least 1/2 and below 1. `e` is an `i32`. Drop the zero bits at the end of `m`, and two equal numbers are equal in all fields.

An operation works out its exact result and then rounds it once.

### Rounding

```pseudo | 0.m * 2^e with at most p bits. more is true if the exact number is a little beyond that. how is nearest, cut or up. bit(m, i) is bit i of m, from the lowest, and 0 for an i below 0.
round(neg, m, e, more, p, how):
    if m = 0: return 0
    if e < -2^31: return 0
    if e > 2^31 - 1: return Lost
    over <- bits(m) - p
    if over > 0:
        half <- bit(m, over - 1) = 1
        rest <- more, or any bit of m
                below over - 1 is 1
        m <- m >> over
        if how is nearest:
            up <- half and
                  (rest or m is odd)
        if how is cut: up <- false
        if how is up:  up <- half or rest
        if up:
            m <- m + 1
            if bits(m) > p: e <- e + 1
            if e > 2^31 - 1: return Lost
    drop the zeros at the end of m
    return neg, m, e
```

Exactly in the middle between two numbers the even one is taken, the one whose last bit is 0. `rest` decides whether it is the middle at all, so a single bit that was cut off much earlier counts. When all bits of `m` are 1 the sum has a bit more: `m` becomes 2^p, which without its zeros is 1, and the number is twice as large as `0.m` says. That is why `e` goes up.

Everything on these pages rounds with `nearest`, but [the test for whole numbers](values.md#whether-a-number-is-whole). `round(r)` stands for `p` = 512 and `nearest`.

### The four operations

```pseudo | x + y, x * y and x / y. m and e without a letter are those of the result. The signs are as usual, and a - b is a + (-b).
add(x, y):
    if one is 0: return the other
    if x.e and y.e are more than
            514 apart:
        return the one with the greater e
    a <- x.e - bits(x.m)
    b <- y.e - bits(y.m)
    low <- the smaller of a and b
    m <- x.m * 2^(a - low), with its sign,
         + y.m * 2^(b - low), likewise
    e <- low + bits(m)
    return round(m, e)

multiply(x, y, p):
    if one is 0: return 0
    m <- x.m * y.m
    e <- (x.e - bits(x.m))
         + (y.e - bits(y.m)) + bits(m)
    return round(m, e) to p bits

divide(x, y):             -- y is not 0
    if x = 0: return 0
    s <- 514 + bits(y.m) - bits(x.m),
         or 0 if that is less
    m, r <- divmod(x.m * 2^s, y.m)
    e <- (x.e - bits(x.m)) - s
         - (y.e - bits(y.m)) + bits(m)
    return round(m, e, more: r is not 0)
```

`x.e - bits(x.m)` is the exponent of `x` if its `m` is read as a whole number. The sum needs both numbers in the same unit, so the one with the larger unit is shifted left. The second `if` of `add` saves that shift where it cannot matter: the smaller number is less than a quarter of the last bit of the other. The source has no such line. It gives the same result, and shifts by up to 2^32 bits: `1e600000000 + 1` takes a quarter of a gigabyte.

The quotient gets at least 513 bits by the choice of `s`, so the bit that rounding looks at is there, and the remainder says whether there is more.

To make a Rounded number of a Whole `n`, call `round(n, bits(n))`. Of a Fraction, call `divide` with `n` and `d` as they are. These two may have more than 512 bits, and are not rounded before.

### Powers of five

```pseudo | 5^n with 576 bits, for a literal. Here multiply rounds to the number of bits that is its last argument.
five(n):
    if n <= 27: return 5^n
    z <- 5^27
    n <- n - 27
    f <- 5
    while n > 0:
        if n is odd:
            z <- multiply(z, f, 576)
        f <- multiply(f, f, 640)
        n <- n / 2, cut off
    return z
```

If `f` is Lost on the way and is used, so is `z`. A literal that is divided by a Lost power is 0, and one that is multiplied by it is Lost.

The 64 bits more than 512 keep the errors of the steps away from the bits that remain. Another way to 576 good bits gives the same 512 but for about one literal in 2^50. The site's check cannot tell them apart, so it does not hold you to these steps, only to the result.

## The nearest number of the machine

An `f64` is `m * 2^e` with `m` below 2^53 and `e` at least -1074. An `f32` has 24 bits and at least -149. The value of a constant has to be brought to the nearest of these numbers, once, from its exact form.

```pseudo | The number m * 2^e nearest to n/d, which is not negative. For an f64 p is 53, least -1074 and above 1024. For an f32 they are 24, -149 and 128.
nearest(n, d, p, least, above):
    if n = 0: return 0
    k <- bits(n) - bits(d)
    e <- the larger of k - p and least
    repeat:
        m, r <- divmod(n * 2^max(0, -e),
                       d * 2^max(0, e))
        if bits(m) <= p: break
        e <- e + 1
    b <- d * 2^max(0, e)
    if 2r > b, or 2r = b and m is odd:
        m <- m + 1
    if bits(m) + e > above: too large
    return m, e
```

`n/d` is between 2^(k-1) and 2^(k+1). So the first quotient has `p` bits or one more, and the loop runs at most twice. Where `least` is the larger, `m` has fewer bits: these are the **subnormal** numbers, near 0, whose steps are all the same size. If `m` is 0 at the end the value was too small, and it is 0. That is no error.

"Too large" is decided after rounding. The greatest `f64` is (2^53 - 1) * 2^971. A value above it by less than half a step is still that number, and from half a step on the rounded `m` has 54 bits.

A Rounded number is `n/d` with `d` or `n` a power of two. If its `e` is above 1100 it is too large, and below -1200 it is 0. A **Whole** is made a Rounded number first, which matters for more than 512 bits: `(1 << 1024) - (1 << 970) - 1` is just below the half step, is rounded up to it, and counts as too large for an `f64`. As a Fraction it would not be.

{{check consts-near}}
| Value | As an `f64` | As an `f32` | Why |
|---|---|---|---|
| `3.14` | `40091eb851eb851f` | `4048f5c3` | |
| `1` | `3ff0000000000000` | `3f800000` | |
| `-0.0` | `0000000000000000` | `00000000` | no constant is a negative zero |
| `9007199254740993` | `4340000000000000` | `5a000000` | 2^53 + 1: in the middle, and 2^53 is even |
| `9007199254740995` | `4340000000000002` | `5a000000` | 2^53 + 3: in the middle, and goes up |
| `16777217` | `4170000010000000` | `4b800000` | 2^24 + 1 |
| `0x1p-1074` | `0000000000000001` | `00000000` | the smallest `f64` |
| `0x1p-1075` | `0000000000000000` | `00000000` | half of it: 0 is even |
| `0x1.8p-1075` | `0000000000000001` | `00000000` | |
| `1e-45` | `3696d601ad376ab9` | `00000001` | the smallest `f32` is about 1.4e-45 |
| `7e-46` | `368ff868bf4d956a` | `00000000` | |

For an `f32` the rounding is from the exact value too, and not from the `f64`. There is one place where [the compiler does it the other way](taking.md#ranges).

## A number in a message

The messages of the checker name values: `constant 300 overflows u8`. A Whole is written in full. Fractions and Rounded numbers are written with six digits, as C's `%.6g` does.

```pseudo | A Fraction or a Rounded number in a message. A Fraction is made Rounded first.
say(v):
    x <- nearest f64
    if v = 0: return "0"
    if x is too large, or 0:
        return as in the next box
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

The digits of `x` are found with natural numbers: `x` is a fraction with a power of two in it. `written` gives `3.5e+38`, `1e-05`, `0.0001` and `100000`. The second attempt is for a value such as 100000.5, whose first six digits would say 100000.

Outside the range of an `f64` the text is worked out with logarithms, in `f64`:

```pseudo | A Rounded number 0.m * 2^e beyond f64. Every step is one of f64.
x <- 0.m as an f64
d <- e * (ln 2 / ln 10)
t <- d without its fraction
x <- x * 10^(d - t)
if x < 1 - 0.0000005:
    x <- x * 10, t <- t - 1
else if x >= 10:
    x <- x / 10, t <- t + 1
return x with 6 digits, "e", and t with
       its sign and no zeros before it
```

The sixth digit may be wrong here for a large `t`. Only a message shows it. `x` may end as 0.57 and not as 5.7, if `d` is negative: `-0.570801e-1109` is a real message.

{{check consts-says}}
| Value | In a message |
|---|---|
| `2.5` | `2.5` |
| `1e30 / 1` | `1e+30` |
| `100000.5` | `100000.5` |
| `1000000.5` | `1.0000005e+06` |
| `1234567.5` | `1.23457e+06` |
| `0.00001` | `1e-05` |
| `1 / 3.0` | `0.333333` |
| `1e2000 / 3` | `3.33333e+1999` |

There is one exception. A number that [does not fit an integer type](taking.md#ranges) is written in full, and a Rounded one then as `0x.Mp+E`.
