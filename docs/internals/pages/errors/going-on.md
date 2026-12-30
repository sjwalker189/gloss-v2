title: Going on after a mistake
tab: Error recovery
chapter: 1.9
place: 2
need: Required, but for the messages about other languages and older Gloss, which are optional.
search: How the Gloss parser finds its way back after a syntax error. It covers closing tokens that no rule takes, lists that end and lists that skip, why every loop moves, the next declaration, a brace that is missing above, the messages for habits of other languages, files of older Gloss, and how many errors one mistake gives.

```errors edit | The `}` that ends the function `area` is taken out. The parser could read `main` as a function inside of `area`, and would find the mistake at the end of the file. It finds it at the first line that shows it.
- 	}
- }
-
- fn main() {
+ 	}
+
+ fn main() {
```

[A token that is missing](reporting.md#the-token-here) is no trouble. The parser says so, and goes on as if it had been there. The trouble starts with a token that is in the way. If the parser waits for the one it wants, it takes too much. If it goes on at once, the next rule meets the same token, and wants something else.

This is [[recovery]], and there is no single answer to it. There are five rules, and each belongs to a place in the grammar where the parser may know something about what comes.

## A rule that finds nothing says so once

Three rules can start with many tokens: an expression, a type and a pattern. If the token here starts none of them, something has to be done with it. The question is whether it may belong to somebody further out.

In `f(a, )`, `x = ;` or `if a == {` the operand is missing, and the `)`, the `;` or the `{` are right. In `x = / 2;` the `/` is wrong. So these rules have a list of the tokens that they leave alone, because each ends something:

{{check errors-parts}}
| Set | Tokens |
|---|---|
| `Closer` | `)`, `]`, `}`, `,`, `;`, `:`, `=>`, `EOF` |

```pseudo | No operand starts here. Patterns do the same, with their own message.
if the token here is in Closer:
    say("expected an expression")
else:
    skip("expected an expression")
```

After the skip the parser goes on as if an operand had been read. It does not look for another, though one may well stand there: `x = / 2;` gives `expected an expression` at the `/`, and then the list of statements misses a `;` before the `2`. Then `2` is read as a statement of its own. What can follow an operand is read, though. So `x = / (2);` gives one error, since the `(2)` is taken for the arguments of a call.

A type is more careful. It never skips. After `x:` a wrong token is so often the start of the next thing that it is left where it is, whatever it is.

## A list ends at the first gap

Arguments, parameters, elements of a list and fields of an object are entries with commas between them. All are read by one loop. The *closer* is the token that ends the list, `)`, `]`, `}`, or for type arguments one that starts with `>`.

```pseudo | Entries with commas between. `what` is a message for each sort of list.
until the token here is the closer
        or EOF:
    before <- the token here
    read an entry
    if the token here is still `before`:
        skip(what)
    if the token here is a ',':
        read it
    else:
        leave the loop
want(closer)
```

Two entries without a comma end the list. In `f(a b)` the parser does not know whether a comma is missing or a `)`. It takes the second for granted. So `b` is the start of a new statement, and the `)` after it is a token that no statement starts with. That makes three errors, where a parser that supposed a comma would have made one. In exchange, a missing `)` mostly costs only one, as [the first figure of this chapter](reporting.md) shows. A half-written call has no `)` yet, and the lines below it are to stay what they are.

This works when what follows cannot be a part of the list. If a comma follows, the list takes it for its own and goes on. If the list was empty, the token behind it is read as its first entry. The running program has ten `)`, and this is what comes of taking out each in its turn:

{{check errors-counts )}}
| Errors | Files |
|---|---|
| 1 | 7 |
| 3 | 2 |
| 4 | 1 |

Three errors come from the two variants, `Circle(r: f64` and `Rect(w: f64, h: f64`, behind which a comma stands. Four come from `fn main( {`.

The members of a struct, an enum, an interface and an `impl` block are lists of another sort. Each member starts with something that can be recognized, and stands on a line of its own. So the loop does not end at a missing separator:

```pseudo | Members of a type.
until the token here is a '}' or EOF:
    if it is a ';': read it, next turn
    before <- the token here
    read a member
    if the token here is still `before`:
        skip(what)
    if the token here is a ';' or a ',':
        read it
    else if it is neither '}' nor EOF, and
            the token read last is no '}':
        sayAfter("expected `,` or `;`")
want('}')
```

Two more lists go the same way. In both, if a turn has read nothing, the next one begins at once after the skip, and asks for no separator.

| List | Separator | If it is missing |
|---|---|---|
| statements | `;` | say after `` expected `;` after the statement `` |
| arms of a match | `,` | say `` expected `,` after the match arm `` |

A `;` between two arms gives that error, and the next turn reads the `;`.

## Every loop moves

`before` in these loops is a safety net. A rule may read nothing, since an operand leaves a closer alone. The loop would then come to the same token for ever.

In `f(;)` the argument says `expected an expression` and reads nothing. The `;` is no `)`, so the loop goes on. But nothing was read in this turn, so the loop itself skips the `;`. This is the one place where a closer is taken that may have been somebody's: in `f( }` it is the `}` of the function around it, and a second error follows at the end of the file.

The loop's message is hardly ever seen. The entry has said something at the same place, and [the second message at a place is dropped](reporting.md#one-error-at-a-place). What counts is the skip.

Only loops need this. A rule that calls another goes on to its own end whether or not something was read, and each rule has an end. So a parser whose loops all move comes to an end too. While you write one, let each loop count the tokens read in a turn, and stop with a message of your own at 0.

## The next declaration

At the top of a file only a declaration can stand, and most of them start with a word that starts nothing else there. So here the parser can look for the next one:

{{check errors-parts}}
| Set | Tokens |
|---|---|
| `StartsDeclaration` | `Modifier`, `import`, `fn`, `struct`, `enum`, `interface`, `type`, `const`, `var`, `@` |

`Modifier` is a [set of the grammar](../ref/grammar-rules.md): `pub`, `mut`, `extern`, `foreign` and `opaque`.

```pseudo | No declaration starts here.
say("expected a declaration")
into one new node Error:
    read the token here
    until EOF or a token of
            StartsDeclaration is here:
        read the token here
```

```errors edit | `enum` is misspelt, so nothing is known of the braces, and all is passed over up to the next `fn`. The names that it would have declared are missing, and the checker says so where they are used.
- enum Shape {
+ enm Shape {
```

Nothing counts braces on the way. A `fn` or a `var` inside of what is passed over is taken for the next declaration. `impl` is not in the set, since it is a name to the lexer: an `impl` block after such a mistake is passed over too, up to its first method. That method is then read as a function of the file.

If the first token is one of the set, as in `pub 1 fn f() {}`, it is passed over all the same. That is why the block reads one token before it looks.

## A brace that is missing above

Inside of a function a list of statements goes on until its `}`. If that is missing, the next functions would be statements of the first, for the parser does read a function within a function, to be able to say that Gloss has none. The only error would be at the end of the file.

Almost all source is laid out so that a function of the file begins at the left margin, and nothing inside of a function does. So the list of statements asks before each statement:

```pseudo | Three values, kept while a body is read. A function's body, a block, and the question of the list of statements before each statement.
name <- "";  place <- 0
unclosed <- off

body(n, reading a function named n):
    save name and place
    name <- n, or "" if none was found
    place <- where the token here starts
    unclosed <- off
    block()
    unclosed <- off
    put name and place back

block():
    if the token here is no '{':
        say("expected `{`")
        return
    read it
    statements()
    if unclosed is off or a '}' is here:
        want('}')

before a statement, in statements():
    if name is not "", and
       the token here is `fn` or `pub`,
       and it is the first byte of the
       file or a line feed is right
       before it:
        if unclosed is off:
            unclosed <- on
            say("fn G declared inside
                the body of NAME (line
                N): is a } missing
                above?")
        end this list of statements
```

The message is one line. G is the text of the token after the `fn`. After a `pub` it is empty, and the message starts with `fn` and two spaces. NAME is `name`, and N the line of `place`, which is that of the body's `{`.

The body of an arrow function, or of `fn(a: int) { }` as a value, is read by `block` alone, and leaves the three as they are. In a function without a name, `fn () {`, nothing is asked.

Each block around finds the same `fn` before its next statement, and ends too. So all of them end at this one token, up to the body of the function, and none says that its `}` is missing. The `fn` is then read as what it is, a declaration of the file. If the function was a method, that is as a method of the same `impl`.

What ends in this way is still a statement or a declaration that wants its `;`. If the last token that was read is no `}`, each level asks for one behind that token, as in [the last row of the table](reporting.md#one-error-at-a-place) on the first page. In the figure at the top of this page a `}` stands last, and there is one error.

This depends on the layout of the source, which is otherwise never looked at. It is right only because it is asked when something is wrong anyway: a function in a function is refused by the checker, with or without it.

It does not help with the methods of an `impl`, which are indented. The next method is then read as a function inside the one that is open. The `}` that was meant for the `impl` ends that method, and what follows at the left margin is read as more methods. The mistake is said at the first token that starts none, or at the end of the file:

```errors | The `}` of `name` is missing. Each line is read as something that Gloss has, up to the end of the file.
impl Shape {
	fn name() {
		fmt.println("shape");

	fn corners() int { 4 }
}

fn main() {}
```

## Words of other languages, and of older Gloss

Some mistakes are not slips. Who comes from another language writes `x := 1`, and it is of no help to be told that a `;` is missing after `x`. For these the parser has rules that read the foreign form and say what Gloss has in its place. They are the reason why it reads `a -> b` after the parameters of a function, or `T{a: 1}`.

{{check diagnostics}}
| What is written | What the parser says |
|---|---|
| `x := 1;` | `Gloss declares names with val or var` |
| `fn f() -> int { 1 }` | `Gloss writes a function's result type after its parameters, without ->` |
| `val p = T{a: 1};` | `Gloss has no composite literals` |
| `for i := range 3 {}` | `Gloss writes a range loop as for x in xs, not with range` |
| `spawn f();` | `Gloss has no spawn expression` |
| `val (a, b) = f();` | `a tuple is taken apart without the parentheses` |
| `val Some(x) = f();` | `val takes apart a tuple or a list, which always match` |
| `a, b++;` | `++ changes one place` |
| `struct S {} val a = 1;` | `val belongs to a function` |

The rules that say these things are among [the others](rules.md), at the place where the form is met. All are optional. Without them the same text gives an error too, only a less helpful one. If you leave them out, leave out the whole alternative, and not only its message.

The other forms that no program may have any more, such as `switch`, are read without a word, and become ordinary nodes. The [[checker => 2.6]] refuses them, one message for a node, and [the list of diagnostics](../ref/diagnostics.md) has the texts. A parser that does not know them is as good.

A file of older Gloss, which ends its statements with line breaks, would get an error for each line. The parser asks [which kind of file it has](../lexer-after.md#files-of-older-gloss) before it reads the first token. If it is an older one, the compiler has one message for it, at [the first bare line](../lexer-after.md#where-the-first-bare-line-is): `this file ends its statements with line breaks: Gloss ends them with ; (glosstool semis -w adds them)`. The compiler's parser then reads the file by the older rules, which this guide leaves out. A rebuild can say this one thing, give an empty tree, and be done.

This matters for broken files of today's too. The question is answered by counting lines, and in a very short file a single `;` that is missing can turn the answer:

{{check errors-older}}
| File | Taken for |
|---|---|
| the bytes `fn f() {\n a()\n b();\n}\n` | today's: one line ends with a `;`, one is bare |
| the bytes `fn f() {\n a()\n b()\n}\n` | older: a line is bare, and none ends with a `;` |
| the bytes `fn f() { a() b(); }\n` | today's: no line is bare |

## How many errors a mistake gives

Take the running program, and put a space in the place of one of its 112 tokens, each in its turn. This is what the parser says of the 112 files:

{{check errors-counts}}
| Errors | Files |
|---|---|
| none | 24 |
| 1 | 37 |
| 2 | 12 |
| 3 | 15 |
| 4 | 6 |
| 5 | 7 |
| 6 | 4 |
| 7 | 3 |
| 9 | 2 |
| 10 | 2 |

The 24 without an error are still of the grammar. Without the `:` in `r: f64` the file has a parameter in the older form, which the checker refuses. The two with ten errors are the worst case that is common: the `(` after the name of a variant.

```errors edit | One `(` is missing. The member ends after `Rect`, and nothing that follows starts a member until the next capital letter.
- Rect(w: f64, h: f64)
+ Rect w: f64, h: f64)
```

Here the parser would do better to pass over everything up to the end of the line. It does not. In a list of members each token that starts none is skipped alone, with its own error.

## What it costs

A correct file pays nothing for all this but a comparison in each turn of a loop, and in a function a look at whether `fn` or `pub` stands here. The look-ahead rules cost more, and a broken file can make them costly. [Rules 18, 19 and 20](../ref/grammar-lookahead.md) look for a closing bracket, and if it is missing they go to the end of the file. A row of *n* opening brackets asks *n* times. So a file of *n* brackets takes time in the square of *n*, which nobody writes, though a tool that makes files at random will.

Whatever a rule looks through, go from one token to the next. A procedure that finds the *k*th token by counting from the token here, each time anew, makes one look at an object of *n* tokens cost the square of *n*, also when nothing is wrong. The compiler's rule 20 was once written so, and an object with 8,000 entries took 3 seconds. Now it takes {{m errors.object}} ({{m errors.commit}}, {{m errors.date}}).

The other limit is depth. Each bracket is a call of some functions within each other, and a file with very many of them needs a deep stack. Gloss's stacks grow. In a language where they do not, count the depth, and refuse a file with more than some thousands.

## What else could be done

- **Skip to a safe token.** Many parsers pass over everything up to the next `;` or `}` after each error, and say nothing on the way. That gives fewer errors and loses more of the file. For an editor the lost part is what counts, since it is where the person is typing.
- **Close at a word that starts a statement.** In `f(a, return 1;` the `return` could end the arguments. Gloss's `return`, `if` and `match` can be names or values, so the word proves less than elsewhere.
- **Use the layout everywhere.** Indentation says much about what somebody meant. Gloss uses one bit of it, for the one mistake that otherwise spoils the rest of the file.
