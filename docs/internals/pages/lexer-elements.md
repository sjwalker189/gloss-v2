title: When < opens an element
tab: Lexing elements
need: Required for programs that use elements. A lexer without them reads every < as an operator.
search: How the Gloss lexer decides whether a less-than sign is a comparison or opens an element, from the tokens before it and the byte after it. It gives the complete list of tokens that can end an operand, says when a reserved word counts as a name, and shows the cases the rule gets wrong.

```lex tape point=< point=ElementOpenStart | The same byte twice. The first `<` compares; the second opens an element.
if a < b { return <P>less</P>; }
```

Gloss has values that are written like HTML. `<P>less</P>` is an expression: it makes an element with the tag `P` and a text in it. This gives the byte `<` two meanings with nothing in common. As an operator it is one token, and what comes after it is code. As the start of an element it changes how the next bytes are read: `less` is not a name here but text, and `</` is not a smaller-than and a division.

So the lexer cannot leave this choice to the parser. It must know at the `<`, and it has only seen what is before it.

## The idea

A comparison needs an [operand](lexer-loop.md#the-state) on its left. An element is an operand itself, so it stands where one *begins*. After `a` or `f()` an operand has just ended, and only an operator can follow. After `return`, `=` or `(` nothing has ended, and an operand must follow.

**The previous-token rule:** if the last token that is not trivia ends an operand, `<` is an operator. If not, and the byte after `<` is an ASCII letter or `>`, it opens an element.

```pseudo | The whole decision at a `<` in code.
if prev ends an operand:
    read an operator
else if the next byte is a letter:
    read an opening tag
else if the next byte is '>':
    read the opening of a fragment
else:
    read an operator
```

{{code compiler/lib/syntax/syntax.gl Lexer.tokenize :: '<' => { :: self.consume(Lt) +3}}

The byte after is a second guard. `< b` with a space is always a comparison, whatever stands before it. An element's name follows its `<` directly.

## What can end an operand

Two rules say it. The first is a list of kinds. `prev` starts with a kind that is not in it.

{{check operand}}
| Kinds | Example of an operand that ends so |
|---|---|
| `Ident`, `TypeIdent` | `a`, `Max` |
| `Int`, `Float`, `String`, `Char` | `1`, `"a"` |
| `True`, `False`, `Nil` | `true` |
| `RParen`, `RBracket` | `f()`, `xs[0]` |
| `TemplateTail` | a template with an insertion |
| `ElementCloseEnd`, `ElementVoidEnd`, `FragmentClose` | an element |
| `Question` | `r?`, which returns an error early. A `?` before a type, `?T`, never has a `<` after it |
| `As`, `Is`, `Unsafe`, `Matches`, `Type` | keywords that no element follows; a function of the package may have the name: `matches<int>(a, b)` |
| `Default`, `Case`, `Continue`, `Enum`, `Extern`, `Foreign`, `Import`, `Package`, `Const`, `Var` | the same |
| `RAngle`, `In`, `Val` | never met here: only the parser gives these kinds |

{{code compiler/lib/syntax/syntax.gl endsOperand}}

The last row is without effect, and a rebuild can leave it out.

The second rule is about words that are names where they stand. After a dot, and after `fn`, every reserved word is a name: `x.return` is a field, and `fn match<T>()` declares a function. The lexer knows this from the token before the word, which it keeps in `before`. So `prev` ends an operand as well if `before` is `Period`, `QDot` or `Fn`, and `prev` is a name or any [reserved word](lexer-names.md#the-reserved-words), `true`, `false` and `nil` among them.

{{code compiler/lib/syntax/syntax.gl Lexer.afterOperand}}

`isWord` is true for the kinds `Ident` and `TypeIdent` and for those of all reserved words.

```lex tape point=< point=ElementOpenStart | The word `return` three times: a field, a function's name and a statement.
x.return <n; fn return<T>() {} return <P/>;
```

## Where type arguments come in

`f<int>(x)` calls a function with a type argument. After the name `f` the `<` is an operator to the lexer, of the kind `Lt`, the same as in a comparison. Which of the two it is, the [parser decides](lexer-parser.md#less-than-or-type-arguments). The lexer only keeps elements apart from everything else.

## Where the rule goes wrong

The rule looks at two tokens, and they do not always say enough. In these cases it gives an element where the programmer meant something else.

{{check angle}}
| Input | Read as | What to write |
|---|---|---|
| `{a: 1} <b` | an element: a `}` usually ends a block, after which a statement begins | put a space after `<` |
| `yield<int>(1)` | an element, if `yield` is a function of the package: a `yield` is usually followed by a value | `yield(1)`, or another name for the function |

The second case comes up for a function with type parameters that is named with a word after which an expression may follow, such as `return`, `yield`, `match`, `break`, `defer` or `echo`. It can be declared, and called after a dot. In its own package it can be called without type arguments where a value is expected; at the start of a statement, `return(1)` is a `return`. For a call with them the parser and the checker report the element with a message that says so: "< after the reserved word yield starts an element". The text is made by `wordArgsError`, in the lexer's file.

The [rule for the dot](lexer-numbers.md#dots-and-numbers) asks the same question of the tokens before.

In the other direction the rule fails only after a word that is a keyword to the parser and a name to the lexer. In `for x in <A/>` the token before the `<` is the `Ident` `in`, so the `<` is an operator. An element is no sequence to loop over, so no correct program has this. After a real operand no element can stand.

## A trace

The mode is one of code, tag and content. The next page is about them.

```lex trace mode | A comparison, then an element.
ok = a <b || is(<Br/>)
```

## Edge cases

{{check angle}}
| Input | `<` is | Why |
|---|---|---|
| `a <b` | an operator | `a` can end an operand |
| `(<b/>)` | an element | nothing has ended after `(` |
| `<b` at the start of a file | an element | no token before |
| `return < b` | an operator | no letter follows |
| `x = <1` | an operator | a tag's name starts with a letter |
| `for x in <A/>` | an operator | `in` is an `Ident` here |
| `= <_a/>` | an operator | `_` is no letter for this rule, and neither is `é` |
| `a /* c */ <b` | an operator | comments do not count as the token before |
| `x.default <n` | an operator | `default` is a name after a dot |
| `x?.if <n` | an operator | and after `?.` |
| `fn range<T any>() {}` | an operator | and after `fn` |
| `r? <n` | an operator | `r?` is an operand |
| `x ?? <b/>` | an element | `??` needs an operand after it |
| `</a>` in code | an operator | only the content of an element knows closing tags |

## Other ways to do it

The language could have marked elements with a character of their own. It chose the look of HTML, and pays with this rule.

The parser could decide, if it asked the lexer for each token and told it which mode it is in. JavaScript's `/` is read this way in many compilers, since it may divide or start a regular expression, and so is JSX, the notation that these elements resemble. In Gloss the list of tokens is finished before the parser starts, which every tool relies on. The previous-token rule is the price. With a space after each comparison, as the formatter writes it, one fault is left: the call with type arguments of a function named `yield`, or with a word like it.
