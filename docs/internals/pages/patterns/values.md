title: Constants in a pattern
tab: Constants in patterns
chapter: 2.15
place: 3
need: Required.
search: How the Gloss checker treats literals and constants in a pattern. Which value is compared with what, the type that is noted for the later stage, interfaces, unions and type parameters, nil, and constants that are computed when the program starts.

```patterns-steps | A literal against three types. The value stays 0. The type that is noted beside it is the one of the comparison.
match r { 0 => {}, _ => {}, }
match thing { 0 => {}, _ => {}, }
match num { 0 => {}, _ => {}, }
```

`Rect(w, 0)` takes the rectangles without a height. The later stage makes `h == 0.0` of it. So a constant in a pattern is one side of a comparison whose other side is not written, and the rules of [the comparison](../operands/operators.md#comparisons) could do. They do nearly. But the value is not an expression of the program, and there is no operator to complain about. The checker asks instead whether the constant fits the type of the value, as if it was assigned to it: "cannot use "a" (untyped string constant) as int value in pattern".

## Literals

```pseudo | valueIn(p) is the value of the token, with the sign before it, or none for one that the lexer or the parser has refused.
literalIn(p, t):
    if p.kind = Nil:
        x <- value(basic(UntypedNil))
        if t /= basic(Invalid):
            fit(x, t, p, "pattern")
        note(p, x)
        return none
    v <- valueIn(p)
    if v = none: return none
    x <- constant(basic(
        untypedOf(p.kind)), v)
    compared(p, x, t)
    noteConstant(p, x, t)

noteConstant(p, x, t):
    u <- x.type
    if under(t) is Interface:
        u <- default(u)
    else if t /= basic(Invalid)
            and not isUnion(t):
        u <- t
    note(p, x with type: u)
```

`fit` is [the procedure for a value that comes to a place](../operands/fitting.md). It notes a conversion too, where the constant becomes a value of an interface.

What is noted is the constant with the type in which it is compared: that of the value, or for an interface and a type parameter the constant's own default type. A union keeps the constant's untyped type, and the later stage [[finds the member => 2.9]] from it.

```pseudo | The constant x at p is compared with a value of the type t.
compared(p, x, t):
    if t = basic(Invalid)
            or x.type = basic(Invalid):
        return none
    if param(t):
        everyType(p, x, t)
    else if isUnion(t)
            and not within(p):
        aValue(p, t)
    else if under(t) is Interface:
        why <- assignable(
            default(x.type), t)
        if why /= ok:
            error(p, unfit(x, t, why), p,
                operand(x), t,
                "pattern", why)
        else:
            holds(x, t, p, "pattern")
    else:
        fit(x, t, p, "pattern")
```

- **An interface** can hold a value of the constant's default type, or never. `match thing { 1 => ... }` takes an `int` that is 1, and no `u8` that is 1. If the interface has methods that an `int` lacks, the arm can take nothing, and is refused.
- **A union** asks for its type first, so a value cannot be a whole arm. Inside another pattern it can: `Some(1)` against a `?(int | string)`.
- **A type parameter** may be any of its types, and [[the instance => 3.5]] for each compares with this constant. So it has to fit them all:

```pseudo | x is compared with a T.
everyType(p, x, t):
    ms <- members(unalias(t).constraint)
    why <- none
    if ms = []: why <- say("any type", t)
    for m in ms:
        if why = none:
            bs <- basicsOf(m)
            if assignable(x.type, m)
                    /= ok and not (
                    wholeFraction(x)
                    and kindIn(m,
                        integers())):
                why <- say(
                    "only one type", t,
                    local(m))
            else if x.const /= none
                    and bs /= [] and
                    fits(x.const, bs[0])
                    /= ok:
                why <- say(
                    "one type, why", t,
                    local(m),
                    fits(x.const, bs[0]))
    if why /= none:
        error(p, unfit(x, t, why), p,
            operand(x), t, "pattern",
            why)
```

{{check patterns-says}}
| In `ask` | What the checker says |
| --- | --- |
| `match n { "a" => {}, 1.5 => {}, 2.0 => {}, -1 => {}, _ => {} }` | `cannot use "a" (untyped string constant) as int value in pattern` `cannot use 1.5 (untyped float constant) as int value in pattern` |
| `match small { 300 => {}, -1 => {}, _ => {} }` | `cannot use 300 (300 overflows u8) as u8 value in pattern` `cannot use -1 (-1 overflows u8) as u8 value in pattern` |
| `match thing { 1 => {}, "a" => {}, _ => {} }` | accepted |
| `match fault { 1 => {}, _ => {} }` | `cannot use 1 (untyped int constant) as error value in pattern: int does not implement error: missing method error` |
| `match num { 1 => {}, 1.5 => {}, _ => {} }` | `cannot use 1.5 (untyped float constant) as N value in pattern: N may be int` |
| `match one { 1 => {}, _ => {} }` | `cannot use 1 (untyped int constant) as T value in pattern: T may be any type` |
| `match best { nil => {}, _ => {} }` | accepted |
| `match part { Some(1.5) => {}, _ => {} }` | `cannot use 1.5 (untyped float constant) as Light \| int value in pattern` |

## Constants with a name

`Limit`, `limits.Max` and `u8.Max` can all stand in a pattern. The first letter does not matter here, only what the name means at this place:

```pseudo | The constant that the pattern p names, as an operand, or as a Var if it is computed when the program starts. Then the check of it. The answer tells whether p is one.
constantOf(p, n):
    if p is BindPat or len(p.path) = 1:
        o <- constantNamed(n, p)
    else if len(p.path) = 2:
        o <- named(p.path[0], p)
        if o is TypeName
                and under(o.typ)
                is Basic:
            v <- limit(under(o.typ), n)
            if v = none: return none
            return constant(o.typ, v)
        if o is not PkgName: return none
        o <- exported(o.imported, n)
    else: return none
    if o is Const:
        return constant(o.typ, o.value)
    if o is Var and o.fixed: return o
    return none

namesConstant(p):
    return constantOf(p,
        p.path[len(p.path) - 1]) /= none

constantAt(p, n, t):
    x <- constantOf(p, n)
    if x = none: return false
    if p is VariantPat
            and len(p.path) = 2:
        o <- named(p.path[0], p)
        if o is PkgName and not exported(
                o.imported, n).pub:
            error(n, "not pub", n,
                o.imported)
    if x is Var:
        computed(p, n, x, t)
    else:
        compared(p, x, t)
        noteConstant(p, x, t)
    return true
```

```pseudo | The constant c is computed when the program starts. n is its name in the pattern p.
computed(p, n, c, t):
    if c.typ = basic(Invalid)
            or t = basic(Invalid):
        return none
    if not identical(c.typ, t)
            and assignable(c.typ, t)
                /= ok:
        error(p, "another type", n,
            local(c.typ), local(t))
    else if uncertain(c.typ):
        error(p, "has no ==", n,
            local(c.typ))
```

A [[computed constant => 2.9]], `const Home = home()`, has a value that the compiler does not know. The later stage writes a comparison with the variable that holds it. So its type has to have a `==`, for certain: `uncertain(t)` is true for a type without one, and for a type parameter that may stand for such a type. [[2.3]] has the rule.

{{check patterns-says}}
| In `ask` | What the checker says |
| --- | --- |
| `match small { Limit => {}, u8.Max => {}, _ => {} }` | accepted |
| `match n { u8.Max => {}, _ => {} }` | `cannot use u8.Max (constant of type u8) as int value in pattern` |
| `match small { Limit => {}, i8.Min => {}, _ => {} }` | `cannot use i8.Min (constant of type i8) as u8 value in pattern` |
| `match n { Home => {}, _ => {} }` | `Home has type Point, and the value matched has type int` |
| `match point { Home => {}, _ => {} }` | accepted |
| `match xs { Primes => {}, _ => {} }` | `Primes has type List<int>, which == does not compare: a pattern cannot test for it` |
| `match n { word => {}, }` | accepted |
| `match n { Word => {}, _ => {} }` | `Word can't match a value of type int: a pattern tests for a literal, a constant or an enum's variant` |

The last but one is no comparison with the parameter `word`. It declares a new `word`, which is an `int` and takes everything.

## Why a constant covers nothing

Two arms, `yes => ...` and `false => ...`, with `const yes = true`, take both values of a `bool`. The checker says that `true` is missing. For [the search](search.md) a constant's name is a question whose answer it does not know, and so is a literal of any type but `bool`. It could look the value up. But then a change of a constant in another package could make a match incomplete here, with an error at a place that nobody has touched.
