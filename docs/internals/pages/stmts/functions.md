title: The body of a function
tab: Functions and statements
chapter: 2.13
place: 1
need: Required.
search: How the Gloss checker goes through the body of a function: what it keeps about the function around, scopes, the dispatch over all statements, an expression as a statement, val and var with and without a type, assignment, compound assignment, counting up, and names that are never used, with pseudocode.

```stmts-steps | The body of `main`, statement by statement: how deep it lies, what is declared by it, and with which type.
main
```

An expression gives a type. A statement gives none, but it leaves something behind. `var total = 0.0` leaves a name with the type `f64`, and the line `total += area(s)` can only be checked because of it. The `for` leaves an `s` that is gone after its `}`. So the way through a body is a walk in the order of the text, with a record of what holds at each place.

What comes in is the tree of a body and the [[signature => 2.7]] of its function. What goes out are the types of the names, the messages, and for the expressions inside [the records of the last chapter](../operands/modes.md).

The chapter has four pages. This one has the walk and the statements that declare and assign. [Loops](loops.md) are next, with `break`, labels, `defer` and `yield`. Then comes the question [whether the end of a body can be reached](ends.md), and last [`return` and functions without a name](arrows.md).

## What is kept

The pseudocode is written like [that of expressions](../operands/modes.md#how-to-read-the-pseudocode), and it is run beside the compiler in the same way. `here` is a record that all procedures share. It has what is known at the place where the walk is:

| Field of `here` | What it holds | At the start of a declared function |
| --- | --- | --- |
| `fn` | the function around, as below | `none` |
| `loops` | the loops around, the innermost last. Each is the [tail](values.md) that it gives its value to, or `none` | empty |
| `names` | the `val`s and `var`s so far, each with its token | empty |
| `unset` | the variables that [need a value before they are read](assigned.md) | empty |
| `paths`, `ways`, `jumps` | what [tests have shown](narrowing.md#a-list-that-walks): what is known here, what the last `&&` or `\|\|` has shown, and what `break` and `continue` take along | empty, `none`, empty |
| `top`, `body` | the declared function, or the arrow function that stands outside of all; the arrow function or the block of a `defer` that the walk is in | the node, `none` |
| `open` | the variables that [other code can change](losing.md#functions-and-defer) from this place on | those on which a method is called that might |
| `stored` | the left side of the assignment that is looked at, or the `x` of `x++` | `none` |

The function around is a record too, a `Function`:

| Field | What it holds |
| --- | --- |
| `results` | the types of the results. Empty if there are none |
| `infer` | true for an arrow function whose result is still to be found |
| `found` | the result that was found, or `none` |
| `bare` | whether a `return` without a value was met. Only used with `infer` |
| `named` | whether the results have names, so that `return` alone will do |
| `generator` | whether the body [yields](loops.md#yield) |
| `optional` | whether the value may be left out, because it is a `void` |

A record is one thing, not a copy: `here.fn.bare <- true` is seen by whoever has the function.

## Around the body

```pseudo | A declared function, a method or init. d is its node, sig its signature. enter makes a new innermost scope, leave drops it, and bring puts a variable into it. code(e) is the text of a node.
declaredFn(d, sig):
    begin(d)
    enter()
    for i from 0 to len(d.params) - 1:
        if d.params[i].defaultValue
                /= none:
            preset(d.params[i],
                sig, i)
    if d.body /= none:
        if sig.recv /= none:
            bring(sig.recv)
        for v in sig.params
                + sig.results:
            bring(v)
        unsetIn(sig.results, d)
        filled(d, sig)
        finish(d.body)
    leave()

begin(d):
    here.fn <- none
    here.loops <- []
    here.names <- []
    here.unset <- []
    here.paths <- []
    here.ways <- none
    here.jumps <- []
    here.top <- d
    here.body <- none
    here.open <- [o
        for o in givenAway(d, none)
        if o.by /= none]

unsetIn(vs, at):
    for v in vs:
        if v.name not in ["", "_"]
                and noZero(v.typ):
            error(at, "named result",
                v.name, noValue(v.typ))

filled(d, sig):
    b <- d.body
    fn <- Function(
        results: [r.typ
            for r in sig.results],
        infer: false, found: none,
        bare: false,
        named: sig.results /= []
            and sig.results[0].name
                /= "",
        generator: yields(b),
        optional: false)
    t <- none
    if fn.results /= []
            and not fn.generator:
        t <- tail("function", none,
            true)
        t.ret <- true
    within(b, fn, t)
    if t /= none and tailOf(b) = none
            and not ends(b):
        error(closing(b),
            "missing return")

within(b, fn, t):
    outer <- here.fn
    loops <- here.loops
    here.fn <- fn
    here.loops <- []
    statements(b, t)
    here.loops <- loops
    here.fn <- outer

finish(b):
    assignedFirst(b)
    for n in here.names:
        if not used(n[0]):
            error(n[1], "unused",
                n[1])
```

The parameters stand in the same scope as the names of the body. So `val r = 1;` in the body of `fn area(r: f64)` puts another `r` in the place of the parameter, without a message. `sig.recv` is the `self` of a method. The default values are looked at before the parameters are there, since a default cannot use one. A result with a name begins with the zero value of its type. So the type has to have one, and [`needsValue`](assigned.md#which-variables) adds those of which a value of zeros would be a lie.

`Tail` is the record of [the next chapter](values.md): it says where a value goes that ends a block. `tailOf(b)` is [the statement that gives a block its value](../tree/answers.md#the-tail), or `none`, and `closing(b)` its `}`. `ends(b)` says that [the end of the body is not reached](ends.md).

`finish` comes when all is known. It is called for the outermost function only, and for an arrow function that stands outside of every function. An inner function shares `here.names` with the outer one. If the body has no `}`, or the parser has reported a syntax error at a place between the `{` and the `}`, then "missing return" and `assignedFirst` are left out: a body that was cut short says nothing about its end.

`used(o)` says whether [the search for a name](../operands/modes.md#names) has found this object anywhere but as [the whole left side of a plain `=`](#assignment). A name `_` is never entered, and so never reported.

```pseudo | The default value of the parameter p, which is number i. isZeroOf(v) is true for T(), the zero value of a type parameter.
preset(p, sig, i):
    v <- p.defaultValue
    if p.isVariadic:
        error(v, "variadic default")
        return none
    t <- sig.params[i].typ
    x <- valued(v, t)
    if x.mode in [Variable, Value]
            and sig.tparams /= []
            and not isZeroOf(v):
        error(v, "default not constant",
            v, operand(x))
    else:
        fit(x, t, v, "default value")
```

## Statement by statement

```pseudo | A block, the statements in it, and one of them. t is where the value of the last one goes, or none.
block(b, t):
    enter()
    statements(b, t)
    leave()

statements(b, t):
    last <- tailOf(b)
    for s in b.stmts:
        if last /= none and s = last:
            statement(s, t)
        else:
            statement(s, none)

statement(s, t):
    if s is Block: valueBlock(s, t)
    if s is ExprStmt:
        if t = none: alone(s.expr)
        else: tailValue(s.expr, t)
    if s is DeclareStmt:
        declare(s, false)
    if s is VarDecl or ConstDecl:
        localDecl(s)
    if s is AssignStmt: assign(s)
    if s is IncDecStmt: step(s)
    if s is IfStmt: branch(s, t)
    if s is ForStmt: loop(s, t)
    if s is ReturnStmt:
        returned(s.values, s)
    if s is BreakStmt:
        breaks(s)
        carried(s)
    if s is ContinueStmt:
        jump(s, "continue", s)
        carried(s)
    if s is LabeledStmt: labelled(s)
    if s is DeferStmt: deferred(s)
    if s is YieldStmt: yielded(s)
    if s is EchoStmt: echoed(s)
    if s is UnsafeStmt:
        if shrunk and not mayBeUnsafe():
            error(s, "unsafe, no import")
        block(s.body, none)
    if s is SelectStmt: ofSelect(s)
    if s is FnDecl:
        error(s, "function inside",
            s.name)
    refused(s)
    if s is SendStmt: changedByCall()
```

`carried` takes [what is known](narrowing.md#arms-blocks-and-labels) to the place where the jump goes. `refused` has a message for each form that is no longer in the language: `goto`, `fallthrough`, and outside of [the packages that make tasks](../ref/path-rules.md) `go`, `select` and `ch <- v`. In these packages [`ofSelect`](loops.md#break-and-continue) looks at a `select`. A type that is declared inside a function is [[resolved => 2.7]] in the scope where it stands, and its name holds from there on.

`if`, which has the most to do, is on [the page on narrowing](narrowing.md#an-if). `unsafe { }` is a block. `mayBeUnsafe()` says that the file imports `std.unsafe`. What may only stand in such a block is told in [[2.11]].

```pseudo | An expression that stands alone, and echo. unparen takes parentheses away.
alone(e):
    if e is MatchExpr:
        note(e, matched(e, none, false))
        return none
    x <- expr(e, none)
    if x.mode in [Invalid, NoValue]:
        return none
    if e is CallExpr and code(e.callee)
            = "inspect"
            and len(e.args) = 1:
        error(e, "inspect alone", e,
            e.args[0].value)
    else if not droppable(e):
        error(e, "not used", e)
    else if shrunk and makes(e):
        error(e, "makes a value", e)

droppable(e):
    return e is CallExpr or TryExpr
        or e is BinaryExpr
            and e.op = "|>"
        or e is PrefixExpr
            and e.op = "<-"

calleeOf(e):
    if e is CallExpr:
        return unparen(e.callee)
    if e is BinaryExpr:
        if e.rhs is CallExpr:
            return unparen(
                e.rhs.callee)
        return unparen(e.rhs)
    return none

makes(e):
    f <- calleeOf(e)
    if f = none: return false
    if isVariant(f) or code(f) in
            ["Some", "Ok", "Err"]:
        return true
    if modeOf(f) = BuiltinMode:
        return code(f) not in acting()
    return modeOf(f) = TypeExpr

acting():
    return ["panic", "recover", "print",
        "println", "close", "delete",
        "clear", "copy"]

echoed(s):
    for v in s.values:
        settled(expr(v, none), v)
    changedByCall()
    if len(s.values) > 1:
        error(s.values[1], "one echo")
```

The result of a call may be dropped, for the call may have done something. What was only computed may not: `n + 1;` is an error, and so is `int(r);`, which is written like a call but [[makes a value => 2.11]]. `xs.pop()?;` may stand alone too, because `?` can leave the function. `isVariant(f)` says that the checker has noted [a variant](../operands/parts.md#variants) for the node.

A `match` that stands alone is looked at with false for its last argument: [no value is wanted](values.md#a-match) of its arms.

{{check stmts-says}}
| In a function | What the checker says |
| --- | --- |
| `n + 1;` | `n + 1 is not used` |
| `double(n);` | accepted |
| `int(r);` | `int(r) is not used: it makes a value, and runs nothing` |
| `Some(n);` | `Some(n) is not used: it makes a value, and runs nothing` |
| `if c { 1 }` | `1 is not used` |
| `n \|> double;` | accepted |
| `n \|> f64;` | `n \|> f64 is not used: it makes a value, and runs nothing` |
| `inspect(n);` | `inspect(n) returns n formatted as a string and prints …` |
| `echo n, r;` | `echo prints one value: write an echo for each, or echo (a, b)` |
| `fn inner() {}` | `a function is declared at package level or in …` |

A message that is cut short here ends with …, and [the reference page](../ref/stmts-messages.md) has it whole. The examples of the chapter stand in this function, and `Pen`, `double` and the others are beside it in the same file:

{{code docs/internals/running/stmts.gl ask}}

## val and var

```pseudo | val a = v, var a = v, val a, b = v, w and val a, b = t. tested is true for the names of an if val or a for val. unpack binds the names of a pattern, and testsName(n) says that the name n is one, a variant or a constant.
declare(d, tested):
    ts <- d.targets
    vs <- d.values
    if d.pattern /= none
            or any(t is not NameExpr
                for t in ts)
            or tested
            and testsName(ts[0]):
        unpack(d, tested)
        return none
    kinds <- []
    if len(vs) = 1 and len(ts) > 1:
        x <- valued(vs[0], none)
        kinds <- [[t, false]
            for t in pieces(x, vs[0],
                len(ts))]
        if kinds = []
                and x.mode /= Invalid:
            tooFew(x, vs[0], len(ts))
    else:
        for i from 0 to len(vs) - 1:
            x <- valued(vs[i], none)
            if i < len(ts):
                k <- kindOf(d, ts[i],
                    x, vs[i], tested)
                append k to kinds
        if len(vs) not in [0, len(ts)]:
            error(d, "count",
                text(len(ts)),
                text(len(vs)))
    for i from 0 to len(ts) - 1:
        k <- [basic(Invalid), false]
        if i < len(kinds):
            k <- kinds[i]
        if code(ts[i]) /= "_"
                and not variantOf(k[0],
                    code(ts[i]))
                and not twice(ts, i):
            hold(ts[i].name, k[0],
                k[1], d.isVar)

twice(ns, i):
    if code(ns[i]) = "_" or not any(
            code(n) = code(ns[i])
            for n in ns[:i]):
        return false
    error(ns[i], "same name", ns[i])
    return true

pieces(x, v, n):
    if x.type is Tuple
            and len(x.type.elems) = n:
        return x.type.elems
    if n = 2 and givesTwo(v)
            and x.mode /= Invalid:
        return [x.type, basic(Bool)]
    return []

givesTwo(v):
    return v is IndexExpr or AssertExpr
        or v is PrefixExpr
            and v.op = "<-"

kindOf(d, n, x, v, tested):
    if basicOf(x.type)
            = basic(UntypedNil):
        error(v, "nil to declare")
    if x.const /= none and not d.isVar
            and not tested
            and staysConstant(d,
                code(n), x.type):
        return [x.type, true]
    return [settled(x, v), false]

tooFew(x, v, n):
    if x.type is Tuple:
        error(v, "other values",
            text(n), v,
            text(len(x.type.elems)))
    else:
        error(v, "one value",
            text(n), v)

variantOf(t, name):
    u <- under(t)
    if u is Pointer: u <- under(u.elem)
    return u is Enum
        and any(w.name = name
            for w in u.variants)

hold(tok, t, isConst, isVar):
    o <- makeName(tok, t, isConst, isVar)
    append [o, tok] to here.names
    return o
```

All values are looked at before the first name exists. In `val x = x + 1` the `x` on the right is the older one.

`makeName` makes the object, with its type, its place, and the mark for a `val`, and enters it into the innermost scope. If the scope has the name already, the new object takes its place. The older one is out of reach then, and is reported if nothing has used it. Within one declaration that would lose a value, `val a, a = 1, 2`, so `twice` refuses it, and the first of the two is declared. An object with `isConst` is a [[constant => 2.9]] with the value of its expression, which may keep an untyped type. [`staysConstant`](../operands/changing.md#a-constant-that-is-pointed-to) says when. If the count is wrong, the names without a value get the type `Invalid`, and nothing more is said of them.

`variantOf` is a trap that the compiler has set: `val Circle = s;` declares nothing, if `s` is a `Shape`. It is taken for a test, as in `if val Circle = s { }`, and outside of an `if` it tests nothing.

A second name for one value is there for three forms besides the tuple: `val v, ok = m[k]` and `val v, ok = x.(T)`, whose second name is a `bool`, and in the packages that make tasks also `<-ch`.

With a type, or without a value, the parser makes [[another node => 1.5]]. Its first token is `val`, `var` or `const`, and only the first counts: in `var val: int` the second is a name.

A group in parentheses, `var (a = 1; b = 2)`, is for package level, and [refused in a function](../ref/older-forms.md).

```pseudo | var x: T, var x: T = v, val x: T = v, and the same with several names.
localDecl(d):
    t <- basic(Invalid)
    if d.typ /= none:
        t <- typeOf(d.typ)
    ns <- d.names
    vs <- d.values
    word <- code(d.tokens[0])
    isVal <- word in ["val", "const"]
    if word = "const" and shrunk:
        error(d, "constant inside")
    if vs = [] and d.typ = none:
        if len(ns) = 1:
            error(ns[0], "no type",
                ns[0])
        else:
            error(ns[0], "no types",
                joined(ns))
    for i from 0 to len(ns) - 1:
        if i < len(vs):
            typedName(d, i, vs[i], t,
                isVal)
        else if not twice(ns, i):
            emptyName(d, ns[i], t, vs)
    if len(vs) not in [0, len(ns)]:
        error(ns[0], "count",
            text(len(ns)),
            text(len(vs)))

typedName(d, i, v, t, isVal):
    n <- d.names[i]
    if d.typ = none:
        x <- valued(v, none)
        own <- settled(x, v)
        if not twice(d.names, i):
            hold(n, own, false,
                not isVal)
        return none
    x <- valued(v, t)
    fit(x, t, v, "declaration")
    if twice(d.names, i): return none
    keep <- isVal and len(d.names) = 1
        and code(n) /= "_"
        and x.const /= none
        and under(t) is Basic
        and assignable(x.type, t) = ok
        and staysConstant(d, code(n), t)
    hold(n, t, keep, not isVal)

emptyName(d, n, t, vs):
    if vs = [] and d.typ /= none
            and not needsValue(t):
        noStart(n, t)
    o <- hold(n, t, false, true)
    if needsValue(t):
        append o to here.unset

noStart(n, t):
    p <- closedIn(t)
    if noZero(t): p <- zeroPart(t)
    if p = none: return none
    if opaqueIn(p) = none:
        error(n, "no zero value",
            noValue(t), code(n))
    else:
        error(n, "opaque inside",
            code(n),
            closed(p, opaqueIn(p)))
```

`val k: u8 = 5` is a constant of the type `u8`, as `val k = 5` is an untyped one. `needsValue` is on [the page on assignment](assigned.md#which-variables). `noValue(t)` says [what keeps `t` from having a zero value](../operands/literals.md), and `closedIn(t)` is the [opaque type](../operands/fitting.md#opaque-types) of another package that a value of `t` holds, or `none`.

{{check stmts-says}}
| In a function | What the checker says |
| --- | --- |
| `val a = 1; val b = a;` | `declared and not used: b` |
| `var a = 1; a = 2;` | `declared and not used: a` |
| `var a = 1; a += 2;` | accepted |
| `val a, b = 1; _ = (a, b);` | `assignment mismatch: 2 variables but 1 is one value` |
| `val a, b = 1, 2, 3; _ = (a, b);` | `assignment mismatch: 2 variables but 3 values` |
| `val v, ok = m["a"]; _ = (v, ok);` | accepted |
| `val a = 1; val a = "x"; _ = a;` | `declared and not used: a` |
| `val a, a = 1, 2; _ = a;` | `duplicate name a in a declaration: each variable needs a name of its own, or _` |
| `var a, b, a: int; _ = (a, b);` | `duplicate name a in a declaration: each variable needs a name of its own, or _` |
| `var a, a: string = "x", 1; _ = a;` | `cannot use 1 (untyped int constant) as string value in declaration` `duplicate name a in a declaration: each variable needs a name of its own, or _` |
| `val _, _ = 1, 2;` | accepted |
| `var x = nil; _ = x;` | `use of untyped nil in declaration: write the variable's type` |
| `var p: *Pen; _ = p;` | `*Pen has no zero value: give p a value` |
| `val a: u8 = 300; _ = a;` | `cannot use 300 (300 overflows u8) as u8 value in declaration` |
| `val k: int = 3; val z: Array<int, k> = [1, 2, 3]; _ = z;` | accepted |
| `const k = 3; _ = k;` | `constants are declared at package level: write val in a function` |
| `var a, b: *int; _ = (a, b);` | `*int has no zero value: give a a value` `*int has no zero value: give b a value` |
| `var a, b: *int = &n; _ = (a, b);` | `assignment mismatch: 2 variables but 1 values` |

## Assignment

```pseudo | a = v, a, b = v, w, a, b = t and a += v.
assign(s):
    ts <- s.targets
    vs <- s.values
    if s.op /= "=" and (len(ts) > 1
            or len(vs) > 1):
        error(s, "one at a time", s.op)
        for e in ts + vs: expr(e, none)
        return none
    lhs <- [leftSide(e, s.op)
        for e in ts]
    if len(vs) = 1 and len(ts) > 1:
        spreadOver(s, lhs)
    else:
        for i from 0 to len(vs) - 1:
            store(s, lhs, i)
        if len(vs) not in [0, len(ts)]:
            error(s, "count",
                text(len(ts)),
                text(len(vs)))
    for e in ts: changedBy(e)

leftSide(e, op):
    if op = "=" and code(e) = "_":
        return invalid()
    here.stored <- unparen(e)
    x <- target(e)
    here.stored <- none
    return x

spreadOver(s, lhs):
    v <- s.values[0]
    x <- valued(v, none)
    if x.mode = Invalid: return none
    have <- pieces(x, v, len(lhs))
    if have = []:
        error(s, "count",
            text(len(lhs)), text(1))
        return none
    for i from 0 to len(lhs) - 1:
        if lhs[i].mode /= Invalid:
            why <- assignable(have[i],
                lhs[i].type)
            if why /= ok:
                error(v, "in assignment",
                    why)

store(s, lhs, i):
    v <- s.values[i]
    if i >= len(lhs)
            or lhs[i].mode = Invalid:
        x <- valued(v, none)
        t <- settled(x, v)
        if x.mode not in
                [Variable, Invalid]:
            noNil(t, v)
        return none
    h <- lhs[i].type
    if code(s.op) in ["<<=", ">>="]:
        h <- none
    x <- valued(v, h)
    if s.op /= "=":
        compound(lhs[i], x, s.op, v)
    else if len(lhs) > 1:
        fit(x, lhs[i].type, v,
            "multiple assignment")
    else:
        fit(x, lhs[i].type, v,
            "assignment")
```

[`target`](../operands/changing.md#assigning) says whether the left side may be assigned to. All left sides are looked at first, then the values. `changedBy` ends [what was known](losing.md) of the variable, and it comes last: in `p.next, n = None, p.next.v` the value on the right is read while the test before still holds.

A value for `_`, or for a left side that was wrong, has nothing to meet. It is looked at alone.

```pseudo | x op= y, with the operator o, and x++. at is the node of y.
compound(x, y, o, at):
    if y.mode = Invalid: return none
    op <- code(o)[
        :len(code(o)) - 1]
    if op in ["<<", ">>"]:
        if not kindIn(x.type,
                integers())
                or not kindIn(y.type,
                    integers()):
            error(o, "shift", x.type,
                y.type)
        else: shiftBy(y, at)
        unfitShift(y, basic(Int), at)
        return none
    if unfitShift(y, x.type, at):
        return none
    t <- together(x, y, o)
    if t = basic(Invalid): return none
    if not identical(t, x.type):
        error(o, "mismatched", x.type,
            y.type)
        return none
    ks <- integers()
    if op = "+":
        ks <- numbers() + texts()
    if op in ["-", "*", "/"]:
        ks <- numbers()
    if not kindIn(t, ks):
        error(o, "not defined", op, t)
    else if op in ["/", "%"]
            and y.const /= none
            and kindIn(y.type, numbers())
            and zero(y.const):
        error(o, "division by zero")

shiftBy(y, at):
    if y.const /= none:
        if negative(y.const):
            error(at, "negative shift",
                at)
        else if count(y.const) = none:
            error(at,
                "shift beyond u64", at)

step(s):
    e <- s.target
    here.stored <- unparen(e)
    x <- expr(e, none)
    here.stored <- none
    if x.mode = Invalid: return none
    k <- inConstant(e)
    if x.mode /= Variable
            or x.readonly:
        error(e, "no change", e,
            reason(e, true))
    else if k /= none:
        error(e, "no change", e,
            say("a constant", k))
    else if noHome(e) /= none:
        error(e, "no change", e,
            noHome(e))
    else if not kindIn(x.type,
            numbers()):
        error(e, "no number", e)
```

`x op= y` is checked like `x = x op y`, with [the same procedure for the common type](../operands/operators.md#one-type-for-two-operands). The result has to be the type of `x` again. So `either += 1` is refused though `either == 1` is not. It is different from the long form in one point: a division by a constant 0 is refused for every `x`, while `n / 0` is compiled.

{{check stmts-says}}
| In a function | What the checker says |
| --- | --- |
| `var a = 1; a, z = 2, 3; _ = a;` | `undefined: z` |
| `var a, b = 1, "x"; a, b = b, a;` | `cannot use b (variable of type string) as int value in multiple assignment` `cannot use a (variable of type int) as string value in multiple assignment` |
| `var a, b = 1, 2; a, b += 1, 2;` | `+= changes one variable by one value: write a statement for each` |
| `var a, b = 1, 2; a, b = pair(); _ = (a, b);` | `cannot use value of type string as int value in assignment` |
| `var t = "a"; t -= "b";` | `operator - not defined on string` |
| `var a = 1; a /= 0;` | `division by zero` |
| `var a, m = 1.5, 2; a += 1 << m;` | `1 << m can't have the type f64: only whole numbers are shifted: write f64(int(1) << m)` |
| `var a = 1; a <<= -1;` | `cannot shift by -1: a shift's count is not negative` |
| `n++;` | `cannot change n: parameter n is immutable` |
| `var t = "a"; t++;` | `t is not a number` |
| `_ = nil;` | `nothing here says what type this nil is of: write the type` |

## Why so

A body could be checked by types alone, in any order, if every name were in one table. Shadowing is what forbids it: the same text `x` is an `int` in one line and a `string` in the next. So names are entered while walking, and each use is resolved at once. The uses are written down with their objects, and [[every later stage => 2.18]] reads them from there. [Definite assignment](assigned.md) is a second walk, over a body whose names are known.

An unused name is an error and no warning. The language could have it otherwise. The check is cheap, a set of the objects that were found. A parameter, a name of a `for` and a name in a pattern are never reported, for their place demands a name.

## Cost

Each statement is entered once. The bodies of arrow functions in a [[generic call => 2.12]] are entered twice or more: the call has to know their types before it knows what it wants of them. Whoever only peeks takes back afterwards what the look has left. The messages, `here.names` and `here.unset` go back to the length that they had, and nothing is written into the tables of types and uses. The last look is the one with the wanted type complete, after the type arguments are found, and it leaves everything.

## What can wait

For a first version leave out `shiftBy`, `makes`, the text for `inspect` and `unused`: they only refuse programs. `variantOf` and the second value of `m[k]` are needed as soon as somebody uses them.
