title: Inside an element
tab: Element modes
need: Required for programs that use elements.
search: The three modes of the Gloss lexer, which are code, tag and content, and the stack of open elements that says which mode applies. It covers tag names, attributes, text, closing tags, fragments and expressions between braces.

```lex tape | An element with an attribute and an inserted expression. Text between tags is one token, spaces and all.
<Li class="on">{s} left</Li>
```

Once an element is open, the bytes follow other rules. In the opening tag there are names and attributes. Between the tags there is text, where a quote or a `//` means nothing. And at any point a `{` leads back to ordinary code, which may hold another element.

## Three modes

- **Code**: everything on the pages before this one.
- **Tag**: from `<name` to the `>` that ends the opening tag. Attributes stand here.
- **Content**: from there to the closing tag. Text and child elements stand here.

The lexer has no variable that says which mode it is in. It works the mode out at every turn from a stack of the open elements.

{{code compiler/lib/syntax/syntax.gl Element}}

Each entry has the depth of braces at the element's `<`, and whether its opening tag is still being read. The mode follows from the top entry:

```pseudo | The mode at the start of each turn of the loop.
if the stack is empty, or braceDepth is not the top's depth:  code
else if the top is in its opening tag:                        tag
else:                                                         content
```

The depth is what makes `{` work without any special case. A `{` in the content is read by code's rule, which adds one to `braceDepth`. Now the depth is not the element's, so the mode is code. When the matching `}` brings the depth back, the mode is content again.

{{code compiler/lib/syntax/syntax.gl Lexer.inElementContent}}

{{code compiler/lib/syntax/syntax.gl Lexer.inOpenTag}}

## How the modes change

```machine | The changes of mode. When an element ends, the lexer is back in the mode around the element: code, or the content of its parent.
state code 80 230 "code"
state tag 420 60 "tag"
state content 760 230 "content"
edge code tag "<name, or } back" bend -14 : on <name }
edge code content "<>, or } back" bend -4 : on <> }
edge tag content ">, or /> into the parent" bend -14 : on > />
edge tag code "/>, or {" bend -6 : on /> {
edge content code "</name>, </>, or {" bend -10 : on </name> </> {
edge content tag "<name" bend -6 : on <name
edge content content "<>, </name>, </>" bend -1 : on <> </name> </>
```

## In the tag

The opening tag begins with two tokens, made in one step: `ElementOpenStart` for the `<`, and `ElementIdent` for the name. The name is ASCII letters, digits and dots, so `ui.Button` is one name. Then the element goes on the stack.

{{code compiler/lib/syntax/syntax.gl Lexer.readOpenTag}}

{{code compiler/lib/syntax/syntax.gl Lexer.readElementIdent}}

Until the `>`, each turn reads one part.

| First byte | What is read |
|---|---|
| white space | a `Whitespace` token |
| `>` | `ElementOpenEnd`; the top entry leaves its opening tag, and its content begins |
| `/` and then `>` | `ElementVoidEnd`; the element is over, and its entry is removed |
| `=` | `Assign` |
| `"` | a `String`, by the rule for [strings](lexer-strings.md) |
| an ASCII letter | an `ElementAttr`: letters, digits and `-`, as in `data-id` |
| `{` | `LBrace`, by code's rule: an attribute's value, or `{...props}` |
| anything else | an `Error` of one character |

{{code compiler/lib/syntax/syntax.gl Lexer.readTagPart}}

Comments are not among the parts. In a tag `/* note */` gives errors, and so does an attribute's value without quotes that is not a word. Neither a tag's name nor an attribute's may have a `_`.

## In the content

Everything up to the next `<` or `{` is one `ElementText`, white space and line breaks too. The mark `}` alone is text. So are quotes and `//`.

At a `<` the next byte decides.

| After `<` | What is read | The stack |
|---|---|---|
| `/>` | `FragmentClose` | the top entry is removed |
| `/` | a closing tag, below | removed, if the tag is complete |
| `>` | `FragmentOpen` | an entry is added, already past its opening tag |
| an ASCII letter | an opening tag | an entry is added |
| anything else | an `Error` for the `<` alone | as it was |

{{code compiler/lib/syntax/syntax.gl Lexer.readTagInContent}}

The previous-token rule plays no part here: in the content, a `<` is always a tag.

## The closing tag

`</name>` is read in one step. White space may stand around the name.

{{code compiler/lib/syntax/syntax.gl Lexer.readCloseTag}}

The name is not compared with the opening tag's. The parser does that, and can say which tag it expected. If the name or the `>` is missing, an `Error` token of no bytes marks the place, and the element stays open. What follows is then text of the element.

## Fragments

`<>` and `</>` hold several elements together without one around them. A fragment has no tag to read, so its entry starts in the content. `</>` closes whatever element is on top, and `</name>` closes a fragment too. The parser reports the mismatch.

## The stack at work

```lex stack=elements | The stack after each step. An entry is the element's part and the depth of its braces. Inside `{ }` the depth is one more than the entry's, which makes the mode code.
<Ul>{xs.map(s => <Li>{s}</Li>)}</Ul>
```

The child `Li` is opened in code, at depth 1. Its entry has depth 1, and the parent's has 0. When the child is closed the top is again the parent's, whose depth is not the present one, so the lexer is back in code and reads `)` as a parenthesis.

## A trace

```lex trace depth elements mode | An attribute with an expression, a child without content, and text with a comma.
<A href={u}>a, b<Br/></A>
```

## Edge cases

{{check cases}}
| Input | Tokens | Note |
|---|---|---|
| `<a>it's // fine</a>` | `<` `a` `>` `ElementText` `</` `a` `>` | one text: no character literal, no comment |
| `<a>x > y</a>` | `<` `a` `>` `x > y` `</` `a` `>` | `>` ends nothing in the content |
| `<a>1 < 2</a>` | `<` `a` `>` `ElementText` `Error` `ElementText` `</` `a` `>` | the error is the `<` |
| `<a b=c/>` | `<` `a` `ElementAttr` `Assign` `ElementAttr` `ElementVoidEnd` | the parser reports that a value is a string or `{` |
| `<a b="x\"y"/>` | `<` `a` `ElementAttr` `Assign` `String` `ElementVoidEnd` | the backslash escapes the quote, unlike in HTML |
| `<my_tag/>` | `<` `my` `Error` `ElementAttr` `/>` | the error is the `_` |
| `<a` at the end of the file | `ElementOpenStart` `ElementIdent` `EOF` | the parser reports the missing `>` |
| `<a>b; f(1);` | `<` `a` `>` `ElementText` | an element never closed: the code after it is its text |
| `<a></b>` | `<` `a` `>` `</` `b` `ElementCloseEnd` | closed, to the lexer; the parser reports the name |
| `<a></a x></a>` | `<` `a` `>` `</` `a` `Error` `x>` `</` `a` `>` | the error has no bytes; the last tag closes the element |

The names of characters like `&amp;` are not special anywhere. The text of an element is taken as it is written, and the lowering trims the white space of its lines.

## Why a stack, and no variable for the mode

A variable would have to be saved at each `{` and put back at each `}`, which is a stack again. The depth in each entry does the same work and uses the counter that templates need anyway. It also mixes with them freely: an element inside a template inside an element needs no rule of its own.
