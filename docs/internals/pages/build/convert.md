title: Conversions of numbers
tab: Converting numbers
chapter: 4.9
place: 3
need: Required.
search: How the Gloss compiler converts integers and floats in SSA. Which operation widens and which cuts off, how a float that does not fit becomes the nearest number, with the steps for arm64 and for amd64, and how a large unsigned number becomes a float.

{{build-ssa toI8 in running/buildmade.gl :: v8 :: v15 | `i8(x)` of a float on arm64: to 32 bits, no more than 127, no less than -128, then cut to 8 bits.}}

A conversion between numbers is `CONV` in the tree, and `convert` builds it. a is the type that v has, b the one it gets.

```pseudo
convert(v, a, b):
    if a.kind = BOOL:
        return new(CvtBoolToUint8, b, [v])
    if a.integer and b.integer:
        if a.size = b.size:
            return new(Copy, b, [v])
        op <- "Trunc"
        if b.size > a.size:
            op <- "ZeroExt"
            if a.signed: op <- "SignExt"
        return new(op + text(a.bits)
            + "to"
            + text(b.bits), b, [v])
    if a.float and b.integer:
        if machine = arm64:
            return fitArm(v, a, b)
        return fitAmd(v, a, b)
    if a.float:
        op <- "Round" + text(a.bits) + "F"
        if a.size /= b.size:
            op <- "Cvt" + text(a.bits)
                + "Fto" + text(b.bits)
                + "F"
        return new(op, b, [v])
    from <- text(a.bits)
    if a.bits < 32:
        v <- convert(v, a, int32)
        from <- "32"
    else if not a.signed:
        if a.bits = 32:
            v <- convert(v, a, int64)
            from <- "64"
        else if machine = arm64:
            from <- "64U"
        else: return halves(v, a, b)
    return new("Cvt" + from + "to"
        + text(b.bits) + "F", b, [v])
```

Between integers there is one operation for each pair of sizes. Wider means `SignExt` or `ZeroExt` by the sign of the **old** type, and shorter means `Trunc`. With the same size only the type changes.

Between floats of one size there is `Round64F` or `Round32F`. It does nothing by itself. It forbids the [[fused multiply and add => 4.16]], which would keep more digits than the program asks for.

Integers of 8 and 16 bits go over `int32`, and `uint32` over `int64`, where every value fits. A `uint64` is hard, because amd64 has only an instruction for signed numbers:

```pseudo | A number below 2^63 is converted as it is. A larger one is halved, converted and doubled. The lowest bit is kept by the `Or`, so that rounding sees it.
halves(x, a, b):
    c <- new(Leq64, bool, [zero(a), x])
    m <- mark()
    yes <- newBlock()
    no <- newBlock()
    end <- newBlock()
    branch(c, yes, no, 1)
    cvt <- "Cvt64to" + text(b.bits) + "F"
    startBlock(yes)
    vars[m] <- new(cvt, b, [x])
    goto(end)
    startBlock(no)
    one <- number(a, 1)
    y <- new(And64, a, [x, one])
    z <- new(Rsh64Ux64, a, [x, one])
    z <- new(Or64, a, [z, y])
    r <- new(cvt, b, [z])
    vars[m] <- new(opFor(ADD, b), b,
        [r, r])
    goto(end)
    startBlock(end)
    return variable(m, b)
```

Without the lowest bit, 2^63 + 1025 would lie exactly between two floats and round the wrong way.

## Floats that do not fit

In Gloss `u8(300.7)` is 255, `u8(-1.0)` is 0, and NaN becomes 0, [on every machine](../ref/conversions.md). The instructions do not agree on this, so the builder adds what a machine lacks.

arm64's instructions give the nearest number for 32 and 64 bits, and 0 for NaN. Only the short types need more:

```pseudo
fitArm(x, a, b):
    mid <- b
    wide <- text(b.bits)
    if b.bits < 32:
        mid <- uint32
        if b.signed: mid <- int32
        wide <- "32"
    if not b.signed: wide <- wide + "U"
    r <- new("Cvt" + text(a.bits) + "Fto"
        + wide, mid, [x])
    if b.bits >= 32: return r
    hi <- number(mid, top(b))
    if b.signed:
        lo <- number(mid, 0 - top(b) - 1)
        c <- new(Less32, bool, [hi, r])
        r <- pick(hi, r, c)
        c <- new(Less32, bool, [r, lo])
        r <- pick(lo, r, c)
    else:
        c <- new(Less32U, bool, [hi, r])
        r <- pick(hi, r, c)
    return convert(r, mid, b)

pick(x, y, c):
    return new(CondSelect, x.typ,
        [x, y, c])

top(t):
    if t.signed:
        return power(t.bits - 1) - 1
    return power(t.bits) - 1
```

amd64's instructions give the smallest number, 0x80000000 or the same with 64 bits, for everything that does not fit, NaN too. So the wrong answers are replaced afterwards:

```pseudo | `limit(a, k)` is 2^k as a float: its bits are 1023 + k, moved up by 52.
fitAmd(x, a, b):
    if b.bits = 64 and not b.signed:
        return fitWide(x, a, b)
    mid <- int32
    if b.bits = 64: mid <- b
    if b.bits = 32 and not b.signed:
        mid <- int64
    r <- new("Cvt" + text(a.bits) + "Fto"
        + text(mid.bits), mid, [x])
    if b.signed:
        hi <- number(mid, top(b))
        l <- limit(a, b.bits - 1)
        c <- new(opFor(LE, a), bool,
            [l, x])
        r <- pick(hi, r, c)
        if b.bits < 32:
            lo <- number(mid,
                0 - top(b) - 1)
            c <- new(Less32, bool,
                [r, lo])
            r <- pick(lo, r, c)
        z <- number(mid, 0)
        c <- new(opFor(NE, a), bool,
            [x, x])
        r <- pick(z, r, c)
    else:
        z <- number(mid, 0)
        c <- new(opFor(LT, mid), bool,
            [r, z])
        r <- pick(z, r, c)
        hi <- number(mid, top(b))
        l <- limit(a, b.bits)
        c <- new(opFor(LE, a), bool,
            [l, x])
        r <- pick(hi, r, c)
    return convert(r, mid, b)

limit(a, k):
    t <- float64
    if a.size = 4: t <- float32
    return float(t,
        (1023 + k) * 4503599627370496)
```

- **Signed.** Too small is right already for 32 and 64 bits. Too large is asked of the float, before NaN is.
- **Unsigned and up to 32 bits.** The conversion has bits to spare, so a negative number shows as one and becomes 0. NaN gives the smallest number, which is negative too.
- **`uint64`** has no spare bits. Below 2^63 the signed conversion does. From there on 2^63 is subtracted first and its bit put in later:

```pseudo
fitWide(x, a, b):
    m <- mark()
    cvt <- "Cvt" + text(a.bits) + "Fto64"
    half <- limit(a, 63)
    c <- new(opFor(LT, a), bool,
        [x, half])
    yes <- newBlock()
    no <- newBlock()
    end <- newBlock()
    branch(c, yes, no, 1)
    startBlock(yes)
    r <- new(cvt, b, [x])
    z <- number(b, 0)
    c <- new(Less64, bool, [r, z])
    vars[m] <- pick(z, r, c)
    goto(end)
    startBlock(no)
    y <- new(opFor(SUB, a), a, [x, half])
    y <- new(cvt, b, [y])
    r <- new(Or64, b,
        [y, number(b, power(63))])
    all <- number(b, 0 - 1)
    l <- limit(a, 64)
    c <- new(opFor(LE, a), bool, [l, x])
    r <- pick(all, r, c)
    c <- new(opFor(NE, a), bool, [x, x])
    vars[m] <- pick(z, r, c)
    goto(end)
    startBlock(end)
    return variable(m, b)
```

`CondSelect` takes its first argument if the third is true, without a jump.

## What can be left out

On amd64 you can call functions of the runtime for these and build none of this. On arm64 the instructions do nearly all. What you cannot do is ignore it: the language promises the result.

## Testing your own

For each pair of types take 0, -0.5, the limits of b and the floats next to them on both sides, 2^31, 2^32, 2^63, 2^64, both infinities and NaN. The results must be the same on both machines, and the same as what the compiler works out for constants in `const` expressions that fit.
