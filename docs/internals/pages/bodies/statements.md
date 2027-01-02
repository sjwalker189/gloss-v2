title: Writing a function body
tab: Function bodies
search: How the front end of the Gloss compiler writes the body of a function into the unit: the writer's record, locals by number, captured variables, scopes and positions, declarations, assignments, returns, if, loops, labels, defer, and functions without a name.
need: Required. A first version can leave out labels, `defer` with a block, and values of loops.
chapter: 3.5
place: 1

{{dump unitform Body area :: 0000 :: _tag | stmtAssign, stmtSwitch, exprFieldVal | How the body of `area` begins in the [[unit]]: offset, bytes, field, value. A name stands only where a variable is declared. `useLocal` with 0 is `s`. The switch is what the `match` becomes, by [[3.7]].}}

The [[checker]] leaves `area` as a tree of nodes, as the program was written, with tables beside it: this name is that variable, this expression has this type. The [[back end]] takes a row of numbered elements, `stmtAssign`, `exprFieldVal` and so on, whose bytes [the page of unit codes](../ref/unit-codes.md) gives. This chapter is about the way from one to the other. Three things make it more than copying:

- **The back end knows less.** It has no `match`, no `?`, no template and no named argument. Where the element is missing, others have to do its work.
- **Everything has a type.** `total += 1` is written as an addition of two `f64`, and a value that becomes an `any` as a conversion that no one wrote.
- **Names are gone.** A variable is a number, and the reader finds the number by counting.

This page has the statements, [the next](expressions.md) the expressions, [the third](calls.md) the calls, and [the last](root.md) what is written of the package around the functions. What cannot stand inside of an expression is taken out of it [before the statement is written](hoisting.md).

## What the writer makes

The pseudocode makes the elements as records, one for each code, with the names of the table of codes: `stmtReturn(pos: ..., values: [...])`. To write a record is to write its code and its fields in the order of that table. Four forms are shorter here than there:

- A list of values, `multiExpr`, is a list, or the record `Results` when the results of one call are given out.
- The callee of a call is an expression, a `Bound` (a receiver and its method) or an `Instance` (a function with type arguments). In the file two bools tell which.
- A type is the record of the type, and an [[alias]] stays one: with `type Al = Point;` a `&p` of a `p: Al` has the type `*Al` in the unit, not `*Point`. For the `=` of the pseudocode the two are one type, so nothing converts one to the other. How types, objects and dictionaries are written is the subject of [[3.3]]. A `convRTTI` or an `rtype` is the type, or the two types, that it is about.
- A block has the places where its scope opens and closes.

A few records are no elements and only carry something from one procedure to another: `Typed` has an expression and its type, `Held` a node and its variable, `Into` the variable that a block's value goes to, `Return` says that it goes out of the function. Their fields are named where they are made.

An element refers to another function's body where a function without a name begins. That body is an element of its own.

## What the checker has left

A node has its kind, as in [the syntax tree](../tree/tree.md), and fields for its parts, named as they are read below. The checker adds what it found. This table and its likes on the next pages have all that is read:

{{check bodies-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `pos`, `end`, `children`, `text` | a node | the place of its first byte, that of its last byte, its parts in the order of the text, and its text |
| `top` | a name | the declaration at the top of the file that it stands in |
| `block`, `value`, `returns` | a function | its block, or the expression behind `=>`; the types of its results |
| `stmts`, `tail`, `defers`, `recovers` | a block | its statements; [the one that is its value](../tree/answers.md#the-tail), or `none`; whether a `defer` stands in it; whether one of those can recover a panic. The [body that the writer makes](#the-writer) is a `Body` and no node |
| `names`, `values`, `targets`, `target`, `op` | a declaration, an assignment | the left sides and the right sides. `target` is that of `x++`. `op` is empty for `=`, and `+` for `+=` |
| `init`, `condition`, `then`, `elseIf`, `elseBlock`, `post`, `body` | `if` and `for` | their parts, or `none` |
| `over`, `vars`, `varsPos` | `for x in y` | `y`, the variables, and the place of the first. `vars` of a function are its receiver, parameters and results |
| `found` | `m[k]`, `x.(T)`, `<-c` | the tuple of the type of the value and `bool`, for where both are asked for, or `none` |
| `label`, `stmt`, `expr` | a statement | a label, that of the loop that it stands before, or that which a `break` names; the statement behind a label; the expression that is a statement |
| `leaves`, `through` | a `break` | without a label: the loop that it ends; and whether a `match`, or a label that is before no loop, stands between the two |
| `leftThrough`, `start` | a loop | whether a `break` with `through` ends it; the number of bytes before it in the file |
| `forever`, `goes`, `gives` | a loop, a tail | whether it is a `loop`. The other two are empty, and [filled by the writer](hoisting.md#blocks-that-have-a-value) |
| `name`, `type`, `global`, `fixed`, `symbol` | a variable | `fixed` is true for a `val` and for a parameter that cannot change. `symbol` is the full name of a global object |

Of a type:

{{check bodies-facts}}
| Fields | What they are |
| --- | --- |
| `under`, `core` | the type without its name. `core` is also that of a type parameter all of whose types have one in common |
| `elem`, `elems`, `key` | the element of a list, array, pointer or channel, the value of a map; the parts of a tuple; the key of a map |
| `fields`, `selector`, `default` | the fields of a struct: each has the name that it has in the unit, and its default value or `none` |
| `members`, `hasNil` | the types of a union, and whether `nil` is one more |
| `variants`, `tagAt`, `slots`, `atoms`, `boxed`, `payload` | [[the struct that an enum is => 3.2]]: the variants with their fields, the number of the field for the tag, the types of the fields for the values, the fields that a value goes to, whether it is kept behind a pointer, and the struct there |
| `option` | `*T` for `?*T`, which is a pointer that may be 0. `none` for all others |
| `lacksZero`, `mayLackZero` | whether it has no zero value, and whether that depends on a type parameter |
| `becomes`, `class`, `mayBeText` | the default type of an untyped one; "whole", "float" or "other"; whether it is a `string` or a list of `u8` or `i32` |
| `args`, `origin`, `package`, `hasMethods`, `isPointer` | its type arguments; the generic type; the path of its package; whether it has methods; whether it is a pointer |

The pseudocode is written like that of [the chapter on operands](../operands/modes.md#how-to-read-the-pseudocode), and is held to the compiler in the same way: a check of the site runs it for each function of the tree. Four rules are needed here besides:

- `x is A, B or C` asks for one of several kinds, and all that the list has belongs to the one question. `x is A or B and c` is `(x is A or B) and c`. Else `and` binds more than `or`.
- What is given to a procedure or a record is worked out from left to right. The order counts, since many of them write statements or add a local.
- `l[i:j]` ends with the list, if `j` is beyond it.
- Two variables, types or nodes are `=` if they are the same one, not if they look alike. `index` and `in` ask the same way.

`legacy` is true in [the packages with the older rules](../ref/path-rules.md) and those of the runtime. These words are defined on no page:

{{check bodies-words}}
| Word | What it gives |
| --- | --- |
| `len(l)`, `last(l)`, `indexes(l)` | how many items; the last one; the list 0, 1 and so on, one for each item |
| `index(x, l)` | the place of `x` in the list, or `none` |
| `text(n)`, `join(l, s)` | the number in digits; the texts of the list with `s` between them |
| `quoted(s)`, `unquoted(s)` | the string constant with the text `s`: the file has the bytes of `s` as they are, and the quotes are only written here to tell it from a number; the text without the quote at each end |
| `basic(name)`, `pointerTo(t)` | the record of the type with this name; that of `*t`, with `t` as it is called, also if it is an alias |
| `binaryOp(op)`, `unaryOp(op)` | the name of the back end's [operation](../ref/unit-codes.md): `OADD` for `+`, `ONOT` for `!`. As a prefix both `^` and `~` are `OBITNOT` |
| `before(p, q)` | whether `p` is the earlier place |
| `symbolPath(p)` | the path as it is in a symbol, by [`prefix`](../backtypes/types.md#names-and-packages) |
| `flagBits(marks)` | the bits of [the attributes](../ref/unit-codes.md#attributes-as-bits), joined with `or`: two attributes can have a bit in common |
| `isSpace(c)` | whether `c` is a space, a tab, a line feed or a carriage return. No other character counts |
| `otherChapter(n)` | nothing here: a kind of node of another chapter |

And these are on the next pages. For a first program each is one line: nothing is hoisted, and `conv` is `expr` with a conversion around it.

{{check bodies-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `typeOf`, `expr`, `direct`, `conv` | the type of an expression; its element; the same with several results left apart; its element for a place of a type | [Expressions](expressions.md#three-questions) |
| `as`, `implicit`, `default`, `zero`, `newNumber` | the conversion of an element; the same if one is needed in any case; the type of an untyped constant; a zero value; the number of a copy | [Expressions](expressions.md#conversions) |
| `callTo`, `isTuple` | a call of a function by its symbol; whether the type is a tuple | [Calls](calls.md) |
| `plain`, `needsHoist`, `hoist`, `held` | a statement and before it what it needs; whether something must go before; its writing; the variable that has the value | [Hoisting](hoisting.md) |
| `exprStmt`, `tailStmt`, `sendTail`, `tailValue`, `echoed` | an expression as a statement; the last statement of a block; the note on it; its value; `echo` | [Hoisting](hoisting.md#blocks-that-have-a-value) |

## The writer

A `Writer` is made for each function, and for each function without a name inside.

| Field | What it holds |
| --- | --- |
| `out` | the statements written so far |
| `locals`, `captured` | the variables that have a number: its own, and those of the functions around it |
| `results` | the types of its results |
| `temps`, `numbers` | how many variables the writer has added, for their names; the counter for copies inside of expressions |
| `scope` | the last place where a scope began or ended |
| `loops` | for each loop around, where its value goes |
| `void` | whether it is an arrow function with the result `void` |
| `held` | the expressions that have been worked out before, each with the variable that has the value |
| `over`, `pipe`, `context`, `raw`, `apart` | what an expression means for a moment, on the next pages |

```pseudo | A function with its block or, for a default value or an arrow function, with one expression. begin and finish write statements to a list of their own.
body(f):
    b <- writer(f.pos, f.results, none)
    for v in f.vars: addLocal(b, v)
    if f.block = none:
        return Body(stmts: arrowStmts(b,
            f.value),
            end: f.value.end)
    stmts <- bodyStmts(b, f.block)
    return Body(stmts: stmts,
        end: f.block.end)

writer(pos, results, around):
    temps <- 0
    numbers <- Numbers(next: 0)
    if around /= none:
        temps <- around.temps
        numbers <- around.numbers
    return Writer(out: [], locals: [],
        captured: [], results: results,
        temps: temps, numbers: numbers,
        scope: pos, loops: [],
        void: false,
        pipe: none, context: none,
        held: [], over: [], raw: none,
        apart: none)

emit(b, s):
    append s to b.out

begin(b):
    outer <- b.out
    b.out <- []
    return outer

finish(b, outer):
    stmts <- b.out
    b.out <- outer
    return stmts
```

## Variables are numbers

```pseudo | A local, or a captured variable, by its number.
addLocal(b, v):
    append v to b.locals

useOf(b, v):
    i <- index(v, b.locals)
    if i /= none:
        return "local " + text(i)
    if v not in b.captured:
        append v to b.captured
    return "captured "
        + text(index(v, b.captured))

localOf(b, v):
    return exprLocal(var: useOf(b, v))
```

The receiver, the parameters and the results are the first locals, also those without a name. After them each declaration adds one when it is written. The reader does the same, so no number stands beside a declaration. One variable too many, and all that follow are others: the most common mistake here, and one that shows far away from its cause.

A variable that is not among the locals belongs to a function around this one: a [[captured variable]]. It gets the next number of a second list. The function without a name is written with this list, each as the function around it knows it: there it is a local, or captured in turn.

{{check bodies-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f() int { var a = 1; { var a = 2; a++; } return a; }` | `var a = 1; { var a = 2; a++; } return a;` |
| `fn f(n: int) int { val g = () => () => n; return g()(); }` | `var g = fn() { return fn() { return n; }; }; return g()();` |

The right side of this table is the unit, written so that a person can read it. Types and places are left out, except for a new variable without a value. `.t1` is a variable that the writer added. `{2: x}` is a struct with `x` in its field 2. `‹any›(x)` is a conversion that is not in the program.

## Scopes

A debugger wants to know from where to where a variable lives. So a block has a place where it opens and one where it closes. The places have to go forward: with an [`if val`](#if-and-for) or a hoisted value, statements are written that stand elsewhere in the text, and a scope that closes before it opens would break the tables of the debugger.

```pseudo | A scope opens or closes at p, or where the last one did, if that is later. before compares the line, then the column.
scopeAt(b, p):
    if before(b.scope, p): b.scope <- p
    return b.scope

block(b, n):
    open <- scopeAt(b, n.pos)
    outer <- begin(b)
    for s in n.stmts: stmt(b, s)
    stmts <- finish(b, outer)
    return Block(open: open, stmts: stmts,
        close: scopeAt(b, n.end))
```

## Statements

```pseudo | A statement. goes is set where its value is that of a block, and is used once.
stmt(b, s):
    to <- s.goes
    s.goes <- none
    if to /= none: tailStmt(b, s, to)
    else: plain(b, s)

written(b, s):
    if s is ExprStmt: exprStmt(b, s.expr)
    else if s is Block or UnsafeStmt:
        x <- block(b, s.block)
        emit(b, stmtBlock(block: x))
    else if s is DeclareStmt or VarDecl:
        declare(b, s)
    else if s is AssignStmt: assign(b, s)
    else if s is IncDecStmt:
        op <- "OSUB"
        if s.op = "++": op <- "OADD"
        emit(b, stmtIncDec(op: op,
            place: expr(b, s.target),
            pos: s.pos))
    else if s is ReturnStmt: returns(b, s)
    else if s is IfStmt:
        emit(b, ifStmt(b, s, s.init))
    else if s is ForStmt: loop(b, s)
    else if s is BreakStmt
            or ContinueStmt:
        jump(b, s)
    else if s is LabeledStmt:
        labeled(b, s)
    else if s is DeferStmt:
        emit(b, stmtCall(pos: s.pos,
            op: "ODEFER",
            call: deferred(b, s)))
    else if s is EchoStmt:
        emit(b, echoed(s.pos, s.place,
            conv(b, s.value,
                basic("any"))))
    else: otherChapter(s)
```

`plain` and `tailStmt` are on [the page on hoisting](hoisting.md). `plain` takes out of the expressions what must be a statement of its own, and calls `written`. For a statement without `?`, `match` and the like it does only that. These kinds are written on other pages:

{{check bodies-others}}
| Kind | What it is | Where |
| --- | --- | --- |
| `MatchExpr`, `IfPattern`, `DeclarePattern` | `match`, `if val P = x`, and `val [a, b] = xs`. On the pages of that chapter the last two are an `IfStmt` and a `DeclareStmt` with a `pattern` | [[3.7]] |
| `IsExpr`, `AndPattern` | `x is T`, and an `&&` whose right side knows by it that `x` is a `T`: there a `BinaryExpr` with `narrows` | [[3.7]] |
| `ForOther`, `YieldStmtOther` | a loop over an iterator, there a `ForStmt`, and `yield`, there a `YieldStmt` | [[3.8]] |
| `Element` | `<Div>…</Div>` | [[3.9]] |
| `TypeDecl` | a type inside of a function. Nothing is written in its place: it is an object of the package with a number behind its name | [[3.3]] |
| `ContextName` | the word `context` | a call of the prelude's `Gloss_context`, and `Gloss_setContext` with a copy after a change |
| `GoStmtOther`, `SendStmtOther`, `SelectStmtOther`, `GotoStmtOther` | statements of the [[base layer]] | `stmtCall` with `OGO`, `stmtSend`, `stmtSelect` and `stmtBranch` with `OGOTO`, field by field |
| `FieldExpr` | here one that finds its field or method in an embedded struct, which only the base layer has | one `exprFieldVal` for each step |
| `Literal`, `RangeExpr`, `TypeExpr` | a constant, about which `expr` asks before it looks at the kind; what stands around the `e` of `for x in e`, of which `over` is the `e`; a type | nowhere |
| `SwitchStmt`, `SwitchExpr`, `MatchesExpr`, `FallthroughStmt` | older forms, which the parser knows only to say what to write instead | nowhere |

### Declarations and assignments

```pseudo | Declarations, assignments and returns. A constant writes nothing: its value stands where it is used.
declare(b, s):
    vars <- [n.object for n in s.names]
    if all(v is Const for v in vars):
        return none
    to <- [defined(b, v) for v in vars]
    types <- [none for v in vars]
    for i from 0 to len(vars) - 1:
        if vars[i] is Var
                and vars[i].name /= "_":
            types <- types[:i]
                + [vars[i].type]
                + types[i + 1:]
    emit(b, stmtAssign(pos: s.pos, to: to,
        values: values(b, s.pos, types,
            s.values)))
    return none

defined(b, v):
    if v is not Var or v.name = "_":
        return assignBlank()
    addLocal(b, v)
    return assignDef(pos: v.pos,
        name: v.name, type: v.type)

assign(b, s):
    x <- s.targets[0]
    if s.op = "":
        to <- [place(b, t)
            for t in s.targets]
        types <- [typeOf(b, t)
            for t in s.targets]
        emit(b, stmtAssign(pos: s.pos,
            to: to,
            values: values(b, s.pos,
                types, s.values)))
        return none
    t <- typeOf(b, x)
    if s.op in ["<<", ">>"]: t <- none
    was <- held(b, s)
    if was = none:
        emit(b, stmtAssignOp(
            op: binaryOp(s.op),
            place: expr(b, x), pos: s.pos,
            value: conv(b, s.values[0],
                t)))
        return none
    to <- place(b, x)
    y <- exprBinaryOp(op: binaryOp(s.op),
        x: localOf(b, was), pos: s.pos,
        y: conv(b, s.values[0], t))
    emit(b, stmtAssign(pos: s.pos,
        to: [to], values: [y]))
    return none

place(b, t):
    if t is NameExpr and t.name = "_":
        return assignBlank()
    return assignExpr(place: expr(b, t))

returns(b, s):
    if b.void and s.values = []:
        emit(b, stmtReturn(pos: s.pos,
            values: [zero(basic("void"),
                s.pos)]))
    else:
        emit(b, stmtReturn(pos: s.pos,
            values: values(b, s.pos,
                b.results, s.values)))
```

The order matters. `defined` runs before the values are written, but a value cannot name the new variable. In `val a = a + 1` the checker has already found that the right `a` is the outer one. The types of the left side go to `values`, so that each value is converted. `_` has none and takes what comes.

`x += e` is one element, and works out the place of `x` once. If `e` has to be worked out by statements, [the old value of `x` was kept](hoisting.md#the-order-of-evaluation) before them, and is found with `held`. A shift converts nothing, for both sides may have different types.

```pseudo | The values for a list of places. A value whose place has no type, none, takes the default type of its own.
values(b, pos, types, es):
    if len(es) = 1 and len(types) > 1
            and (results(b, es[0]) /= none
            or isTuple(b, es[0])
            or foundAs(es[0], types)):
        return several(b, pos, types,
            es[0])
    out <- []
    for i from 0 to len(es) - 1:
        append conv(b, es[i], types[i])
            to out
    return out

foundAs(e, types):
    return e.found /= none
        and any(types[i] /= none
            and types[i] /=
                e.found.elems[i]
            for i in indexes(types))

several(b, pos, types, e):
    rs <- results(b, e)
    if rs = none and not isTuple(b, e):
        rs <- e.found.elems
    apart <- rs = none
    if not apart:
        for i from 0 to len(rs) - 1:
            if types[i] /= none
                    and rs[i] /= types[i]
                    and ofItsOwn(
                        types[i]):
                apart <- true
    if apart:
        return elements(b, e, types,
            e.pos)
    if e.results = none: x <- expr(b, e)
    else: x <- direct(b, e)
    out <- []
    for i from 0 to len(rs) - 1:
        to <- types[i]
        if to = rs[i]: to <- none
        append Result(type: rs[i], to: to)
            to out
    return Results(pos: pos, call: x,
        each: out)

ofItsOwn(t):
    return t.under is Union
        or t.option /= none

results(b, e):
    if e.results /= none
            and held(b, e) = none:
        return e.results
    return none

elements(b, e, types, at):
    n <- newNumber(b)
    t <- typeOf(b, e)
    y <- expr(b, e)
    if t.under is not Tuple:
        t <- e.found
        y <- exprGlossPack(pos: e.pos,
            type: t, x: y)
    x <- exprGlossTemp(number: n,
        pos: e.pos, x: y)
    out <- []
    elems <- t.under.elems
    for i from 0 to len(elems) - 1:
        p <- exprFieldVal(x: x,
            pos: e.pos,
            name: "F" + text(i))
        append as(b, at, elems[i], p,
            types[i] ?? elems[i]) to out
        x <- exprGlossTempRef(number: n)
    return out

isVoidList(ts):
    return len(ts) = 1
        and ts[0] = basic("void")
```

A function may have several results, and it may have one that is a tuple. For the first the elements have `multiExpr` with its bool true: one call, and for each result its type and, if the place has another, the conversion to it. This conversion is one that the back end can do alone. A union or a `?*T` is a struct [that the front end puts together](expressions.md#a-value-in-an-enum), so if a place has such a type and the result has not, the results go into a temporary, and each is taken out as a field `F0`, `F1`. A tuple always goes this way.

`v, ok = m[k]` is one element with the index as it is, and the back end sees from the two places that it has to say whether there was a value. The same holds for `x.(T)` and `<-c`. Only if one of the two has to be converted, as with `v: any` and an `int` in the map, is it written like a function with two results, the second a `bool`. For a union they are packed into a tuple `(int, bool)` first.

`exprGlossTemp` is a variable inside of an expression: it works out `x`, keeps it under a number, and has its value. `exprGlossTempRef` reads it again. The numbers count through a function and all functions inside of it.

## The end of a function

```pseudo | The statements of a body, with a mark at the start and an end that the back end accepts.
bodyStmts(b, n):
    if b.results /= []:
        sendTail(n, Return())
    outer <- begin(b)
    if noResult(b, n):
        emit(b, stmtGlossNoZeroResult())
    for s in n.stmts: stmt(b, s)
    ending(b, n)
    return finish(b, outer)

noResult(b, n):
    if legacy or not n.defers:
        return false
    if any(t.lacksZero
            for t in b.results):
        return true
    return not n.recovers and any(
        t.mayLackZero for t in b.results)

ending(b, n):
    if b.results = [] or n.stmts = []
            and not b.void:
        return none
    t <- n.tail
    if t is ExprStmt
            and t.expr.mode /= "NoValue":
        return none
    if n.stmts /= []
            and last(
                n.stmts) is ReturnStmt:
        return none
    if b.void:
        emit(b, stmtReturn(pos: n.pos,
            values: [zero(basic("void"),
                n.pos)]))
    else if last(n.stmts) is ExprStmt:
        emit(b, panics(last(n.stmts).pos,
            "unreachable"))
    return none

panics(pos, message):
    x <- exprConst(pos: pos,
        type: basic("string"),
        value: quoted(message))
    x <- implicit(pos, basic("string"),
        basic("any"), x)
    return stmtExpr(
        x: callTo("panic", pos, [x]))

returnValue(b, v):
    hoist(b, v)
    emit(b, stmtReturn(pos: v.pos,
        values: values(b, v.pos,
            b.results, [v])))

arrowStmts(b, v):
    outer <- begin(b)
    if b.results = []: exprStmt(b, v)
    else if b.void and v.mode = "NoValue":
        exprStmt(b, v)
        emit(b, stmtReturn(pos: v.pos,
            values: [zero(basic("void"),
                v.pos)]))
    else: returnValue(b, v)
    return finish(b, outer)
```

If a body has a result, the value of its last expression is returned. `sendTail` hangs a note on that statement, and `stmt` finds it there.

The back end wants a function with results to end in a `return`, a jump or a panic. A body can end in a `match` that leaves in all arms, or in a call that never returns. The checker has seen that nothing gets past it. The back end cannot, so a `panic("unreachable")` stands behind.

`stmtGlossNoZeroResult` is for a function that defers calls. When a [[deferred call]] [[recovers => recover]] a [[panic]], the function returns what is in its results, which may be a type without a zero value, such as `*T`. With this mark the function panics again instead. For a type parameter the checker refuses such type arguments if the deferred call recovers, and then no mark is needed.

## If and for

```pseudo | If. An else if is one if more in the list of the else.
ifStmt(b, s, init):
    open <- scopeAt(b, s.pos)
    outer <- begin(b)
    if init /= none: stmt(b, init)
    first <- finish(b, outer)
    c <- expr(b, s.condition)
    static <- 0
    k <- s.condition.const
    if k /= none:
        static <- 1
        if k.value = "false":
            static <- 0 - 1
    then <- s.then.end
    if static >= 0:
        then <- block(b, s.then)
    others <- []
    if static <= 0: others <- elseOf(b, s)
    return stmtIf(open: open, pos: s.pos,
        init: first, condition: c,
        static: static, then: then,
        others: others)

elseOf(b, s):
    outer <- begin(b)
    if s.elseIf /= none:
        plain(b, s.elseIf)
    else if s.elseBlock /= none:
        x <- block(b, s.elseBlock)
        emit(b, stmtBlock(block: x))
    return finish(b, outer)
```

`static` is 1 or -1 for a condition that is a constant. Then only one branch is written, and in the place of the other stands nothing, or its end. Code for another machine often calls what this one does not have, and must not reach the back end. The scope has to be passed over all the same.

```pseudo | Loops with a condition.
loop(b, s):
    append s.gives to b.loops
    if s.leftThrough and s.label = none:
        emit(b, stmtLabel(pos: s.pos,
            label: loopLabel(s)))
    if s.over /= none:
        emit(b, rangeLoop(b, s))
    else: emit(b, forLoop(b, s))
    b.loops <- b.loops[:len(b.loops) - 1]

forLoop(b, s):
    open <- scopeAt(b, s.pos)
    init <- clause(b, s.init)
    c <- s.condition
    early <- c /= none
        and needsHoist(b, c)
    if early: c <- none
    if c /= none: c <- expr(b, c)
    post <- clause(b, s.post)
    if early: body <- testedBody(b, s)
    else: body <- block(b, s.body)
    return stmtFor(open: open, pos: s.pos,
        init: init, condition: c,
        post: post, body: body,
        distinct: true)

clause(b, s):
    outer <- begin(b)
    if s /= none: stmt(b, s)
    return finish(b, outer)

testedBody(b, s):
    c <- s.condition
    p <- s.body.pos
    open <- scopeAt(b, p)
    outer <- begin(b)
    hoist(b, c)
    i <- beginIf(b, p)
    x <- exprUnaryOp(op: "ONOT",
        pos: c.pos, x: expr(b, c))
    emit(b, stmtBranch(pos: c.pos,
        op: "OBREAK", label: none))
    endIf(b, i, c.pos, x, p)
    for t in s.body.stmts: stmt(b, t)
    stmts <- finish(b, outer)
    return Block(open: open, stmts: stmts,
        close: scopeAt(b, s.body.end))

beginIf(b, p):
    open <- scopeAt(b, p)
    return Begun(open: open,
        outer: begin(b))

endIf(b, i, pos, c, end):
    stmts <- finish(b, i.outer)
    then <- Block(open: i.open,
        stmts: stmts,
        close: scopeAt(b, end))
    emit(b, stmtIf(open: i.open, pos: pos,
        init: [], condition: c, static: 0,
        then: then, others: []))
```

The condition of a loop is worked out before each round. What has to stand before it as a statement cannot stand before the loop. It goes to the start of the body, with a `break`:

```bodies-written | A condition with ??. The if in the body has the opposite of the condition.
fn f(n: int) int {
	var i = n;
	for (ask(i) ?? 0) > 3 { i--; }
	return i;
}
```

With `distinct` each round has a new variable, so that functions made in the loop do not share one. It is true in all loops.

```pseudo | A loop over a list, an array, a map, a string, a number or a channel.
rangeLoop(b, s):
    t <- typeOf(b, s.over)
    gives <- rangeTypes(t)
    vars <- s.vars
    if len(vars) = 1 and len(gives) = 2
            and t.core is not MapType:
        vars <- [none, vars[0]]
    open <- scopeAt(b, s.pos)
    to <- [defined(b, v) for v in vars]
    x <- expr(b, s.over)
    from <- [gives[i]
        for i in indexes(vars)
        if vars[i] /= none]
    return stmtFor(open: open,
        pos: s.varsPos, to: to, x: x,
        rtype: mapType(t), from: from,
        body: block(b, s.body),
        distinct: true)

rangeTypes(t):
    u <- t.core
    if u is Pointer: u <- u.elem.under
    if u is Slice or Array:
        return [basic("int"), u.elem]
    if u is MapType:
        return [u.key, u.elem]
    if default(u) = basic("string"):
        return [basic("int"),
            basic("i32")]
    if u is Chan: return [u.elem]
    return [default(t)]

mapType(t):
    if t.core is MapType: return t
    return none
```

`for x in xs` with one variable gives the elements of a list and the keys of a map. The back end's loop always gives index and element, so for a list the first place is left empty. The variables are added before `xs` is written, as in a declaration. `rtype` and `from` have the types for which the reader needs [[type descriptors]].

## Labels, break and defer

```pseudo | Jumps, labels, and calls at the end of the function.
jump(b, s):
    label <- s.label
    if s is BreakStmt:
        if label = none and s.through:
            label <- loopLabel(s.leaves)
        if s.value /= none:
            to <- last(b.loops)
            tailValue(b, s.value, to)
            if to is Return: return none
    op <- "OCONTINUE"
    if s is BreakStmt: op <- "OBREAK"
    emit(b, stmtBranch(pos: s.pos,
        op: op, label: label))
    return none

loopLabel(s):
    return s.label
        ?? ".brk" + text(s.start)

labeled(b, s):
    n <- s.stmt
    if n is ForStmt and n.over /= none:
        hoist(b, n.over)
    emit(b, stmtLabel(pos: s.pos,
        label: s.label))
    if n is ForStmt:
        stmt(b, n)
        return none
    open <- scopeAt(b, s.pos)
    inner <- scopeAt(b, n.pos)
    outer <- begin(b)
    stmt(b, n)
    stmts <- finish(b, outer)
    end <- scopeAt(b, s.end)
    emit(b, stmtSwitch(open: open,
        pos: s.pos, init: [], tag: none,
        cases: [Case(open: inner,
            pos: n.pos, values: [],
            stmts: stmts, close: end)],
        close: end))
    return none

deferred(b, s):
    if s.block = none:
        return direct(b, s.value)
    n <- s.block
    f <- writer(n.pos, [], b)
    x <- block(f, n)
    f <- closure(b, f, n.pos, "fn()",
        Body(stmts: x.stmts, end: n.end))
    return exprCall(callee: f, pos: s.pos,
        args: [], spread: false,
        rtype: none)
```

A label can be before any statement, but the back end can only leave a loop or a switch by one. So a block with a label becomes a switch without a value, whose only case has no values and always runs. If a loop with a label hoists something, that comes before the label.

This has a price. A `break` without a label ends the nearest loop, and in the unit the nearest loop or switch. In `for { a: { if c { break; } g(); } }` it would end the block only. So this `break` gets a label, and the loop gets one too if it has none: `.brk` and the place of the loop in the file, which no program can write. A `match` is a switch in the unit as well, and there it is the same.

{{check bodies-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(c: bool) { for { a: { if c { break; } next(); } } }` | `.brk: for { a: switch { { if c { break .brk; } next(); } } }` |

`defer` takes a call. A block after `defer` becomes a function without a name, which is called.

## Functions without a name

```pseudo | A function literal, an arrow function, and what both share. The list of captures is written before the body.
funcLit(b, e):
    f <- writer(e.pos, e.returns, b)
    f.void <- e is ArrowFn
        and isVoidList(e.returns)
    for v in e.vars: addLocal(f, v)
    if e.block /= none:
        stmts <- bodyStmts(f, e.block)
        end <- e.block.end
    else:
        stmts <- arrowStmts(f, e.value)
        end <- e.end
    return closure(b, f, e.pos,
        typeOf(b, e).text,
        Body(stmts: stmts, end: end))

closure(b, f, pos, t, body):
    from <- [Capture(pos: pos,
        var: useOf(b, v))
            for v in f.captured]
    return exprFuncLit(pos: pos,
        signature: t, captures: from,
        body: body)
```

The inner writer collects the captured variables while it writes the body. Only when that is done is the list known, and `useOf` asks the outer writer for each. If the outer one does not have the variable either, that captures it too.

`returns` has the types of the results of the function in the source. The `results` of the writer are the same list. The `results` of an expression are another thing, those of a call that has several.

An arrow function whose result is `void` returns a value all the same: a struct without fields, which takes no bytes. Such functions come about where a generic function has a result `R` and `R` is `void`.

## Cost

Each node is written once, and the elements go to the file as they are made. Only the look whether [something has to be hoisted](hoisting.md#what-has-to-go) goes over a tree again. The compiler keeps the answers.

A list is slow where many locals are looked up. The compiler has a map from variable to number.

## What can wait

For the running program: declarations, assignments, `return`, `if`, blocks, both loops, and calls as statements. Labels, `defer` with a block and arrow functions with `void` can come later. Scopes can all have the place of the function's start; then only a debugger is worse off. The check for a constant condition is needed as soon as you compile the runtime.

## How to test your own

Write a unit, and let the released compiler make a program of it: `glossc -glossunit FILE` takes the unit of a package in place of its source. Then compare the trees, which show a wrong conversion that the program's output does not: compile with `-W=2`, once from your unit and once from the source. The output is that of [the first dump of the back end](../ref/unit-codes.md#how-the-page-is-tested).

Decode the unit and compare element by element with the released one. Take the first difference in the order of the file, because one local too many changes all after it. Good bodies to begin with are short and have one thing each: a variable that hides another, a function in a function that uses the outermost one's parameter, a loop whose condition has a `??`.

These mistakes were planted in the pseudocode of the four pages, and each was found by at least one made program:

{{check bodies-planted}}
| Mistake |
| --- |
| a captured variable is counted among the locals |
| temporaries of a closure begin at 1 again |
| the scope of a block ends where it began |
| a loop hoists its condition once |
| a function that ends in a loop has no end |
| a constant keeps the type of the other side |
| a union has no room for nil |
| append of one list and more values spreads the last |
