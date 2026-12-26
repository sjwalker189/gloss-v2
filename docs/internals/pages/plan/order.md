title: In what order
tab: The order of building
search: The thirteen milestones of a rebuild of Gloss, each with something that runs or can be compared. It explains how required and optional are marked, what is lost with each optional chapter, which chapters a reader passes over for a machine and a system, and gives the steps that find every chapter a milestone needs.
chapter: L.1
place: 2
need: Required. It is the way through the other chapters.

```graph | An arrow leads from a milestone to one whose chapters build on it. Where a longer way of arrows says the same, the arrow is left out. Up to M11 it is one line. The build command, M12, needs neither linker nor runtime.
m1 -> m2
m2 -> m3
m3 -> m4
m4 -> m5
m5 -> m6
m6 -> m7
m7 -> m8, m12
m8 -> m9
m9 -> m10, m13
m10 -> m11
m12 -> m13
m1 : M1 / tokens and trees
m2 : M2 / types
m3 : M3 / the unit
m4 : M4 / the back end's tree
m5 : M5 / SSA
m6 : M6 / machine code
m7 : M7 / a compiler
m8 : M8 / a linker
m9 : M9 / the smallest runtime
m10 : M10 / the runtime
m11 : M11 / prelude and std
m12 : M12 / a build command
*m13 : M13 / Gloss
```

A compiler, a linker and a runtime are of use only together. Written in one go they give a program that does nothing, and any of a thousand places may be the reason. So the work is cut at places where something can be compared or run. Such a place is a **milestone**. There are thirteen, and each ends with a test that the next one does not need to exist for.

## The milestones

The chapters stand in the order in which you build: none of them builds on a later one. A milestone is a place in that order: *after* the chapters that its row names. *Its own chapters* are those after the milestone before it, and *they build on* the earlier ones that they name as known. The table is for `darwin/arm64`; [your machine](#your-machine) may change a few. A number without a link is a chapter that is planned.

{{table plan-milestones}}

"Real" in the last column means from the released toolchain, and `compiler/tests` is the directory of the tree with programs for each rule of the language. [The list of all chapters](chapters.md) has the test of each chapter too.

M7 is the first to give something of use to anyone else: a compiler whose archives link with the real linker and the real runtime. After M9 a program runs through your code alone, though it cannot free memory. M13 is the end: the toolchain compiled by itself. The figure shows what the chapters build on. To run, a toolchain needs its runtime and its library too, so for the test of M13 you need M10 and M11, your own or the real ones.

## One stage or everything

The table can be used in two ways.

**With the released toolchain** you may take any milestone by itself. Everything before and after your stage is real. Read its own chapters, and of the ones that they build on those whose subject is new to you. Each of these builds on others again; follow them only as far as you have to. To the end it is always more than half of all chapters before the milestone, and someone who wants to write a linker need not know how the checker infers types. Several people can take a stage each.

**From nothing**, on a machine for which there is no toolchain, or because you want to have made it all, you need every required chapter up to the milestone. There is nothing to compare with either, and a stage shows its mistakes only when the ones after it run. Then do not write each stage for the whole language at first. Take [the smallest language that will do](first.md) through all stages to a program that runs, and widen it afterwards in the order of [the second subset](second.md#the-order-of-widening). The [[chapters on bootstrapping => Z.1]] go this way, with all of the code.

The two ways need different first stages. For M1 the parser reads every file of the tree, since that is what it is compared on. For the way from nothing it reads one page of grammar.

## Your machine

Some chapters are about one processor or one system. Nobody needs all of them. To **pass over** a chapter is to leave it out although it is marked required, because it is about a machine that is not yours. Where another chapter says that it builds on one that you pass over, read the one in its place. The rows with your system are for you, and those with your processor, if it is amd64.

{{check plan-passed}}
| You build for | You pass over | In its place, where another chapter builds on it |
| --- | --- | --- |
| amd64 | [[4.16 => 4.16]], lowering to arm64 | [[4.17 => 4.17]], lowering to amd64 |
| amd64 | [[5.5 => 5.5]], operations as instructions of arm64 | [[5.6 => 5.6]], the same for amd64 |
| amd64 | [[5.8 => 5.8]], prologue of arm64 | [[5.9 => 5.9]], prologue of amd64 |
| amd64 | [[5.10 => 5.10]], the forms of arm64 instructions | [[5.13 => 5.13]], the forms of amd64 instructions |
| amd64 | [[5.11 => 5.11]], the bits of arm64 | [[5.15 => 5.15]], VEX and EVEX, which builds on [[5.14 => 5.14]] |
| macOS | [[6.14 => 6.14]], writing ELF | [[6.13 => 6.13]], signature and build IDs |
| macOS | [[S.2 => S.2]], system calls on Linux | [[S.1 => S.1]], system calls on macOS |
| Linux | [[6.12 => 6.12]], writing Mach-O | none |
| Linux | [[S.1 => S.1]], system calls on macOS | [[S.2 => S.2]], system calls on Linux |

The chapters 4.17, 5.6, 5.9, 5.13, 5.14 and 5.15 are marked optional, because one machine is enough for a working Gloss. For a reader of amd64 they are required. Many other chapters have machine code for both processors, and there you read one half: the calling convention, the stubs of the linker, and most of part 7.

On Linux two required chapters shrink. Of 6.13 you need only the build IDs, since nothing is signed there. And [[6.11 => 6.11]], on shared libraries, can wait until a program imports a library written in C.

## Which chapters a milestone needs

The table above was made by these steps. Follow them for another target.

```pseudo | You build for a target, which is a processor and a system. Places are counted in the list of all chapters, before anything is passed over.
needed(c):  -- is the chapter c for you?
    if you pass over c: no
    if c is marked required: yes
    if you build for amd64, and c is one
        of 4.17 5.6 5.9 5.13 5.14 5.15:
        yes
    no

end(m):     -- the last place of m
    e <- the last place of the chapters
         under "After" in m's row
    for each place i after e, in order:
        if a T stands there: e <- i
        else if it is marked required:
            stop
    return e
    -- "marked" is what the list says:
    -- end is the same for each target

own(m):     -- for M1 from place 1 on
    every c with needed(c), in order,
        after end(the milestone before)
        to end(m)

everything(m):
    every c with needed(c), in order,
        from place 1 to end(m)

near(m):
    set <- the chapters of own(m)
    for each c of own(m):
        for each a that c builds on:
            if you pass over a:
                if none is in its place:
                    go on with the next a
                a <- the one in its place
            put a into set
            -- a is replaced once, and not
            -- looked up again
    return set, in the list's order
```

What the steps rest on:

- The chapters T are about testing, and stand after the stage that they test. `end` takes them into the milestone although "After" does not name them: [[T.3 => T.3]], on testing SSA, belongs to M5. The chapters that `end` steps over on its way to one are optional, and `needed` leaves them out again.
- `needed` is not asked for the chapters that `near` adds. It would change nothing: no required chapter builds on an optional one, and the site's check holds the plan to that.
- No chapter builds on a later one, for any target. So the order of the list is one in which the result can be read.

**For a goal of your own**, such as the chapters on the collector, there is no milestone. Take your chapters as the set at the start of `near`, in place of `own(m)`, and do its loop for each of them. That is one step back. For all that they rest on, do the loop for each chapter that was added too, until none is added. For everything before them, take the steps of `everything` with the place of your last chapter as the end.

Three results of the steps, for a comparison. "7.1 to 7.5" are the chapters with these two numbers and all numbers between them:

{{check plan-needs}}
| Milestone | Target | Which | The chapters |
| --- | --- | --- | --- |
| `M1` | `darwin/arm64` | everything | L.1, L.2, T.1, L.3, 1.1 to 1.10 |
| `M6` | `linux/amd64` | near | 3.39, 4.1, 4.17, 4.21, 5.1, 5.2, 5.3, 5.4, 5.6, 5.7, 5.9, 5.13, 5.14, 5.15, 5.16, A.1, A.2, A.3 |
| `M9` | `linux/arm64` | near | 3.17, 4.11, A.3, 6.6, 6.10, 7.1 to 7.5, S.2, 7.6 to 7.10 |

And how many there are for each target: the milestone's own, those with the ones that they build on, and everything from the start.

{{table plan-counts}}

Two things are easy to miss when you take a milestone by itself. [[L.3 => L.3]] describes the plumbing that the back end, the assembler and the linker stand on. It belongs to M1, but no chapter says that it builds on it, so no list `near` of a later milestone has it: read it before M4. And the [reference pages](../reference.md) are in no list: the chapters that use them link to them.

## What "optional" costs

A page says under its title whether a rebuild needs it. **Required** means that without it some correct program does not compile, or does not run as it should. **Optional** means that every correct program still gives the same result, or that only a kind of program that you may not have needs it. Where only a part of a page is optional, the page says so at that part. These are all the optional chapters:

{{check plan-optional}}
| Leave out | What you lose |
| --- | --- |
| [[4.17 => 4.17]], [[5.6 => 5.6]], [[5.9 => 5.9]], [[5.13 => 5.13]], [[5.14 => 5.14]], [[5.15 => 5.15]] | the second processor, amd64. They are the required ones if it is yours |
| [[3.25 => 3.25]] | most of the speed of compiled programs. Gloss code is made of small methods, and each stays a call |
| [[3.24 => 3.24]], [[3.26 => 3.26]], [[3.27 => 3.27]], [[3.30 => 3.30]], [[3.32 => 3.32]], [[4.22 => 4.22]], [[4.23 => 4.23]], [[4.24 => 4.24]], [[4.25 => 4.25]], [[4.26 => 4.26]], [[4.27 => 4.27]] | more speed, each a little. 4.23 is only there for 4.24 |
| [[1.11 => 1.11]], [[8.29 => 8.29]], [[8.30 => 8.30]] | programs that call C, or are called by it |
| [[3.9 => 3.9]] | programs with [elements](../lexer-elements.md), `<P>text</P>` |
| [[6.5 => 6.5]] | small programs: without it all functions of all packages are in each |
| [[6.16 => 6.16]], [[6.17 => 6.17]], [[6.18 => 6.18]], [[6.19 => 6.19]] | the debugger |
| [[8.22 => 8.22]], [[8.28 => 8.28]] | finalizers and weak pointers, and iterators that are pulled |
| [[8.21 => 8.21]], [[8.24 => 8.24]] | speed of the collector, and of programs with many connections |
| [[8.32 => 8.32]] | profiles and traces of running programs |
| [[3.16 => 3.16]], [[6.15 => 6.15]] | help in finding your own mistakes: the printed tree, and the check of the stack that is left. Build the first early |
| [[B.3 => B.3]], [[B.4 => B.4]], [[B.7 => B.7]], [[Z.3 => Z.3]], [[X.1 => X.1]], [[X.2 => X.2]], [[X.3 => X.3]], [[X.4 => X.4]] | comfort: the cache of links, `gloss test`, the formatter, the editor's server, releases that can be made again |
| [[5.12 => 5.12]], [[6.20 => 6.20]] | nothing. They describe parts of the tree that no program uses |

The opposite mistake is easier to make: to take something for a luxury that is none. The collector, stacks that grow, interrupting a task and the exact tables of pointers are required. A program that runs for a second may not miss them, and one that runs for a day does.

## Why this order, and not another

The order follows the program, from source to run. It could go from the other end: first a runtime, with a compiler for a tiny language to try it. The reasons for this one:

- **A stage is tested on real input.** The real front end reads the {{m plansubset.files}} files of the toolchain. Your lexer can be tested on all of them on its first day. A runtime has no such input; it is tested by programs, and those need a compiler.
- **The formats come before their readers.** The linker's reader is written when the object file is known, and the collector's when the tables of pointers are.
- **The hardest part to test comes when most tools exist.** A mistake in the runtime shows long after it was made, in a program that somebody else wrote. By then the disassembler, the reader of symbols and the tables of lines are yours or known.

It costs one thing: until M9 nothing that you have made runs without help. If that matters to you more than the comparison, take the way from nothing even with a toolchain at hand.
