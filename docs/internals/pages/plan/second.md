title: The language of the toolchain
tab: The second subset
search: The second subset of Gloss, found by a program in the source of the toolchain and of all that it is linked with. It lists what that source never uses, what only the runtime layer uses, and in which order the packages first need each construct, so that a small compiler can be widened step by step until it compiles itself.
chapter: L.2
place: 3
need: Required. It is what your compiler must know before the toolchain can compile itself.

```graph right | What the toolchain's programs are made of. The letters are used in the tables. Each layer stands on those to its right.
t -> l
l -> r
t : T / the toolchain
l : L / prelude, std, sys
r : R / the runtime / and below
```

The last milestone is a toolchain that compiles itself. For that your compiler need not know all of Gloss. It must know what the source of the toolchain uses, and that of the packages that are linked with it. This is the **second subset**. If you write your own compiler in another language, or in fewer forms of Gloss, the first letter falls away, but not the other two: every program needs the library and the runtime.

Nobody can say from memory what more than 800,000 lines use. So the subset is counted, by a program, whenever the site is made.

## How it was found

```pseudo | The files of the toolchain, and what is in them. The five programs are glossc, glossasm, glosslink, glosstool and gloss, in the directory compiler/bin.
for each of the three targets:
    for each package that one of the five
            programs is made of:
        files <- files, and those that the
            package has for this target
for each file of files, once:
    parse it
    find its constructs and its names
    count them for its package's layer
```

`gloss list -deps` prints the packages of a program, and leaves out tests and the files of other systems. A package belongs to the toolchain, T, if its path begins with `cmd/`; to the libraries, L, if it begins with `gloss/`; and to R otherwise. [The constructs](constructs.md) has the steps for one file, and the two tables that came out.

That gives {{m plansubset.files}} files: {{m plansubset.files.toolchain}} in T, {{m plansubset.files.libraries}} in L and {{m plansubset.files.runtime}} in R. For `darwin/arm64` they belong to {{m plan.packages.toolchain}} packages, and for the others to a few more. If you build for one target only, you do not meet the files of the others, but there is no construct that only these have.

## What it is

It is nearly everything. Of the 165 constructs the source uses 146. This is the first thing to learn from the count: the second subset is no small language, and there is no short way from the first to it. These are the constructs that no file has. You can leave them for the end, and test them with the programs of the reference:

{{check plansubset-never forms}}
| Part | No file has |
| --- | --- |
| files | `import-names` `import-all` |
| declarations | `constant-parameter` `interface-body` `impl-interface` `overload-set` `extern` |
| statements | `declare-by-list` `echo` |
| expressions | `pipeline` `is` `argument-short` `variant-expected` `object-spread` `clone` `todo` `element` |
| patterns | `pattern-field` `pattern-rest` |

They are not all small. Without `constant-parameter`, `overload-set` and `impl-interface` whole parts of the chapters [[2.4 => 2.4]], on generics, [[2.11 => 2.11]], on calls, and [[2.17 => 2.17]], on methods, can wait, and without `element` a mode of the lexer. None of them can be left out of Gloss, since programs use them. They only have no part in the way to a toolchain that compiles itself.

And these are the names that no file uses:

{{check plansubset-never names}}
| Part | No file has |
| --- | --- |
| types | `float` `ContextError` `Logger` `Set` |
| functions of the compiler | `matches` `unsafe.alignof` |
| functions of the prelude | `chunks` `countFrom` `enumerate` `rangeOf` `setOf` `sliding` `stream` `streamError` `streamOf` `sum` `toSet` `zip` |
| attributes | `@default` `@deprecated` `@open` `@registerparams` |
| # forms | `#embed` `#cgo_import_static` `#cgo_export_dynamic` `#cgo_ldflag` `#cgo_dynamic_linker` |

The functions of the prelude cost nothing: the prelude is compiled from its source, and they are in it. But that they are declared there means that their declarations have to compile.

## What no program may write

The packages of R were translated from Go, and so was the back end, which is most of T. The checker lets them, the prelude and some low packages of the library write [what no program may](../ref/path-rules.md). These are constructs of the table too, with the layers that have them:

{{check plansubset-layers}}
| Construct | Layers | What it is |
| --- | --- | --- |
| `function-without-body` | T L R | its code is in assembly |
| `channel-type` `start-task` `send` `receive` | T L R | Go's tasks, and the queues between them |
| `select` | L R | waits for the first of several queues |
| `field-embedded` | T R | a struct that has the fields of another as its own |
| `goto` | T R | a jump |

More of the difference does not show in a tree at all, because it is not a form but a rule:

- a pointer may be `nil`, has a zero value, and is compared with `nil`;
- a name is found in another spelling, `Sizeof` for `sizeof`, and a capital letter makes it `pub`;
- there are complex numbers and `new`.

A compiler that is to compile the runtime, or the back end as it is written, needs all of it. If you write both yourself, in the language that programs have, the rows with an L are left: the prelude and the library's packages for tasks are written with them. Compile these as they are, or write them again too.

The attributes too are nearly all in R. They are agreements between the runtime and the compiler: `@nosplit` says that a function runs where the stack must not move. A compiler must refuse one that it does not know. Otherwise the program would compile, and fail later. [[Another chapter => 3.17]] has what each means.

## The order of widening

You have a compiler for the first subset, and want one for the second. In which order do the other 115 constructs come? Two answers can be counted.

**By how common they are.** Add to the first subset the construct that the most files have, then the next. After so many steps the compiler can read so many of the {{m plansubset.files}} files to their end:

| Constructs added | Files that have nothing else |
| --: | --: |
| 0 | {{m plansubset.step.0}} |
| 20 | {{m plansubset.step.20}} |
| 40 | {{m plansubset.step.40}} |
| 60 | {{m plansubset.step.60}} |
| 80 | {{m plansubset.step.80}} |
| 100 | {{m plansubset.step.100}} |
| 115 | {{m plansubset.step.115}} |

The gain comes late. With a third of the way done only a fifth of the files can be read, since a file has most of the common constructs at once. This order is good for the parser, which can be tested file by file. It is bad for all else: a file that can be read cannot be compiled before the packages that it imports.

**By the order in which packages are compiled.** A package can be compiled when those that it imports are. `gloss list -deps` prints the packages in such an order. So the first package decides what comes first, and each package can be tested when it compiles, since the ones below it already do. This is the order to work in. The table has every package that needs something that no package before it has needed, for `linux/arm64`. The number is its place in the list.

{{table plan-order}}

What the table shows:

- **The first step is the largest.** The first package, `internal/core`, is one file with `Option` and `Result`, and needs a quarter of all constructs: generic types with methods, function types, and patterns. Before you can compile a second package, generics have to work.
- **After `runtime` little is new.** The libraries add tuples, generators, arrow functions and `?`, and the toolchain's own packages, though they are more than half of all, only a few rare forms.
- **The forms are not the work.** That a construct is read and checked here does not say that its hard cases occur. `runtime` compiles long before it runs, for it needs the tables of pointers and the stack checks to be right.

For each step do three things. Add the constructs to the parser, the checker and the lowering. Compile the package, and with a toolchain at hand compare its unit or its object with the real one. Then compile again everything that compiled before, and compare the results with those of the day before: a new construct must not change the code of files that do not have it.

Without the real compiler, run something of each package as soon as it compiles: a function of `internal/strconv` that turns a number into text, a map of `internal/runtime/maps`. A `main` in the first subset that calls it and prints what it gives is enough.

## Keeping inside it

The toolchain is written so that the release before it can compile it. So its source may only use what that release knows, and a new construct is in the language for a while before the toolchain itself uses it. For your own compiler the rule is the same from the day on which it compiles itself: a file of the compiler that uses a construct which the compiler of yesterday does not know cannot be built any more. Check the constructs of your own source, by the steps of the next page, in the script that builds it.
