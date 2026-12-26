title: General rules: memory, aggregates and calls
tab: General rules: memory
chapter: R.15
place: 5
need: Reference, made from the text of the rules.
search: The machine-independent rewrite rules of the Gloss compiler for loads, stores, moves, clearing memory, pointer arithmetic, structs, arrays, strings, lists, interfaces, nil checks and calls of the runtime.

The state of memory is a value too, so a load names the store that it follows, and a rule can look at what was written. `isSamePtr(p, q)` says that two pointers are surely the same, `disjoint(p, n, q, m)` that two stretches surely do not touch, and `clobber(x)` takes a value apart that the result replaces, so that nothing keeps it alive. [General rules](rules-generic.md) says how to read the rules. Those further up are tried first.

## Loads

A load of what was just stored is the value that was stored, even if up to three stores to other places came between. A load after a copy reads from the source of the copy, and one from cleared memory is 0.

{{rules generic | Load :: (Load <t1> p1 (Store {t2} p2 x _)) :: (Load <t1> (OffPtr [o] p1) (Zero [n] p2 _)) && is64BitFloat(t1)}}

A load of a struct or of an array of one element is cut into loads of its parts, if the value is one that can live in registers. A load from memory that is never written, such as the bytes of a string constant or a type's description, is worked out by the compiler.

{{rules generic | Load :: (Load <t> _ _) && t.isStruct() :: $}}

## Stores

Storing back what was just loaded does nothing, nor does storing zeros in memory that was just cleared.

{{rules generic | Store :: (Store {t1} p1 (Load <t2> p2 mem) mem) :: (Store {t1} op:(OffPtr [o1] p1) x mem:(Store {t2} p2 _ (Store {t3} p3 _ (Store {t4} p4}}

A struct is stored field by field. A value too large for registers is never loaded: a load that is stored at once becomes a `Move`, which copies memory. Memory that was just allocated is zero already. And if two, three or four stores cover all that a copy or a clearing before them has written, that one goes.

{{rules generic | Store :: (Store _ (StructMake ___) _) :: $}}

## Copies and clearing

`Move [n] dst src mem` copies `n` bytes, and `Zero [n] p mem` clears them. A copy of zeros is a clearing. Nothing is written that is written again before it is read. A copy of something that was built by a few stores is done by the same stores, because the values are likely to be in registers still. A copy of a copy reads from the first source, but only if that is on the stack.

A `VarDef` marks the place where a variable begins to live. Several rules are there twice, with one between the two steps and without.

{{rules generic | Move Zero}}

## Pointer arithmetic

`OffPtr [n] p` is a pointer `n` bytes further, and `AddPtr p i` one by an amount that is not constant. `PtrIndex` is the address of an element, whose size is multiplied in here. `Convert` ties a number to the pointer it came from, so that the collector never meets an address without an object. The sum of two offsets is worked out before the pointer is added, as the pointer in the middle might lie outside its object.

{{rules generic | OffPtr PtrIndex AddPtr Convert}}

## Structs, arrays and interfaces

To select from what was just made gives the part. An interface that holds a single pointer holds it directly, so a struct or an array of one pointer is unwrapped before it goes in. An empty interface that is `nil` is two `nil` words.

{{rules generic | StructSelect ArraySelect IMake ConstInterface}}

## Strings and lists

A string is a pointer and a length, a list a pointer, a length and a capacity. Constants of both are taken apart here. The rest waits for the [rules of dec](rules-parts.md#strings-and-lists), because other passes look for the whole. The length of a list that `growslice` returns is the one that was asked for.

{{rules generic | StringPtr StringLen ConstString SlicePtr SliceLen SliceCap SliceMake ConstSlice}}

## Nil checks

A check goes if the pointer is known not to be `nil`: the address of a variable, new memory, or one that was checked before.

{{rules generic | NilCheck}}

## Results of calls

`SelectN [i]` takes result `i` of a call, the last being the state of memory. A call of `memmove` or `memclrNoHeapPointers` with a small constant length becomes a `Move` or a `Zero`. A call that compares two strings is done once for the same strings, and not at all if nothing asks for its result.

{{rules generic | SelectN}}

## Calls of the runtime

A comparison of 1 to 8 bytes with a constant string becomes a load, or two joined into one number, and a comparison with a constant. An empty list needs no allocation. Interfaces that hold pointers are compared as pointers. A string that is made of bytes only to look it up in a map need not be made.

{{rules generic | StaticLECall StaticCall}}

`MemEq` is a comparison of two pieces of memory as one operation. For a constant length of up to 32 bytes it becomes loads of at most 8 bytes, of which the last two may overlap. If one side is a constant string, a [rule for loads](#loads) then works its bytes out.

{{rules generic | MemEq}}

A call through an interface whose type is known becomes a direct call.

{{rules generic | InterLECall}}
