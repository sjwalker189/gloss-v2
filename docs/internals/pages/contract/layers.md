title: What the runtime is made of
tab: The runtime's packages
chapter: 7.1
place: 1
need: Required: the layers and what each may do decide where a piece of a runtime can stand. The list of packages is a reference.
search: The layers below a Gloss program, from the package runtime to the standard library: which package may import which, what a package may write because of its import path, the packages that the running program needs, and the settings that are fixed when the runtime is compiled.

{{dump trace init :: init :: total | runtime, gloss/prelude, gloss/std/fmt | What happens before the first line of `main` in the running program. Each line is a package that has something to do before it is used, in the order in which they are ready.}}

The running program has one import, `std.fmt`. On macOS its executable is made of 58 packages, and the import leads to each of them. They hand out the memory, start the threads, turn 15.14 into text and call the system. This part of the guide is about them, and this page says how they lie on each other.

The question is not only one of order. The code that starts a task cannot be written with tasks. The code that gets memory cannot ask for memory. A package that holds tables of characters may do all that, but is needed by one that may not. So each package has a place, and the place decides what may be written in it.

## The layers

{{check contract-layers}}
| Directory | Its packages are called | Without an import they see | Imports from other layers |
| --- | --- | --- | --- |
| `runtime/lib` | `runtime`, `sync`, `internal/abi`: the path below the directory | `internal/core`, which itself sees nothing | nothing |
| `sys/lib` | `gloss/sys`, `gloss/sys/host` | nothing but the names of the language | `runtime/lib` |
| `prelude/lib` | `gloss/prelude` | nothing | `sys/lib` `runtime/lib` |
| `std/lib` | `gloss/std/fmt` | `gloss/prelude` | `prelude/lib` `sys/lib` `runtime/lib` |
| `ui/lib` | `gloss/ui/html` | `gloss/prelude` | `std/lib` `prelude/lib` `sys/lib` `runtime/lib` |
| `compiler` | `cmd/glossc/check` | `gloss/prelude` | `std/lib` `prelude/lib` `sys/lib` `runtime/lib` |

A package that is seen without an import is a [[prelude]]. `internal/core` and `gloss/prelude` declare `Option`, `Result` and what belongs to them, and there is nothing below them that has it. So a file of these two that writes `?*T` or `None` needs the package's other files, where `Option` is declared.

**A package imports from its own layer and from lower ones, never from a higher one.** The compiler has no such rule. It only refuses a circle of imports, and most mistakes of this kind make one. The site's check goes through the imports of every package of the tree.

The names are those that the compiler and the linker use. In a program `import std.fmt` means `gloss/std/fmt`, but in a file of one of the two lowest layers `import std.unsafe` means the package `unsafe` of `runtime/lib`. [[B.1]] has the rule for both.

The lowest layer is the largest, and has an order in itself. The package `runtime` stands in the middle of it: it imports some twenty small ones, and five import it: `internal/reflectlite`, `iter`, `sync`, `syscall` and `reflect`. What is below it has to do without memory from the heap, without tasks and without anything that `runtime` offers, though it may [pull a function by its name](names.md#a-name-for-the-linker). `internal/runtime/maps` does so to get memory for a map.

A program always contains `runtime`, also one without an import: the build command adds it, because [compiled code calls it](calls.md).

## What a path allows

The packages are not all written in the same Gloss. The lowest layers were translated from Go, and some still need what Gloss has taken out of that language. The compiler decides by the [[import path]]. No file says it and no flag.

```pseudo | The kind of a package. The first line that fits counts. Below means the path, or one that begins with it and a slash.
kind(path):
    runtime, below internal/runtime,
    internal/abi, internal/bytealg,
    internal/core, internal/cpu,
    internal/goarch, internal/stringslite
                       -> runtime layer
    gloss/prelude      -> prelude
    below gloss/sys    -> sys
    below gloss        -> std
    below cmd/glossc/backend or
        cmd/glossc/internal
                       -> back end
    main, below cmd    -> program
    the first word is one of the library's
                       -> base
    otherwise          -> program
```

The words of the library are the first names of the paths in Go's: `errors`, `sync`, `internal`, `unicode` and [some fifty more](../ref/path-rules.md#kinds-of-packages). Three of the lines are meant without the path itself: `internal/runtime`, `cmd/glossc/backend` and `cmd/glossc/internal` are no packages. So `runtime/cgo` is of the base, since only `runtime` alone is in the first line.

{{check contract-may}}
| Kind | A pointer may be `nil` | `goto`, embedding, `new`, complex numbers | A capital letter makes a name `pub` |
| --- | --- | --- | --- |
| runtime layer | no | no | yes |
| prelude, sys | yes | yes | no |
| std | yes | no | no |
| back end, base | yes | yes | yes |
| program | no | no | no |

`go`, `chan`, `<-` and `select` pass in two kinds of packages: those whose pointers may be `nil`, and two that are named for it, `runtime`, which makes them work, and `gloss/std/sync`, which makes `spawn` and `Channel` of them. In a program and in the rest of the runtime layer they are errors. That they pass does not mean that they work: a package below `runtime` cannot start a task.

Some answers under different paths. The lines are whole files, but for their `package` line:

{{check contract-refused}}
| Package | File | The compiler says |
| --- | --- | --- |
| `main` | `fn f() { var p: *int; _ = p; }` | `*int has no zero value: give p a value` |
| `errors` | `fn f() { var p: *int; _ = p; }` | accepted |
| `main` | `var p: *int; fn f() int { return *p; }` | `*int has no zero value: give p a value` |
| `runtime` | `var p: *int; fn f() int { return *p; }` | accepted |
| `internal/cpu` | `var p: ?*int = None;` | accepted |
| `internal/core` | `var p: ?*int = None;` | `undefined: None` |
| `gloss/prelude` | `var p: ?*int = None;` | `undefined: None` |
| `runtime` | `fn f() { go f(); }` | accepted |
| `errors` | `fn f() { go f(); }` | accepted |
| `internal/abi` | `fn f() { go f(); }` | `Gloss has no go statement: start a task with sync.spawn(() => f(x))` |
| `runtime` | `fn f(p: *int);` | accepted |
| `main` | `fn f(p: *int);` | `fn f has no body: write it in braces` |

The third line is a gap in the rule. That a pointer has a value is asked of variables in a function, but not of those of a package: `p` starts as `nil` under every path, and `f` ends the program. The runtime has three such variables, `lastmoduledatap` among them, which [the linker sets](names.md#what-the-linker-gives).

The runtime layer has the stricter rules though it is the lowest. A pointer that may be absent is a `?*T` there as in a program, so the code has to ask whether it is there, and the compiler refuses a use that does not. [Rules by path](../ref/path-rules.md) has every form with every kind, and all places of the compiler that ask.

If you write a runtime of your own, you need none of these kinds but one. Give your packages the rules of the runtime layer, and let only the package `runtime` have tasks.

## The packages of the running program

They are in an order in which they can be compiled: each after those that it imports. There are 58 packages on macOS, and 4 more on Linux.

{{table contract-packages}}

The package `runtime` is by far the largest. These are its parts, and where this guide has them:

| Part | Files, for example | Chapters |
| --- | --- | --- |
| the start of the program | `rt0_linux_arm64.s`, `asm_arm64.s`, `os_linux.gl` | [[7.8]], [[7.9]] |
| tasks, threads, processors, and who runs next | `runtime2.gl`, `proc.gl`, `preempt.gl` | [7.2](records.md), [[8.11]] to [[8.15]] |
| memory | `malloc.gl`, `mheap.gl`, `mcache.gl`, `mpagealloc.gl` | [[8.2]], [[8.3]] |
| the collector | `mgc.gl`, `mgcmark.gl`, `mgcsweep.gl`, `mgcpacer.gl`, `mbarrier.gl` | [[8.16]], [[8.18]] to [[8.22]] |
| stacks and the tables of functions | `stack.gl`, `symtab.gl`, `traceback.gl` | [[8.8]], [[8.17]] |
| panics and errors | `panic.gl`, `error.gl`, `signal_unix.gl` | [[8.9]], [[8.10]], [[8.14]] |
| waiting | `chan.gl`, `select.gl`, `sema.gl`, `time.gl`, `netpoll.gl` | [[8.23]] to [[8.27]] |
| strings, lists, interfaces | `string.gl`, `slice.gl`, `iface.gl`, `alg.gl` | [[8.4]], [[8.6]], [[8.7]] |
| the system | `sys_linux_arm64.s`, `sys_darwin.gl`, `mem_linux.gl` | [[S.1]], [[S.2]] |

## Settings of a build

Some of the runtime's choices are made when it is compiled. They are constants, so the compiler leaves out the branch that is not taken, and the runtime has no variable to ask.

- **The machine.** `internal/goarch` and `internal/goos` have a constant for each processor and system, `IsArm64` and `IsLinux`, which are 1 for one of them and 0 for the others, so that they can stand in arithmetic. `goarch.PtrSize` is 8. A file for one machine only has it [in its name or in a `#build` line](../ref/attributes.md#forms-with-a-number-sign).
- **The experiments.** `internal/goexperiment` has a constant for each of 20 settings. They were tried out in Go one after another, and could each be turned off. The compiler and the runtime have to be given the same ones, with the variable `GLOSS_EXPERIMENT`, or by default. In assembly the names are `GOEXPERIMENT_regabiargs` and the like.

{{table contract-experiments}}

A new runtime needs none of these as settings. Take what is on, and leave the rest out.

## What can be left out at first

Of the 58 packages a first runtime for the running program needs what `fmt.println` needs, and that is most of `gloss/std` and `strconv`. The packages for detectors, profiles, traces and tests are empty or unused, and their functions can be ones that do nothing. A runtime that only has to start a program can be much smaller: [[7.10]] is about one.

## How to test your own

Ask the build command for the packages: `gloss list -deps -f '{{.ImportPath}}' main.gl` prints them in the order of the table, with `command-line-arguments` for the program as the last. For the rules by path, give your compiler one file under several paths: [the reference page](../ref/path-rules.md#what-a-package-may-write) has the forms and the answers.
