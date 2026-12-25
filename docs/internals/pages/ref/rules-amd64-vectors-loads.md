title: amd64 rules: loads inside vector instructions
tab: amd64 rules: vector loads
chapter: R.18
place: 10
need: Not needed. No program makes the operations of these rules.
search: The rewrite rules of the Gloss compiler that move a load into a vector instruction of amd64. They serve an experiment that is off, so nothing applies them.

The last operand of most vector instructions can be in memory. Each has a rule that moves a load into it, if `canMergeLoad` says that nothing else needs what is loaded and nothing is stored between. [Vectors, masks, loads and stores](rules-amd64-vectors.md) says why nothing applies them, and [General rules](rules-generic.md) how to read them.

## The rules

They stand in the order of their file, which has the instructions without a constant first, and then those with one.

{{rules simdAMD64 | * :: (VAESDECLAST128 x l:(VMOVDQUload128 :: $}}
