title: The order in which package variables are set
tab: Initialization order
chapter: 2.16
place: 4
need: Required. Two stages use it, the checker for cycles and the writer of the unit for the order.
search: In which order a Gloss program sets the variables and computed constants of a package before main, each after those that its value needs: how the needs are found through functions, methods and default values, the depth-first walk that gives the order, how a cycle is found and which message it gets.

```graph | Each arrow leads from a variable to one that its value needs. Below it stands when it is set.
total.1 -> base : names it
total : var total = base + size(); / set third
base : var base = 21; / set first
size : var limit = table[0]; / set second
total -> size : through size()
```

`var total = base + size();` may stand at the top of the file, and `var base = 21;` in the last line of another one. When `main` starts, both have their values. Nobody has written down an order, so the compiler finds one: a variable is set after everything that its value needs.

The need may be hidden. `size()` returns `limit`, and so `total` has to wait for `limit`, a name that its own line does not have. And there may be no order at all: a variable whose value needs the variable itself. That is an error, and the reason why the checker works on the order and does not leave it to a later stage.

What comes in are the declarations of a package, and for each name [[what it stands for => 2.18]]. What goes out is a list of initializations. [[The unit => 3.4]] has it as a section, and the back end makes [[the function that sets them => 3.27]] from it.

## What is set at once

The unit of the order is an **initialization**: one value and the variables that get it.

| Declaration | Initializations |
| --- | --- |
| `var a = v;` and `const A = f();` | one |
| `var a, b = v, w;` | two |
| `var a, b = f();` | one, with two variables |
| `var _ = f();` | one. The value is worked out, though nobody gets it |
| `var a: int;` | none. It is 0 from the start |
| `const N = 5;` | none. It is [no variable](../consts/declared.md) |

They are numbered in the order of the files as the command line has them, and of the text in each. `gloss build` sorts the files by their names.

## What a value needs

A value needs a variable if it names it. It needs one as well if it names a function of the package whose text needs it. It does not matter whether the function is called: `var f = later;` may call it, or hand it to somebody who does.

```pseudo | What the value of an initialization needs: the variables of the package, in the order in which they are met. all is for what it only may need. seen are the objects that have been met.
needs(i, all):
    out <- []
    needsOf(i.value, [], out, all)
    return out

needsOf(n, seen, out, all):
    os <- namesIn(n)
    if all: os <- os + givenIn(n)
    for o in os:
        if o not in seen:
            append o to seen
            if o is Var
                    and not inFunction(o):
                append o to out
            for m in textsOf(o):
                needsOf(m, seen, out,
                    all)
```

`namesIn(n)` are the objects of all names in the node `n`, in the order of the text. Three kinds are used without being written there, and belong to them:

- [[an inherited or added method => 2.17]] that a call goes to;
- the struct that a `{ … }` makes, since [its default values](../operands/literals.md) are worked out;
- where a generic function or type gets its [[type arguments => 2.12]], those of their methods that the constraints name. After `fn g<T I>(t: T) int { t.k() }` the call `g(s)` can run the `k` of the type of `s`.

`textsOf(o)` is what belongs to an object of this package:

| Object | Its texts |
| --- | --- |
| a function, a method, a static function | its body, and the default values of its parameters |
| a method of an instance, `Box<int>.get` | those of the method of the generic type |
| [[a default method => 2.17]] that a type got from an interface | those of the method in the interface |
| a type with fields | the default values of the fields |
| anything else, and everything of other packages | none |

`givenIn(n)` are the methods that a value in `n` gives away, where it becomes a value of an interface type. Whoever gets it may call them, also those that the interface does not name: `fmt.println(x)` takes an `any`, finds that `x` has a method `string`, and calls that. And it does so for what `x` holds. So these are all the methods of the types of this package that the value may be made of. The value of a `${x}` counts too, and so does a type that a generic function gets, for it may do the same with its `T`. All this is less than a need, and [the order](#the-order) treats it so.

A package that is imported is finished before this one begins, so nothing in it can wait for anything here.

Four of the ways are easy to forget. In each of these programs `a` needs `b`, and would be 0 if nobody saw it. `say` prints its argument and returns it:

{{check stmts-unset}}
| Program | `a` needs `b` through |
| --- | --- |
| `var a = f(); var b = say(10); fn f(n: int = b) int { n }` | a default value |
| `struct S { n: int = b } var a = S().n; var b = say(10);` | the default value of a field |
| `struct G<T> { x: T } impl G<T> { fn m(self) int { b } } var a = G<int>(x: 1).m(); var b = say(10);` | a method of a generic type |
| `interface I { fn k(self) int { b } } struct S { n: int } impl I for S {} var a = S(n: 1).k(); var b = say(10);` | a method that a type got from an interface |
| `interface I { fn k(self) int; } struct S { n: int } impl I for S { fn k(self) int { b } } fn g<T I>(t: T) int { t.k() } var a = g(S(n: 1)); var b = say(10);` | a method of a type argument |

`say` is there for a reason. If the value of `b` were a plain 10, the back end would [[put it into the file => 3.27]], and `b` would have it before anything runs. So the same mistake shows or hides by the form of another line.

Each object is looked into once for each initialization, so functions that call each other do no harm: `even` and `odd` are no cycle, for only variables can be in one.

## The order

```pseudo | The initializations is, each after those that it needs. more has pairs: the second should come before the first. setBy(o) finds the initialization that sets the variable o.
order(is):
    more <- []
    mayFollow(is, more, [])
    done <- []
    out <- []
    for i in is:
        listed(i, is, more, done, out)
    return out

mayFollow(is, more, left):
    for h in [true, false]:
        for i in is:
            js <- [setBy(o, is)
                for o in needs(i, true)]
            for j in js:
                if j /= none
                        and hollow(j) = h:
                    wait(i, j, is, more,
                        left)

wait(i, j, is, more, left):
    if j in before(i, is, more):
        return none
    if leads(j, i, is, more, []):
        append [i, j] to left
    else:
        append [i, j] to more

hollow(i):
    return any(noZero(v.typ)
        for v in i.vars)

before(i, is, more):
    ns <- [setBy(o, is)
        for o in needs(i, false)]
    return [j for j in ns if j /= none]
        + [m[1] for m in more
            if m[0] = i]

leads(j, i, is, more, seen):
    if j = i: return true
    if j in seen: return false
    append j to seen
    return any(leads(k, i, is, more,
            seen)
        for k in before(j, is, more))

listed(i, is, more, done, out):
    if i in done: return none
    append i to done
    for j in before(i, is, more):
        listed(j, is, more, done, out)
    append i to out

setBy(o, is):
    return first(i for i in is
        if o in i.vars)
```

It is a walk in depth. An initialization is put on the list when all that it needs is there. Those that need nothing of each other keep the order of the text, but not always:

{{check stmts-order}}
| Program | Set in this order |
| --- | --- |
| `var a = b + 1; var b = c + 1; var c = 1; var d = 1;` | `c` `b` `a` `d` |
| `var a = c + b; var b = 1; var c = 1;` | `c` `b` `a` |
| `var a = f(); var b = 1; var c = 2; fn f() int { g() + c } fn g() int { b }` | `b` `c` `a` |
| `var a, b = two(); var c = 1; fn two() (int, int) { (c, 1) }` | `c` `a, b` |
| `var _ = b; var b = 1;` | `b` `_` |
| `var a = K; const K = list(); fn list() List<int> { [1] } ` | `K` `a` |
| `var f = later; var n = 1; fn later() int { n }` | `n` `f` |

In the second row `c` comes before `b`, because `c` is named first in the value of `a`. Go would set `b` first: it goes through the text again and again and takes the first one that is ready. A program can see the difference only if setting a variable does something else besides, prints a line for example. Whoever wants to compile Gloss programs that rely on it has to take the walk above.

The pairs in `more` are for interfaces, and `mayFollow` finds them. It gives those the first turn that wait for a variable without a zero value, since reading such a one too early is not a 0 but a pointer to nothing. In `var a = f(S(n: 1))`, where `f` takes an interface, no name says that `f` calls the method `k` of `S`. If `k` reads `b`, then `a` should wait for `b`, and it does so unless `b` needs `a`. A program is not refused for that alone, since perhaps nobody calls `k` before `main`. A table of commands, one of which prints the table, is such a case:

{{check stmts-order}}
| Program | Set in this order |
| --- | --- |
| `interface I { fn k(self) int; } struct S { n: int } impl I for S { fn k(self) int { b } } fn f(i: I) int { i.k() } var a = f(S(n: 1)); var b = 1;` | `b` `a` |
| `interface I { fn k(self) int; } struct S { n: int } impl I for S { fn k(self) int { len(all) + b } } var all = list(S(n: 1)); var b = 1; fn list(i: I) List<I> { [i] }` | `b` `all` |
| `interface I { fn k(self) int; } struct S { n: int } impl I for S { fn k(self) int { b } } var a = f(I(S(n: 1))); var b = g(); fn f(i: I) int { 1 } fn g() int { a }` | `a` `b` |

The functions `init` run after all variables, in the order of the files and of the text.

## A cycle

If `listed` meets an initialization that is on its own way, no order exists. The order above would silently take one with a variable that is read too early. So the checker makes the same walk first, with three states and the way that it has come:

```pseudo | Reports the cycles. way is the list of initializations from the start of the walk to i; told are those that have been reported.
cycles(is):
    done <- []
    told <- []
    for i in is:
        follow(i, is, [], done, told)
    if told = []: early(is)

early(is):
    told <- []
    left <- []
    mayFollow(is, [], left)
    for m in left:
        i <- m[0]
        j <- m[1]
        if hollow(j) and j not in told:
            append j to told
            n <- code(j.name)
            w <- n + " needs "
                + code(i.name)
                + ", which may use " + n
            if i = j:
                w <- "the value of " + n
                    + " may use " + n
                    + " itself"
            error(j.name, "read early",
                w, n, j.vars[0].typ)

follow(i, is, way, done, told):
    if i in done: return none
    if i in way:
        c <- way[placeOf(i, way):]
        if any(j in told for j in c):
            return none
        for j in c: append j to told
        circle(c)
        return none
    for o in needs(i, false):
        j <- setBy(o, is)
        if j /= none:
            follow(j, is, way + [i],
                done, told)
    append i to done

circle(c):
    v <- c[0]
    if len(c) = 1:
        if isConstant(v.vars[0]):
            error(v.name, "sets itself",
                v.name)
        else:
            error(v.name,
                "sets itself, var",
                v.name)
        return none
    t <- code(v.name)
    for i from 1 to len(c) - 1:
        t <- t + " needs "
            + code(c[i].name) + ", which"
    error(v.name, "in a circle",
        t + " needs " + code(v.name))
```

`placeOf(i, way)` is the place of `i` in the list. A cycle is reported once, at the variable of it that the walk met first, and no variable is in two reports. A variable that merely leads to a cycle gets no message.

The checker does this for each name by itself. In `var a, b = f();` both `a` and `b` have the value `f()`, and if `f` names `b`, the message is about `b`.

{{check stmts-says}}
| Program | What the checker says |
| --- | --- |
| `var a: int = f(); fn f() int { a }` | `initialization cycle: the value of a uses a itself, which is not set until it has its value: give it that value in fn init()` |
| `var a: int = f(); fn f(n: int = a) int { n }` | `initialization cycle: the value of a uses a itself, …` |
| `const K = f(); fn f() List<int> { [len(K)] }` | `initialization cycle: the value of K uses K itself, which is not set until it has its value` |
| `var a: int = b; var b: int = f(); fn f() int { a }` | `initialization cycle: a needs b, which needs a` |
| `var a: int = b; var b: int = c; var c: int = b;` | `initialization cycle: b needs c, which needs b` |
| `var h: Map<string, fn() int> = {"n": () => len(h)};` | `initialization cycle: the value of h uses h itself, …` |
| `var a: Map<string, fn() int>; fn init() { a = {"n": () => len(a)}; }` | accepted |

The fifth would work, if the function were called later only. But the checker does not ask when. In `init` the same is allowed, since all variables are set by then.

## A pointer that is not there yet

One pair that is left out is an error after all. If `a` may read `b` and has to be set before it, and `b` is a `*T`, or another type [without a zero value](../operands/literals.md), then the method would follow a pointer to nothing. No other variable of a package can do that. So `cycles` asks once more at its end, for these variables only:

{{check stmts-says}}
| Program | What the checker says |
| --- | --- |
| `struct N { v: int } interface I { fn k(self) int; } struct S { n: int } impl I for S { fn k(self) int { b.v } } var a = f(S(n: 1)); var b = g(a); fn f(i: I) int { i.k() } fn g(n: int) *N { &N(v: n) }` | `initialization cycle: b needs a, which may use b, through a method of a value that becomes an interface's, and b is nothing until it is set: make it a ?*N, and set it in fn init()` |
| `struct N { v: int } struct S { n: int } impl S { fn m(self) int { b.v } } var b = g(S(n: 1)); fn g(x: any) *N { &N(v: 1) }` | `initialization cycle: the value of b may use b itself, …` |

This may refuse a program that is right, if nobody calls the method before `main`. For [a function that is named](#what-a-value-needs) it has always been so.

What is left is a variable that has a zero value. It may be read as a 0 where no order puts it first. Go has a wider gap: it does not count what a value gives an interface at all.

## Two stages, one rule

The checker looks for cycles, and [[the writer of the unit => 3.4]] works out the order. If the two disagreed about what a value needs, a cycle that one of them does not see would become an order that cannot be right. So they share one walk over the names, and the writer takes the lists that the checker has made.

## Cost

The names of each file are sorted by their place once, so that `namesIn` finds those of a node by halving. Each initialization then walks through all functions that it can reach. A package with many variables whose values call into one large set of functions pays for it once for each. Keeping what a function needs would be faster, but with functions that call each other it has to be done for whole groups of them.

## What can wait

The first subset has no variables of packages. The order is needed with the first of them, and the cycles only refuse programs.

## How to test your own

Give every variable a value that prints its name, with a function that also returns a number greater than 0, and run the program. The printed order is what `order` has to give. Then mix the declarations of the same program: the needs stay, and the order of those that need nothing of each other changes with the text. No program may print a 0. The site's check does this with programs made at random.
