title: amd64 rules: loads and stores
tab: amd64 rules: memory
chapter: R.18
place: 5
need: Reference, made from the text of the rules. All of them are optional.
search: The rewrite rules of the Gloss compiler that move offsets and symbols into the loads and stores of amd64, join a load, an operation and a store into one instruction, and store constants and flags.

Any instruction that reads or writes memory takes an address with an offset of 32 bits and a symbol, the variable it belongs to. So for each there is one rule that takes in an `ADDQconst` and one that takes in a `LEAQ`. `canMergeSym` says that at most one of two symbols is there, and `mergeSym` gives that one. The second kind does more than save an instruction: only a load or store that names its variable tells the later passes which variable is read or written. Addresses with an index are made by a pass of their own, [[passes:addressing modes]]. [amd64 rules](rules-amd64.md) explains the names. The rules further up are tried first.

## Loads

A load of what was just stored is the value, extended. A load from memory that is never written is a constant.

{{rules AMD64 | MOV(Q|L|W|B|SS|SD|O)load MOV(L|W|B)QSXload}}

## Stores

A store needs no extension before it. Flags can be stored as a byte directly, and a constant without a register. A load, an operation and a store at the same address are one instruction.

{{rules AMD64 | MOV(Q|L|W|B|SS|SD|O)store MOVBE(Q|L|W)store}}

For stores of a constant, the offset is a part of the number `vo`, and `canAdd32` says whether the sum still fits. Two stores of 8 zero bytes side by side are one of 16.

{{rules AMD64 | MOV(Q|L|W|B|O)storeconst}}

## Flags stored as bytes

With known flags it is a constant that is stored. The rest is as for bools in a register.

{{rules AMD64 | SET(EQ|NE|L|LE|G|GE|B|BE|A|AE)store}}

## Operations that load

If what is loaded was just stored from a register of the other kind, a move between the registers takes the place of both.

{{rules AMD64 | (ADD|SUB|AND|OR|XOR)(Q|L)load (ADD|SUB|MUL|DIV)(SS|SD)load}}

A comparison that loads its first operand can have a constant as its second.

{{rules AMD64 | CMP(Q|L|W|B)load CMP(Q|L|W|B)constload}}

## Operations on memory

These load a word, change it and store it at the same place. Offsets and symbols move in as above.

{{rules AMD64 | (ADD|SUB|AND|OR|XOR)(Q|L)modify (ADD|AND|OR|XOR)(Q|L)constmodify}}

## Atomic operations

Offsets move into these too. A symbol moves only into a load and an exchange, and into an exchange not if it is the address of a global variable.

{{rules AMD64 | MOV(Q|L|B)atomicload XCHGQ XCHGL XADDQlock XADDLlock CMPXCHGQlock CMPXCHGLlock}}
