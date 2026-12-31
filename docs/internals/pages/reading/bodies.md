title: Reading bodies: statements
tab: Bodies: statements
chapter: 3.20
place: 1
need: Required. Taking large maps out of the initialization can wait.
search: How the Gloss back end reads the body of a function and makes the tree of its statements. Parameters and local variables by number, declarations, loops, switches, select, constant conditions, the temporaries of the compiler, and the function that initializes the package, with pseudocode that is run and compared with the compiler.

{{dump unitform Body area :: 0000 :: _tag | stmtAssign, stmtSwitch, exprFieldVal | The bytes: how the body of `area` begins in the unit.}}

{{dump ir area before devirtualize-and-inline :: .   SWITCH-init :: LITERAL-0 | SWITCH, NAME-main..t2, DOT | The tree: the same `match` after reading.}}

A body is a stream of codes in the order in which the front end wrote them. There are no lengths and no offsets, so it can only be read from the first byte to the last, by a set of procedures that call each other as the forms are nested. Each reads what stands behind its code, makes a node, and has it [typed](typing.md) before it returns. So types go up from the leaves, and every node that a procedure gets is done.

The code names the procedure: for `stmtIf` it is `stmtIf`. The bytes behind each code are in [the reference page](../ref/unit-codes.md), and the pseudocode reads them in that order. The words that it takes from elsewhere, beside those of the pages before:

{{check reading-words}}
| Word | What it gives |
| --- | --- |
| `freshSymbol(name)` | a symbol that no table has |
| `isFalse(v)` | whether a constant is `false` |
| `callsShape`, `shapeCall`, `findDictionary`, `wordOfType` | the work on generic functions, [[in 3.21 => 3.21]] |
| `isZero(v)` | whether a constant is the number 0 |

## The body

```pseudo | A function that was in the queue, or a closure.
readBody(f):
    at <- f.reader
    r <- open(at.unit, Body, at.index)
    r.dict <- at.dict
    r.func <- f
    r.captured <- f.closureVars
    r.locals <- []
    r.temps <- []
    r.closures <- 0
    outer <- now.func
    before <- now.place
    now.func <- f
    now.place <- f.pos
    declareParams(f)
    findDictionary(r)
    for v in f.dcl:
        if v /= r.dictParam:
            addLocal(r, v)
    if callsShape(r):
        shapeCall(r, f, at.method)
    else:
        if bool(r):
            f.body <- readStatements(r)
            if f.body = []:
                f.body <-
                    [statement(blockOf(
                    now.place, []))]
            f.endlineno <- position(r)
        finish(r)
    now.func <- outer
    now.place <- before

declareParams(f):
    t <- f.nname.typ
    params <- t.params
    if t.recv /= none:
        params <- [t.recv] + params
    f.dcl <- []
    declareEach(f, params, PPARAM, "~p")
    declareEach(f, t.results, PPARAMOUT,
        "~r")

declareEach(f, fields, class, prefix):
    for i from 0 to count(fields) - 1:
        s <- fields[i].sym
        if s = none or s.name = "_":
            s <- symbolIn(f.nname.sym.pkg,
                prefix + text(i))
        n <- NAME(pos: fields[i].pos,
            sym: s, typ: fields[i].typ,
            class: class, tc: 1, func: f)
        fields[i].nname <- n
        append n to f.dcl

addLocal(r, v):
    if bool(r):
        v.dictIndex <- wordOfType(r,
            uint(r))
    append v to r.locals
```

**Variables have numbers.** The parameters and results come first, in the order of the signature with the receiver in front. Every declaration adds one to `locals`. A use has the number only. Nothing is ever taken out, not even at the end of a block, and so a number means one variable in the whole body. A closure has its own numbers, and what it takes from outside is in a second list, `captured`.

A result without a name is called `~r0`, a parameter without one `~p0`. These names cannot be written in a program. An empty body gets one empty block, so that it differs from a function that has none.

`callsShape` and `shapeCall` serve [[generic functions => 3.21]]. For any other function `callsShape` is `false`.

## A list of statements

```pseudo | Until the code that ends the list.
readStatements(r):
    out <- []
    kind <- code(r, Statements)
    while kind /= "stmtEnd":
        s <- run(kind, r, out)
        if s /= none:
            append statement(s) to out
        kind <- code(r, Statements)
    return out

labelBefore(out):
    if out /= []:
        last <- out[count(out) - 1]
        if last is LABEL:
            return last.label
    return none

one(list):
    if list = []:
        return none
    if count(list) = 1:
        return list[0]
    return blockOf(list[0].pos, list)

blockOf(pos, list):
    return BLOCK(pos: pos, list: list)
```

`out` is given to each procedure because some have more to say than one statement: a block without need for a node of its own puts its statements there, and a loop looks there for its label, which was the statement before it.

{{table reading-statements}}

`nothing` stands for a procedure that puts its statements into `out` itself, or has none.

## Assignments and declarations

```pseudo | val, var and =, and the operators that assign.
stmtAssign(r, out):
    pos <- position(r)
    new, lhs <- targets(r)
    rhs <- several(r)
    if rhs = []:
        for v in new:
            append statement(AS(pos: pos,
                x: v, init: [DCL(pos: pos,
                x: v)])) to out
        return none
    if count(lhs) = 1 and count(rhs) = 1:
        n <- AS(pos: pos, x: lhs[0],
            y: rhs[0])
    else:
        n <- AS2(pos: pos, lhs: lhs,
            rhs: rhs)
    declareIn(n, new)
    return n

targets(r):
    new <- []
    lhs <- []
    for i from 1 to uint(r):
        kind <- code(r, Assignees)
        if kind = "assignBlank":
            append typeNode(now.blank,
                [Value, Assign]) to lhs
        if kind = "assignExpr":
            append expression(r) to lhs
        if kind = "assignDef":
            pos <- here(r)
            s <- localIdent(r)
            v <- newLocal(r.func, pos, s,
                type(r))
            addLocal(r, v)
            append v to new
            append v to lhs
    return new, lhs

newLocal(f, pos, s, t):
    v <- NAME(pos: pos, sym: s, typ: t,
        class: PAUTO, tc: 1, func: f)
    append v to f.dcl
    return v

declareIn(n, new):
    if new /= []:
        n.def <- true
        n.init <- [DCL(pos: v.pos, x: v)
            for v in new]
        for v in new:
            v.defn <- n

stmtAssignOp(r, out):
    op <- operation(r)
    x <- expression(r)
    pos <- position(r)
    return ASOP(pos: pos, asOp: op, x: x,
        y: expression(r))

stmtIncDec(r, out):
    op <- operation(r)
    x <- expression(r)
    pos <- position(r)
    one <- LITERAL(pos: pos, typ: x.typ,
        val: rounded(1, x.typ), tc: 1)
    return ASOP(pos: pos, asOp: op, x: x,
        y: one, incDec: true)
```

A declaration in the source becomes three things: the variable in the list `dcl` of the function, a node `DCL` in the `init` of the assignment, and the assignment with the mark `def`. The `DCL` is what says at which moment the variable begins, once per turn of a loop. `x++` is `x += 1` with a constant of the type of `x`.

Many positions are read and not used here: where a block or a statement starts, and where it ends. They say from which place to which a variable can be seen, and only [[the tables for debuggers => 6.17]] want that.

```pseudo | The statements that say little more than their bytes.
stmtExpr(r, out):
    return expression(r)

stmtBlock(r, out):
    for s in block(r):
        append s to out
    return none

block(r):
    start <- position(r)
    list <- readStatements(r)
    end <- position(r)
    return list

stmtLabel(r, out):
    pos <- position(r)
    return LABEL(pos: pos,
        label: label(r))

label(r):
    return symbolIn(now.package,
        string(r))

stmtBranch(r, out):
    pos <- position(r)
    n <- BREAK(pos: pos)
    n.op <- operation(r)
    if bool(r):
        n.label <- label(r)
    return n

stmtCall(r, out):
    pos <- position(r)
    n <- DEFER(pos: pos)
    n.op <- operation(r)
    n.call <- expression(r)
    if n is DEFER:
        n.deferAt <- optional(r)
    return n

stmtReturn(r, out):
    pos <- position(r)
    return RETURN(pos: pos,
        results: several(r))

stmtSend(r, out):
    pos <- position(r)
    x <- expression(r)
    return SEND(pos: pos, Chan: x,
        value: expression(r))

stmtGlossNoZeroResult(r, out):
    r.func.noZeroResult <- true
    return none

stmtIf(r, out):
    start <- position(r)
    pos <- position(r)
    init <- readStatements(r)
    cond <- expression(r)
    known <- int(r)
    then <- []
    rest <- []
    if known >= 0:
        then <- block(r)
    else:
        end <- position(r)
    if known <= 0:
        rest <- readStatements(r)
    if known = 0:
        return IF(pos: pos, cond: cond,
            body: then, Else: rest,
            init: init)
    must(cond is LITERAL)
    return one(init + then + rest)
```

A condition that is a constant was decided by the front end, which has not written the other branch. So `if debug` with a `debug` that is false leaves no `IF` behind, and what stands in the branch that is gone is not compiled and mentions nothing.

## Loops and choices

```pseudo | for, match and select.
stmtFor(r, out):
    label <- labelBefore(out)
    start <- position(r)
    if bool(r):
        return rangeLoop(r, label)
    pos <- position(r)
    init <- one(readStatements(r))
    cond <- optional(r)
    post <- one(readStatements(r))
    body <- block(r)
    each <- bool(r)
    if cond is LITERAL:
        if isFalse(cond.val):
            return init
    n <- FOR(pos: pos, cond: cond,
        post: post, body: body,
        distinctVars: each, label: label)
    if init /= none:
        n.init <- [init]
    return n

rangeLoop(r, label):
    pos <- position(r)
    n <- RANGE(pos: pos, label: label)
    new, lhs <- targets(r)
    n.key <- lhs[0]
    if count(lhs) = 2:
        n.value <- lhs[1]
    declareIn(n, new)
    n.x <- expression(r)
    if n.x.typ is Map:
        n.rType <- descriptor(r, pos)
    if n.key /= none and not blank(n.key):
        w, s <- conversionWords(r, pos)
        n.keyTypeWord <- w
        n.keySrcRType <- s
    if n.value /= none and
            not blank(n.value):
        w, s <- conversionWords(r, pos)
        n.valueTypeWord <- w
        n.valueSrcRType <- s
    n.body <- block(r)
    n.distinctVars <- bool(r)
    return n

stmtSwitch(r, out):
    label <- labelBefore(out)
    start <- position(r)
    pos <- position(r)
    init <- one(readStatements(r))
    n <- SWITCH(pos: pos, label: label)
    if init /= none:
        n.init <- [init]
    byType <- bool(r)
    if byType:
        at <- position(r)
        must(not bool(r))
        n.tag <- TYPESW(pos: at,
            x: expression(r))
    else:
        n.tag <- optional(r)
    n.cases <- [readCase(r, byType)
        for i in upTo(uint(r))]
    end <- position(r)
    return n

readCase(r, byType):
    start <- position(r)
    c <- CASE(pos: position(r))
    if byType:
        c.list <- [caseType(r)
            for i in upTo(uint(r))]
    else:
        c.list <- expressions(r)
    c.body <- readStatements(r)
    end <- position(r)
    return c

caseType(r):
    if bool(r):
        return now.nil
    return typeExpression(r)

stmtSelect(r, out):
    label <- labelBefore(out)
    pos <- position(r)
    return SELECT(pos: pos, label: label,
        cases: [readChoice(r)
        for i in upTo(uint(r))])

readChoice(r):
    start <- position(r)
    pos <- position(r)
    comm <- one(readStatements(r))
    body <- readStatements(r)
    end <- position(r)
    if comm is AS and not comm.def and
            comm.y is CONVIFACE:
        t <- temporary(pos, comm.y.x.typ)
        first <- AS(pos: pos, x: t,
            y: comm.y.x, def: true,
            init: [DCL(pos: pos, x: t)])
        comm.y.x <- t
        body <- [comm] + body
        comm <- first
    return COMM(pos: pos, comm: comm,
        body: body)
```

- **A `for` over a map** needs the map's descriptor, for the runtime walks over it. The words for a conversion serve a loop whose variable has another type than the elements.
- **`distinctVars`** says that [[each turn has variables of its own => 3.29]].
- **`break` and `continue`** name a label only if the source does, or if [the front end has put a loop around](../stmts/loops.md).
- **`COMM`** is no operation. The node is a `CASE`, and prints as one, but [its struct](../ref/tree-operations.md#the-structs) is `CommClause`, with the field `comm` in place of a list.
- **In a `select`** the value that is received may have to be converted to an interface. That is work after the choice. So the case receives into a temporary, and the assignment goes to the start of the body.

## Temporaries

```pseudo | Values that must be computed once and used twice.
temporary(pos, t):
    f <- now.func
    v <- newLocal(f, pos,
        freshSymbol(".autotmp_" +
        text(count(f.dcl))), t)
    v.used <- true
    v.autoTemp <- true
    v.esc <- 3
    return v

keptIn(pos, x, init):
    t <- temporary(pos, x.typ)
    append statement(DCL(pos: pos, x: t))
        to init
    a <- AS(pos: pos, x: t, y: x,
        def: true)
    append statement(a) to init
    return t

after(init, x):
    if init = []:
        return x
    if x is NAME, LITERAL, NIL, TYPE,
            METHEXPR:
        x <- CONVNOP(pos: now.place, x: x,
            typ: x.typ, tc: 1)
    x.init <- init + x.init
    return x
```

A temporary is a variable `.autotmp_N`, where `N` is the number of variables that the function has at that moment. The numbers show in dumps, so whoever compares needs the same order. `esc` is 3, "never escapes", until [[escape analysis => 3.31]] looks.

`after` hangs statements in front of an expression. A name, a constant and the like are shared by several places of the tree, so they must not carry statements of one of them: they get an empty conversion around them.

## Package initialization

```pseudo | The function init, and maps that are made by functions of their own.
initialization(r):
    n <- uint(r)
    if n = 0:
        return none
    now.place <- now.noFile
    f <- newFunc(now.noFile, now.noFile,
        symbolIn(now.package, "init"),
        Func(params: [], results: [],
        recv: none))
    declareParams(f)
    f.nname.defn <- f
    f.PackageInit <- true
    append f to now.funcs
    now.func <- f
    r.func <- f
    r.closures <- 0
    r.temps <- []
    for i from 1 to n:
        vars <- [object(r)
            for j in upTo(uint(r))]
        y <- expression(r)
        if count(vars) = 1:
            a <- AS(pos: vars[0].pos,
                x: vars[0], y: y)
        else:
            a <- AS2(pos: vars[0].pos,
                lhs: vars, rhs: [y])
        append statement(a) to f.body
        for v in vars:
            v.defn <- a
    now.func <- none
    r.func <- none
    mapsApart(f)

mapsApart(f):
    made <- 0
    for i from 0 to count(f.body) - 1:
        a <- f.body[i]
        if a is AS and isLargeMap(a):
            s <- symbolIn(now.package,
                "map.init." + text(made))
            made <- made + 1
            g <- newFunc(a.pos, a.pos, s,
                f.nname.typ)
            declareParams(g)
            g.nname.defn <- g
            g.body <- [a]
            append g to now.funcs
            now.func <- f
            f.body[i] <-
                typeNode(CALL(pos: a.pos,
                fun: g.nname, args: []),
                [Statement, Value])
            now.func <- none

isLargeMap(a):
    if a.x is not NAME or blank(a.x) or
            a.x.typ is not Map:
        return false
    below <- nodesBelow(a.y)
    return count(below) >= 20 and not
        any(hasEffect(n) for n in below)
```

The front end has [sorted the global variables](../stmts/order.md). Their values become assignments in one function named `init`, which nobody can call. [[Static initialization => 3.41]] later takes out all that can be laid out in the file.

`var table: Map<...> = {...}` with a large literal is a lot of code that runs at every start, and often the program does not use the table. So if the value is a tree of 20 nodes or more, none of which can do anything but make a value, it goes to a function `map.init.0`. [[The linker => 6.10]] drops the call if nobody reaches the variable.

```pseudo | Whether the node itself, without what is below it, can do more than make a value.
hasEffect(n):
    if n is DIV, MOD:
        return n.y is not LITERAL or
            isZero(n.y.val)
    if n is MAKEMAP, MAKECHAN:
        return n.len is not LITERAL or
            not isZero(n.len.val)
    return n is not NAME, NONAME, TYPE,
        LITERAL, NIL, ADD, SUB, MUL, AND,
        ANDNOT, OR, XOR, LSH, RSH, NOT,
        BITNOT, PLUS, NEG, ANDAND, OROR,
        EQ, NE, LT, LE, GT, GE, PAREN,
        ADDSTR, LEN, CAP, REAL, IMAG,
        COMPLEX, CONV, CONVNOP, CONVIFACE,
        RUNESTR, BYTES2STR, RUNES2STR,
        STR2BYTES, STR2RUNES, ADDR, DOT,
        NEW, COMPLIT, ARRAYLIT, SLICELIT,
        MAPLIT, STRUCTLIT, PTRLIT, KEY,
        STRUCTKEY
```

The list has what is harmless, so that a new operation counts as harmful until somebody has thought about it. An index, a slice and a load through a pointer can panic, and are not in it. Nor is a closure, or a `make` of a list whatever its length.

The names of the closures count on through all values of the initialization: `init.func1`, `init.func2`.

## What is not in the dump

`-W=2` prints the tree, and it is what this chapter is compared with. It does not print everything. Whoever relies on it alone will miss these fields:

| Field | Who needs it first |
| --- | --- |
| `defn` of a name | [[inlining => 3.25]] and [[escape analysis => 3.31]] |
| `label` of a loop, a `break` or a `match` | [[the maker of SSA => 4.8]] |
| `selection` of a field | [[walk => 3.34]] |
| `keySrcRType`, `valueSrcRType` of a loop | [[walk => 3.35]] |
| `noZeroResult`, `wrapper`, `dupok`, `PackageInit` of a function | [[walk => 3.34]], [[wrappers => 3.22]], the linker |
| `endlineno` of a function | [[the maker of SSA => 4.8]], for what a function does at its end |
| `outer` of a captured variable | [[inlining => 3.25]] |
| `ABI`, `cost`, `canDelayResults` and the notes of the parameters, of a function that another compile has made | [[escape analysis => 3.31]], [[inlining => 3.25]] |
| the lists [`externs` and `inits`](unit.md#the-private-root) | [the loop over the package](../backend/queue.md), [[the init task => 3.41]] |

## How to test yours

1. Print your tree as [the page on the dump](../nodes/dump.md) says, before any other step has touched it.
2. Compare it, function by function, with `glossc -W=2`, up to the first step: the parts that begin with `before devirtualize-and-inline`. A package of the library also needs `-std`.
3. Begin with small functions with one form each. The order of the functions does not matter, the numbers of temporaries do.

The compiler's own tree differs from this one in one known case:

{{check reading-faults}}
| The program | What `glossc` does |
| --- | --- |
| `docs/internals/running/readingfault.gl` | bad declaration of .autotmp |

A `defer` whose call has a struct literal with a spread in it, as in `defer S(...s, b: "two").show();`. `glossc` keeps [the parts of the literal](calls.md#go-and-defer) one by one, and leaves the statements of the spread in the later function, where the variables of the outer one do not exist. The page has the rule that is right: a literal with statements is kept as a whole.
