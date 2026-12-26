title: The contract: what compiled code asks of the runtime
tab: Calls into the runtime
chapter: 3.17
place: 1
need: Required. The functions made for one size or one kind of key can wait: a call of the general one is right too.
search: The functions and variables of the Gloss runtime that the compiler refers to: how the compiler declares them, how a declaration is filled in with the types of a call, what of it has to be the same in the runtime, and how the function is chosen for maps, for values that become interfaces, for new objects, for strings and for printing.

{{dump asm main :: rel 0+0 :: $ | concatstring2, convTstring, morestack_noctxt | What the code of `main` refers to. The linker puts an address in each of these places. Three of them are in the runtime, and none is in the source.}}

`main` in the running program adds up two areas and prints them. It says nothing of a runtime. But two texts are put together, so memory is needed for the result. The result becomes an `any`, so it needs a place that an address can lead to. And the function begins with a question whether there is stack enough. For each of these the compiler has written a call to a function whose name only it and the runtime know.

Nothing checks such a call. The two sides are compiled apart, and the linker compares names. If the runtime takes a length where the compiler passes a capacity, the program is linked, starts, and fails at some other place. So this is a contract, and this chapter is about what is in it.

It has four parties. The compiler and the assembler write code, the linker puts it together, and the runtime runs in it. What they have to agree on is in four places:

- **which functions and variables there are**, what they take and give, and which one a construct needs. This page is about them;
- **how they are named and called**, and which registers and offsets are fixed: [the next page](names.md);
- **what is laid out for the runtime to read**: the [descriptors of types](../ref/descriptors.md), the [records of functions](../ref/program-tables.md), and the maps of pointers in a frame;
- **numbers** that stand in more than one of the programs, such as those of the tables by program counter: [shared numbers](../ref/shared-numbers.md).

## A declaration

The compiler has a list of what it may ask for, 227 functions and variables. An entry has four parts:

| Part | For example |
| --- | --- |
| the name, without `runtime.` | `mapassign_fast64` |
| whether it is a function or a variable | function |
| for a function, the types of its parameters | `*byte`, `Map<T, T>`, `u64` |
| and of its results; for a variable, its type | `*T` |

The list is a table in the compiler, and is not read from the runtime. The reason is the order of things: the package `runtime` is itself compiled with these calls in it, and a program that imports nothing needs them too. [The reference page](../ref/runtime-calls.md#the-numbers) has the whole list with the construct that calls each. When the compiler starts it makes a symbol of the package `runtime` for each entry, where the later stages find it by its name. A program cannot see them.

`*byte` stands for a pointer to something the compiler does not look into. Mostly it is a type descriptor. `channel of T` is the type of a channel, which only packages of the tree can write.

## Filling in the types

`T` is a type that differs from call to call. The compiler checks its own calls as it checks those of a program, so it needs real types. Whoever asks for the function gives a list of them, and they are put in one after another.

```pseudo | given is a list of types. It is used up from the front, by all parameters and results together.
fill(declaration, given):
    for each parameter, in order,
            then each result, in order:
        its type <- put(its type)
    if given is not empty: a mistake

put(t):
    if t is T:
        if given is empty: a mistake
        take the first of given; return it
    if t is a pointer, a list, an array or
            a channel:
        return the same, of put(element)
    if t is a map:
        k <- put(its key)
        e <- put(its element)
        return the map from k to e
    return t
```

So the same type is often given more than once. In the table the types given are in their order, and *Filled in* is what comes out. The last column is the function as the runtime declares it.

{{check contract-declared}}
| Construct | Calls | Declared as | Given | Filled in | In the runtime |
| --- | --- | --- | --- | --- | --- |
| `fn(m: Map<Point, Shape>, k: Point, v: Shape) { m[k] = v; }` | `mapassign_fast64` | `fn(*byte, Map<T, T>, u64) *T` | `Point` `Shape` `Shape` | `fn(*byte, Map<Point, Shape>, u64) *Shape` | `fn(*abi.MapType, ?*maps.Map, u64) rawptr` |
| `fn(m: Map<string, Shape>, k: string) bool { return m.get(k).isSome(); }` | `mapaccess2_faststr` | `fn(*byte, Map<T, T>, string) (*T, bool)` | `string` `Shape` `Shape` | `fn(*byte, Map<string, Shape>, string) (*Shape, bool)` | `fn(*abi.MapType, ?*maps.Map, string) (rawptr, bool)` |
| `fn(s: Shape) any { return s; }` | `convTnoptr` | `fn(*byte, *T) rawptr` | `Shape` | `fn(*byte, *Shape) rawptr` | `fn(*_type, rawptr) rawptr` |
| `fn(a: string, b: string) string { return a + b; }` | `concatstring2` | `fn(*Array<byte, 32>, string, string) string` | - | `fn(*Array<byte, 32>, string, string) string` | `fn(?*tmpBuf, string, string) string` |
| `fn(a: List<string>, b: List<string>) int { return copy(a, b); }` | `typedslicecopy` | `fn(*byte, *T, int, *T, int) int` | `string` `string` | `fn(*byte, *string, int, *string, int) int` | `fn(*_type, rawptr, int, rawptr, int) int` |
| `fn(a: List<Shape>, s: Shape) List<Shape> { return append(a, s); }` | `growslice` | `fn(*T, int, int, int, *byte) List<T>` | `Shape` `Shape` | `fn(*Shape, int, int, int, *byte) List<Shape>` | `fn(rawptr, int, int, int, *_type) slice` |

Some calls are written after this stage, when the function is in SSA form. They are made without a declaration: the code gives the values and the types of the results, and both go to the registers as they come. `newobject`, `growslice` and `panicBounds` are called so. For them the list is only a note of what is meant.

## What has to be the same

The two sides do not write the same types, as the table shows. What has to agree is where each value is. Values are passed in [[registers by the calling convention => 4.1]], in the order of the parameters: a word that is a whole number or a pointer takes the next register for whole numbers, and one that is a floating-point number the next of the others. So a type is, for this purpose, a row of words. Here `8` is a word of 8 bytes that is a number or a pointer, `4` one of which 4 bytes are used, and `f8` a floating-point number.

{{check contract-types}}
| The compiler writes | The runtime may write | Words |
| --- | --- | --- |
| `bool`, `byte`, `u8` | the same | `1` |
| `u16` | the same | `2` |
| `i32`, `rune`, `u32` | the same | `4` |
| `int`, `i64`, `uint`, `u64`, `uintptr` | the same, or another of these | `8` |
| `*byte`, `*T`, `*u8` | a pointer to what it is: `*_type`, `?*itab`, `rawptr` | `8` |
| `rawptr` | the same, or a pointer | `8` |
| `Map<T, T>` | `*maps.Map` | `8` |
| `channel of T` | `*hchan` | `8` |
| `string` | the same | `8` `8` |
| `any` | the same, or `eface` | `8` `8` |
| `List<T>` | the same, or `slice` | `8` `8` `8` |
| `f32` | the same | `f4` |
| `f64` | the same | `f8` |
| `complex64` | the same | `f4` `f4` |
| `complex128` | the same | `f8` `f8` |
| `Array<byte, 16>` | the same | on the stack |
| `T` | the type that is put in | those of the type. `printeface` gets an `any` and `printiface` another interface, `8` `8`; `printslice` a list, `8` `8` `8`; `printpointer` a pointer or a map, `8` |

A struct has the words of its fields, one after another, and so has a tuple. An array of one element has the words of the element, one of none has none, and any longer one is passed on the stack. **A declaration of the runtime fits if its name is the same, and the words of its parameters and of its results.**

```pseudo | The runtime's side of a declaration, from the compiler's.
side(declaration, given):
    d <- fill(declaration, given)
    write "fn", its name
    for each parameter and each result:
        write a type with the same words;
        for a pointer, a pointer to what
            the function will find there
    if it is written in assembly:
        give the TEXT <ABIInternal>
```

One thing more matters, and the words do not show it. A `uintptr` in place of a pointer has the same word, but [[the collector => 8.16]] does not follow it, and a stack that moves does not correct it. If a parameter of the runtime is a number where the compiler passes a pointer, this has to be meant.

### Functions that do not come back

After most calls the code goes on. After these it does not, and the compiler ends the block there: it keeps no value for later, and writes nothing after the call. If one of them returned, the processor would run whatever stands next in memory.

{{check contract-ends}}
| Functions | Called |
| --- | --- |
| `gopanic` | by `panic(x)` |
| `panicBounds` | if an index is out of bounds |
| `panicdivide`, `panicshift`, `panicoverflow` | in arithmetic |
| `panicdottypeE`, `panicdottypeI`, `panicnildottype` | if `x.(T)` fails |
| `panicwrap` | if a method that takes a value is called through a nil pointer |
| `panicmakeslicelen`, `panicmakeslicecap` | if `make` has a wrong length |
| `panicunsafeslicelen`, `panicunsafeslicenilptr`, `panicunsafestringlen`, `panicunsafestringnilptr` | by `unsafe.slice` and `unsafe.string` |
| `block`, `panicrangestate`, `panicSimdImm` | by nothing in a program of today |

In the packages of [the back end's list](rules.md#which-packages) a call of a function with the name `throw` ends a block too.

## Which function a construct needs

For most constructs there is one function, and the reference page has it: `for` over a map calls `mapIterStart` and `mapIterNext` whatever the map. For maps, interfaces, new objects, strings and printing there are several, and the choice follows from the types. It is a part of the contract only in this sense: the runtime has to have every function that can be chosen. A compiler may choose the general one always.

A first compiler can pass over the sections on maps, values that become interfaces, new objects and texts: it calls `mapassign` and its like, `convT`, `newobject` and `concatstrings` everywhere. [The end of the page](#what-can-be-left-out-at-first) has the list.

### The facts of a type

The choice asks for five things. The first three are the [[size, the alignment and whether there is a pointer in it => 3.14]]. The fourth is the **class**, which says how two values are compared:

- *memory*: they are equal if their bytes are;
- *string*, *f32*, *f64*, *any*, *interface*: the comparison of that type;
- *special*: by a function made for the type;
- *none*: they cannot be compared.

{{check contract-facts}}
| Type | Size | Alignment | Pointers | Class | Words |
| --- | --- | --- | --- | --- | --- |
| `bool`, `u8`, `i8` | 1 | 1 | no | memory | `1` |
| `u16`, `i16` | 2 | 2 | no | memory | `2` |
| `u32`, `i32`, `rune` | 4 | 4 | no | memory | `4` |
| `int`, `uint`, `u64` | 8 | 8 | no | memory | `8` |
| `f32` | 4 | 4 | no | f32 | `f4` |
| `f64` | 8 | 8 | no | f64 | `f8` |
| `*int` | 8 | 8 | yes | memory | `8` |
| `string` | 16 | 8 | yes | string | `8` `8` |
| `any` | 16 | 8 | yes | any | `8` `8` |
| `Named` | 16 | 8 | yes | interface | `8` `8` |
| `List<int>` | 24 | 8 | yes | none | `8` `8` `8` |
| `Map<int, int>`, `fn()` | 8 | 8 | yes | none | `8` |
| `Shape` | 24 | 8 | no | special | `f8` `f8` `1` |
| `Side` | 1 | 1 | no | special | `1` |

`Shape` is the enum of the running program, and `Side` stands for any enum whose variants have no values, `enum Side { Left, Right }`. `Named` stands for any interface with methods, and `*int`, `List<int>` and the rest for all of their kind.

The facts of a type that is made of others follow from theirs. For a struct, `place` puts each field at the next multiple of its alignment after the end of the one before. The struct's alignment is the largest of its fields', and its size is the end of the last field, rounded up to a multiple of that. If the last field has no bytes, one byte is added before the rounding. [Where a field is](records.md#the-steps) has the steps and the reasons.

```pseudo | place gives the offsets and the size of a struct. The first line that fits counts.
struct or tuple of f1, f2, ...:
    size, alignment <- place(f1, f2, ...)
    pointers <- one of them has some
    class:
        one of them is none   -> none
        there is one field    -> its own
        a byte belongs to no field
                              -> special
        all are memory        -> memory
        otherwise             -> special

array of n elements e:
    size <- n * size of e
    alignment <- that of e
    pointers <- n > 0 and e has some
    class:
        e is none             -> none
        e is memory, or n = 0 -> memory
        n = 1                 -> that of e
        otherwise             -> special

enum:
    as the struct of its slots, in their
        order, and then the tag, a u8
    class: special, or none if a slot is
```

The byte after a last field without bytes belongs to no field. So `struct { a: u32, b: struct {} }` is special, and `struct { a: struct {}, b: u32 }` memory.

An enum has **slots** for the values of its variants, and all variants share them. Each value takes the first slot of its type that its own variant has not taken yet, and if there is none, a new one is made after the others. `Circle(r: f64)` makes the first slot of a `Shape`; in `Rect(w: f64, h: f64)` `w` takes that one and `h` makes a second. With the tag this is 8 + 8 + 1 bytes, rounded up to 24. An enum without any values, like `Side`, is the tag alone: one byte, but no `bool` and no whole number for the steps below. A `?T` has the slot for the T and the tag. If T is a pointer, a `?T` is one word instead, the pointer or 0, and still special. [[Chapter 3.2 => 3.2]] has what is missing here: which types count as the same, and values that are kept apart.

The fifth fact is the **core** of a type. That of a struct with one field is the core of the field, that of an array with one element the core of the element, and that of any other struct, tuple or array is nothing. All other types are their own core, an enum too.

### Maps

A map's functions exist for any key, and again for keys of 4 bytes, of 8 bytes and for strings, which need no call to compare two keys.

```pseudo | The ending of the name for a map from K to V.
version(K, V):
    if size of V > 128: ""
    if class of K is memory:
        if size of K = 4: "_fast32"
        if size of K = 8:
            K has pointers: "_fast64ptr"
            otherwise: "_fast64"
    if class of K is string: "_faststr"
    otherwise: ""

m[k] = v:       "mapassign" + version
delete(m, k):   "mapdelete" + version
m[k]:           "mapaccess1" + version
m.get(k):       "mapaccess2" + version
```

The ending `ptr` is for `mapassign` alone; the other three use `_fast64` for such keys. If V has more than 1,024 bytes, the last two are `mapaccess1_fat` and `mapaccess2_fat` for every key. These take one argument more, the address of a zero value to return for a missing key. For smaller values the runtime has a shared one, `zeroVal`, of 1,024 bytes. The limit of 128 bytes is that of [an element in its slot](../maps/groups.md#a-group): larger ones have memory of their own.

A `Point` is two `i32`, so its 8 bytes are memory, and `Map<Point, Shape>` has the functions for 8 bytes. A `Shape` as a key is special.

### A value that becomes an interface

An interface is two words: which type it is, and the address of the value. The value needs memory for that, unless it is an address itself.

```pseudo | What is asked of the runtime for a value of type T that becomes an any and escapes. The first line that fits counts.
box(T):
    T is an interface   -> nothing
    size 8, and it has a pointer:
        nothing, the value is the word
    size 0              -> &zerobase
    size 1, and its core is a bool or a
            whole number:
        &staticuint64s[value]
    size 2, alignment 2 -> convT16(value)
    size 4, alignment 4 -> convT32(value)
    size 8, alignment 8 -> convT64(value)
    its core is a string -> convTstring
    its core is a list   -> convTslice
    it has pointers -> convT(type, &value)
    otherwise       -> convTnoptr(type,
                              &value)
```

`staticuint64s` is a table of 256 numbers, 0 to 255, of 8 bytes each. On these machines the byte at the start of an entry is the number, so the address of the entry is that of a byte with the value. `convT16`, `convT32` and `convT64` look at the value first: one below 256 gets the address of its entry too. `convTstring` and `convTslice` return the address of `zeroVal` for an empty string and for a list without memory. A type of size 4 or 8 with pointers does not come to the lines of `convT32` and `convT64`, since the smallest pointer has 8 bytes. An `f32` does, and is passed as the whole number with its bits, in a register for whole numbers.

Before all this the compiler looks whether the value has an address already that will do: that of a variable that nothing changes, or of `zeroVal` for the zero value of a type of up to 1,024 bytes. If the interface does not [[escape => 3.31]] and T has at most 1,024 bytes, the value is copied to the frame. None of these calls anything.

### Memory for a new object

`&T(...)` that escapes calls a function for its size. The name says which of the [size classes](../ref/size-classes.md) it is for.

```pseudo | n is the size of T. The classes with 8, 16, 24, 32, 48, 64 and 80 bytes have the numbers 1 to 7.
fresh(T):
    n = 0:   the address of zerobase
    n > 80:  newobject(type)
    c <- first class of n bytes or more
    T has pointers:
        mallocgcSmallScanNoHeaderSC{c}
    n < 16:  mallocgcTinySC2
    otherwise:
        mallocgcSmallNoScanSC{c}
```

All of these but `newobject`, which takes the type alone, take three arguments: the size, the type and `true`, for memory that has to be zero. In words `8` `8` `1`, and the result is `8`. In [a package of the runtime](rules.md#which-packages) it is `newobject` for every size but 0.

A variable that [[moves to the heap => 3.31]] gets its memory by the same steps, but for the smallest. Those of 1 to 15 bytes without pointers are **put together**: the variables of this kind that are declared in the same [[basic block]] get one piece of memory, as long as it needs no more than 16 bytes. One that does not fit any more begins the next piece. In it those with the larger alignment stand first, and among equals the one declared first, so nothing has to be left out between them. The call is that for an object of the size of all, rounded up to the largest alignment, and in place of the type it gets nil. If a variable stays alone, it is `newobject`.

```gloss-part
fn f(n: int, m: int, k: int) (*int, *int, *int) {
	var a = n;
	var b = m;      // a and b: mallocgcSmallNoScanSC2
	var c = k;      // c alone: newobject
	return (&a, &b, &c);
}
```

The names end in `SC` and a number because there is a function for each. A first compiler calls `newobject` everywhere.

### Texts

`a + b + c` is one call and not two. The operands of all `+` that belong together are counted, through parentheses, and constants with them: `"x" + a + "y" + "z"` has four, and a template is such a sum. Only where both operands of one `+` are constants has the checker made one constant of them before. `+` goes from left to right, so `"x" + "y" + a` is `("x" + "y") + a` and has two operands, and `a + "x" + "y"` is `(a + "x") + "y"` and has three. Up to five are passed one by one, `concatstring2` to `concatstring5`. More are put in a list on the stack, for `concatstrings`. If the sum is the operand of `Bytes(...)`, the functions are `concatbyte2` to `concatbyte5` and `concatbytes`, which save a copy.

The first argument of all of them is a buffer of 32 bytes on the caller's stack, or nil. It is passed if the result does not escape, and for a string only if the constants in it have less than 32 bytes. Then a short result needs no memory of the heap. `slicebytetostring` and `stringtoslicebyte` take one in the same way. That of `stringtoslicerune` has room for 32 characters, which is 128 bytes, and that of `intstring` has 4 bytes.

### Printing

`print(a, b)` is a call of `printlock`, one for each value, and `printunlock`. `println` puts `" "` between two values and `"\n"` at the end. Constant texts beside each other are joined first, so `println("a", x)` prints the text `"a "` with one call.

| The value | Function |
| --- | --- |
| a constant text that is `" "` or `"\n"` | `printsp`, `printnl` |
| a string | `printstring` |
| a whole number with a sign; a constant without a type | `printint`, as an `i64` |
| one without a sign, a `uintptr` too | `printuint`, as a `u64` |
| `f64`, `f32`, `bool` | `printfloat64`, `printfloat32`, `printbool` |
| a list | `printslice` |
| an `any`, another interface | `printeface`, `printiface` |
| a pointer, a map, a channel, a function, a `rawptr` | `printpointer` |

## Variables

Compiled code also reads these, without a call.

{{check contract-variables}}
| Variable | Type | What the code does |
| --- | --- | --- |
| `zerobase` | `uintptr` | takes its address, for all that has no bytes |
| `zeroVal` | `Array<byte, abi.ZeroValSize>` | takes its address, for a zero value of up to 1,024 bytes that nobody writes to |
| `staticuint64s` | `Array<u64, 256>` | takes the address of an entry |
| `x86HasPOPCNT`, `x86HasSSE41`, `x86HasFMA` | `bool` | loads a byte: has the processor the instruction? If not, a function is called. The runtime sets them before any code asks |
| `arm64HasATOMICS` | `bool` | the same |
| `emptyTypeAssertCache` | `abi.TypeAssertCache` | puts its address into the record of an `x.(I)`, so that the first look-up finds a cache |
| `emptyInterfaceSwitchCache` | `abi.InterfaceSwitchCache` | the same for a switch over types |

The most important one is `writeBarrier`. It is a struct whose first field, a `bool`, is true while [[the collector marks => 8.18]]. The code loads **four bytes** and compares them with 0, because a load of one byte would write only a part of a register. So the three bytes after the field have to exist and to be 0, and the variable has to begin at a multiple of 4.

```layout 16 | The variable `writeBarrier`.
1 *enabled : the collector marks
3 pad : loaded together with it, and always 0
4 -
8 alignme : not used. It makes the variable begin at a multiple of 8
```

## Cost

A call of the runtime costs what any call does, and all registers: the caller keeps nothing in them over a call. The versions for one size exist for this reason. `mapassign_fast64` gets the key in a register, where `mapassign` gets its address, so the key need not be stored first; and it compares keys with one instruction, where the other calls a function that the descriptor names.

## What can be left out at first

- The three versions of the map functions, `convT16` to `convTslice`, and the functions for one size of object. Use `mapassign` and its like, `convT` for everything, and `newobject`. `convT` is right for a value without pointers too.
- Putting small variables together: ask for each alone.
- `concatstring2` to `concatstring5`, and the seven for `Bytes(a + b)`: call `concatstrings` with a list.
- Everything that the reference page says is called for nothing. The names have to stay in [the list of numbers](../ref/runtime-calls.md#the-numbers) as long as you exchange objects with the real tools.

What cannot be left out is the write barrier, if your collector runs beside the program.

## How to test your own

- **The list.** For each entry, look for the declaration in the runtime, turn both into words, and compare. The site's check does so for more than 150 entries. The runtime has functions that you will not find by their names in its files: [the next page](names.md) says how a function gets another one.
- **The choice.** Compile a file with one function for each question, and look at what each refers to. `$T/glossc -S` prints lines like those of the figure at the start, and `rel ... runtime.mapassign_fast32` is the answer. The check of this page makes such a file with some 130 types, at the limits and drawn at random, and the steps above have to choose the same function as the compiler for each, on both processors.
- **The words.** A wrong word is not seen by any tool. Call each function once from compiled code with arguments that are all different, and print them in the runtime.
