title: Division without dividing
tab: Magic numbers
chapter: 4.7
place: 3
need: Speed. Without it a division by a constant is the machine's slow instruction, and a product by a constant a multiplication.
search: How the Gloss compiler replaces division by a constant with a multiplication and shifts, tests divisibility with one comparison, and makes products by constants of shifts and sums. It gives the numbers and how to work them out for every width.

{{rulesch-trace tenth divmod in running/rulesch.gl | `n / 10` for a `u32`. Half the factor for 10 is 3435973837 minus 2 to the power of 31, and it fits.}}

A division takes a processor many times as long as a multiplication. If the divisor is a constant, the compiler can do the hard part itself: it works out `1/c` once, as a whole number with a shift, and the program multiplies. The numbers are called magic because `n / 10` turns into a product with 3435973837. There is nothing magic about them.

Rules do the replacing, in the passes `divisible` and `divmod`. [The reference](../ref/rules-parts.md#division-by-a-constant) has the rules and says which of the ways is taken when. Here are the numbers that they ask for. The rules come late, after [[the pass that follows branches => 4.24]] has made use of the divisions.

## Without a sign

Let x have n bits, and c be neither 0 nor a power of two, for which a shift is enough. The aim is a factor M and a shift with

```text
x / c = x * M >> (n + s)       for every x of n bits
```

1. `s` is the number of bits of c, as 4 for 10. So `2^s > c`.
2. `M` is `2^(n+s) / c`, rounded **up**.

Rounded down, the product would be a little too small, and wrong for x = c. Rounded up it is too large by less than x, which is below `2^n`. After the shift by `n + s` that is less than `2^n / 2^(n+s) = 1/2^s`, and this is less than `1/c`. The quotient `x/c` is at least `1/c` below the next whole number, so the error never reaches it.

M lies between `2^n` and `2^(n+1)`: it has n + 1 bits, one more than a register. `umagic` gives it without the highest:

```pseudo | umagic for a c of n bits: m has n bits, and the factor is 2^n + m.
s <- the number of bits of c
M <- (2^(n+s) + c - 1) / c
m <- M - 2^n
```

2^(n+s) can need 128 bits. In the worst case it takes a division of a long number by a short one, which is a loop of n + s steps: double what is left, take c away if it fits, and add a bit to the quotient. The compiler uses its library for large numbers.

{{check rulesch-gives}}
| Code | Value |
| --- | --- |
| `umagic32(i32(10)).s` | `4` |
| `umagic32(i32(10)).m` | `2576980378` |
| `umagic32(i32(7)).m` | `613566757` |
| `umagic8(i8(-56)).s` | `8` |
| `umagic8(i8(-56)).m` | `72` |
| `umagicOK8(i8(-128))` | `false` |

The number of an operation is kept with its sign, so `umagic8(-56)` is about 200. Take the lowest n bits first.

**Getting rid of the extra bit.** Five ways are used, and [the rules](../ref/rules-parts.md#division-by-a-constant) try them in their order:

- If the machine's registers have 2n + 1 bits or more, multiply by the whole factor.
- If m is even, so is the factor. Half of it, `2^(n-1) + m/2`, has n bits, and the shift is one less. This is `tenth`: 2147483648 + 1288490189 = 3435973837.
- If c is even, shift x by one first. What is left has n - 1 bits and is divided by c/2, for which `2^(n-1) + (m+1)/2` is enough.
- If x is known to be below `2^(n-1)`, treat it as a number with a sign.
- Else `x * (2^n + m)` is `x * 2^n + x * m`. Take the upper n bits of `x * m`, add x, and halve: the sum has n + 1 bits, and `Avg64u` works out half of it without losing the highest one. The shift that is left is s - 1.

## With a sign

For c < 0 a rule for division has made `-(x / -c)` of it already. For c > 0:

1. `s` is the number of bits of c, less 1.
2. `m` is `2^(n+s) / c`, rounded up. It has exactly n bits: `2^(n-1) <= m < 2^n`.

```text
x / c = (x * m >> (n + s)) + 1     if x < 0
x / c =  x * m >> (n + s)          if x >= 0
```

The error is judged against `2^(n-1)` here, the size of x, so a bit less is enough than without a sign. The shift rounds down. For a negative x the quotient has to be rounded up, toward 0, and the product is never a whole number there: rounded down it is one too small, always. `x >> (n-1)` is -1 for a negative x and 0 otherwise, and taking it away adds the 1.

m has its highest bit set. Taken as a number with a sign it is `m - 2^n`, and the machine's upper half of the product is too small by x. So a rule adds x, or uses `m/2` if m is even.

{{check rulesch-gives}}
| Code | Value |
| --- | --- |
| `smagic32(i32(10)).s` | `3` |
| `smagic32(i32(10)).m` | `3435973837` |
| `smagic8(i8(3)).s` | `1` |
| `smagic8(i8(3)).m` | `171` |

## The inverse of an odd number

In n bits arithmetic goes round at `2^n`. There every odd d has an **inverse**, a number y with `d * y = 1`. Division by d is then a product, if it comes out even: `x = q * d` gives `x * y = q`.

```pseudo | The inverse of an odd d, in 64 bits.
y <- d
five times:
    y <- y * (2 - y * d)
```

`d * d` is 1 in the lowest 3 bits for every odd d, so the first guess is right in 3 bits. If `y * d` is `1 + e`, the next one is `(1 + e) * (1 - e) = 1 - e * e`, and an e with k zeros at its end has a square with 2k. So the right bits double: 3, 6, 12, 24, 48, 96. For n below 64 take the lowest n bits.

A rule uses it directly: `x * d == c` for an odd d is `x == c * y`.

## Whether a constant divides

{{rulesch-trace whole divisible in running/rulesch.gl | `n % 12 == 0`. The pass `opt` has made `n == n/12*12` of it, and here the division goes: a product, a turn by 2 bits, and one comparison.}}

For an odd d and any x, `q = x * y` in n bits. If d divides x, q is the quotient, at most `(2^n - 1) / d`. Multiplying by y never gives one result for two different x. So all quotients from 0 up to that number are taken by the multiples, and any other x has a larger q. One comparison answers.

An even c is `d * 2^k`. Now x has to be a multiple of d and end in k zeros, and since y is odd, q ends in as many zeros as x. Turn q to the right by k bits: zeros at the end go away, and a one lands at the top and makes the number large. Again one comparison is enough.

```pseudo | Without a sign, for a c of n bits that is no power of two and not 0.
k <- the number of zeros that c ends in
d <- c >> k
y <- the inverse of d in n bits
most <- (2^n - 1) / c
c divides x if
        (x * y turned right by k) <= most,
        without a sign
```

With a sign the quotients lie on both sides of 0. A number is added that moves the smallest to 0, rounded so that it ends in k zeros itself:

```pseudo | With a sign, for c > 0 and no power of two. The comparison is without a sign.
k, d, y <- as before
a <- (2^(n-1) - 1) / d, with its lowest k
        bits made 0
most <- 2 * a >> k
c divides x if
        ((x * y + a) turned right by k)
                <= most
```

{{check rulesch-gives}}
| Code | Value |
| --- | --- |
| `udivisible32(i32(12)).k` | `2` |
| `udivisible32(i32(12)).m` | `2863311531` |
| `udivisible32(i32(12)).max` | `357913941` |
| `sdivisible32(i32(12)).m` | `2863311531` |
| `sdivisible32(i32(12)).a` | `715827880` |
| `sdivisible32(i32(12)).max` | `357913940` |
| `modularMultiplicativeInverse(u64(3))` | `12297829382473034411` |

If the quotient of the same division is needed elsewhere the division stays, for then it costs nothing more.

## Products by a constant

{{rulesch-trace tenfold lower in running/rulesch.gl | `n * 10` on arm64: `n + 4n`, and that shifted by one.}}

A multiplication takes three cycles or so, a sum or a shift one. A product by a small constant is often two of those. The compiler looks for such **recipes** once, when it starts, and keeps them in a map from the constant to the recipe.

It starts from the instructions that give `a*x + b*y` for fixed a and b, with a cost in tenths of a cycle. In this order:

{{check rulesch-combos}}
| Machine | Operation | a, b | Cost |
| --- | --- | --- | --: |
| arm64 | `ADD` | 1, 1 | 10 |
| arm64 | `NEG` | -1, 0 | 10 |
| arm64 | `SUB` | 1, -1 | 10 |
| arm64 | `SLLconst` by i, 1 to 63 | 2^i, 0 | 10; 9 for i = 1 |
| arm64 | `ADDshiftLL` by i, 1 to 63 | 1, 2^i | 20; 21 for i > 4 |
| arm64 | `NEGshiftLL` by i, 1 to 63 | -2^i, 0 | 20; 21 for i > 4 |
| arm64 | `SUBshiftLL` by i, 1 to 63 | 1, -2^i | 20; 21 for i > 4 |
| amd64 | `ADDQ` | 1, 1 | 10 |
| amd64 | `NEGQ` | -1, 0 | 11 |
| amd64 | `SUBQ` | 1, -1 | 11 |
| amd64 | `LEAQ2` | 1, 2 | 10 |
| amd64 | `LEAQ4` | 1, 4 | 10 |
| amd64 | `LEAQ8` | 1, 8 | 10 |
| amd64 | `SHLQconst` by i, 2 to 63 | 2^i, 0 | 11 |

A multiplication costs 35 on arm64 and 30 on amd64, and a recipe has to cost less. The numbers are not measured for every processor. That of arm64 is above three cycles because the constant needs an instruction too, and a tie should go against the multiplication.

```pseudo | All recipes. offer keeps the first of the cheapest for each constant.
for each instruction c:
    offer(c.a + c.b, c(x, x), its cost)
for form in A, B, C:
    for each instruction i:
        k <- i.a + i.b
        for each instruction o:
            cost <- i's cost + o's cost
            A: offer(k * (o.a + o.b),
                    o(i, i), cost)
            B: offer(o.a + o.b * k,
                    o(x, i), cost)
            C: offer(o.a * k + o.b,
                    o(i, x), cost)
forget the recipes for 0 and 1

offer(n, recipe, cost):
    if cost is below a multiplication's,
            and n has no recipe, or one
            that costs more:
        recipe of n <- this one
```

`o(x, i)` is the instruction o with x and with the result of `i(x, x)`. The arithmetic is that of `i64` and goes round, so that `2^63 * 2` is 0. Form A comes first because it needs one register less at a time.

{{check rulesch-counts}}
| What | How many |
| --- | --: |
| products by a constant that arm64 makes of one or two instructions | 5,984 |
| products by a constant that amd64 makes of one or two instructions | 680 |

On amd64 the type of the product decides about the operations. If it has 4 bytes, they are those of 32 bits: `ADDL` for `ADDQ`, `NEGL`, `SUBL`, `LEAL2` to `LEAL8` and `SHLLconst`. For a type of 1, 2 or 8 bytes they are those of the table, although a product of 1 or 2 bytes is a `MULL` as well. arm64 uses the operations of the table for all, and leaves something in the upper half of the register, which nobody may read. The first instruction of a recipe is made before the second, both in the block and with the position and the type of the product. Rules for constants such as `c+1` a power of two stand [among those of arm64](../ref/rules-arm64-arithmetic.md) too, further back: a recipe that is there is taken first.

## Testing your own

For 8 bits try every divisor with every number, 65,536 divisions for each of the five functions. This finds every mistake in the formulas, and a mistake in the widths shows with 16 bits. For 64 bits take divisors of all sizes and numbers around their multiples: `q*c` and `q*c - 1`. For the recipes work each of them out with a few numbers in wrapping arithmetic. The check of this site does these things with the definitions of this page, and [the comparison with the compiler](driver.md#testing-your-own) covers what the rules make of them.
