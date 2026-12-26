title: Passes and their order
tab: SSA passes
chapter: R.19
need: Reference. The tables are made from the source each time the site is; what a pass does is written by hand.
search: The passes that the Gloss compiler runs over a function in SSA form, in their order, with the function that does each, whether it is required, what it must come after, and what it does. A second table has every rule of order with its reason.

A function in [[SSA]] form goes through these passes from the first to the last. Each works on the whole function, and leaves it valid for the next.

A pass is **required** if a correct program would not compile, or not run, without it. These are the ones that run with `-N`, the flag that turns optimization off. The **optional** ones make the code faster or smaller. Three are off, because they serve experiments that Gloss does not use.

`deadcode_`, `opt_`, `cse` and `copyelim_` are each there more than once. A pass leaves work for them behind, and the next one is quicker, or finds more, when it is done first.

{{table passes}}

## The rules of order

The list above is the order. The compiler also has these rules, and checks the list against them when it starts, so that someone who moves a pass learns what it was there for. A rule names the pass that has to come first.

{{table pass-order}}
