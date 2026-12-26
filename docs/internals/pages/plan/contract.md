title: The reference is the contract
tab: The contract
search: What decides whether a rebuilt Gloss is right. It says which questions the language reference answers and which nobody promises, how the programs in the reference are used as tests, with the exact steps to take them out, and lists for every section of the reference the chapters that carry it out.
chapter: L.2
place: 1
need: Required. It says what "right" means before anything is built.

```text | From the language reference: a program that must not compile, and the texts that the messages must contain.
fn main() {
	val price€ = 3;
	val greeting = “hello”;
}

€ (U+20AC) is not a letter or a digit, and cannot be in a name
“ (U+201C) is no quote of a program: a string is between two "
```

This site explains how the real toolchain works. Yours may work in another way and still be Gloss. So something else has to say which programs are right, and what they do. That is the **language reference**, `docs/reference.md` in the tree. This page does not repeat it. It says what the reference settles, how to use it as a test, and which chapter carries out which of its sections.

Read the reference once from start to end before M1. It is written for people who use the language, and has about 19,000 words. What it says in a sentence, such as that a match has an arm for every value, is a chapter here.

## Who has the last word

A question about Gloss has its answer in one of five places. Asking in the wrong place costs days, most often because something that the real toolchain does is taken for something that it must do.

| You ask | The answer is in |
| --- | --- |
| Is this program right, and what does it do? | the reference. Where the real compiler does otherwise, it is the compiler that is wrong, and will be changed |
| What does a function of the library do? | its source, which you compile and need not write, and the comment above it |
| Which words does this message have? | [the table of messages](../ref/diagnostics.md). Nobody promises them: a release may change them. But the milestone M2 compares them, because equal words show that the same rule was broken |
| How does this value lie in memory? Which register has it? What is in this file? | this site. No program may depend on it, and you may choose otherwise. But the compiler, the linker, the runtime and its assembly must all choose the same, so a part that works with real ones has to do as they do. [[One chapter => 3.17]] has these agreements together |
| What do the sources of the runtime and the back end mean, with their `nil` pointers and `goto`? | [the rules by path](../ref/path-rules.md) and the [grammar's marks](../ref/grammar.md#what-can-be-left-out). The reference is silent about them, since no program may write them |

Some things are left open on purpose. A program that depends on one of them is not right, even if it always worked: the order in which a map is gone through, the addresses of values, the order in which tasks run, the time at which memory is collected, the layout of structs and enums, and the size and the speed of a program. You are free there. The document `docs/compatibility.md` in the tree has the whole promise.

## The programs of the reference are tests

The reference has {{m plancontract.programs}} programs that must print what stands under them, and {{m plancontract.refused}} that must be refused. The tool `refcheck` compiles and runs them all, with the command `gloss` that it finds first.

```run slow | The whole reference against the toolchain of the tree. `$ROOT` is the tree.
cd "$ROOT"
gloss run ./tools/bin/refcheck | sed 's/[0-9][0-9]* of [0-9][0-9]*/all/'
```

```output
refcheck: all blocks as the reference says
```

To use it on your own compiler you need a command of the name `gloss` that knows one form, `gloss build -o FILE .`. It compiles the files of the directory that it is started in, writes the program to `FILE`, and ends with the status 0; or it writes messages, to either output, and ends with another status. A script of a few lines around your compiler and your linker is enough.

Before you have a linker, take the programs out and use them one stage earlier: the parser must take all that must compile, and the checker must refuse those that must not. These are the steps.

```pseudo | The programs of the reference. A line is taken without its line break, and "begins with" is meant from its first byte on.
programs <- an empty list
for each line l of the file:
    if no block is open:
        if l begins with ```, and is
                longer than that:
            open a block; its kind is the
                rest of l, without white
                space at both ends
            body <- no lines
    else if l does not begin with ```:
        add l to body
    else:
        close the block
        if its kind is not output:
            add a program with this kind
                and body to programs
        else if there is a program, and
                the last has no output:
            body is its output, even if
                it has no lines
-- a block that is still open at the end
-- of the file is dropped

the files of a program:
    name <- main.gl; lines <- none
    for each line l of its body:
        if l begins with "// file: ":
            if there are lines:
                write(lines, name)
            name <- the rest of l, without
                white space at both ends
            lines <- none
        else:
            add l to lines
    write(lines, name)

write(lines, name):
    text <- the lines with a line break
        between two, and one at the end
    put text into the file name. If there
        is one of this name, replace it
```

| Kind | What must happen |
| --- | --- |
| `gloss` | the program compiles, runs and ends with the status 0. If it has an output, that is what the program writes, to both outputs together. White space at the start and the end does not count |
| `gloss-error` | the compiler refuses it. If it has an output, each line of it that is not empty stands somewhere in the messages, without the white space around it. An internal error of the compiler is no refusal |
| `gloss-part` | nothing: it shows a form, and is no program |
| any other | nothing |

The name in a `// file: ` line may have directories in it, which are made. The last file is written even if it has no lines, and holds one line break then. These are the odd cases:

{{check plancontract-files}}
| The lines of a body | Files, with their bytes |
| --- | --- |
| none | `main.gl` 1 |
| `x` | `main.gl` 2 |
| `// file: a.gl`, then `x`, then `// file: lib/b.gl` | `a.gl` 2, `lib/b.gl` 1 |
| `x`, then `y`, then `// file: a.gl`, then `z` | `main.gl` 4, `a.gl` 2 |
| `// file: a.gl`, then `x`, then `// file: a.gl`, then `y`, then `z` | `a.gl` 4: the second text replaces the first |
| ` // file: a.gl` | `main.gl` 15: the line begins with a space |

An output block belongs to the last program before it, of whatever kind, and only the first one counts. Four blocks as these steps see them, by a piece of their text:

{{check plancontract-blocks}}
| Kind | With the text | Files | Its output begins |
| --- | --- | --- | --- |
| `gloss-error` | `val price€ = 3;` | 1 | € (U+20AC) is not a letter or a digit, and cannot be in a name |
| `gloss-error` | `pub URL: string` | 2 | write width, not Width |
| `gloss` | `val p = &x;` | 1 | 3 |
| `gloss-part` | `val a, b = tuple;` | 1 | not given |

These programs are a small test. They have an example of most rules, and hardly any of what happens where two rules meet. The large one is `compiler/tests`, with some hundreds of programs, and [[another chapter => T.1]] says how to use it. But they are the first to run, because each stands next to the sentence that it tests.

## Which chapter carries out what

A rule of the language is spread over the compiler. That `x?` ends the function on an error is a form for the parser, a question of types for the checker, and an early return in the code. The table has the sections of the reference in their order, and three places for each. *Read* is where the text becomes a tree. *Checked* is where it is given a type, or is refused. *Carried out* is where it becomes something that runs. The numbers of programs are those that must run and those that must be refused.

A field is empty where the section adds nothing to that stage. The lexer, 1.2, and the chapters on the grammar take part in all of them; they are named where a section is about them. A number without a link is planned.

{{table plan-contract}}

Use the table from left to right to find a chapter for a rule, and from right to left when a program goes wrong. If the tree of the program is right and its types are too, the mistake is in the last column.
