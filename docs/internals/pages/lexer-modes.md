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
if the stack is empty, or braceDepth
        is not the depth of the top:
    code
else if the top is in its opening tag:
    tag
else:
    content
```

The depth is what makes `{` work without any special case. A `{` in the content is read by code's rule, which adds one to `braceDepth`. Now the depth is not the element's, so the mode is code. When the matching `}` brings the depth back, the mode is content again.

{{code compiler/lib/syntax/syntax.gl Lexer.inElementContent}}

{{code compiler/lib/syntax/syntax.gl Lexer.inOpenTag}}

## In the tag

The opening tag begins with two tokens, made in one step: `ElementOpenStart` for the `<`, and `ElementIdent` for the name. The name goes on while the bytes are [tag name bytes](lexer-loop.md#classes-of-bytes): letters, digits and dots, so `ui.Button` is one name. Then the element goes on the stack.

{{code compiler/lib/syntax/syntax.gl Lexer.readOpenTag}}

{{code compiler/lib/syntax/syntax.gl Lexer.readElementIdent}}

Until the `>`, each turn reads one part.

{{check tag}}
| Next | Token | What happens |
|---|---|---|
| white space | `Whitespace` | the whole run is one token |
| `/>` | `ElementVoidEnd` | the element is over, and its entry is removed |
| `>` | `ElementOpenEnd` | the top entry leaves its opening tag, and its content begins |
| `=` | `Assign` | |
| `"` | `String` | read by the rule for [strings](lexer-strings.md); an `Error` if it is not closed |
| an ASCII letter | `ElementAttr` | an attribute's name: letters, digits and `-`, as in `data-id` |
| `{` | `LBrace` | by code's rule, and code follows: an attribute's value, or `{...props}` |
| anything else | `Error` | one character. For one outside ASCII the token has [two to four bytes](lexer-errors.md#how-long-a-character-is), and one for a byte that is not UTF-8 |

{{code compiler/lib/syntax/syntax.gl Lexer.readTagPart}}

{{code compiler/lib/syntax/syntax.gl Lexer.readAttributeName}}

{{code compiler/lib/syntax/syntax.gl Lexer.popElement}}

A character outside ASCII is looked at as [in code](lexer-names.md#blank-characters), by the same function. A byte that is not UTF-8 is an `Error` of one byte, and a blank character of Unicode a `Whitespace`, each with its error. Any other is an `Error` token of the one character. If it is no letter, the lexer reports it with [the message it would have in a name](lexer-names.md#what-the-errors-say), so the curved quotes of `<a b=“c”>` are named as what they are. If it is a letter, such as `é`, or if it is ASCII, the parser is left to say what it expected.

{{code compiler/lib/syntax/syntax.gl nameError}}

`codePoint` writes the number of a character as `U+00A0`.

Comments are not among the parts: in a tag `/* note */` gives errors. So does an attribute's value that has no quotes and is not a word. Neither a tag's name nor an attribute's may have a `_`.

## In the content

Everything up to the next `<` or `{` is one `ElementText`, white space and line breaks too. The mark `}` alone is text. So are quotes and `//`.

{{code compiler/lib/syntax/syntax.gl Lexer.readElementText}}

At a `<` the next byte decides.

{{check content}}
| After `<` | First token | What is read | The stack |
|---|---|---|---|
| `/>` | `FragmentClose` | three bytes | the top entry is removed |
| `/` | `ElementCloseStart` | a closing tag, below | the top entry is removed, if the tag is complete |
| `>` | `FragmentOpen` | two bytes | an entry is added, already past its opening tag |
| an ASCII letter | `ElementOpenStart` | an opening tag, to the end of its name | an entry is added |
| anything else | `Error` | the `<` alone | as it was |

{{code compiler/lib/syntax/syntax.gl Lexer.readTagInContent}}

The previous-token rule plays no part here: in the content, a `<` is always a tag.

## The closing tag

`</name>` is read in one step. White space may stand before the name and after it. Any run of the six bytes of [white space](lexer-loop.md#classes-of-bytes), line breaks among them, is one `Whitespace` token; where there is none, nothing is pushed.

{{code compiler/lib/syntax/syntax.gl Lexer.readCloseTag}}

{{code compiler/lib/syntax/syntax.gl Lexer.readInlineWhitespace}}

The name is not compared with the opening tag's. The parser does that, and can say which tag it expected. If the name or the `>` is missing, an `Error` token of no bytes marks the place, and the element stays open. What follows is then text of the element.

## Fragments

`<>` and `</>` hold several elements together without one around them. A fragment has no tag to read, so its entry starts in the content. `</>` closes whatever element is on top, and `</name>` closes a fragment too. The parser reports the mismatch.

{{code compiler/lib/syntax/syntax.gl Lexer.readFragmentOpen}}

## How the modes change

This is all of it in one figure. A `{` always leads to code, and the `}` that matches it leads back to the mode the `{` was met in.

```machine | The changes of mode. When an element ends, the lexer is back in the mode around it: code for the outermost element, the content of its parent for a child.
state code 110 250 "code"
state tag 420 50 "tag"
state content 710 250 "content"
edge code tag "<name, or matching }" bend -16 : on <name }
edge tag code "/> (outermost), or {" bend -6 at 45 side -1 : on /> {
edge tag content ">, or /> (child)" bend -16 : on > />
edge content tag "<name" bend -6 at 50 side -1 : on <name
edge code content "<>, or matching }" bend -5 : on <> }
edge content code "</name> or </> (outermost), or {" bend -14 side -1 : on </name> </> {
edge content content "<>, or </name> or </> (child)" bend -1 : on <> </name> </>
```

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
| `<a>it's // fine</a>` | `ElementOpenStart` `ElementIdent` `ElementOpenEnd` `ElementText` `ElementCloseStart` `ElementIdent` `ElementCloseEnd` | one text: no character literal, no comment |
| `<a>x > y</a>` | `ElementOpenStart` `ElementIdent` `ElementOpenEnd` `ElementText` `ElementCloseStart` `ElementIdent` `ElementCloseEnd` | `>` ends nothing in the content |
| `<a>1 < 2</a>` | `ElementOpenStart` `ElementIdent` `ElementOpenEnd` `ElementText` `Error` `ElementText` `ElementCloseStart` `ElementIdent` `ElementCloseEnd` | the error is the second `<` |
| `<a b=c/>` | `ElementOpenStart` `ElementIdent` `ElementAttr` `Assign` `ElementAttr` `ElementVoidEnd` | the parser reports that a value is a string or `{` |
| `<a b="x\"y"/>` | `ElementOpenStart` `ElementIdent` `ElementAttr` `Assign` `String` `ElementVoidEnd` | the backslash escapes the quote, unlike in HTML |
| `<my_tag/>` | `ElementOpenStart` `ElementIdent` `Error` `ElementAttr` `ElementVoidEnd` | the error is the `_` |
| `<a` at the end of the file | `ElementOpenStart` `ElementIdent` `EOF` | the parser reports the missing `>` |
| `<a>b; f(1);` | `ElementOpenStart` `ElementIdent` `ElementOpenEnd` `ElementText` | an element never closed: the code after it is its text |
| `<a></b>` | `ElementOpenStart` `ElementIdent` `ElementOpenEnd` `ElementCloseStart` `ElementIdent` `ElementCloseEnd` | closed, to the lexer; the parser reports the name |
| the bytes `<a></ a\n>` | `ElementOpenStart` `ElementIdent` `ElementOpenEnd` `ElementCloseStart` `Whitespace` `ElementIdent` `Whitespace` `ElementCloseEnd` | white space around the name, a line break too |
| `<a></a x></a>` | `ElementOpenStart` `ElementIdent` `ElementOpenEnd` `ElementCloseStart` `ElementIdent` `Whitespace` `Error` `ElementText` `ElementCloseStart` `ElementIdent` `ElementCloseEnd` | the error has no bytes, and `x>` is text; the last tag closes the element |

The names of characters like `&amp;` are not special anywhere. The text of an element is taken as it is written, and the lowering trims the white space of its lines.

## Why a stack, and no variable for the mode

A variable would have to be saved at each `{` and put back at each `}`, which is a stack again. The depth in each entry does the same work and uses the counter that templates need anyway. It also mixes with them freely: an element inside a template inside an element needs no rule of its own.
