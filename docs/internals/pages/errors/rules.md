title: Every rule, and what it says
tab: Rules for errors
chapter: 1.9
place: 3
need: Required for the same errors as the compiler's. What stands under a message about another language or older Gloss can be left out.
search: The rules of the Gloss parser for files with mistakes, in the notation of the grammar with a few words more. Each rule says which message is given at which token, what is skipped, and what is read next, with samples and the errors the compiler gives for them. The end of the page says how to test a parser's errors.

```errors edit | A function without its parameters and its result. One rule reads it, takes the body all the same, and says one thing.
- fn area(s: Shape) f64 {
+ fn area {
```

[The grammar](../ref/grammar.md) says what a right file is. It leaves open what a parser does when a rule does not fit, and that is most of what decides which errors come out. These rules fill the gap. They are the rules of the grammar that say something, or that go on in a way of their own.

**A rule that is not on this page is read as [the grammar](../ref/grammar-rules.md) has it.** A rule that is on this page takes the place of the one with its name there. The names in a rule are links, and a name in plain ink leads to the other pages.

## The notation

It is [the notation of the grammar](../ref/grammar.md#the-notation), with these words more. The acts `say`, `skip` and `say after` are those of [the first page](reporting.md#the-token-here).

| Written | Meaning |
|---|---|
| `say "M"` | say M at the token here |
| `say after "M"` | say it at the end of the token read last |
| `skip "M"` | say M, and put the token here into a new node `Error` |
| `turn IDENT` | the token here gets the kind `Ident`. It is not read yet |
| `{ X } to C` | read X again and again, until a C or `EOF` is here |
| `stuck "M"` | in such a loop: if nothing has been read since this turn began, `skip "M"`. The turn is that of the innermost loop, and the first half of a [token that is cut](../ref/grammar.md#tokens-that-are-cut-in-two) counts as read |
| `stuck "M" again` | the same, and if so the next turn begins at once |
| `stop` | the loop ends |
| `X ** "," to C stuck "M"` | short for `{ X stuck "M" ( "," \| stop ) } to C` |
| `set S` | the switch S is on from here |
| `ANY` | the token here, whatever it is. At the end of the file nothing |

**A token written with its spelling**, like `","` or `")"`, is read by [`want`](reporting.md#the-token-here): if it is not here, that is said, and the parser goes on. This holds for the rules of the other pages too. Tokens written as a kind or a set, such as `IDENT` or `Word`, have no spelling that `want` could name. Where one may be missing, the rule has the words.

### Which alternative

An alternative is chosen as in [the grammar](../ref/grammar.md#the-first-that-can-start), by the answers yes, no and not yet. These are the answers of the parts that are new:

| Part | Can it start here? |
|---|---|
| `say`, `say after`, `skip`, `turn` | yes, whatever is here |
| `ANY` | yes, but no at the end of the file |
| `lastModifier`, `pastRest` | yes |
| `stuck`, `stop`, `set S` | not yet: the parts after it decide |
| `{ X } to C` | as `{ X }`: yes if X says yes, else not yet |

So an alternative that says something stands last, and is taken when no other is. In `( "," | stop )` the second is taken at every token but a comma, since nothing in it says no.

The grammar has it that a question in the middle of a rule, after a token, is a demand. In these rules none is ever answered otherwise than it wants: where it might be, the rule has an alternative for that. A program can stop with a message of its own if it happens.

This is how the parser comes through the function in the figure, by the rules `FnDecl` and `fnRest` [below](#declarations):

| Part | The token here | What happens |
|---|---|---|
| `modifiers` | `fn` | it is no modifier and no `@`: nothing is read |
| `( "fn" \| ... )` | `fn` | the first alternative can start: read |
| `fnName` | `area` | read |
| `[ GenericParams ]` | `{` | needs a `<`, so it is passed over |
| `( ParamList \| say ... )` | `{` | `ParamList` needs a `(`. The second can always start: `` expected `(` `` is said, and nothing is read |
| `[ &("-" ">") ... ]` | `{` | passed over |
| `[ &(TypeStart) Type ]` | `{` | passed over |
| `[ &("{") body+( Block ) ]` | `{` | the question is answered yes, so the block is read |

### Switches and questions

`arm+( X )` and the other [switches of the grammar](../ref/grammar.md#switches) work as there. Some switches that the grammar sets are not set here. They change nothing.

| Written | Meaning |
|---|---|
| `<L7>` | [look-ahead rule 7](../ref/grammar-lookahead.md) says yes. The words of these rules hold for broken files too |
| `<bad>` | `atBad` of [the first page](reporting.md#the-token-here): the token here is an `Error` with a message of the lexer |
| `<group>` | no token has been read since the last `set group` |
| `<declared>` | a declaration that is no import has been read |
| `<unclosed>` | [a `}` is missing above](going-on.md#a-brace-that-is-missing-above) |
| `<last X>` | what look-ahead rule 2 steps over ends with a modifier that is X, and not with an attribute |
| `<attributes>` | what rule 2 steps over has an attribute in it |
| `body+( X )` | X is read as the body of a function: see [a brace that is missing above](going-on.md#a-brace-that-is-missing-above), which also says what is saved, and when `unclosed` goes off. The function's name is the token that `fnName` read in the same `fnRest`, and it has none if `fnName` said something. Keep it in a variable of that rule, since a default value can have a whole function in it, `fn f(a: int = {fn k() {}; 1}) { }` |
| `tag+( X )`, `label+( X )`, `name+( X )` | the text of the token here is kept while X is read, on a stack for each of the three. Nothing takes the stacks away in a function inside |

A message can have holes. ‹here› is the text of the token here, ‹last› that of the token read last, ‹tag› and ‹name› what `tag+` and `name+` keep. The holes ‹next›, ‹body› and ‹line› belong to [the missing brace](going-on.md#a-brace-that-is-missing-above): G, NAME and N there.

### Two rules in words

`lastModifier` reads the modifiers and attributes before a field that is named by the last modifier, as in `pub mut: bool`, and then that name:

```pseudo | lastModifier
left <- how many tokens look-ahead
        rule 2 steps over from here
while left > 1:
    if the token here is an '@':
        left -= how many tokens rule 2
                counts for this attribute
        read a DeclAttribute
    else:
        left -= 1
        read the token here
read the token here as an IDENT
```

`pastRest` reads what stands behind the name of a rest, as in `[a, ...b(c), d]`:

```pseudo | pastRest. The depth may fall below 0.
depth <- 0
until EOF, or depth = 0 and
        a ',' or a ']' is here:
    if a '(' or a '[' is here:
        depth += 1
    else if a ')' or a ']' is here:
        depth -= 1
    read the token here
```

### The samples

Under a rule stand files that show what it says. Below each is all that the compiler's parser says of it, with line and column, in the order of its list. A ⏎ is a line break. Together the samples show every message on this page that can be seen.

## Sets of tokens

{{errors-rules Sets of tokens}}

## Files

Imports come first. One that comes later is read, for its errors, and put into an `Error` node.

{{errors-rules Files}}

## Declarations

A declaration is chosen by its keyword, which may stand behind modifiers and attributes, by look-ahead rule 2. Then the modifiers are read, and the next token is taken for that keyword without a look: `ANY`. It is another token only if an attribute has a mistake in it, for then the rule and the reading do not agree on where the attribute ends.

{{errors-rules Declarations}}

## Types

{{errors-rules Types}}

## Blocks and statements

{{errors-rules Blocks and statements}}

## Expressions

{{errors-rules Expressions}}

## Match and patterns

{{errors-rules Match and patterns}}

## Elements

These are needed only for programs with [elements](../lexer-elements.md).

{{errors-rules Elements}}

## What can be left out

The rules for forms that Gloss does not have are there for their messages: `LateImport`, `OldLiteral`, `OldSpawn`, `OldRange`, `ConstApart`, `VarApart`, `SwitchStmt`, `SwitchExpr`, `ElementAfterWord`, the `->` of `fnRest`, the `move` of `typeSpec`. So are the older forms of the grammar that have [the mark `%refused`](../ref/grammar.md#what-can-be-left-out). `SelectStmt`, `ChanType` and what else is under `%base` you need only to compile the runtime.

If you leave a form out, a file that has it gets other errors, and all others get the same.

## Testing your own

`glossc parse FILE ...` prints what the compiler's parser says, `FILE:LINE:COLUMN: MESSAGE`, in the order of its list. It prints nothing for a good file. `glossc` is in `pkg/tool/` under the name of the machine. It does not [rewrite foreign code](foreign.md) before, so leave files with `foreign` and `export fn` out.

```run | The two mistakes of this small file, as the compiler's parser reports them.
printf 'fn f {\n\ta(1;\n}\n' >x.gl
"$T/glossc" parse x.gl || true
```

```output
x.gl:1:6: expected `(`
x.gl:2:5: expected `)`
```

Compare in this order, and look at the first difference only:

1. **The samples above.** Each is a line or two, and names the rule that is wrong.
2. **Good files.** Every file of the Gloss tree but those named `_err.gl` has an empty list. This finds rules that say too much.
3. **Files cut short.** Take a file of a hundred lines and cut it at each token. This tests every rule at `EOF`, and finds loops that do not end.
4. **One token changed.** Leave a token out, double it, exchange it with the next, or put any other in its place. Do it with each of the [examples of the grammar](../ref/grammar-rules.md), at each token, with each kind of token. These texts are short, so a difference is seen at once.
5. **A few random tokens** between the braces of a function, a struct, a match, an element. This finds the combinations that nobody thinks of.
6. **The tree.** For each text of 3 to 5, put the texts of its leaves together. It must be the text that went in.

When two long files differ, take pieces out for as long as the two still differ. What is left is seldom longer than ten tokens.

Leave out a text if the compiler takes it for [older Gloss](going-on.md#words-of-other-languages-and-of-older-gloss). To avoid it, put a few lines such as `const a = 1;` before each.

The site does the same. `gloss run ./grammar -recovery -full` in `docs/internals` has a parser that has no rules but the ones on this page and in the grammar. It gave the same errors and the same trees as the compiler's for {{m errors.texts}} broken texts and {{m errors.right}} right ones, made in the ways above ({{m errors.commit}}, {{m errors.date}}). A small part of that is in the site's check. To see whether it notices a mistake, 799 wrong versions of these rules were tried once, each with one word changed or one part left out. It noticed all of them.
