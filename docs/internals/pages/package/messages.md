title: One mistake, one message
tab: Messages of the checker
chapter: 2.6
place: 2
need: Required. Without the first half a single mistake gives a page of messages. The marks of a message matter to editors.
search: How the Gloss checker keeps one mistake from being reported many times, with the type Invalid and the ways to say something that are silent in some cases. Then the record of a diagnostic with its marks, how the messages are sorted and made one line, and three questions that are easily asked wrongly.

`fn f(a: NoSuch) { g(a + 1); }` has one mistake, and could give three messages: there is no `NoSuch`, `a` cannot be added to, and `g` wants something else. A checker that reports all three is no help. The rule is:

**Whoever finds a mistake says so, and gives what is wrong the type `Invalid`. Whoever meets a value of the type `Invalid` says nothing, and gives its own result this type too.**

`Invalid` is one record, a [[basic type => 2.1]] that is in no program. It fits everywhere, so no test of it fails. The rule is simple, and each function of [the checker](passes.md) has to keep it.

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `fn g(n: int) {} fn f(a: NoSuch) { g(a + 1); }` | `a.gl:1:25: undefined: NoSuch` |
| `kit` | `fn f(a: NoSuch) { a.b; }` | `a.gl:1:9: undefined: NoSuch` |

The simplest place to keep the rule is where a name, a field or a call becomes an operand: if its type is `Invalid`, the operand is invalid as well, and no operator, call or statement looks at it any more.

The rule covers the tree too. The parser has reported a missing expression, so whoever finds [that a part is not there](../tree/views.md#how-a-part-is-found) says nothing.

Some pieces of a program are looked at twice, a pattern once as a pattern and once as a type. They would be reported twice. The functions for such pieces use another way to say something, which is silent if the *last* message has the same place and the same text. It looks at no earlier one. The pieces are the types and values that an arm of a `match` is tested with, type arguments against their constraints, a number that is too large, and a `nil` without a type.

```pseudo | The two ways to say something of a node of the file f.
say(f, node, text):
    append (the place of node in f, text)
        to said

sayOnce(f, node, text):
    p <- the place of node in f
    if said is empty, or its last entry
            has another place than p or
            another text:
        append (p, text) to said
```

Three things more keep a message out of the list:

- `N is a reserved word, and cannot name a variable, ...` is left out if any *error* has the same place, however long ago it was said.
- `N is deprecated: ...` is left out if another warning of this sort has the same place.
- Some expressions are looked at only to learn their type, before their turn. What is said meanwhile is taken off the list again.

The place is the file's name, the line and the column of the node's first byte. Lines and columns count from 1, and a column counts bytes. [The way from an offset to a column](../errors/foreign.md#back-to-the-column) goes through what the rewriting of foreign code has added.

## What a message is

{{check fields compiler/lib/check/check.gl Diagnostic}}
| Field | Type | What it means |
| --- | --- | --- |
| `pos` | `types.Pos` | the place. A message about the whole package has an empty one, and it is printed as `-` |
| `msg` | `string` | the text |
| `warning` | `bool` | the package compiles all the same |
| `deprecated` | `bool = false` | it is about the use of a deprecated name. An editor strikes the name out |
| `ownOnly` | `bool = false` | only who may change this package can do something about it. [The compiler leaves it out](../tree/front.md#what-is-printed) for a package that belongs to somebody else |

Everything is an error but six messages: an `unsafe` block without need, a name that hides a package, a method that is nearly one of those the library looks for, the use of a deprecated name, and two about the names of the language. [The reference page](../ref/check-steps.md#the-six-warnings) has a file and the marks for each.

No message stops the checker, and there is no limit on their number.

### Sorted, and on one line

```pseudo | Step 26. The sort is stable: two entries that are equal by this order stay as they were.
sort said, by
    first: the file's name, byte by byte
    then: the line
    then: the column
for each entry of said:
    if its text has a line feed in it:
        cut the text at white space, and
            join the pieces with one
            space between each two
```

White space is here what has Unicode's property `White_Space`, and that is more than the six bytes that [the lexer](../lexer-loop.md) knows: also U+0085, U+00A0, U+1680, U+2000 to U+200A, U+2028, U+2029, U+202F, U+205F and U+3000.

An entry without a place has the empty name and the line 0, and so comes first. A text gets a line feed in it when it quotes a piece of the program that goes over several lines. Then each run of white space becomes one space, also the runs that were in no line's end:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `fn g(a: int) string { "" }\nfn f() int { g(\n    1  +  2) }` | `a.gl:2:14: cannot use g( 1 + 2) (value of type string) as int value in return statement` |

## Three questions that are easily asked wrongly

**Was there an error?** Step 24 looks for cycles only if all is well. A warning is something that was said, but no error, and must not hide a cycle:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `var a: int = f(); fn f() int { a }` | `a.gl:1:5: initialization cycle: the value of a uses a itself, which is not set until it has its value: give it that value in fn init()` |
| `kit` | `var a: int = f(); fn f() int { a } struct S {} impl S { pub fn String(self) string { "" } }` | `a.gl:1:5: initialization cycle: the value of a uses a itself, which is not set until it has its value: give it that value in fn init()` `a.gl:1:64: warning: String is not the method fmt and ${} call: that is string (a method is found by the name it is declared with)` |

**What is a main function?** Step 25 asks whether there is a function of this name. That it has parameters or a result is asked in step 12, when its signature is worked out. Nobody gives `main` an argument, and it would find in it whatever was in the register:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `main` | `var main = 1;` | `a.gl:1:1: function main is undeclared in the main package` |
| `main` | `fn main(a: int) int { a }` | `a.gl:1:4: fn main is where the program starts, with nothing to give it and nothing to take from it: it has no parameters and no result (os.args of std.os has the command line, and os.exit ends the program with a status)` |

**What is declared as `_`?** Nothing, but it has to be right. `enter` puts such a declaration on a list. A type of this name is worked out in step 8, after the others, and a function or a value is looked at in step 14:

{{check package-says}}
| Package | Files | All that is said |
| --- | --- | --- |
| `kit` | `fn _() { noSuch; } struct _ { a: NoSuch }` | `a.gl:1:10: undefined: noSuch` `a.gl:1:34: undefined: NoSuch` |
| `kit` | `var _: NoSuch = 1;` | `a.gl:1:8: undefined: NoSuch` |

Code that was made by a program has functions `_` whose body is right only as long as some constants keep their values.
