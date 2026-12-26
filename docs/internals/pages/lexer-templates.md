title: Templates
tab: Lexing templates
need: Required.
search: How the Gloss lexer reads template strings with inserted expressions. It explains why a template is several tokens, and the stack of brace depths that tells which closing brace continues the template.

{{tape `total ${total}` | | Three tokens: the text up to the insertion, the inserted expression, and the text after it, which here is only the closing backquote.}}

A string between backquotes may have expressions inserted in it, between `${` and `}`. The expression is ordinary code, and may be anything: a call, a block with braces of its own, even another template.

So the whole cannot be one token. The parser needs the expression's tokens. And the lexer has to find the `}` that ends the insertion among all the other `}` that the expression may have.

## Four kinds for one string

The template is cut at its insertions. Each piece of text is a token, and each piece takes the marks next to it.

{{check pieces}}
| Kind | Starts with | Ends with |
|---|---|---|
| `String` | `` ` `` | `` ` `` (nothing is inserted) |
| `TemplateHead` | `` ` `` | `${` |
| `TemplateMiddle` | `}` | `${` |
| `TemplateTail` | `}` | `` ` `` |

Between a head and the next middle or tail stand the tokens of one expression, with the usual rules. A template with *n* insertions has one head, *n* − 1 middles and one tail.

```lex tape | Two insertions: a head, a middle and a tail, and code between them.
`${a} and ${b + 1}`
```

## Which brace ends the insertion

Counting does it. `braceDepth` is the number of braces open at this point. An opening brace adds one, a closing brace takes one away, and the `${` of a template adds one too. When a `${` is read, the depth it has just made is pushed on the stack `templates`. A `}` ends the insertion if the depth is the number on top of that stack: every brace opened since has been closed.

The depth alone does not say what a `}` closes. In `fn f() { g(); }` the `}` is met at depth 1 and ends a block. In `` `${a}` `` the `}` is also met at depth 1, and ends an insertion. What differs is that a template is waiting at that depth, and this is what the stack records.

In `` `n ${ {a: 1} } m` `` there are two `}`. The first is met at depth 2, and the top of the stack is 1, so it is an ordinary brace. The second is met at depth 1, equal to the top, so it ends the insertion.

```lex stack=templates point=} point=}·m` | The stack and the depth after each step. To see what a `}` meets, look at the block before it: before the first the depth is 2 and the top is 1; before the second the depth is 1, equal to the top.
`n ${ {a: 1} } m`
```

A stack is needed, and not one number, because an insertion may hold a template with an insertion of its own.

```lex stack=templates | A template inside a template. While the inner one is open, the stack has two entries.
`a ${ `b ${c}` } d`
```

## The two braces

These are the rules for the bytes `{` and `}`, wherever they stand in code.

```pseudo | The rules for braces.
on '{':
    braceDepth <- braceDepth + 1
    push LBrace

on '}':
    if templates is not empty
            and its top = braceDepth:
        remove the top
        braceDepth <- braceDepth - 1
        read template text, for a token
            that starts at this '}'
    else:
        if braceDepth > 0:
            braceDepth <- braceDepth - 1
        push RBrace
```

The depth never goes below 0, so a stray `}` does no lasting harm.

{{code compiler/lib/syntax/syntax.gl Lexer.tokenize :: '}' => { :: self.consume(RBrace) +3}}

## Reading the text

One function reads the text, after the opening backquote and after the `}` of an insertion. It is told which of the two it is, and so which kinds to give.

{{code compiler/lib/syntax/syntax.gl Lexer.readTemplatePart}}

A template has no escapes but one: `\${` stands for the two characters `${`. The function steps over `\$` whether or not a `{` follows, which gives the same result.

There is no way to write a backslash just before an insertion. In `` `\\${x}` `` the first backslash is text, and the second makes the `$` plain, so nothing is inserted.

```lex table | An escaped insertion, and two backslashes before one. Each is a single String.
`cost: \${n}` `\\${n}`
```

If the file ends inside the text, the piece that was being read is an `Error` token to the end of the file. The pieces before it keep their kinds. The error is at the start of the piece and covers it, and its message says which of the two places it is:

{{check messages}}
| What is wrong | Sample | The error covers | Message |
|---|---|---|---|
| a template without its end | `` f(`a); `` | `` `a); `` | `` the string that starts here has no closing ` `` |
| a template without its end, after an insertion | `` `${a}b; `` | `}b;` | `` the string that goes on after this } has no closing ` `` |

An insertion that never ends is no error of the lexer. It reads code to the end of the file, and the parser finds that the expression is not followed by a middle or a tail.

## A trace

```lex trace depth templates | The template with braces in its insertion, step by step.
`n ${ {a: 1} } m`
```

## Edge cases

{{check cases}}
| Input | Tokens | Why |
|---|---|---|
| `` `a` `` | `String` | the same kind as a string between double quotes; the parser and the checker look at the first byte |
| `` `${}` `` | `TemplateHead` `TemplateTail` | the parser reports the missing expression |
| `` `$` `` | `String` | a `$` without `{` is text |
| `` `$${a}` `` | `TemplateHead` `Ident` `TemplateTail` | the first `$` is text |
| `` `\` `` | `String` | the backslash escapes only `$`; the text is one backslash |
| `` `${a `` | `TemplateHead` `Ident` | the insertion never ends; the parser reports it |
| `` `${a}b `` | `TemplateHead` `Ident` `Error` | the text after the insertion never ends |

## Other ways to do it

The lexer could give the template as one token, and the parser could call a new lexer on each insertion. Then the outer lexer would still have to find the end of the template, which needs the same counting, and offsets would have to be moved from the inner lists to the outer one.

Or the parser could tell the lexer when an insertion ends, since it knows when the expression does. This ties the two together, and a list made in one pass is no longer possible. The stack is a few lines and keeps them apart.
