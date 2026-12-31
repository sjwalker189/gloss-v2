title: Names in export data
tab: Exported names
search: How Gloss names become names in the export data and in the symbols of the linker, how the capital letter says what is pub, and the constants and functions that the compiler adds to a package for defaults, private names, opaque types and all else that the format has no place for.
need: Required, if your compiler reads or writes Gloss's own files. A format of your own can have a bit for pub and a field for a default, and then nothing of this page is needed.
chapter: 3.3
place: 3

{{check unitsite-names}}
| Declared | In the export data |
| --- | --- |
| `pub fn area() int { 1 }` | `Area` |
| `fn area() int { 1 }` | `area` |
| `pub fn readURL() {}` | `ReadURL` |
| `pub struct Shape {} pub fn shape() int { 1 }` | `Shape` `Shape_` |
| `pub fn listen(port: int = 80) {}` | `GlossDefault_Listen_port = 80` `Listen` |

The format is Go's, and in Go a name can be used from outside if it begins with a capital letter. Gloss has the word `pub`, and small letters for functions. The back end, reflection and the linker look at the letter. So the compiler writes the names of what is `pub` with a capital, and the importer turns them back.

Go has no default values, no `opaque` and no static functions either. For these the package gets additional objects whose names say what they are about. [Reference R.8](../ref/carriers.md) has the table of all of them, with samples. This page has the rules by which they are made. [At the end of the page](#seen-from-another-package) is what comes of them in the package that imports.

## The spelling

Words that this page takes from elsewhere:

{{check unitsite-words}}
| Word | What it gives | Where |
| --- | --- | --- |
| `starts(s, t)`, `join(l, s)`, `upper(s)`, `lower(s)` | whether `s` begins with `t`; the texts with `s` between them; in capitals; in small letters | |
| `sorted(m)` | the values of a map, sorted by key as bytes | |
| `isBase(p)`, `isCore(p)`, `isGoNamed(p)`, `isLegacy(p)`, `isRuntime(p)` | what the path of a package says. `isCore` is true for `gloss/prelude` and `internal/core` and for no other | [R.6](../ref/path-rules.md) |
| `hasTypeParams(t)`, `isUntyped(t)` | whether a type parameter is in it; whether it is the type of an untyped constant | [[2.4]], [[2.3]] |
| `exact(f, s)` | a constant from its form and its text | [[2.9]] |
| `asKind(v, t)` | the constant in the form of the type `t`: for a float type a whole number becomes the fraction n/1, for a whole type a fraction n/1 becomes the whole number. All else stays | [[2.9]] |
| `typeOfValue(v)` | the type of a constant by its form alone: `bool`, `string`, `f64` for all that is not a whole number, and for a whole one `uint`, or `int` if it is negative | |
| `typeAlone(t, v)` | the type that a constant `v` of the type `t` has where nothing else decides: `t`, or for an untyped one its [[default type => 2.9]], and none if `v` is too large for that | [[2.9]] |

```pseudo | Names of fields and of methods. main and init keep theirs, since the runtime calls them by it.
capital(name, pub):
    if not pub or name in ["main", "init"]
            or name = "" or name[0] < "a"
            or name[0] > "z":
        return name
    return upper(name[0]) + name[1:]

fieldName(f):
    return capital(f.name, f.pub)

methodName(m):
    if isBase(m.pkg.path):
        return m.name
    if isCapital(m.name)
            and not isGoNamed(m.pkg.path)
            and not starts(m.name,
            "Gloss_"):
        return m.name + "~"
    return capital(m.name, m.pub)

isCapital(name):
    return name /= "" and name[0] >= "A"
            and name[0] <= "Z"

hasNoCapital(name):
    return not isCapital(name)
            and (name[0] < "a"
            or name[0] > "z")

packageOf(m):
    if m.pub and hasNoCapital(m.name):
        return none
    return m.pkg
```

Three things follow. A name that begins with `_` or with a letter outside `a` to `z`, such as `_id` or `été`, stays as it is, and so its first letter does not say that it is `pub`. Something else has to. A field says it in its [note](turning.md#fields-and-signatures), and an object in a constant `GlossPub_`. A method is written with the package `builtin` instead of its own, `packageOf`. The back end takes a name without a capital for one of its package only, so `_put` of `kit` would not be the `_put` that a type of another package has. With `builtin` it is one name in all packages. A method that is written with a capital, `fn String(self)`, gets a `~` behind the name, except in packages whose names are [as in Go](../ref/path-rules.md). Without the mark `String` and `string` would be the same method. And in packages of the base layer the names of *methods* are not changed. Those of functions, variables and fields get their capital there too.

```pseudo | Names of objects: of methods written as functions, of types, and of all others.
locals <- []

nameOf(o):
    if o is Func and o.of /= none:
        n <- o.of.obj.name
        if o.sig.recv.typ is Pointer:
            n <- "(*" + n + ")"
        return n + "." + aloneName(o)
    if o is TypeName:
        if o.pkg /= none
                and o.pkg.path
                = "gloss/std/c":
            return capital(o.name, o.pub)
        if o.local and o.pkg /= none:
            append o to locals
            return o.name + "·"
                    + size(locals)
        return o.name
    n <- capital(o.name, o.pub)
    if isType(n):
        return n + "_"
    return n

aloneName(m):
    return capital(m.name, m.pub)

isType(name):
    return any(o is TypeName
            and o.name = name
            for o in package.objects)
```

A type and a function can have the same name but for the first letter, `Shape` and `shape`. If the exported name of an object is that of a type, it gets a `_` at the end. Types keep their names, `pub` or not. In `gloss/std/c`, `int` and others are types with small letters, and are exported like functions.

A type declared inside a function gets a number, `Node·1`, in the order in which these names are first needed. The `·` is a letter that no name of a program can contain.

**In the linker** the symbol of an object is the path of the package, a dot and this name: `main.Area`. For a method it is `main.Shape.Area`, or `main.(*Shape).Grow`. The [[back end => 3.19]] puts them together.

```pseudo | Back again: what a name becomes if nothing else is said, and names of several parts.
small(name):
    n <- name
    if n[size(n) - 1] = "_":
        n <- n[:size(n) - 1]
    i <- 0
    while i < size(n)
            and isCapital(n[i:]):
        i <- i + 1
    if i > 1 and i < size(n)
            and n[i] >= "a"
            and n[i] <= "z":
        i <- i - 1
    return lower(n[:i]) + n[i:]

joined(parts):
    dot <- any("_" in p for p in parts)
    return join(parts,
            if dot: "·" else: "_")
```

`small` is not the reverse of `capital` for every name. `ReadURL` becomes `readURL`, and `URLOf` becomes `urlOf`: of several capitals in front, the last one belongs to the next word if a small letter follows. But `URL` becomes `url`, and `Type_` becomes `type`. If a program has declared `pub fn URL()` or `pub fn type_()`, a text has to say so.

## What has no place

```pseudo | The additional objects are made before anything is written.
added <- {}

addCarriers(p):
    package <- p
    for o in p.objects:
        added[o.name] <- o
    for o in p.objects:
        carryDefaults(o)
    carryZeroNeeds(p)
    carryNames(p)
    for n in p.open:
        add("GlossOpen_" + n, none)
    for n in p.opaque:
        add("GlossOpaque_" + n, none)
    for n in p.cores:
        addText("GlossCore_" + n.name,
                n.text, none)
    for n in p.deprecated:
        addText("GlossDeprecated_"
                + n.name, n.text, none)
    p.objects <- sorted(added)

carry(name, o):
    added[name] <- o with name: name,
            pkg: package, pub: true

add(name, pos):
    carry(name, Const(typ: basic(Bool),
            value: exact("bool", "true"),
            pos: pos))

addText(name, text, pos):
    carry(name, Const(typ: basic(String),
            value: exact("text", text),
            pos: pos))
```

There are two forms. A constant with a name that says it all, such as `GlossPrivate_Hidden`, has the value true. Where a text is needed, it is the value.

{{check unitsite-names}}
| Declared | In the export data |
| --- | --- |
| `struct Hidden {}` | `GlossPrivate_Hidden = true` `Hidden` |
| `pub fn URL() {}` | `GlossDeclared_URL = "URL"` `URL` |
| `pub fn _id() {}` | `GlossPub__id = true` `_id` |
| `pub struct Page { pub url: string, pub HTML: string }` | `GlossDeclaredField_Page_HTML = "HTML"` `Page` |
| `pub opaque struct Id { n: int }` | `GlossOpaque_Id = true` `Id` |
| `pub type Found ?int;` | `Found` `GlossCore_Found = "Option"` |
| `@deprecated("use b") pub fn a() {}` | `GlossDeprecated_a = "use b"` `A` |
| `pub const Limit = f(); fn f() int { 4 }` | `GlossFixed_Limit = true` `Limit` `f` |

### Defaults

`n: int = 4` in a parameter is filled in where the call is, so the caller's package has to know the 4. A constant `GlossDefault_Listen_port` of the type and with the value of the default is all that is needed. If the expression is no constant, as in `size: int = os.pageSize()`, a *function* of this name is added that returns it. The call then calls this function first. It is compiled like any other function.

```pseudo | The objects for defaults of functions, methods, types and fields.
carryDefaults(o):
    if o is Func and not starts(o.name,
            "GlossIfaceDefault_"):
        ofParams([nameOf(o)], o)
    if o is not TypeName
            or o.typ is Alias:
        return
    t <- o.typ
    for m in t.methods:
        ofParams([o.name,
                capital(m.name, m.pub)],
                m)
    if o.defaultVariant /= none:
        n <- exact("whole",
                "" + o.defaultVariant)
        carry("GlossTypeDefault_"
                + o.name,
                Const(typ: basic(Int),
                value: n, pos: o.pos))
    if o.default /= none:
        carry("GlossTypeDefault_"
                + o.name,
                holder(o.default, t,
                o.pos))
    if t.under is Interface:
        for m in t.under.methods:
            ofParams([o.name, m.name], m)
    if t.under is Struct:
        for f in t.under.fields:
            ofField([o.name, f.name], f)

ofParams(parts, f):
    for v in f.sig.params:
        d <- v.default
        if d /= none:
            name <- joined(parts
                    + [v.name])
            pos <- f.pos
            if f.sig.recv = none
                    and size(parts) = 2:
                pos <- d.pos
            if d.zero:
                add("GlossDefaultZero_"
                        + name, pos)
            else:
                ofDefault("GlossDefault_"
                        + name, d, v.typ,
                        pos)

ofField(parts, f):
    if f.default /= none
            and not f.default.zero:
        ofDefault("GlossFieldDefault_"
                + joined(parts),
                f.default, f.typ, f.pos)

ofDefault(name, d, t, pos):
    own <- carriedType(d, t)
    if own /= none:
        carry(name, holder(d, own, pos))
```

```pseudo | A constant if there can be one, else a function without parameters.
holder(d, t, pos):
    if d.value /= none
            and under(t) is Basic:
        return Const(typ: t, pos: pos,
                value: asKind(d.value, t))
    r <- Var(typ: t, pkg: package,
            pos: pos)
    return Func(pos: pos,
            sig: Signature(results: [r]))

carriedType(d, t):
    if not hasTypeParams(t):
        return t
    own <- d.typ
    if d.value /= none:
        own <- typeOfValue(d.value)
        if under(t) is Union:
            own <- typeAlone(d.typ,
                    d.value) ?? own
    if isUntyped(own)
            or hasTypeParams(own):
        return none
    return own
```

`asKind` gives the constant the form that belongs to the type: the `1` of `x: f64 = 1` becomes a fraction, as [[2.9]] has it.

A default whose type has a type parameter cannot be a constant of this type, since the constant is no part of the generic object. `carriedType` then looks for a type without one. For an expression that is not constant it is the expression's own. For a constant it is that of the value: `a: T = 1` with `<T ~int>` is written as a `uint`, and `-1` as an `int`. If the parameter's type is a union, it is the type that the constant has alone: for `a: T | string = 1` an `int`. The file does not say of which member the default is, for this depends on the call. `real` with `a: f64 | T = 1` takes an `int` if `T` is `int`, and an `f64` if `T` is `string`. So the caller's compiler [chooses the member](../consts/taking.md#which-member-of-a-union), when it knows `T`, as it would for the literal. If the type that was found is open, nothing is written.

`GlossDefaultZero_` is for the default `T()`, the zero value of a type parameter. There is no value to give along: the caller's compiler knows what `T` is, and writes its zero value.

{{check unitsite-names}}
| Declared | In the export data |
| --- | --- |
| `pub fn f(max_width: int = 80) {}` | `GlossDefault_F·max_width = 80` `F` |
| `pub fn f(l: List<int> = [1]) {}` | `GlossDefault_F_l` `F` |
| `pub fn f(n: ?int = None) {}` | `GlossDefault_F_n` `F` |
| `pub fn f<T ~int>(a: T = 1) {}` | `GlossDefault_F_a = 1` `F` |
| `pub fn f<T>(a: T \| u8 = 1) {}` | `GlossDefault_F_a = 1` `F` |
| `pub fn f<T>(a: T = T()) {}` | `GlossDefaultZero_F_a = true` `F` |
| `pub struct S { pub size: int = 4 }` | `GlossFieldDefault_S_size = 4` `S` |
| `pub enum E { A, @default B }` | `E` `GlossTypeDefault_E = 1` |

### Zero values

```pseudo | One text for the package: a line for each type parameter whose zero value a function needs.
carryZeroNeeds(p):
    text <- ""
    for o in p.objects:
        if o is Func:
            text <- text
                    + needs(nameOf(o),
                    o.sig.tparams)
        if o is TypeName
                and o.typ is Named:
            for m in o.typ.methods:
                text <- text + needs(
                        nameOf(o) + " "
                        + m.name,
                        m.sig.tparams)
    if text /= "":
        addText("GlossNeedsZero_", text,
                none)

needs(name, ps):
    s <- ""
    for i in upTo(size(ps)):
        if ps[i].needsZero:
            s <- s + name + " " + i + "\n"
    return s
```

`fn first<T>(l: List<T>) T` may have a body that needs a `T` out of nothing, and then it cannot be called with a type that has no zero value, such as `*Node`. The checker finds out from the body, which an importer does not have. The line has the name of the function, for a method also the method's, and the number of the parameter.

### Private and declared names

```pseudo | Which objects need a note about their name.
carryNames(p):
    if isBase(p.path)
            or isRuntime(p.path):
        return
    own <- starts(p.path, "gloss/")
            or not isLegacy(p.path)
    said <- own and not isCore(p.path)
    for o in p.objects:
        if o is Var and o.fixed:
            add("GlossFixed_" + capital(
                    o.name, o.pub), o.pos)
        if not o.pub and isCapital(o.name)
                and not (o is Func
                and isTest(o)):
            add("GlossPrivate_" + o.name,
                    o.pos)
        if o.pub
                and hasNoCapital(o.name):
            add("GlossPub_" + o.name,
                    o.pos)
        if own and o.pub
                and unsaid(o.name)
                and not isMade(o.name)
                and (o is Func
                or o is OverloadSet):
            addText("GlossDeclared_"
                    + nameOf(o), o.name,
                    o.pos)
        if own and o is TypeName
                and o.typ is Named:
            carryMembers(o, said)

isTest(o):
    return ends(o.pos.file, "_test.gl")
            and any(starts(o.name, w)
            for w in ["Test", "Benchmark",
            "Fuzz", "Example"])

isMade(name):
    return any(starts(name, "Gloss" + w)
            for w in ["_", "Static_",
            "Ext_", "IfaceDefault_"])

unsaid(name):
    return small(capital(name, true))
            /= name
```

A type is written with a capital letter whether it is `pub` or not, and so are functions such as `fn TestArea()`. For what is not `pub` and has a capital, `GlossPrivate_` says so. The test functions of test files are left out, because the command for tests calls them from a package of its own.

If the name is `pub`, but `small` would not give the declared name back, `GlossDeclared_` has it. Functions that got their name from the compiler, `isMade`, are asked for by it and need no text.

```pseudo | The same for methods and fields of a type.
carryMembers(o, said):
    n <- o.name
    u <- o.typ.under
    for m in o.typ.methods:
        if not m.pub:
            hide([n, m.name], o)
        else if said and unsaid(m.name)
                and (not isCapital(m.name)
                or size(
                m.sig.tparams) > 0):
            say("Member", [n], m.name,
                    capital(m.name, true),
                    o)
    if u is Interface and said:
        for m in u.methods:
            if unsaid(m.name)
                    and not isCapital(
                    m.name):
                say("Member", [n], m.name,
                        capital(m.name,
                        true), o)
    if u is Struct:
        for f in u.fields:
            if not f.pub
                    and not f.embedded:
                hide([n, f.name], o)
            if said and f.pub:
                sayField([n], f, o)
    if u is Enum and said:
        for v in u.variants:
            for f in v.fields:
                sayField([n, v.name], f,
                        o)

hide(parts, o):
    m <- parts[1]
    if isCapital(m) or m in ["init",
            "main"]:
        add("GlossPrivateMember_"
                + joined(parts), o.pos)

say(what, parts, name, shown, o):
    addText("GlossDeclared" + what + "_"
            + joined(parts + [shown]),
            name, o.pos)

sayField(parts, f, o):
    e <- fieldName(f)
    if isCapital(e)
            and keptField(e) /= f.name:
        say("Field", parts, f.name, e, o)

keptField(e):
    if e[size(e) - 1] = "_":
        return small(e) + "_"
    return small(e)
```

A field is named with its type, and the field of a variant with type and variant: `GlossDeclaredField_Shape_Circle_R`. Methods with a capital have the `~` and need no text.

[Which packages](../ref/carriers.md#which-packages-write-them) write which of these is decided at the beginning of `carryNames`, by the [path](../ref/path-rules.md).

## Why not change the format

The names look like a detour. A field "is pub" in `Obj` would be shorter. What spoke for them: the back end and reflection use the capital anyway, and any program that reads Go's format reads these files. A new kind of note needs no new version of the format, and a compiler that does not know it leaves it alone. The price is paid by the reader, who has to look through all names of a package when it is imported. It is also paid in mistakes: a name with a `_`, a name without a small form and two names that become one are cases that a bit does not have. The compiler had eight mistakes of this kind until these pages were compared with it. In one of them a private field `URL` was used from outside as `url`, because the reader asked for the mark of `Url`.

A first version for its own files should have fields, and use this page as the list of what they must say.

## Seen from another package

Each row is a package `kit` and a package that imports it. In all of them the name in the file is not enough to know what is right:

{{check unitsite-seen}}
| In `kit` | In the other package | What the compiler says |
| --- | --- | --- |
| `pub fn _id() int { 4 }` | `fn f() int { kit._id() }` | accepted |
| `pub fn type_() int { 4 }` | `fn f() int { kit.type_() }` | accepted |
| `pub struct Page { URL: string }` | `fn f(p: kit.Page) string { p.url }` | `url is a private field of kit.Page` |
| `fn one(n: int) int { n } fn two(s: string) int { 2 } fn Size = { one, two };` | `fn f() int { kit.size(3) }` | `size is not pub in package kit` |
| `pub fn unit() Result<int, ()> { Err(()) }` | `fn f() { val r: Result<int, ()> = kit.unit(); _ = r; }` | accepted |
