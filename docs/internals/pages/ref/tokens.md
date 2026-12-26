title: Tokens and keywords
tab: All token kinds
chapter: R.1
need: Reference. The table is made from the source each time the site is.
search: The table of all token kinds of Gloss, made from the compiler's source. For each kind it gives the spelling, whether the word may also be a name, and whether the lexer or the parser gives it to a token.

A token has a kind, one of those below. The table is in the order of the compiler's list, whose comments are the headings, and the number is what a token holds for its kind. [Every token kind](../lexer-kinds.md) explains them, with a sample of each.

A kind with a spelling is always written that way. One without is a class of texts, such as `Ident`, or belongs to a place, such as the `>` that ends an opening tag. *May be a name* is said of a word that a program can also use as the name of a field, a member or a parameter; [names](../lexer-names.md#names-after-a-dot) has the rule. *Given by the parser* means that the lexer gives the text another kind, and the parser changes it where the grammar says so.

{{table tokens}}
