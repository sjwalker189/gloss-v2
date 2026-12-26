title: The lossless tree
tab: The lossless tree
chapter: 1.4
place: 1
need: Required. A tree without its spaces and comments is enough for a compiler alone; the formatter and the editor's tools need them.
search: The syntax tree that the parser of Gloss makes. Every token of the file is in it, spaces and comments too, so the file can be made again from the tree. The page gives the three lists in which the tree is stored, what is true of every tree, how it is walked, and the text form in which two trees are compared.

{{tree The tree of a line of the running program. A box is a node, with its kind at the top, and what stands in it in bold letters is a token. The spaces are in the tree too, and are left out of the figure.}}

The [[lexer]] gives a row of [[tokens]]: `total`, `+=`, `area`, `(`, `s`, `)`, `;`. The row does not say that `area(s)` is one thing and that `+=` has two sides. The parser finds that out, and has to write it down in a form that the later stages can use.

The form is a **syntax tree**. A **node** stands for a piece of the program: a function, a statement, an expression, a name. It has a [[kind => node kind]], which says what sort of piece it is, and **children**, the pieces that it consists of. A child is a node or a token. The node that has a child is its **parent**, and the one node without a parent, which stands for the whole file, is the **root**.

There are [105 kinds](../ref/node-kinds.md), and [[the grammar => R.3]] says which node is made of what. This page is about the container: how any such tree is stored. [The next one](builder.md) is about how it is built while the parser runs.

## Nothing is left out

Most compilers keep in their tree what matters to them, and forget the rest: the spaces, the comments, the parentheses, whether a list ended with a comma. This tree has every token of the file as a leaf, [[trivia]] too. It is **lossless**: write the texts of its tokens one after another, from left to right, and you have the file again, byte for byte. That holds for every input, one full of errors too.

So one tree serves all. The formatter moves spaces, and needs to know which comment belongs where. The editor's tools go from a place in the text to the node there. The checker passes the spaces over. And there is a test that needs no second parser: a tree that does not give the file back is wrong.

A lossless tree keeps more than a reader of the program would call its structure. In `(a)` there is a node for the parentheses, with three children. In `f(a, b,)` the commas are children, and so is the last one. A stage that is not interested asks for [[the parts by name => typed view]] and never sees them.

## Three lists

A tree could be made of objects with pointers. This one is made of three lists, and a pointer is a number, the place in a list.

{{check fields compiler/lib/cst/tree.gl Tree}}
| Field | Type | Meaning |
| --- | --- | --- |
| `src` | `string` | the text of the file |
| `tokens` | `List<syntax.Token>` | all [tokens](../lexer.md#the-token), trivia and `EOF` too, in the order of the text |
| `nodes` | `List<NodeData>` | all nodes, each after everything that is inside it |
| `children` | `List<Child>` | the children of all nodes. Those of one node stand together |
| `errors` | `List<SyntaxError>` | what is wrong with the syntax: messages, each with an offset. [[1.9]] is about them |
| `rootIndex` | `int` | the root, which is the last node |
| `semis` | `bool` | [whether the file is of today's Gloss](../lexer-after.md#which-kind-of-file-it-is), which ends its statements with `;`. [What gives a block its value](answers.md#the-tail) depends on it |

```layout 40 of=compiler/lib/cst/tree.gl:NodeData | A node. Its children are the entries `first` to `first` + `count` - 1 of the list of children.
1 kind : [one of the 105](../ref/node-kinds.md)
7 -
8 parent : the parent's place in `nodes`, or -1 for the root
8 first
8 count
4 start : the offset of its first byte in the text
4 end : the offset after its last byte
```

```layout 16 of=compiler/lib/cst/tree.gl:Child | An entry of the list of children.
1 isNode : whether it is a node, or a token
7 -
8 index : its place in `nodes`, or in `tokens`
```

Here is a small file, `const x = 2 * y;`, in these lists.

```tree-lists root=4 of=14,15 tokens=13 | The root is the node 4. Its two children are the entries 14 and 15, and the first of them is the node 3. A `·` is a space.
const x = 2 * y;
```

The list of errors is nearly in the order of the text, and a stage must not count on more. The parser adds an error when it finds it, and a missing `;` is reported at the end of the token before it, so it can come after an error that stands further on. Only if the lexer found something wrong too are its errors put behind those of the parser, and all sorted by the offset. The sort is a stable one.

The tokens are not repeated in the figure. There are thirteen, `EOF` the last of them, and the numbers after *token* are their places.

The names of the source are used here. Nothing depends on them, nor on the sizes: this tree stays in the memory of one program. What another version has to have in common with the compiler is what the next section says of the nodes, their order among it. Tables that the checker makes are [indexed by the number of a node](#walking).

**Which number a node gets.** Nodes are numbered in the order in which they are finished, and a node is finished after all that is inside it. So for any two nodes: if one is inside the other, the inner one has the smaller number, and if neither is, the one that stands earlier in the text has. This order is called *postorder*. It follows from the shape of the tree alone, so two parsers that agree on the shape agree on the numbers.

## What is true of every tree

These hold for the tree of every input, right or wrong. The site's check tests them on each source file of the tree and on twenty thousand pieces of them with a token left out, doubled or exchanged.

1. The last node is the root. Its kind is `SourceFile`, its parent is -1, and it covers the whole text, from 0 to its length.
2. Every other node is a child of exactly one node, and that is its `parent`, which has a larger number.
3. Every token is a child of exactly one node, but for `EOF`, which is no child at all. So the list of children has as many entries as there are nodes and tokens together, less two.
4. The children of a node are in the order of the text, and each begins where the one before it ends. With the first point: from left to right the leaves are the tokens in their order.
5. A node begins where its first child begins, and ends where its last child ends. A node without children is empty, and its `start` and `end` are the offset of the next token that is not trivia.
6. A node other than the root does not begin with trivia.
7. If the file has no error, a node other than the root does not end with trivia either, and none is empty.
8. A node of the kind `Error` holds tokens that the parser could not place. A file without errors has none.

The sixth and the seventh are about where the spaces go. In `2 * y` the space after the `2` is no part of the node for `2`. It belongs to the node around it, which holds both sides. So the text of a node is what a person would mark with the mouse, and an error that is reported at a node points at its first letter. A comment above a function is a child of the file, beside the function and not inside.

In a file with errors a node may end with trivia, because the parser looked for something after it that never came. An empty node stands for something that has to be there and is not. In `const = 1;` the name is missing and no node is empty. In `fn f(a,, b: int) {}` there is an empty `Param` between the commas:

```tree-dump | An empty node. It has the offset of the token that came in place of a parameter.
fn f(a,, b: int) {}
```

The list of tokens is the parser's, and not the lexer's as it was. The parser changes the kinds of some, and [cuts `>>` in two](../lexer-parser.md#splitting-a-closing-angle) where it closes two lists of type arguments. This moves the places of the tokens behind, so a place in the lexer's list is of no use with the tree. The texts still add up to the file.

## Walking

A stage that has a node wants its parts, its text, or the node around it. In the source a node is handed around as a pair, a pointer to the tree and the node's number, 16 bytes. Each question is an addition and a look into a list.

| Question | Answer |
| --- | --- |
| its children, in order | the entries `first` to `first` + `count` - 1 |
| its parent | `nodes[parent]`, or nothing if `parent` is -1 |
| its text | the bytes of `src` from `start` up to `end` |
| its first child of a kind | go through the children |
| its significant tokens | the children that are tokens and no trivia. Tokens of nodes inside it are not among them |
| whether two are the same node | the same tree and the same number |

There is no direct way from a child to the next one: a stage goes through the children of the parent. That is what nearly all of them do anyway.

The checker writes down what it finds out, the type of an expression for example. It does not write it into the node. It has a list beside the tree, and the number of the node is the place in the list. The tree never changes once the parser has returned it, so several stages, and several tasks, can read it at once.

A pass that needs every node, in any order, goes over the list of nodes from its start and does not walk. And because a parent stands after its children, one pass from the end to the start gives each node its depth, and one from the start to the end can add up something from the leaves to the root.

## The dump

To compare two trees they are written as text. This form is what every test of the next chapters uses.

{{dump tree area :: MatchArm :: FatArrow | MatchArm, FatArrow | The beginning of the dump of the first arm of `area`.}}

The rules are these:

- There is a line for each node and for each token that is not trivia, in the order in which one meets them from the root: a node, then its children one after another, each with all that is inside it.
- The line begins with two spaces for each node that it is inside of. The root has none.
- A node is `KIND START..END`, with the offsets as decimal numbers.
- A token is `KIND "TEXT"`, with the kind that it has in the tree. It has no offsets.
- `EOF` is not in the tree, and has no line. Each line ends with a line feed.

Trivia has no line, but it is not lost to the comparison: a comment that is in the wrong node moves the start or the end of a node, or stands between two children, where it does no harm. A test of the text, as above, finds the rest.

The text of a token is written so that it stays on one line. Go through it by characters:

- A `"` and a `\` get a `\` in front.
- A printable character stands for itself. These are the space of ASCII, and all characters whose category in Unicode 17.0.0 begins with L, M, N, P or S: letters, marks, numbers, punctuation and symbols. The category is the third field of a line of `UnicodeData.txt`; [a page of R.36](../ref/made-unicode.md#reading-the-files) says where the file is and how it is read. A library that knows an older Unicode writes some new characters as escapes: 17.0.0 has 4,803 more than 16.0.0.
- The seven control characters that have a letter are written with it: `\a` `\b` `\t` `\n` `\v` `\f` `\r`, for the bytes 7 to 13 in this order.
- Any other below 0x80 is `\x` and two hexadecimal digits.
- Any other character is `\u` and four digits if it is below 0x10000, and `\U` and eight if not.
- A byte that is part of no valid character is `\x` and its two digits.

The digits `a` to `f` are small letters.

{{check tree-quotes}}
| Token | In the dump |
| --- | --- |
| `"a\"b"` | `"\"a\\\"b\""` |
| the bytes `"\x09é"` | `"\"\té\""` |
| the bytes `"\x01\x7f"` | `"\"\x01\x7f\""` |
| the bytes `"\xc2\xa0\xe2\x80\x8b"` | `"\"\u00a0\u200b\""` |
| the bytes `"\xf3\xa0\x80\x81"` | `"\"\U000e0001\""` |
| the bytes `"\xffa"` | `"\"\xffa\""` |

## Cost

| The trees of the toolchain's own source | |
| --- | --- |
| files | {{m treebuild.files}}, with {{m treebuild.megabytes}} million bytes |
| tokens | {{m treebuild.tokens}}, {{m treebuild.trivia}} of 100 trivia |
| nodes | {{m treebuild.nodes}} |
| nodes with a single child | {{m treebuild.single}} of 100 |
| nodes on the longest way from a root to a leaf | {{m treebuild.depth}} |
| memory for a byte of source | {{m treebuild.tokenBytes}} bytes of tokens, {{m treebuild.nodeBytes}} of nodes, {{m treebuild.childBytes}} of children: {{m treebuild.allBytes}} together |

That is small beside what the checker makes, and the trees of all files of a package are in memory at once. Nearly half of the nodes have a single child. These are the names and the literals, such as `NameExpr` around an `Ident`. They could be left out, and then each stage would have to be ready for a token where an expression may stand.

## Why lists and not objects

- **An object for each node, with pointers to its children.** It is the usual way, and takes no plan. Each node is then a piece of memory of its own, and there are millions. The three lists are three pieces for a file, and none of their entries holds a pointer that the garbage collector has to follow. Numbers of nodes also make the tables of the checker into plain lists.
- **Lengths in place of offsets.** If a node knew only how long it is, a part of an old tree could be used again after an edit, wherever it has moved to, and some editors do that. The start of a node then has to be added up on the way from the root. Gloss parses the whole file again at each edit, so an offset can stand in each node.
- **A second tree without the spaces.** The compiler had to build it, and the two could disagree. [[1.10]] shows what stands in its place.

## What to leave out at first

The dump and the text of the tree come first, for they are the tests. `lineEnded` and `semis` are for [files of older Gloss](../lexer-after.md#files-of-older-gloss): without them take every file for one of today's. A compiler that will never format or edit could drop trivia here, and gets a third fewer tokens. It loses the test of the text.

## How to test your own

You can test the container before you have a parser, with a tree that you make by hand; [the next page](builder.md#how-to-test-your-own) goes on from there. For any tree check the eight points above, and put the texts of the tokens together. Write the check as a function, and leave it in: it is cheap, and each later mistake of the parser that loses or doubles a token is found at the file where it first happens.
