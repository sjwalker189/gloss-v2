title: Operators
tab: Checking operators
chapter: 2.10
place: 2
need: Required.
search: How the Gloss checker finds the type of an expression with an operator: which operand is looked at first and what it hands to the other, how an untyped constant takes the type of its neighbour, comparisons with nil and unions, operators on type parameters, shifts, prefix operators and is, with all messages.

```operands-steps | Two operands are looked at from left to right, and what is known of the first is expected of the second. In the last expression the left side waits for the right one. The parts of the call belong to another chapter, and follow at the margin.
n + 1
1 + b
.Circle(1.0) == s
```

In `n + 1` the 1 is an `int`, and in `1 + b` a `u8`. The operator has one type for both sides, and a constant takes it over from the other. Two variables of different types do not agree, and `n + b` is refused: Gloss converts no number that is not a constant.

The arithmetic of constants is told in [[2.9]], with its own pseudocode for operands that are constants. This page has the procedures for all operands.

## Both sides

```pseudo | An expression x op y. coalesced, for ??, is on the next page.
binary(e, hint):
    if e.op = "|>":
        return elsewhere(e, hint, false)
    if e.op = "??": return coalesced(e)
    if e.op in ["&&", "||"]:
        return logic(e)
    if compares(e.op):
        if waits(e.lhs):
            y <- valued(e.rhs, none)
            x <- valued(e.lhs, y.type)
        else:
            x <- valued(e.lhs, none)
            y <- valued(e.rhs,
                beside(x, none))
    else:
        h <- ofOperands(hint)
        x <- valued(e.lhs, h)
        h <- beside(x, h)
        if e.op in ["<<", ">>"]:
            h <- none
        y <- valued(e.rhs, h)
    if x.mode = Invalid
            or y.mode = Invalid:
        return invalid()
    if e.op in ["<<", ">>"]:
        return shift(e, x, y, hint)
    if unfitShift(x, y.type, e.lhs)
            or unfitShift(y, x.type,
                e.rhs):
        return invalid()
    if compares(e.op):
        if bothShifts(e, x, y):
            return invalid()
        return comparison(e, x, y)
    return arithmetic(e, x, y)

beside(x, hint):
    if x.mode = Invalid
            or untyped(x.type):
        return hint
    return x.type

ofOperands(hint):
    if hint = none or param(hint)
            or under(hint)
                is not Interface or Union:
        return hint
    return none

compares(o):
    return o in ["==", "!=", "<", "<=",
        ">", ">="]

waits(e):
    return startsWith(code(e), ".")
        or code(e) = "None"
```

The first operand is looked at with the hint of the whole, and the second with the type of the first. If the first is an untyped constant, it says nothing, and the second gets the hint of the whole as well. So the hint of `val z: u8 = 1 << n` reaches the shift, and the type of `r` reaches a `.5` on its right. How far a shift goes is any whole number, and no hint is given for it: in `b << (1 << n)` the inner 1 is an `int`, though `b` is a `u8`. If `n` is 8 the count is 256, which no `u8` is.

Only a hint that is an interface or a union stays behind. No operator gives such a value, for it is made by a conversion of the result. In `val x: any = 1 + (if b { 1 } else { 2 })` the branches would be converted to `any` one by one, and `+` has nothing to do with an `any`.

Both sides are always looked at, also when the first is invalid. Two mistakes on the two sides give two messages.

## One type for two operands

```pseudo | The type that x and y have together, or Invalid after a message at the operator o.
together(x, y, o):
    bad <- basic(Invalid)
    if untyped(x.type)
            and untyped(y.type):
        if sortOf(x.type)
                /= sortOf(y.type):
            error(o, "mismatched",
                x.type, y.type)
            return bad
        return later(x.type, y.type)
    if untyped(x.type):
        return taken(x, y.type, o,
            x.type, y.type)
    if untyped(y.type):
        return taken(y, x.type, o,
            x.type, y.type)
    if identical(x.type, y.type):
        return x.type
    if not (under(x.type) is Union
            and under(y.type) is Union):
        if assignable(y.type, x.type)
                = ok:
            return x.type
        if assignable(x.type, y.type)
                = ok:
            return y.type
    error(o, "mismatched", x.type,
        y.type)
    return bad
```

```pseudo | The type t, if the untyped operand c can stand beside a value of it. left and right are for the message.
taken(c, t, o, left, right):
    if not (wholeFraction(c)
            and mayBeWhole(t)):
        why <- assignable(c.type, t)
        if why /= ok:
            error(o, "mismatch, why",
                left, right, why)
            return basic(Invalid)
    if fitsBeside(c, t, o): return t
    return basic(Invalid)
```

`assignable` answers `ok` or a reason: [[2.3]]. It says no to every untyped fraction beside an `int`, and `wholeFraction` lets `n + 2.0` pass all the same, and `num + 2.0` for a type parameter that may be a whole number. `identical` is true for one type only. `later` is the later one of int, rune and float, for two untyped numbers.

Of two different types one may take the other as its value. That is for comparisons: `thing == n` asks whether there is an `int` 3 in the `any`, and `either == n` the same of a union. The result is the wider type, and arithmetic refuses it a moment later. Two unions are kept apart, though one may hold all types of the other. Nothing in the language compares what each of them holds.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = n + b;` | `mismatched types int and u8` |
| `_ = r * d;` | `mismatched types f64 and Meters` |
| `_ = d * 2;` | accepted |
| `_ = n + 1.5;` | `mismatched types int and untyped float: cannot use untyped float constant as int value` |
| `_ = n + 2.0;` | accepted |
| `_ = num == 2.0;` | accepted |
| `_ = num == 2.5;` | `mismatched types N and untyped float: cannot use untyped float constant as N value` |
| `_ = b + 300;` | `mismatched types untyped int and u8: 300 overflows u8` |
| `_ = b & ^7;` | `mismatched types untyped int and u8: -8 overflows u8 (to clear bits, write &^ 7)` |
| `_ = true == 'a';` | `mismatched types untyped bool and untyped rune` |
| `_ = either == 1;` | accepted |
| `_ = either + 1;` | `operator + not defined on int \| string` |

The value of a constant is compared with the type too, and before anything is computed:

```pseudo | Whether the constant c is a value of the type t, or of every type that a type parameter t may be. member is the place in a union, or none.
fitsBeside(c, t, o):
    if c.const = none: return true
    ms <- [t]
    if param(t):
        ms <- members(
            unalias(t).constraint)
    for m in ms:
        b <- basicOf(m)
        if under(m) is Union:
            i <- member(under(m), c.type,
                c.const)
            own <- basicOf(
                default(c.type))
            if i /= none:
                b <- basicOf(
                    under(m).members[i])
            else if fits(c.const, own)
                    = ok:
                error(o,
                    "mismatch, no type",
                    c.type, t, c.const)
                return false
        b <- b
            ?? basicOf(default(c.type))
        why <- fits(c.const, b)
        if why /= ok:
            if o = "&" and kindIn(t,
                    integers())
                    and negative(c.const):
                error(o, "clears bits",
                    c.type, t, why,
                    inverted(c.const))
            else:
                error(o, "mismatch, why",
                    c.type, t, why)
            return false
    return true
```

`fits` says whether a number is in the range of a basic type, and `member` which type of a union a constant becomes. Both belong to [[2.9]]. Beside a type that is neither basic nor a union, an `any` for example, the constant has to fit its own default type. `inverted` is `^` of a number, for the hint in the message.

An operand can be untyped without a constant: `1 << n`, or a comparison. Then nothing is known that could be too large.

## Operators on type parameters

What `+` does with a `num` of the type `N` is not known, for `N` may be `int` or `f64`. It has to be right for both. So the question "is this a number" goes to each type that the parameter may be:

```pseudo | Whether t is a basic type of one of these kinds, by the type under it, or a type parameter whose types all are. A list of no types is no yes.
kindIn(t, kinds):
    u <- under(t)
    if u is Basic: return u.kind in kinds
    if not param(t): return false
    ms <- members(unalias(t).constraint)
    return len(ms) > 0
        and all(not param(m)
            and kindIn(m, kinds)
            for m in ms)
```

```pseudo | The sets of kinds.
integers():
    return [Int, I8, I16, I32, I64,
        Uint, U8, U16, U32, U64, Uintptr,
        UntypedInt, UntypedRune]

numbers():
    return integers() + [F32, F64,
        UntypedFloat, Complex64,
        Complex128]

texts():
    return [String, UntypedString]

truths():
    return [Bool, UntypedBool]
```

`members` are [[the types that a constraint lists => 2.5]]. A constraint without a list, such as `any`, allows everything, so nothing is defined on it.

Where one basic type is needed as an example, for a range or a machine type, there is `basicOf`:

```pseudo | The basic type under t. For a type parameter those of its list. basicOf gives the first of them.
basicsOf(t):
    u <- under(t)
    if u is Basic: return [u]
    if not param(t): return []
    ms <- members(unalias(t).constraint)
    return [under(m) for m in ms
        if under(m) is Basic]

basicOf(t):
    bs <- basicsOf(t)
    if bs = []: return none
    return bs[0]
```

The first is only right for a question that has the same answer for all. A checker that knows `basicOf` alone accepts `^x` for a `T ~int | ~f64`, and depends on the order in which the types are written.

```pseudo | Three small helpers. rank orders the untyped numbers.
sortOf(t):
    if t.kind in numbers(): return Number
    if t.kind in texts(): return Text
    if t.kind in truths(): return Truth
    return Nothing

later(a, b):
    if rank(b) > rank(a): return b
    return a

rank(t):
    if t.kind = UntypedInt: return 1
    if t.kind = UntypedRune: return 2
    if t.kind = UntypedFloat: return 3
    return 0

wholeFraction(x):
    return x.const /= none
        and x.type = basic(UntypedFloat)
        and whole(x.const)

mayBeWhole(t):
    return kindIn(t, numbers())
        and any(b.kind in integers()
            for b in basicsOf(t))
```

## Arithmetic

```pseudo | The operators + - * / % & | ^ &^. calc works out a value; its last argument says that whole numbers are divided. The result of a wrong constant keeps its type.
arithmetic(e, x, y):
    t <- together(x, y, e.op)
    if t = basic(Invalid):
        return invalid()
    ks <- numbers()
    if e.op = "+": ks <- ks + texts()
    if e.op in ["%", "&", "|", "^",
            "&^"]:
        ks <- integers()
    if not kindIn(t, ks):
        return error(e.op, "not defined",
            e.op, t)
    if x.const = none or y.const = none:
        return value(t)
    if not usable(x.const, t)
            or not usable(y.const, t):
        return value(t)
    if e.op in ["/", "%"]
            and zero(y.const):
        return error(e.op,
            "division by zero")
    v <- calc(e.op, x.const, y.const,
        kindIn(t, integers()))
    return result(t, v, e)

usable(v, t):
    if kindIn(t, texts()):
        return formOf(v) = Text
    return formOf(v) in [Whole, Fraction]

result(t, v, at):
    b <- basicOf(t)
    if b /= none and not untyped(b)
            and (formOf(v) = Whole
                or formOf(v) = Fraction
                and b.kind in [F32, F64])
            and fits(v, b) /= ok:
        error(at, "result overflows", v,
            t)
        return value(t)
    return constant(t, v)
```

`+` is for numbers and texts, `%` and the four operators on bits for whole numbers, the others for numbers. There is no `+` for lists.

`formOf` is the form that a constant's value has: `Whole`, `Fraction`, `Text`, `Truth`. `usable` guards against a constant of a wrong declaration, `const A: string = 3`, which has been reported there.

Only a division by a constant zero of a constant is an error of the checker. `n / 0` compiles, and stops the program. With `/=` the checker refuses it, which is [[a rule of assignments => 2.13]].

## Comparisons

A comparison gives a truth value, which says nothing of what is compared. So the hint of the whole goes to neither side: the left one gets none, and the right one the type of the left, or none if that is untyped. If the left one is an untyped constant, it is easy to hand down the hint of the whole after all. In `if 2 == match n { ... }` the arms of the match would then be expected to be of type `bool`, and a program that is right would be refused, though it would be accepted when turned round.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `if 2 == match n { 1 => 1, _ => 2 } {}` | accepted |
| `if match n { 1 => 1, _ => 2 } == 2 {}` | accepted |

If the left side is a variant that begins with a dot, or `None`, it waits for the type of the right side. The compiler tells this by the text: the first byte is a `.`, or the whole text is `None`. `(None) == near` does not wait and is refused.

```pseudo | A comparison of two operands that are both valid.
comparison(e, x, y):
    n <- basic(UntypedNil)
    if x.type = n or y.type = n:
        for t in [x.type, y.type]:
            if under(t) is Pointer
                    and not legacy:
                error(e.op, "nil pointer",
                    t)
                return value(
                    basic(UntypedBool))
        if x.type = y.type:
            return error(e.op,
                "nil and nil", e.op)
    t <- together(x, y, e.op)
    if t = basic(Invalid):
        return invalid()
    if e.op in ["==", "!="]:
        if x.type /= n and y.type /= n
                and not untyped(t):
            p <- withoutEq(t)
            if p /= none:
                return noEq(e, t, p)
    else if not kindIn(t, integers()
            + [F32, F64, UntypedFloat]
            + texts()):
        return error(e.op, "not defined",
            e.op, t)
    if x.const = none or y.const = none:
        return value(basic(UntypedBool))
    return constant(basic(UntypedBool),
        calc(e.op, x.const, y.const,
            false))

noEq(e, t, p):
    if not param(p):
        return error(e.op, "not defined",
            e.op, t)
    may <- "a type without =="
    if members(unalias(p).constraint)
            = []:
        may <- "any type"
    if param(t):
        return error(e.op, "T without ==",
            e.op, t, may, p)
    return error(e.op, "part without ==",
        e.op, t, p, may)
```

`nil` is no pointer in Gloss, so `q == nil` has a message of its own. The checker goes on with a truth value there, for that is what the author meant. In the packages where `legacy` holds, [the older ones](../ref/path-rules.md), pointers may be `nil`.

`withoutEq` gives [[the first part of a type that has no `==` => 2.3]]: a list, a map or a function somewhere in it. If this part is a type parameter, the message says how to constrain it. The order `<` is for numbers and texts, but not for complex ones, which only the base layer has. `T == T` needs `comparable`, and `<` a list of types.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = xs == xs;` | `operator == not defined on List<int>` |
| `_ = one == one;` | `operator == not defined on T, which may be any type: constrain it, T comparable` |
| `_ = (one, 1) == (one, 1);` | `operator == not defined on (T, int), as T may be any type: constrain it, T comparable` |
| `_ = near == nil;` | accepted |
| `_ = q == nil;` | `nil is not a pointer: a pointer that may be absent is Option<*Pen>` |
| `_ = nil == nil;` | `operator == not defined on nil: neither side says what type it is of` |
| `_ = None == near;` | accepted |
| `_ = p == (1.0, 2.0);` | accepted |
| `_ = true < false;` | `operator < not defined on untyped bool` |
| `_ = num < num;` | accepted |

In the row with the tuple the type of `p` is expected of it, and [a tuple where a struct is expected](literals.md#tuples) makes one.

## && and ||

```pseudo | Both operators on truth values.
logic(e):
    b <- basic(Bool)
    x <- valued(e.lhs, b)
    y <- valued(e.rhs, b)
    if x.mode = Invalid
            or y.mode = Invalid:
        return invalid()
    if not kindIn(x.type, truths())
            or not kindIn(y.type,
                truths()):
        return error(e.op, "needs bools",
            e.op, x.type, y.type)
    if x.const /= none
            and y.const /= none:
        return constant(
            basic(UntypedBool),
            calc(e.op, x.const, y.const,
                false))
    return value(x.type)
```

The two sides need not have one type. With `type Flag bool`, `flag && true` is a `Flag` and `true && flag` an untyped truth value: the type of the left side counts. Before the right side is looked at, the checker notes what the left one has shown. After `near != None &&` the name `near` is a `*Pen`, and after `either is int &&` the name `either` is an `int`. [[2.16]] has the rules for both.

## Shifts

```pseudo | x << y and x >> y. count(v) is the whole number v if it is not above 2^64 - 1, and none otherwise.
shift(e, x, y, hint):
    if not kindIn(x.type, integers())
            or not kindIn(y.type,
                integers()):
        return error(e.op, "shift",
            x.type, y.type)
    if y.const /= none:
        if negative(y.const):
            return error(e.rhs,
                "negative shift", e.rhs)
        if x.const /= none:
            if e.op = "<<"
                    and not zero(x.const)
                    and (count(y.const)
                        ?? 131072)
                        >= 131072:
                return error(e.rhs,
                    "too long a shift",
                    e.rhs)
            return result(x.type,
                calc(e.op, x.const,
                    y.const, true), e)
        if count(y.const) = none:
            return error(e.rhs,
                "shift beyond u64", e.rhs)
    if unfitShift(y, basic(Int), e.rhs):
        return invalid()
    if not untyped(x.type):
        return value(x.type)
    if hint /= none
            and kindIn(hint, integers()):
        unfitPart(e.lhs, hint)
        return value(hint)
    return value(basic(UntypedInt))
```

The two operands do not have to agree, so `b << n` is a `u8`. 131072 is 2 to the power of 17.

If the 1 in `1 << n` is untyped and `n` no constant, the shift is done by the program, in the type that is expected of the whole. This is the reason why the left operand gets the hint. If none is expected the result stays untyped, and becomes an `int` where it is used.

{{check operands-gives}}
| Expression | Expected | Mode | Type | Value |
| --- | --- | --- | --- | --- |
| `1 << 7` | `u8` | `Constant` | `untyped int` | `128` |
| `1 << n` | `u8` | `Value` | `u8` | |
| `1 << n` | nothing | `Value` | `untyped int` | |
| `b << n` | nothing | `Value` | `u8` | |

Such a shift cannot become a fraction. The 1 in `1.5 * (1 << n)` would have to be an `f64`, and no machine shifts the bits of one. So wherever an untyped operand gets its type from outside, beside another operand or in [a place of a type](fitting.md), this is asked:

```pseudo | Whether x, which stands at the node at, is a whole number of the running program that would have to become a t and cannot: t is for fractions, or too small for a constant in x.
unfitShift(x, t, at):
    if x.mode /= Value
            or x.const /= none
            or x.type
                /= basic(UntypedInt):
        return false
    u <- under(t)
    union <- u is Union and not param(t)
    if union:
        t <- intoMember(u, at)
        if t = none: return false
        u <- under(t)
    if u is not Basic
            or u.kind not in [F32, F64,
                UntypedFloat]:
        if untyped(t): return false
        if not kindIn(t, numbers()):
            t <- basic(Int)
        if unfitPart(at, t): return true
        if union and not identical(t,
                basic(Int)):
            note(at, value(t))
        return false
    e <- inside(at)
    write <- ""
    if e is BinaryExpr:
        write <- say("write the shift",
            default(t), inside(e.lhs),
            e.op, e.rhs)
    error(at, "shifted fraction", e,
        default(t), write)
    return true

inside(e):
    if e is ParenExpr:
        return inside(e.inner)
    return e
```

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `val z: f64 = 1 << n; _ = z;` | `1 << n can't have the type f64: only whole numbers are shifted: write f64(int(1) << n)` |
| `_ = 1.5 * (1 << n);` | `1 << n can't have the type f64: only whole numbers are shifted: write f64(int(1) << n)` |
| `_ = f64(int(1) << n) * 1.5;` | accepted |
| `val z: u8 = 300 << n; _ = z;` | `cannot use 300 as u8, the type it takes in this shift: 300 overflows u8` |
| `_ = b + (-1 << n);` | `cannot use -1 as u8, the type it takes in this shift: -1 overflows u8` |
| `_ = b == 2 * (-1 << n);` | `cannot use -1 as u8, the type it takes in this shift: -1 overflows u8` |
| `_ = b << (300 << n);` | accepted |
| `_ = (1 << 63) << n;` | `cannot use (1 << 63) as int, the type it takes in this shift: 9223372036854775808 overflows int` |

A shift takes `int` where the place says nothing of numbers, as an `any` does, and `untyped(t)` is a place beside another shift, where nothing is known yet. The constants that a shift is made of take its type, and each of them has to be a value of it:

```pseudo | Gives an error for the first constant in e that takes the type t with the whole of e, and is no value of it. In 2 * (1 << n) these are the 2 and the 1, but nothing in n.
unfitPart(e, t):
    p <- first(c for c in partsOf(e)
        if not isA(c, t))
    if p = none: return false
    x <- valued(p, none)
    why <- first(fits(x.const, b)
        for b in basicsOf(t)
        if fits(x.const, b) /= ok)
    error(p, "unfit in a shift", p, t,
        why)
    return true

partsOf(e):
    if valued(e, none).const /= none:
        return [e]
    if e is ParenExpr:
        return partsOf(e.inner)
    if e is PrefixExpr:
        return partsOf(e.operand)
    if e.op in ["<<", ">>"]:
        return partsOf(e.lhs)
    return partsOf(e.lhs)
        + partsOf(e.rhs)

isA(c, t):
    x <- valued(c, none)
    return all(fits(x.const, b) = ok
        for b in basicsOf(t))

intoMember(u, e):
    ms <- [basic(Int) for m in u.members
        if identical(m, basic(Int))]
        + [m for m in u.members
            if kindIn(m, integers())]
    return first(m for m in ms
        if all(isA(c, m)
            for c in partsOf(e)))
        ?? first(m for m in ms)
        ?? first(m for m in u.members
            if kindIn(m, numbers()))

bothShifts(e, x, y):
    i <- basic(UntypedInt)
    return x.type = i and y.type = i
        and (x.const = none
            or y.const = none)
        and (unfitPart(e.lhs, basic(Int))
            or unfitPart(e.rhs,
                basic(Int)))
```

The compiler does not look at the operands again, as `valued` does here: it has [[kept the type and the value => 2.18]] of each. In a union the shift is of the member that a constant there would be of, `int` or else the first that can hold all of its constants. `bothShifts` is for a comparison like `1 << n == 1 << m`, where neither side gives the other a type. `note` keeps the type of the member in the record, for the later stage has no other way to know it.

## Before an operand

```pseudo | An operator in front of its operand. turned works out -v, +v, ^v and !v: for a type without a sign ^v has the bits of its size.
prefix(e, hint):
    if e.op = "&":
        return address(e, hint)
    if e.op = "*": return pointed(e)
    if e.op = "<-": return received(e)
    if e.op in ["clone", "echo"]:
        x <- valued(e.operand, hint)
        return value(settled(x,
            e.operand))
    if e.op = "!":
        x <- valued(e.operand,
            basic(Bool))
        ks <- truths()
        need <- "needs a bool"
    else:
        x <- valued(e.operand,
            ofOperands(hint))
        ks <- numbers()
        need <- "needs a number"
    if x.mode = Invalid: return x
    if not kindIn(x.type, ks):
        return error(e.op, need, e.op,
            x.type)
    if e.op in ["^", "~"] and not
            kindIn(x.type, integers()):
        return error(e.op,
            "needs an integer", e.op,
            x.type)
    if x.const = none:
        return value(x.type)
    return result(x.type, turned(e.op,
        x.const, x.type), e)
```

`&` is [the way to a pointer](changing.md#taking-an-address), and has more rules than the others together. `^` and `~` both turn all bits round. `clone xs` is a deep copy, and `echo n` prints `n` on the way. Both give a value of the operand's type, and never a constant.

```pseudo | The star, which also makes the name of a pointer type in (*Pen).take, and the arrow of a channel.
pointed(e):
    x <- expr(e.operand, none)
    if x.mode = Invalid: return x
    if x.mode = TypeExpr:
        return typeOperand(
            Pointer(elem: x.type))
    u <- under(x.type)
    if u is Pointer:
        return variable(u.elem, false)
    if noOperand(x, e.operand)
            or x.type = basic(Invalid):
        return invalid()
    v <- inOption(x.type)
    if v /= none and isOption(x.type)
            and under(v) is Pointer
            and path(e.operand) /= none:
        return error(e.op,
            "not yet a pointer", x.type,
            path(e.operand))
    return error(e.op, "not a pointer",
        x.type)

received(e):
    if not legacy and not tasks:
        error(e.op, "arrow of a channel")
    x <- valued(e.operand, none)
    if x.mode = Invalid: return x
    u <- coreOf(x.type)
    if u is Chan: return value(u.elem)
    return error(e.op, "not a channel",
        x.type)
```

What a pointer points to can always be changed, so `*q` is a `Variable` that is not `readonly`, whatever `q` is.

Programs receive with a method of `std.sync`. The arrow is for the runtime and `std.sync`, where `tasks` holds, and for older packages; both may be left out with it.

## is

```pseudo | Which type a union holds. The result has the type bool, and not the untyped one.
isTest(e):
    x <- valued(e.value, none)
    u <- none
    if x.mode /= Invalid
            and x.type /= basic(Invalid):
        u <- under(x.type)
        if u is not Union:
            error(e, "is without a union",
                e.value, x.type)
            u <- none
    if code(e.typ) = "nil":
        if u /= none and not u.hasNil:
            error(e.typ, "no nil in it")
    else:
        t <- typeOf(e.typ)
        if u /= none
                and t /= basic(Invalid)
                and not isMember(t, u):
            error(e.typ, "not in it", t)
    return value(basic(Bool))
```

`typeOf` turns a written type [[into its record => 2.7]]. `isMember` compares it with the types of the union by `identical`. An interface is not asked with `is` but with `match typeof(v)`, and the message says so.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = either is int;` | accepted |
| `_ = either is bool;` | `bool is not one of the union's types` |
| `_ = either is nil;` | `nil is not one of the union's types` |
| `_ = thing is int;` | `is tests which type a union holds, and thing has type any: for an interface value, write match typeof(v) { T => ... }` |
| `_ = -word;` | `operator - needs a number, not string` |
| `_ = !n;` | `operator ! needs a bool, not int` |
| `_ = clone xs;` | accepted |
| `_ = ~r;` | `operator ~ needs an integer, not f64` |
| `_ = *n;` | `cannot dereference int: not a pointer` |
| `_ = *near;` | `cannot dereference Option<*Pen>: near may be None; test it first (if near != None { ... }), or unwrap it` |
| `_ = n && true;` | `operator && needs bool operands, not int and untyped bool` |

## Why the left side leads

The two sides could be looked at without a hint, and only then be brought together. That is enough for numbers. But `s == .Circle(1.0)`, `best == None` and `p == (1.0, 2.0)` have a right side that means nothing alone. Going from left to right gives it a type at no cost. The other direction is needed for the two forms that wait. A checker that tries both directions for every operator would look at each side twice, and at the innermost one of `a + b + c + d` eight times.
