title: Every diagnostic
tab: Every diagnostic
chapter: R.5
place: 1
need: Reference. The messages are read from the compiler's source each time the site is made, and the samples are run; what a message holds the program to is written by hand.
search: Every message of the parser and the checker of Gloss, with the errors for older forms of the language. For each it gives the text with its holes, the rule, a sample that the compiler was run on, the place and the full text of the message there, and the function that reports it.

A **diagnostic** is what the compiler says of a program: a place, a text, and whether it is an error or a warning. This page has all that the parser and the checker can say. The messages of the [[lexer]] about a single [[token]] are on [the page on its errors](../lexer-errors.md), and are given first where both have something to say of a place.

{{code compiler/lib/check/check.gl Diagnostic}}

The compiler prints each on a line, `FILE:LINE:COLUMN: TEXT`, with `warning: ` before the text of a warning. If there is an error, it writes no output and ends with the status 2. A package with warnings is compiled.

- Lines and columns begin at 1. A column counts bytes, so a tab is one, and a letter outside ASCII is several.
- The list is in the order of the files' names, and then of the places.
- A text is always one line. If a hole takes over a line break of the program, each run of white space in the text becomes one space.
- There is no limit on the number.
- `ownOnly` is set for what only the author of the package can act on. The compiler leaves these out for a package of a project that the one being built depends on.

## Which errors are left out

One mistake should give one message. The parser has two rules for this. An error is dropped if the last one was at the same place, and if the lexer has said why the token there is none.

{{code compiler/lib/cst/parser.gl Parser.error}}

`currentStart` is the offset of the next token that is no [[trivia]], and `atLexError` looks that token up in the lexer's list. `expect(KIND, WHAT)` is the usual caller: it takes a token of the kind, or reports `expected WHAT`. `errorBump` reports, and puts the token that is in the way into an error node of the tree, so that the parser goes on. A missing `;` belongs to the line that it should end, so `errorAfter` reports it behind the last token that was read. It asks only the second of the two questions. An error that it reports is the last one from then on, so two errors can stand at one place if it reported another between them.

The checker gives a type that it could not work out the type `Invalid`, and says nothing of a value of that type. It looks for cycles between the initial values of variables only when it has found nothing else.

## How to read the table

[Another page](check-steps.md) says which step of the checker a message is of.

What stands between ‹ and › in a message is a **hole**, which is filled in when the message is made. It shows what the source fills in: ‹x.typ› is the type of `x`, and ‹name› a name of the program. There are three more kinds of hole.

- ‹"not enough" | "too many"› is one of these texts, and *nothing* among them means that the hole may be empty.
- ‹readonlyReason()› is one of the texts of a function that several messages share. The [second table](#parts-that-messages-share) has them.
- A hole that is a parameter of the function, such as ‹context›, gets its text from the callers. The [third table](#words-that-the-callers-give) has these.

A message stands once, however many functions report it. *Where, and in full* is what the compiler says of the sample: the line and the column in the sample, the token there, and the text of the message if it has holes. A sample may give other errors besides, such as a variable that is not used. The rows are found by their first words.

A sample that begins with a declaration is a whole file, and so is one with *file* before it. Any other is the body of `fn main() { ... }`, and its columns are counted from its own start. A ⏎ in a sample is a line break. *As* before a sample gives the import path of the package it is checked as: `sort` is one of the packages of the runtime's side, which are translated from Go and may still use forms that all others may not. Without it the path is `sample`, and a type `S` of the sample is `sample.S` in a message.

*None* says that no source file can show the message, and why. The check of the site holds only the weaker statement that no sample of the page gives such a message. When the page was written, some million samples with a few of their tokens changed at random were tried too, once, and gave none of these.

## What the samples import

The samples are files of a project `samples` with two packages. `samples.parts` has declarations that another package may not use in every way.

{{code docs/internals/running/diagnostics/lib/parts/parts.gl Account}}

It has besides an `opaque` struct `Ticket`, a struct `Options` and an enum `Colour` that are `@open`, an interface `Shown`, a function `twice` that is deprecated, a struct `Inner` without `pub`, and methods for `int` and `List<int>`. `samples.more` has a function `double` and a method `total` that `samples.parts` has too.

## All messages

{{table diagnostics}}

## Parts that messages share

Each function here gives a text that several messages put in a hole. The sample gives a message with this text in it.

{{table diagnostic-parts}}

## Words that the callers give

A hole of these names is filled with what the caller of the function passes. Where another function makes the text, its name stands here, and its texts are in the table above. What is only a name, a type or an expression of the program is not listed.

{{table diagnostic-words}}

## What is held to the source

The messages are read by the compiler's own parser from every call of the functions that report one, in `cst/parser.gl`, `syntax/foreign.gl` and the files of `check/`. A call whose text cannot be worked out fails the check, so a new message is on this page or the page is not made. Every sample is parsed and checked, and has to give its message. If the text fits several rows, it counts for the one that has more of it outside of the holes. What a message holds the program to is a person's sentence, and is held to nothing.

A panic of the front end is a mistake in the compiler and not in the program. The compiler catches it, prints `FILE:LINE:COLUMN: internal compiler error: TEXT (please report)` with the place of the statement that it was working on, and ends with the status 3. The texts are those of the panics, and are not on this page.

The back end has messages too, for what the checker should have refused and for limits of its own, such as a function that is too large. They are not here.
