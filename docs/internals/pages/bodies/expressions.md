title: Names, values and conversions in the unit
tab: Expressions in the unit
search: How expressions of the Gloss language are written into the unit: every expression with its type, implicit conversions, constants and their types, names, fields, operators, enums as structs, unions, lists, maps, objects and templates.
need: Required. Templates, unions and the values of maps can wait.
chapter: 3.5
place: 2

```bodies-written | The last line of the running program. `‹any›(x)` is a conversion that is not in the program.
fn f(total: f64) { fmt.println(`total ${total}`); }
```

The call has one argument, a string made by a template. In the unit it is an addition, whose right side calls a function of the [[prelude]] that the program does not name, and all of it is converted to `any`. An expression in the source says what is wanted. An expression in the unit says how it is made, and leaves nothing to find out. This page has all expressions but [calls](calls.md).

## Three questions

For each expression the checker has left its **type**, its **mode** (whether it is a value, a variable with a place in memory, a constant, a type, a built-in function, or a call without a value) and, where its value goes to a place of another type, a **conversion**. With them the writer has one procedure for each question:

- `typeOf(b, e)`: which type does it have?
- `expr(b, e)`: how is it made, with the type of its own?
- `conv(b, e, t)`: how is it made, for a place that wants a `t`? If `t` is `none`, nothing is wanted but a type that is not [[untyped => untyped constant]].

All that stands somewhere goes through `conv`: arguments, sides of an assignment, elements, [[operands]]. Only what is looked into, such as `p` in `p.x`, goes through `expr`.

{{check bodies-facts}}
| Fields of an expression | What they are |
| --- | --- |
| `mode`, `const` | its mode; its value if it is a constant, or `none` |
| `whole`, `float`, `negative` | of a constant: the value written as a whole number, as a floating-point number (or `none`), and whether it is less than 0 |
| `implicit`, `from`, `to`, `list` | the conversion that the checker found, by its kind. `from` and `to` are its types. `list` is the list type of `ToSeq` |
| `member` | the number of the member of a union that a constant goes to |
| `narrowed` | the wider type `?T` or `?*T`, if [a test before](../stmts/narrowing.md) has made it a `T` or `*T` here |
| `variant`, `index` | the enum's variant that the name stands for: a record with the type and the number. `index` is also what stands in the brackets of `a[i]` |
| `object`, `instance` | what a name stands for; and the function with its type arguments, if it is generic. `Some` and `Option<int>.Some` as values have both a `variant` and an `instance` |
| `isNil`, `hasPlace` | whether it is the word `nil`; whether `&` can take its address |
| `asks` | the type, or the type and field, of a question that the back end answers: the size, the alignment, the offset of a field, whether there is no zero value |
| `inner`, `base`, `left`, `right`, `rightWider` | what is in the parentheses; what is before the dot, the bracket or the type arguments (`none` for `.Some(5)`, where nothing is before the dot, and if the parser has read `c.f<T>` as a type: then there is an `instance`); the operands of `+`; and whether the right one's type takes values of the left one's |
| `low`, `high`, `limit` | the bounds of `a[low:high]`, or `none` |
| `elements`, `entries`, `spread` | the values of a list; the pairs of `{...}`; whether one has `...` before it |
| `keyPos`, `field`, `at` | of an entry of `{...}`: the place of its key, the number of its field, and its own place |
| `pieces`, `x` | the parts of a template: each a text, or an expression `x` |
| `selects` | what a selector finds: a field, or a method |
| `isBool` | of a parameter of a type that is a constant: whether it is a `bool` and no `int` |

{{check bodies-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `call`, `callInstance`, `callTo`, `pipeline` | a call in the source, and two that the writer makes: of a generic function, and of one by its symbol; `x \|> f` | [Calls](calls.md) |
| `receiver`, `fitted`, `methodOf` | the value before the dot as a method wants it; whether an address has to be taken or followed; the method | [Calls](calls.md#receivers-and-methods) |
| `defaultOf`, `spreadLit` | the default value of a field; a struct from others | [Calls](calls.md#defaults) |
| `nameAs` | a name that is a value without being an expression, as the key `a` in `{a: 1}` | [Calls](calls.md#the-arguments) |
| `funcLit`, `localOf` | a function without a name; a variable by its number | [Function bodies](statements.md#functions-without-a-name) |
| `held` | the variable that has the value, if it has been worked out before | [Hoisting](hoisting.md#the-data) |

## The type

```pseudo | The type of an expression. e.type is what the checker left. over, raw and pipe are only used while something is hoisted or a pipe is written.
typed(b, e):
    for o in b.over:
        if o.node = e: return o.type
    if b.raw = e: return e.narrowed
    return e.type

typeOf(b, e):
    if isBlank(b, e):
        return typeOf(b, b.pipe)
    t <- typed(b, e)
    c <- e.implicit
    if c is FromUntyped: return default(t)
    return t

isBlank(b, e):
    return b.pipe /= none
        and e is NameExpr and e.name = "_"

default(t):
    if t is Basic and t.becomes /= none:
        return basic(t.becomes)
    return t

isUntyped(t):
    return t is Basic
        and t.name[:7] = "untyped"
```

An untyped constant has a type of its own, `untyped int` for `1`. `default` gives the type that it has where nothing asks for one. `_` on the right of `|>` stands for the left side.

## Conversions

```pseudo | An expression for a place of type t. implicit is false if the program wrote the conversion, as in f64(n).
conv(b, e, t):
    return convert(b, e, t, true)

convert(b, e, t, implicit):
    if isBlank(b, e):
        return convert(b, b.pipe, t,
            implicit)
    c <- e.implicit
    if c is ToSeq:
        x <- convertIn(b, e, c.list, true)
        return callInstance("Gloss_seqOf",
            [c.elem], e.pos, [x])
    v <- held(b, e)
    if v /= none:
        if t = none or v.type = t:
            return localOf(b, v)
    if t = none:
        return convertIn(b, e, t,
            implicit)
    if e.instance /= none
            and e.variant = none
            and e is NameExpr or FieldExpr
            and t.under is Signature:
        return exprFuncInst(pos: e.pos,
            object: e.instance)
    from <- typed(b, e)
    if not isUntyped(from)
            or isUntyped(t):
        return convertIn(b, e, t,
            implicit)
    was <- b.context
    b.context <- t
    if t.under is Interface:
        b.context <- none
    else if not implicit and t.mayBeText:
        b.context <- default(from)
    x <- convertIn(b, e, t, implicit)
    b.context <- was
    return x

convertIn(b, e, t, implicit):
    v <- held(b, e)
    if t /= none:
        c <- constantIn(b, e, t)
        if c /= none:
            return exprConst(pos: e.pos,
                type: t, value: c)
    from <- typeOf(b, e)
    if v /= none: from <- v.type
    to <- t ?? from
    if isNilType(from)
            and not isUntyped(to):
        return zero(to, e.pos)
    if implicit and from = to:
        return expr(b, e)
    if to.under is Union
            and from.under /= to.under:
        return unionValue(b, e, from, to)
    p <- to.option
    if p /= none and pointsRaw(from):
        x <- implicit(e.pos, from, p,
            expr(b, e))
        return variantValue(b, to,
            variantOf(to, "Some"), e.pos,
            [x])
    if from.option /= none and isRaw(to):
        x <- payload(from,
            variantOf(from, "Some"), 0,
            expr(b, e), e.pos)
        return implicit(e.pos,
            from.option,
            to, x)
    return exprConvert(implicit: implicit,
        type: to, pos: e.pos,
        from: default(from),
        toParameter: to is TypeParam,
        identical: from = to,
        x: expr(b, e))
```

These are the questions of `convertIn`, in order:

1. An untyped constant is written with the type of the place. `1` for an `f64` is an `f64`, and nothing has to be converted.
2. `nil` for a place is the zero value of the place's type.
3. A value of the right type is written as it is.
4. A union gets [a struct with a tag](#a-union). With `type Id int | string;` an `Id(u)` of such a union `u` has that struct already, and is an `exprConvert`.
5. A `?*T` from a `*T` is the variant `Some`, which has the pointer as its only field, and is [[a single pointer in memory => 3.2]].
6. All else is an `exprConvert`: numbers, strings and lists, and a value for an interface. For the last the reader finds the type's descriptor or its [[interface table]].

`implicit` names three things: the field that the checker has set, the argument that says who wrote the conversion, and below a procedure that makes one.

`rawptr` is a pointer that points to nothing known. Questions 5 and 6 let it through to and from a `?*T`, as if it were a `*T`.

What is still untyped and no constant is a comparison, or a shift like `1 << n`. Its operands do not know what to become. `context` tells them: the type that is wanted around.

```pseudo | Constants, and conversions of what is an element already. as(from, x, to) is conv without an expression of the program.
constantIn(b, e, t):
    if e.const = none
            or not isUntyped(typed(b, e)):
        return none
    u <- t.under
    if u is not Basic or isUntyped(u)
            or isRaw(u):
        return none
    if u.class = "float":
        return e.const.float
    if u.class = "whole":
        return e.const.whole
    return e.const.value

isNilType(t):
    return t is Basic
        and t.name = "untyped nil"

isRaw(t):
    return t.under is Basic
        and t.under.name = "rawptr"

pointsRaw(t):
    return isRaw(t) or t.under is Pointer

implicit(pos, from, to, x):
    return exprConvert(implicit: true,
        type: to, pos: pos,
        from: default(from),
        toParameter: false,
        identical: false, x: x)

cast(pos, from, to, x):
    return exprConvert(implicit: false,
        type: to, pos: pos,
        from: default(from),
        toParameter: false,
        identical: false, x: x)

as(b, pos, from, x, to):
    if from = to: return x
    if to.under is Union:
        i <- index(from, to.under.members)
        return unionOf(pos, to, i, x)
    if to.option /= none
            and from.under is Pointer:
        x <- implicit(pos, from,
            to.option, x)
        return variantValue(b, to,
            variantOf(to, "Some"), pos,
            [x])
    return implicit(pos, from, to, x)
```

## One expression

```pseudo | Any expression, with its type around it.
expr(b, e):
    if isBlank(b, e):
        return expr(b, b.pipe)
    if e is ParenExpr:
        return expr(b, e.inner)
    v <- held(b, e)
    if e.narrowed /= none and v = none
            and b.raw /= e:
        return narrowedRead(b, e)
    for o in b.over:
        if o.node = e: return o.x
    if v /= none: return localOf(b, v)
    if e.asks /= none: return asked(e)
    if e.const /= none:
        return exprConst(pos: e.pos,
            type: ideal(typeOf(b, e),
                e.const),
            value: e.const.value)
    if e.results /= none and b.apart /= e:
        return exprGlossPack(pos: e.pos,
            type: typeOf(b, e),
            x: direct(b, e))
    t <- typed(b, e)
    x <- bare(b, e)
    if e.mode in ["Builtin", "NoValue"]
            or isUntyped(t) or t is Tuple:
        return x
    return exprReshape(type: t, x: x)

ideal(t, c):
    if t is Basic
            and t.name = "untyped int"
            and not c.negative:
        return basic("uint")
    return default(t)

direct(b, e):
    was <- b.apart
    b.apart <- e
    x <- expr(b, e)
    b.apart <- was
    return x

narrowedRead(b, e):
    was <- b.raw
    b.raw <- e
    x <- expr(b, e)
    b.raw <- was
    return exprReshape(type: e.type,
        x: payload(e.narrowed,
            variantOf(e.narrowed, "Some"),
            0,
            x, e.pos))

asked(e):
    a <- e.asks
    if a is SizeOf:
        return exprSizeof(pos: e.pos,
            of: a.type)
    if a is AlignOf:
        return exprAlignof(pos: e.pos,
            of: a.type)
    if a is OffsetOf:
        return exprOffsetof(pos: e.pos,
            of: a.type, field: a.field)
    return exprGlossZeroless(pos: e.pos,
        list: a.type)

bare(b, e):
    if e.variant /= none
            and e.instance = none:
        return variantValue(b,
            e.variant.type,
            e.variant.index,
            e.pos, [])
    if e.instance /= none:
        return exprFuncInst(pos: e.pos,
            object: e.instance)
    if e is NameExpr: return named(b, e)
    if e is FieldExpr: return field(b, e)
    if e is InstantiateExpr:
        return field(b, e.base)
    if e is CallExpr: return call(b, e)
    if e is BinaryExpr:
        return binary(b, e)
    if e is PrefixExpr:
        return prefix(b, e)
    if e is IndexExpr:
        return element(b, e)
    if e is SliceExpr: return part(b, e)
    if e is ListExpr: return list(b, e)
    if e is TupleExpr: return tuple(b, e)
    if e is ObjectExpr:
        return object(b, e)
    if e is TemplateExpr:
        return template(b, e)
    if e is AssertExpr:
        return exprAssert(
            x: expr(b, e.value),
            pos: e.pos,
            type: typeOf(b, e),
            from: typeOf(b, e.value))
    if e is CastExpr:
        return exprGlossTransmute(
            pos: e.pos,
            type: typeOf(b, e),
            x: expr(b, e.value))
    if e is ArrowFn or FnLit:
        return funcLit(b, e)
    return otherChapter(e)
```

The order in `expr` decides. A value that has been worked out before is read from its variable. A narrowed name is read as the wide type, and then its `Some` is taken out. `raw` keeps the second step from doing this forever. A constant is only its value, whatever it was made of, so nothing of `60 * 60` gets to the back end. A call with several results is kept together by `exprGlossPack`, except where `direct` takes the results one by one.

`exprReshape` around an expression says its type. The reader compares it with the type that it has worked out itself, and changes it if only the name differs. Without it a method of a [[generic]] type gives values that have the right form and the wrong type.

A constant without a type for an `any` place still needs one. Here `untyped int` is `uint` if it is not negative. Such a type stands only in the sides of an operator whose type nothing gives, and a large one is no `int`: 2⁶⁴ - 1 is a `uint`.

## Names, fields and operators

```pseudo | Names, fields and operators.
named(b, e):
    o <- e.object
    if o is Var and not o.global:
        return localOf(b, o)
    if o is ConstParam:
        return exprGlossConstParam(
            pos: e.pos, parameter: o.type,
            isBool: o.isBool)
    return exprGlobal(object: o.symbol)

field(b, e):
    if e.object /= none:
        return named(b, e)
    s <- e.selects
    if s is Method
            and e.base.mode = "TypeExpr":
        t <- typeOf(b, e.base)
        how, to <- fitted(s, t)
        return exprMethodExpr(type: t,
            how: how, pos: e.pos,
            method: methodOf(e, s, to))
    if s is Method:
        x, to <- receiver(b, e, s)
        return exprMethodVal(x: x,
            pos: e.pos,
            method: methodOf(e, s, to))
    if s is not Field:
        return otherChapter(e)
    return exprFieldVal(x: expr(b,
        e.base),
        pos: e.pos, name: s.name)

binary(b, e):
    if e.op = "|>": return pipeline(b, e)
    for two in [[e.left, e.right],
            [e.right, e.left]]:
        x <- two[0]
        if two[1].isNil
                and typeOf(b, x).under
                    is Union:
            return tagTest(binaryOp(e.op),
                typeOf(b, x), 0,
                expr(b, x),
                e.pos)
    t <- common(b, e)
    was <- b.context
    b.context <- t
    x <- conv(b, e.left, t)
    if e.op in ["<<", ">>"]: t <- none
    b.context <- t
    y <- conv(b, e.right, t)
    b.context <- was
    return exprBinaryOp(
        op: binaryOp(e.op),
        x: x, pos: e.pos, y: y)

common(b, e):
    compares <- e.op in ["==", "!=", "<",
        "<=", ">", ">="]
    all <- typeOf(b, e)
    if isUntyped(all):
        all <- b.context ?? all
    x <- typeOf(b, e.left)
    if e.op in ["<<", ">>"]:
        if isUntyped(x)
                and not isUntyped(all):
            return all
        return none
    y <- typeOf(b, e.right)
    if isUntyped(x): x <- y
    else if compares and e.rightWider:
        x <- y
    if isUntyped(x) and not compares
            and not isUntyped(all):
        return all
    return x
```

`Point.sum`, with a type before the dot, is a function whose first parameter is the receiver. `exprMethodExpr` has the type and the method. `(*Point).sum` is legal too, although `sum` takes no pointer, and then `how` is the same "dereference" as in [a call](calls.md#receivers-and-methods).

`x == nil` for a union asks for its tag, and 0 is `nil`. For all others both sides are brought to one type. `common` has the rules: a side with a type wins over one without. If both have one, that of the side that can take the other's value wins, as with an `any` and an `int`. A shift takes nothing from its right side, which can have a type of its own.

{{check bodies-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(a: f64) f64 { return 2 * a; }` | `return (2/1 * a);` |
| `fn f(a: any, n: int) bool { return a == n; }` | `return ‹bool›((a == ‹any›(n)));` |
| `fn f(a: any, n: u32) bool { return a == 1 << n; }` | `return ‹bool›((a == ‹any›((1 << n))));` |
| `fn f(x: int \| string \| nil) bool { return x == nil; }` | `return ‹bool›((x._tag == 0));` |
| `fn f(p: ?*Point) int { if p != None { return p.x; } return 0; }` | `if (p != Option<*Point>{2: 0}) { return p._0.x; } return 0;` |

```pseudo | Prefix operators, a[i] and a[i:j].
prefix(b, e):
    x <- e.value
    if e.op = "clone":
        t <- default(typeOf(b, x))
        return callInstance("Gloss_clone",
            [t], e.pos, [conv(b, x, t)])
    if e.op = "&":
        if x is CallExpr:
            return exprNew(pos: e.pos,
                x: expr(b, x), type: none)
        t <- typeOf(b, e).under
        if t is Pointer
                and (x.const /= none
                or not x.hasPlace):
            return exprNew(pos: e.pos,
                x: conv(b, x, t.elem),
                type: none)
    return exprUnaryOp(op: unaryOp(e.op),
        pos: e.pos, x: expr(b, x))

element(b, e):
    t <- typeOf(b, e.base)
    x <- expr(b, e.base)
    if t.core is MapType:
        return exprIndex(x: x, pos: e.pos,
            index: conv(b, e.index,
                t.core.key),
            rtype: t)
    return exprIndex(x: x, pos: e.pos,
        index: conv(b, e.index, none),
        rtype: none)

part(b, e):
    x <- expr(b, e.base)
    from <- bound(b, e.low)
    to <- bound(b, e.high)
    limit <- bound(b, e.limit)
    if withinLength(b, e):
        return exprGlossSliceInLen(x: x,
            pos: e.pos, from: from,
            to: to,
            limit: limit)
    return exprSlice(x: x, pos: e.pos,
        from: from, to: to, limit: limit)

bound(b, e):
    if e = none: return none
    return conv(b, e,
        default(typeOf(b, e)))

withinLength(b, e):
    if legacy or e.high = none:
        return false
    if e.high.text in ["0",
            "len(" + e.base.text + ")"]:
        return false
    t <- typeOf(b, e.base).core
    return t is Slice
        and (t.elem.lacksZero
        or t.elem.mayLackZero)
```

`&` before a variable takes its address, and before a value makes a new object. `a[i:j]` may go beyond the length, up to the capacity, where nothing has been set. If the element's type has no zero value, that would show elements that never were made. So `exprGlossSliceInLen` compares with the length. If the upper bound is `0` or the length itself, the usual one will do. For this the text of the bound is compared, not a value.

## A value in an enum

```pseudo | An enum is a struct: a tag and slots, which the variants share. payload reads field k of variant i.
tagTest(op, t, tag, x, pos):
    return exprBinaryOp(op: op,
        x: exprFieldVal(x: x, pos: pos,
            name: slotName(t, "tag")),
        pos: pos, y: small(pos, tag))

small(pos, n):
    return exprConst(pos: pos,
        type: basic("u8"), value: text(n))

slotName(t, what):
    if t.under is Union:
        return "builtin._" + what
    return t.package + "._" + what

zero(t, pos):
    if t is TypeParam:
        if t.core is Slice, MapType,
                Pointer,
                Chan or Signature:
            return exprZero(pos: pos,
                type: t)
        x <- exprNew(pos: pos, x: none,
            type: t)
        return exprUnaryOp(op: "ODEREF",
            pos: pos, x: x)
    if t.under is Struct, Array, Enum,
            Union
            or Tuple:
        return exprCompLit(pos: pos,
            type: t,
            parts: [])
    return exprZero(pos: pos, type: t)

variantOf(t, name):
    return index(name,
        [v.name
            for v in t.under.variants])

variantValue(b, t, i, pos, values):
    v <- t.under.variants[i]
    parts <- [Part(pos: pos,
        field: t.under.tagAt,
        value: small(pos, i))]
    if v.boxed:
        inner <- [Part(pos: pos, field: k,
            value: values[k])
            for k in indexes(values)
            if values[k] /= none]
        x <- exprCompLit(pos: pos,
            type: v.payload, parts: inner)
        x <- exprNew(pos: pos, x: x,
            type: none)
        x <- cast(pos,
            pointerTo(v.payload),
            basic("rawptr"), x)
        append Part(pos: pos,
            field: v.fields[0].atoms[0],
            value: x) to parts
        return exprCompLit(pos: pos,
            type: t,
            parts: parts)
    for k in indexes(values):
        if values[k] /= none:
            parts <- parts + inSlots(b, t,
                v.fields[k], pos,
                values[k])
    return exprCompLit(pos: pos, type: t,
        parts: parts)

inSlots(b, t, f, pos, x):
    if len(f.atoms) = 2:
        n <- newNumber(b)
        x <- exprGlossTemp(number: n,
            pos: pos, x: x)
        y <- exprGlossTempRef(number: n)
        return [Part(pos: pos,
            field: f.atoms[0],
            value: exprGlossStrData(
                pos: pos, x: x)),
            Part(pos: pos,
                field: f.atoms[1],
                value: exprGlossStrLen(
                    pos: pos, x: y))]
    slot <- t.under.slots[f.atoms[0] - 1]
    if slot /= f.type:
        x <- cast(pos, f.type, slot, x)
    return [Part(pos: pos,
        field: f.atoms[0], value: x)]

newNumber(b):
    b.numbers.next <- b.numbers.next + 1
    return b.numbers.next

payload(t, i, k, x, pos):
    v <- t.under.variants[i]
    a <- v.fields[k].atoms[0]
    return exprFieldVal(x: x, pos: pos,
        name: slotName(t, text(a - 1)))
```

[[The chapter on sums => 3.2]] says which [[slot]] a field gets: `area`'s `Shape` has two `f64` slots and then the tag. Here the struct is filled. A value goes to its slot as the slot's type, by a conversion that keeps the bits: a pointer to a `rawptr`, an `i32` to a wider number. A string takes two slots, for its data and its length. The expression must be worked out once, so the first use keeps it in a numbered variable. A [[boxed variant]] has a struct of its own, and the slot has the pointer to it.

{{check bodies-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(x: f64) Shape { return Circle(x); }` | `return Shape{5: 0, 1: x};` |
| `fn f(s: string) Shape { return Text(s); }` | `return Shape{5: 2, 4: s};` |
| `fn f() Shape { return Empty; }` | `return Shape{5: 4};` |

The parts are written with the tag first. That is no order in time that anyone can see, because a tag is a constant.

The zero value has two forms. Structs, arrays, enums, unions and tuples are a composite value without parts. All others are `exprZero`. For a type parameter it is not known which, so a new object is made and read, unless its types all have a form that `exprZero` can do.

### A union

```pseudo | A union: the tag in field 0, and one field for each member.
unionValue(b, e, from, to):
    i <- index(default(from),
        to.under.members)
    if e.member /= none: i <- e.member
    return unionOf(e.pos, to, i,
        conv(b, e, to.under.members[i]))

unionOf(pos, t, i, x):
    f <- i + 1
    if t.under.hasNil: f <- f + 1
    return exprCompLit(pos: pos, type: t,
        parts: [Part(pos: pos, field: 0,
            value: small(pos, f - 1)),
            Part(pos: pos, field: f,
                value: x)])
```

A union has no shared slots. Field 0 is the tag. With `nil` field 1 is there for it and has nothing. Then each member has a field, in the order of the type. The tag is the number of the field less one.

## Lists, maps and objects

```pseudo | A list. After the first spread value the rest is appended, in runs.
list(b, e):
    t <- typeOf(b, e)
    return appended(b, e.pos, t,
        t.under.elem, none,
        runs(e.elements))

runs(es):
    out <- [Run(spread: false,
        values: [])]
    for e in es:
        if e.spread:
            append Run(spread: true,
                values: [e.value]) to out
        else:
            if last(out).spread:
                append Run(spread: false,
                    values: []) to out
            append e.value
                to last(out).values
    return out

appended(b, pos, t, elem, base, rs):
    if base /= none:
        x <- conv(b, base, t)
        if rs[0].values /= []:
            rs <- [rs[0]] + rs
    else:
        x <- exprCompLit(pos: pos,
            type: t,
            parts: [Part(pos: none,
                field: none,
                value: conv(b, e, elem))
                for e in rs[0].values])
    for r in rs[1:]:
        to <- elem
        if r.spread: to <- none
        x <- exprCall(callee: exprGlobal(
            object: "append"), pos: pos,
            args: [x] + [conv(b, e, to)
                for e in r.values],
            spread: r.spread, rtype: elem)
    return x
```

`[1, ...xs, 2, 3]` becomes `append(append([1], xs...), 2, 3)`. A run is a row of single values or one list. `xs.push` and calls with rest parameters use `appended` too; there `base` is what they begin with.

```pseudo | Tuples and values in braces.
tuple(b, e):
    t <- typeOf(b, e)
    if t.under is Tuple:
        ts <- t.under.elems
    else:
        ts <- [f.type
            for f in t.under.fields]
    return exprCompLit(pos: e.pos,
        type: t,
        parts: [Part(
            pos: e.elements[i].pos,
            field: none,
            value: conv(b, e.elements[i],
                ts[i]))
            for i in indexes(ts)])

object(b, e):
    t <- typeOf(b, e)
    to <- t
    if t.under is Pointer:
        to <- t.under.elem
    if any(x.spread for x in e.entries):
        x <- spreadLit(b, e.pos, to,
            e.entries)
        if to = t: return x
        return exprUnaryOp(op: "OADDR",
            pos: e.pos, x: x)
    u <- to.under
    if u is MapType:
        parts <- [Entry(pos: x.keyPos,
            key: keyOf(b, x, u.key),
            value: conv(b, x.value,
                u.elem))
            for x in e.entries]
    else if u is Struct:
        parts <- objectFields(b, e, u)
    else:
        parts <- [keyed(b, x, u.elem)
            for x in e.entries]
    return exprCompLit(pos: e.pos,
        type: t,
        parts: parts)

keyOf(b, x, t):
    if x.key /= none:
        return conv(b, x.key, t)
    if x.object /= none:
        return nameAs(b, x.keyPos, x, t)
    return exprConst(pos: x.keyPos,
        type: ideal(t, x.const),
        value: x.const.value)

keyed(b, x, t):
    pos <- none
    i <- none
    if x.key /= none or x.label /= none:
        pos <- x.keyPos
        if x.key = none:
            i <- keyOf(b, x, basic("int"))
        else: i <- conv(b, x.key, none)
    return Part(pos: pos, index: i,
        value: conv(b, x.value, t))

objectFields(b, e, u):
    labeled <- any(x.label /= none
        for x in e.entries)
    parts <- [Part(pos: x.at,
        field: x.field,
        value: conv(b, x.value,
            u.fields[x.field].type))
        for x in e.entries]
    given <- [x.field for x in e.entries]
    n <- len(parts)
    for i in indexes(u.fields):
        f <- u.fields[i]
        if i not in given
                and f.default /= none:
            append Part(pos: e.pos,
                field: i,
                value: defaultOf(b,
                    f.default, f.type,
                    e.pos)) to parts
    if not labeled and len(parts) = n:
        for p in parts:
            p.field <- none
    return parts
```

A struct in braces is written with the numbers of its fields if a field has a name or if a default has been added, and without them if not. Fields that are left out and have no default get zeros from the back end.

What an entry without a name is depends on the type. In a struct it is the value of the field at its place, and what the variable in it is called says nothing: `{b, a}` gives the first field the value of `b`. In a list or an array it is the next element. A map has none.

A name before the colon is a field in a struct. In a map whose keys are strings `{name: v}` has the key `"name"`. If the keys have another type, `name` is a constant or a variable, and the key is its value. The checker has settled this: `object` is there if the name stands for something. Then the key is converted to the type of the keys, as an [argument `:name`](calls.md#the-arguments) is. If not, `const` is the text, or the number of a place in an array. (In [the base layer](../ref/path-rules.md) the name is never a text.)

{{check bodies-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(xs: List<int>) List<int> { return [1, ...xs, 2, 3]; }` | `return append(append(List<int>{1}, ...xs), 2, 3);` |
| `fn f(b: int) Point { return {x: b}; }` | `return Point{0: b, 1: 2};` |
| `fn f(x: int, y: int) Point { return {y, x}; }` | `return Point{y, x};` |
| `fn f(n: int) Map<int, bool> { return {n: true}; }` | `return Map<int, bool>{n: true};` |
| `fn f(n: int) Map<string, bool> { return {n: true}; }` | `return Map<string, bool>{"n": true};` |
| `fn f() fn(Point) int { return Point.sum; }` | `return Point.sum;` |
| `fn f() Map<string, any> { return {"a": 1}; }` | `return Map<string, any>{"a": ‹any›(1)};` |
| `fn f(n: int) int \| string { return n; }` | `return int \| string{0: 0, 1: n};` |

## Templates

```pseudo | A template is an addition of its pieces. A piece without text is left out.
template(b, e):
    x <- none
    for p in e.pieces:
        if p.x = none:
            y <- exprConst(pos: e.pos,
                type: basic("string"),
                value: p.text)
        else: y <- shown(b, p.x)
        if x = none: x <- y
        else:
            x <- exprBinaryOp(op: "OADD",
                x: x, pos: e.pos, y: y)
    return x

shown(b, x):
    t <- default(typeOf(b, x))
    string <- basic("string")
    if t = string: return conv(b, x, t)
    if t.under is Basic
            and not t.hasMethods:
        if t.under = string:
            return convert(b, x, string,
                false)
        h <- helperOf(t.under)
        if h /= none:
            to <- basic(h.type)
            y <- convert(b, x, to, t = to)
            return callTo(h.name, x.pos,
                [y])
    return callTo("Gloss_str", x.pos,
        [conv(b, x, basic("any"))])

helperOf(t):
    if t.class = "whole":
        if t.name[:1] = "u":
            return Helper(
                name: "Gloss_strUint",
                type: "u64")
        return Helper(
            name: "Gloss_strInt",
            type: "i64")
    if t.name = "bool":
        return Helper(
            name: "Gloss_strBool",
            type: "bool")
    if t.name = "f32":
        return Helper(
            name: "Gloss_strFloat32",
            type: "f32")
    if t.name = "f64":
        return Helper(
            name: "Gloss_strFloat64",
            type: "f64")
    return none
```

Numbers and truths go to a function of the prelude that is made for them, widened to its type. A string is taken as it is. All else becomes an `any` for `Gloss_str`, which looks at the type when the program runs and finds its method `string`. A type with methods goes that way too, even if it is a number underneath, because one of its methods may say how it is shown.

The back end joins a row of additions with one allocation, so the template costs no more than that.

## Why so

The other way would be to write the expression as in the source and let the back end find the conversions. Then the back end needs the rules of the language: which constant fits where, what a union takes, when a pointer is a `Some`. They would be written twice, and differ one day. As it is, the back end knows structs, pointers and numbers, and an enum is a struct like another.

## Cost

A conversion costs one or a few codes in the file. An `exprReshape` for each expression is about the only thing that could be saved, and the reader throws most of them away.

## What can wait

The running program needs `convertIn` with constants and `any`, `expr`, names, fields, operators, `variantValue`, `list`, and templates with an `f64`. Unions, `rawptr`, slices within the length, maps and spread values can come one after another. Let what is missing stop the compiler with the kind of the node.

## How to test your own

Write one function for each pair of a source and a place: a constant, a variable, a `nil`, a call; for a number, an `any`, a `?*T`, a union, a type parameter. Print the value and its type. Many mistakes here still make a program that runs: a constant with the type `int` in an `any` that should be a `u8`, or a string in an enum that is worked out twice. Compare the elements, and give functions that count their calls as operands.
