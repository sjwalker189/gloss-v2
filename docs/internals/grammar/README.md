# The grammar, as data

What the reference pages R.3 of [the plan](../outline.md) show, and the
program that holds it to the compiler's parser.

- `gloss.ebnf` is the grammar: the sets of tokens and the rules, each with
  the kind of the node that it makes and examples of what it reads. Its
  head explains the notation.
- `lookahead.txt` has the 21 look-ahead rules in words, with samples.
- The pages are `pages/ref/grammar.md`, `grammar-rules.md` and
  `grammar-lookahead.md`. `gen/grammar.gl` shows the two files on them, each
  rule as it stands here.
- `recovery.ebnf` has the rules again for files with mistakes: what each
  says, skips and reads next. A rule that is not in it is that of
  `gloss.ebnf`. `pages/errors/rules.md` explains its words and shows it.
  `recovery-cases.txt` has texts for which one word of it decides.
- The `.gl` files are the check. `recover.gl` is a parser that follows
  `recovery.ebnf`, and `recovercheck.gl` compares its errors and trees. `grammar.gl` reads `gloss.ebnf`,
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
gloss run ./grammar -sentences 100 -marks elements,base    # and with these forms
gloss run ./grammar -tree FILE        # the tree that the grammar gives a file
gloss run ./grammar -recovery         # only the files with mistakes; with -full, 1.7 million texts
gloss run ./grammar -usage            # which parts of the tree use each form
```

`scripts/check-internals.sh` runs the first. On the machine that it was
written on (Apple M-series, 26 December 2026) the small set takes about a
second and the full one 45 seconds. After a change of the parser, run the full one.

## What is checked

The reader in `reader.gl` has no rule of Gloss in it. It takes the tokens
from the compiler's lexer and does what `gloss.ebnf` says. The look-ahead
rules are different: `lookahead.gl` was written by hand from the words of
`lookahead.txt`, and no program reads the words. The samples under each rule
hold the program to them, and nothing else does. Change both together.

For each text both parsers must refuse it, or both must take it and give the
same tree: the same kinds of nodes and tokens, and the same start and end of
each. `-tree` must print what the compiler's `cst.dump` does, for two files.

| Texts | Small set | `-full` |
| --- | --- | --- |
| the examples of each rule, and what it says is refused (`not.`) | all | all |
| the samples of the look-ahead rules, and the answer of the rule | all | all |
| texts with every token in one place, for each set (`each.`) | all | all |
| programs that show what a mark says, or that a form has none | the compiler's checker | also built |
| the tree's `.gl` files | one in 40 | all |
| sentences made from the grammar | one for each choice, if it comes within 60 tries | 40 for each choice |
| declarations of the tree with one or two tokens changed | 1,500 | 200,000 |

A **choice** is an alternative, or a part that may be left out or repeated.
Each must be in some sentence. The sentences are made without the look-ahead
rules, so many come out with another meaning than was intended, or with none.
Those are compared too. Only a sentence whose tree is the one that was meant
counts for its choice. In the small set some choices are met only in an
example or a file. In the full set these are listed; they are six or seven,
by the random choices.

A file with foreign code is read twice, as it is written and as it is after
the step that takes the foreign code out.

## The marks

A mark says what a reader may leave out, so it is checked like the rest.

- `%refused`, `%base`, `%unused`: a `bad.` program that has the form. The
  checker must refuse it, with the message given. For `%refused` it must also
  refuse it as each of three packages below the standard library, and for the
  other two it must take it as one of them. What fails only in the back end
  is tried only by `-full`, which builds all the programs.
- `%loose`: an `odd.` program that has the form, and is taken.
- No file of the tree has a form that is `%refused`, `%unused` or `%loose`,
  but for those that a line `used.` names. (The compiler's tests and
  the `_err.gl` files do not count.) The small set looks only at its own files.
- With `-full`: each `%base` form is in some file. And each choice without a
  mark that a program can come to is in a file of `tools/`, `ui/` or `docs/`,
  or in an `ok.` program, which the compiler takes.

This is about choices, not about each token of a set. `type` is in the set
`Word`, and that no variable may be called `type` is not said here.

## Wrong grammars

The check was tried on grammars with one change, by a script that is not kept.

| Change | Tried | Not found by the small set |
| --- | --- | --- |
| a question (`<L7>`, `&( )`, `<arm>`) left out | 132 | 1, `<L2 "var">` in `VarDecl`, without which nothing changes |
| a mark left out, or another in its place | 296 | 34, most of them `%base` for `%unused` or the reverse; `-full` finds all |
| a member taken out of a set | 232 | 7, which change nothing |
| a token put into a set | 1,875 | 546 |

Most of the last 546 change nothing: the text is an error with the token and
without it. But not all. Of 50 of them that were tried with `-full`, it found
10. So a token too many in a set may be found only by `-full`, or not at all.

## Wrong rules for mistakes

The same was tried with `recovery.ebnf`: a `say`, a question, a switch, an
`again`, a `to` or an optional part left out, `say` for `skip` and the
reverse, another token. The small set found all 799.

## Where the two differ

Nowhere that is known, in what is compared.

Not compared: where a node without tokens stands, and where one with errors
ends, in a file with mistakes. There the kinds are compared, the tokens, and
each error with its place, in the order of the parser's list. Files that are taken for ones of older Gloss,
which end their statements with line breaks, are left out, and counted.
