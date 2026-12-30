title: Variables that need a value first
tab: Definite assignment
chapter: 2.16
place: 2
need: Optional as a message. Without it a program can read a Result that nobody has made.
search: How Gloss makes sure that a Result or a union without nil is assigned on every path before it is read: the set of assigned variables that walks through a body, how branches are joined, loops, break, closures, defer and blocks in expressions, with pseudocode, a worked example and a test by brute force.

```graph | The body of `f`. Beside each statement stands the set of variables that have a value before it. The two ways meet, and what holds after them is what both have.
decl : var r: Result<…> / { }
decl -> test
test : if c / { }
test -> then : yes
test -> join : no
then : r = Ok(1); / { }
then -> join : { r }
*join : show(r); / { }
```

`var n: int;` holds 0, and `var p: ?*Pen;` holds `None`. What should `var r: Result<int, error>;` hold? All bits zero would be `Ok(0)`, a success that never was. So `Result` has [no value to begin with](../relations/comparable.md), and still the declaration is allowed, for this is a common need:

```gloss-part
var r: Result<int, error>;
if quick { r = Ok(1); } else { r = slow(); }
show(r);
```

The language asks for a promise instead: on every way through the function `r` is assigned before it is read. The checker proves it, or refuses.

## Which variables

```pseudo | Whether a local of the type t, declared without a value, has to be assigned first.
needsValue(t):
    u <- under(t)
    return isResult(t)
        or not param(t) and u is Union
            and not u.hasNil
```

It is asked for each `var` without a value, and the variable is put on the list `here.unset`. A pointer is not on it: `var p: *Pen;` [is refused at once](functions.md#val-and-var). A union with `nil` begins as `nil`.

The rule is for the variable itself. A `Result` inside of a struct, a tuple or an array, one of a variable of the package, and one that a type parameter stands for, are not followed. They begin as all bits zero, `Ok(0)`.

## A set that walks

When the body has been checked and all names have their objects, it is gone through once more. A set goes along: the variables of the list that certainly have a value here. It is empty at the beginning. An assignment adds to it. A name that is read must be in it.

Where two ways meet, only what both have is left: the sets are intersected. Behind a `return` there is no way at all. What holds there does not matter, and must not disturb the intersection. So the set there is **all** variables: a way that does not exist promises everything.

| Field of the record `f` | What it holds |
| --- | --- |
| `all` | the variables that are followed, which is also the set where nothing is reached |
| `told` | those that have been reported. Each is reported once |
| `exits` | a record for each loop and each statement with a label around, with the node `at` and the `set` with which its `break`s leave |

```pseudo | n is the body, or an arrow function outside of all functions. after gives the set behind the statement s, if set holds before it.
assignedFirst(n):
    if here.unset = []: return none
    f <- Flow(all: here.unset,
        told: [], exits: [])
    if isStatement(n): after(n, [], f)
    else: lookIn(n, [], f)

afterAll(l, set, f):
    for s in l:
        set <- after(s, set, f)
        if ends(s): set <- f.all
    return set

both(a, b):
    return [v for v in a if v in b]

after(s, set, f):
    if s is Block:
        return afterAll(s.stmts, set, f)
    if s is UnsafeStmt:
        return after(s.body, set, f)
    if s is ExprStmt
            and s.expr is MatchExpr:
        return afterMatch(s.expr, set,
            f)
    if s is AssignStmt:
        return afterAssign(s, set, f)
    if s is IfStmt:
        return afterIf(s, set, f)
    if s is ForStmt:
        return afterLoop(s, set, f)
    if s is LabeledStmt:
        return afterLabel(s, set, f)
    lookIn(s, set, f)
    if s is ReturnStmt or ContinueStmt:
        return f.all
    if s is BreakStmt:
        leave1(s, set, f)
        return f.all
    if s is VarDecl:
        return [v for v in set
            if v not in declaredBy(s)]
    return set
```

A variable that is declared in a loop is new in each turn, so its declaration takes it out of the set. `declaredBy(s)` are the objects that the declaration has made.

### Reading and assigning

```pseudo | Everything below n is read with this set. What is assigned in there counts in there only.
lookIn(n, set, f):
    for t in n.tokens:
        v <- findName(t)
        if v in f.all and v not in set
                and v not in f.told:
            append v to f.told
            what <- "a union variable"
                + " without nil"
            if isResult(v.typ):
                what <- "a Result"
                    + " variable"
            error(t, "no value yet",
                t, what)
    for c in n.children:
        if isStatement(c):
            after(c, set, f)
        else: lookIn(c, set, f)

afterAssign(s, set, f):
    for v in s.values: lookIn(v, set, f)
    out <- set
    for t in s.targets:
        v <- none
        if t is NameExpr and s.op = "=":
            v <- findName(t)
        if v in f.all: out <- out + [v]
        else: lookIn(t, set, f)
    return out
```

`lookIn` is for expressions and simple statements. It goes by tokens and not only by `NameExpr`s, because a name is read in the short argument `:r` and in `{r}` as well. `findName` gives `none` for a token that is no use of a name.

A block that is an operand, an arm of a `match` in an expression, the body of an arrow function and the block of a `defer` are statements below an expression. They are followed, with the set of the place where they stand, and what they assign is forgotten behind them. That is cautious, and for each of them there is a reason:

- **An arrow function** may run later, never, or many times. If it reads `r`, then `r` has to have a value when the function is made.
- **A `defer`** runs at the end, and the function may end anywhere after it.
- **An operand** may be skipped, on the right of `&&`.

`val x = { r = Ok(1); 2 };` always assigns `r`, and still `r` counts as empty behind it. A sharper rule would have to say for each form of expression what is certainly run.

### Branches and loops

```pseudo | Statements with several ways through them.
afterIf(s, set, f):
    if s.init /= none:
        set <- after(s.init, set, f)
    if s.binding /= none:
        lookIn(s.binding, set, f)
    if s.condition /= none:
        lookIn(s.condition, set, f)
    a <- after(s.then, set, f)
    o <- s.elseIf ?? s.elseBlock
    if o = none: return both(a, set)
    return both(a, after(o, set, f))

afterMatch(e, set, f):
    lookIn(e.subject, set, f)
    if e.arms = []: return set
    out <- f.all
    for a in e.arms:
        if a.guard /= none:
            lookIn(a.guard, set, f)
        b <- set
        if isStatement(a.body):
            b <- after(a.body, set, f)
        else: lookIn(a.body, set, f)
        if ends(a.body): b <- f.all
        out <- both(out, b)
    return out

afterLoop(s, set, f):
    if s.init /= none:
        set <- after(s.init, set, f)
    if s.condition /= none:
        lookIn(s.condition, set, f)
    x <- enterExit(s, f)
    after(s.body, set, f)
    if s.post /= none:
        after(s.post, set, f)
    drop(f)
    if endless(s): return x.set
    return set

afterLabel(s, set, f):
    if s.stmt is ForStmt:
        return after(s.stmt, set, f)
    x <- enterExit(s, f)
    out <- after(s.stmt, set, f)
    drop(f)
    return both(out, x.set)

enterExit(s, f):
    x <- Flow(at: s, set: f.all)
    f.exits <- f.exits + [x]
    return x

drop(f):
    f.exits <- f.exits[
        :len(f.exits) - 1]

leave1(b, set, f):
    for x in f.exits:
        if b.label /= none
                or aim(b, b) = x.at:
            x.set <- both(x.set, set)
```

A loop with a condition may not run at all, so nothing that its body assigns counts behind it. The only way out of a loop without a condition is a `break`, and there every `break` brings its set along. They are collected in the record of the loop, which begins with all variables, for the case that there is no `break` at all.

One round through the body is enough. A set only grows on the way through it, but for declarations inside, whose names are not seen at the top. So at the second round everything holds that held at the first.

A `break` with a label is counted for every loop and label around it. That is more than needed and never wrong, since a smaller set refuses more.

`ends` in `afterAll` finds what no single case has: [a loop that is never left, `panic`, `todo`](ends.md).

## An example

{{check stmts-sets}}
| Statement of `flow` | Before | Behind |
| --- | --- | --- |
| `var r: Result<int, string>;` | nothing | nothing |
| `var u: int \| string;` | nothing | nothing |
| `for { if n > 3 { r = Ok(n); break; } save(); }` | nothing | `r` |
| `if n > 3` | nothing | nothing |
| `r = Ok(n);` | nothing | `r` |
| `break;` | `r` | all |
| `save();` | nothing | nothing |
| `match n { 1 => { u = 1; }, 2 => { return; }, _ => { u = "x"; } }` | `r` | `r` `u` |
| `u = 1;` | `r` | `r` `u` |
| `return;` | `r` | all |
| `u = "x";` | `r` | `r` `u` |
| `show(r, u);` | `r` `u` | `r` `u` |

The rows are in the order of the text, with the inner statements below the one that has them. The loop leaves by its `break` only, and there `r` has a value. Of the three arms the second does not come back, so the intersection is that of the other two.

{{check stmts-says}}
| In a function | What the checker says |
| --- | --- |
| `var r: Result<int, string>; if c { r = Ok(1); } show(r);` | `r may be read before it is assigned: a Result variable declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| `var r: Result<int, string>; if c { r = Ok(1); } else { return absent(); } show(r);` | accepted |
| `var r: Result<int, string>; for x in xs { r = Ok(x); } show(r);` | `r may be read before it is assigned: a Result variable declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| `var u: int \| string; val f = () => { u = 1; }; f(); _ = u;` | `u may be read before it is assigned: a union variable without nil declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| `var u: int \| string; val p = &u; _ = p;` | `u may be read before it is assigned: a union variable without nil declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| `var u: int \| nil; _ = u;` | accepted |
| `var r: Result<int, string>; r = Ok(1); r = r; show(r);` | accepted |

## In 64 bits

The compiler has a number of 64 bits for the set. Each variable of the list has a bit, the empty set is 0, "all" has every bit, and `both` is one `and`. It is as short in the code as it sounds. But a function with more than 64 such variables has some without a bit, and the compiler gives up on them in silence. A list of words, or a check that the count fits, avoids it.

## What the compiler does wrongly

In each of these programs `r` is read without a value, and it reads as `Ok(0)`:

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `fn next() ?int { None } fn f() Result<int, string> { var r: Result<int, string>; for val Some(x) = next() { _ = x; } r }` | accepted | `r may be read before it is assigned: a Result variable declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| `fn f(c: bool) Result<int, string> { var r: Result<int, string>; for { L: { if c { break; } } r = Ok(1); break; } r }` | accepted | `r may be read before it is assigned: a Result variable declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| `fn f(n: int) Result<int, string> { var r: Result<int, string>; for { val y = match n { 9 => break, _ => 3 }; _ = y; r = Ok(1); break; } r }` | accepted | `r may be read before it is assigned: a Result variable declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| `fn f(n: int) Result<int, string> { var r: Result<int, string>; L: match n { 1 => { break L; }, _ => { r = Ok(1); } } r }` | accepted | `r may be read before it is assigned: a Result variable declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| `fn f() Result<int, string> { var r: Result<int, string>; val x = loop { break r; }; x }` | accepted | `r may be read before it is assigned: a Result variable declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| `var f = () => { var r: Result<int, string>; r };` | accepted | `r may be read before it is assigned: a Result variable declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |

1. `for val` is taken for [a loop without a condition](ends.md#what-the-compiler-does-wrongly), left by `break` only.
2. A `break` without a label is counted for the innermost record. Below a label that is the label's, and the loop never hears of it.
3. A `break` that is the arm of a `match` in an operand is not seen as a statement.
4. A label is followed only if a block stands behind it.
5. The value of `break r` is not looked at.
6. Nobody goes through an arrow function that stands outside of every function.

The seventh is the count of 64.

## Cost

Each statement is gone through once, and `ends` looks into the last statements again. Without variables on the list nothing is done at all, and this is so for most functions.

## How to test your own

The set is a claim about all ways through a program, so try the ways. Make bodies at random, with one or two such variables, with loops, labels, `match`, `defer`, blocks as operands and conditions that assign. Assign only `Ok(1)` and more, never `Ok(0)`. Run what your rule accepts with random answers for the conditions. If `Ok(0)` is ever printed, a way was missed. The site's check runs {{m stmts.bodies}} functions so.
