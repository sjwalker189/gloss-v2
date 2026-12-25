title: Cost and tests
tab: Cost and tests
need: Optional. The tests are worth writing first.
search: What the Gloss lexer costs in time and memory, with measured figures and how they were taken. It also says how the lexer is tested, and which checks a new implementation should start with.

{{tape var total = 0.0; | | A line of the running program. In the toolchain's own source a token has {{m lexer.bytesPerToken}} bytes on average, spaces counted as tokens too.}}

A compiler reads every file of a package each time it compiles it, so the lexer's time is part of every build. It is a small part. This page says how small, what keeps it so, and how to know that the lexer is right.

## One pass

Each byte is looked at a small, fixed number of times: once to choose the rule, once or twice while its token is read, and sometimes once more as the byte after another. A name is compared with the keywords when it is complete, and nothing else is read again. So the time grows in step with the size of the file, for any input.

The [pass for `opaque`](lexer-after.md#the-word-opaque) goes over the tokens once more, and so does the count of line ends, which today's parser makes twice. They look at kinds, and at the text of a few.

## The list is made at about the right size

The one large piece of memory is the list of tokens. If it started small, it would be grown several times, and each time all tokens so far would be copied. The number of tokens is not known before the end, but it can be estimated from the size of the file.

{{code compiler/lib/syntax/syntax.gl newLexer}}

One token for three bytes, and sixteen more so that a tiny file has room. With {{m token.size}} bytes to a token, the list takes about four bytes for each byte of source. If the guess is too low the list grows, and nothing else goes wrong.

| Measured on the toolchain's own source | |
|---|---|
| files | {{m lexer.files}} |
| size | {{m lexer.megabytes}} million bytes |
| tokens | {{m lexer.tokens}} |
| of these, trivia | {{m lexer.trivia}} % |
| bytes to a token | {{m lexer.bytesPerToken}} |
| part of the room that is used | {{m lexer.roomUsed}} % |
| files whose list had to grow | {{m lexer.grown}} |

In {{m lexer.grownShare}} files of 100 the guess was too low, and the list was grown. A larger guess would avoid that and leave more room unused in the other files.

The two stacks are empty in most files, and take memory only when an element or a template with an insertion is met.

## Time

On an {{m machine}}, on {{m date}}, the lexer read {{m lexer.speed}} million bytes in a second, which is {{m lexer.nanosPerToken}} nanoseconds for each token. All of the toolchain's source took {{m lexer.milliseconds}} milliseconds.

How it was measured: all `.gl` files under `compiler/lib` were read into memory first. Then each was given to `tokenize`, one after another, in one task, fifteen times over, and the fastest of the fifteen rounds was taken. The time includes making the lists and collecting the old ones. The command is `gloss run ./gen -measure` in `docs/internals`. Another machine gives other numbers.

A compile may call the lexer more than once for a file. It always runs for the parser. It runs once before that if the words `foreign` or `export` occur in the file, for the [rewrite](lexer-parser.md#what-comes-between), and once after it if a `#`, `//go:` or `//gloss:` occurs, to check [those lines](lexer-comments.md#lines-that-start-with-a-hash). A plain search of the text says whether they do, so other files pay only for the search.

## What could be faster

The usual next steps are a table that gives each byte its class, reading eight bytes at a time through spaces and comments, and looking keywords up by a hash. None is used, because later stages take far longer than this one.

## How the real one is tested

The package `compiler/lib/syntax` has no tests of its own. It is held by tests of what uses it.

{{check tests}}
| Test | What it holds |
|---|---|
| `TestParsesProjectSources` in `compiler/lib/cst` | the tree's text, put together from the tokens, is the source |
| `TestRecovery` in `compiler/lib/cst` | broken input gives a tree with every token in it, and errors |
| `testZZCoverage` in `compiler/lib/cst` | the source of the library, of the language's tests and examples, and of a part of the front end parses without errors |
| `testTree` in `compiler/lib/format` | formatting any file of the tree keeps its tokens |
| `fuzzLSP` in `compiler/lib/lsp` | random edits of programs crash neither the formatter nor the checker, and keep the tokens |
| `testEditorGrammars` in `compiler/lib/check` | the editors' grammars know every keyword and operator |

## How this site is tested against it

The site's generator holds a second lexer. It is written from these pages. Its table of first bytes, its classes of bytes, its operators, its keywords, its list of kinds that end an operand and its two machines for numbers are read out of the tables and figures you have seen; the rules for strings, templates, elements and comments are code. The check runs both lexers and compares their tokens, one by one, on

- every pair of bytes,
- every string of three characters that may stand in an operator,
- every byte after every state of the two machines for numbers, alone and with a digit after it,
- every string of five characters out of `01af_xobe.p+i`,
- every string of four characters that matter in an element,
- every source file of the tree,
- {{m check.random}} inputs put together at random from pieces that tend to cause trouble.

Where the two differ, the check fails. So does an operator or keyword that is added to the compiler and not to its page. The tables of samples, of errors and of edge cases are run through the compiler as well.

## Tests to write first

For a new lexer, in this order:

1. **The cover test.** For any input, the tokens follow each other without gap or overlap from 0 to the length of the file, and the last is `EOF`. It needs no expected results, so it can run on any file and on random bytes.
2. **The edge cases** in the tables of these pages, each a line of input and a list of kinds.
3. **A real file**, such as the running program, with its tokens compared once by eye and then kept.
4. **Random input**, for crashes and for loops that do not end.
5. If a second lexer is at hand, compare the two. It finds what no one thought of.
