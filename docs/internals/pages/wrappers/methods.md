title: Functions around methods
tab: Method wrappers
chapter: 3.22
place: 1
need: Required. Promoted methods and the jump can be left out: no program can have them.
search: The method wrappers that the Gloss back end makes. A function for a pointer around each method with a value receiver, a function for each method of an interface, one for a method that is kept as a value. Which package has to define each, how the body is made, when it is a jump, and why the runtime has to recognize them when a program recovers from a panic.

{{dump ir (*Point).area before escape in running/shapes.gl plain | panicwrap, DEREF, METHEXPR, Wrapper | A function that nobody wrote: `area` for a `*Point`. The program declares it only for a `Point`.}}

`fn area(self) f64` of `Point` takes a point, two numbers in two registers. A value of the type `Measured` is something else: [the address of a table and the address of the point](../ref/descriptors.md). Whoever calls `m.area()` does not know what is behind the address. It loads a function from the table, passes the second word, and jumps. So the function in the table must take a pointer.

There are three such cases, where a method is wanted in a form that nobody has declared. For each the back end makes a [[method wrapper]], a small function that brings the arguments into the right form and calls the method.

| Wrapper | Is wanted by | What it does |
| --- | --- | --- |
| `(*Point).area` around `Point.area` | the tables of interfaces, and [descriptors](../ref/descriptors.md), which list the methods of `*Point` | loads the point behind the pointer |
| `Measured.area` for the method of an interface | `Measured.area` as a function, and a [dictionary](../shapes/words.md) if `T` is an interface | calls the method of the value that it is given |
| `Point.area-fm` | `p.area` as a value, without a call | takes the point out of the closure |

A call `p.area()` in the source never needs one, even if `p` is a pointer: [the reader](../reading/expressions.md#calls) knows the method and loads the point itself.

These words come from other chapters:

{{check wrappers-words}}
| Word | What it gives |
| --- | --- |
| `any`, `count` | [lists, as in 3.18](../reading/calls.md) |
| `basic`, `linkText`, `hasShape`, `identical`, `isInstance`, `outside`, `unfinished` | types, [as in the chapter before](../shapes/names.md) |
| `symbol`, `symbolIn`, `package`, `isExported`, `newFunc`, `declareParams` | [symbols and functions, 3.19](../reading/unit.md#objects) and [3.20](../reading/bodies.md) |
| `find`, `embeddedIn`, `methodExpr`, `addressOf`, `typeNode`, `value`, `statement` | [typing, 3.18](../reading/calls.md) |
| `parameterNames`, `tailCall`, `copies` | [the door of an instance](../shapes/calls.md) |
| `prefixOf(p)` | [the prefix](../backtypes/types.md#names-and-packages) of a package |
| `sortedByName(l)` | methods in [the order of methods](../backtypes/identity.md#the-order-of-methods) |
| `canInline(f)` | whether the body of `f` can be put [[in place of a call => 3.25]]. For a function of an imported package it can if the export data gives [its cost](../reading/unit.md#objects), whatever the flags of this compile are. For one of our own the inliner has decided it by now, and with `-l` the answer is no |

## Who has to make one

A wrapper could be made by every package that wants it. That would be the same function many times. Or only by the package that declares the type, but then nobody would make those of `List<Point>`, a type that no package declares. The rule is between the two:

- For a type with a name and without arguments: the package that **declares** it.
- For an instance of a generic type: each package in which it is **mentioned**. The linker keeps one.
- For a method as a value: each package that has the expression.

The reader sees all types that a package has to do with, and it sees each one first when it makes it. So [`typeOf`](../reading/unit.md#types) and [`ObjType`](../reading/unit.md#objects) tell it here, and [`exprMethodVal`](../reading/expressions.md#calls) tells its methods.

```pseudo | A type t that was read from the unit u with the dictionary dict. A method that is a value in the node n.
noteType(u, dict, t):
    if t is Pointer or unfinished(t):
        return none
    if ownPart(u, dict) or
            t = basic("error"):
        append t to now.wanted
    else:
        append t to now.present

noteMethodValue(n):
    append MethodValue(recv: n.x.typ,
        method: n.selection)
        to now.wantedValues

ownPart(u, dict):
    return u = now.unit or
        isInstance(dict)
```

A type in the export data of another package has been seen by the compile of that package, or by one before it. Its wrappers are there. The exception is a part of a generic object: with our arguments it may give a type that nobody has seen before. `ownPart` says which is which.

A method value is in a body, and bodies are read here for our own part only. (With [[inlining => 3.25]] the bodies of others are read, too. Their method values have been seen, like their types: keep them in a list of their own, and begin with it. Each wrapper goes through the inliner too, as soon as it is made. If a method value comes to light in it, or in a closure in it, `wrapValue` makes its function at once, unless it is in `done`.)

A pointer type is not noted, since the wrappers for `*Point` are made with those for `Point`. An unfinished type is noted at the end of its `ObjType`, and must not be before. The type can be an instance that is made here first, and be mentioned on the way by a type of another package that contains it. That mention alone would say that the others have it. The type that a name stands for, the `struct {...}` behind `Point`, is [read there without a note](../reading/unit.md#types), for it has no methods that the name has not.

```pseudo | All wrappers of a package. It runs when the bodies are read and the calls are inlined.
makeWrappers():
    append basic("error") to now.wanted
    seen <- [linkText(t)
        for t in now.present]
    for t in now.wanted:
        name <- linkText(t)
        if name not in seen:
            append name to seen
            wrapType(t)
    done <- []
    for v in now.wantedValues:
        s <- valueSymbol(v)
        if s not in done:
            append s to done
            wrapValue(v, s)

wrapType(t):
    for m in methodsOf(t):
        wrapMethod(t, t, m)
        if t is not Interface:
            p <- Pointer(elem: t)
            wrapMethod(t, p, m)
            if outside(t):
                wrapMethod(t, Pointer(
                    elem: p), m)

wrapMethod(t, w, m):
    recv <- m.typ.recv.typ
    if identical(w, recv):
        return none
    if w is not Pointer and
            recv is Pointer and
            recv /= now.anyReceiver.typ
            and not m.behindPointer:
        return none
    if not madeHere(t):
        return none
    f <- newWrapper(methodSymbol(w,
        m.sym), w, m)
    x <- f.nname.typ.recv.nname
    if w is Pointer and
            identical(w.elem, recv):
        append statement(IF(
            pos: now.noFile,
            cond: EQ(pos: now.noFile,
            x: x, y: now.nil),
            body: [CALL(pos: now.noFile,
            fun: symbol("go.runtime",
            "panicwrap").def)]))
            to f.body
    if w is Pointer and
            w.elem is Pointer:
        x <- behindPointer(x)
    passOn(f, x, m)

madeHere(t):
    if t = basic("error"):
        return now.package.path =
            "runtime"
    return t.sym = none or
        t.sym.pkg = now.package or
        t.isInstance or hasShape(t)

newWrapper(s, w, m):
    recv <- none
    if w /= none:
        recv <- Field(
            pos: m.typ.recv.pos,
            sym: m.typ.recv.sym, typ: w)
    f <- newFunc(now.noFile, now.noFile,
        s, Func(recv: recv,
        params: copies(m.typ.params),
        results: copies(m.typ.results)))
    f.dupok <- true
    declareParams(f)
    append f to now.wrappers
    return f

behindPointer(x):
    return value(DEREF(pos: now.noFile,
        x: x, implicit: true))
```

1. The types of others come first and are only entered in `seen`. A type that is known from both sides is theirs. Types are compared by their [text for symbols](../backtypes/identity.md#three-texts-of-a-type), as one type can have several records.
2. For each method there is one wrapper with the type as its receiver, and one with a pointer to it. For an interface only the first makes sense. A type that lies [outside of the heap](../backtypes/types.md#named-types) needs a third, `**T`: a pointer to such a type is a plain number to the collector and cannot be the second word of an interface, so that word is the address of the pointer.
3. Three wrappers are not made. One whose receiver is that of the method: it would be the method. One for a `T` around a method of `*T`: a copy would be changed and thrown away. And those of a type that another package declares, though it was noted here: a generic body of ours can be the first to mention it.
4. `error` is declared by no package. The package `runtime` makes `error.Error`, whether it mentions it or not.
5. The name is that of the method of the pointer, `(*Point).area`: [the steps are below](#the-symbol-of-a-method). If the program had declared one, there would be two functions of one name. It cannot: a type has one method of a name.

A `nil` pointer in an interface has a type and no point behind it. Loading it would stop the program with a message about an address. The test in front calls `panicwrap` instead, which reads its caller's name, takes it apart at the parentheses, and says `value method main.Point.area called using nil *Point pointer`. So the form of the symbol is a promise to the runtime.

### The symbol of a method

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

It is the type of the receiver without its package, in parentheses if it is a pointer, then a dot and the name, and it is in the package of the type. A name that is not exported, and is of another package than the type, has the prefix of its package in front.

No program declares a method for a type without a name, but there are wrappers for the methods of `interface { Get() int }`, of a struct with embedded fields, and of a `**T`. They are in the package `go`, which has no file. The whole text of the type is their name, with the packages of the names in it, and only what stands behind nothing but stars has none. In the object file a colon follows the `go`. (`Get~` is [how the back end writes](../relations/implements.md#which-names-are-the-same) the name of a `pub fn Get`.)

{{check shapes-methods}}
| The type of the receiver | The method | Symbol in the object file |
| --- | --- | --- |
| `Cat` | `name` | `main.Cat.name` |
| `*Cat` | `name` | `main.(*Cat).name` |
| `Box<Cat>` of `kit` | `Get~` | `kit.Box[main.Cat].Get~` |
| `interface { Name~() string }` | `Name~` | `go:interface { Name~() string }.Name~` |
| `*Pages` in the package `runtime` | `first` | `runtime.(*Pages).first` |
| `**Pages` | `first` | `go:(**Pages).runtime.first` |

## The body

```pseudo | The call. x is what the wrapper has for a receiver.
passOn(f, x, m):
    want <- m.typ.recv.typ
    first <- x.typ is Pointer
    way <- find(x.typ, m.sym).through
    for g in way:
        x <- value(XDOT(pos: now.noFile,
            x: x, sel: g.sym,
            implicit: true))
    now.func <- f
    if want = now.anyReceiver.typ:
        fun <- typeNode(XDOT(
            pos: now.noFile, x: x,
            sel: m.sym), [Value, Callee])
        args <- []
    else:
        if x.typ is Pointer and
                want is not Pointer:
            x <- behindPointer(x)
        else if x.typ is not Pointer and
                want is Pointer:
            x <- addressOf(now.noFile, x)
            x.implicit <- true
        fun <- methodExpr(now.noFile,
            x.typ, m.sym)
        args <- [x]
    own <- parameterNames(f)
    if f.nname.typ.recv /= none:
        own <- own[1:]
    args <- args + own
    if first and want is Pointer and
            way /= [] and
            (m.nname = none or
            not canInline(m.nname)):
        jump <- typeNode(CALL(
            pos: now.noFile, fun: fun,
            args: args,
            isDDD: any(p.isDDD
            for p in m.typ.params)),
            [Statement, Value])
        if count(m.typ.results) > 1:
            jump.typ <- m.typ.tuple
        append TAILCALL(tc: 1,
            pos: now.noFile,
            call: jump) to f.body
    else:
        tailCall(f, now.noFile, fun, args,
            m.typ)
```

For all that a program can declare, `way` is empty, and two cases are left: an interface, whose method is called through its table, and a value behind a pointer. The rest of the procedure is for the next section.

`tailCall` is the procedure that also makes [the door of an instance](../shapes/calls.md#the-door): it sets the mark `wrapper`, makes the call, and a `return` if there are results.

### A method as a value

```pseudo | p.area without a call: a function that has its receiver in the closure.
valueSymbol(v):
    s <- methodSymbol(v.recv,
        v.method.sym)
    return symbolIn(s.pkg,
        s.name + "-fm")

wrapValue(v, s):
    f <- newWrapper(s, none, v.method)
    f.needctxt <- true
    x <- NAME(pos: now.noFile,
        sym: symbolIn(now.package,
        ".this"), typ: v.recv, tc: 1,
        class: PAUTOHEAP, func: f,
        isClosureVar: true, byval: true)
    append x to f.closureVars
    passOn(f, x, v.method)
```

The value `p.area` is a [closure](../reading/expressions.md#closures) of two parts, the address of `Point.area-fm` and a copy of `p`. The type of the receiver is that of the method, so there is nothing to load and nothing to test. All closures for one method use one function, which is why it has a symbol and is not made at the expression.

`needctxt` says that the function finds its closure in the [register for it](../contract/names.md#registers-with-one-purpose), and `closureVars` is the list by which it finds `.this` there. At this stage only `-fm` functions have the mark. A function literal gets it in [[walk => 3.34]], if it is still a closure by then.

## Promoted methods

{{code compiler/lib/backend/noder/reader.gl PkgReader :: struct PkgReader :: pkgbits}}

A struct of Go can have a field without a name, an *embedded* field, and then has the methods of that field's type as its own. They are its *promoted* methods. No program in Gloss can write this, but [the packages that were translated](../ref/path-rules.md) do, and the back end is one of them. For such a type the wrapper goes to the field first.

```pseudo | The methods of a type: its own and those of its embedded fields.
methodsOf(t):
    if t is Interface:
        return t.allMethods
    return sortedByName(promoted(t) +
        (t.methods ?? []))

promoted(t):
    out <- []
    hidden <- [m.sym
        for m in membersIn(t)]
    passed <- []
    level <- below(t, false)
    while level /= []:
        found <- []
        next <- []
        reached <- []
        for w in level:
            e <- w.typ
            if e is Pointer:
                e <- e.elem
            for m in membersIn(e):
                if m.sym not in hidden:
                    x <- Found(member: m,
                      pointer: w.pointer)
                    append x to found
            if e not in passed:
                next <- next +
                    below(e, w.pointer)
            append e to reached
        passed <- passed + reached
        for f in found:
            m <- f.member
            if count([g for g in found if
                    g.member.sym = m.sym])
                    = 1 and
                    m.typ.recv /= none:
                append Field(sym: m.sym,
                    typ: m.typ,
                    nname: m.nname,
                    behindPointer:
                    f.pointer) to out
        hidden <- hidden + [f.member.sym
            for f in found]
        level <- next
    return out

below(t, pointer):
    return [Way(typ: f.typ,
        pointer: pointer or
        f.typ is Pointer)
        for f in embeddedIn(t)]

membersIn(t):
    if t is Interface:
        return t.allMethods
    if t is Struct:
        return (t.fields ?? []) +
            (t.methods ?? [])
    return t.methods ?? []
```

The search goes level by level, like [`find`](../reading/calls.md#fields-and-methods). A name that is found hides the same name further down. If it is there twice on one level, neither counts, and both hide what is below. A field hides a method in the same way, and makes no wrapper: only a method has a receiver in its type. `passed` is there so that the search ends, for a type can contain a pointer to itself. It changes no answer, since all that a second visit could find is hidden by the first. `behindPointer` remembers whether the way went through a pointer, at any of its fields: then even a wrapper for `T` can pass an address on that is not one of its own copy.

Such a wrapper can be a **jump**. If it was given a pointer and the method wants a pointer, the arguments are where the method expects them, except the first, and the wrapper has nothing to do afterwards. `TAILCALL` puts the new receiver into its register and jumps, so the wrapper needs no frame. (Gloss does so on all its machines. In the dump the call has the word `NoInline`: inlining puts it there, and it must leave a jump alone.) If the method can be inlined, that is better still, and the call is an ordinary one. A wrapper that loads a value is never a jump: it passes other arguments than it got.

## Why the runtime must know

A wrapper is a function with a frame on the stack, and the program does not know that it is there. In two places it would show.

**In a trace.** `main.(*Point).area` between the call and `main.Point.area` would be a line that points to no line in the source. The runtime leaves out functions with the mark. If the wrapper itself has failed, in `panicwrap`, its name is wanted, and it stays.

**In `recover`.** A deferred function may stop a panic with `recover()`, but only itself: a function that it calls gets `nil`. The runtime decides this by the stack. Between the frame of `recover` and that of `gopanic`, which runs the deferred functions, there must be the frame of exactly one function. If the deferred call is `defer c.close()` through an interface, the wrapper `(*File).close` is between them, and the count would be two. In the program of this table `close` takes a `File` and `stop` a `*File`, `c` and `s` are interfaces that hold a `*File`, and `run.deferwrap1` is [the closure that `defer` makes](../reading/calls.md) of a call with arguments:

{{check wrappers-frames}}
| Deferred in `run` | Frames with the mark | Frames without it | Recovers? |
| --- | --- | --- | --- |
| `stop()` | | `stop` | yes |
| `s.stop()` | `run.deferwrap1` | `(*File).stop` | yes |
| `c.close()` | `run.deferwrap2`, `(*File).close` | `File.close` | yes |
| `f()`, where `f` is `p.stop` | `(*File).stop-fm` | `(*File).stop` | yes |
| `g()`, where `g` is `c.close` | `Closer.close-fm`, `(*File).close` | `File.close` | yes |
| `h(1)`, where `h` is `stopFor<int>` | `run.deferwrap3`, `stopFor[int]` | `stopFor[go.shape.int]` | yes |
| `fn() { stop(); }()` | | `run.func1`, `stop` | no |
| `recover()` | `run.deferwrap4` | | no |

So functions with the mark are not counted. The compiler hands the mark on in the [record of the function](../ref/program-tables.md), as `funcID` 23, `wrapper`. All functions of these two chapters that only pass a call on have it: the wrappers, the doors of instances, and the closures that keep a dictionary. A jump needs none: when the method runs, the wrapper has no frame.

The rule works in both directions. `defer recover()` calls nothing of the program: there is no function between the two, and nothing is recovered. That stays right only if the closure that the compiler makes around the call has the mark, too.

## What it costs

{{table wrappers-cost}}

Most wrappers are never called. A method of a type that never becomes an interface needs none, but a compile of one package cannot know what others do with the type. [[The linker => 6.5]] drops them.

The column "for shapes" counts wrappers for the shared twins of types, `(*Row[go.shape.int,go.shape.3]).count`. `noteType` is told of every type, and these are types with methods. But no table and no descriptor of a shape can be in a program, so nobody can reach them. Leaving them out would be right.

## How to test yours

Compile a package with `glossc -l -W=2`. The dump prints each function `before devirtualize-and-inline`, and later `before escape`. **The functions that are only in the second list are the wrappers.** Compare their names and their trees with yours. In the head of a function that has the mark stands `Wrapper`. `-l` is needed because the bodies that inlining brings in have types and method values of their own, and more wrappers with them.

Then run something. A program that puts a `nil` pointer, which only `unsafe` can make, into an interface that it calls through has to print the message of `panicwrap`. And a deferred method that recovers, called in each of the ways of the table above, has to stop the panic: this is the one test that finds a missing mark.
