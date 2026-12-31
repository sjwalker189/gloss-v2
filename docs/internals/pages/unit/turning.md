title: Turning export data back into types
tab: Turning types back
search: How the importer of the Gloss compiler reads types and objects from export data, turns the structs of enums, unions and tuples back, restores names, defaults and private marks, and why a type is registered before its fields are read; with the words that the pseudocode takes from other chapters.
need: Required, with the page before.
chapter: 3.4
place: 2

{{dump unitsite found Shape | Circle, Rect | What the reader has when it has read the export data of the running program: the type `Shape`, an enum again.}}

What is written in the [chapter before](export.md) has to come back as the records that the checker of the *exporting* package had. Not every field: bodies are gone, and nobody asks for the order of the methods. But every question that the checker of an importing package asks has to have the same answer. That is also the test: the view of a package from its source, and from its export data.

## Types

```pseudo | Reading a type by its number, once for a file.
typeOf(r):
    return typeAt(r, whichType(r))

whichType(r):
    if boolOf(r):
        return Ref(derived: true,
                number: uintOf(r))
    return Ref(derived: false,
            number: refOf(r))

typeAt(r, w):
    n <- w.number
    made <- r.file.types
    if w.derived:
        n <- r.dict.derived[n]
    if n not in made:
        t <- readType(r, n)
        made[n] <- made[n] ?? t
    return made[n]

readType(from, n):
    r <- elementOf(from.file, Type, n,
            from.dict)
    kind <- codeOf(r, Types)
    if kind = TypeBasic:
        return basic(codeOf(r, Basics))
    if kind = TypeNamed:
        o <- objectAt(r.file, refOf(r))
        targs <- typesOf(r)
        if targs = []:
            return o.typ
        return instantiate(o.typ,
                constants(o.typ, targs))
    if kind = TypeTypeParam:
        i <- uintOf(r)
        return (r.dict.receivers
                + r.dict.tparams)[i]
    if kind = TypePointer:
        return Pointer(elem: typeOf(r))
    if kind = TypeSlice:
        return Slice(elem: typeOf(r))
    if kind = TypeArray:
        n <- uintOf(r)
        return Array(len: n,
                elem: typeOf(r))
    if kind = TypeGlossArrayOf:
        n <- typeOf(r)
        return Array(len: 0, lenOf: n,
                elem: typeOf(r))
    if kind = TypeMap:
        k <- typeOf(r)
        return MapType(key: k,
                elem: typeOf(r))
    if kind = TypeChan:
        d <- [Both, SendOnly,
                RecvOnly][uintOf(r)]
        return Chan(dir_: d,
                elem: typeOf(r))
    if kind = TypeSignature:
        return signature(r, none, [])
    if kind = TypeInterface:
        return interface(r)
    if kind = TypeUnion:
        ts <- []
        for i from 1 to uintOf(r):
            w <- boolOf(r)
            append Term(tilde: w,
                    typ: typeOf(r)) to ts
        return Interface(terms: ts)
    return turnBack(fields(r))

elementOf(f, section, n, dict):
    r <- read(f.data, section, n)
    r.file <- f
    r.dict <- dict
    return r

typesOf(r):
    return [typeOf(r) for i in
            upTo(uintOf(r))]

constants(t, targs):
    out <- []
    for i in upTo(size(targs)):
        k <- t.tparams[i].constOf
        a <- targs[i]
        if k /= none and a is Array:
            a <- ConstArg(typ: k,
                    value: a.len)
        append a to out
    return out
```

A type is asked for by a use, a bool and a number. For a derived type the number is a place in the dictionary of the object that is being read, `r.dict`, and that has the number of the element.

**An element is read once.** `made` has the types of a file. For derived types this is allowed too, because an element of a derived type belongs to one object only. The value is set by `made[n] ?? t`: while the type was read, a circle through a declared type may have come here a second time and entered one, and the first stays.

**Each code is the reverse of its writer**, and the fields are read in the order in which they stand. In a language that does not say in which order arguments are computed, take each into a variable: `Map` has the key first, then the element.

**A use of a generic type** gives an [[instance]], which `instantiate` makes [[as it does in the checker => 2.4]]. The arguments for const parameters come as arrays, `Array<M, 4>`, and `constants` makes numbers of them where the *declaration* has a const parameter. The compiler looks at the declaration and not at the mark, because a program can give an array as an ordinary argument.

A constraint's list of types, the code 10, is read as an interface with `terms`, and [the interface around it](#fields-and-signatures) takes them over.

## Structs that are none

```pseudo | What the fields of a struct say by their notes.
turnBack(fs):
    if fs = []:
        return Struct(fields: [])
    first <- fs[0].tag
    last <- fs[size(fs) - 1].tag
    if first = 'gloss:"variants"'
            and last = 'gloss:"enum"':
        vs <- fs[0].typ.elem.fields
        return Enum(variants:
                [variant(v) for v in vs])
    if first = 'gloss:"union"':
        return Union(hasNil: any(
                f.name = "Nil" for f
                in fs),
                members: [f.typ for f
                in fs[1:]
                if f.name /= "Nil"])
    if first = 'gloss:"tuple"':
        return Tuple(elems:
                [f.typ for f in fs])
    return Struct(fields: fs)

variant(v):
    p <- v.typ
    boxed <- p is Pointer
    if boxed:
        p <- p.elem
    if p is Tuple:
        return Variant(name: v.name,
                kind: TupleVariant,
                boxed: boxed, fields:
                [Var(typ: t) for t
                in p.elems])
    if p.fields = []:
        return Variant(name: v.name,
                kind: Unit)
    return Variant(name: v.name,
            kind: StructVariant,
            boxed: boxed,
            fields: p.fields)
```

The notes are enough to tell the four kinds apart. An enum has two of them, on the first and on the last field, and everything about the variants is in the type of the first. The slots are not looked at: the layout is made again when it is needed. A variant whose values are a pointer is boxed. Is `A(p: *int)` boxed then? No: its values are the tuple or struct with *one field* that is a pointer. Only the box itself stands there without a struct around it.

The struct of a union gives the members in their order, and the name `Nil` says that there was a `nil`.

This happens for *every* struct that is read, also inside other types, so no struct of a layout ever gets into the checker. If one does, the message about a wrong argument shows `struct {_ [0]struct {...`.

## Fields and signatures

```pseudo | Fields, places, signatures, interfaces, and the names of methods.
fields(r):
    out <- []
    for i from 1 to uintOf(r):
        pos <- posOf(r)
        p <- packageAt(r.file, refOf(r))
        name <- stringOf(r)
        typ <- typeOf(r)
        tag <- stringOf(r)
        within <- boolOf(r)
        pub <- isCapital(name)
                or starts(tag, 'gloss:"pub')
        shown <- name
        if pub and not isGoNamed(p.path)
                and not starts(tag,
                'gloss:"variant'):
            shown <- keptField(name)
        append Var(name: shown,
                goName: name,
                typ: typ, pkg: p,
                pos: pos,
                pub: pub, tag: tag,
                embedded: within) to out
    return out

posOf(r):
    if not boolOf(r):
        return none
    b <- read(r.file.data, PosBase,
            refOf(r))
    line <- uintOf(r)
    return Pos(file: stringOf(b),
            line: line, col: uintOf(r))

signature(r, recv, tparams):
    ps <- parameters(r)
    rs <- parameters(r)
    return Signature(params: ps,
            results: rs,
            variadic: boolOf(r),
            recv: recv, tparams: tparams)

parameters(r):
    return [parameter(r) for i in
            upTo(uintOf(r))]

parameter(r):
    pos <- posOf(r)
    p <- packageAt(r.file, refOf(r))
    name <- stringOf(r)
    return Var(name: name, typ: typeOf(r),
            pkg: p, pos: pos)

interface(r):
    out <- Interface()
    methods <- uintOf(r)
    rest <- uintOf(r)
    if methods = 0 and rest = 1:
        boolOf(r)
    for i from 1 to methods:
        pos <- posOf(r)
        p <- packageAt(r.file, refOf(r))
        name <- stringOf(r)
        s <- signature(r, none, [])
        append method(p, name, pos, s)
                to out.methods
    for i from 1 to rest:
        t <- typeOf(r)
        if t is Interface
                and t.terms /= []
                and t.methods = []:
            out.terms <- out.terms
                    + t.terms
        else:
            append t to out.embeddeds
    return out

methodNamed(name):
    if bare(name) /= name:
        return bare(name)
    return small(name)

bare(name):
    if ends(name, "~"):
        return name[:size(name) - 1]
    return name
```

A field with a capital letter is `pub`, and gets a small letter back. One that can have no capital, `_id`, has a note that begins with `gloss:"pub`. A name that ends in `_` keeps it, for `type_` is a common name of a field, and here the `_` is not the sign of a clash. The fields that hold a layout keep their names. The field's exported name is kept as `goName`, since the notes about names use it.

In an interface the embedded types come last. Lists of types are taken over into `terms`.

`methodNamed` takes the `~` away. A method that had none, and has a capital, gets the small form.

## An object

```pseudo | Reading an object. The type is entered in its package before its fields are read.
readObject(f, n, p, name, kind):
    dict <- readDict(f, n)
    r <- elementOf(f, Obj, n, dict)
    pos <- posOf(r)
    pub <- name in p.shown
            or (isCapital(name)
            and name not in p.private)
    if kind = ObjConst:
        t <- typeOf(r)
        return Const(name: name, typ: t,
                value: valueOf(r), pkg: p,
                pos: pos, pub: pub)
    if kind = ObjVar:
        return Var(name: name,
                typ: typeOf(r), pkg: p,
                pos: pos, pub: pub,
                fixed: name in p.fixed)
    called <- p.functions[name]
            ?? small(name)
    if kind = ObjOverload:
        fs <- []
        for i from 1 to uintOf(r):
            append objectAt(f,
                    refOf(r)) to fs
            uintOf(r)
        return OverloadSet(name: called,
                funcs: fs, pkg: p,
                pos: pos, pub: pub)
    if kind = ObjFunc:
        boolOf(r)
        ps <- tparams(r, dict.bounds)
        dict.tparams <- ps
        bound(r, ps, dict.bounds)
        return Func(name: called,
                goName: name, pkg: p,
                pos: pos, pub: pub,
                sig: signature(r, none,
                ps))
    o <- TypeName(name: name, pkg: p,
            pos: pos, pub: pub)
    p.objects[name] <- o
    ps <- tparams(r, dict.bounds)
    dict.tparams <- ps
    if kind = ObjAlias:
        bound(r, ps, dict.bounds)
        o.typ <- Alias(obj: o,
                tparams: ps)
        o.typ.rhs <- typeOf(r)
        return o
    o.typ <- Named(obj: o, tparams: ps)
    bound(r, ps, dict.bounds)
    o.typ.under <- typeOf(r)
    readMethods(r, o)
    nameMembers(p, o)
    return o
```

{{dump unitsite found Link in running/unit/rings.gl | next | A type that contains itself, as it is found.}}

**Look at the place of `p.objects[name] <- o`.** A `Link` has a field `next: ?*Link`. Reading the object leads to the struct, to the field, to `Option<*Link>`, and to a use of the object `Link`. This is the element that is being read. If it were not entered yet, it would be read again, and again. So a declared type is entered as soon as it has a name. For a moment there is a `Link` without a content in the hands of others, which is allowed because everyone keeps the record and nobody looks into it yet.

It is the same for the constraints: `bound` is called when all type parameters exist, for `<S ~List<E>, E any>`.

What must *not* be done in this moment is asking for something that depends on the content: whether `Link` is comparable, or whether it has a method. An importer that checks the arguments of an instance against the constraints while reading will sooner or later look at an empty type. The compiler leaves such tests out, since the exporting package was checked.

`pub` is false for a name in `private`. The name of a function is that in `functions`, if there is one, else the small form.

```pseudo | The dictionary, the type parameters and their constraints.
readDict(f, n):
    r <- read(f.data, ObjDict, n)
    d <- Dict(receivers: [], tparams: [])
    uintOf(r)
    first <- uintOf(r)
    second <- uintOf(r)
    d.receiverBounds <- [whichType(r)
            for i in upTo(first)]
    d.bounds <- [whichType(r)
            for i in upTo(second)]
    d.derived <- [refOf(r)
            for i in upTo(uintOf(r))]
    return d

tparams(r, bounds):
    out <- []
    for b in bounds:
        pos <- posOf(r)
        p <- packageAt(r.file, refOf(r))
        name, k <- cutAt(stringOf(r), "$")
        t <- TypeParam(obj: TypeName(
                name: name, pkg: p,
                pos: pos))
        if k = "int":
            t.constOf <- basic(Int)
        if k = "bool":
            t.constOf <- basic(Bool)
        append t to out
    return out

bound(r, ps, bounds):
    for i in upTo(size(ps)):
        ps[i].constraint
                <- typeAt(r, bounds[i])
```

The writer's order returns here: names from `Obj`, constraints from `ObjDict`. The four lists at the end of the dictionary are not read.

```pseudo | The methods, those inside and those that are functions.
readMethods(r, o):
    t <- o.typ
    for i from 1 to uintOf(r):
        pos <- posOf(r)
        p <- packageAt(r.file, refOf(r))
        name <- stringOf(r)
        tparams(r, r.dict.bounds)
        recv <- parameter(r)
        s <- signature(r, recv, [])
        posOf(r)
        append method(p, name, pos, s)
                to t.methods
    for i from 1 to uintOf(r):
        n <- refOf(r)
        d <- readDict(r.file, n)
        m <- elementOf(r.file, Obj, n, d)
        pos <- posOf(m)
        boolOf(m)
        p <- packageAt(m.file, refOf(m))
        name <- stringOf(m)
        tparams(m, d.receiverBounds)
        d.receivers <- t.tparams
        recv <- parameter(m)
        ps <- tparams(m, d.bounds)
        d.tparams <- ps
        bound(m, ps, d.bounds)
        s <- signature(m, recv, ps)
        append method(p, name, pos, s)
                to t.methods

method(p, name, pos, s):
    return Func(name: methodNamed(name),
            goName: name, pkg: p,
            pos: pos,
            pub: isCapital(name)
            or p = builtins(), sig: s)
```

For a method inside, the type parameters are read once more and thrown away, and the receiver and the signature use the numbers of the *type's* dictionary, so they get the type's own parameters. For a method outside there is a dictionary of its own. Its first parameters are those of the receiver, and `d.receivers <- t.tparams` puts the type's in their place. If new ones were made, `self: Ring<T>` would have a `T` that is not the `T` of `Ring`, and `r.items` in a body would not fit the result.

## The additional constants

```pseudo | Read when a package is imported, before any of its other objects.
readCarriers(p):
    for name in keys(p.unread):
        k, rest <- cutAt(name, "_")
        if k = "GlossPrivate":
            p.private[rest] <- true
        if k = "GlossPub":
            p.shown[rest] <- true
        if k = "GlossPrivateMember":
            p.hidden[rest] <- true
        if k = "GlossFixed":
            p.fixed[rest] <- true
        if k = "GlossOpen":
            append rest to p.open
        if k = "GlossOpaque":
            append rest to p.opaque
        if k = "GlossDeclared":
            d <- textOf(p, name)
            p.functions[rest] <- d
            alsoCalled(p, d, rest)
        if k = "GlossDeclaredMember":
            p.members[rest] <- textOf(p,
                    name)
        if k = "GlossDeclaredField":
            p.fields[rest] <- textOf(p,
                    name)
        if k = "GlossDeprecated":
            append Note(name: rest,
                    text: textOf(p, name))
                    to p.deprecated
    for name in keys(p.unread):
        markDefaults(p, name)

textOf(p, name):
    return valueText(lookup(p,
            name).value)
```

The constants of [the last chapter](names.md#what-has-no-place) are recognized by their names, up to the first `_`, and few have a value that is read. Their order matters: the marks have to be known before an object is read, because `readObject` asks for them. The defaults come second, because they change signatures, and that needs the function.

```pseudo | The names and the pub of methods and fields, when a type has been read.
nameMembers(p, o):
    u <- o.typ.under
    for m in o.typ.methods:
        nameMethod(p, o, m)
    if u is Interface:
        for m in u.methods:
            nameMethod(p, o, m)
    if u is Struct:
        for f in u.fields:
            nameField(p, [o.name], f)
    if u is Enum:
        for v in u.variants:
            for f in v.fields:
                nameField(p,
                        [o.name, v.name],
                        f)

nameMethod(p, o, m):
    own <- bare(m.goName)
    key <- joined([o.name, own])
    if key in p.hidden:
        m.pub <- false
    else if own in ["init", "main"]:
        m.pub <- true
    else if own = m.goName:
        m.name <- p.members[key] ?? m.name

nameField(p, parts, f):
    key <- joined(parts + [f.goName])
    if key in p.hidden:
        f.pub <- false
        f.name <- f.goName
    else:
        f.name <- p.fields[key] ?? f.name
```

A method that is private and has a capital in the file is found in `hidden`, and one that was declared in another spelling than the small form in `members`. A private field keeps its name with the capital: only then is it not found by mistake under the small one.

```pseudo | Which parameters have a default, which variant is a type's default, and which type parameters need a zero value.
markDefaults(p, name):
    k, rest <- cutAt(name, "_")
    if k = "GlossTypeDefault":
        o <- lookup(p, rest)
        if o.typ.under is Enum:
            o.defaultVariant
                    <- wholeNumber(
                    lookup(p, name).value)
    if k = "GlossNeedsZero":
        for line in linesOf(textOf(p,
                name)):
            if line /= "":
                markZero(p, wordsOf(line))
    if k not in ["GlossDefault",
            "GlossDefaultZero"]:
        return
    parts <- partsOf(rest)
    s <- none
    if size(parts) = 2:
        o <- lookup(p, parts[0])
        if o is Func:
            s <- o.sig
    else:
        o <- lookup(p, parts[0])
        for m in membersOf(o.typ):
            if parts[1] in [m.name,
                    bare(m.goName)]:
                s <- m.sig
    if s = none:
        return
    for v in s.params:
        if v.name
                = parts[size(parts) - 1]:
            zero <- k = "GlossDefaultZero"
            v.default
                    <- Default(zero: zero)

membersOf(t):
    if t.under is Interface:
        return t.under.methods
    return t.methods

partsOf(rest):
    if starts(rest, "GlossStatic_")
            or starts(rest, "GlossExt_"):
        return cutAtLast(rest, "·")
    if "·" in rest:
        return splitAt(rest, "·")
    return splitAt(rest, "_")

markZero(p, words):
    o <- lookup(p, words[0])
    ps <- if o is Func: o.sig.tparams
            else: o.typ.tparams
    if size(words) = 3:
        for m in o.typ.methods:
            if m.name = words[1]:
                ps <- m.sig.tparams
    i <- wholeOf(words[size(words) - 1])
    ps[i].needsZero <- true
```

A default only marks the parameter. The checker accepts a call without it. The value is taken by the [[writer of bodies => 3.5]], which puts a use of the constant or a call of the function there. The mark on `name` is made for one spelling of the type and the method, as the writer has it. `·` as the separator is tried first, because then a `_` belongs to a name.

For a [static function](../ref/carriers.md#where-the-parts-end) or an extension method the last part is the parameter, and all before it is the name of a function.

This loop reads every function with a default as soon as the package is imported. That breaks the rule of reading late, for a few functions. The compiler asks for the mark when it needs it.

## Words from elsewhere

{{check unitsite-words}}
| Word | What it gives | Where |
| --- | --- | --- |
| `size(l)`, `upTo(n)`, `larger(a, b)` | how many; the numbers from 0 to `n - 1`; the larger number | |
| `starts(s, t)`, `ends(s, t)`, `join(l, s)`, `upper(s)`, `lower(s)` | whether `s` begins or ends with `t`; the texts with `s` between them; in capitals; in small letters | |
| `trim(s)`, `linesOf(s)`, `wordsOf(s)` | without white space at the ends; cut at line breaks; at white space | |
| `cutAt(s, t)`, `cutAtLast(s, t)`, `splitAt(s, t)` | two texts, before and after the first `t`, and `s` and `none` if there is none; the same with the last `t`, as a list; all pieces | |
| `wholeOf(s)`, `keys(m)`, `sorted(m)` | the number that the digits say; the keys of a map, sorted; its values, sorted by key as bytes | |
| `begin(k)`, `finish(e)` | begins an element, and ends it | [3.1](../pkgbits/writing.md#the-calls) |
| `uint(e, n)`, `bool(e, b)`, `string(e, s)`, `code(e, c)`, `value(e, v)`, `ref(e, k, n)` | append a field; `value` a constant with its codes | [3.1](../pkgbits/container.md) |
| `openData(b)`, `read(d, k, n)` | the container; the element `n` of the section `k`, to be read from the front | [3.1](../pkgbits/container.md) |
| `uintOf(r)`, `boolOf(r)`, `stringOf(r)`, `codeOf(r, T)`, `valueOf(r)`, `refOf(r)` | the next field; `T` is the table of the code, `refOf` gives the number without the section | [3.1](../pkgbits/container.md) |
| `inDir(d, f)` | `f` in the folder `d`, unless it begins with `/` | |
| `bytesFor(p)`, `canImport(p)` | the bytes of the file that `fileFor` finds for the path; whether there is one | [the page before](finding.md#which-file) |
| `basic(K)`, `void()` | the one record of a basic type; the empty struct | [[2.1]] |
| `universe(n)`, `builtins()`, `unsafe()`, `predeclared(p, n)` | the object of a predeclared name; the packages without a file; a type of one of them | [[2.2]] |
| `under(t)`, `instantiate(t, l)`, `hasTypeParams(t)` | the type under `t`; the instance; whether a type parameter is in it | [[2.4]] |
| `identical(a, b)`, `isComparable(t)`, `isUntyped(t)` | whether two types are one; whether `t` has `==`; whether it is that of an untyped constant | [[2.3]] |
| `placeOf(t, l)` | the place of a type parameter in the list | |
| `exact(f, s)`, `asKind(v, t)`, `memberFor(c, t, v)` | a constant from its text; the constant in the form of the type `t`; the type in the list of a constraint that a literal becomes, else `t` | [[2.9]] |
| `valueText(v)`, `wholeNumber(v)` | the text or the number that a constant is | [[2.9]] |
| `isBase(p)`, `isCore(p)`, `isGoNamed(p)`, `isLegacy(p)`, `isRuntime(p)` | what the path of a package says | [R.6](../ref/path-rules.md) |

## Cost, and what can wait

Everything is read once, so the cost is that of the objects that are asked for and of all that they lead to. A type with many methods is read as a whole. The compiler reads methods with the type too, but only their names when they are looked for.

A first version needs neither `ObjOverload`, `TypeChan` and const parameters nor `GlossOpaque_`, `GlossDeprecated_` and `GlossNeedsZero_`: without them it accepts more programs than it should. Without `GlossPrivate_` it accepts uses of private names. Without `GlossDefault_` it refuses good programs.

## Testing your own

1. **Against yourself.** Write each package of the library, read it, and compare what you read with the records from the source. This is the most useful test, and it needs no other compiler. Compare by a text that has one line for each object, field, method and mark, with names of other packages in full. Not equal, and rightly so: places in other packages' files, the order of methods, names of the parameters in function types, and `()`.
2. **Against the compiler, by bytes.** `glossc -p P -importcfg c -o x.a files` with a front end alone gives the bytes that [the last chapter](export.md) describes. The site's check does it for all {{m unitsite.packages}} packages of the library and the compiler, for packages written for the hard cases, and for {{m unitsite.random}} made at random. The package at random is short and about *one* thing: slots, generics, names or defaults. That found more than long ones about everything.
3. **Against the archives.** Read the export data that the *back end* has written. It has stubs in few places, objects of other packages, and elements in another order. Your reader has to give the same as for its own files.
4. **The compiler as the reader.** Put your export data into an archive, with the header that [the page before](finding.md#which-part-of-the-file) shows, and have a package checked that imports it. The site's check gives the compiler's importer such archives, and compares what it finds with what the pseudocode finds. Choose packages that name no type of another package: [the compiler follows no stubs](finding.md#one-object-for-a-name). To go on and *compile* the importing package takes the bodies and the `ObjExt` of [[3.42]].
5. **Is every line needed?** Leave out one step of your reader at a time, or turn a condition round, and run the tests. If they pass, either the step is not needed or a test is missing. This is how the pseudocode on these pages was made short: {{m unitsite.steps}} steps and questions, and each shows in at least one package.
