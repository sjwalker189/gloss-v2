title: Errors that do not stop the parser
tab: Syntax errors
chapter: 1.9
place: 1
need: Required. A parser that stops at the first mistake is enough to compile a program that is right.
search: How the Gloss parser reports a syntax error and goes on. It lists what holds for the tree and the list of errors of any file, defines the ways to report a mistake, each with the exact place, says why a place gets one error, and how the lexer's messages come among the parser's.

```errors edit tree=AssignStmt | A `)` is taken out of the running program. The parser says so once, at the token that stands in its place, and the tree has the call all the same.
- total += area(s);
+ total += area(s;
```

The first stage that asks what a program means reads a tree, and a file with a mistake in it has one too. Whoever writes a program is told of every mistake at once, and not of one at each try. An editor wants more. It asks for the tree at every key, when most lines are half written, and what stands below the line is to keep its colours, its names and its types.

So the parser never fails. For any text at all it gives a tree and a list of errors. This chapter has what it does when a token is missing or in the way. This page says how an error is reported. [The next](going-on.md) has the ways to go on. [The last](rules.md) goes through the grammar, and gives for each rule what is said, where, and what is read after it.

## What comes in, and what goes out

In come the tokens of [the lexer](../lexer.md), and [its messages](../lexer-errors.md#the-list-of-messages), which are few and mostly none. The parser reads them by the rules of the grammar, in the manner of [[1.5]] to [[1.8]]: a function for each rule, which looks at the token that is next and decides. Out come the [[lossless tree => 1.4]] and the errors. An error is a place and a text:

{{code compiler/lib/cst/tree.gl SyntaxError}}

To write such a parser you need four things beside the three pages of this chapter:

- [the notation of the grammar](../ref/grammar.md), and how an alternative is chosen;
- [its rules](../ref/grammar-rules.md), for all that the last page does not have;
- [the look-ahead rules](../ref/grammar-lookahead.md), all but the few that they say can be left out;
- [the kinds of tokens](../ref/tokens.md) with their spellings.

These hold for every file, right or wrong, and make the first tests of a rebuild:

1. The parser comes to an end.
2. The root is a `SourceFile`, and it holds every token of the file once, in the order of the file. White space, comments and `Error` tokens are among them, and a [token that was cut in two](../lexer-parser.md#splitting-a-closing-angle) counts as two. So the texts of the tokens, put end to end, are the file.
3. A node may lack a part. `FnDecl` may have no name, and `BinaryExpr` no right side. Whoever reads the tree has to ask for each part [[whether it is there => 1.10]].
4. What the parser had to get out of the way is in nodes of the kind `Error`. Most hold one token. A few hold more: all that stands before the next declaration, or a whole form that Gloss does not have. [The rules](rules.md) name each.
5. If the list of errors is empty, the file is of the grammar, and its tree is the one that [the grammar gives](../ref/grammar.md).

The tree is not marked where something is missing. In the figure above the `ArgList` has no `)`, and only the list of errors says why.

## The token here

"Here" is the next token that has not been read and is neither white space nor a comment. At the end of the file it is `EOF`, and it stays that however often the parser asks for the one after. Three acts are enough for all that follows.

**Say.** The parser notes an error at the place where the token here begins. It reads nothing.

**Skip.** The parser says something, then puts the token here into a new `Error` node, and so gets past it.

**Say after.** The parser notes an error at the end of the token that was read last. It reads nothing.

```pseudo | The three. `errors` is the list, empty at the start. `last` is the token read last.
say(message):
    if atBad(): return
    at <- where the token here starts
    if errors is not empty and
            the last one in it is at `at`:
        return
    append (at, message) to errors

skip(message):
    say(message)
    read the token here,
        alone in a new node Error

sayAfter(message):
    if atBad(): return
    if no token has been read:
        say(message)
    else:
        append (where `last` ends,
            message) to errors

atBad():
    the token here is an Error, and a
    message of the lexer is at one of
    its bytes
```

Most errors come from one more function. It wants a token: if the token here is of that kind it is read, and if not the parser says `expected` and what was wanted. Then the caller goes on *as if the token had been there*.

```pseudo | For a token that must stand here.
want(kind, name):
    if the token here is of the kind:
        read it
    else:
        say("expected " + name)
```

That is the whole answer to a missing token, and the most frequent mistake is a missing token. In the figure, `ArgList` has read the `(` and `s`. No comma follows, so the list is at its end, and it wants a `)`. The token here is the `;`. The parser says so, takes the list as closed, and comes back to the statement, which finds the `;` that it needs. One mistake has given one error.

The name is what the reader of the message sees. For a sign or a keyword it is its spelling between backquotes, as in `` expected `)` ``. For a kind of token it is in words: `expected function name`. [The rules](rules.md) have all of them.

## One error at a place

Often the first error makes others. In `a + ;` the `+` finds no operand. Then the list of statements may ask for a `;`, the function for a `}`. If the parser has taken nothing since, all of this is said of one token, and only the first is of use: it was said by the innermost rule, which knew most exactly what it wanted.

That is why `say` looks at the last error, and is silent if it is at the same place. It is one comparison, with the last error and not with all. That is nearly always enough, because the token here only moves on.

It is not always enough. `sayAfter` puts an error at an earlier place without this test. If the parser then says something of the token here once more, the last error in the list is another one, and the place gets a second message. And two calls of `sayAfter` for one token give two errors at one place, as in the last row of this table.

{{check errors-first}}
| File | All that the parser says, in the order of its list |
|---|---|
| `fn f() { a(b; }` | `1:13 expected )` |
| `fn f() { a + ; }` | `1:14 expected an expression` |
| `fn f() { a(b c); }` | `1:14 expected )` / `1:13 expected ; after the statement` / `1:15 expected ; after the statement` |
| `import ) a;` | `1:8 expected import path` / `1:7 expected ; after the declaration` / `1:8 expected a declaration` |
| `fn f() { x = 5 $ 6; }` | `1:15 expected ; after the statement` / `1:16 expected an expression` / `1:17 expected ; after the statement` |
| `fn main() { a(1` | `1:16 expected )` |
| the bytes `fn f() { if a { b;\nfn g() {}\n` | `2:1 fn g declared inside the body of f (line 1): is a } missing above?` / `1:19 expected ; after the statement` / `1:19 expected ; after the declaration` |

(The backquotes of the messages are left out in this table.) In the third row the `)` that closes the call is reported at `c`, and the missing `;` behind `b`. In the row before the last the file ends in a call, a statement and a function. All three miss something at one place, and one error is said.

## Behind the last token, or at the next one

A missing `;` is reported with `sayAfter`, and so is the missing `,` between the members of a type. The reason is the reader. The token after a missing `;` is on the next line, which has nothing wrong with it.

```errors edit | The missing `;` is at the end of the line that lacks it.
- var total = 0.0;
+ var total = 0.0
```

Everything else is said at the token here, since that token is what cannot be understood. A missing `}` at the end of the file is said at the end of the file.

## What the lexer has said

An `Error` token has a message of the lexer, or it has none. A string without its closing quote has one, a `$` has none. [The page on the lexer's errors](../lexer-errors.md#every-error-token) has the list. If it has one, everything that the parser could say of the token is worse. So `say` and `sayAfter` begin with `atBad`. The parser goes on in the same way, only silently.

The rule is about bytes: a message counts if its place is in the token, from its first byte up to but not including its end. An `Error` token without bytes never has one.

A number like `0b12` is another matter. It is wrong, but it is an `Int`. The parser reads it, and does not ask whether there is a message.

When the whole file is read, the two lists become one:

```pseudo | The end. Sorting keeps the order of errors that have the same place.
if the lexer has given any message:
    append all of them to errors
    sort errors by their places
```

The sort has to be stable. Then an error of the parser comes before one of the lexer at the same place, as in `f(1 0b12)`.

If the lexer gave no message, the list is not sorted. It is in the order in which the parser spoke, and there a place can be before the one that was named earlier, as the table above shows. `glossc parse` prints the list as it is. The compiler proper puts the errors of the checker behind those of the parser, and sorts all by file, line and column, once more with a stable sort. So who compiles a program sees them in the order of the text.

## What happens then

The front end does not stop when the parser has found something. The checker reads the tree, with its gaps, and adds what it has to say of names and types. It is made to be silent where the parser has spoken. An expression that is not there has no type, and nothing is said of a value without a type. Only at the end does the compiler count: if there is an error, it writes no output.

So the tree of a broken file is not only for editors. Every stage up to the checker works on it, and a rebuild has to test them with such trees, or they will crash on the first of them.

## Why not stop, and why not guess

The simplest way is to stop at the first error. A first version of a compiler can do that, and lose only comfort. All programs that are right still compile.

Another way is to repair: to look for the token that would make sense of what follows, and to go on as if it stood there. Some parsers try each token that may be added or taken away, and keep what lets them read the farthest. Gloss does nothing of the kind. What it does at an error depends on the token here, and in a few places on one or two after it. That is easy to describe, takes no time, and gives the same errors when a line far below is changed. The price is that some mistakes give several errors, as [the next page](going-on.md#how-many-errors-a-mistake-gives) counts.
