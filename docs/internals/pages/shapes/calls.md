title: Making instances and calling them
tab: Calling instances
chapter: 3.21
place: 4
need: Required with shared bodies.
search: How the Gloss back end makes the instances of generic functions and methods when they are first mentioned, the signature with the dictionary, the small function that stands for an instance, how a call finds the shared body and its dictionary, and the closures for methods of generic types that are used as values.

A mention of an instance has to give three things: the function to call, the dictionary to pass, and the instance itself for whoever wants a value. This page is about where they come from. It takes the place of the words that [the pages on units](../reading/unit.md#objects) and [on bodies](../reading/expressions.md#calls) left open.

## An instance is made

[`objectAt`](../reading/unit.md#objects) reads the object with a dictionary and declares it under the name of the instance. For a function it then calls `instance`, and `instance` decides what this one is.

```pseudo | What becomes of the instance f, whose dictionary is r.dict.
instance(r, f):
    f.dupok <- true
    if r.dict.shaped:
        f.nname.typ <- shapedSignature(f,
            r.dict)
    else if wantsMono(r.dict, 3):
        r.dict.mono <- true
        f.nname.mono <- true
    else:
        append Later(r: r) to now.dicts

shapeLater(l):
    l.r.dict.shapedObject <- objectAt(
        l.r.unit, l.r.index,
        l.r.implicit, l.r.explicit, true)

shapedSignature(f, d):
    t <- f.nname.typ
    recv <- none
    if t.recv /= none:
        recv <- Field(pos: t.recv.pos,
            sym: t.recv.sym,
            typ: t.recv.typ)
    dict <- Field(pos: f.pos,
        sym: symbolIn(f.nname.sym.pkg,
        ".dict"), typ: Pointer(
        elem: Array(len: wordsOf(d),
        elem: basic("uintptr"))))
    return Func(recv: recv,
        params: [dict] +
        copies(t.params),
        results: copies(t.results))

copies(list):
    return [Field(pos: p.pos, sym: p.sym,
        typ: p.typ, isDDD: p.isDDD)
        for p in list]
```

1. **A shared instance** gets `.dict` as its first parameter. A receiver stays in front of it. The other parameters are copied, not shared: a function keeps the variable of each parameter in the field `nname` of its signature, and later steps look for it there. Nothing on these pages would show a shared field. The function whose parameters were declared first would lose them.
2. **One that shares nothing** is marked, and is then a function like any other. [The next page](single.md) says which these are.
3. **A door** needs its shared instance. That is not read at once but put off, in a list. The arguments can be types in the middle of their own declaration: `struct Node<T> { at: ?*Held<Node<T>> }` mentions `Held<Node<int>>` while `Node<int>` is read, and a type has no shape before it is complete. [`readBodies`](../reading/unit.md#the-private-root) empties this list before it reads the next body.

An instance of a type is treated the same way by `ObjType`: it is put into `now.dicts`, and its shared twin is read later. Its methods come with it, all of them, whether anybody calls them or not.

All get the flag `DUPOK`. Any package may make the same instance, and the linker takes the first it finds.

## The door

```pseudo | The body of a function that only passes its arguments on.
callsShape(r):
    return isInstance(r.dict) and
        not r.dict.shaped and
        not r.dict.mono

shapeCall(r, f, m):
    args <- parameterNames(f)
    g <- r.dict.shapedObject
    first <- []
    if m /= none:
        g <- shapedMethod(f.pos, g, m)
        first <- [args[0]]
        args <- args[1:]
    d <- addressNode(f.pos,
        dictionaryName(r.dict))
    tailCall(f, f.pos, g,
        first + [d] + args, g.typ)

parameterNames(f):
    return [v for v in f.dcl
        if v.class = PPARAM]

tailCall(f, pos, g, args, t):
    f.wrapper <- true
    call <- typeNode(CALL(pos: pos,
        fun: g, args: args,
        isDDD: any(p.isDDD
        for p in g.typ.params)),
        [Statement, Value])
    if count(t.results) > 1:
        call.typ <- t.tuple
    if t.results /= []:
        call <- statement(RETURN(pos: pos,
            results: [call]))
    append call to f.body
```

{{dump ir boxed[main.Point] before devirtualize-and-inline in running/shapes.gl | ADDR, .dict.boxed | The door of `boxed<Point>`: the call with the dictionary in front. The argument needs no conversion that does anything, for a `Point` and its shape are one type to the machine.}}

- The body in the unit is not read for a door. Its element is opened when the shared instance is compiled, with the dictionary of that one.
- In a method the receiver stays first, and the dictionary comes behind it.
- `isDDD` says that the last argument is the list itself, and must not be put into one again.
- `f.wrapper` is a mark for the runtime: this function is none that the program knows. [The next chapter](../wrappers/methods.md#why-the-runtime-must-know) needs it.

`t` is the type of the function that is called. Its results give the call its type. `g.typ` would do here, but for [a method](../wrappers/methods.md#the-body) the two differ in the names of the results, which a dump shows.

The door is a real call and no jump. It has one argument more than it was given, and no room for it in the frame of its caller.

## A mention in a body

```pseudo | An instance of a function in the body of r: the instance itself or none, the function to call, and its dictionary or none.
instanceRef(r, pos):
    if bool(r):
        k <- uint(r)
        i <- r.dict.subdicts[k]
        if not r.dict.mono:
            f <- objectAt(r.unit, i.index,
                [], typesAt(r.unit,
                i.args, r.dict), true)
            return none, f, subdictionary(
                r, pos, k,
                f.typ.params[0].typ)
    else:
        i <- instanceOf(r)
    explicit <- typesAt(r.unit, i.args,
        r.dict)
    w <- objectAt(r.unit, i.index,
        [], explicit, false)
    if w.mono:
        return w, w, none
    f <- objectAt(r.unit, i.index,
        [], explicit, true)
    return w, f, addressNode(pos,
        dictionaryOf(r.unit, i.index,
        explicit))

subdictionary(r, pos, k, t):
    return value(CONVNOP(pos: pos, typ: t,
        x: wordAt(r, pos,
        subdictionaryAt(r.dict, k))))

exprFuncInst(r):
    pos <- position(r)
    w, f, d <- instanceRef(r, pos)
    if w /= none:
        return w
    return curried(r, pos, f, d, none)
```

The first value in the unit says whether the arguments depend on the parameters of the function that is being read. If they do, only a number in `subdicts` follows.

1. **In a shared body** the real arguments are not known, so there is no door and no symbol of a dictionary. The function is the shared instance for the shapes, and its dictionary is a word of ours.
2. **Everywhere else** the arguments are known, also in a single instance. The dictionary has a symbol. The shared instance is called with its address, and no door is gone through.

`exprFuncInst` is an instance as a value, `val f = boxed<Point>;`. Outside of shared bodies that is the door, a function that needs nothing. In a shared one it is a closure, which keeps the dictionary.

Neither a function nor a type with methods can be declared in a function. So what a body calls has no `implicits`, and `objectAt` gets an empty list for them.

`objectAt` is asked for the door in the second case even if the door is only passed over, since it is what says whether the instance shares its body. So a door is compiled for each instance that a program calls, and [[the linker leaves it out => 6.5]] if nobody has taken its address.

## Methods

```pseudo | A method of a type that depends on parameters: the method, the function to call, and its dictionary, each may be none.
parameterMethod(r, pos, recv, s, t):
    k <- uint(r)
    if r.dict.mono:
        m <- methodExpr(pos, recv, s)
        return m, m, none
    r.receiver <- receiverAt(r.dict, k)
    f <- value(CONVNOP(pos: pos,
        typ: methodType(t, recv),
        x: addressOf(pos,
        wordAt(r, pos, k))))
    return f, f, none

instanceMethod(r, pos, recv, s, k):
    if k /= none:
        i <- r.dict.subdicts[k]
        if not r.dict.mono:
            f <- shapedMethod(pos,
                objectAt(r.unit, i.index,
                [], typesAt(r.unit,
                i.args, r.dict), true), s)
            return none, f, subdictionary(
                r, pos, k,
                f.typ.params[1].typ)
    else:
        i <- instanceOf(r)
    explicit <- typesAt(r.unit, i.args,
        r.dict)
    f <- shapedMethod(pos, objectAt(
        r.unit, i.index, [], explicit,
        true), s)
    d <- addressNode(pos, dictionaryOf(
        r.unit, i.index, explicit))
    if recv = none:
        return none, f, d
    return methodExpr(pos, recv, s), f, d

shapedMethod(pos, o, s):
    if o is TYPE:
        m <- first(m
            for m in o.typ.methods
            if m.sym = s)
        return methodExpr(pos,
            m.typ.recv.typ, s)
    recv <- o.typ.recv.typ
    name <- symbolIn(s.pkg, s.name +
        behind(o.sym.name,
        methodSymbol(recv, s).name))
    return METHEXPR(pos: pos,
        x: typeName(recv), sel: name,
        tc: 1, typ: methodType(o.typ,
        recv), selection: Field(
        pos: o.pos, sym: name,
        typ: o.typ, nname: o))
```

There are two kinds, and they are quite different.

**A method of a parameter.** In `Best<T Measured>`, `x.area()` with an `x` of the type `T` calls a function that the shared body cannot name. Its address is a word of the first group, and `CONVNOP` makes a function of it whose first parameter is the receiver. A value of a function type in Gloss is [a pointer to a place that has the address of the code](../reading/expressions.md#closures). The word is such a place itself. So the value is the address **of the word** and not the word: that is the `addressOf`.

**A method of a generic type.** `b.offer(x)` on a `Best<Point>` calls the method `offer` of the shared twin, and passes the dictionary of the type. All methods of a type have one dictionary, with what any of them needs, so the front end puts all their uses into one element. `shapedMethod` finds the method:

- If the object is a type, it is among its methods.
- A method with parameters of its own, `with<A>`, is an object by itself, for the type cannot list all its instances. The object is a function with a receiver, called `Best[go.shape.struct {...}].with[go.shape.string]`. In the tree it is a `METHEXPR` like any method, with the name `with[go.shape.string]`: what is left when the text of the type and the plain method, `Best[go.shape.struct {...}].with`, is taken from the front.

## A receiver that is loaded now

`x.m` with a pointer `x` and a method that takes the value is `(*x).m`: the value is loaded where `x.m` stands in the program. With known types the front end writes that load. For an `x` of the type `T` it cannot, for `T` may be a pointer or not. In a [single instance](single.md) the type is known, and [`exprCall`](../reading/expressions.md#calls) loads. In a shared body the word of the method is the method of `*Point`, a [wrapper](../wrappers/methods.md) that loads when it is called. That is too late if anything can happen before:

- `val f = x.area;` calls it any time later;
- `defer x.area();` calls it at the end of the function;
- `x.scaled(next())` calls it when `next` has run, which may have changed what `x` points to.

In these three cases, and only in them, the body asks the dictionary whether the method wants a copy, and gives the wrapper a pointer to that.

```pseudo | The receiver x for a method that is called later. k is the word that says what the method takes, or none.
ownReceiver(r, pos, x, k):
    if k = none or
            x.typ is not Pointer:
        return x
    p <- value(CONVNOP(pos: pos, typ:
        symbol("unsafe",
        "Pointer").def.typ, x: x))
    c <- typeNode(CALL(pos: pos,
        fun: symbol("go.runtime",
        "ownReceiver").def,
        args: [dictionaryWord(r, pos,
        k), p], isDDD: false),
        [Statement, Value])
    return value(CONVNOP(pos: pos,
        typ: x.typ, x: c))

mayWrite(n):
    return any(m is CALL, CALLFUNC,
        CALLINTER, CALLMETH, APPEND,
        COPY, CLEAR, DELETE, RECV,
        RECOVER, AS, AS2, ASOP
        for m in nodesBelow(n))
```

`runtime.ownReceiver(e, x)` is `x` if `e` is 0. Else `e` is the descriptor of an `E`: it allocates one, copies `*x` into it and returns its address. For a null pointer it stops the program, as the load would. `r.receiver` is the word of the method that `methodRef` has read last. A shape that is no pointer needs none of this, since the value itself is what is passed or kept.

## Methods and functions as values

```pseudo | A value that depends on a dictionary is a closure that keeps it.
itsReceiver(pos, x, m):
    want <- m.selection.typ.recv.typ
    if x.typ is Pointer and
            identical(x.typ.elem, want):
        return value(DEREF(pos: pos,
            x: x, implicit: true))
    return x

curried(r, pos, f, x, d):
    kept <- [f, x]
    if d /= none:
        append d to kept
    init <- []
    params <- unplaced(f.typ.params)
    t <- Func(recv: none,
        params: params[count(kept) - 1:],
        results: unplaced(f.typ.results))
    g, inner <- closureOver(r, pos, t,
        kept, init)
    declareParams(g)
    outer <- now.func
    now.func <- g
    tailCall(g, pos, inner[0],
        inner[1:] + parameterNames(g),
        inner[0].typ)
    now.func <- outer
    return after(init, g.oClosure)

wrapped(r, pos, recv, path, deref, addr,
        f, d):
    kept <- [f]
    params <- unplaced(f.typ.params)
    params[0].typ <- recv
    if d /= none:
        append d to kept
        params <- [params[0]] + params[2:]
    init <- []
    t <- Func(recv: none, params: params,
        results: unplaced(f.typ.results))
    g, inner <- closureOver(r, pos, t,
        kept, init)
    declareParams(g)
    outer <- now.func
    now.func <- g
    args <- parameterNames(g)
    x <- args[0]
    for k in path:
        x <- fieldOf(pos, x, k)
    if deref:
        x <- DEREF(pos: pos, x: x, tc: 1,
            typ: x.typ.elem,
            implicit: true)
    if addr:
        x <- addressOf(pos, x)
        x.implicit <- true
    args <- [x] + args[1:]
    if d /= none:
        args <- [args[0], inner[1]] +
            args[1:]
    tailCall(g, pos, inner[0], args,
        inner[0].typ)
    now.func <- outer
    return after(init, g.oClosure)

closureOver(r, pos, t, kept, init):
    r.closures <- r.closures + 1
    g <- newClosure(pos, pos, CLOSURE, t,
        r.func, r.closures)
    inner <- []
    for i from 0 to count(kept) - 1:
        x <- kept[i]
        if x is METHEXPR or x is NAME and
                x.class = PFUNC:
            append x to inner
        else:
            v <- keptIn(pos, x, init)
            append captured(pos, g, v)
                to inner
            if x.typ is Interface:
                append statement(CHECKNIL(
                    pos: pos,
                    x: ITAB(pos: pos,
                    x: v))) to init
    return g, inner

unplaced(list):
    return [Field(pos: now.noFile,
        sym: p.sym, typ: p.typ,
        isDDD: p.isDDD) for p in list]
```

`curried` is for `b.offer` without a call: the receiver and the dictionary are computed now and kept, and the rest are parameters. `wrapped` is for `Best<Point>.offer`, where the receiver is a parameter too, and keeps the dictionary alone. The name `inner[0]` stands for the function: a function with a name needs no place in the closure, and one that came out of a dictionary does.

- What is kept is put into a temporary first. The program may change `b` later, and `b.offer` has the old one.
- The value `x.area` of an interface that is `nil` must fail where it is written, and not later where it is called. `CHECKNIL` reads the table of `x` for that. Only the receiver can be an interface: the others in `kept` are a function and a dictionary.
- The parameters are `unplaced`: they get the position that no line of the program has.
- Where the arguments are known, as in `main`, `b.offer` needs no closure of this kind. It becomes an ordinary [`METHVALUE`](../wrappers/methods.md#a-method-as-a-value) of the method `(*Best[main.Point]).offer`, which is the door. It looks for its method in the type of the receiver. If that is the result of a call, say `best<Point>().offer`, the function that was called is the shared one, and its result has shapes in its type. The front end knows this and puts [`exprReshape`](../reading/expressions.md#conversions) around the call, which gives it the real type back. A method with parameters of its own always takes the closure.
- In a shared body, `x.area` with an `x` of the type `T` is `curried` as well, with the receiver that `ownReceiver` gives.
- In a [single instance](single.md) it is a `METHVALUE`. If `T` is `*Point`, the method wants a `Point`, and `itsReceiver` loads it. Everywhere else the front end has written the load.

**What goes wrong otherwise.** If the dictionary is passed before the receiver, a method works for no type and shows it at once. Harder to find: a mention in a shared body that asks for the door of an instance of shapes. There is none, and the dictionary of such an instance would have words with shapes in them. The `must` at the start of [`dictionaryName`](words.md#writing-one) stops there. It costs nothing, and finds nearly every mistake on this page.
