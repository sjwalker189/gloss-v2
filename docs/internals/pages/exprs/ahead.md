title: Expressions: questions about what comes
tab: Look-ahead in expressions
chapter: 1.7
place: 3
need: Required.
search: Where one token does not tell the Gloss parser what an expression is: a parenthesis that may open the parameters of a function, a brace that may be an object or a block, words that are also names. Each question as pseudocode, the six switches with who sets them, and how to test a parser of expressions.

```exprs-tree | The same four tokens at the start. What decides is the token behind the closing parenthesis.
(w, h)
(w, h) => w * h
```

The parser is at a `(`. If a tuple begins here, it has to read expressions. If the parameters of a function begin, it has to read names with types. The two look alike up to the `)`, and may go on for many tokens.

Some parsers read on in one of the two ways, and turn back if it goes wrong. This one never turns back. It looks at the tokens that come, without taking them, answers one question, and then reads in the way that is right. All tokens are in a list, so looking costs a loop and changes nothing.

A question must have the same answer in every parser, for wrong programs as well: a wrong answer gives an error at another place, or a program that means something else. So the rules here are exact. Most are among the [look-ahead rules](../ref/grammar-lookahead.md) of the grammar, where samples with their answers stand below each. Here they are as programs.

## An arrow function or a parenthesis

```pseudo | Does an arrow function start here? This is [[rule 18 => look:18]], with the forms that have one name.
arrows():
    if guard is on: return false
    if here is "(":
        return closer(here) + 1 is "=>"
    if next is not "=>": return false
    if here is "match": return false
    return here in Name or WordValue

closer(i):
    depth <- 0
    while true:
        if i is "(": depth <- depth + 1
        if i is ")": depth <- depth - 1
        if depth = 0: return i
        if i is "{" or "}" or ";" or EOF:
            return end
        i <- i + 1
```

`closer` counts round brackets only, and gives up at a brace or a `;`. Of the four tokens that end the search, only the `{` ever changes the answer. After the others there is no right program left, and going on would only cost time. The parameters of an arrow function hardly ever have a brace in them. A long block in a call's argument has one soon, and there the search ends early. The price is that a default value with an object in it, `(a: P = {x: 1}) => a`, is not seen as a parameter. The program is then refused.

A single name needs no search: `r => r * r` is a function because `=>` is the next token. A keyword that may start an operand counts as a name here, but `match` does not.

## A block or an object

`{ w: 3.0 }` is an object, and `{ val w = 3.0; w }` a block with the value `w`. Both can stand where a value is expected.

```pseudo | Is the { that is here a block? This is [[rule 20 => look:20]].
opensBlock():
    if next is "}": return false
    if next in StartsBlock: return true
    if next is 'val' or 'loop':
        return true
    alone <- last is "=>"
    depth <- 0
    angles <- 0
    i <- next
    while true:
        if depth = 0:
            if i is ";": return true
            if i is ":" or "..."
                    or (i is ","
                    and angles = 0):
                alone <- false
            if i is "<" and alone
                    and (angles >= 1
                    or (i - 1 in Name
                    and opensTypes(i))):
                angles <- angles + 1
            if i is ">" or ">>":
                if angles >= 1:
                    angles <- angles - 1
            if i is ">>" and angles >= 1:
                angles <- angles - 1
        if i is "(" or "[" or "{":
            depth <- depth + 1
        if i is ")" or "]" or "}":
            if depth = 0: return alone
            depth <- depth - 1
        if i is EOF: return false
        i <- i + 1
```

A `;` directly inside the braces settles it, since an object has none. Without one, a word that starts a statement does: `StartsBlock` is `if`, `for`, `return`, `break`, `continue`, `defer`, `match`, `unsafe`, `var` and `const`. The rest is an object, `{ a }` too: it is the object with the entry `a`. Whoever wants the block writes `{ a; }`, which has no value, or just `a`. Brackets of all kinds are counted together here, without a look at whether they fit.

**After the `=>` of an arm** a brace around one expression is a block: `1 => { 2 }`. An [arm that is a statement](match.md#the-arms) has a block there, and so has an arrow function, and nobody should have to know which kind of arm it is to read it. `alone` is true there as long as nothing shows an object: a `:`, a `...` or a `,`. The comma of `f<int, string>(x)` shows nothing, so `angles` counts the type arguments that are open. `{a, b}`, `{x: 1}` and `{}` are objects after a `=>` too.

This question is asked only where a value is expected. At the start of a statement and in the places where the grammar wants a block, a `{` is one, whatever is in it.

## Type arguments or less than

After a name, a `<` can open a list of types or compare two values. `opensTypes(i)`, for a `<` at the place i, is [[rule 7 => look:7]]: it goes to the `>` that closes, asks whether all tokens between could be of types, and whether the token behind can follow such a list. [[The chapter on types => 1.6]] teaches it. The parser of expressions calls it at two places. One is [the loop](operands.md#what-follows-an-operand) that reads what is attached to an operand. The other is the start of an operand:

```pseudo | Is the name that is here a generic type, as in List<int>()? [[Rule 17 => look:17]].
genericType():
    i <- here
    while i + 1 is "." and i + 2 in Name:
        i <- i + 2
    return here in Name and i is TYPEIDENT
        and i + 1 is "<"
        and opensTypes(i + 1)
```

The last name of a path decides. If it has a capital letter, the whole path with its arguments is read by `type()`, and becomes a `TypeExpr`. If not, `f<int>(x)` for example, it is the name of a function, and the arguments become a node around it, an `InstantiateExpr`. Later stages need the difference, since one is a type and the other a value.

## A channel's type

```pseudo | Does a channel's type start here? Only the base layer has them. Without it, let the answer be no.
channel():
    if here is 'send' or 'recv':
        return next is 'chan'
    return here is 'chan'
        and next in TypeStart

channelHere():  -- where a value stands
    if here is 'chan':
        return next in ChanStart
    return channel()
```

`chan`, `send` and `recv` are names to the lexer, so `chan` alone is a variable. A channel's type may also begin with a `<-`. Only `type` looks for that. In an expression `prefix` has taken the `<-` before anybody asks, and a pattern cannot start with one.

Where a value stands, a variable may be called `chan`, and `chan * 2`, `chan[0]` and `chan(x)` go on with it. So `channelHere`, which the start of an operand asks, wants a token behind the word that no operand can be followed by. [[rule:ChanStart]] has them.

## Words that are also names

`match(a, b)` calls a function with the name `match`. `match (a, b) { ... }` takes a pair apart. Reserving the words would be simpler, and would break programs that use them. So the parser looks at what follows.

```pseudo | Does the match, echo or clone that is here have an operand? [[Rule 10 => look:10]].
applies():
    if next in Follows: return true
    if next in Word:
        return next is not 'in'
    return next in FollowsApart
        and spaced(next)

echoes():
    return next is "{" or applies()
```

`Follows` has the tokens that can start an operand and cannot go on with a name: literals, `fn`, `interface`, `struct`, the start of a template or an element. Two names never stand side by side, so a name after the word is an operand as well. Only `in` is not, because of the loop `for match in xs`. `FollowsApart` has the tokens that could do both, such as `(`, `[`, `-` and `.`. For these the space decides. `spaced(i)` says whether white space or a comment stands directly before the token at i.

So `match(a) { ... }` without a space is a call, and then a `{` that nobody expects. The error is a surprise to those who write it that way. It is the price of the rule.

```pseudo | Is the todo that is here an expression, and not a name?
stands():
    return next is STRING or TEMPLATEHEAD
        or "}" or ")" or "]" or "," or ";"
        or EOF
```

`todo` is an expression that stops the program, with a text if one follows. It counts as one if nothing follows that could go on with a name.

```pseudo | Is the transmute that is here followed by a type in parentheses, and then an operand? [[Rule 16 => look:16]].
casts():
    if next is not "(": return false
    depth <- 0
    i <- next
    while true:
        if i is "{" and i - 1 is "struct"
                or "interface":
            i <- fieldsEnd(i) + 1
        if i is "(" or "[" or "{":
            depth <- depth + 1
        if i is ")" or "]" or "}":
            depth <- depth - 1
        if i is ")" and depth = 0:
            return i + 1 in OperandStart
        if i is ";" or EOF: return false
        i <- i + 1

fieldsEnd(i):  -- the } for the { at i
    depth <- 0
    while true:
        if i is "{": depth <- depth + 1
        if i is "}": depth <- depth - 1
        if depth = 0 or i is EOF: return i
        i <- i + 1
```

`transmute(u64) x` takes the bits of `x` as another type. `transmute(x)` alone calls a function of that name. The parser finds the `)` and looks at what is behind. `OperandStart` has `-` and `(` in it, so `transmute(a) - b` is read as a cast of `-b`, whatever was meant. A `;` ends the search, for no type has one, but in the braces of a struct or an interface. These are stepped over as a whole.

{{check exprs-shapes}}
| Input | Read as |
|---|---|
| `(a, b) => a` | `(a, b) => a` |
| `f((a) => a, (b))` | `f((a) => a, (b))` |
| `match(a, b)` | `match(a, b)` |
| `echo - a` | `echo (-a)` |
| `echo-a` | `echo - a` |
| `echo(a) + b` | `echo(a) + b` |
| `echo (a) + b` | `echo ((a) + b)` |
| `clone [a][0]` | `clone ([a][0])` |
| `clone[a][0]` | `clone[a][0]` |
| `transmute(a) - b` | `transmute(a) (-b)` |
| `transmute(a) * b` | `transmute(a) (*b)` |
| `transmute(a) / b` | `transmute(a) / b` |
| `transmute(struct { a: int; b: int }) c` | `transmute(struct{a:int;b:int}) c` |
| `todo + a` | `todo + a` |

## Six switches

Some tokens mean something else inside others. In the [[guard]] of a match's arm, `x if x > limit => ...`, the `=>` ends the guard, and is no arrow function with the parameter `limit`. How deep in the expression the parser is when it comes to `limit` depends on the program. So the fact is kept in a [[switch => parser switch]], and not handed from call to call.

{{check exprs-switches}}
| Switch | Turned on by | Turned off by | Who asks |
|---|---|---|---|
| `args` | `typeArgs`, for a constant | `arguments` `index` `parens` `list` `object` `template` `embedded` `block` `arms` | `level` |
| `guard` | `matchArm` | `arguments` `index` `parens` `list` `object` `template` `embedded` `block` `arms` | `arrows` |
| `header` | `ifStmt` `forStmt` | `arguments` `index` `parens` `list` `object` `template` `embedded` `block` `arms` | `atom` |
| `body` | `function`, the body of a function with a name: [[1.5]] | nothing | `strayFn` |
| `arm` | `matchArm` | `block` `matchExpr` | `exprs` `simple` `statement` `armEnds` |
| `clause` | `selectStmt` | `block` `matchExpr` | `nextClause` |

"Turned off by" matters as much as "on". Inside parentheses a guard cannot end, so there `x => e` is a function again: `x if xs.any(y => y == x) => ...` needs no thought from whoever writes it. A block inside an arm has statements of its own, and there a comma may stand in a list again.

A switch must have its old state back when the procedure that changed it is done, on every way out of it. `with` in the pseudocode does that. A parser that sets the switch to off at the end, instead of to what it was, is wrong as soon as one arm stands inside another.

The table is complete. Whatever is not in it leaves the switches as they are, the procedures for types and declarations too. In `x if fn(n: int = a => b) {} => ...` the guard is still on when the parameter's value is read, so its first `=>` is refused, and in parentheses the same function is taken.

All brackets of an expression turn off the same three. In them a `>` closes nothing outside, a `=>` ends no guard, and the brace of `if f(loop { break 1; }) { }` cannot be that of the `if`. The braces of a block and of a `match` do the same. A function type has no brackets of an expression, and leaves the guard on, as two of the lines show. Two parsers agree on every file only if they agree on these.

{{check grammar-parses}}
| Input | |
|---|---|
| `match a { b if b => c, _ => d }` | taken: the first `=>` ends the guard |
| `match a { b if f(b => c) => d, _ => e }` | taken |
| `match a { b if x[b => c] => d, _ => e }` | taken |
| `match a { b if { x = c => d; x(b) } => 1, _ => 2 }` | taken |
| `match a { b if match b { c => d => e, _ => f } => 1, _ => 2 }` | taken |
| `match a { b if fn(n: int = c => d) {} => 1, _ => 2 }` | refused |
| `match a { b if (fn(n: int = c => d) {}) => 1, _ => 2 }` | taken |
| `x = f(loop { break 1; });` | taken |
| `if f(loop { break 1; }) {}` | taken |
| `if match a { b => loop { break true; } } {}` | taken |

`header` and `arm` belong to [statements](statements.md) and to [the match](match.md), and `clause` to the [[base layer]]. `body` is for [one mistake](statements.md#blocks). If you read a function's body by itself, for a test, turn it on first. The grammar has one more, `head`, which is needed for a message only: to a programmer who writes `Circle{r: 1.0}`, as in Go, the compiler says that Gloss writes `Circle(r: 1.0)`. In Go such a brace makes the head of an `if` hard to read, since `if x == T { ... }` could start a value of the type `T`. In Gloss a `{` never goes on with an expression, and the difficulty does not exist.

## What a look costs

Most questions look at two or three tokens, and a few go along a row of names. Four go on to a closing bracket: `closer`, `opensBlock`, `casts` and `opensTypes`. Each token may then be looked at once for every bracket that it is in. In real files that is little. Nested deeply it is not: for a hundred thousand parentheses inside each other the work grows with the square of their number. The compiler's parser is made this way too, and has no limit on the depth.

A parser that has to read hostile input can prepare three of the answers in one pass over the list, with a stack of open brackets. At each opening bracket it notes where its partner is, whether a `;` stands anywhere inside, and whether one stands directly inside. That is enough for `opensBlock` and `casts`. `closer` counts round brackets alone and ends at a brace or a `;`, so it needs a second stack, which is emptied there. `opensTypes` cannot be prepared like this. It is asked again at every `<` after a name, and its search ends at the first token that no type has.

## What can be left out at first

The words `echo`, `clone`, `transmute` and `todo` are needed only for programs that have them, and [elements](operands.md#elements) likewise. `args` can wait until a program computes a length. The running program needs the rules for arrow functions, for blocks and objects, and the one for `match`.

What cannot wait is that each question is answered exactly. One that is nearly right reads most files, and changes the meaning of others.

## How to test your own

**The shapes of operators.** For every ordered pair of the operators, 22 times 22, read `a OP b OP c` and compare which of the two is on top. The table of levels says what is right. A wrong level shows only beside an operator that it changes places with. For `is`, put a type behind it.

**Against the compiler.** `gloss run ./grammar -tree FILE`, in `docs/internals`, prints a file's tree, with a line for each node and token. [The page on the grammar](../ref/grammar.md#how-to-test-your-own) has the form of the lines, and a command that makes sentences. Compare the lines from the function's block on. A file of the tree tests what people write. It says little about the switches.

**With one token changed.** Take a short function, leave out a token, double one, or put another in its place, and ask both parsers. Most of the results are errors, and both have to find one, at whatever place. That is where the questions of this page show their exact form.

The site's check does all of this with the pseudocode of these pages: the pairs, the functions of a part of the tree's files, sentences made at random, and functions with one or two tokens changed. When the pages were written it was run once on more: on all {{m exprs.bodies}} functions of the tree, {{m exprs.tokens}} tokens, and on three million changed ones. There was no difference left but those that [the page on statements](statements.md#what-the-compiler-reads-and-refuses) lists. Expect the same of yours: where the compiler takes a text and you refuse it, or the other way round, look there first.
