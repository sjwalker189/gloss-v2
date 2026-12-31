title: Fields, elements and slices
tab: Checking selectors
chapter: 2.10
place: 3
need: Required.
search: How the Gloss checker works out x.f, x[i], x[a:b], x?.f, x?, x ?? y and x.(T): what may stand before a dot, a field and a method of one name, private members, variants of an enum, bytes of a string, missing keys of a map, optional chains and the question mark, with pseudocode and messages.

{{dump types :: 237     [Shape.Circle :: $ | fmt.println, Shape.Circle | The expressions of `main` from its list on, as the checker has them on record. A package before a dot, a type and a variant stand beside ordinary values.}}

A dot joins four different things. In `fmt.println` a package stands before it, in `Shape.Circle` a type, in `p.x` a value, and in `.Circle(1.0)` nothing. What comes after it is looked for in four different places, so the first question is what the operand before the dot is.

## The four sorts of dots

```pseudo | e.base . e.field, or ?. in place of the dot. operand(x) describes an operand for a message.
field(e, hint, called):
    if e.base = none:
        return dotVariant(e, hint, called)
    x <- expr(e.base, none)
    if x.mode = Invalid: return x
    if x.mode /= PkgMode and nothing(x,
            e.base):
        return invalid()
    settled(x, e.base)
    t <- armType(e.base)
    if t /= none:
        x <- part(t, true)
        note(e.base, value(t))
    if e.isOptional:
        v <- inOption(x.type)
        if v /= none:
            return chained(e, v, called)
        what <- operand(x)
        if x.mode = PkgMode:
            what <- "package"
        if x.mode = TypeExpr:
            what <- "type"
        return error(e.field,
            "no Option for ?.",
            e.base, what,
            ownKind(x.type))
    if x.mode = PkgMode:
        return ofPackage(e, x.object)
    if x.mode = TypeExpr:
        return ofType(e, x.type, hint,
            called)
    return selected(e, x, called)
```

`noOperand` has [the messages](modes.md#where-a-value-is-needed) for `save().x`, where `save()` has no value, and for `len.x`.

```pseudo | Whether there is nothing in x to look into: it is no operand, or something is wrong with it that has been said.
nothing(x, at):
    return noOperand(x, at)
        or x.type = basic(Invalid)
```

A variable whose declaration was wrong has the type `Invalid`. Its declaration has the message, and nothing is said about its fields.

`settled` is called for its message only: `(1 << 70).toString()` is refused, since the methods of an untyped number are those of its default type. `armType` is for `match typeof(self.state)`: in an arm that names one type, the path `self.state` has it. This is for an interface or a value of a type parameter, whose type is tested again at each read when the program runs. What is read is [a copy](changing.md#a-copy-that-a-test-has-made), so nothing of it may change. The table gets the smaller type for the node of the path, and keeps the declared one [beside it](../methods/tables.md). If `self.state` is a union, the path is [one of those](../stmts/narrowing.md#paths) that `narrowed` knows.

### After a package

```pseudo | fmt.println: o is the object of the package's name.
ofPackage(e, o):
    n <- code(e.field)
    m <- exported(o.imported, n)
    if m = none:
        return error(e.field,
            "not in package", o.name, n)
    if not m.pub and o.imported.gloss:
        error(e.field, "not pub", n,
            o.imported.name)
    return meant(m)
```

`exported` is the scope of the package. Names without `pub` are found in it only if something public mentions them, as a type of a field for example. All others are "undefined".

### After a type

```pseudo | Shape.Circle, int.Max, Pen.new, (*Pen).take: t is the type before the dot.
ofType(e, t, hint, called):
    n <- code(e.field)
    if t is Alias and t.tparams /= []
            and not collection(t.obj):
        return error(e.base,
            "no arguments", e.base,
            parameters(t))
    b <- unalias(t)
    if b is Basic:
        v <- limit(b, n)
        if v /= none:
            return constant(t, v)
        s <- static(carrier(b), n)
        if s /= none: return meant(s)
        if b.kind in integers():
            return error(e.field,
                "no limit, whole", b.name,
                n)
        if b.kind in [F32, F64]:
            return error(e.field,
                "no limit, float", b.name,
                n)
        return error(e.field, "no limit",
            b.name, n)
    v <- variant(t, n)
    if v /= none:
        return variantAt(e, t, v, hint,
            called)
    s <- static(t, n)
    if s /= none:
        x <- meant(s)
        if b is Named
                and b.targs /= []:
            x <- x with type:
                instance(s.sig, b.targs)
        return x
    f <- lookup(t, n)
    if f is Method:
        if f.method.mut and not
                byPointer(t, f.method):
            error(e.field,
                "receiver is a pointer",
                n, e.base)
        return value(
            withReceiver(t, f.method))
    if under(t) is Enum:
        return error(e.field,
            "no variant", t, n)
    return error(e.field,
        "nothing of a type", t, n)
```

```pseudo | The names of the parameters of t, for a message.
parameters(t):
    s <- ""
    for p in t.tparams:
        if s /= "": s <- s + ", "
        s <- s + p.name
    return s
```

In words, and in this order:

1. A number type has [[its limits => 2.9]], and otherwise the static functions of the private type that [[carries its methods => 2.2]], `int.parse` for example.
2. An enum has its variants.
3. A type has its [[static functions => 2.17]]. If the type is an instance, `Cell<int>.of`, its arguments are the first ones of the function. `instance` puts them into the signature and takes these parameters away.
4. What is left is a method, which becomes a function whose first parameter is the receiver: `Pen.empty` is a `fn(Pen) bool`. A method with `&self` needs a pointer there, so it is `(*Pen).take`. `byPointer` is true if the type is a pointer without a name, or the method lies in an embedded field that is one.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = Pen.empty(pen);` | accepted |
| `_ = Pen.take;` | `cannot use &self method take as Pen.take: its receiver is a pointer; write (*Pen).take` |
| `_ = (*Pen).take(q);` | accepted |
| `_ = Shape.Square;` | `Shape has no variant Square` |
| `_ = Point.area;` | `Point has no variant, method or static function area` |
| `_ = f64.Min;` | `f64 has no constant or static function Min: it has Max and SmallestNonzero` |
| `_ = errors.fresh;` | `undefined: errors.fresh` |

## Variants

```pseudo | .Circle(1.0): the enum is the one that is expected, or the one that an expected pointer leads to.
dotVariant(e, hint, called):
    n <- code(e.field)
    if hint = none:
        return error(e.field,
            "no enum expected", n)
    t <- hint
    u <- under(hint)
    if u is Pointer
            and under(u.elem) is Enum:
        t <- u.elem
    if under(t) is not Enum:
        return error(e.field,
            "expected is no enum", n,
            hint)
    v <- variant(t, n)
    if v = none:
        return error(e.field,
            "no variant", t, n)
    return variantAt(e, t, v, hint,
        called)
```

The pointer is for an enum that holds itself. Its inner values lie [[behind a pointer => 2.8]], and nobody who writes `.Fork(.Leaf, .Leaf)` should have to know that.

```pseudo | The operand of the variant v of the enum t at the node e. v.unit says that it has no fields. t.tparams are the parameters of a generic type, and t.targs the arguments of an instance.
variantAt(e, t, v, hint, called):
    p <- opaqueIn(t)
    if p /= none:
        error(e, "opaque variant",
            closed(t, p), v.name)
        if called: return invalid()
        return value(t)
    n <- unalias(t)
    if n is Named and n.tparams /= []
            and n.targs = []:
        h <- none
        if hint /= none:
            h <- unalias(hint)
        if h is Named and h.targs /= []
                and h.origin = n:
            return variantAt(e, hint,
                variant(hint, v.name),
                none, called)
        if v.unit and open(ofParams(t))
                and (hint = none
                or not open(hint)):
            return error(e,
                "enum of what",
                n.tparams[0].name, n.obj,
                v.name)
    if v.unit:
        x <- value(ofParams(t))
    else:
        if shrunk and not called
                and not isOption(t)
                and not isResult(t):
            return error(e,
                "variant as function", e)
        x <- value(constructor(t, v))
    chosenVariant(e, ofParams(t), v)
    return x
```

A variant without fields is a value of the enum. One with fields is a function that makes a value: `constructor` gives the signature, with the fields as parameters that all may be left out. It may only stand before a call. `Some`, `Ok` and `Err` are the exception, `xs.map(Some)`.

`Maybe.Just(1)` names a generic enum without its argument. If an instance of the same enum is expected, that one is taken. Otherwise `ofParams` gives the enum with its own parameters as arguments, and the call [[finds them => 2.12]]. A variant without fields has no call, so nothing would ever find them, and `Maybe.Nothing` alone is refused. `chosenVariant` notes which variant the node means, by the number of the variant in the enum. The later stages need it to choose the [[tag => 3.2]].

`opaqueIn(t)` is the package of an enum that [only its package may make](fitting.md#opaque-types), if that is another package, and `closed` begins the message about it.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `val z: Shape = .Circle(1.0); _ = z;` | accepted |
| `val z: Shape = Circle(1.0); _ = z;` | accepted |
| `val z = .Circle(1.0); _ = z;` | `.Circle: no enum type is expected here` |
| `val z: int = .Circle; _ = z;` | `.Circle: int is not an enum` |
| `val z: Shape = .Square; _ = z;` | `Shape has no variant Square` |
| `_ = Shape.Circle;` | `Shape.Circle is a variant with values, not a function: write Shape.Circle(...), or x => Shape.Circle(x) for a function that makes one` |

## Fields and methods of a value

```pseudo | x.f for a value x. digits(n) is the number that the text n is, or none.
selected(e, x, called):
    n <- code(e.field)
    u <- under(x.type)
    if u is Tuple and digits(n) /= none:
        if digits(n) < len(u.elems):
            return part(
                u.elems[digits(n)],
                x.inParam)
        return error(e.field,
            "no element", x.type, n)
    s <- chosen(x.type, n, called)
    if s = none:
        c <- carrier(x.type)
        if c /= none:
            s <- lookup(c, n)
            if s is Method:
                convert(e.base,
                    ToCollection, x.type,
                    c)
    if s is Field:
        return ofField(e, x, s)
    if s is Method:
        return ofMethod(e, x, s.method)
    return added(e, x, called)
        ?? missing(e, x)
```

`lookup` is [[the search in a type => 2.5]], and gives a `Field`, a `Method` or `none`. Lists, maps, texts and numbers have no methods of their own. `carrier` is the type of the [[prelude => P.1]] that has them: `List<T>` for a list, `IntType` for an `int`. The conversion to it is noted for the base, so that the later stages call the method on a value of the right type. It changes no bit.

`added` looks for [[a method that an impl elsewhere has given the type => 2.17]].

{{check operands-gives}}
| Expression | Expected | Mode | Type | Conversion |
| --- | --- | --- | --- | --- |
| `q.ink` | nothing | `Variable` | `int` | |
| `pair().1` | nothing | `Variable` | `string` | |
| `q.empty()` | nothing | `Value` | `bool` | |

```pseudo | Which of a field and a method with one name is meant.
chosen(t, n, called):
    s <- lookup(t, n)
    if called and s is Field:
        m <- findMethod(t, n)
        if m /= none
                and (under(s.field.typ)
                    is not Signature
                or m.method.pub
                and not s.field.pub):
            return m
    if not called and s is Method:
        b <- under(t)
        if b is Pointer:
            b <- under(b.elem)
        f <- none
        if b is Struct:
            f <- fieldNamed(b, n)
        if f /= none and (f.name = n
                or s.method.name /= n):
            return Field(field: f,
                pointer: under(t)
                    is Pointer)
    return s
```

`lookup` answers with one of the two. Here the call decides: `b.count` is the field and `b.count()` the method, also if the field is a function. To call the function in the field a program writes `(b.act)()`. For a program the second half of the first condition would be enough. `lookup` gives the method itself, except where the field is private and the method `pub`. The question whether the field is a function can only matter for a name found [[in another spelling => 2.5]], for which `findMethod` and `fieldNamed` look too. No package of the tree needs it.

{{check operands-says}}
| The program | What the checker says |
| --- | --- |
| `struct B { count: int } impl B { pub fn count(self) int { self.count } } fn f(b: B) int { b.count + b.count() }` | accepted |
| `struct B { act: fn() int } impl B { pub fn act(self) string { "a" } } fn f(b: B) int { b.act() }` | `cannot use b.act() (value of type string) as int value in return statement` |
| `struct B { act: fn() int } impl B { pub fn act(self) string { "a" } } fn f(b: B) int { (b.act)() }` | accepted |
| `import std.time; fn f(t: time.Instant) i64 { t.wall }` | `wall is a private field of time.Instant` |
| `import std.time; fn f(t: time.Date) i64 { t.days() }` | `days is a private method of time.Date` |

```pseudo | The operand of a field, and of a method with its receiver already in place.
ofField(e, x, s):
    f <- s.field
    if f.pkg /= none
            and f.pkg /= current
            and not f.pub:
        m <- findMethod(x.type,
            code(e.field))
        if m /= none and m.method.pub:
            return function(m.method)
        if f.pkg.gloss:
            error(e.field,
                "private field", e.field,
                x.type)
    return part(f.typ, x.inParam
        and not s.pointer)

ofMethod(e, x, m):
    if m.pkg /= none
            and m.pkg /= current
            and not m.pub and m.pkg.gloss
            and not goNamedPath(
                m.pkg.path)
            and not goNamedPath(
                current.path):
        error(e.field, "private method",
            e.field, x.type)
    onlyOne(e.base, x.type)
    if m.mut:
        changing(e, x, m)
    return function(m)

function(f):
    x <- value(f.sig)
    return x with object: f
```

`current` is the package that is checked. `gloss` is false only for packages below the prelude, and `goNamedPath` true for [those that keep Go's names](../ref/path-rules.md); between them nothing is private in this sense.

A field of a parameter is a part of the parameter. If the way to it led through a pointer, it lies elsewhere, and `inParam` ends. `changing` looks at what [a method with `&self`](changing.md#methods-that-change) is called on, and gives a message if that cannot change.

A name may be found though it is written in another way, `p.X` for `x`. Then the message is about that, and the checking goes on with what was found. [[2.5]] has the rule for members, and which packages are excepted, and [[2.2]] that for names. The messages stand at the name:

{{check diagnostics}}
| Program | What the compiler says |
| --- | --- |
| `struct P { x: int } fn f(p: P) int { p.X }` | `write x, not X: a field is written as it is declared` |
| `struct P { x: int } fn f() P { val p: P = {X: 1}; p }` | `write x, not X: a field is written as it is declared` |
| `fn f() { val xs = [1]; xs.Push(2); }` | `write push, not Push: a method is called by the name it is declared with` |
| `fn twice(n: int) int { n * 2 } fn f() int { Twice(1) }` | `write twice, not Twice: a name is written as it is declared` |
| `import std.errors; fn f() error { errors.New("a") }` | `write errors.new, not errors.New` |

The pseudocode leaves them out. It is only told what was found.

```pseudo | If t is a type parameter that stands for one declared type, the type is noted. Then: nothing has the name.
onlyOne(at, t):
    p <- unalias(t)
    if p is Pointer: p <- p.elem
    if not param(p): return none
    c <- unalias(p).constraint
    if c = basic(Invalid) or param(c)
            or under(c)
            is Interface or Union:
        return none
    if unalias(c) is Named:
        if unalias(t) is Pointer:
            c <- Pointer(elem: c)
        convert(at, ToCollection, t, c)

missing(e, x):
    n <- code(e.field)
    v <- inOption(x.type)
    if v /= none and isOption(x.type)
            and under(v) is Pointer
            and path(e.base) /= none
            and lookup(v, n) /= none:
        return error(e.field,
            "no member yet", e, x.type, n,
            path(e.base))
    return error(e.field, "no member", e,
        x.type, n)
```

A parameter such as `I Iterator<int>` has only one type that it can be. The methods are those of this type, and the note tells the later stages to use the value as one.

If nothing is found on an `Option` of a pointer, but would be on the pointer, the message advises a test, provided that `path` can name what is to be tested: a name, or names with dots. An [[added method => 2.17]] of the same name that belongs to other types is mentioned at the end of the message, which is left out here.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = p.z;` | `p.z undefined (type Point has no field or method z)` |
| `_ = near.ink;` | `near.ink undefined (type Option<*Pen> has no field or method ink): near may be None; test it first (if near != None { ... }), or unwrap it` |
| `if near != None { _ = near.ink; }` | accepted |
| `_ = pair().2;` | `(int, string) has no element 2` |
| `val z = &pair(); _ = z.0;` | `z.0 undefined (type *(int, string) has no field or method 0)` |

The last row shows a gap: a dot looks through a pointer to a struct, but not through one to a tuple.

## What may be absent

`near?.ink` is the ink of the pen, if there is one, and `None` if not. So the member is looked up in the type inside, and the result is wrapped again:

```pseudo | x?.f, for a value of type t in the Option before it. optionOf(t) is the prelude's Option of it.
chained(e, t, called):
    n <- code(e.field)
    x <- selected(e, variable(t, false),
        called)
    if x.mode = Invalid: return x
    s <- lookup(t, n)
    if s = none:
        if digits(n) /= none:
            return error(e.field,
                "element after ?.", n)
        return error(e.field,
            "added method after ?.", t, n)
    if not called and chosen(t, n,
            false) is Method:
        return error(e.field,
            "method after ?.", n)
    if isOption(x.type):
        return value(x.type)
    return value(optionOf(x.type))
```

A result that is an `Option` already is not wrapped twice. `x?.f.g` is not a chain: the second dot stands after an `Option`, and needs a `?.` too.

```pseudo | The type inside an Option. preludeKind(t) is "Option" or "Result" for these types of the prelude and those declared from them, and none for all others.
inOption(t):
    if preludeKind(t) /= "Option":
        return none
    v <- variant(t, "Some")
    return v.fields[0].typ

ownKind(t):
    if preludeKind(t) /= none: return ""
    what <- ""
    if variant(t, "Some") /= none and
            variant(t, "None") /= none:
        what <- "Option"
    else if variant(t, "Ok") /= none and
            variant(t, "Err") /= none:
        what <- "Result"
    if what = "": return ""
    return ", which is an enum of its "
        + "own, not the prelude's "
        + what + ": match on the value"
```

A `type Found ?int` is an `Option` too. An enum of the program that has a `Some` and a `None` is none, and `ownKind` puts that behind the message.

```pseudo | x ?? y: the value in x, or y.
coalesced(e):
    x <- valued(e.lhs, none)
    if x.mode = Invalid:
        expr(e.rhs, none)
        return x
    t <- inOption(x.type)
    if t = none:
        error(e.lhs, "no Option for ??",
            e.lhs, operand(x),
            ownKind(x.type))
        expr(e.rhs, none)
        return invalid()
    y <- valued(e.rhs,
        wanted(e.rhs, t, x.type))
    if y.mode = Invalid: return value(t)
    if isOption(y.type)
            and not identical(y.type, t)
            and assignable(y.type,
                x.type) = ok:
        return value(x.type)
    if assignable(y.type, t) /= ok
            and not (wholeFraction(y)
            and mayBeWhole(t)):
        error(e.rhs, "no default", e.rhs,
            operand(y), e.lhs, operand(x),
            t, x.type)
        return value(t)
    fit(y, t, e.rhs, "?? operand")
    return value(t)

wanted(e, t, whole):
    if e is ParenExpr:
        return wanted(e.inner, t, whole)
    if e is StmtExpr or MatchExpr:
        return firstGives(e, t, whole)
    w <- code(e)
    if w in ["None", ".None"]
            and variant(t, "None") = none
            or e is CallExpr
            and (startsWith(w, "Some(")
            or startsWith(w, ".Some(")):
        return whole
    return t
```

If `y` is an `Option` as well, the whole is one. That is how `a ?? b ?? 0` works, which [the parser reads](../exprs/operators.md) as `(a ?? b) ?? 0`. If `a` holds an `Option` itself, `??int`, a `y` of the type `?int` is the value in it, and one of the type `??int` is the whole.

So two types are possible for `y`, and a `None` has to be told which. `wanted` says: that of the whole, for `None` and `Some(…)`. An `if`, a block, a `loop` or a `match` has several values, and there the first one decides: [the chapter on their values](../stmts/values.md#two-types-to-choose-from) has `firstGives`.

```pseudo | x?, which leaves the function if x holds no value. void is the type without a value, errorType the interface error, and results are the types of the results of the function around, or none if they are not known yet or there is no function.
tried(e):
    x <- valued(e.value, none)
    if x.mode = Invalid: return x
    u <- under(x.type)
    v <- inOption(x.type)
    if v /= none:
        failure(e, x.type, none)
        return value(v)
    if preludeKind(x.type) = "Result":
        failure(e, x.type,
            errorOf(x.type))
        good <- variant(x.type, "Ok")
        return value(good.fields[0].typ)
    if u is Tuple and len(u.elems) >= 2
            and identical(
                u.elems[len(u.elems) - 1],
                errorType):
        failure(e, x.type, errorType)
        if len(u.elems) = 2:
            return value(u.elems[0])
        return value(Tuple(elems:
            u.elems[:len(u.elems) - 1]))
    if identical(x.type, errorType):
        failure(e, x.type, errorType)
        return Operand(mode: NoValue,
            type: basic(Invalid))
    return error(e, "nothing to try",
        x.type, ownKind(x.type))
```

`open(t)` is true while a type parameter in `t` is [[still to be found => 2.12]], so that nothing can be said yet.

`errors.new("a")?` has no value, so it can only be a statement of its own. The tuple is for functions with several results whose last is an error, `(int, error)`.

```pseudo | Whether the function around can return what x? would return. of is the type of x, and t that of the error, or none for a None.
failure(e, of, t):
    if results = none or open(of):
        return none
    if results = []:
        error(e, "try without a result")
        return none
    r <- results[len(results) - 1]
    if r = basic(Invalid) or open(r):
        return none
    if t = none:
        if inOption(r) = none:
            error(e, "try an Option", r)
        return none
    want <- errorOf(r)
    if want = none:
        if not identical(r, errorType):
            error(e, "try a Result", t, r)
            return none
        want <- r
    if assignable(t, want) /= ok:
        error(e, "another failure", t, r,
            want)

errorOf(t):
    if preludeKind(t) /= "Result":
        return none
    v <- variant(t, "Err")
    return v.fields[0].typ
```

{{check operands-says}}
| The program | What the checker says |
| --- | --- |
| `fn f(x: ?int) ?string { val y = x?; Some("a") }` | accepted |
| `fn f(x: ?int) int { x? }` | `? of an Option returns None from the function, which returns int, not an Option: match on the value, or give it a default with ??` |
| `fn f(x: ?int) { _ = x?; }` | `? returns the failure from the function, and this function returns nothing: match on the value, or give it a default with ??` |
| `fn f(x: Result<int, string>) Result<int, error> { val y = x?; Ok(y) }` | `? would return this string from the function, which returns Result<int, error>: its failure is a error` |
| `fn f(x: Result<int, string>) ?int { val y = x?; Some(y) }` | `? returns the string from the function, which returns Option<int>: it must return a Result or an error` |
| `enum Slot { None, Some(int) } fn f(x: Slot) int { x ?? 1 }` | `cannot use ?? on x (variable of type Slot): not an Option, which is an enum of its own, not the prelude's Option: match on the value` |
| `fn f(x: ?int, s: ?string) { _ = x ?? s; }` | `cannot use s (variable of type Option<string>) as the default of x (variable of type Option<int>): want int or Option<int>` |
| `fn f(x: ?int, c: bool) ?int { x ?? if c { Some(3) } else { None } }` | accepted |
| `fn f(x: ?int, c: bool) int { x ?? if c { 3 } else { 4 } }` | accepted |
| `fn f(x: ?int, c: bool) ?int { x ?? if c { Some(3) } else { 4 } }` | `cannot use 4 (untyped int constant) as Option<int> value in if value` |
| `fn f(x: ??int, y: ?int) ?int { x ?? y }` | accepted |
| `fn f(x: ?int) int { x ?? "a" }` | `cannot use "a" (untyped string constant) as the default of x (variable of type Option<int>): want int or Option<int>` |

## An element

```pseudo | x[i]. stored(e) is true if e is the node on the left side of the assignment that is looked at, of = and of += alike.
index(e):
    x <- expr(e.base, none)
    if x.mode = Invalid: return x
    if nothing(x, e.base):
        return invalid()
    if x.mode = TypeExpr:
        return error(e,
            "type in brackets")
    u <- coreOf(x.type)
    if u is MapType:
        k <- valued(e.index, u.key)
        fit(k, u.key, e.index, "map key")
        if not stored(e)
                and noZero(u.elem):
            error(e, "no value for a key",
                e, noValue(u.elem),
                e.base, e.index)
        return variable(u.elem, false)
    p <- u
    if u is Pointer: p <- under(u.elem)
    if u is not Slice and p is not Array
            and not isText(u)
            and not byteTexts(x.type):
        return error(e, "no elements",
            x.type)
    position(e.index)
    if u is Slice:
        return variable(u.elem, false)
    if u is Array:
        return part(u.elem, x.inParam)
    if p is Array:
        return variable(p.elem, false)
    return value(basic(U8))
```

Then come the questions that it asks:

```pseudo | An index or a bound of a slice. It has to be a whole number.
position(i):
    k <- valued(i, basic(Int))
    if k.mode = Invalid: return none
    if not kindIn(k.type, integers()):
        error(i, "position", k.type)
    else if k.const /= none
            and untyped(k.type):
        why <- fits(k.const, basic(Int))
        if why /= ok:
            error(i, "position too large",
                why)
```

```pseudo | Whether t is a text; whether t is a type parameter that may only be a text or a list of bytes; and the type under t, which for a type parameter with one type in its list is the one under that.
isText(u):
    return u is Basic
        and u.kind in texts()

byteTexts(t):
    if not param(t): return false
    ms <- members(unalias(t).constraint)
    return len(ms) > 0
        and all(under(m) is Basic
            and under(m).kind = String
            or under(m) is Slice
            and identical(under(m).elem,
                basic(U8)) for m in ms)

coreOf(t):
    if param(t):
        ms <- members(
            unalias(t).constraint)
        if len(ms) = 1:
            return under(ms[0])
    return under(t)
```

`xs[1.0]` is refused, though `val i: int = 1.0` is accepted. `position` compares a constant with `int` alone: the checker looks neither for a negative one nor for one beyond the end of an array. `xs[-1]` stops the program when it runs.

What comes out depends on where the element lies:

| Before the bracket | The operand | Why |
| --- | --- | --- |
| a list | `Variable` | the elements lie behind the list, whoever holds it. So a function may change the elements of a parameter |
| an array | `Variable`, `inParam` if the array is | the elements are a part of the array |
| a pointer to an array | `Variable` | what it points to can change |
| a text | `Value` of type `u8` | bytes of a text never change |
| a map | `Variable` | so that `m[k] = v` is allowed. [What else is](changing.md#what-has-a-place) is another matter |

Reading a missing key gives the [[zero value => 2.3]] of the element's type. Where there is none, `m[k]` can only be stored into, and only if it is the whole left side: `m[k].ink = 1` is refused with this message.

A call hands `called` to the node under it, and an index hands nothing on. In `b.items[0]()` the call calls an element, and `b.items` is a field like any other. Whoever forgets to reset the mark at the bracket takes the method `items`, if `b` has one as well.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = xs[1.0];` | `index must be an integer, not untyped float` |
| `_ = xs[-1];` | accepted |
| `_ = xs[1 << 70];` | `index 1180591620717411303424 overflows int` |
| `_ = pens[1];` | `cannot use 1 (untyped int constant) as string value in map key` |
| `val m: Map<string, *Pen> = {}; _ = m["a"];` | `m["a"]: *Pen has no zero value, so a missing key has no value; use m.get("a"), an Option` |
| `val m: Map<string, *Pen> = {}; m["a"] = q;` | accepted |
| `val m: Map<string, *Pen> = {}; (m["a"]) = q;` | accepted |
| `_ = n[1];` | `cannot index int` |

## A slice

```pseudo | x[a:b] and x[a:b:c]. e.isFull says that there are two colons.
slice(e):
    x <- valued(e.base, none)
    for i in [e.low, e.high, e.max]:
        if i /= none: position(i)
    if e.isFull and e.high = none
            and e.max /= none:
        return error(e,
            "slice without an end", e)
    if x.type = basic(Invalid):
        return invalid()
    if e.max /= none
            and kindIn(x.type, texts()):
        return error(e.max,
            "capacity of a text")
    if contains(code(e.base), "?."):
        v <- inOption(x.type)
        if v /= none
                and kindIn(v, texts()):
            return value(optionOf(
                basic(String)))
    u <- coreOf(x.type)
    if u is Slice or byteTexts(x.type):
        return value(x.type)
    if u is Array:
        if x.mode /= Variable:
            return error(e,
                "slice of a value",
                e.base)
        why <- inMap(e.base)
        if why /= none:
            error(e, "slice in a map",
                e.base, why)
            return value(
                Slice(elem: u.elem))
        why <- ofCopy(e.base)
        if why /= none:
            error(e, "slice in a map",
                e.base, why)
            return value(
                Slice(elem: u.elem))
        k <- inConstant(e.base)
        if k /= none:
            return error(e,
                "slice of a constant",
                e.base, k)
        return value(Slice(elem: u.elem))
    if u is Pointer
            and under(u.elem) is Array:
        return value(Slice(
            elem: under(u.elem).elem))
    if isText(u):
        return value(default(x.type))
    return error(e, "no slice", x.type)
```

A slice of an array shares its elements, so the array must be somewhere: the result of a call is nowhere. A part of a [[computed constant => 2.9]] is refused, for the slice could change it. `inConstant` finds the name of such a constant, and stands on [the page about changing](changing.md#constants-and-their-parts). An array that is a parameter may be sliced, as [its address may be taken](changing.md#taking-an-address), and then `a[:][0] = 9` changes it. The caller's array stays as it was.

The part with `?.` in it is for `x?.name[1:3]`. The slice of an `Option` of a text is one too. It is decided by the text of the base, and only for texts.

## x.(T)

```pseudo | The value of the type T in an interface. typeOf gives the type that is written.
asserted(e):
    x <- valued(e.value, none)
    t <- typeOf(e.typ)
    if x.mode = Invalid: return value(t)
    if param(x.type)
            or under(x.type)
            is not Interface:
        if under(x.type) is Union:
            return error(e,
                "asks a union", e.value,
                default(x.type))
        return error(e,
            "asks no interface", e.value,
            default(x.type))
    if t /= basic(Invalid)
            and not param(t)
            and under(t)
            is not Interface:
        why <- assignable(t, x.type)
        if why /= ok:
            error(e, "holds no such",
                local(x.type), local(t),
                why)
    return value(t)
```

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = thing.(int);` | accepted |
| `_ = errors.new("a").(int);` | `error holds no int: int does not implement error: missing method error` |
| `_ = either.(int);` | `either is of type int \| string, and .(T) finds out only what an interface holds; ask a union with match typeof(either)` |
| `_ = n.(int);` | `n is of type int, and .(T) finds out only what an interface holds` |

If the value does not have the type, the program stops. The older form `v.(type)` is refused with a message that names the new one.

## Why a dot decides so late

The parser could tell `fmt.println` from `p.x` if packages were written differently, and the tree could have four kinds of nodes. In Gloss a variable may be called `time` in a file that imports `time`, and which of the two is meant is known only after the scopes have been asked. So there is one node, and the checker decides. It writes its answer into [the tables](modes.md#down-and-up), and the next stage reads the mode of the base and asks nothing again.
