title: How Gloss is made
tab: Gloss internals
search: Explains how the Gloss compiler and runtime work, from the bytes of a source file to the running program. It gives every format, table and algorithm in enough detail to build them again. The front page follows one small program through the eight parts.

{{tape total += area(s); | | One line of the program below, as the first stage of the compiler sees it. Further down, each part shows what has become of the line by then.}}

Gloss is a programming language whose compiler, assembler, linker, build command, runtime and standard library are all written in Gloss. This site explains how they work, in the order in which a program passes through them. Its aim is exact: once it is finished, someone who has read all of it can write the whole again.

So it is not a tour. Each section states the problem, the data structures, the algorithms, every table and format in full, and the reasons for the choices. Where a detail could have been otherwise without harm, the text says so.

## The running program

One small program goes through every stage. It has an enum, a function with a match, a loop and a template string, which is enough to meet most of the compiler.

{{program It prints `total 15.14`.}}

## What is written

The section on the lexer, in part 1, is complete, and so are the [glossary](glossary.md) and the reference pages that have a link below. All other chapters are planned, and listed below each part under their numbers in the plan of the site. No page describes a planned one as if it existed.

## How to read it

Read in order the first time. A term is explained where it first appears and used freely after. Most pages start with a problem, and end with a table of edge cases and the reasons for the design.

The drawings and the samples of tokens are not drawn by hand. They are made from the output of the real compiler each time the site is generated, and the site's check fails if a page no longer agrees with the source.

[Before you start](before.md) has what to know first: how to read the code, what *required* and *optional* mean here, and how to plan a rebuild.

{{map}}
