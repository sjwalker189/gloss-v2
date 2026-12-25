title: When < opens an element
tab: Lexing elements
need: Required for programs that use elements. A lexer without them reads every < as an operator.
search: How the Gloss lexer decides whether a less-than sign is a comparison or opens an element, from the token before it and the byte after it. It gives the complete list of tokens that can end an operand, and the cases the rule gets wrong.

```lex tape point=< point=ElementOpenStart | The same byte twice. The first `<` compares; the second opens an element.
if a < b { return <P>less</P>; }
```

Gloss has values that are written like HTML. `<P>less</P>` is an expression: it makes an element with the tag `P` and a text in it. This gives the byte `<` two meanings with nothing in common. As an operator it is one token, and what comes after it is code. As the start of an element it changes how the next bytes are read: `less` is not a name here but text, and `</` is not a smaller-than and a division.

So the lexer cannot leave this choice to the parser. It must know at the `<`, and it has only seen what is before it.

## The idea

A comparison needs an [operand](lexer-loop.md#the-state) on its left. An element is an operand itself, so it stands where one *begins*. After `a` or `f()` an operand has just ended, and only an operator can follow. After `return`, `=` or `(` nothing has ended, and an operand must follow.

**The previous-token rule:** if the last token that is not trivia can end an operand, `<` is an operator. If not, and the byte after `<` is an ASCII letter or `>`, it opens an element.

```pseudo | The whole decision at a `<` in code.
if prev can end an operand:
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

This is the full list. `prev` starts with a kind that is not in it.

{{check operand}}
| Kinds | Example of an operand that ends so |
|---|---|
| `Ident`, `TypeIdent` | `a`, `Max` |
| `Int`, `Float`, `String`, `Char` | `1`, `"a"` |
| `True`, `False`, `Nil` | `true` |
| `RParen`, `RBracket` | `f()`, `xs[0]` |
| `TemplateTail` | a template with an insertion |
| `ElementCloseEnd`, `ElementVoidEnd`, `FragmentClose` | an element |
| `As`, `Is`, `Unsafe`, `Matches`, `Type` | keywords that are also used as names: `errors.as<E>(err)` |
| `RAngle`, `In`, `Val` | never met here: only the parser gives these kinds |

{{code compiler/lib/syntax/syntax.gl endsOperand}}

The last row is without effect, and a rebuild can leave it out.

## Where type arguments come in

`f<int>(x)` calls a function with a type argument. After the name `f` the `<` is an operator to the lexer, of the kind `Lt`, the same as in a comparison. Which of the two it is, the [parser decides](lexer-parser.md#less-than-or-type-arguments). The lexer only keeps elements apart from everything else.

## Where the rule goes wrong

The rule looks at one token, and one token does not always say enough. In three cases it gives an element where the programmer meant a comparison, and a space puts it right.

{{check angle}}
| Input | Read as | What to write |
|---|---|---|
| `x.default <n` | an element `n`: `default` is a keyword that is not in the list | `x.default < n` |
| `{a: 1} <b` | an element: a `}` usually ends a block, after which a statement begins | put a space after `<` |
| `r? <n` | an element: `?` is not in the list | `r? < n` |

A fourth case has no way round it. A function or method with type parameters is declared as `fn name<T>`, with the letter straight after the `<`. If its name is a reserved word that is not in the list, as in `fn range<T any>(...)`, the `<T` opens an element, everything after it is read as a tag, and the parser reports errors far from the cause. Of the reserved words only the five in the list can name such a function.

The [rule for the dot](lexer-numbers.md#a-number-that-starts-with-a-dot) uses the same list, and has the same trouble after a field with such a name.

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
| `</a>` in code | an operator | only the content of an element knows closing tags |

## Other ways to do it

The language could have marked elements with a character of their own. It chose the look of HTML, and pays with this rule.

The parser could decide, if it asked the lexer for each token and told it which mode it is in. JavaScript's `/` is read this way in many compilers, since it may divide or start a regular expression, and so is JSX, the notation that these elements resemble. In Gloss the list of tokens is finished before the parser starts, which every tool relies on. The previous-token rule is the price. With a space after each comparison, as the formatter writes it, one fault is left: a generic function cannot be named with a reserved word outside the list.
