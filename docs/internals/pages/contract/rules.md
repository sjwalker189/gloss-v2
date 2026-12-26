title: What runtime code must not do
tab: Rules for runtime code
chapter: 7.1
place: 2
need: Required for whoever writes a runtime. A compiler can leave the two checks out: it then compiles a correct runtime as well, and a wrong one too.
search: What the code of the Gloss runtime must not do, and how the compiler holds it to that: no variable on the heap that nobody asked for, no write barrier where there is no processor, no growing stack where there is none to grow, and no stop in the middle. It has the search through the calls that finds a write barrier, step by step.

{{dump contract-barriers in running/contractbarrier.gl | prohibited by caller, called by | The compiler refuses a piece of a runtime. `note` says that nothing it calls may have a write barrier, and three calls further there is one.}}

Most functions of a program may do anything at any time: ask for memory, write a pointer, call a function with a large frame. They can, because the runtime sees to it that all is well when they run. The runtime's own functions run also when it is not:

| Where | What is missing there |
| --- | --- |
| while memory is handed out | the allocator. If it asked for memory, it would wait for a lock that it holds |
| on a thread without a [processor](together.md), as when a system call ends | the buffer that a [[write barrier => 4.15]] writes to, and the caches of the allocator |
| on a [[thread's own stack => 7.5]], where the [[scheduler]] runs, and in the handler of a signal | a stack that can grow |
| between two changes that belong together, as while a task passes from one thread to another | the right to be stopped, for whoever looks meanwhile finds a task that is nowhere |

A mistake here shows itself once in a million runs. So what can be checked is checked by the compiler, for the [packages of its list](../ref/path-rules.md#the-runtime-s-packages-to-the-back-end) and only with the flag `-std`. For the rest there are attributes and habits.

## No memory that nobody asked for

In a program a variable whose address outlives its function [[moves to the heap => 3.31]], and nobody is told. In a package of the runtime this is an error:

{{check contract-refused}}
| Package | File | The compiler says |
| --- | --- | --- |
| `runtime` | `var kept: ?*int = None; fn f(n: int) { var x = n; kept = &x; }` | `x escapes to heap, not allowed in runtime` |
| `errors` | `var kept: ?*int = None; fn f(n: int) { var x = n; kept = &x; }` | accepted |
| `runtime` | `fn f(n: int) fn() int { return fn() int { return n; }; }` | `heap-allocated closure f.func1, not allowed in runtime` |
| `runtime` | `fn use(p: *int); fn f(n: int) { var x = n; use(&x); }` | `x escapes to heap, not allowed in runtime` |
| `runtime` | `@noescape fn use(p: *int); fn f(n: int) { var x = n; use(&x); }` | accepted |
| `runtime` | `@noescape fn use(p: *Array<u8, 200000>); fn f() { var a = Array<u8, 200000>([]); use(&a); }` | `a escapes to heap, not allowed in runtime` |
| `runtime` | `struct T { n: int } fn f(n: int) *T { return &T(n: n); }` | accepted |
| `runtime` | `fn f(n: int) List<int> { return make(List<int>, n); }` | accepted |
| `runtime` | `fn f(a: string) string { return a + a; }` | accepted |
| `runtime` | `fn f(n: int) any { return n; }` | accepted |
| `runtime` | `fn f(n: int) { go print(n); }` | accepted |

The rule is about two things only: a variable, and a closure that is not made by `go` or `defer`. Whoever writes `&T(...)`, `make` or `append` sees that this is memory. So does the compiler let `a + a` and a value that becomes an `any` pass, where it is easier to overlook. The allocator itself may use none of these, and no tool says so.

A variable of more than 128 KB is moved to the heap whatever is done with it, and so refused.

## No write barrier

While the collector marks, each store of a pointer into the heap has to [[tell it which pointer went and which came => 8.18]]. Compiled code writes both into a buffer that belongs to the processor of the thread. When the buffer is full, a function empties it. So a thread without a processor must not run such a store, nor may the function that empties the buffer.

The compiler puts a write barrier at **a store of a type with pointers**, unless one of these holds:

- it goes to the function's own frame;
- the collector never looks for the type: it is a `uintptr`, or a pointer to a struct that has the field `sys.NotInHeap`;
- the place is known to be still zero, as in an object that was made just before, and what is written is no pointer into the heap: `None`, or the address of a variable of the program.

Writing `None` over a pointer is a store as any other. The pointer that goes has to be told.

Three attributes are about it, and each is read in the packages of the runtime only:

| Attribute | Meaning |
| --- | --- |
| `@nowritebarrier` | an error if the function has one itself |
| `@nowritebarrierrec` | an error if it, or any function that it calls, or that one calls, and so on, has one |
| `@yeswritebarrierrec` | the search does not go into this function: it takes care that there is a processor when it needs one |

The search comes last, when every function of the package is compiled, since only then the stores and the calls are known that are left. For each function f there are:

- `f.barrier`: the place in the source of the first write barrier that was put into it, or nothing;
- `f.handed`: the functions that f gives to `systemstack`, each with the place of the call. `systemstack(g)` calls g [[on the thread's own stack => 7.5]]; the compiler sees only that a function value is passed, so it notes these before anything is changed in f;
- `f.calls`: the functions that its instructions call by their names, in the order of the instructions, each with the place. A call that was replaced by the body of the function is no longer among them. For the body, the barriers and calls belong to f.

```pseudo | from has, for each function that was reached, the caller and the place of the call. For a root both are nothing.
search(functions of the package):
    from <- empty; queue <- empty
    for f in functions, in the order of
            the source:
        if f is @nowritebarrierrec:
            from[f] <- nothing
            add f to the queue
        if f is @nowritebarrier or
                @nowritebarrierrec, and
                f.barrier is not nothing:
            say at f.barrier: "write
                barrier prohibited"

    while the queue is not empty:
        f <- take the first of the queue
        if f.barrier is not nothing:
            report(f)
            go on with the next
        for g in f.handed, then f.calls:
            if g is of another package:
                pass over it
            if g is @yeswritebarrierrec:
                pass over it
            if from has g: pass over it
            from[g] <- f, place of call
            add g to the end of the queue

report(f):
    say at f.barrier: "write barrier
        prohibited by caller; ", f
    while from[f] is not nothing:
        c, place <- from[f]
        say "\n\t", place,
            ": called by ", c
        f <- c
```

Each function is looked at once, and those that are reached with fewer calls come first, so the chain that is printed is one of the shortest. A function with a barrier ends its branch: what it calls is not looked at, unless it is reached in another way. The same function may get both messages. They are sorted by their places at the end, as all errors are.

**What the search does not see.** A call through a function value, other than `systemstack`, leads nowhere. Neither does one into another package or into assembly, and what assembly calls is not known. `@yeswritebarrierrec` is believed. So a clean search is no proof.

### Writing a pointer all the same

The scheduler has to note which task a thread runs at moments when it has no processor. It uses a number: `guintptr`, `muintptr` and `puintptr` are types of `uintptr`, and a store of one has no barrier. Each has methods that turn it into a pointer and back, `ptr`, `set` and `clear`. For a field that is a pointer, such as `m.curg`, there is this:

{{code runtime/lib/runtime2.gl setGNoWB}}

This is only right if the object is reachable in another way, for the collector does not see the number. [The next chapter](together.md#links-the-collector-does-not-see) says what that way is for tasks, threads and processors.

## No stack that grows

The check at the start of a function may find too little room, and then the [[stack is copied => 8.17]] to a larger place. All pointers into it change. This must not happen while assembly holds such a pointer, nor on a stack that belongs to a thread, which cannot be copied.

- `@nosplit` leaves out the check. In exchange, all such functions that can be called one after another have to fit into the 800 bytes that are kept free below the limit of every stack. [[The linker adds them up => 6.15]], and refuses the program.
- `systemstack(f)` runs f on the stack of the thread, which has 16 KB or more, and comes back. A function that needs room and is called from one with `@nosplit` is called so.
- `@systemstack` before a function says that it is only called there. The check at its start uses another field of [the task's record](records.md#the-fixed-places), in which ordinary tasks have the largest number there is. So a call from such a task fails at once, and not when the room happens to be too small.

## No stop in the middle

A task can be asked to stop [[in two ways => 8.15]]: at the start of a function, where the check of the stack fails on purpose, and by a signal at almost any instruction. For the packages of the runtime the compiler notes that **no instruction is a place where a signal may stop it**. So only the starts of functions are left. Where even these are too many, code raises a counter of the thread:

{{code runtime/lib/runtime1.gl acquirem}}

{{code runtime/lib/runtime1.gl releasem}}

While `m.locks` is not 0, the check at the start of a function goes on running the task. Taking a lock of the runtime raises the counter too, by 16. If a request came meanwhile, `releasem` puts it back when the counter is 0.

## What else is different

- **These packages are always optimized.** The flag `-N` is ignored for them. Without optimization more stores keep their write barriers, and the search would refuse the runtime.
- `throw` ends the program with a message and all stacks. The compiler takes it as a [function that does not return](calls.md#functions-that-do-not-come-back).
- `newobject` is called for every size: the [functions for one size](calls.md#memory-for-a-new-object) are for other packages.
- [What a path allows](layers.md#what-a-path-allows) is a question of the front end, and has nothing to do with this list. `errors` is in the lowest layer, and may let a variable escape.

## How to test your own

- **The search.** Make packages with some thirty functions that call each other at random, some with a store of a pointer into a variable, some with each attribute, and some calls through `systemstack`. Mark each function `@noinline`. Compile them as the package `runtime`, `glossc -p runtime -std -e`, and compare the messages with those of your steps, with their chains. The site's check does this for 90 packages. `-d=wb` prints each write barrier that is put in.
- **The table.** Give your compiler the files above under both paths.
- **A runtime.** It compiles, or it does not. What the compiler cannot see is found by running it with little: one processor, a collection at each allocation, `GLOSS_DEBUG=gcstoptheworld=1`.
