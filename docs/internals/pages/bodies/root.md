title: The private root of the unit
tab: The private root
search: The private root of a unit in the Gloss compiler: what the back end is told about a package besides its functions. Pragmas for cgo and exported functions, the initial values of variables in order, the list of declarations, linknames and flags of functions, and functions that the compiler adds.
need: Required for the declarations and the initial values. Pragmas are needed for foreign functions only.
chapter: 3.5
place: 4

{{dump unit Meta 1 | | The private root of the running program: 28 bytes, of which the first nine say which objects it names. Then: 0 pragmas, 0 initial values, twice the code 4 for a declaration that needs nothing done, twice the code 1 for a function, and the 0 of the end. After each code are the number of names, which is 1, and the object.}}

The back end has a unit with some thousand elements, each found by its number. Which of them are to be compiled? The element *private root* says it. The front end has two roots: the public one is for the packages that import this one, and [[the export data => 3.3]] has it. The private one is for the back end alone.

It has four parts, and [the page of codes](../ref/unit-codes.md) has their bytes:

{{check bodies-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `alone` | an object | whether its declaration declares nothing else, as `var a, b: int` does |
| `path`, `files`, `exports`, `cgo` | the package | its import path; its files with, for each, the names of its `export fn`; the comment lines that begin with `#cgo_` |
| `order` | the package | its variables with initial values, [in the order in which they are set](../stmts/order.md): each has `vars` and a `value` |
| `inits` | the package | its functions `init`, in the order of the source |
| `methods`, `generic`, `constraint` | an object | the methods of a type; whether it has type parameters; whether it is a second name for `comparable` or for types with a `~` |
| `marks` | a function | its attributes, `@name` or `@name(text)` |
| `given` | [an added function](#functions-that-the-compiler-adds) | its parameters |

The declarations of the package are in `names`: all at its top, sorted by name, byte by byte. Among them are some that the front end adds for the packages that import this one. The first object above is such a one, the constant `GlossPrivate_Shape`, which says that `Shape` is not `pub`. [[3.3]] has them.

```pseudo | The private root.
root(p):
    return Root(pragmas: pragmas(p),
        inits: settings(p.order),
        decls: decls(p))

settings(order):
    out <- []
    for i in order:
        b <- writer(i.value.pos, [], none)
        append Init(vars: [v.symbol
                for v in i.vars],
            value: initial(b, i.vars,
                i.value)) to out
    return out

initial(b, vs, v):
    if len(vs) > 1:
        t <- typeOf(b, v).under
        if t is Tuple
                and (v.results = none
                or needsHoist(b, v)):
            return atOnce(b, v, t.elems)
        return direct(b, v)
    if needsHoist(b, v):
        return atOnce(b, v, [vs[0].type])
    return conv(b, v, vs[0].type)

decls(p):
    out <- [DeclFunc(object: f.symbol)
        for f in p.inits]
    for o in p.names:
        if o is Func and not o.generic:
            append DeclFunc(
                object: o.symbol)
                to out
        if o is Var:
            append DeclVar(
                object: o.symbol,
                embeds: 0) to out
        if o is Const:
            append DeclOther(
                object: o.symbol)
                to out
        if o is TypeName and not o.generic
                and not o.constraint:
            append DeclOther(
                object: o.symbol)
                to out
            for m in o.methods:
                if not m.generic:
                    append DeclMethod(
                        type: o.type,
                        name: m.selector)
                        to out
    return out
```

{{check bodies-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `writer` | what writes a function | [Function bodies](statements.md#the-writer) |
| `typeOf`, `conv`, `direct` | the type of an expression, and its element | [Expressions](expressions.md#three-questions) |
| `atOnce` | a function without a name that is called where it stands | [Calls](calls.md#defaults) |
| `needsHoist` | whether it needs statements | [Hoisting](hoisting.md#what-has-to-go) |

## Initial values

A global variable with a value gets it before `main` runs. Each entry has the variables, one or several, and an expression, as in an assignment. The back end makes [[one function of all entries => 3.41]], or puts constants into the file directly. The order is [that of what needs what](../stmts/order.md), and the front end has fixed it.

An expression in the root has no statements before it, so there is no place to hoist to. A value that needs it becomes a call of a function without a name, by [`atOnce`](calls.md#defaults).

{{check bodies-planted}}
| Mistake that a made program shows |
| --- |
| a variable's value has no statements of its own |
| a generic function is declared |
| init functions stand behind the others |

## Declarations

The list has the functions `init` first, then all names. Generic functions and types are missing: the back end has nothing to compile until someone uses them with type arguments, and then the use leads there. A constant or a type is declared without anything to do. For a type its methods follow, and the reader makes [the type's descriptor](../backtypes/types.md) with them.

An alias is another name for a type and is not in the list. `type C comparable;` and `type D ~int;` are not in it either: they name constraints, and no value has such a type. An `interface { ~int }` is one too, but it is declared like any other interface.

## Names for the linker

```pseudo | What the element of a function says besides its body.
said(p, o):
    name <- ""
    std <- false
    for m in o.marks:
        if o is not Method and o.alone
                and m.name in
                ["linkname",
                    "linknamestd"]:
            name <- m.text
                ?? symbolPath(p.path)
                    + "."
                    + o.name
            std <- m.name = "linknamestd"
    return Said(flags: flagBits(o.marks),
        linkname: name, std: std)
```

This stands not in the root but with each function, in the [[section]] of objects behind the type. `@linkname("runtime.x")` gives the function another [[symbol]]. Without a text it is the usual one, which then can be used from elsewhere. [[3.17]] says what this is for. On a method both attributes do nothing, and neither do they for a declaration of several variables. The flags are the bits of [the table of attributes](../ref/unit-codes.md#attributes-as-bits), joined with `or`. They must not be added: `@nosplit` is 40 and `@nocheckptr` 32, and both together are 40.

## Pragmas

```pseudo | Instructions for the linker, each a list of words.
pragmas(p):
    out <- []
    for f in p.files:
        for n in f.exports:
            append ["gloss_export", n,
                p.path + ".Gloss_slot_"
                    + n,
                p.path + ".Gloss_cptr_"
                    + n]
                to out
    for t in p.cgo:
        ws <- wordsOf(t[1:])
        if ws[0] = "cgo_import_dynamic"
                and len(ws) = 4:
            ws <- ws[:3]
                + [unquoted(ws[3])]
        append ws to out
    return out

wordsOf(s):
    out <- []
    w <- ""
    quoted <- false
    for i from 0 to len(s) - 1:
        c <- s[i:i + 1]
        if quoted or c /= '"'
                and not isSpace(c):
            w <- w + c
            if c = '"':
                append w to out
                w <- ""
                quoted <- false
        else:
            if w /= "": append w to out
            w <- ""
            if c = '"':
                w <- c
                quoted <- true
    if w /= "" and not quoted:
        append w to out
    return out
```

For each `export fn` there are two symbols: the slot with the address that C calls, and the function that goes there. The other lines come from [[foreign functions]]. They are split at spaces and tabs, and what is in quotes stays one word with its quotes. Only the library of `cgo_import_dynamic` loses them, because the linker takes that word as it is.

## Functions that the compiler adds

```pseudo | A function that only calls another, f.calls, with its parameters.
forwards(f):
    args <- [exprLocal(var: "local "
        + text(i))
        for i in indexes(f.given)]
    x <- exprCall(callee: f.calls,
        pos: f.at,
        args: args, spread: f.variadic,
        rtype: none)
    if f.results = []:
        s <- stmtExpr(x: x)
    else if len(f.results) = 1:
        s <- stmtReturn(pos: f.at,
            values: [x])
    else:
        s <- stmtReturn(pos: f.at,
            values: Results(pos: f.at,
                call: x,
                each: [Result(type: t,
                    to: none)
                    for t in f.results]))
    return Body(stmts: [s], end: f.end)
```

Some functions have no source. If a type takes a method over from [an interface with a default](../methods/defaults.md), it gets a method that calls the function with the default. And for each default value of a parameter of such a method there is one that calls that of the interface. Both have this body. A caller in another package finds them like any other.

## Why so

The root could be left out if the back end went through all objects of the unit. But then it could not tell what this package declares from what it only mentions, since types of other packages are in the unit too.

## Cost

Nothing here depends on the size of the bodies.

## What can wait

Pragmas, linknames and `forwards`. The flags are needed when you compile [[the runtime => 7.1]], where `@nosplit` and the like are more than advice.

## How to test your own

A variable that needs another one, over two files; three functions `init`, in two files; a value with a `??`. Print from each. Then compare the root with that of the released compiler, part by part. If the order of the declarations is another, the program is still right, but its [[object file]] differs from the released one's, and you lose the simplest comparison of all, that of bytes.
