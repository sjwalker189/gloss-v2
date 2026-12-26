title: Until nothing new appears
tab: The compile queue
chapter: 3.10
place: 2
need: Required. Several workers can wait: one gives the same object, and takes longer.
search: The loop of the Gloss compiler's back end that writes type descriptors, declares variables, prepares functions and compiles them until nothing new appears, with the queue of functions, the rule for closures, the order in which several workers take the longest first, and why the object is the same with any number of them.

{{dump backend order in running/backend.gl | 114 statements, 49 statements | What the compiler did for a small program with closures: which function it prepared and which it compiled, one after another. Behind the prepared ones is the number of statements in the body.}}

`main` is compiled first, though it is prepared third. The function `type..eq.SG` is in no line of the program. It compares two values of the type `Point`, and somebody asked for it while another function was prepared. Whoever compiles a package finds out what is in the package only on the way.

These are two of its functions. `counter` returns a function that uses `n`, `step` and `shout`, and has a function `add` inside. The third, `same`, compares two values of `Point`, a struct of a string and an `f64`.

{{code docs/internals/running/backend.gl counter}}

{{code docs/internals/running/backend.gl main}}

## Everything asks for something

Four sorts of things are made here, and each may ask for others:

- **A function**, when it is prepared, asks for the descriptors of the types that it puts into an interface or allocates. Rewriting its body may also make new data, and new functions.
- **A descriptor** refers to the descriptors of the type's parts. If values of the type can be compared, it needs a function that does so. For most types the runtime has one. For a struct of a string and an `f64` it has none, and that is one more function to compile.
- **A declaration** of a type at the top of the package asks for its descriptor.
- **A function**, when it is compiled, may ask for a descriptor that nobody has asked for yet.

No order of the four is right, since each comes before another. So they take turns, until a whole round finds nothing to do.

## The loop

```pseudo | From `be:compilefuncs` on. `externs` and `funcs` are the lists of the package, and grow at the end. `queue` is empty at the start.
declared <- 0
taken <- 0
repeat:
    write the types      -- see below
    if declared < length of externs:
        declare externs[declared]
        declared <- declared + 1
    else if taken < length of funcs:
        enqueue funcs[taken]
        taken <- taken + 1
    else if queue is not empty:
        compile the queue
    else if the descriptions of inlined
            functions are not complete:
        complete them
    else:
        stop
```

Each turn begins at the top again. So types are written as soon as they are wanted, all declarations are done before the first function, and nothing is compiled while a function is left that can be prepared. The functions that a descriptor adds stand at the end of `funcs`, and their turn comes by itself.

Compiling comes as late as possible, for it is the only part that several workers can do at once, and the more functions there are in the queue, the better they are used. For half of the packages of the library one round of it is enough, most of the others need two, and a few three.

The descriptions for a debugger are completed once, when nothing else is left. Completing them can ask for a type, so the loop goes round once more. After it no function is described with what was inlined into it: a function that is compiled later has a somewhat larger description, and nothing is wrong with it.

### Writing the types

```pseudo | `wanted` holds the types whose descriptor was asked for. To ask for a type puts it there, unless it has been asked for before.
while wanted is not empty:
    now <- wanted, sorted as said below
    wanted <- empty
    for each type t in now:
        write(t)
        if t has a name: write(*t)

write(t):
    if t is marked: return
    mark t, and ask for t
    if another package has the descriptor
            of t: return
    if a function has to be made that
            compares two values of t:
        append it to funcs
    if t is no pointer: write(*t)
    for each type p that t refers to:
        write(p)
    put the descriptor of t on data
```

A descriptor has the addresses of others: that of a list has that of the element, that of a struct those of the fields. `write` writes them on the way, so in the object a descriptor stands behind all that it refers to. Only where types refer to each other in a circle does one of them come first: `*T` stands before `T`, unless it was `*T` that was asked for. The mark ends such a circle. A type with methods brings two types for each: `func()` for the caller, and `func(*T)`, with the receiver, to which nothing refers. [[Chapter 3.39 => 3.39]] has the order of the parts, the types that another package has, and the pointers to pointers, which are written only if the package uses them.

A type that `write` meets for the first time is asked for as well. So it comes into `wanted`, and the next turn looks at it. It has its mark by then, and of a type with a name only `*t` may be left to write.

The list is sorted, so that the object does not depend on who asked first:

1. types with a name before those without, such as `*Point` and `List<int>`;
2. then by [the name of the descriptor's symbol](../ref/symbol-kinds.md#names), byte by byte;
3. then by the text of the type. It differs where two types share a descriptor, as `byte` and `u8` do;
4. of two interfaces without a name that are equal so far, the one whose first method stands first in the source.

### Declaring

`externs` has three sorts of names. A variable of this package becomes a symbol with its size, and refers to the descriptor of its type, which is asked for by this. It has [the flag `NOPTR`](symbols.md#a-function) if there are no pointers in it. For a constant of an integer type, or an integer one without a type whose value fits into an `int`, there is a note for a debugger, and no symbol; if it has a type, that is asked for. A type is asked for itself.

## Preparing a function

`enqueue` does what must not be done by two workers at once: it makes the symbol of the function and rewrites the body by [[order => 3.33]] and [[walk => 3.34]], which ask for types, make data and may make functions. It leaves the function in the queue. These are passed over:

| Function | Because |
| --- | --- |
| `_` | it cannot be called |
| a **closure**, that is, a function inside another that uses variables of it | it is prepared with the one that it stands in |
| an instance of a generic function that a package below has compiled | [[one copy is enough => 3.21]] |
| without a body, in general | it is written in assembly. If it takes its arguments on the stack, [[the map of its pointers => 5.3]] and what a trace prints of its arguments are written here. Nothing is compiled |
| without a body, and [[an instruction => 4.11]] | not passed over: it gets a body that has only this instruction, for those who use the function as a value |

A function inside another that uses none of its variables is no closure in this sense. It stands in `funcs` and is treated like any other: `counter.func1` in the figure, which only prints. A closure that is called where it is written counts too. `walk` gives it the variables as parameters, so in the object it does not look like one, but it is prepared and compiled with the function around it.

```pseudo | enqueue(f), for a function that is not passed over. `todo` is a list, and the last is taken first.
errors <- the number of errors so far
todo <- f
while todo is not empty:
    g <- the last of todo, taken out
    prepare g
    append the closures of g to todo, in
            the order in which walk met
            them
if there are more errors than before:
    stop here, without queueing f
append f to queue
```

Only `f` is put into the queue. Its closures are prepared here, and wait at `f`. Which closures a function has is known only when it has been walked: some have been copied into the place where they were called, and are gone.

To prepare `g` is, in this order: make its symbol, with [the flags](symbols.md#a-function) of its kind; note it if it only fills a map, [[so that the linker can drop it => 3.41]]; work out where its parameters are; walk its body. The symbols are put on the object's list of functions here. So the order of the functions in the object is the order in which they were prepared, whoever compiles them and when.

## Compiling the queue

A package may have one function of two thousand statements and hundreds of three. If the long one is begun last, all workers but one have nothing to do while it is compiled. So the longest comes first.

```pseudo | compile the queue. `workers` is the number of -c.
sort queue by the number of statements,
        the shortest first
start workers tasks, each doing:
    mine <- empty
    repeat:
        lock
        append mine to queue
        if queue is empty:
            unlock, and end this task
        f <- the last of queue, taken out
        unlock
        compile f
        mine <- the closures of f
wait until all tasks have ended
queue <- empty
```

The number of statements is that of the body after `walk`, and counts a loop or an `if` as one, whatever is in it. It is a guess at how long the function takes, and it needs to be no better. Functions with the same number come in any order.

A function is compiled before the closures in it. The source gives no reason for that. A worker puts the closures of its last function at the end of the queue, and takes the last from there. With one worker they follow the function directly, the last closure first, and the closures of that one before the next. In the figure `counter.func2` comes behind `counter`, though it has 49 statements and `counter` has 5.

A worker that finds the queue empty ends, even if another is still compiling a function with closures. That other one compiles them itself. In the figure worker 2 ends at 77, and the two closures that `main` brings at 114 are compiled one after another where two workers could have done it. It costs little, and nobody has to wait for work that may never come.

{{backend-workers 2 in running/backend.gl | The same functions with two workers, if each takes as long as it has statements. The longest is begun first, and the closures of the shorter ones run beside it.}}

**An example.** In the figure at the top, with one worker, `main` is taken first, and brings the copy of `counter.func2` that was made when `counter` was inlined into it, and that brings its own closure. Then come the others by size: `counter.func1`, `type..eq.SG`, `counter` with its closure, and last the three that have one statement or two.

### If a worker fails

A panic in a worker is caught there, and reported as [an internal error](messages.md#when-the-compiler-itself-is-wrong) with the name and the place of the function. A lock makes sure that only one worker reports. With `-d=panic` or `GLOSS_ICE_TRACE` it is not caught, and the traceback is the worker's.

## What workers may do at the same time

While the workers run, all of this is shared:

| Shared | What keeps it right |
| --- | --- |
| the table of symbols by name | a map that several tasks may use. The first use of a symbol, which fills it, is done under the lock `hashmu` |
| the attributes of a symbol | one word, changed by an atomic instruction that tries again if another was faster |
| constants of floating point | made under `hashmu`, on a list of their own, `constSyms`, which is sorted at the end |
| wanted types | under a lock, and sorted before they are written |
| frames that are too large | under a lock, and sorted before they are reported |
| the sizes of types | `calcSizeDisabled` is set: a type whose size has not been worked out is an internal error |
| the array of instructions | each worker has its share: 10,000 records divided by the number of workers |
| memory of the SSA passes | each worker has a cache of its own, by its number |
| the list of errors | nothing. The flags that make a worker print have [the compiler use one worker](flags.md#one-function-at-a-time) |

The rule behind the table: whatever is on a list in the object is put there before the workers start, or after they have ended, or is sorted. Then the object does not depend on their number or their speed. The check of this page compiles one program with 1, 2 and 7 workers, and compares the bytes.

`-c` says how many there are. Without it there are as many as processors. The build command shares the processors out among the packages that it compiles at once.

## Why it is so

The compiler could first find everything that is needed and then compile it. It would have to walk through descriptors, functions and their bodies twice, by the same rules, and the two would have to agree for ever. Asking and writing at once needs one set of rules, and a loop that is a dozen lines long.

The other way out is to compile each function as soon as it is prepared. Then every worker would ask for types, make data and rewrite trees while the others do, and all three would need locks.

## Cost

The loop itself costs nothing. Of the time in `be:compilefuncs`, preparing is done by one worker, so it limits what more workers can gain.

## How to test your own

- **The order.** `glossc -c=1 -W=2 -S -v` prints `after walk F` when a function is prepared, with its body, and a line `obj: 00000 ... TEXT F` when it is compiled. Compare the order of the functions, and count the statements by the lines that begin with one dot and three blanks. The figure at the top is made this way, and the check of the site does it for five programs and packages on both machines.
- **The object.** Compile a package with `-c=1` and with `-c=8`. The two files have to be equal. If they are not, some list is filled by the workers and not sorted.
- **Leftovers.** At the end the queue has to be empty, and so has the list of wanted types. The compiler stops with "uncompiled functions" if the queue is not.
