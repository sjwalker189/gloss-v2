title: Typing calls, assignments and statements
tab: Calls and statements
chapter: 3.18
place: 2
need: Required. Embedded fields can be left out: no program can have them.
search: How the Gloss back end types a selector, a call, an assignment and a statement. Looking up fields through embedded ones, method expressions, arguments that are gathered in a list, calls with several results, the forms of an assignment to several places, select, and how go and defer are reduced to a call without arguments and without results.

A call knows its operation only when its parts are known. `f(x)` can be a function, a builtin or a value of an interface, and its arguments may have to be converted, gathered in a list, or taken apart from one call with several results. All that has to be settled before [[the order of evaluation => 3.33]] is fixed. The [rules for reading the pseudocode](typing.md#how-to-read-the-steps) are on the page before, and so are most words that it takes from elsewhere. These come to them:

{{check reading-words}}
| Word | What it gives |
| --- | --- |
| `cut(l, a, b)` | the items of a list from place `a` up to `b`, without `b` |
| `all`, `any`, `first` | whether all items are so, or some, and the first that is, or `none` |
| `nodesBelow(n)` | `n` and all nodes that [a walk](../nodes/walks.md) comes to, not going into names or closures |

## Fields and methods

```pseudo | x.f, where f is a field or a method.
typeSelector(n, as):
    n.x <- value(n.x)
    if n is XDOT:
        for f in find(n.x.typ,
                n.sel).through:
            n.x <- DOT(pos: n.pos, x: n.x,
                sel: f.sym, typ: f.typ,
                implicit: true)
        n.op <- DOT
        n.x <- value(n.x)
    t <- n.x.typ
    if t is Pointer:
        t <- t.elem
        n.op <- DOTPTR
    f <- member(t, n.sel)
    n.selection <- f
    n.typ <- f.typ
    if f.typ is not Func or
            f.typ.recv = none:
        return n
    if t is Interface:
        n.op <- DOTINTER
    else:
        must(identical(n.x.typ,
            f.typ.recv.typ))
        n.op <- DOTMETH
    if Callee not in as:
        n.op <- METHVALUE
        n.typ <- methodType(f.typ, none)
    return n
```

`XDOT` means "some selector", and after typing it is one of five:

{{check reading-selectors}}
| `p` is a `Point`, `q` a `*Point`, `s` an interface | Operation | What it is |
| --- | --- | --- |
| `p.x` | `DOT` | a field of a struct |
| `q.x` | `DOTPTR` | a field behind a pointer |
| `s.sum()` | `DOTINTER` | a method of an interface, called |
| `s.sum` | `METHVALUE` | a method that is kept as a value |
| `p.sum` | `METHVALUE` | the same |

`DOTMETH`, a method of a declared type in front of its `(`, is the fifth. The reader never leaves one, for it writes `s.m(x)` as `S.m(s, x)`: a call of a function that is known, with one argument more.

```pseudo | The field or the method of this name, and the embedded fields that lead to it.
find(t, s):
    level <- [Way(typ: t, through: [])]
    while level /= []:
        found <- [w for w in level
            if member(w.typ, s) /= none]
        if found /= []:
            must(count(found) = 1)
            return found[0]
        next <- []
        for w in level:
            for f in embeddedIn(w.typ):
                append Way(typ: f.typ,
                    through:
                    w.through + [f])
                    to next
        level <- next

member(t, s):
    if t is Pointer:
        t <- t.elem
    if t is Struct:
        f <- first(f for f in t.fields
            if f.sym = s)
        if f /= none:
            return f
    if t is Interface:
        return first(m
            for m in t.allMethods
            if m.sym = s)
    return first(m
        for m in t.methods if m.sym = s)

embeddedIn(t):
    if t is Pointer:
        t <- t.elem
    if t is not Struct:
        return []
    return [f
        for f in t.fields if f.embedded]
```

Gloss has no embedded fields. The packages of the compiler that were translated from Go still have them, and the back end has to compile itself. The search goes level by level, because the field that is less deep hides the others. Two on one level would be ambiguous, which the front end has refused.

```pseudo | Methods as functions.
methodType(t, recv):
    params <- [Field(typ: p.typ,
        isDDD: p.isDDD) for p in t.params]
    if recv /= none:
        params <-
            [Field(typ: recv)] + params
    return Func(params: params,
        recv: none,
        results: [Field(typ: r.typ)
        for r in t.results])

methodExpr(pos, recv, s):
    m <- member(find(recv, s).typ, s)
    return METHEXPR(pos: pos,
        x: typeName(recv), sel: s,
        selection: m, tc: 1,
        typ: methodType(m.typ, recv))

typeName(t):
    if t.node /= none:
        return t.node
    return TYPE(typ: t, tc: 1)
```

## Calls

```pseudo | A call, its arguments, and the builtins.
typeCall(n, as):
    n.fun <- typeNode(n.fun,
        [Value, Callee])
    if n.fun.builtin /= none:
        return typeBuiltin(n, as)
    computeFirst(n)
    n.args <- arguments(n, n.args)
    t <- n.fun.typ
    passed(t.params, n.args, n.isDDD)
    gatherRest(n, t.params)
    if n.fun is DOTINTER:
        n.op <- CALLINTER
    else:
        n.op <- CALLFUNC
    if count(t.results) = 1:
        n.typ <- t.results[0].typ
        if n.fun is NAME and
                n.fun.sym.name =
                "getg" and
                n.fun.sym.pkg.path =
                "runtime":
            n.op <- GETG
    if count(t.results) > 1:
        must(Multi in as or
            Statement in as)
        n.typ <- t.tuple
    return n

passed(params, args, dots):
    before <- now.place
    for i from 0 to count(params) - 1:
        t <- params[i].typ
        if params[i].isDDD and not dots:
            for j from i
                    to count(args) - 1:
                goTo(args[j])
                args[j] <- assigned(
                    args[j], t.elem)
        else:
            goTo(args[i])
            args[i] <- assigned(args[i],
                t)
    now.place <- before

gatherRest(n, params):
    last <- count(params) - 1
    if last < 0 or n.isDDD:
        return none
    if not params[last].isDDD:
        return none
    t <- params[last].typ
    if count(n.args) = last:
        rest <- NIL(pos: n.pos, typ: t,
            tc: 1)
    else:
        rest <- value(COMPLIT(pos: n.pos,
            typ: t, list: n.args[last:],
            implicit: true))
    n.args <- cut(n.args, 0,
        last) + [rest]
    n.isDDD <- true

computeFirst(n):
    f <- n.fun
    if f is DOTINTER:
        f <- f.x
    if not any(m is CALLFUNC, CALLINTER,
            RECV, APPEND, CAP, CLEAR,
            CLOSE, COPY, DELETE, LEN,
            MAKE, MAX, MIN, PANIC, PRINT,
            PRINTLN, RECOVER, UNSAFEADD,
            UNSAFESLICE, UNSAFESLICEDATA,
            UNSAFESTRING, UNSAFESTRINGDATA
            for m in nodesBelow(f)):
        return none
    t <- temporary(now.place, f.typ)
    a <- AS(pos: now.place, x: t, y: f,
        init: [statement(DCL(pos: n.pos,
        x: t))])
    if n.fun is DOTINTER:
        n.fun.x <- t
    else:
        n.fun <- t
    append statement(a) to n.init

typeBuiltin(n, as):
    op <- n.fun.builtin
    if op in [APPEND, DELETE, MAKE, MAX,
            MIN, PRINT, PRINTLN, RECOVER]:
        n.op <- op
        n.fun <- none
        n.tc <- 0
        return typeNode(n, as)
    b <- LEN(pos: n.pos, x: n.args[0])
    if count(n.args) > 1:
        b <- COPY(pos: n.pos,
            x: n.args[0], y: n.args[1])
    b.op <- op
    return typeNode(b, as)
```

In `main` of the running program, `fmt.println` takes any number of values. It is given one, a string:

{{dump ir main before devirtualize-and-inline :: CALLFUNC IsDDD :: ADDSTR string | IsDDD, SLICELIT, CONVIFACE | The call, with the list that `gatherRest` has made. The conversion to `any` stood in the unit already.}}

1. `n.fun` is a name of the class `PFUNC`, so `computeFirst` does nothing.
2. `arguments` finds one value, which is no call with several results.
3. `passed` compares its type, `any`, with that of the elements of the last parameter. They are identical, and `assigned` gives it back.
4. `gatherRest` puts it into a list that is marked `implicit`, and sets `isDDD`. The function has no results, so `n.typ` stays `none`.

Four steps are worth a reason:

- **`arguments`** takes `f(g())` apart if `g` has several results. The call goes to the `init` of the outer one, as an assignment to temporaries, and the temporaries are the arguments. The front end does the same for calls in the source, in [`several`](expressions.md#calls), so that this branch serves other steps of the back end.
- **`gatherRest`** makes the list of a variadic call. Without arguments for it, it is `nil` and not an empty literal: nothing is allocated. `isDDD` is then set, as if the program had written the list itself.
- **`computeFirst`** keeps the order. In `f()(g())` the function comes from a call, and the runtime may be called for the arguments. So the function is computed and kept in a temporary. It must not be done for plain names, or no call could be inlined.
- **`GETG`** is the only function that is known by its name: `getg` of the package `runtime` gives the current task, and is a register.

## Assignments

```pseudo | Assignments, and the several results of a call.
typeAssignment(n):
    if n is ASOP:
        n.x <- value(n.x)
        n.y <- value(n.y)
        written(n.x)
        t <- n.x.typ
        if n.asOp in [LSH, RSH]:
            t <- basic("uint")
        n.y <- fit(n.y, t)
        return n
    if n is AS2:
        return typeSeveral(n)
    if n.y = none:
        n.x <- typeNode(n.x,
            [Value, Assign])
        return n
    n.y <- value(n.y)
    n.x <- target(n.x)
    n.y <- assigned(n.y, n.x.typ)
    if n.x is NAME and n.x.autoTemp:
        n.x.defn <- n
    return n

target(x):
    written(x)
    return x

written(x):
    if x is INDEXMAP:
        x.assigned <- true

typeSeveral(n):
    if count(n.lhs) /= count(n.rhs):
        r <- typeNode(n.rhs[0],
            [Value, Multi])
        n.rhs[0] <- r
        if r is INDEXMAP:
            n.op <- AS2MAPR
        else if r is RECV:
            n.op <- AS2RECV
        else if r is DOTTYPE:
            n.op <- AS2DOTTYPE
            r.op <- DOTTYPE2
        else if r is DYNAMICDOTTYPE:
            n.op <- AS2DOTTYPE
            r.op <- DYNAMICDOTTYPE2
        else:
            must(r.typ is Results)
            n.op <- AS2FUNC
        n.lhs <- [target(x)
            for x in n.lhs]
        if r.typ is Results:
            sameResults(n.lhs,
                r.typ.fields)
        return n
    values(n.rhs)
    for i from 0 to count(n.lhs) - 1:
        n.lhs[i] <- target(n.lhs[i])
        n.rhs[i] <- assigned(n.rhs[i],
            n.lhs[i].typ)
    return n

sameResults(lhs, fields):
    must(all(blank(lhs[i]) or identical(
        lhs[i].typ, fields[i].typ)
        for i in upTo(count(fields))))

resultsKept(n, call):
    a <- AS2(pos: now.place, rhs: [call],
        lhs: [])
    for f in call.typ.fields:
        t <- temporary(now.place, f.typ)
        append DCL(pos: now.place, x: t)
            to a.init
        append t to a.lhs
    append statement(a) to n.init
    return a.lhs

arguments(n, list):
    if count(list) /= 1:
        values(list)
        return list
    x <- typeNode(list[0], [Value, Multi])
    if x.typ is Results:
        return resultsKept(n, x)
    return [x]
```

An assignment of one value to several places has four forms, and what stands on the right decides. For `v, ok = m[k]` it is a map (`AS2MAPR`), for `v, ok = <-c` a channel (`AS2RECV`), for `v, ok = x.(T)` a test of a type (`AS2DOTTYPE`), and otherwise a call (`AS2FUNC`). `written` sets a flag at an index of a map that is written to: [[walk => 3.34]] calls another function of the runtime for it.

The types on both sides of a call with several results must be the same already. The front end uses temporaries wherever they are not.

## Statements

```pseudo | All other statements.
typeStatement(n):
    if n is LABEL:
        return n
    if n is BLOCK:
        statements(n.list)
        return n
    if n is RETURN:
        if n.results = []:
            return n
        n.results <- arguments(n,
            n.results)
        passed(now.func.nname.typ.results,
            n.results, true)
        return n
    if n is SEND:
        n.Chan <- value(n.Chan)
        n.value <- assigned(value(
            n.value), n.Chan.typ.elem)
        return n
    if n is RANGE:
        n.x <- value(n.x)
        n.key <- loopTarget(n.key, n)
        n.value <- loopTarget(n.value, n)
        n.tc <- 1
        statements(n.body)
        return n
    statements(n.init)
    if n is IF:
        n.cond <- fit(value(n.cond), none)
        statements(n.body)
        statements(n.Else)
    else if n is FOR:
        n.cond <- fit(value(n.cond), none)
        n.post <- statement(n.post)
        statements(n.body)
    else if n is SELECT:
        typeSelect(n)
    else if n.tag is TYPESW:
        typeTypeSwitch(n)
    else:
        typeValueSwitch(n)
    return n

loopTarget(x, loop):
    if x = none:
        return none
    if x is not NAME or x.defn /= loop:
        x <- typeNode(x, [Value, Assign])
    written(x)
    return x

typeValueSwitch(n):
    t <- basic("bool")
    if n.tag /= none:
        n.tag <- fit(value(n.tag), none)
        t <- n.tag.typ
    for c in n.cases:
        goTo(c)
        c.list <- [fit(value(x), t)
            for x in c.list]
        statements(c.body)

typeTypeSwitch(n):
    n.tag.x <- value(n.tag.x)
    for c in n.cases:
        c.list <- [value(x)
            for x in c.list]
        statements(c.body)

typeSelect(n):
    for c in n.cases:
        if c.comm /= none:
            c.comm <- received(
                statement(c.comm))
        statements(c.body)

received(s):
    if s is SEND:
        return s
    if s is AS2RECV:
        s.op <- SELRECV2
        return s
    r <- SELRECV2(pos: s.pos, tc: 1,
        lhs: [now.blank, now.blank],
        rhs: [s], init: s.init)
    if s is AS:
        r.lhs <- [s.x, now.blank]
        r.rhs <- [s.y]
        r.def <- s.def
    must(r.rhs[0] is RECV)
    return r
```

A `for` over a value sets its variables itself. They have `defn` leading to the loop, and that is how `loopTarget` tells them from an assignment to a variable that was there.

In a `select` every receive gets one form, `SELRECV2` with two places on the left. What the program does not want is the blank name. So [[walk => 3.37]] has two cases to compile and not five.

## go and defer

`defer f(x, y)` computes `f`, `x` and `y` now, and calls later. The runtime wants something simpler: [a function without arguments and results](../contract/records.md). So the values are kept in temporaries, and a new function, which captures them, makes the call. The first line becomes the two below it:

```text
defer s.show(3);

val t = s;
defer (() => { S.show(t, 3); })();
```

```pseudo | A call that is made later.
typeGoDefer(n):
    n.call <- typeNode(n.call,
        [Statement, Value])
    n.call <- withoutArguments(n)
    n.call.goDefer <- true
    return n

withoutArguments(n):
    call <- n.call
    n.init <- n.init + call.init
    call.init <- []
    if call is CALLFUNC:
        t <- call.fun.typ
        if t.params = [] and
                t.results = []:
            return call
    w <- newClosure(n.pos, n.pos, n.op,
        Func(params: [], results: [],
        recv: none), now.func, 0)
    declareParams(w)
    w.wrapper <- true
    a <- AS2(pos: now.place, lhs: [],
        rhs: [])
    if call is CALLFUNC:
        call.fun <- held(call.fun, w, a,
            n)
    if call is CALLINTER:
        call.fun.x <- hold(call.fun.x, w,
            a, n)
    if call.args /= none:
        call.args <- [held(x, w, a, n)
            for x in call.args]
    else:
        call.x <- held(call.x, w, a, n)
        call.y <- held(call.y, w, a, n)
    if call.rType /= none:
        call.rType <- held(call.rType, w,
            a, n)
    if a.lhs /= []:
        append statement(a) to n.init
    if call is CALLINTER:
        tab <- ITAB(pos: a.lhs[0].pos,
            x: a.lhs[0])
        append statement(CHECKNIL(
            pos: now.place, x: tab))
            to n.init
    w.body <- [call]
    return typeNode(CALL(pos: call.pos,
        fun: w.oClosure, args: []),
        [Statement, Value])

held(x, w, a, n):
    if x = none:
        return none
    if x is LITERAL, NIL, METHEXPR, NEW:
        return x
    if x is NAME and x.class = PFUNC:
        return x
    if x is ADDR and x.x is LINKSYMOFFSET:
        return x
    if x is CONVNOP and
            x.typ is Uintptr and
            x.x.typ is UnsafePointer:
        x.x <- held(x.x, w, a, n)
        return x
    if x is ARRAYLIT, SLICELIT, STRUCTLIT:
        if x.init /= []:
            return hold(x, w, a, n)
        for i from 0 to count(x.list) - 1:
            e <- x.list[i]
            if e is KEY, STRUCTKEY:
                e.value <- held(e.value,
                    w, a, n)
            else:
                x.list[i] <- held(e, w, a,
                    n)
        return x
    return hold(x, w, a, n)

hold(x, w, a, n):
    pos <- now.place
    if hasOwnPlace(x):
        pos <- x.pos
    t <- temporary(pos, x.typ)
    append statement(DCL(pos: pos, x: t))
        to n.init
    t.defn <- a
    append t to a.lhs
    append x to a.rhs
    return captured(pos, w, t)
```

The arguments of a call are in `args`. An operation with one or two operands, such as `PANIC` or `COPY`, has no such field: its operands `x` and `y` are kept. A call without arguments comes to the same lines, and has neither.

What cannot change need not be kept: a constant, a function that is declared, the address of a type's descriptor. In a list literal that gathers the rest of a variadic call, and in a struct literal, the elements are kept one by one, so that the literal is made by the later call and costs nothing if the function never comes to it. If the literal has statements in its `init`, they belong before the `defer`, and then the literal is kept as a whole.

For a call through an interface the nil test comes now, as the language wants: `defer x.close()` with an `x` that is nil stops here and not at the end of the function.

## The struct that a closure is

A function value is the address of a struct. Its first field is the address of the code, and behind it stands what the function has captured. `ClosureType` gives the struct for a node `CLOSURE`, and `MethodValueType` that for a `METHVALUE`, whenever a step asks for its size or makes one:

{{check reading-structs}}
| The function that makes it | The struct |
| --- | --- |
| `fn f(n: int) fn() int { return () => n; }` | `struct { F uintptr; X0 int }` |
| `fn f(n: int) fn() int { var k = n; return () => { k += n; return k; }; }` | `struct { F uintptr; X0 *int; X1 int }` |
| `fn f(p: Point) fn() f64 { return p.sum; }` | `struct { F uintptr; R Point }` |

1. The first field is `F`, a `uintptr`.
2. For each of the closure's `closureVars`, in their order, there is a field `X0`, `X1` and so on. If the variable is `byval`, the field has its type. If not, it is a pointer to that type.
3. The struct is marked as one that is never compared, so that no functions for that are made.

It cannot be a list of words, because the garbage collector has to know which fields are pointers. The names are the same in every package, and so closures that capture alike share one descriptor. `byval` is not known while bodies are read: [[escape analysis => 3.31]] sets it for a variable of at most 128 bytes that is never assigned again and whose address nobody takes. So nobody may ask for this type before.
