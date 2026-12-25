title: Numbers
tab: Lexing numbers
need: Required. Hexadecimal floats can wait: a few constants of the math packages use them. Nothing uses the numbers that end in i.
search: How the Gloss lexer reads every form of number, given as two state machines that cover decimal, prefixed and floating-point literals. It explains when a dot belongs to a number, and lists the malformed numbers it lets through.

{{tape 3.14 * r * r | 3.14 | The dot is inside the number because a digit follows it.}}

A number seems simple until its end has to be found. In `3.14` the dot belongs to the number. In `t.0` it does not, and in `1.max` it does not either. An `e` may start an exponent, or be the first letter of a name.

## The forms

| Form | Examples | Kind |
|---|---|---|
| decimal integer | `0` `42` `1_000_000` | `Int` |
| hexadecimal, octal and binary integer | `0x1F` `0o17` `0b1010` | `Int` |
| fraction | `3.14` `0.5` `.5` | `Float` |
| exponent | `1e9` `2.5e-3` | `Float` |
| hexadecimal float | `0x1p-2` `0x1.8p3` | `Float` |
| imaginary | `2i` `0.5i` | `Float` |

The kind is all that the lexer says. The value is worked out by the checker, from the token's text.

## Decimal numbers

This is the rule unless the number starts with `0x`, `0o` or `0b`. It is best given as a **state machine**: a set of states, and for each state the next one for each byte that may come. The lexer starts in the first state, and moves with each byte until no move fits. The number ends at the last state it passed that *gives* a kind, even if it went further. A state that gives nothing is a place in the middle of something, such as the dot before the first digit after it.

```machine | How a decimal number is read. A box with a kind in it is a place where the number may end.
state start 50 200 "start"
state int 200 200 "digits" gives Int
state dot 320 70 "dot"
state frac 480 70 "fraction" gives Float
state exp 380 320 "e"
state expsign 540 380 "sign"
state expd 660 300 "exponent" gives Float
state imag 740 150 "i" gives Float unless 0-9 a-z A-Z
edge start int "digit" : 0-9
edge start dot "dot" bend -10 : .
edge int int "digit _" bend -1 : 0-9 _
edge int dot "dot" : .
edge int exp "e E" side -1 : e E
edge int imag "i" at 80 : i
edge dot frac "digit" : 0-9
edge frac frac "digit _" : 0-9 _
edge frac exp "e E" at 25 side -1 : e E
edge frac imag "i" : i
edge exp expsign "+ -" side -1 : + -
edge exp expd "digit" : 0-9
edge expsign expd "digit" side -1 : 0-9
edge expd expd "digit" bend -1 : 0-9
edge expd imag "i" : i
```

The table under the figure says the same as the figure. The states are run as they stand here when the site is checked, so the two are the exact rule. Three points in them need words.

**Going back.** `1.max` moves to the state for the dot and then stops, since `m` is no digit. The last state that gave a kind was the one before the dot, so the number is `1`, and the dot is read again as a token of its own. In the same way `2e+x` is the number `2`, then the name `e`, a plus and the name `x`. The source gets the same effect by looking ahead before it moves.

**The final i.** A number that ends in `i` is imaginary, a part of a complex number. If a letter or a digit follows the `i`, it belongs to a word instead, and the number ends before it: `2if` is `2` and `if`. A `_` or a character outside ASCII after the `i` does not count, so `2i_` is `2i` and `_`.

**Underscores.** `_` may stand anywhere among the digits after the first one, any number of times, also at the end. It may not follow the dot or the `e` directly, and it may not stand in an exponent.

## Numbers with a prefix

`0x`, `0o` and `0b`, in lower case only, start a number in another base. These two bytes choose this machine in place of the first one.

```machine | How a number with a prefix is read. The two states for the prefix alone give an Error token, two bytes long.
state prefix 44 170 "0"
state hexp 150 90 "0x" gives Error
state radixp 150 260 "0o 0b" gives Error
state radix 330 260 "digits" gives Int
state hex 330 90 "hex digits" gives Int
state hexdot 490 90 "dot"
state hexfrac 670 90 "hex fraction" gives Int
state hexexp 500 260 "p" gives Float
state hexsign 630 350 "sign" gives Float
state hexexpd 760 260 "exponent" gives Float
edge prefix hexp "x" : x
edge prefix radixp "o b" side -1 : o b
edge hexp hex "hex digit _" : 0-9 a-f A-F _
edge radixp radix "hex digit _" : 0-9 a-f A-F _
edge radix radix "hex digit _" bend -1 : 0-9 a-f A-F _
edge hex hex "hex digit _" : 0-9 a-f A-F _
edge hex hexdot "dot" : .
edge hex hexexp "p P" side -1 : p P
edge hexdot hexfrac "hex digit" : 0-9 a-f A-F
edge hexfrac hexfrac "hex digit _" : 0-9 a-f A-F _
edge hexfrac hexexp "p P" : p P
edge hexexp hexsign "+ -" side -1 : + -
edge hexexp hexexpd "digit" : 0-9
edge hexsign hexexpd "digit" side -1 : 0-9
edge hexexpd hexexpd "digit" bend -1 : 0-9
```

The machine is loose in four places. The lexer lets the following through as numbers, and it is the checker that must refuse them.

- After `0o` and `0b` any *hexadecimal* digit is taken, so `0b19` and `0o9` are each one `Int`. This keeps a mistake in one piece, where stopping at the wrong digit would give `0b1` and `9`.
- A decimal number may start with 0, so `08` is one `Int`.
- A hexadecimal fraction without its `p` is an `Int`: `0x1.8`.
- `p` needs no digits after it: `0x1p` and `0x1p+` are each a `Float`.

Today's checker does not refuse all of them. These literals, passed to `fmt.println`, show it:

{{check faults}}
| Literal | What the compiler does today |
|---|---|
| `0b19` | stops with an internal error |
| `0o9` | stops with an internal error |
| `08` | stops with an internal error |
| `0x1.8` | stops with an internal error |
| `0x_` | stops with an internal error |
| `2i` | stops with an internal error |

A rebuild should report the first five as malformed numbers. The last is well formed, but Gloss has no type for its value: report that.

## A number that starts with a dot

`.5` is a number, but the dot in `t.0` selects the first part of a tuple. Both are a dot and a digit. What differs is what stands before: after something that has a value, a dot selects.

```pseudo | Whether a dot starts a number.
if the byte after the dot is a digit
        and prev cannot end an operand:
    read a number, starting at the dot
else:
    read an operator
```

`prev` is the kind of the last token that is not trivia, and the kinds that can end an operand are the same list that decides [whether < opens an element](lexer-elements.md#what-can-end-an-operand).

```lex tape | A selection, then a number.
p.0 + .5
```

This leaves two traps. In `t.0.1`, the first part of a tuple and then the second part of that, the lexer is past the first dot when it meets `0`, and reads `0.1` as one `Float`. The parser does not take it apart, and reports an error. The way to write it is `(t.0).1`, or with a space, `t.0 .1`.

```lex tape point=0.1 | Two selections in a row do not lex as two.
t.0.1
```

The second trap is a field named with a reserved word. Most of these words are not in the list of kinds that can end an operand, so after `x.default` a dot and a digit are a number: `x.default.1` ends in the `Float` `.1`. After `x.type` they are a selection, since `Type` is in the list. The way round it is `(x.default).1`.

## The code

{{code compiler/lib/syntax/syntax.gl Lexer.readNumber}}

## A trace

```lex trace | One of each kind of ending.
0x1F + 1_000.5e-3 + 1.max(2)
```

## Edge cases

{{check cases}}
| Input | Tokens | Why |
|---|---|---|
| `1.` | `Int` `Period` | the dot needs a digit |
| `1..2` | `Int` `Period` `Float` | the first dot has no digit after it; the second does, and a period cannot end an operand |
| `1.2.3` | `Float` `Period` `Int` | only one fraction, and a `Float` can end an operand |
| `1_.5` | `Float` | `_` belongs to the digits before the dot |
| `1._5` | `Int` `Period` `Ident` | `_` is no digit |
| `1e` | `Int` `Ident` | no exponent without a digit |
| `1e5_0` | `Float` `Ident` | no `_` in an exponent |
| `0X1F` | `Int` `TypeIdent` | the prefix is in lower case |
| `0x` | `Error` | two bytes, the prefix |
| `0xg` | `Error` `Ident` | the same, then a name |
| `0x_` | `Int` | `_` counts as a digit; it has no value, and the checker must refuse it |
| `0x1i` | `Int` `Ident` | a number with a prefix cannot be imaginary |
| `x.default.1` | `Ident` `Period` `Default` `Float` | `Default` cannot end an operand |
| `x.type.1` | `Ident` `Period` `Type` `Period` `Int` | `Type` can |
| `-1` | `Minus` `Int` | the sign is an operator |

## Why the sign is not part of the number

If `-1` were one token, `a-1` would be the name `a` and the number `-1`, with no operator between them. The sign stays an operator, and the checker computes the value of the two together.
