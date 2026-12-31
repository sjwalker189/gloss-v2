title: Reading the unit
tab: Reading a unit
chapter: 3.19
place: 1
need: Required. Position bases and linknames can wait.
search: How the Gloss back end reads a unit. Opening elements, the caches for position bases, packages and types, how an object is found by its symbol and read when it is wanted, how declared types refer to themselves, the public and private roots, extensions of objects, export data of imported packages, and the queue of bodies, with pseudocode that is run.

The front end hands over [one file](../pkgbits/container.md) with everything: types, objects, bodies, and references between them. The back end has to make its own data of it. Two things make this more than a loop over the file. Declarations refer to each other in circles, as in `struct Node { next: ?*Node }`. And most of what a file offers is never wanted: a program that calls `fmt.println` does not need all of `fmt`.

So nothing is read in the order of the file. Reading starts at a root, and whatever it refers to is read at that moment, once, and kept.

{{table reading-cost}}

`main.gl` is the running program, compiled for Linux on arm64. The bytes are without the name of the folder in which the source lies, which is in the unit too. Most elements that it opens are not its own: they are the types behind `fmt.println` and its arguments, and theirs. The last two columns count what the pseudocode below made and did.

## What the reader keeps

| Record | Fields |
| --- | --- |
| `Unit` | `path`, `file`, and three lists as long as their sections: `bases`, `packages`, `types`. An item is `none` until it is read |
| `At` | where a body or an object is: `unit`, `index`, for a body also `dict` and `method` |
| a reader `r` | `unit`, its place in the element, and `dict`, the [[dictionary => 3.21]] of the object that is being read. For a body also `func`, `locals`, `captured`, `temps`, `closures` and `dictParam` |
| a symbol | `pkg`, `name`, `def`, the node that is declared under it, and `reader`, an `At` |

**The symbol is the identity.** There is [one symbol](../nodes/tree.md) for a package and a name, in the whole compile. Two units that both mention `fmt.println` come to one symbol, and the second finds in `def` what the first has read.

The notation is that of [the chapter before](typing.md#how-to-read-the-steps). `r.dict` is never `none` for an object: one without type parameters has an empty dictionary.

## What is there before

Three packages are filled before the first byte is read, for a unit names what is in them and no file has it.

| Package | What its symbols have in `def` |
| --- | --- |
| `builtin` | a `TYPE` for each [type that is built in](../ref/unit-codes.md#the-basic-types), without a `class`, which only those of a file have, and a `NAME` with `builtin` for each function: `len` has `LEN`, `append` has `APPEND` |
| `unsafe` | the type `Pointer`, and `Add`, `Slice`, `SliceData`, `String` and `StringData` with `UNSAFEADD`, `UNSAFESLICE`, `UNSAFESLICEDATA`, `UNSAFESTRING` and `UNSAFESTRINGDATA` |
| `go.runtime` | a `NAME` of the class `PFUNC` with its type, for [each function of the runtime that the compiler calls](../ref/runtime-calls.md) |

The reader adds fields to [`now`](typing.md#how-to-read-the-steps): `unit`, the unit itself, three lists that are empty at first, `funcs` for the result, `bodies` and `dicts` for what is still to do, and the number `inits`, which is 0. The two chapters after this one add lists that are empty at first too: `instances`, `compiled` and `tables`, and `wanted`, `present`, `wantedValues` and `wrappers`.

These words come from elsewhere:

{{check reading-words}}
| Word | What it gives |
| --- | --- |
| `openFile(data)` | [the container](../pkgbits/container.md) with its table of elements |
| `sizeIn(f, s)` | how many elements the section `s` has |
| `open(u, s, i)` | a reader at the fields of an element, after its references; its `dict` is empty |
| `finish(r)` | stops the compiler unless the reader is at the end of its element |
| `leave(r)` | puts the reader at the end |
| `bool`, `uint`, `int`, `string` | [the next value](../pkgbits/container.md), a text by its reference |
| `ref(r, s)` | the next reference, which must be to the section `s`: the number of an element |
| `code(r, g)` | the next code, as its name in [the group](../ref/unit-codes.md) `g` |
| `constant(r, t)` | the next constant, `rounded` to the type |
| `run(name, ...)` | calls the procedure of this name |
| `take(l)` | takes the last item out of a list |
| `empty(n)`, `upTo(n)` | a list of `n` times `none`, and of the numbers from 0 to `n - 1` |
| `text(n)` | a number in decimal digits |
| `package(path)` | the one package with this path |
| `symbolIn(p, name)`, `symbol(path, name)` | the one symbol of this name in a package |
| `isExported(name)` | whether the name begins with [a capital letter](../backtypes/types.md#names-and-packages) |
| `inTree(name)` | the name of a file, with the root of the tree in it |
| `basicNumber(n)` | [a type that is built in](../ref/unit-codes.md), by its number |
| `linkText(t)` | [the text for symbols](../backtypes/identity.md#three-texts-of-a-type) of a type |
| `prefixOf(p)` | [the prefix](../backtypes/types.md#names-and-packages) of a package |
| `isPointerEnum(fields)` | whether they are [such an enum](../backtypes/pointers.md#an-enum-that-is-one-pointer) |
| `mangled(s, dict)` | the symbol of an instance, from that of the generic object: [see below](#objects), [[in 3.21 => 3.21]] |
| `dictionary(...)`, `isInstance(dict)`, `shapedSignature`, `instance`, `shapeLater`, `ownInstance` | the work on generic objects, [[in 3.21 => 3.21]]. Without type arguments `mangled` gives `s`, `dictionary` an empty one and `isInstance` `false`, and the others are not called |
| `instancesOf(r)` | [reads the rest](../shapes/single.md#instances-of-an-imported-package) of the second element of `Meta` |
| `noteType` | remembers a type for [the functions around its methods](../wrappers/methods.md). Without it the trees are the same |

## The start

```pseudo | The whole work, from the bytes to the functions to compile.
readUnit(path, data, imports):
    for i in imports:
        readPublicRoot(newUnit(i.path,
            i.data), true)
    now.unit <- newUnit(path, data)
    readPublicRoot(now.unit, false)
    readPrivateRoot(now.unit)
    readBodies()
    return now.funcs

newUnit(path, data):
    f <- openFile(data)
    return Unit(path: path, file: f,
        bases: empty(sizeIn(f, PosBase)),
        packages: empty(sizeIn(f, Pkg)),
        types: empty(sizeIn(f, Type)))

readPublicRoot(u, imported):
    r <- open(u, Meta, 0)
    must(packageRef(r).path = u.path)
    for i from 1 to uint(r):
        index <- ref(r, Obj)
        must(uint(r) = 0)
        s, kind <- nameOf(u, index)
        if kind /= "ObjStub":
            s.reader <- At(unit: u,
                index: index)
    finish(r)
    if imported:
        r <- open(u, Meta, 1)
        if bool(r):
            s <- symbol(u.path,
                ".inittask")
            s.def <- NAME(sym: s,
                class: PEXTERN)
        instancesOf(r)

nameOf(u, index):
    r <- open(u, Name, index)
    s <- qualifiedIdent(r)
    kind <- code(r, Objects)
    finish(r)
    return s, kind
```

1. Every imported package comes first. Only the public root of its export data is read, and it says where each object is. Nothing else is touched.
2. The public root of the unit does the same for its own objects.
3. The private root names what must be compiled: the [initialization](bodies.md#package-initialization), and all functions and variables.
4. The bodies that were met on the way are read, until there are none left.

If several packages have an object, the last one gives its place. Their copies are equal, so another order gives the same trees. `imports` has the prelude, whose path is `gloss/prelude`, then `internal/core`, and then the packages of the unit's section `Pkg` in its order, each if it has export data. An object can be in the file of a package that only uses it, for [[export data are complete => 3.42]].

An object of another package that the unit only names has the code `ObjStub`, and is no place to read it from.

The second element of `Meta` is the private root in a unit, and something else in export data. There its first value says whether the package has to be [[initialized => 3.41]]. Two lists follow it: how many bodies, with a path, a name and an element of `Body` for each, which are for [[inlining => 3.25]], and the first package that has a body gives it. Then how many instances of generic functions, with the text of a name for each, and with them the element must be at its end. [`instancesOf`](../shapes/single.md#instances-of-an-imported-package) reads both.

## Positions, packages, symbols

```pseudo | The small elements, and the names that are built from them.
baseAt(u, index):
    if u.bases[index] /= none:
        return u.bases[index]
    r <- open(u, PosBase, index)
    name <- string(r)
    must(bool(r))
    finish(r)
    b <- Base(shown: name,
        file: inTree(name))
    u.bases[index] <- b
    return b

position(r):
    if not bool(r):
        return none
    b <- baseAt(r.unit, ref(r, PosBase))
    line <- uint(r)
    return Pos(base: b, line: line,
        col: uint(r))

packageAt(u, index):
    if u.packages[index] /= none:
        return u.packages[index]
    r <- open(u, Pkg, index)
    path <- string(r)
    if path in ["builtin", "unsafe"]:
        p <- package(path)
    else:
        if path = "":
            path <- u.path
        p <- package(path)
        name <- string(r)
        must(p.name in ["", name])
        p.name <- name
    u.packages[index] <- p
    return p

packageRef(r):
    return packageAt(r.unit, ref(r, Pkg))

qualifiedIdent(r):
    p <- packageRef(r)
    return symbolIn(p, string(r))

localIdent(r):
    p <- packageRef(r)
    name <- string(r)
    if name = "":
        return none
    return symbolIn(p, name)

selector(r):
    p <- packageRef(r)
    name <- string(r)
    if isExported(name):
        p <- now.package
    return symbolIn(p, name)
```

- `bases`, `packages` and `types` are caches. Without them each position would make a base of its own, and two mentions of a type would be two types.
- `inTree(name)` puts the root of the tree in the place of `$GOROOT` at the start of a file's name, if there is one. Messages show the name as the file has it.
- The path `""` is the package of the unit itself, whose path is known from outside.
- A **selector** is the name of a field or a method. One that is exported means the same in all packages, so it gets the package that is compiled. One that is not keeps its own: `p.x` of two packages are two names.
- A column above 255 is kept as 255, since [a position has 8 bits](../backtypes/positions.md) for it.

## Types

```pseudo | A type by its number.
type(r):
    return typeOf(r.unit, typeRef(r),
        r.dict)

typeRef(r):
    if bool(r):
        return Ref(derived: true,
            index: uint(r))
    return Ref(derived: false,
        index: ref(r, Type))

typeOf(u, t, dict):
    return typeAt(u, t, dict, true)

typeAt(u, t, dict, keep):
    list <- u.types
    index <- t.index
    if t.derived:
        list <- dict.derivedTypes
        index <- dict.derived[t.index]
    if list[t.index] /= none:
        return list[t.index]
    r <- open(u, Type, index)
    r.dict <- dict
    made <- run(code(r, Types), r)
    finish(r)
    if list[t.index] = none:
        if not keep:
            return made
        list[t.index] <- made
        noteType(u, dict, made)
    return list[t.index]
```

A type without type parameters is kept for the unit. One that depends on them, `List<T>`, is another type in each instance, and is kept in the dictionary. That is the flag `derived`.

Each type that is kept may also need [functions around its methods](../wrappers/methods.md#who-has-to-make-one), and `noteType` remembers it for that. The type that stands behind a declared name is read by `typeAt` with `keep` as `false`, and is neither kept nor noted.

The test after `run` is for circles. While `struct Node` is read, its field may lead to the same number again, and then the inner call has already filled the slot. The first type stays, so that all have the same.

```pseudo | The forms of a type. The order of the reads is that of [the reference page](../ref/unit-codes.md).
TypeBasic(r):
    return basicNumber(uint(r))

TypeNamed(r):
    return object(r).typ

TypeTypeParam(r):
    return r.dict.targs[uint(r)]

TypePointer(r):
    return Pointer(elem: type(r))

TypeSlice(r):
    return Slice(elem: type(r))

TypeArray(r):
    n <- uint(r)
    return Array(len: n, elem: type(r))

TypeGlossArrayOf(r):
    n <- type(r).len
    return Array(len: n, elem: type(r))

TypeChan(r):
    ways <- [Both, Send, Receive]
    way <- ways[uint(r)]
    return Chan(dir: way, elem: type(r))

TypeMap(r):
    key <- type(r)
    return Map(key: key, elem: type(r))

TypeSignature(r):
    return signature(r, none)

TypeUnion(r):
    leave(r)
    return now.anything

TypeStruct(r):
    fields <- []
    for i from 1 to uint(r):
        pos <- position(r)
        s <- selector(r)
        t <- type(r)
        note <- string(r)
        append Field(pos: pos, sym: s,
            typ: t, note: note,
            embedded: bool(r)) to fields
    if isPointerEnum(fields):
        fields[2].typ <- Array(len: 0,
            elem: basic("uint8"))
    return Struct(fields: fields)

TypeInterface(r):
    n <- uint(r)
    m <- uint(r)
    if n = 0 and m = 1:
        must(not bool(r))
    methods <- []
    for i from 1 to n:
        pos <- position(r)
        s <- selector(r)
        append Field(pos: pos, sym: s,
            typ: signature(r,
            now.anyReceiver)) to methods
    bounds <- [type(r) for i in upTo(m)]
    if n + m = 0:
        return now.anything
    return Interface(methods: methods,
        bounds: bounds)

signature(r, recv):
    params <- parameters(r)
    results <- parameters(r)
    if bool(r):
        params[count(params) - 1].isDDD <-
            true
    return Func(recv: recv,
        params: params, results: results)

parameters(r):
    return [parameter(r)
        for i in upTo(uint(r))]

parameter(r):
    pos <- position(r)
    s <- localIdent(r)
    return Field(pos: pos, sym: s,
        typ: type(r))
```

An enum like `?*Node` arrives as [a struct of three fields](../backtypes/pointers.md#an-enum-that-is-one-pointer): the notes about its variants, the pointer, and the tag. `isPointerEnum` finds it, and the tag is given a type without any room. An empty interface in the unit always becomes the one type `now.anything`, which has no name. `any` itself is not written so: it comes as `TypeNamed`, with the object `any` of the package `builtin`.

A union appears only as a bound of a type parameter. No value has such a type, so `leave` gives up the rest of the element. It is the only type that is not read to its end.

## Objects

```pseudo | An object by its number. This is where circles are cut.
object(r):
    index <- ref(r, Obj)
    args <- [typeRef(r)
        for i in upTo(uint(r))]
    explicit <- [typeOf(r.unit, a, r.dict)
        for a in args]
    implicit <- []
    if r.dict /= none:
        implicit <- r.dict.targs
    return objectAt(r.unit, index,
        implicit, explicit, false)

objectAt(u, index, implicit, explicit,
        shaped):
    s, kind <- nameOf(u, index)
    if kind = "ObjStub":
        if s.reader /= none:
            return objectAt(s.reader.unit,
                s.reader.index, [],
                explicit, shaped)
        must(s.def /= none)
        return s.def
    dict <- dictionary(u, index, implicit,
        explicit, shaped)
    s <- mangled(s, dict)
    dict.sym <- s
    if s.name /= "_" and s.def /= none:
        return s.def
    r <- open(u, Obj, index)
    r.dict <- dict
    r.index <- index
    r.implicit <- implicit
    r.explicit <- explicit
    ext <- open(u, ObjExt, index)
    ext.dict <- dict
    n <- run(kind, r, ext, s)
    finish(ext)
    return n

here(r):
    now.place <- position(r)
    return now.place

declared(n, s):
    if s.name /= "_":
        must(s.def = none)
        s.def <- n
    return n
```

The order of the steps is what makes `Node` work:

1. The name of the object is in its own element. So the symbol is known before the object is opened.
2. If the symbol has a `def`, that is the answer.
3. `ObjVar`, `ObjConst` and `ObjType` call `declared` **before** they read a type. When the type leads back to the object, step 2 answers with a node that is not finished, but is the right one.

`Ident<int>` and `Ident<string>` have one element and two symbols: `mangled` writes [the texts for symbols](../backtypes/identity.md#three-texts-of-a-type) of the types into the name.

| The generic object | The instance |
| --- | --- |
| `List` with `int` | `List[int]` |
| `Pair` with `string` and `int` | `Pair[string,int]` |
| `Local·2`, declared in a function | `Local[int]·2` |
| `Local·2` in a generic function, which has `f64` for its own parameter | `Local[float64;int]·2`: first what comes from outside, then a semicolon |
| the method `(*List).Push` of `List<int>` | `(*List[int]).Push[]` |
| the method `P.w`, which has a parameter of its own | `P[int].w[string]` |

A method set or a body is read again for each instance, with another dictionary. How the dictionary comes to be is told [[there => 3.21]].

```graph right | The circle of `struct Node { next: ?*Node }`. Its last arrow ends at a symbol that has its node already.
obj -> def, struct
struct -> option
option -> pointer
pointer -> named
named -> def
obj : object / Node
def : the def / of the symbol
struct : type / struct
option : type / the option
pointer : type / pointer
named : type / TypeNamed
```

```pseudo | The five kinds of an object. ext is the element with the same number in ObjExt.
ObjVar(r, ext, s):
    n <- declared(NAME(pos: here(r),
        sym: s, class: PEXTERN), s)
    n.typ <- type(r)
    n.tc <- 1
    linkname(ext, n)
    finish(r)
    return n

ObjConst(r, ext, s):
    n <- declared(LITERAL(pos: here(r),
        sym: s, class: PEXTERN), s)
    n.typ <- type(r)
    n.val <- constant(r, n.typ)
    n.tc <- 1
    finish(r)
    return n

ObjAlias(r, ext, s):
    n <- TYPE(pos: here(r), sym: s,
        class: PEXTERN, alias: true)
    typeParamNames(r)
    t <- type(r)
    finish(r)
    n.typ <- t
    n.tc <- 1
    return declared(n, s)

ObjType(r, ext, s):
    pos <- here(r)
    typeParamNames(r)
    n <- declared(TYPE(pos: pos, sym: s,
        class: PEXTERN, tc: 1), s)
    t <- Named(node: n)
    n.typ <- t
    t.isInstance <- isInstance(r.dict)
    if r.dict.shaped:
        t.hasShape <- true
    n.pragma <- int(ext)
    t.descriptor <- int(ext)
    t.pointerDescriptor <- int(ext)
    t.under <- under(typeAt(r.unit,
        typeRef(r), r.dict, false))
    if isInstance(r.dict) and
            not r.dict.shaped:
        append Later(r: r) to now.dicts
    t.methods <- [method(r, ext)
        for i in upTo(uint(r))]
    for i from 1 to uint(r):
        index <- ref(r, Obj)
    finish(r)
    if not r.dict.shaped:
        noteType(r.unit, r.dict, t)
    return n

method(r, ext):
    npos <- position(r)
    s <- selector(r)
    typeParamNames(r)
    recv <- parameter(r)
    t <- signature(r, recv)
    fpos <- position(r)
    f <- newFunc(fpos, npos,
        methodSymbol(recv.typ, s), t)
    if isInstance(r.dict):
        f.dupok <- true
    if r.dict.shaped:
        f.nname.typ <- shapedSignature(f,
            r.dict)
    functionExt(ext, f, s)
    return Field(pos: f.pos, sym: s,
        typ: f.nname.typ, nname: f.nname)

ObjFunc(r, ext, s):
    npos <- here(r)
    recv <- none
    m <- none
    if bool(r):
        m <- selector(r)
        for i from 1 to r.dict.receivers:
            skipName(r)
        recv <- parameter(r)
    else if s.name = "init":
        now.inits <- now.inits + 1
        s <- symbolIn(s.pkg,
            "init." + text(now.inits - 1))
    typeParamNames(r)
    t <- signature(r, recv)
    f <- newFunc(position(r), npos, s, t)
    n <- declared(f.nname, s)
    finish(r)
    if isInstance(r.dict):
        instance(r, f)
    functionExt(ext, f, m)
    return n

newFunc(fpos, npos, s, t):
    n <- NAME(pos: npos, sym: s, typ: t,
        class: PFUNC, tc: 1)
    f <- DCLFUNC(pos: fpos, nname: n,
        tc: 1, ABI: ABIInternal)
    n.Func <- f
    return f

typeParamNames(r):
    for i from 1 to count(r.dict.targs) -
            r.dict.implicits -
            r.dict.receivers:
        skipName(r)

skipName(r):
    pos <- position(r)
    s <- localIdent(r)
```

- A constant has its value, a variable only its type. An alias is no type of its own: it is declared after its type is read, since nothing can lead back to it. The same holds for a function, whose signature cannot name it.
- Methods come after the type below the name is set, for their signatures may need it. Their symbol is made by `methodSymbol`, below.
- What is behind `under` can be a name again that is not finished, as in `type Ring = ...` of a type that is just being read. Then `t` [waits for it](../backtypes/types.md#named-types), and gets its fields and its size when the other does. So does whoever asks for `under` in between: the answer is the unfinished name itself, and is none of the kinds.
- Every `init` is a function of its own, and gets a number: `init.0`, `init.1`.
- The type of a method of [[a shared instance => 3.21]] has one parameter more.

```pseudo | The symbol of the method s for a receiver of the type t.
methodSymbol(t, s):
    named <- t
    if t is Pointer:
        named <- t.elem
    p <- package("go")
    if named.sym /= none:
        p <- named.sym.pkg
    stars <- ""
    last <- t
    while last is Pointer:
        stars <- stars + "*"
        last <- last.elem
    name <- linkText(t)
    if last.sym /= none:
        name <- stars + last.sym.name
    if t is Pointer:
        name <- "(" + name + ")"
    if not isExported(s.name) and
            s.pkg /= p:
        name <- name + "." +
            prefixOf(s.pkg)
    return symbolIn(p,
        name + "." + s.name)
```

It is the type of the receiver without its package, in parentheses if it is a pointer, then a dot and the name: `Point.sum` or `(*Point).sum`, in the package of `Point`. A name that is not exported, and is of another package than the type, has the prefix of its package in front.

No program declares a method for a type without a name, but [the back end makes such functions](../wrappers/methods.md#who-has-to-make-one): for the methods of `interface { Get() int }`, of a struct with embedded fields, and of a `**T`. They are in the package `go`, which has no file. The whole text of the type is their name, with the packages of the names in it, and only what stands behind nothing but stars has none. In the object file a colon follows the `go`:

{{check shapes-methods}}
| The type of the receiver | The method | Symbol in the object file |
| --- | --- | --- |
| `Cat` | `name` | `main.Cat.name` |
| `*Cat` | `name` | `main.(*Cat).name` |
| `Box<Cat>` of `kit` | `Get` | `kit.Box[main.Cat].Get` |
| `interface { Name() string }` | `Name` | `go:interface { Name() string }.Name` |
| `*Pages` in the package `runtime` | `first` | `runtime.(*Pages).first` |
| `**Pages` | `first` | `go:(**Pages).runtime.first` |

```pseudo | What the compiler alone needs to know of a function, and where its body is.
functionExt(ext, f, m):
    n <- f.nname
    if n.sym.pkg = now.package or
            isInstance(ext.dict):
        n.defn <- f
    f.pragma <- int(ext)
    linkname(ext, n)
    if bool(ext):
        must(n.defn = none)
        f.ABI <- uint(ext)
        t <- n.typ
        fields <- t.params
        if t.recv /= none:
            fields <- [t.recv] + fields
        for p in fields:
            p.note <- string(ext)
        if bool(ext):
            f.cost <- uint(ext)
            f.canDelayResults <- bool(ext)
        return none
    body <- At(unit: ext.unit,
        dict: ext.dict,
        index: ref(ext, Body), method: m)
    f.reader <- body
    append f to now.bodies

linkname(ext, n):
    index <- int(ext)
    if index >= 0:
        n.symbolIndex <- index
    else:
        n.sym.linkname <- string(ext)
        n.sym.linknameStd <- bool(ext)
```

A function whose body is somewhere gets a `reader` and goes into the queue. So a function of another package that is only called costs its signature, and no more. For one that was compiled in another package, the file has instead what its compile has found: the ABI, notes for [[escape analysis => 3.31]] and the cost of [[inlining => 3.25]].

`symbolIndex` is a number that the linker finds an imported symbol by. When all bodies are read, each instance in `funcs` that comes from the package `runtime`, while another package is compiled, gets the bit `norace` in its pragma too.

## The private root

```pseudo | The declarations of the package, and the queue.
readPrivateRoot(u):
    r <- open(u, Meta, 1)
    for i from 1 to uint(r):
        for j from 1 to uint(r):
            s <- string(r)
    initialization(r)
    kind <- code(r, Declarations)
    while kind /= "declEnd":
        run(kind, r)
        kind <- code(r, Declarations)
    finish(r)

declFunc(r):
    for i from 1 to uint(r):
        append object(r).Func to now.funcs

declMethod(r):
    t <- type(r)
    s <- selector(r)
    m <- first(m
        for m in t.methods if m.sym = s)
    append m.nname.Func to now.funcs

declVar(r):
    declOther(r)
    must(uint(r) = 0)

declOther(r):
    for i from 1 to uint(r):
        n <- object(r)

readBodies():
    while now.dicts /= [] or
            now.bodies /= []:
        if now.dicts /= []:
            shapeLater(take(now.dicts))
        else:
            f <- take(now.bodies)
            readBody(f)
            if f.oClosure = none and
                    isInstance(
                    f.reader.dict):
                append f to now.funcs
                ownInstance(f)
```

The lists at the start are options for [[the linker => 6.1]]. The code `declOther` stands for constants and types: reading them declares them.

Two more lists belong to the result. The trees do not show them, so the pseudocode leaves them out:

- **`externs`** gets each variable, constant and type that `declVar` and `declOther` read, in that order, but none whose name is `_`. [The loop over the package](../backend/queue.md) makes their symbols and their descriptors from it.
- **`inits`** gets the function that `initialization` makes, if there is one, and then each `init.N` when `declFunc` reads it. [[The init task => 3.41]] calls them in this order.

`take` gives the last item, not the first. The order in which bodies are read shows in the order of `funcs` and in the numbers of shared names, and later steps sort where it matters. While a body is read, others may join the queue, for the body can be the first to mention an instance.

## How to test yours

- **Every byte.** `finish` checks that an element was read to its end. A wrong order or a field too few almost always shows there, at once and in the right element. Leave it in for good.
- **Never opened.** Count how often each element is opened. What stays at zero should be stubs, their extensions and dictionaries, the element of a package that nobody names, and the bodies and types of generic functions without an instance.
- **The trees.** Compare [the trees of the bodies](bodies.md#how-to-test-yours).

The work grows with what is opened, and a repeated mention costs a look into a list. In a first version the element of `ObjExt` may be opened only for functions, position bases may keep the name alone, and linknames matter to the runtime only.
