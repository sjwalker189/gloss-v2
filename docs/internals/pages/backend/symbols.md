title: Symbols
tab: Symbols in the compiler
chapter: 5.1
place: 2
need: Required. Of the attributes a first version needs six, which the table names.
search: The record that the Gloss compiler and assembler keep for each symbol - name, kind, attributes, bytes, relocations - how a symbol is found and made by its name, how a function and a piece of data come to the object's lists, how data is written into it, the symbols of constants, and the context that holds all of them.

{{dump listing main.main.stkobj | SRODATA static, rel 20+4 | A symbol as `-S` prints it: a name, what it is, its bytes, and the places in them that depend on another symbol. The runtime reads this one to find the variables of `main` that have an address.}}

`main` calls `fmt.Println`. The instruction needs the distance to that function, and the compiler does not know it: the function is in another package, and nobody has decided where in memory it will be. So the call names it. What is named is a **symbol**, a piece of code or data to which the linker will give an address. An object is nothing but a list of them.

While a package is compiled, symbols are made at every turn: for its functions and variables, the strings, the descriptors of types, and the tables that go with each function. Other symbols are only mentioned. Several workers do it at once, and two that mention one name have to get one symbol.

## The record

{{check fields compiler/lib/internal/obj/link.gl LSym}}
| Field | Type | What it is |
| --- | --- | --- |
| `name` | `string` | the full name, `main.area`. [How each sort is named](../ref/symbol-kinds.md#names) |
| `Attribute` | `Attribute` | [properties, one bit each](#attributes) |
| `Type` | `objabi.SymKind` | the [kind](../ref/symbol-kinds.md#kinds-in-an-object): code, or which sort of data. 0 as long as nobody has said, and for a symbol that is only mentioned |
| `align` | `i16` | the address has to be a multiple of it. 0 leaves it to the linker |
| `size` | `i64` | the size in memory. It may be more than there are bytes: the rest is 0 |
| `gotype` | `*LSym` | for a variable: the descriptor of its type |
| `p` | `List<byte>` | the bytes |
| `r` | `List<Reloc>` | the [relocations](#relocations): what the linker has to put into the bytes |
| `extra` | `*any` | what only one sort of symbol has. For a function, [a record of its own](#a-function) |
| `pkg` | `string` | the path of the package that it belongs to, or `_` if it must be [found by its name](#three-ways-to-be-known) |
| `pkgIdx` | `i32` | with the next: its [[number in the object => 6.1]], given at the end |
| `symIdx` | `i32` | the same |

Everything that refers to a symbol has a pointer to this record. So it does not matter whether the function is compiled before or after the ones that call it.

### Attributes

They are the bits of one number of 32 bits. The word is what the line of `TEXT` prints.

{{check backend-attributes}}
| Bit | Name | In `TEXT` | It says |
| --- | --- | --- | --- |
| 0 | `DuplicateOK` | `DUPOK` | other objects may have the same symbol, and the linker keeps one. A first version needs it |
| 1 | `CFunc` | `CFUNC` | code that runs on the system's stack |
| 2 | `NoSplit` | `NOSPLIT` | the function does not check whether the stack has room. A first version needs it |
| 3 | `Leaf` | `LEAF` | it calls nothing. The assembler finds that out |
| 4 | `Wrapper` | `WRAPPER` | it only passes a call on |
| 5 | `NeedCtxt` | `NEEDCTXT` | it reads the register with [[the closure => 4.1]]. A first version needs it |
| 6 | `NoFrame` | `NOFRAME` | it has no frame, not even for the return address |
| 7 | `OnList` | | it is on one of the two lists of the object |
| 8 | `Static` | `STATIC` | only this file can name it. A first version needs it for the assembler |
| 9 | `MakeTypelink` | | the descriptor of a type that can be found by its text |
| 10 | `ReflectMethod` | `REFLECTMETHOD` | it may look for a method by name, so the linker has to keep all methods |
| 11 | `Local` | `LOCAL` | other parts of a program that is loaded in parts cannot see it |
| 12 | `WasInlined` | | the function was copied into another at least once |
| 13 | `Indexed` | | it has its number |
| 14 | `UsedInIface` | unknown | the descriptor of a type of which some value becomes an interface. The linker then keeps its methods |
| 15 | `ContentAddressable` | | it is known by its contents, and two with the same contents are one |
| 16 | `ABIWrapper` | `ABIWRAPPER` | it goes between the two calling conventions |
| 17 | `Pcdata` | unknown | a [[table by program counter => 5.16]] |
| 18 | `PkgInit` | `PKGINIT` | the function that gives the package's variables their values |
| 19 | `Linkname` | `LINKNAME` | it has its name [[from `@linkname` => 3.17]] |
| 20 | `LinknameStd` | `LINKNAMESTD` | the same, for the library only |
| 21 | `ABIBase` | `ABIInternal` | the bits from here on are a number: 0 for [[ABI0]], 1 for [[ABIInternal]]. A first version needs it |

*Unknown* are two bits that the printer has no word for. It would print `UnknownAttribute(16384)`. No function has them.

The bits are changed by several workers, each its own. So a change reads the word, computes the new one, and puts it there by an instruction that succeeds only if the word is still the one that was read. If it fails, it is tried again.

### Relocations

{{check fields compiler/lib/internal/obj/link.gl Reloc}}
| Field | Type | What it is |
| --- | --- | --- |
| `off` | `i32` | where in the bytes |
| `siz` | `u8` | how many bytes |
| `Type` | `objabi.RelocType` | [what to compute](../ref/relocations.md), and which bits get it |
| `add` | `i64` | a number to add |
| `sym` | `*LSym` | the symbol whose address is needed |

A relocation is **weak** if it does not make the linker keep the other symbol. This is the highest bit of the type: a weak type is the number of the usual one less 32768. [[Chapter 5.2 => 5.2]] has the subject.

## The context

What belongs to the whole object is in one record, `Link`, the **link context**. There is one in the process, and every record of an instruction points to it. It has some forty fields. These are the ones that the steps of this chapter use:

| Field | What it is |
| --- | --- |
| `hash` | the symbols by name: all data, and functions with the convention ABI0 |
| `funchash` | the functions with the convention ABIInternal, by name |
| `statichash` | the symbols of one file that is being assembled |
| `hashmu` | a lock for filling a new symbol |
| `text` | the functions of the object, in the order in which they were [prepared](queue.md#preparing-a-function) |
| `data` | the data of the object, in the order in which it was declared |
| `constSyms` | the constants, in any order |
| `posTable`, `inlTree` | the [[positions => 3.12]] and the calls that were inlined |
| `arch` | the machine: its assembler, its sizes, its order of bytes |
| `pkgpath` | the path of the package |
| `debugasm` | how much `-S` prints |
| `isAsm` | whether this is the assembler, and not the compiler |
| `diagFunc`, `errors` | where an error goes, and how many there were |

The rest are flags of the command line, and what is made when the object is written.

## Finding a symbol

`lookup` is given a name and a convention, ABI0 if nothing is said. If the table for that convention has the name, it returns the symbol that is there. If not, it makes one that has the name and the convention and nothing else, puts it there, and returns it. A symbol can be mentioned long before anyone says what it is, and many are never said to be anything: those of other packages.

There are two tables because a function may exist twice. `runtime.memmove` is written in assembly and takes its arguments on the stack. Code of Gloss calls it with registers, and a wrapper of the same name goes between. For the linker the pair of name and convention is the name.

Some symbols are complete as soon as their name is known, such as the constants below. For these `lookup` is given a function that fills the symbol, and runs it once, whoever comes first:

```pseudo | lookup with a function that fills. A table that several tasks may use has, for each name, a symbol and a mark that is no at first.
e <- the entry for name, or a new one, if
        no other task has put one there
        meanwhile
if the mark of e is no:
    lock hashmu
    if the mark of e is still no:
        fill the symbol of e
        the mark of e <- yes
    unlock hashmu
return the symbol of e
```

The mark is looked at twice, because another task may have filled the symbol while this one waited for the lock.

## A function

A function gets on the list `text` by `initTextSym`, with a set of flags and the position of its declaration. The numbers of the flags are the same in the assembler's language, where `TEXT ·f(SB), 516, $0` has 512 and 4.

{{check backend-made TOPFRAME}}
| Flag | Number | What it does |
| --- | --- | --- |
| `NOPROF` | 1 | nothing |
| `DUPOK` | 2 | sets `DuplicateOK` |
| `NOSPLIT` | 4 | sets `NoSplit` |
| `RODATA` | 8 | for data: it is never written |
| `NOPTR` | 16 | for data: it has no pointers |
| `WRAPPER` | 32 | sets `Wrapper` |
| `NEEDCTXT` | 64 | sets `NeedCtxt` |
| `LOCAL` | 128 | for data: sets `Local`. The compiler's own step does it, before the flags get here |
| `TLSBSS` | 256 | for data: each thread has its own |
| `NOFRAME` | 512 | sets `NoFrame` |
| `REFLECTMETHOD` | 1024 | sets `ReflectMethod` |
| `ABIWRAPPER` | 4096 | sets `ABIWrapper` |
| `PKGINIT` | 8192 | sets `PkgInit` |

One more, `TOPFRAME` with 2048, says that nobody called the function, so that a trace ends with it. It is kept in the function's own record and not among the attributes.

```pseudo | initTextSym(s, flags, position). To report is to say what is wrong; return ends the step.
if s has a function's record:
    report: redeclared, a function
    return
give s a new function's record
if s has OnList:
    report: redeclared, no function
    return
fill the record:
    number <- 23, that of a wrapper, if
            flags have WRAPPER or
            ABIWRAPPER, else that of its
            name
    top <- flags have TOPFRAME
    asm <- this is the assembler
    line <- the line of position
set OnList
for each flag that has an attribute:
    set it if flags have the flag, and
            clear it if not
kind of s <- STEXT
append s to text
```

*The number of its name* is for the functions [that the runtime knows](../ref/shared-numbers.md#functions-that-the-runtime-knows), and 0 for all others. [What is reported](#what-is-refused) stands below, in one table for this step and the next ones.

The function's record, `FuncInfo`, gets filled on the way to the bytes: the first instruction, the sizes of the locals and the arguments, the symbols of its tables and its descriptions for a debugger, its jump tables, and the calls that were inlined into it. The chapters that fill a field explain it. If the function was compiled for nothing, because each call of it was replaced by its body, the record has no instructions, and the function has the size 0 in the listing.

## Data

A piece of data is made in two steps, in either order: its bytes are written, and it is declared.

**Writing.** `writeInt(s, off, size, value)` puts a number of 1, 2, 4 or 8 bytes at an offset, in the machine's order: the lowest byte first on both. `writeAddr(s, off, 8, t, add)` leaves the bytes 0, and adds a relocation of the type `R_ADDR`: here belongs the address of `t`, plus `add`. `writeOff` is the same for four bytes that shall have the distance of `t` from the start of its section, `R_ADDROFF`. `writeWeakAddr` and `writeWeakOff` make them weak. `writeString(s, off, size, text)` puts a text at an offset. It makes room for `size` bytes, and those behind the text stay as they are, 0 if nobody has written them. `writeBytes` puts any bytes. All begin with the same step:

```pseudo | room(s, off, size): before size bytes are written at off. After a report it goes on.
if off < 0 or size < 0 or off >= 1 << 30:
    report: bad place
if s has no kind, or SBSS:
    kind of s <- SDATA
else if its kind is SNOPTRBSS:
    kind of s <- SNOPTRDATA
else if its kind is STLSBSS:
    report: such data starts as 0
make the bytes of s off + size long, with
        zeros, if they are shorter
size of s <- off + size, if it is less
```

`BSS` is the name for data that is 0 at the start and takes no room in the file. With the first byte that is written, it cannot stay so.

**Declaring.** `globl(s, size, flags)` puts the symbol on the list `data`:

```pseudo | globl(s, size, flags). After the report it goes on: a second declaration changes the size and the kind, and puts s on the list again.
if s has OnList:
    report: redeclared
set OnList
append s to data
size of s <- size
if s has no kind: kind of s <- SBSS
if flags have DUPOK: set DuplicateOK
if flags have RODATA:
    kind of s <- SRODATA
else if flags have NOPTR:
    if the kind of s is SDATA:
        kind of s <- SNOPTRDATA
    else:
        kind of s <- SNOPTRBSS
else if flags have TLSBSS:
    kind of s <- STLSBSS
```

`DuplicateOK` is only ever set here, and never cleared. The size is that of the last step, even if there are more bytes, so whoever declares has to know it. A symbol that is never declared is in no list and gets into no object, whatever is written into it. That is the usual slip: the program links, and the linker says "relocation target not defined".

`NOPTR` matters to the collector: it does not look for pointers in such data.

### What is refused

These are mistakes of the compiler or of a file in assembly, never of a program. They count as [errors](messages.md#an-error), so no object is left. All steps but `initTextSym` go on after a report, and may make a second one that follows from the first.

{{check backend-symbol-errors}}
| When | The message | Then |
| --- | --- | --- |
| `initTextSym`, for a function that has its record | `PLACE: symbol NAME redeclared`, a line feed, a tab, and `OTHER: other declaration of symbol NAME`. PLACE is the position that was given, and OTHER that of the first instruction of the function, or `<unknown line number>` as long as it has none | the step ends |
| `initTextSym`, for data that is declared | `PLACE: symbol NAME redeclared` | the step ends, but the symbol has an empty function's record now. A second try gives the message above |
| `globl`, for what is on a list | `PLACE: symbol NAME redeclared`. The compiler gives no position, so PLACE is `<unknown line number>` | it goes on |
| `room`, a bad place | `prepwrite: bad off=N siz=N s=NAME` | it goes on, and fails when the bytes are written |
| `room`, for `STLSBSS` | `cannot supply data for STLSBSS var NAME` | it goes on |
| `writeInt`, for a size that is not 1, 2, 4 or 8 | `WriteInt: bad integer size: N` | room has been made, and no byte is written |
| `writeAddr`, for a size that is not 4 or 8 | `WriteAddr: bad address size N in NAME`, before room is made | it goes on |
| `writeString`, for a text that is longer than the size | `WriteString: bad string size: N < N`, the size and the length, before room is made | it goes on, and writes as much as fits |

### Constants

`3.14` does not fit into an instruction, so it becomes a symbol. Its name is its value, and it is complete when it is found for the first time:

{{check backend-constants}}
| Constant | Name | Size, alignment |
| --- | --- | --- |
| of 64 bits, floating point | `$f64.` and the 16 digits of its bits, `$f64.40091eb851eb851f` | 8, 8 |
| of 32 bits, floating point | `$f32.` and 8 digits | 4, 4 |
| of 64 bits | `$i64.` and 16 digits | 8, 8 |
| of 32 bits | `$i32.` and 8 digits, or 16 if it is negative | 4, 4 |
| of 128 bits | `$i128.` and 32 digits, the upper half first | 16, 8 |

The digits are hexadecimal, small, with zeros in front. The bytes are the number, the lowest first. The kind is `SRODATA`, and `Local` and `ContentAddressable` are set. A name with the value makes 3.14 one symbol, however often a package uses it. 0.0 and -0.0 have different bits, and are two.

These symbols are made by the workers, in any order. So they are not put on `data`, but on `constSyms`. At the end they are sorted by name, byte by byte, and stand behind all other data.

The bit maps of the pointers in a frame are found in the same way. Their name is `gclocals·` and a [hash of the bytes](../ref/object-file.md#hashes), since most functions have one of a few maps.

## Three ways to be known

A symbol in one object is found from another in one of three ways. Which one is decided at the end, and [[chapter 6.1 => 6.1]] has the steps. What decides it is noted here:

- **by its number** in the object of its package: the usual way. `pkg` has the path.
- **by its name**: with `DuplicateOK`, or if `pkg` is `_`, which a `@linkname` sets, or for all symbols of the assembler that others can see.
- **by its contents**: with `ContentAddressable`.

## How to test your own

`glossc -S` prints all symbols of an object: those of `text`, then those of `data`, the constants last. Compare the names and their order first, then the kinds, then the bytes. A symbol that is missing from yours is one that nobody declared. One that is there twice was found by two names, or by one name in two tables.

`-S=2` adds the convention to each name, `main.area<1>`, and prints the tables that belong to functions.
