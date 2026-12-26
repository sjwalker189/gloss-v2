title: Names, conventions and fixed places
tab: Names and conventions
chapter: 3.17
place: 2
need: Required. The check of the linker on who may name what can wait: it refuses programs and changes none.
search: How the parts of a Gloss program find each other below the language: the names of symbols, the attribute linkname with which one package reaches into another, the two calling conventions and the wrappers between them, the registers that have one purpose everywhere, and what the linker gives to the runtime.

{{dump asm usleep of runtime on linux/amd64 | CALL runtime.usleep(SB), XORPS, (TLS) | A function that nobody wrote. `usleep` is in assembly and takes its argument from the stack. The compiler has made a second function with the same name, which gets the argument in a register, puts it on the stack and calls the first.}}

[The page before](calls.md) says which functions there are. A call also needs the function's name for the linker, and both sides have to agree on where the arguments are and what is in the other registers. For code that the compiler makes from Gloss all of this follows from one rule. The runtime is not such code alone: some of it is in assembly, some functions belong to one package and are written in another, and the linker supplies variables that no file declares.

## The name of a function

A symbol is named by the [path of its package](../ref/path-rules.md), a dot, and the name in the source: `runtime.usleep`, `internal/bytealg.Compare`, `main.area`. [Symbol kinds, sections and names](../ref/symbol-kinds.md#names) has the forms for methods and for all that the compiler makes itself. Assembly writes a middle dot, `runtime·usleep(SB)`, and in a file of the package itself just `·usleep(SB)`.

In the runtime and the packages beside it, in `runtime/lib`, the name is kept as it is written. In all others a `pub` name gets a capital letter, `gloss/std/fmt.Println`, and [the reference page on names](../ref/carriers.md) has the rule. Whoever writes a symbol's name by hand, in assembly or in a `@linkname`, writes it in the form that the linker sees.

## A name for the linker

The mutex of `internal/sync` has to put a task to sleep. Only the package `runtime` can do that, and it does not offer it: a `pub` function would be for everyone. It cannot be imported the other way round either. So the function is declared in one package without a body, and written in the other under the name of the first. The attribute `@linkname` does this, and the name is called a [[linkname]]. It has three forms:

| Form | Where | What it does |
| --- | --- | --- |
| `@linkname("reflect.makemap") fn reflect_makemap(...) {...}` | before a function with a body, or one in assembly | **pushes** it: the symbol is `reflect.makemap`, and the package `reflect` has only `fn makemap(...);` |
| `@linkname("runtime.rand") fn runtime_rand() u64;` | before a function without a body | **pulls** one: calls of `runtime_rand` go to the runtime's `rand` |
| `@linkname fn nanotime() i64 {...}` | without a name | the symbol keeps its name, and others may pull it |

It also stands before variables. A fourth form, `@linknamestd`, is the third for packages of the library alone. In a list of the runtime's functions you will miss some of [those that compiled code calls](../ref/runtime-calls.md): `mapassign_fast64` is in `internal/runtime/maps`, pushed as `runtime.mapassign_fast64`.

A name is not a type. If the two declarations have different parameters nobody says so, and the rule of the page before applies: the same [words](calls.md#what-has-to-be-the-same), or the program is broken.

### Who may name what

The names of the runtime are not promised to anyone, but a program that has pulled one would hold them fast. So the linker refuses such a reference unless the runtime agrees. It looks at every reference that comes from a `@linkname` or from assembly:

```pseudo | Whether an object of the package p may refer to the symbol s. Library means a package that is compiled with -std: those of the tree.
may(p, s):
    if s is in the list of reserved names:
        return p is named there for s
    d <- the package that defines s
    if d is not of the library, or d = p:
        return yes
    if the code that is meant is in
            assembly, and no wrapper:
        if s begins with p: return yes
        if s has no dot: return yes
    mark <- that of the declaration of s
            in Gloss, or none
    if mark is @linknamestd:
        return p is of the library
    return mark is @linkname
```

Which code is meant? A function in assembly mostly has a **wrapper** beside it, which the next section makes, with the same name. A call from Gloss goes to the wrapper, and there the mark alone decides. A call from assembly goes to the function itself, and there the name is looked at first. A function `main.two` in assembly of the library was plainly written for the package `main`, and a name without a dot, like `_rt0_arm64_linux`, for code that is not Gloss at all. So one may be refused from Gloss and taken from assembly:

{{check contract-reached}}
| Written in assembly in the library | The mark of its declaration | A program names it in Gloss | and in assembly |
| --- | --- | --- | --- |
| `main.two` | `@linknamestd` | no | yes |
| `other.three` | `@linknamestd` | no | no |
| `other.four` | `@linkname` | yes | yes |
| `nodot` | `@linknamestd` | no | yes |

The message is `main: invalid reference to runtime.casgstatus`, and the linker stops at the first. The reserved names are a table of 71 in the linker's source, with one package for each, and none for `runtime.addmoduledata`. Most are names that one package of the library pushes into one other, and they are reserved for that other one: `internal/sync.throw` for `internal/sync`. A list of your own is made by this rule. `runtime.mapaccess1` is there with `runtime`, though it has the mark: `internal/runtime/maps` pushes it, and nobody else is to pull it.

A definition is never refused. A linker without this check makes the same programs.

## Two forms of one function

There are two [[calling conventions]]. Code made from Gloss passes values in [[registers => 4.1]], and the convention is called `ABIInternal`. It may change from one version to the next. Assembly is written by hand and cannot follow such changes, so for it there is an older one, `ABI0`, in which all arguments and results are on the stack, above the return address. A function in assembly has [[ABI0]] unless its name is followed by `<ABIInternal>`, which only [some packages](../ref/path-rules.md#the-runtime-s-packages-to-the-back-end) may write.

A name alone does not say which of the two is meant. In an object a symbol has a number for it, 0 or 1, and a reference has one too, so that one name can stand for two symbols. Where a function is needed in the form that it does not have, the compiler makes a **wrapper**: a function with the same name and the other convention that moves the arguments and calls the first.

The compiler has to know, before it compiles a package, what the assembly in it defines and calls. The assembler tells it, in a first run over the files that makes no code. With `-gensymabis` it writes a line `def` for each `TEXT`, and a line `ref` for each other operand of the form `name(SB)`, with a `$`, a `*` or a `+8` or without. Static names, with `<>`, are left out. Variables are not, and do no harm: nobody asks for them.

```text
def runtime.usleep ABI0
def runtime.memmove ABIInternal
ref runtime.badsystemstack ABI0
```

```pseudo | The forms of a function f that is declared in Gloss outside of a type, with or without a body, and without type parameters. own is the convention of the code there is. A function named _ is passed over.
forms(f):
    s <- the name in its @linkname, or
         path.name
    own <- ABIInternal
    if there is a line "def s c":
        if f has a body: an error,
            "defined in both Gloss and
            assembly"
        own <- c
    if f is marked @cgo_unsafe_args:
        own <- ABI0

    needed <- {ABIInternal}
    for each line "ref s c":
        add c to needed
    if f has @linkname, in any form, and
            it has a body or a "def" line:
        needed <- {ABI0, ABIInternal}

    for c in ABI0, ABIInternal:
        if c is in needed, and not own:
            make a wrapper with c that
                calls the form with own
```

`ABIInternal` is always needed: another package may call the function, and this one is compiled without a look at the others. With a `@linkname` even assembly of another package may call it, so both forms are made. If the wrappers are not used, [[the linker leaves them out => 6.5]]. The package `runtime` has between 400 and 520 of them, by the machine.

{{check contract-wrappers}}
| Function | Because | Its own | Wrapper for |
| --- | --- | --- | --- |
| `runtime.usleep` | it is in assembly, and Gloss code calls it | `ABI0` | `ABIInternal` |
| `runtime.memmove` | it is in assembly with `<ABIInternal>`, and has `@linkname` | `ABIInternal` | `ABI0` |
| `runtime.badsystemstack` | it is in Gloss, and assembly calls it | `ABIInternal` | `ABI0` |
| `runtime.nanotime` | it is in Gloss, and has `@linkname` | `ABIInternal` | `ABI0` |
| `runtime.gopanic` | it is in Gloss, and has `@linkname` | `ABIInternal` | `ABI0` |
| `runtime.casgstatus` | nothing asks for another | `ABIInternal` | - |

A wrapper is a [function without a stack check](rules.md), since it may be called where the stack must not grow. It has the flags `ABIWRAPPER` and `DUPOK`. One without arguments and results only jumps to the other function. On amd64 this holds only from `ABI0` to `ABIInternal`. The way back has work to do after the call, as the figure shows: the next section has the reason.

## Registers with one purpose

{{check contract-registers}}
| What is in it | arm64 | amd64 | Names in the assemblers |
| --- | --- | --- | --- |
| the task that runs, [`g`](records.md) | `R28` | `R14` | `REGG` `REGG` |
| the closure that is called, at the start of its code | `R26` | `DX` | `REGCTXT` `REGCTXT` |
| zero | `R31`, which is always 0 | `X15` | `REGZERO` `FREGEXT` |
| the frame pointer | `R29` | `BP` | `REGFP` |
| the return address | `R30` | none: it is on the stack | `REGLINK` |
| what the assembler needs for long constants and addresses | `R27` | none | `REGTMP` |
| what the check of the stack at the start of a function uses, and a jump that the linker puts in for a call that goes too far | `R16`, `R17` | none | `REGRT1` |
| the system's own | `R18` | none | `REGPR` |

Three things follow for the runtime's assembly.

- **`g` is always right in code made from Gloss**, and the first instructions of nearly every function rely on it: they read the limit of the stack through it. On arm64 it is `R28` in both conventions. On amd64 it is `R14` in `ABIInternal` alone. In `ABI0` that register may have anything in it, and the task is found in [[memory that belongs to the thread => 7.5]]. So a wrapper from `ABIInternal` to `ABI0` loads `R14` again after the call.
- **`X15` is zero on amd64** in `ABIInternal`, and the compiler stores it wherever it needs 16 bytes of zero. In `ABI0` it may be anything. The wrapper clears it after the call. arm64 has a register for zero in the processor.
- **No register keeps its value over a call** but these: `g`, the stack pointer, the frame pointer and the zero.

## What the linker gives

No file of the runtime sets these. The linker finds them by name, and writes their contents or their address.

{{check contract-linked}}
| Name | What it is |
| --- | --- |
| `_rt0_arm64_linux`, `_rt0_amd64_linux`, `_rt0_arm64_darwin` | the other way round: the first instruction of the program, which the linker looks up in the runtime's assembly and writes into [[the header of the file => 6.14]]. The name has the processor and the system: `_rt0_`, processor, `_`, system |
| `runtime.firstmoduledata` | [the record of everything else](../ref/program-tables.md): the runtime declares the variable, and the linker fills it |
| `runtime.lastmoduledatap` | a pointer to it |
| `runtime.runtime_inittasks` | a list of the records of initialization of the runtime and what it imports, in their order. Those of the other packages are in `firstmoduledata` |
| `runtime.text`, `runtime.etext`, `runtime.rodata`, `runtime.types`, `runtime.etypes`, `runtime.data`, `runtime.edata`, `runtime.bss`, `runtime.ebss`, `runtime.noptrdata`, `runtime.enoptrdata`, `runtime.noptrbss`, `runtime.enoptrbss`, `runtime.end` | [where the parts begin and end](../ref/symbol-kinds.md#where-the-parts-begin). The runtime reads the addresses from `firstmoduledata` |
| `runtime.pclntab`, `runtime.findfunctab` | [the tables of functions](../ref/program-tables.md#finding-a-function), found in the same way |
| `runtime.buildVersion` | the version of the toolchain, as a string |
| `runtime.disableMemoryProfiling` | true if nothing in the program asks for a profile of its memory |

What the runtime takes from the program is little: `main.main`, which it pulls as `main_main`, and the record `main..inittask`, if the package `main` has something to initialize.

## What is said beside a function

An attribute that stands before a function of the runtime is a promise, or an order to the compiler. [The reference page](../ref/attributes.md) has all of them. These four are a part of the contract, for compiled code of other functions depends on them:

- `@noescape`, before a function without a body: its pointers are not kept. The compiler cannot see into assembly and would otherwise have to put on the heap whatever a pointer to is passed. A wrong promise leaves a pointer into a stack that is gone.
- `@nosplit`: the function, called [[nosplit]], has no check of the stack at its start, and [[the linker adds up => 6.15]] what such functions use one after another, which may be 800 bytes.
- `@systemstack`: the check at the start uses [another limit](records.md#the-fixed-places), with which it fails on the stack of an ordinary task.
- `@nowritebarrierrec` and its relatives: [no pointer may be written with a write barrier](rules.md#no-write-barrier) in the function or in any that it calls.

## How to test your own

- **Wrappers.** Give your steps the lines of `-gensymabis` for a package and its functions, and compare with the compiler: `-d=abiwrap=1` prints a line for each wrapper it makes. The site's check does so for nine packages on all three machines, and the lists are equal.
- **References.** Link a small program that pulls one function of the runtime, for some with a mark and some without. The check of this page does it for some thirty, and for the four in the table.
- **Registers.** Write a function in assembly, `ABI0`, that fills every register it may with rubbish, and call it from Gloss code that uses a zero value and grows its stack afterwards.
