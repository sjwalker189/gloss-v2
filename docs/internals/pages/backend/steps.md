title: The back end from end to end
tab: The back end
chapter: 3.10
place: 1
need: Required. The table of steps says which of them a first version can leave out.
search: Every step of the back end of the Gloss compiler in its exact order, from the command line to the object file, with what each step leaves for the later ones, which of them work on the whole package and which on one function at a time, and the reasons for the order.

{{dump backend times | fe:unit, be:compilefuncs | The parts of the back end by the compiler's own clock, for the running program. The times are never the same twice. [A later page](reports.md#the-parts) says which steps are in which part.}}

The front end has checked the program and written the [[unit]]. The back end makes an [[object => 6.2]] of it: the machine code of `area` and `main`, the data that they use, and a description of the package for those that import it. No single step does that. The back end is a row of some forty steps over the same few tables, and most of the mistakes that one can make in writing it are mistakes of order. A step that comes too early reads a table that is not full yet, and one that comes too late finds that its input is gone.

This page has the row, and what each step leaves. [The next one](queue.md) is about its middle, where functions are compiled until nothing new appears.

## What goes in and what comes out

In: a command line, with the path of the package, the file of the unit, and the file that says where the compiled packages are that it imports. The unit names functions, types, variables and constants, and has the bodies of the functions. All of it has been checked, so the back end has few errors to report: a frame of more than 1 GB, a function that is written in assembly too, and what it finds wrong with itself.

Out: one file, an [[archive]] with two members. `__.PKGDEF` is the [[export data]], and `_go_.o` the object.

The front end and the back end are one program, `glossc`. The first hands the unit to the second through a file, as if they were two, and puts `-glossunit FILE` before the arguments. So you can write either half and put it in the place of the real one.

```graph | What passes from one part of the row to the next. The arrows on the left go in a circle until nothing new appears.
flags -> read
read -> whole
whole -> loop
loop -> prepare, last
prepare -> compile
compile -> loop : new types and functions
last -> file
flags : the command line / the runtime's functions, the machine
read : the unit and the packages / functions, declarations
whole : the whole package / inlining, wrappers, escape analysis
loop : what is wanted / descriptors, variables
*prepare : one function at a time / order, walk
*compile : several at once / SSA, instructions, bytes
last : data for all functions / numbers of symbols
file : the archive
```

## What the steps share

Hardly any step returns something. They read and change a few tables that all of them know:

| Name in the source | What it holds | Filled by | Read by |
| --- | --- | --- | --- |
| `base.flag`, `base.debug` | [the flags and the settings](flags.md) | reading the command line | all steps |
| `base.ctxt` | the [[link context]]: a table from names to [[symbols]], the list of functions and the list of data that the object will have, and the table of source positions | all steps that make a symbol | the assembler, and the steps that number the symbols and write the archive |
| `typecheck.target` | the package: `funcs`, `externs`, `inits`, `imports`, `embeds` | reading the unit; later steps add functions | `funcs`: each step on the whole package, and the loop. `externs`: the loop. `inits` and `imports`: `makeTask`. `embeds`: `dumpdata` |
| `types.localPkg` and others | the packages, each with its names | reading the unit | every step that needs something by its name |
| `signatslice` in `reflectdata` | the types whose [[descriptors => 3.39]] are wanted and not written yet | any step that meets such a type | `writeRuntimeTypes`, in the loop |
| `compilequeue` in `gc` | the functions that are ready to be compiled | `enqueueFunc`, in the loop on the next page | `compileFunctions`, in the same loop |

`funcs` has every function that will be compiled, in one list: those of the source, the methods, the [[instances]] of generic functions, and the functions that stand inside others. `externs` has the declarations of the package that are no functions: its variables, its constants and its types. `inits` are functions of `funcs` too: those that give the package's variables their values.

## Before the unit is read

The first column has the function as `gc.Main` calls it. The table and the three after it have all of its calls in their order, but for conversions, questions, errors and the clock.

{{check backend-phases}}
| Step | What it does | A first version |
| --- | --- | --- |
| `archInit` | chooses the machine: the functions that make its instructions, its registers, and the largest size of a type | needs it |
| `obj.linknew` | makes the context, with empty tables, for the system of `GLOSS_OS` | needs it |
| `base.parseFlags` | [reads the command line](flags.md) | needs four flags |
| `base.adjustStartingHeap` | asks the collector of the compiler's own process not to begin before the heap has 128 MB. Not with `-c=1`, nor if `GLOSS_GC` or `GLOSS_MEMLIMIT` is set. `-d=gcstart=N` is another number, and is always followed | can do without |
| `types.newPkg` | makes the package that is compiled, and [seven that nobody wrote](#packages-that-nobody-wrote) | needs five of them |
| `dwarfgen.recordFlags` | notes for a debugger [which flags changed the code](flags.md#what-is-noted-for-a-debugger) | can do without |
| `obj.newDwarfFixupTable` | makes an empty table for the descriptions of functions that are copied into others: they are complete only when the last function is compiled. Only with `-dwarf` | can do without |
| `types.parseLangFlag` | checks `-lang`. Nothing depends on it | can do without |
| `ssagen.newSymABIs`, `symABIs.readSymABIs` | reads which functions are written in assembly, or called from it: `-symabis` | needs it for packages with assembly |
| `ssagen.arch.linkArch.init` | the machine's assembler gets its tables ready | needs it |
| `startProfile` | begins the profiles of the compiler itself that a flag asks for | can do without |
| `dwarf.enableLogging`, `logopt.logJsonOption` | two sorts of notes: `-d=dwarfinl` and [`-json`](reports.md#the-log-of-optimizations) | can do without |
| `ssagen.initEnv` | reads `GLOSS_SSAFUNC` and `GLOSS_SSADIR`, which ask for [[dumps => T.3]] | can do without |
| `typecheck.initUniverse` | makes the types and the functions that every program knows | needs it |
| `typecheck.initRuntime` | declares [the functions of the runtime](../ref/runtime-calls.md) that compiled code calls | needs it |
| `rttype.init` | knows the types of the runtime's own structs, for which descriptors are laid out | needs it |
| `ssagen.initTables` | the table of [[intrinsics]]: functions that become an instruction. Some of them name types, so it comes after those | can do without |

`types.maxWidth`, the largest size, and the size of a pointer are set between `ssagen.initEnv` and `typecheck.initUniverse`. No size may be asked for before.

### Packages that nobody wrote

A symbol's name begins with the path of its package. The compiler makes symbols that belong to no package of the program, and calls functions of the runtime that the program does not import. For these it has packages of its own. What stands before the dot in a symbol's name is the **symbol prefix**.

{{check backend-packages}}
| Path | Name | Prefix | What is in it |
| --- | --- | --- | --- |
| `-p` | none | the path, [with some characters escaped](../ref/carriers.md#how-a-name-is-spelled) | the package that is compiled |
| `go.builtin` | none | `go:builtin` | `len`, `append` and the types that need no import |
| `unsafe` | `unsafe` | `unsafe` | `unsafe.Pointer` and its functions |
| `go.runtime` | `runtime` | `runtime` | the compiler's own declarations of the runtime's functions |
| `go.internal/runtime/maps` | `internal/runtime/maps` | `internal/runtime/maps` | the same for the package that has maps |
| `go.itab` | `go.itab` | `go:itab` | the tables of methods of a type for an interface |
| `go` | none | `go` | methods of types without a name |
| `go.coverage` | `runtime/coverage` | `runtime/coverage` | nothing in Gloss |

The path is not the prefix because the runtime is compiled by the same compiler. It then has two packages that lead to `runtime.newobject`: its own, with the type that it declares, and `go.runtime`, with the type that the compiler calls it by. The two types may differ in small things, and must not be mixed up. For the linker both are one symbol.

A first version needs the first six rows: the last two are for rare methods, and for nothing.

## The package as a whole

Now the unit is read, and the package is worked on as one thing, by one task.

{{check backend-phases}}
| Step | What it does | What it leaves |
| --- | --- | --- |
| `noder.loadPackage` | reads the [export data of the packages](../pkgbits/container.md) that the unit names, then [[the unit => 3.19]] and [[the bodies => 3.20]]. Any error ends the compiler here | `target.funcs`, `externs`, `inits`, `imports`, and a tree for each body |
| `dwarfgen.recordPackageName` | notes the package's name for a debugger | a symbol |
| `ssagen.initConfig` | makes what the SSA passes share: the machine's registers and rules, the symbols of the runtime's functions, and a cache for each worker | `ssaConfig`. From here on no new pointer types are remembered |
| `coverage.fixup` | nothing: the build command never asks for coverage | |
| `pgoir.new` | reads a [[profile => 3.27]], if `-pgoprofile` names one | which calls are frequent |
| `bloop.walk` | nothing: it looks for the package `testing`, which Gloss does not have by this path | |
| `interleaved.devirtualizeAndInlinePackage` | [[replaces calls => 3.25]] by the bodies of small functions, and calls through an interface by direct ones | shorter ways, longer bodies |
| `reflectdata.glossDeepCalls` | replaces `clone` and `cmp` of known types by [[functions made for the type => 3.28]], and drops instances that nothing calls now | |
| `noder.makeWrappers` | makes [[the methods => 3.22]] that only pass a call on, for types that need them | more functions in `target.funcs` |
| `loopvar.forCapture` | gives a loop [[a new variable for each turn => 3.29]], for each function in the order of the list | |
| `pkginit.makeTask` | works out what can be laid out as data, and writes [[the package's record => 3.41]] with the functions to run at the start | the symbol `..inittask` |
| `symABIs.genABIWrappers` | makes a function between the two [[calling conventions => 4.1]] where assembly and Gloss meet | more functions |
| `deadlocals.funcs` | takes out assignments to variables that nobody reads. Not with `-N` | |
| `escape.funcs` | decides which variables [[have to be on the heap => 3.31]] | a mark on each variable and each allocation |
| `slice.funcs` | lets a list that grows [[begin on the stack => 3.32]] | |
| `loopvar.logTransformations` | prints what became of the loops, if `-d=loopvar=2` asks for it | |
| `ssagen.enableNoWriteBarrierRecCheck` | for the runtime only: notes who calls whom, before closures are taken apart | |
| `reflectdata.writeBasicTypes` | for the package `runtime` only: asks for the descriptors of `int`, `string` and the like, which belong to no other package | |

Of these, inlining and escape analysis go through the functions in the order of the [[call graph => 3.23]]: a function comes after those that it calls, because what is known of the called one decides about the call. All others go through `target.funcs` from the first to the last, or do not care.

In a first version these can be left out: the two that do nothing, the profile, devirtualization and inlining, `glossDeepCalls`, `deadlocals`, `slice` and the notes. The program is then slower and does the same. Not `escape`: without its marks a variable whose address leaves the function would lie on a stack that is gone. The cheap way is to say of every such variable that it escapes. These four are needed too, and this is what goes wrong without them:

- `makeWrappers`: a method that a type has from an embedded field, or from the value that a pointer leads to, does not exist where it is called through an interface. The linker finds nothing under its name.
- `forCapture`: closures that are made in the turns of a loop share one variable, and all see its last value.
- `makeTask`: variables whose value is not known when the program is compiled stay 0.
- `genABIWrappers`: compiled code and assembly do not find each other, since [their functions differ in the convention](symbols.md#finding-a-symbol).

## Function by function

{{check backend-phases}}
| Step | What it does | What it leaves |
| --- | --- | --- |
| `reflectdata.writeRuntimeTypes` | writes the [[descriptors => 3.39]] that are wanted | data, and functions that compare or hash |
| `dumpGlobal`, `dumpGlobalConst`, `reflectdata.needRuntimeType` | one of the three, for the next declaration in `externs`: a variable gets its symbol and its size, a constant of an integer type a note for a debugger, and for a type the descriptor is asked for | data; types that are wanted |
| `enqueueFunc` | prepares the next function of `funcs`: [[order => 3.33]] and [[walk => 3.34]] rewrite its body into simple statements | the function in the queue; data, types and closures that it needs |
| `compileFunctions` | empties the queue, with several workers: for each function [[SSA]], registers, instructions, bytes and tables | code, relocations, types that are wanted |
| `base.ctxt.dwFixups.finalize` | completes the descriptions of inlined functions, once | |

[The next page](queue.md) has the loop around these.

## The end

{{check backend-phases}}
| Step | What it does | What it leaves |
| --- | --- | --- |
| `ssagen.noWriteBarrierRecCheck` | for the runtime only: no function that must not have a [[write barrier => 4.15]] may call one that has | errors |
| `staticinit.addKeepRelocations` | ties the function that fills a map to the map, so that the linker drops both or neither | relocations |
| `dumpdata` | writes the data that belongs to all functions together, [see below](#data-that-comes-last) | data |
| `base.ctxt.numberSyms` | sorts the constants into the data and gives every symbol [[its number => 6.1]] | |
| `dumpobj` | writes the archive: the export data and the [[object => 6.2]] | the file |
| `dumpasmhdr` | with `-asmhdr`: writes the sizes of structs for files in assembly | a file, which stays if there are errors |
| `ssagen.checkLargeStacks`, `typecheck.checkFuncStack` | reports each frame of more than 1 GB, in the order of the source: "stack frame too large (>1GB)" and its parts in MB | errors |
| `logopt.flushLoggedOpts` | writes the [log of `-json`](reports.md#the-log-of-optimizations) | files |
| `base.exitIfErrors`, `base.flushErrors` | prints the messages. After an error the archive is removed, and the status is 2 | |
| `writebench` | with `-bench`: appends [the times](reports.md#times) to a file | a file |

The archive is written before the errors are looked at. That is no harm, since it is removed again, and it makes `-S` print the code of a package that has an error.

### Data that comes last

`dumpdata` runs after the last function, by one task, because the lists it adds to are not safe for several. In this order it writes

1. the masks of pointers for large types, in [the order that all types have](queue.md#writing-the-types);
2. the files that `#embed` names;
3. `go:map.zero`, as many zeros as the largest value of a map needs: what a look-up without a result points to. Only if a map needs it;
4. a [[function value => 4.1]] `F·f` for each function F that is used as a value, sorted by name;
5. for each function, in the order in which they were prepared, those of these that it has: the bit maps of its [[live pointers => 5.3]] for the arguments and for the locals, the list of variables on the stack that have an address, what its open-coded `defer` statements need, what a trace prints of its arguments, whether these are still right, what it wraps, and its [[jump tables => 5.4]].

Then `numberSyms` adds the constants of floating point and the large integers, sorted by name. They were made by several workers in any order, and the sorting makes the object the same each time.

## Why this order

Each line is a dependency. Break it, and the program is wrong or the compiler stops.

| First | Then | Because |
| --- | --- | --- |
| `recordFlags` | the change of `-l` | [`-l` is turned round](flags.md#l-is-turned-round), and the note has to say what was given |
| `initUniverse` | `initTables` | intrinsics on vectors name types |
| inlining | `glossDeepCalls` | a copied body comes from the export data of its package, where `clone` is still a call. If it were replaced first, the copies would be missed |
| inlining | `makeWrappers` | a wrapper has the callee inlined by itself, and is not to be copied into others |
| `forCapture` | escape analysis | a new variable for each turn is one that can escape |
| `genABIWrappers` | escape analysis | a wrapper is a function with parameters that may escape |
| escape analysis | `slice.funcs` | it changes lists of which it is known that they leave the function in one place only |
| escape analysis | `walk` | `walk` turns `&x` and closures into allocations, or not, by the marks |
| the last `walk` | `addKeepRelocations` | which maps have a function of their own is known then |
| the last function | `dumpdata`, `numberSyms` | the lists of symbols have to be complete |

## How to test your own

Take the real front end and the real linker. `glossc` writes the unit into the directory of `TMPDIR` under the name `glossunit-` and its process number, and the back end removes it when it has read it: copy it before, or stop the compiler with `-d=help`, which ends after the unit is written and before it is read. Then

1. give the unit to your back end, link its archive with `glosslink`, and run the program. The running program prints `total 15.14`;
2. compare the lists of symbols of the two objects. `glossc -S` prints them in the order of the object, first the functions, then the data. If a step is out of place, a symbol is missing, or there twice, or in another order;
3. run `glossc -bench=FILE` beside yours, if the time is what you are after.

The tables of this page are held to the source: the generator reads the calls of `gc.Main` and compares them with the first columns.
