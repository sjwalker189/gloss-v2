title: What a call calls
tab: What is called
chapter: 2.11
place: 1
need: Required. A first version can leave out foreign functions, `#embed` and the exchange of `sync.spawn`.
search: How the Gloss checker finds out what a call means: a function, a function in a variable, a type, a builtin, a function in an Option behind ?., an opaque function, a foreign one. With the pseudocode, the result of a call, sync.spawn and #embed.

{{dump types :: 237     [Shape.Circle :: $ | Shape.Circle, area | The expressions of `main` from its list on. Three calls are among them. `area(s)` runs a function of the program, and the two between the brackets make a `Shape`.}}

`area(s)`, `Shape.Circle(1.0)`, `f64(n)`, `Point(1, 2)` and `len(xs)` look alike, and the [[syntax tree]] has a `CallExpr` for each. The first runs a function, the second makes a value of an enum, the third converts a number, the fourth fills a struct, and the last asks how long a list is. Only what stands before the parentheses tells them apart. So the checker looks there first.

This chapter has five pages. This one says what is called. Then come [matching arguments with parameters](arguments.md), [making a value of a type](construct.md), [converting](converting.md), and [the functions of the language](builtins.md). Type arguments that a call leaves out are the subject of [the next chapter](inference.md). To read the pages in this order is easiest. To build, take the call without type parameters first, then inference and [instances](instances.md), and only then construction and conversion, for `Box(1)` and `Row(xs)` use its procedures `learnAll`, `unify`, `found` and `verify`.

What comes in is the node of a call and [the type that is expected](../operands/modes.md#down-and-up) of it. What goes out is [an operand](../operands/modes.md#mode-type-and-constant), as for every expression, with the notes and messages of the arguments on the way.

The pseudocode is [that of 2.10](../operands/modes.md#how-to-read-the-pseudocode), continued. It uses the procedures of that chapter by their names: `expr`, `valued`, `fit`, `check`, `value`, `inOption` and others. [The reference page of this chapter](../ref/callsch-messages.md) has the text of each message and a table of the words that come from elsewhere; keep it open beside the others. [The last page](testing.md) tells how to test your own.

## The forms

```pseudo | What 2.10 leaves to elsewhere and is of these two chapters. The other forms go on to their own chapters.
ofCalls(e, hint, called):
    if e is CallExpr:
        return call(e, hint)
    if e is InstantiateExpr or TypeExpr:
        return instantiated(e, called)
    if e is CastExpr: return bits(e)
    return piping(e, hint)
```

`instantiated` is `id<int>` without a call, which has [its own section](instances.md#type-arguments-that-are-written). A `TypeExpr` gets there only if the name in it is a function's: `Ok<int, string>` has the form of a type because of its capital letter. One that names a type, such as `Rows<int>`, is [[a matter of written types => 2.7]], and its operand comes back with the mode `TypeExpr`. `bits` is [`transmute`](converting.md#transmute), and `piping` is [`x |> f`](pipelines.md).

## What stands before the parentheses

```pseudo | A call. e.args are the arguments, nodes of the kind Arg, each with a label or none and a value.
call(e, hint):
    if code(e.callee) = "#embed":
        return embedded(e, hint)
    x <- check(e.callee, hint, true)
    if x.mode = TypeExpr:
        return construct(e, x.type)
    if x.mode = BuiltinMode:
        return builtin(e, x.object.name,
            hint)
    return calling(Call(node: e, at: e,
        callee: e.callee, args: e.args),
        x, hint)
```

A type and a function of the language have [pages](construct.md) [of their own](builtins.md). What is left is a function, and a pipeline can call one too: `x |> f(a)` is `f(x, a)`. So the procedures from here on do not take the node of the call. They take a record `Call`, which either form can make:

| Field of `Call` | In `f(x, a)` | In `x \|> f(a)` |
| --- | --- | --- |
| `callee` | `f` | `f` |
| `args` | the arguments `x` and `a` | the same two, [the first of them made](pipelines.md) |
| `node`: where the type arguments are noted | the call | the pipeline |
| `at`: where a message about the whole begins | the call | the right side |

An argument of a pipeline that stands on the left has been looked at before anybody knew what is called. It has the field `known`, its operand. For all other arguments `known` is `none`. Nothing else differs, and a first version without pipelines can leave out whatever asks for `known`.

```pseudo | A call c of what x is, if this is a function.
calling(c, x, hint):
    f <- x.type
    p <- opaqueIn(f)
    if x.mode in [Variable, Value]
            and p /= none
            and under(f) is Signature:
        error(c.at, "opaque called",
            closed(f, p))
        for a in c.args:
            if inner(a.value)
                    is not ArrowFn:
                look(a, none)
        return invalid()
    if x.object is Func:
        x <- special(c, x)
    if x.mode = PkgMode:
        lookAll(c.args)
        n <- x.object.name
        if exported(current, n) = none:
            error(c.at,
                "package called", n)
        return invalid()
    if x.mode = Invalid
            or noOperand(x, c.callee):
        lookAll(c.args)
        return invalid()
    s <- under(x.type)
    if s is Signature:
        if not declared(c.callee, x):
            s <- withoutDefaults(s)
        return arguments(c, s, hint)
    s <- none
    if chainedIn(c.callee):
        s <- inOption(x.type)
    if s = none
            or under(s) is not Signature:
        lookAll(c.args)
        why <- "not a function"
        if c.node is BinaryExpr:
            why <- "piped, no function"
        f <- inOption(x.type)
        if f = none or under(f) is not
                Signature:
            return error(c.at, why,
                x.type)
        why <- "perhaps none"
        if c.node is BinaryExpr:
            why <- "piped, perhaps"
        return error(c.at, why, x.type,
            c.callee)
    y <- arguments(c, under(s), none)
    if y.mode /= Value
            or isOption(y.type):
        return y
    return value(optionOf(y.type))

look(a, t):
    if a.known /= none: return none
    if a.value /= none:
        expr(a.value, t)
    else if findName(a.label) = none:
        error(a.label, "undefined",
            a.label)

lookAll(as):
    for a in as: look(a, none)

inner(e):
    if e is ParenExpr:
        return inner(e.inner)
    return e

declared(c, x):
    if c is ParenExpr:
        return declared(c.inner, x)
    return x.mode = Value and c is
        NameExpr, FieldExpr,
        InstantiateExpr or TypeExpr

chainedIn(c):
    if c is InstantiateExpr:
        return chainedIn(c.base)
    return c is FieldExpr
        and c.isOptional
```

The callee is looked at with `called` true, so that `x.count()` finds the method and `Circle(1.0)` the variant. It gets the hint of the whole call. In `val z: Shape = .Rect(1, 2)` the callee is `.Rect`, and only the hint says of which enum. A variant with values comes back as [a function that returns the enum](../operands/parts.md#variants), so nothing more is said of it here.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = n(1);` | `cannot call int: not a function` |
| `val z: Shape = .Rect(1, h: 2); _ = z;` | `cannot mix positional and labeled arguments: a call is all positional or all labeled` |
| `val z: Shape = .Rect(1, 2); _ = z;` | accepted |
| `val c = xs.iter(); _ = c(1);` | `Iterator<int> is opaque: a generator makes one (a function returning Iterator<int> whose body yields), so it can't be called here: a for loop runs it` |
| `_ = near?.left();` | accepted |
| `_ = unknown(1, unknown2);` | `undefined: unknown` `undefined: unknown2` |

The last row shows why `lookAll` is there. Even if the callee is wrong, the arguments are looked at, with nothing expected of them unless something is known. Their mistakes are found in the same run, and a variable that is used only there [[counts as used => 2.13]]. The same goes for every later step that gives up a call before its arguments have been looked at. An argument without a value is [the short form `:n`](arguments.md#in-order), and only the name can be wrong in it.

**An [[opaque type]] that is a function** cannot be called outside of its package. `Iterator` is one. In this case arrow functions among the arguments are left out, in parentheses or not. Without a type for their parameters they would only add a message.

**A package.** After `import std.fmt` the name `fmt` is the package in this file. If the program declares a function `fmt` as well, [the import is the error](../resolve/names.md#every-other-name-of-an-import-has-to-be-its-own), and the call adds nothing: `exported(current, n)` looks in the package that is being checked.

**An Option.** `near?.left` gives [the method's type in an `Option`](../operands/parts.md#what-may-be-absent), so a call with `?.` finds an `Option` where a function should be. The call is checked as one of the function in it, with nothing expected, and what comes out is put into an `Option`, unless it is one already or there is no value. `chainedIn` asks for the `?.` itself: a variable that holds an `Option<fn(int) int>` cannot be called, for it may be `None`, and the message says how to take the function out.

The examples stand in one function with a parameter for each kind of type, as those of 2.10:

{{code docs/internals/running/callsch.gl ask}}

Before it are `Shape` and these declarations. `Pen` has the methods `dip(&self, n: int = 1)`, `left(self) int`, `mix<T any>(self, x: T, f: fn(T) T) T` and `near(self) ?int`.

{{code docs/internals/running/callsch.gl Pen}}

{{code docs/internals/running/callsch.gl Box}}

## A function in a variable

`greet(name: string, greeting: string = "hello", times: int = 1)` can be called as `greet("a")`. After `val h = greet` the call `h("a")` is refused. Which function a variable holds is known only when the program runs, and the defaults belong to the declaration and not to the type `fn(string, string, int) string`. The code for a default is written [[at the call => 3.5]], so the compiler has to know the declaration.

The record of a signature in the checker has the mark `hasDefault` at its parameters all the same, and `val h = greet` hands the very same record on. So the callee decides. `declared` says yes if it is a name or a selection that is a `Value`: a function, a method, a variant. A `Variable` is no function's name, and neither is what `fs[0]` or a call gives. For all of these `withoutDefaults` makes a copy of the signature in which every parameter has to be given.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = greet("a");` | accepted |
| `_ = (greet)("a");` | accepted |
| `val h = greet; _ = h("a");` | `not enough arguments in call to h: have 1, want 3` |

## The result

```pseudo | What a call of a function with the signature s gives.
resultOf(s):
    rs <- s.results
    if rs = []:
        return Operand(mode: NoValue,
            type: basic(Invalid))
    if len(rs) = 1:
        return value(rs[0].typ)
    return value(Tuple(
        elems: [r.typ for r in rs]))
```

The result of a call is never a `Variable`, so `f() = 1` and `&f()` are refused by [the rules for changing](../operands/changing.md). A call of a function without results has the mode `NoValue`. That is an error only where a value is needed, and `valued` gives the message there.

## Foreign functions, and spawn

```pseudo | Two more questions about a function that is called by its name. The operand that comes back may be another.
special(c, x):
    f <- x.object
    if foreign(f):
        if shrunk and not importsUnsafe:
            error(c.at,
                "foreign, no import",
                f.name)
        else:
            unsafely(c.at,
                "calling foreign "
                + "function " + f.name)
    if f.name /= "spawn"
            or f.pkg.path
                /= "gloss/std/sync"
            or len(c.args) /= 1
            or c.args[0].value = none
            or givesValue(
                c.args[0].value):
        return x
    if c.callee is InstantiateExpr
            or isMethod(f):
        return x
    y <- function(exported(f.pkg,
        "spawnVoid"))
    note(c.callee, y)
    return y

unsafely(at, what):
    if shrunk and importsUnsafe
            and not legacy
            and not inUnsafe(at):
        error(at, "outside of unsafe",
            what)
```

A [[foreign function => 1.11]] can do anything to the memory, so its call has to be in an `unsafe` block. `unsafely` is asked in the same way by [some conversions](converting.md) and [the functions of `unsafe`](builtins.md#the-functions-of-unsafe). In a file that does not import `std.unsafe` it says nothing, for without the import none of them can be named.

`sync.spawn(f)` starts a [[task => 8.11]] and wants an `fn() T`. For a block that gives no value, `() => { work(); }`, the checker takes `spawnVoid` instead, whose parameter is an `fn()`. From there on it is as if the program had named that function. `givesValue` is true for everything but an arrow function, in parentheses or not, with a block in which no `return` has a value and which does not end in an expression. Whether `{ work() }` gives a value would only be known after a look at it. It is left to `spawn`, whose `T` is `void` then, and the task is the same.

## Embedded files

```pseudo | #embed("file") is written like a call, and is a constant.
embedded(e, hint):
    p <- none
    if len(e.args) = 1
            and e.args[0].value is Literal
            and e.args[0].value.kind
                = String:
        p <- valueOf(e.args[0].value)
    if p = none:
        return error(e, "path to embed")
    v, why <- contents(p)
    if v = none:
        return error(e, "embed failed",
            why)
    if hint /= none
            and under(hint) is Slice:
        k <- basicOf(under(hint).elem)
        if k /= none and k.kind = U8:
            return value(hint)
    return constant(basic(UntypedString),
        v)
```

`contents(p)` reads the file with the path `p`, taken from the directory of the source file, and gives its text and `none`, or `none` and the reason. A path that is empty, absolute or leads out of the directory is refused with `#embed reads a file of the package's directory or below, not ‹path›`. What is read becomes an untyped string constant. Only where a list of `u8` is expected is it a value of this list, so that the bytes need not be copied when the program starts.

## Why so

A parser could tell `Point(1, 2)` from `area(s)` by the capital letter. It would be right about most programs and wrong about `Circle(1.0)`, a variant, and about a foreign function with a capital. A name's meaning comes from its declaration, which may be in another file or package, and the parser has only this one file.

The callee is looked at once. Its operand is noted at its own node, so a later stage reads from the table what the call was: a `TypeExpr` there means a construction or a conversion, `BuiltinMode` a function of the language, and a noted variant the making of an enum.
