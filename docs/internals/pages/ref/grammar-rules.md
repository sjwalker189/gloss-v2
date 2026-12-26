title: The rules of the grammar
tab: The grammar's rules
chapter: R.3
place: 2
search: Every rule and every set of tokens of the grammar of Gloss as its compiler parses it, in EBNF, with the kind of node that each makes, examples, and what is refused.
need: Required. Forms under a mark, such as `%base`, can be left out: [what can be left out](grammar.md#what-can-be-left-out).

This is the whole grammar, as it stands in `docs/internals/grammar/gloss.ebnf`. [The grammar](grammar.md#the-notation) explains the notation. In short: a rule with a kind after its name makes a node of that kind, `^Kind` makes one around all that the rule has read so far, `<L7>` asks [look-ahead rule 7](grammar-lookahead.md), and `<arm>` asks whether a [switch](grammar.md#switches) is on.

Each name is a link to its rule, each kind of node to [its row](node-kinds.md), and each token in capitals to [the table of tokens](tokens.md). Every example is read by the compiler's parser and by one that follows these rules, and both give the same tree. What stands as refused, both refuse.

## Sets of tokens

A **set** is a list of token kinds, and its name stands for one token of the list. The order inside a set means nothing.

{{grammar Sets of tokens}}

## Files

A file is one [[rule:SourceFile]]. Imports come before all other declarations.

{{grammar Files}}

## Foreign code

These forms are taken out of the text [[before the file is parsed => 1.11]].

{{grammar Foreign code}}

## Declarations

{{grammar Declarations}}

## Types

{{grammar Types}}

## Blocks and statements

{{grammar Blocks and statements}}

## Expressions

The order of the alternatives in [[rule:Atom]] is the order in which the parser tries them, and it matters more here than anywhere else.

{{grammar Expressions}}

## Match

{{grammar Match}}

## Patterns

{{grammar Patterns}}

## Elements

{{grammar Elements}}

