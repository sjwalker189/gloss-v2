title: Numbers
tab: Lexing numbers
need: Required. Hexadecimal floats can wait: a few constants of the math packages use them.
search: How the Gloss lexer reads every form of number, given as three state machines that cover decimal, prefixed and floating-point literals. It explains when a dot belongs to a number, and gives the rules by which a malformed number is reported.

{{tape 3.14 * r * r | 3.14 | The dot is inside the number because a digit follows it.}}

A number seems simple until its end has to be found. In `3.14` the dot belongs to the number. In `t.0` it does not, and in `1.max` it does not either. An `e` may start an exponent, or be a mistake.

## The forms

| Form | Examples | Kind |
|---|---|---|
| decimal integer | `0` `42` `1_000_000` | `Int` |
| hexadecimal, octal and binary integer | `0x1F` `0o17` `0b1010` | `Int` |
| fraction | `3.14` `0.5` `.5` | `Float` |
| exponent | `1e9` `2.5e-3` | `Float` |
| hexadecimal float | `0x1p-2` `0x1.8p3` | `Float` |

A number is read in two steps. The first finds where it ends, and takes more than these forms: `0b12` and `12px` are each one token. The second looks at the text that was found and reports [what is wrong with it](#which-numbers-are-wrong). The kind comes from the first step, and is given to a wrong number too. The value is worked out later by the checker, from the token's text.

## Letters after a number

Letters, digits and `_` that follow a number directly belong to the token, whatever they are. No correct program has such letters, since a name cannot start with a digit and two operands cannot stand side by side. So `12px` is one wrong number, and is reported once as what it is. If the number ended at the `p`, the parser would find a number and a name with nothing between them, and say that a `;` is missing.

Only ASCII counts here. In `2é` the number ends before the `é`, which starts a name.

## Decimal numbers

This is the rule unless the number starts with `0x`, `0o` or `0b`, or [follows a dot](#dots-and-numbers). It is best given as a **state machine**: a set of states, and for each state the next one for each byte that may come. The lexer starts in the first state, and moves with each byte until no move fits. The number ends at the last state it passed that *gives* a kind, even if it went further. A state that gives nothing is a place in the middle of something, such as the dot before the first digit after it.

```machine | How a decimal number is read. A box with a kind in it is a place where the number may end.
state start 50 230 "start"
state int 190 230 "digits" gives Int
state dot 290 90 "dot"
state frac 440 90 "fraction" gives Float
state ei 370 250 "whole e" gives Int
state ef 610 90 "float e" gives Float
state sign 540 190 "sign"
state resti 370 390 "whole rest" gives Int
state restf 770 190 "float rest" gives Float
edge start int "digit" : 0-9
edge start dot "dot" bend -10 : .
edge int int "digit _" bend 1 : 0-9 _
edge int dot "dot" side -1 : .
edge int ei "e E" : e E
edge int resti "another letter" side -1 : a-d f-z A-D F-Z
edge ei sign "+ -" : + -
edge ei restf "digit" bend 22 side -1 : 0-9
edge ei resti "letter _" : a-z A-Z _
edge dot frac "digit" : 0-9
edge frac frac "digit _" bend 1 : 0-9 _
edge frac ef "e E" : e E
edge frac restf "another letter" bend -38 : a-d f-z A-D F-Z
edge ef sign "+ -" side -1 : + -
edge ef restf "letter digit _" at 35 side -1 : a-z A-Z 0-9 _
edge sign restf "digit" side -1 : 0-9
edge resti resti "letter digit _" bend -1 : a-z A-Z 0-9 _
edge restf restf "letter digit _" bend 1 : a-z A-Z 0-9 _
```

The table under the figure says the same as the figure. The states are run as they stand here when the site is checked, so the two are the exact rule. Three points in them need words.

**Going back.** `1.max` moves to the state for the dot and then stops, since `m` is no digit. The last state that gave a kind was the one before the dot, so the number is `1`, and the dot is read again as a token of its own. In the same way `2e+x` moves to the state for the sign and stops. The last state that gave a kind is "whole e", so the number is `2e`, which is wrong, and a plus and the name `x` follow. The source gets the same effect by looking ahead before it moves.

**The exponent.** An `e` with a digit after it, or with a sign and a digit, makes the number a `Float`. Without them the `e` is a letter after the number like any other: the kind stays what it was.

**The rest.** The digits of an exponent need no state of their own, because the letters after the number are taken by the same loop.

## Numbers with a prefix

`0x`, `0o` and `0b`, in lower case only, start a number in another base. These two bytes choose one of the next two machines in place of the first one. The rule for the end is the same: the number ends at the last state passed that gives a kind.

```machine | How a number that starts with 0o or 0b is read.
state radix 50 90 "0"
state digits 210 90 "digits" gives Int
state point 380 90 "dot"
state restf 560 90 "float rest" gives Float
state resti 380 210 "whole rest" gives Int
edge radix digits "o b" : o b
edge digits digits "0-9 a-f _" bend 1 : 0-9 a-f A-F _
edge digits point "dot" : .
edge digits resti "another letter" side -1 : g-z G-Z
edge point restf "digit" : 0-9
edge restf restf "letter digit _" bend 1 : a-z A-Z 0-9 _
edge resti resti "letter digit _" bend -1 : a-z A-Z 0-9 _
```

After the prefix *hexadecimal* digits are taken in every base, so `0b19` and `0o9` are each one `Int`. No number of these bases has a fraction, but a dot with a digit after it is taken as one, so that `0b1.5` is one mistake. A dot with a letter after it selects a method of the number.

```machine | How a hexadecimal number is read. The three states called maybe look for the exponent that makes a dot before a letter part of the number.
state hex 44 200 "0"
state digits 190 200 "0x, digits" gives Int
state hexp 480 70 "p" gives Float
state hexsign 650 70 "p sign" gives Float
state hexdot 350 200 "dot"
state hexfrac 540 200 "fraction" gives Float
state restf 772 200 "float rest" gives Float
state maybe 350 330 "maybe"
state maybep 500 330 "maybe p"
state maybesign 650 330 "maybe sign"
state resti 190 330 "whole rest" gives Int
edge hex digits "x" : x
edge digits digits "0-9 a-f _" bend 1 : 0-9 a-f A-F _
edge digits hexdot "dot" : .
edge digits hexp "p P" : p P
edge digits resti "another letter" at 40 : g-o q-z G-O Q-Z
edge resti resti "letter digit _" bend -1 : a-z A-Z 0-9 _
edge hexdot hexfrac "digit" : 0-9
edge hexfrac hexfrac "0-9 a-f _" bend -1 : 0-9 a-f A-F _
edge hexfrac hexp "p P" side -1 : p P
edge hexfrac restf "another letter" : g-o q-z G-O Q-Z
edge hexp hexsign "+ -" : + -
edge hexp restf "letter digit _" at 45 side -1 : a-z A-Z 0-9 _
edge hexsign restf "letter digit _" : a-z A-Z 0-9 _
edge restf restf "letter digit _" bend 1 : a-z A-Z 0-9 _
edge hexdot maybe "a-f _" side -1 : a-f A-F _
edge maybe maybe "0-9 a-f _" bend -1 : 0-9 a-f A-F _
edge maybe maybep "p P" : p P
edge maybep maybesign "+ -" side -1 : + -
edge maybep restf "digit" at 35 : 0-9
edge maybesign restf "digit" side -1 : 0-9
```

**The dot of a hexadecimal number** is the hard case, because `a` to `f` are digits and may also begin the name of a method. If a decimal digit follows the dot, the dot starts a fraction. If a letter from `a` to `f` or a `_` follows, it does so only if the digits and `_` after it lead to a `p` and to an exponent with a digit. So `0x1.ap1` is one number, and `0xff.clamp(a, b)` a call of the method `clamp`: the machine stops at the `l`, and goes back to the digits before the dot. In the source this is a function that looks ahead.

{{code compiler/lib/syntax/syntax.gl Lexer.fractionOf}}

**The p** makes the number a `Float`, whatever follows, and takes a sign after it along. A wrong one, `0x1p+`, is one token with its sign.

## Dots and numbers

`.5` is a number, but the dot in `t.0` selects the first part of a tuple. Both are a dot and a digit. What differs is what stands before: after something that has a value, a dot selects.

```pseudo | Whether a dot starts a number.
if the byte after the dot is a digit
        and prev cannot end an operand
        and prev is not Period or QDot:
    read a number, starting at the dot
else:
    read an operator
```

`prev` is the kind of the last token that is not trivia. What can end an operand is the same as for [whether < opens an element](lexer-elements.md#what-can-end-an-operand). `Period` and `QDot` are the dots `.` and `?.`; a second dot after one of them begins no number, so `1..2` is two dots between numbers.

A digit asks a question about dots too. In `t.0.1` the first part of a tuple is taken, and then the second part of that. Read as in other places, `0.1` would be a number with a fraction. So **directly after a dot a number has no fraction**: if `prev` is `Period` or `QDot`, the token is the run of ASCII letters, digits and `_` that starts at the digit, and its kind is `Int`. None of the machines is used.

```lex tape | Two selections in a row, a number that starts with a dot, and a field named with a reserved word.
t.0.1 + .5 + x.default.1
```

Trivia between the two does not matter: `t. 0.1` is the same three selections as `t.0.1`.

## The code

{{code compiler/lib/syntax/syntax.gl Lexer.readNumber}}

A number of one byte cannot be wrong, so it is not looked at again.

## Which numbers are wrong

`numberError` is given the text of the token, and returns a message or nothing. It goes through the text once from the left, and stops at the first thing that is wrong. The order of the tests matters where two things are.

```pseudo | Decimal numbers: all but those below. i is the place in the text s.
read digits and _
if '.' is next:
    read it, then digits and _
if 'e' or 'E' is next:
    if no digit comes after it, or after
            it and one sign:
        an exponent without digits; stop
    read it, the sign, then digits and _
if just an 'i' is left:
    an imaginary number; stop
if anything is left:
    a word that starts with a digit; stop
if a _ is not between two digits:
    say so; stop
if there was no '.' and no 'e', and s is
        longer than 1 and starts with '0':
    a whole number that starts with 0
```

{{code compiler/lib/syntax/literal.gl numberError}}

A number is taken by the second list if it starts with `0` and its second character is a letter other than `e`, `E` and `i`.

```pseudo | Numbers that start with 0 and a letter.
if the letter is X, O or B:
    a prefix in upper case; stop
if it is none of x, o and b:
    a word that starts with a digit; stop
read digits of the base and _
if no digit was read and nothing is left:
    a prefix without digits; stop
if the letter is x, and there was a digit:
    if '.' is next:
        read it, then hex digits and _
    if 'p' or 'P' is next:
        stop as above if no digit is in
                its exponent
        read it, the sign, digits and _
    else if there was a '.', and
            nothing is left:
        no exponent; stop
else if '.' is next:
    a fraction in a base without; stop
if anything is left:
    a digit that the base has not; stop
if a _ is not between two digits:
    say so
```

{{code compiler/lib/syntax/literal.gl prefixedError}}

**The underscore.** Every `_` has a digit directly before it and one directly after it. In a number that starts with `0x` the digits here are the hexadecimal ones, in its exponent too, and in all others `0` to `9`. The prefix is no digit, so `0x_1` is wrong, and so are `1__0`, `1_`, `1_.5` and `1_e5`. `1e1_0` is right.

{{code compiler/lib/syntax/literal.gl misplaced}}

**A leading 0.** `010` is 8 in some languages and 10 in others, so Gloss refuses it in a whole number, and the message offers both. `00` is refused too; `0` alone, `0.5` and `01.5` are not.

The small functions called here do what their names say: `digitsEnd` returns the place after the decimal digits and `_` at a place, `exponentEnd` the place after the exponent that starts at its `e` or `p`, and `isDigitOf` whether a character is a digit of a base. `exponentError` returns the message for an exponent without digits, `misplacedError` that for a `_`, and `article` puts "a" or "an" before the name of the base.

## What the errors say

A number has at most one error. It is at the start of the token, and covers all of it. In the messages, `TEXT` stands for the token's text. `LOWER` is the text with its second character in lower case, and `PREFIX` its first two characters. `BASE` is "a hexadecimal", "an octal" or "a binary", and `DIGITS` is "0 to 9 and a to f", "0 to 7" or "0 and 1". `EXAMPLE` is `1e9`, or `0x1p-3` for a hexadecimal number. `DECIMAL` is the number without its `_` and without the zeros it starts with, or `0` if nothing else is left.

{{check messages}}
| What is wrong | Sample | The error covers | Message |
|---|---|---|---|
| an exponent without digits | `1e` | `1e` | `TEXT is not a number: its exponent has no digits, as EXAMPLE has` |
| an imaginary number | `2i` | `2i` | `TEXT is not a number: Gloss has no imaginary numbers` |
| a word that starts with a digit | `x = 12px` | `12px` | `TEXT is not a number, and a name does not start with a digit` |
| a `_` that is not between two digits | `1__000` | `1__000` | `TEXT has a _ that is not between two digits` |
| a whole number that starts with 0 | `0755` | `0755` | `TEXT starts with a 0: write DECIMAL, or 0oDECIMAL for an octal number` |
| a whole number that starts with 0 and can be no octal one | `t.08` | `08` | `TEXT starts with a 0: write DECIMAL` |
| a prefix in upper case | `0X1F` | `0X1F` | `TEXT is not a number: write LOWER` |
| a prefix without digits | `0x_` | `0x_` | `TEXT is not a number: PREFIX has no digits after it` |
| a hexadecimal fraction without its exponent | `0x1.8` | `0x1.8` | `TEXT has no exponent: a hexadecimal number with a fraction needs one, TEXTp0` |
| a fraction in a base that has none | `0b1.5` | `0b1.5` | `TEXT is not a number: BASE number has no fraction` |
| a digit that the base does not have | `0o19` | `0o19` | `TEXT is not a number: BASE number's digits are DIGITS` |

It can be no octal number if `DECIMAL` has an `8` or a `9`, or is `0`.

```lex table errors | Six wrong numbers. Each is one token, and has one message.
0b12 + 010 + 0x1.8 + 1__000 + 2i + 12px
```

## A trace

```lex trace | One of each kind of ending.
0x1F + 1_000.5e-3 + 1.max(2)
```

## Edge cases

{{check cases}}
| Input | Tokens | Why |
|---|---|---|
| `1.` | `Int` `Period` | the dot needs a digit |
| `1..2` | `Int` `Period` `Period` `Int` | no number starts with a dot after a dot |
| `1.2.3` | `Float` `Period` `Int` | only one fraction, and a `Float` can end an operand |
| `t.0.1` | `Ident` `Period` `Int` `Period` `Int` | after a dot a number has no fraction |
| `t.1e5` | `Ident` `Period` `Int` | nor an exponent; one token, and no error of the lexer |
| `1_.5` | `Float` | `_` belongs to the digits before the dot; an error |
| `1._5` | `Int` `Period` `Ident` | `_` is no digit |
| `1e` | `Int` | an error |
| `1.5e` | `Float` | the same after a fraction |
| `1e+` | `Int` `Plus` | the sign belongs to the number only if a digit follows it |
| `0x1p+` | `Float` | after a `p` it always does |
| `1e5_0` | `Float` | the exponent may have a `_` |
| `0X1F` | `Int` | the prefix is in lower case; an error |
| `0x` | `Int` | an error |
| `0xg` | `Int` | an error |
| `0xp1` | `Float` | a `p` without digits before it; an error |
| `0x1.8` | `Float` | an error |
| `0x1.a` | `Int` `Period` `Ident` | no exponent follows, so `a` is a field |
| `0x1.ap1` | `Float` | one follows |
| `0b1.a` | `Int` `Period` `Ident` | only a decimal digit makes a fraction here |
| `2é` | `Int` `Ident` | only ASCII letters belong to the number |
| `x.type.1` | `Ident` `Period` `Type` `Period` `Int` | `type` is a name here |
| `return .5` | `Return` `Float` | `return` ends no operand |
| `-1` | `Minus` `Int` | the sign is an operator |

## Why the sign is not part of the number

If `-1` were one token, `a-1` would be the name `a` and the number `-1`, with no operator between them. The sign stays an operator, and the checker computes the value of the two together.
