title: Variables and functions
tab: Names and functions
chapter: 3.15
place: 2
need: Required. The names of closures can be others, as long as no two are the same.
search: What the Gloss back end knows of a variable and of a function. It explains the node for a name with its class, its flags and the place where its value is defined, how a function lists its parameters, results and variables and in which order, how a closure's copy of a variable refers to the original, and how the functions that have no name in the source are called.

{{dump ir area before escape :: DCLFUNC main.area :: DCLFUNC-body | DCLFUNC, PPARAM, PPARAMOUT, PAUTO | The function `area` with its list of variables: a parameter, a result, and five variables of its own, two of them made by the front end.}}

A walk over the body of `area` comes to the variable `r` three times. What a step wants to know there is not in the body: is `r` a parameter, does somebody take its address, will it be on the stack? The answer must be the same at all three places, and a step that learns something at one of them must tell the others. So all this is kept in the one node that stands for the variable, its **name**, and the function has a list of these nodes.

## The name

`Name` is the struct of an `ONAME`: a variable, a parameter, a result, a global variable, or a function. It serves also a type that is declared, with the operation `OTYPE`, and a declared constant, with `OLITERAL`. There is exactly one for each of them.

```layout 160 of=compiler/lib/backend/ir/name.gl:Name | A name. It begins as every expression does.
48 MiniExpr : its type is here
1 builtinOp : the operation, for the name of a builtin such as `append`
1 *class : what kind of variable it is
2 pragma_ : the attributes of a type
2 flags : sixteen facts
2 dictIndex : see [[3.21]]
8 sym_ : the name and its package
8 *Func : for a function, its `Func`
8 offset_ : the place in the frame, once it is known
16 val_ : the value of a constant
16 opt : room for one step to keep something here
8 embed : the files to embed in a global variable
16 defn : where its value comes from
8 curfn : the function that declares it
8 heapaddr : if it is moved to the heap, the variable with its address there
8 outer : for the copy of a closure, the next one outward
```

**The symbol is not the identity.** Two variables `x` in two blocks of a function have the same symbol, and two nodes. Whoever compares variables compares nodes. In a dump they can only be told apart by their place.

**`curfn`** is the function whose list has the variable. For a global variable or a function it is nil, and that is how a step asks "is this one local?".

**`opt`** belongs to whichever step is running. It has to be empty when a step begins, and the step empties it at its end. [[Escape analysis => 3.31]] keeps its own record of a variable there.

## The class

The class, or **storage class**, says where a variable is, and with this how code reaches it.

{{check nodes-classes}}
| Class | What it is | Where it is |
| --- | --- | --- |
| `PEXTERN` | a global variable | at a fixed address |
| `PAUTO` | a variable of the function | on its stack, or in registers |
| `PPARAM` | a receiver or a parameter | where [[the calling convention => 4.1]] puts it |
| `PPARAMOUT` | a result | the same |
| `PAUTOHEAP` | a closure's [copy of a variable](#variables-of-a-closure) around it | in the closure, or behind an address that is there |
| `PFUNC` | a function | code |

`Pxxx`, the number 0, is no class: the empty name has it, a constant, and names that the maker of SSA uses for parts of a variable. `PTYPEPARAM` is never used by Gloss.

**The heap is not a class.** [[Escape analysis => 3.31]] may find that a variable outlives its function. It keeps its class, `PAUTO`, `PPARAM` or `PPARAMOUT`, and `esc` becomes 2. Then [[the maker of SSA => 4.8]] makes one more variable, `&x`, for the address of `x` in the heap, and puts it into `heapaddr` of `x`. A parameter still arrives where the caller has put it, and is copied to the heap first.

So "is it on the stack?" is asked of both, the class and `esc`. `onStack` is yes for `PPARAM`, `PPARAMOUT` and `PAUTO` unless `esc` is 2, no for `PEXTERN` and `PAUTOHEAP`, and a mistake for a name of any other class or operation.

## The facts

[The reference page](../ref/tree-operations.md#flags) lists the sixteen flags. Six matter in this part:

- `Used`: something reads it.
- `Addrtaken`: there is an `&x` of it or of a part, or a closure refers to it. [`newAddrExpr`](tree.md#making-a-node) sets it. It is never taken back but by [[one step => 3.30]], so it can be set although no `&x` is left.
- `AutoTemp`: the compiler has made it to hold a value for a moment. No debugger shows it, and messages say "string value" in place of its name.
- `IsClosureVar` and `Byval` are [explained below](#variables-of-a-closure).
- `Readonly`: a global variable that nothing may write to.

## Where the value comes from

`defn` leads from a variable to the node that gives it its first value. It is what makes questions like "is this a call of a function that is known?" cheap: from the name to the assignment, from there to the right side.

| The name | `defn` |
| --- | --- |
| `var x = v`, `val x = v` | the `OAS` |
| `var a, b = f()` | the `OAS2FUNC`, or another assignment to several places |
| the variable of a `for` over a value | the `ORANGE` |
| the variable of a case in a switch over types | the `OTYPESW` |
| a function whose body is compiled here | its `Func` |
| a global variable that has a value | the assignment in the function that sets up the package |
| a closure's copy | the name of the original variable |
| a parameter, a result, a variable declared without a value, a function of another package | nil |

The assignment that `defn` leads to is the first, and there may be others. That the value is still the same must be [[shown separately => 3.23]].

A variable is also declared by a statement, an `ODCL`, which says where its life begins: in a loop there is a new one each round. For most variables it stands in the `init` of the assignment that defines them.

## The function

A function has two nodes. Its `Func`, an `ODCLFUNC`, is the function with its body. Its `Name`, an `ONAME` of the class `PFUNC`, stands wherever the function is mentioned. They point to each other by `nname` and `Func`. A function of another package that is only called has both too, and no body.

The type of the function and its symbol are those of its name. The place of the `Func` is that of the word `fn`, and the place of the name that of the name.

[The reference page](../ref/tree-operations.md#the-structs) has all fields of a `Func`. These are the ones that this part works with:

| Field | What must be true of it |
| --- | --- |
| `body` | the statements, in order. Empty for a function that is written in assembly |
| `nname` | never nil |
| `dcl` | [all variables of the function](#the-order-of-the-variables) |
| `closureVars` | what it takes from outside: empty but for a closure |
| `oClosure` | the `OCLOSURE` that makes a value of the function, or nil for one with a name |
| `closureParent` | the function that the closure is written in |
| `label` | how many labels have been made. The next is called after this number, `.s0` in a switch or `.i0` at the end of an inlined body, and the count goes up |
| `ABI` | how it is called: 1, `ABIInternal`, for all but assembly |
| `pragma`, `flags` | its attributes, and eleven facts |

**To make a function** with a place, a name and a type:

1. Make the name: `newNameAt` with the symbol and the type. Its class is `PFUNC`. Mark the symbol as that of a function, since [[its symbol for the linker => 5.1]] is made in another way than a variable's.
2. Make the `Func`: `ODCLFUNC`, `nname` is the name, `ABI` is `ABIInternal`, and the state of typing 1. Set `Func` of the name.
3. If it has a body, put it into the package's list `funcs`. What is not there is not compiled.

## The order of the variables

`dcl` has all parameters, then all results, then all other variables. The order inside the first two is that of the type, the receiver before the parameters. The third part grows as variables are made.

This order is relied on. The step that gives parameters their registers walks over the type and over `dcl` side by side, and takes the n-th name for the n-th parameter. In all {{m nodes.functions}} functions of the library and the runtime it is so.

```pseudo | The parameters and results of a new function f.
declareParams(f):
    f.dcl must be empty
    side(f, the receiver, if there is one,
        and the parameters, PPARAM, "~p")
    side(f, the results, PPARAMOUT, "~r")

side(f, list, class, text):
    for i, p in list:         -- i from 0
        s = p.sym
        if p has no name, or it is _:
            s = text and i, in f's package
        n = newNameAt(p.pos, s, p.type)
        n.class = class
        n.curfn = f
        put n at the end of f.dcl
```

The receiver counts as a parameter. A name with `~` cannot be written in a program.

A variable is added by `newLocal`: a new name of the class `PAUTO`, with `curfn`, at the end of `dcl`. The parameters have to be there already.

**A temporary** is a variable that a step makes. `tempAt` computes the size of the type, and makes a local variable called `.autotmp_` with a number, which is the length of `dcl` before it is added. Two that are made for one function are never called the same, because `dcl` only grows. But an inlined body brings its variables along with their names, so `.autotmp_2` may be there twice. `Used` and `AutoTemp` are set, and `esc` is 3: escape analysis has run, or need not look at it.

The table has the names in `dcl`, in their order. A `T` in the third column is a temporary, and an `L` a local variable `v`.

{{check nodes-declared}}
| Receiver and parameters | Results | Then | `dcl` |
| --- | --- | --- | --- |
| `s` | `.t1` | `L` `T` | `s` `.t1` `v` `.autotmp_3` |
| `_` `by` `_` | `_` | `T` `T` | `~p0` `by` `~p2` `~r0` `.autotmp_4` `.autotmp_5` |
| | `_` `err` | `T` `L` `T` | `~r0` `err` `.autotmp_2` `v` `.autotmp_4` |

## Variables of a closure

A function inside another may use its variables: they are **captured**. In the program below, the function that `scale` gives to `each` uses `by`, `n` and `most`:

{{code docs/internals/running/nodes.gl scale}}

The two functions are compiled apart, and run with frames of their own. So `most` in the inner one is not the same place as `most` in `scale`, and it gets a name of its own: a **copy**. The copy has the class `PAUTOHEAP` and the flag `IsClosureVar`. `outer` is the variable that it was made from, and `defn` the original.

{{dump ir scale.func1 before escape in running/nodes.gl :: DCLFUNC main.scale.func1 :: DCLFUNC-body | DCLFUNC-ClosureVars, IsClosureVar, PAUTOHEAP | The function inside `scale`. Its own parameter is in `dcl`, and the three variables that it takes from outside are in a list beside it.}}

`outer` and `defn` differ when functions stand three deep. The innermost has a copy of the middle one's copy. Its `outer` is that copy, because the middle function has to hand the variable on. Its `defn` is the variable itself.

```pseudo | Function f gets a copy of the variable n of the function around it.
newClosureVar(place, f, n):
    n must be PAUTO, PPARAM, PPARAMOUT
        or PAUTOHEAP
    c = a name, with n's symbol and type
    c.curfn = f
    c.class = PAUTOHEAP
    c.IsClosureVar = yes
    c.defn = canonical(n)
    c.outer = n
    put c at the end of f.closureVars
    return c

canonical(n):
    if n.IsClosureVar, and n.defn not nil:
        return n.defn
    return n
```

`canonical` gives the variable that a name stands for: for a copy the original, for all others the name itself.

A global variable is not copied. It has one address, which every function knows.

**By value or by address.** If nothing changes the variable after the closure is made, the closure can hold its value. Otherwise it holds its address, and the original has to live as long as the closure. [[Escape analysis => 3.31]] decides, for it knows who changes what: the value is taken if nobody takes the address, nobody sets the variable a second time, and the type has at most 128 bytes. The answer is the flag `Byval` of the *original*, and all copies are asked through `canonical`: there is one variable and one decision. A variable that is taken by address gets `Addrtaken`.

Most closures see the values of variables that never change, and most variables are small. The limit of 128 is a habit. It keeps a closure from becoming a copy of a large array.

**The dictionary** of a generic function is such a variable too, the last in the list, and always by value. [[3.21]] explains it.

**Near the end the copies become ordinary variables.** [[Walk => 3.34]] turns a closure that is called where it is written into a call with more arguments. The copies are put *before* the parameters in `dcl`, with the class `PPARAM`; for one that is held by address a new parameter `&x` stands there, and is the `heapaddr` of the copy. For all other closures [[the maker of SSA => 4.8]] does it: a copy that is held by value, has no `Addrtaken` and fits into registers becomes a `PAUTO` at the end of `dcl`, and any other gets a `heapaddr`. Only a dump after these steps shows it.

**A hidden parameter** is something that a function gets like a closure, without one around it. The function for a method value such as `p.scale`, taken without calling it, has the receiver there, under the name `.this`. A parameter that belongs to no function is made, marked `Byval`, and given to `newClosureVar`, and the function gets the flag `Needctxt`: it is called with the address of its closure in a register.

## The names of functions

Every function needs a name that no other in the program has. It is seen by the linker and stands in the trace of a panic. This program has most of the cases:

{{code docs/internals/running/nodesnames.gl first}}

{{code docs/internals/running/nodesnames.gl pick}}

{{code docs/internals/running/nodesnames.gl outer}}

Besides these it has a function `call`, which calls what it is given, two functions called `init`, and `main`. The table has all functions that the back end has for it.

{{check nodes-functions}}
| In the program | Its name |
| --- | --- |
| `call`, `outer` and `main` | `call` `outer` `main` |
| the two functions `init` | `init.0` `init.1` |
| what sets up `first` | `init` |
| the function in the value of `first` | `init.func1` |
| `pick`, for a `List<int>` | `Pick[go.shape.int]` `Pick[int]` |
| `inner` | `outer.func1` |
| the function in `inner` | `outer.func1.1` |
| its copy, once `inner` is inlined | `outer.func1.func1#...#` |
| the call of the `defer` | `outer.deferwrap1` |

**A function with a name** keeps it, with these exceptions:

- One that is `pub` begins with a capital in the back end, by [the rules for names in the unit](../ref/carriers.md#how-a-name-is-spelled).
- `init` may be there several times. The functions are called `init.0`, `init.1` and so on, in the order of the source, file after file. `init` alone is the function that the compiler makes to set up the variables of the package. A function that stands in the value of such a variable is written in `init`.
- An instance of a generic function has its types in square brackets: `Pick[go.shape.int]` is the code, and `Pick[int]` a small function that calls it with a dictionary. [[3.21]] explains the two.
- `_` has no name in the back end, for the front end leaves such a function out. (The compiler has a rule for it all the same: `glob.` stands in place of the function's name, as in `glob..func1`, and one counter serves all functions called `_`.)

**A method** `scale` of the type `Point` is called `Point.scale`, and `(*Point).scale` if its receiver is a pointer. If the method is not public and comes from another package than the type, that package's path stands between: `Point.a/b.scale`. This happens to a struct that has gained the method from a field. Two such methods of one name would clash otherwise. The function for a method value, `p.scale` without a call, has `-fm` at its end: `Point.scale-fm`. The function belongs to the package of the type, and for a type without a name to a package called `go`. A path in a symbol has every byte up to the space, `%`, `"`, bytes from `0x7f` up, and the dots after its last `/`, written as `%` and two small hexadecimal digits.

**A function without a name** is called after the one around it, with a word that says why it is there, and a number. The table has the names if a function makes three of them, one for each reason, in this order:

{{check nodes-closures}}
| Why it exists | In `area` | In `area.func1` |
| --- | --- | --- |
| it is written so, or the front end has made it | `area.func1` | `area.func1.1` |
| the call of a `go` statement needs arguments | `area.gowrap1` | `area.func1.gowrap1` |
| the same for `defer` | `area.deferwrap2` | `area.func1.deferwrap2` |

*In* `area.func1` means in any function without a name: the word `.func` is written once, at the first level, and below it a dot is enough. The front end makes a function for the body of a loop over an iterator, among others, and it is named and counted like one that is written.

Each function has two counters, which begin at 1. One is for the functions of the first row, and [[the reader of its body => 3.20]] counts, so that a number is the same however often the body is read. The other is for `go` and `defer` together: that is why the third name above has a 2. (Only the library and the runtime have a `go` statement. A program calls `sync.spawn`.) The compiler has a third counter and the word `-range`, `area-range1`, for loop bodies that the unit marks as such. No unit of Gloss does.

**A copy by inlining.** If `f` with a closure in it is inlined into `g`, the closure is compiled again for `g`. Its name is put together from both:

1. the name of `f`, where a reader would look for it, and the package of `f`;
2. the word, which depends on `g`: `.func` if `g` has a name, and the dot if it has none;
3. the number that it has in `f`;
4. `#`, twelve characters that differ for each place of inlining, and `#`. If the name has such a piece already, that is taken out first.

So `f.func1`, inlined into a function with a name, becomes `f.func1#RUcXmq8FUQI=#`. But `outer.func1.1` of the program above stands in a function without a name. When that is inlined into `outer`, its closure gets the word `.func` and is `outer.func1.func1`. When the object file is written, the piece between the `#` is taken off, and [[the linker tells functions of one name apart by their content => 6.1]]. The real compiler makes the twelve characters from the numbers of the inlined calls; anything that is different for each will do.

## The package

{{check fields compiler/lib/backend/ir/package.gl Package}}
| Field | Type | What it has |
| --- | --- | --- |
| `imports` | `List<*types.Pkg>` | the packages that it imports, in the order of the source |
| `inits` | `List<*Func>` | the functions that set up its variables, in the order in which they run |
| `funcs` | `List<*Func>` | every function to compile: those of the source, methods, instances of generic ones, closures, wrappers |
| `externs` | `List<*Name>` | its variables, types and constants |
| `asmHdrDecls` | `List<*Name>` | what the header for assembly shows, with `-asmhdr` |
| `cgoPragmas` | `List<List<string>>` | directives for the linker, of [[code that calls C => 1.11]] |
| `embeds` | `List<*Name>` | the variables with an embedded file |
| `pluginExports` | `List<*Name>` | not used by Gloss |

`funcs` grows while the package is compiled: a step that makes a function puts it there. So whoever goes through it must not stop at the length that it had at the start. [[3.10]] says in what order the functions are taken.

## Cost

Of the {{m nodes.area}} nodes of `area` {{m nodes.areaNames}} are names, and they take a third of the memory. The names are the part of the tree that stays longest, since [[the maker of SSA => 4.8]], the layout of the frame and the debug information all speak of variables by their names.

## What can be left out

- `AutoTemp`, `Used`, `InlFormal` and `InlLocal` are for messages and the debugger.
- Every captured variable may be taken by address. Programs are right then, and more variables go to the heap.
- `CoverageAuxVar`, `Libfuzzer8BitCounter`, `PTYPEPARAM`, the fields for WebAssembly and `fieldTrack` are for things that Gloss does not have. Do not make them.

## How to test your own

- Print the list `dcl` of every function in a package and compare it with the part `DCLFUNC-Dcl` of `-W=2`, where it says `before escape`: the names, the classes and the order.
- Write a function with three functions one inside the other, in which the innermost uses a variable of the outermost, and compare the lists `DCLFUNC-ClosureVars`. The middle one must have the variable too, even if it does not use it.
- The names of all functions are in the symbol table of an executable, which `nm` prints on macOS and on Linux. Look for `.func`, `.gowrap` and `.deferwrap`. The object files have them as well, as [[a later chapter => 6.2]] shows.
