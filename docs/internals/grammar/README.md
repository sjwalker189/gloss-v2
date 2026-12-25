# The grammar, as data

What the reference page R.3 of [the plan](../outline.md) shows, and the
program that holds it to the compiler's parser.

- `gloss.ebnf` is the grammar: the sets of tokens and the rules, each with
  the kind of the node that it makes and examples of what it reads. Its
  head explains the notation.
- `lookahead.txt` has the 21 look-ahead rules in words, with samples.
- `draft.md` is the text for the page, in the format of `pages/`. The
  generator does not read it yet.
- The `.gl` files are the check. `grammar.gl` reads `gloss.ebnf`,
  `lookahead.gl` is the look-ahead rules as a program, `reader.gl` is a
  parser that follows the two, `maker.gl` makes sentences, `compare.gl` and
  `check.gl` compare with the compiler's parser.

With the Gloss toolchain on your `PATH`:

```sh
cd docs/internals
gloss run ./grammar                   # a small set, the same each time
gloss run ./grammar -full             # everything
gloss run ./grammar -full -seed 7     # everything, with other random choices
gloss run ./grammar -sentences 100    # sentences to test a parser with
gloss run ./grammar -tree FILE        # the tree that the grammar gives a file
gloss run ./grammar -usage            # which parts of the tree use each form
```

`scripts/check-internals.sh` runs the first. On the machine that it was
written on (Apple M-series, 26 December 2026) the small set takes 0.6
seconds and the full one 37. After a change of the parser, run the full one.

## What is checked

The reader in `reader.gl` has no rule of Gloss in it. It takes the tokens
from the compiler's lexer and does what the two files say. For each text
both parsers must refuse it, or both must take it and give the same tree: the
same kinds of nodes and tokens, and the same start and end of each.

| Texts | Small set | `-full` |
| --- | --- | --- |
| the examples of each rule, and what it says is refused (`not.`) | all | all |
| the samples of the look-ahead rules, and the answer of the rule | all | all |
| programs with a form that is marked (`bad.`, `odd.`) | read by both parsers | also compiled: the message must be the one given |
| the tree's `.gl` files | one in 40 | all |
| sentences made from the grammar | one for each choice, if it comes within 60 tries | 40 for each choice |
| declarations of the tree with one or two tokens changed | 1,500 | 200,000 |

A **choice** is an alternative, or a part that may be left out or repeated.
Each must be in some sentence. The sentences are made without the look-ahead
rules, so many come out with another meaning than was intended, or with none.
Those are compared too. Only a sentence whose tree is the one that was meant
counts for its choice. In the small set some choices are met only in an
example or a file. In the full set these are listed; they are six.

The small set was tried on wrong grammars: with each of the 149 questions of
`gloss.ebnf` in turn (`<L7>`, `&( )`, `<arm>`) answered as the rule wants, the
check failed for 147. The other two are `<!L4>` in `Field`, which the full set
finds, and `<L2 "var">` in `VarDecl`, without which nothing changes.

A file with foreign code is read twice, as it is written and as it is after
the step that takes the foreign code out.

## Where the two differ

Three differences are known, and `misread` in `compare.gl` lets them pass.
The compiler's parser is wrong in all three:

- `struct S { @a pub: int }`, a field that is named by a modifier: the
  attribute gets no node, and even `@: int` is read as a field.
- `@() import std.fmt;` is read as a group of imports, as `import ( )` is.
- A file that ends directly after the `${` of a template gets no error.

Not compared: the messages of the parser, where it reports them, and the
tree of a file with errors. Files that are taken for ones of older Gloss,
which end their statements with line breaks, are left out, and counted.
