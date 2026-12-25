title: amd64 rules: late rules, and splitting loads
tab: amd64 rules: late
chapter: R.18
place: 6
need: Reference, made from the text of the rules. The rules that split loads are required if a comparison can load an operand.
search: The rewrite rules that the Gloss compiler applies to amd64 code after all others, for shifts and extensions, and the rules that split a comparison with memory into a load and a comparison.

These two sets undo in part what the rules of [[passes:lower]] have done, so they cannot be among them: the two would go on for ever. [General rules](rules-generic.md) says how to read them. The rules further up are tried first.

## Late rules

The pass [[passes:late lower]] applies these. From level 3 on, the machine has shifts that take the distance from any register; the older ones need it in `CX`. An extension goes if the upper bits are 0 already, which `zeroUpper32Bits` and the others know from the instruction that made the value. They look through phis and selections from a pair, up to three deep.

{{rules AMD64latelower | SAR(Q|L) SHL(Q|L) SHR(Q|L) MOVLQZX MOVWQZX MOVBQZX}}

## Splitting a load from a comparison

These are not applied to a whole function. Two passes choose a value and ask for its rule:

- [[passes:flagalloc]] has to compute a comparison again where its flags were lost. If the comparison loads from memory, that memory may have changed since. So the load is split off and stays in its place, and only the comparison is done again.
- [[passes:addressing modes]] makes a comparison with a memory operand that has an index. A load and a comparison are quicker than that, so it is split at once.

{{rules AMD64splitload | CMP(Q|L|W|B)load CMP(Q|L|W|B)constload}}

With an index:

{{rules AMD64splitload | CMP(Q|L|W|B)loadidx1 CMPQloadidx8 CMPLloadidx4 CMPWloadidx2 CMP(Q|L|W|B)constloadidx1 CMPQconstloadidx8 CMPLconstloadidx4 CMPWconstloadidx2}}
