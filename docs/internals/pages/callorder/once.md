title: Is this variable set once
tab: Set once
chapter: 3.23
place: 3
need: Required. Escape analysis has to know which function a variable holds.
search: The oracle for single assignment in the Gloss compiler. For each local variable whether its first value is its only one, what that value is, which functions a variable can hold, and how conversions, inlined calls and closures are followed.

```gloss
fn holdsTwo(n: int) int {
	var f = alone;
	if n > 1 { f = once; }
	return f(n);
}
```

What does `f(n)` call? A compiler that knows only "some function" has to assume the worst. But every assignment to `f` is in sight, so the callee is `alone` or `once`. And if a variable is set only where it is declared, it can be replaced by its value: a length that is known, or a function literal.

So the steps after this ask two questions of a local variable. Has it one value, and which? If it holds a function: which functions are assigned to it?

The answer is worked out for a function and all function literals in it at once, since a literal can set a variable outside. The result is a record `Once` with two tables:

- `defs[v]` is what gives v its only value: the statement, or the function if v is a parameter. If it is `none`, v is set more than once, or nothing is known.
- `calls[v]`, for a variable whose type is a function, has the assignments that can give it a value. If it is `none`, nothing is known.

## Two walks

```pseudo | `outerValue` is [the variable behind a place](../nodes/walks.md#the-variable-behind-a-place): it goes from `a.b[i]` to `a`, through fields, elements of arrays and `CONVNOP`.
onceOf(f):
    o <- Once(defs: empty(),
        calls: empty())
    for v in f.dcl:
        if v.class = param:
            o.defs[v] <- f
    findDefs(o, f)
    findSets(o, f)
    return o

findDefs(o, f):
    for n in nodes(f):
        if n.op = CLOSURE:
            findDefs(o, n.func)
        if n.op = NAME and n.class = auto
                and not n.taken:
            d <- n.defn
            if d: o.defs[n] <- d
            if n.typ.kind = FUNC:
                o.calls[n] <- []

findSets(o, f):
    for n in nodes(f):
        if n.op = CLOSURE:
            findSets(o, n.func)
        for x in targets(n):
            setBy(o, x, n)

targets(n):
    if n.op in [AS, ASOP]: return [n.x]
    if n.op in LISTS: return n.lhs
    return []

LISTS <- [AS2, AS2FUNC, AS2MAPR,
    AS2DOTTYPE, AS2RECV, SELRECV2]

setBy(o, x, n):
    x <- outerValue(x)
    if x.op /= NAME: return
    v <- canonical(x)
    if n /= v.defn: o.defs[v] <- none
    if o.calls[v] /= none:
        if n.op /= AS: o.calls[v] <- none
        else if not isNil(n.y):
            append n to o.calls[v]

canonical(v):
    return v.of ?? v

outermost(f):
    while f.parent and not f.parent.init:
        f <- f.parent
    return f

isNil(y):
    return y = none or y.op = NIL
```

`n.defn` is [the statement that defines a variable](../nodes/names.md#where-the-value-comes-from). A variable without one, `var a: int;`, is `none` in `defs` from the start. `n.taken` says that somebody takes its address: then a write can come from anywhere, and it is not entered.

The second walk looks for writes. A `RANGE` is not among them: it is the definition of the variables that it sets, and has no value of theirs. A write of the statement that defines v is no second value. Every other one is, also one of a part: after `a[1] = 3` the whole of `a` is no longer what its definition says. A name inside a literal stands for the variable outside, by `canonical`.

`calls` is not lost with a second assignment, for `AS` has the value beside it. The value nil is left out, since nobody can call it. All other statements that set v, such as `f, k = pick()`, give nothing to look at, and `calls[v]` becomes `none`.

{{dump escape-once once again addressOfPart setPart setInside setInside.func1 inLoop in running/callorder.gl | setPart: a again, a once is n, y once is x | What is known of the variables of some functions. In `addressOfPart` the address of a part of `a` is taken, in `setPart` a part is set, and in `setInside` the closure sets `a`. `is` has the value where there is one.}}

The variables of a `for` over a value are set by the loop, which is their definition. So they are `once`, and there is no expression that gives their value. That a parameter is `once` says the same of the function's start. Only the parameters of f itself are entered. Those of a literal in it have nothing in `defs`.

## The value of an expression

```pseudo
staticValue(o, n):
    while true:
        v <- none
        if n.op = CONVNOP: v <- n.x
        if n.op = INLCALL:
            v <- n.results[0]
        if n.op = NAME:
            v <- valueOnce(o,
                canonical(n))
        if v = none: return n
        n <- v

valueOnce(o, v):
    d <- o.defs[v]
    if d = none: return none
    if d.op = AS: return d.y
    if d.op = AS2:
        for i in upto(0, len(d.lhs) - 1):
            if d.lhs[i] = v:
                return d.rhs[i]
    return none
```

`staticValue` goes from an expression to where its value comes from: through a conversion that changes nothing, through an inlined call that has one result, and through a variable that is set once. It stops at the first expression that is none of these, and gives that one. For `f(n)` in `holdsOne` this is the function `alone`.

Of the statements that can define a variable two have the value in them. `AS` has one, which is `none` after `var a: int;`. `AS2` has a list, and the value is the one at the variable's place.

What `staticValue` gives may be used in place of the variable only where the value is the same: a constant, a function, the text of a literal. It is no copy of the expression that could be computed again. In `val a = m[k]` the map may change later.

{{dump escape-once holdsOne holdsTwo holdsClosure holdsUnknown holdsPair holdsInside holdsCopy in running/callorder.gl | may alone may once, f once is alone | Variables that hold a function. `may` has all assigned values. `holdsUnknown` has a parameter among them, so whoever asks learns only that. In `holdsPair` an assignment from a call takes all knowledge away.}}

## When to ask

The answer holds for the tree as it is. A step that puts a new value into a variable has to ask again. The copy of loop variables adds assignments, and it runs before escape analysis asks. Escape analysis itself makes only new variables, each with one value.

One `Once` is made for the function and all literals in it, the first time that somebody asks. `outermost` gives that function: for a literal the one that it stands in, however deep. The function that sets up the package's variables does not count as one, for its literals have nothing to do with each other. [Escape analysis](../escape/calls.md#who-is-called) keeps them in a table for the package.

## Cost

Two walks over a function with all its literals. To walk once for each question instead would take the square of that: a function with a thousand calls would be walked a thousand times.

## What can be left out

`staticValue` may always return its argument, and `calls` may be `none` for every variable. Then a call through a variable is a call of somebody unknown, and all that goes into it escapes. The runtime calls its closures by variables in many places where nothing may go to the heap.

## Testing your own

Write each case in the figures as a function of its own, and look at the answers. The recorder writes them [behind `=== once`](text.md#the-answers-of-once).

Three mistakes are easy to make. A definition in the outer function and a write in a closure must meet, so ask with a literal that sets a variable. A write to `a.b[0]` counts for `a` if `b` is an array, and does not if `b` is a list. And `var f = alone; f = nil;` leaves one function to call, not none.
