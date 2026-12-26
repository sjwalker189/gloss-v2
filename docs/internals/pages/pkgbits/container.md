title: The container format
tab: The container format
need: Required, if you want to use one half of the compiler with your own version of the other. A compiler in one piece, for programs of one package, needs none of it.
search: The file format in which the front end hands a checked package to the back end, and in which a compiled package tells others what it declares. The page gives the header, the ten sections, the elements with their lists of references, and the encoding of numbers, strings and constants, to the byte.
chapter: 3.1
place: 1

{{dump unit sections | Body | What the front end writes for the running program: a file of a few hundred pieces, sorted into ten kinds. `area`, `main` and `Shape` are among those counted as `Obj`, and the bodies of the two functions are the `Body`.}}

The declaration of `area` names the type `Shape`, the type `f64`, the parameter `s` and the file it stands in. `Shape` names its variants and their fields. `main` calls `area`, and calls a function of another package too. In the compiler's memory these are pointers: a declaration points to its type, and the type may point back to the declaration. A pointer means nothing in a file. This page is about how such a graph is written as bytes, and how one part of it is found again.

Two files are written this way. The [[unit]] holds one checked package, and goes from the front end to the back end. The [[export data]] of a compiled package goes to every package that imports it. So the format has to do four things:

- **Give a part without the rest.** The running program calls one function of `fmt`. Reading all that `fmt` declares would be waste.
- **Allow cycles and sharing.** A type may contain a pointer to itself, and a hundred declarations use `f64`.
- **Let a part be moved to another file** by a program that does not know what is in it. The back end makes export data out of the unit and of the export data of other packages.
- **Be small**, and the same for the same input: the build command tells by the bytes whether a package has changed.

## What this page needs

The checker leaves a package as [[types, objects and tables => 2.18]]. You need no more of it here than that a type, a declared name and a file are each a thing that others refer to. Which fields each of them has is the subject of [[3.3]] and [[3.5]], and is given in full on the page of [unit codes](../ref/unit-codes.md). The [[container]] is what they have in common.

## Elements

The graph is cut into pieces. A piece is an **element**: a string, a type, an object, the body of a function. An element is a row of bytes. It belongs to one of ten **sections**, by what it is, and inside its section it has a number, counted from 0. The pair of the two, `Type 5` or `Obj 2`, is its address, and takes the place of a pointer.

{{check unitform-sections}}
| Section | Its number | An element of it is |
| --- | --- | --- |
| `String` | 0 | a text |
| `Meta` | 1 | a list of what is in the file. There are two: element 0, the public root, where every reader begins, and element 1, the private root, for the back end |
| `PosBase` | 2 | a source file |
| `Pkg` | 3 | a package |
| `Name` | 4 | the name of an object, and what kind of object it is |
| `Type` | 5 | a type |
| `Obj` | 6 | an object: a declared function, type, variable or constant |
| `ObjExt` | 7 | what only the back end reads of the object |
| `ObjDict` | 8 | its type parameters, and what depends on them |
| `Body` | 9 | the body of a function |

An object is four elements, one in each of `Name`, `Obj`, `ObjExt` and `ObjDict`, and the four have the same number. So a reader that wants only the name of `Obj 2` reads `Name 2`, which is a few bytes, and passes over the rest.

This is the smallest useful package as a graph. It has 15 elements, and is taken apart to the last byte below.

```gloss
package tau;

pub const Tau = 6.28;
```

```graph right | The unit of the package `tau`. An arrow is a reference. The four elements of the object `Tau` have the number 0, and no arrows between them.
m0 -> pkg, obj
m1 -> obj
pkg -> s
name -> pkg, s
obj -> base, type, s
base -> s
m0 : Meta 0 / the public root
m1 : Meta 1 / the private root
pkg : Pkg 0
*obj : Obj 0 / Tau
name : Name 0
base : PosBase 0
type : Type 0 / an untyped float
s : String 0 to 5
```

`ObjExt 0` and `ObjDict 0` refer to nothing: a constant has nothing for the back end alone, and no type parameters.

## The file

The elements stand one after another, and nothing between them says where one ends. That is kept apart, in front.

```layout | The whole file. All numbers in front of the elements have four bytes, the lowest first.
4 version : 4 today
4 flags : 0, or 1 if the file has [sync markers](writing.md#sync-markers)
40 *ends of the sections : ten numbers
? *ends of the elements : a number for each element
? elements : those of `String`, then those of `Meta`, and so on
8 fingerprint : the first 8 bytes of the SHA-256 of all bytes before
```

The end of a section is a *count of elements*: how many there are in this section and in all sections before it. In the unit of `tau` there are six strings, so `String` ends at 6. `Meta` has two elements and ends at 8.

{{dump pkgbits file :: version :: end of Body | end of String, end of Meta | The first 48 bytes of the unit of `tau`: offset, bytes, field, value. The section `Body` is empty, and ends where the one before it does.}}

The last of the ten is the number of all elements, here 15. So 15 more numbers follow. The end of an element is a *count of bytes*, from the first byte of the first element.

{{dump pkgbits file :: end of String 0 :: end of Meta 1 | end of String 1 | The ends of the first eight elements. `String 0` is empty: it ends where it begins.}}

After them, at the offset 48 + 4 · 15 = 108, which is `6c`, the elements begin.

{{dump pkgbits file :: 006c   :: fingerprint | Obj 0 | All elements, and the fingerprint. What is called its fields is the subject of other chapters.}}

## Finding an element

A reader keeps three things: the ten ends of the sections, the ends of the elements, and the elements as one string. It finds an element by two lookups, however large the file is.

```pseudo | Where the element i of the section k is.
first <- 0
if k > 0:
    first <- sectionEnd[k-1]
if i >= sectionEnd[k] - first:
    the file is wrong; stop
n <- first + i
from <- 0
if n > 0:
    from <- elementEnd[n-1]
the element is data[from : elementEnd[n]]
```

`n` is the number of the element among all of them. The section `k` has `sectionEnd[k] - first` elements.

The test in the middle is worth its cost. Without it a wrong number gives an element of the next section, and the reader goes on with it, and fails far from the mistake.

For `Obj 0` of `tau` the section begins at 12, and so `n` is 12. The element 11 ends at 57 and the element 12 at 78, so its bytes are the 21 from 57 on. In the file that is the offset 108 + 57 = 165, or `a5`.

Ends are stored, and not lengths, because lengths would have to be added up before the first lookup. They cost more: an end needs four bytes, and most lengths would fit into one. The source has a note that lengths should be written and added up on reading. The numbers also set the limit of the format: the elements of one file have less than 4 GiB together. Nothing checks this. A larger file would be written with ends that have started again at 0.

## Opening a file

```pseudo | Opening a file, before any element is read. u32 at o is the number in the four bytes from the offset o on, the lowest first. To refuse is to say what is wrong, and to stop.
if the file has less than 56 bytes:
    refuse
version <- u32 at 0
if version is not 4:
    refuse
flags <- u32 at 4
if flags is more than 1:
    refuse
for each k from 0 to 9:
    sectionEnd[k] <- u32 at 8 + 4*k
    if k > 0, and it is less than
            sectionEnd[k-1]:
        refuse
if sectionEnd[1] - sectionEnd[0] < 2:
    refuse     -- a root is missing
N <- sectionEnd[9]
if 48 + 4*N + 8 > size of the file:
    refuse
for each n from 0 to N-1:
    elementEnd[n] <- u32 at 48 + 4*n
    if n > 0, and it is less than
            elementEnd[n-1]:
        refuse
data <- the bytes from 48 + 4*N on,
        without the last 8
if length of data is not elementEnd[N-1]:
    refuse
if the last 8 bytes are not the first 8
        of the SHA-256 of all before them:
    refuse
```

Work out `4*N` with more than 32 bits. A wrong *N* may be so large that the product starts again at 0.

This is stricter than the compiler. Its reader takes the [versions](writing.md#versions) 0 to 4, looks at the lowest bit of the flags and at no other, and makes one more test, that of the length of `data`. It does not look whether the ends grow or whether both roots are there, and it does not compute the hash. The build command has written the file itself, so damage is not expected. A program of your own meets the files of its own unfinished writer, and there each of these tests finds a mistake where it is made.

Reading goes on from the public root, `Meta 0`, which lists the package and its objects. The importer reads the name of each, and [[the rest of an object => 3.4]] when it is first asked for.

## Where the file is

The unit is a file of its own, in the directory of the variable `TMPDIR` or else `/tmp`. Its name is `glossunit-` and the number of the process. The back end removes it when it has read it.

Export data stands in the first member of the [[archive]] that a compiled package is. To get to it:

1. Read 8 bytes, which are `!<arch>` and a line feed.
2. Read the member's header of 60 bytes. Its name, the first 16, is `__.PKGDEF` and spaces. Its size is in the 10 bytes from offset 48 on, in decimal and followed by spaces.
3. Read lines until one begins with `$$`. The first line says for which machine and by which version the file was made, and the others do not matter here. There may be empty ones.
4. The line that begins with `$$` has to be `$$B`.
5. The next byte is a `u`. The container begins after it.
6. It ends 4 bytes before the end of the member: a line feed, `$$` and a line feed.

Take the end from the member's size. A member of an odd size has one more byte behind it, which the size does not count. A search for `$$` might find one inside the container. [The object file](../ref/object-file.md) has the rest of the archive.

`gloss list -export -f '{{.Export}}' gloss/std/fmt` prints where the archive of a package is, here that of `std.fmt`.

## Numbers and bools

Inside an element nothing has a fixed place. A field follows the one before it, and there are only three ways in which a field is written. All others are made of these.

- A **bool** is one byte, 0 or 1. Any other value is a mistake, and a reader should say so.
- A **uint** is a [[varint]]: seven bits of the number in each byte, the lowest seven first. The top bit of a byte is 1 if another byte follows.
- An **int** has a sign. It is made into a uint by [[zigzag]] first: a number *n* that is not negative becomes 2*n*, and a negative one -2*n* - 1. So 0, -1, 1, -2 become 0, 1, 2, 3, and a small negative number is as short as a small positive one.

```pseudo | Writing x, a number of 64 bits without a sign, and n, one with a sign. >> and << move the bits.
write uint x:
    while x >= 128:
        write the byte (x mod 128) + 128
        x <- x >> 7
    write the byte x

write int n:
    u <- the 64 bits of n, << 1
    if n < 0:
        u <- u with every bit turned over
    write uint u
```

```pseudo | Reading them. b mod 128 is the low seven bits of b.
read uint:
    x <- 0
    for each i from 0 to 9:
        if no byte of the element is left:
            the file is wrong; stop
        b <- the next byte
        if i = 9 and b > 1:
            the file is wrong; stop
        x <- x + ((b mod 128) << 7*i)
        if b < 128:
            if b = 0 and i > 0:
                the file is wrong; stop
            return x

read int:
    u <- read uint
    n <- u >> 1
    if u is odd:
        n <- n with every bit turned over
    return n
```

{{check pkgbits-uint}}
| uint | Bytes |
| --- | --- |
| `0` | `00` |
| `127` | `7f` |
| `128` | `80 01` |
| `300` | `ac 02` |
| `16383` | `ff 7f` |
| `16384` | `80 80 01` |

{{check pkgbits-int}}
| int | Bytes |
| --- | --- |
| `0` | `00` |
| `-1` | `01` |
| `1` | `02` |
| `-64` | `7f` |
| `64` | `80 01` |
| `9223372036854775807` | `fe ff ff ff ff ff ff ff ff 01` |
| `-9223372036854775808` | `ff ff ff ff ff ff ff ff ff 01` |

A number has ten bytes at most. Nine of them hold 63 bits, so the tenth can only be 1. Because the test for that comes first, the loop always ends at a byte below 128.

The last test, for a 0 at the end, is again stricter than the compiler. `80 00` is 0 with a byte too many, and the compiler's reader takes it. No writer makes such a number. It is a sign that the reader has lost its place.

A **code** is a uint that says which of several forms follows, for example 0 for a basic type and 2 for a pointer. A **list** is a uint, its length, and then its items. An element has no count of its fields and no end mark: the reader knows the fields, and it knows how long the element is. When it has read the last field it should stand at the end. This is the cheapest test there is of a reader and a writer against each other.

## References

A field may name another element. It does not write that element's address where it stands. Every element except a string begins with a list of the addresses it uses, its [[reference table]], and a field has the *place* in this list, counted from 0.

```pseudo | Reading an element that is not a string.
refs <- an empty list
n <- read uint
n times:
    k <- read uint     -- a section
    i <- read uint     -- a number in it
    if k > 9, or the section k has
            no element i:
        the file is wrong; stop
    append (k, i) to refs
the fields begin here

read a reference to the section want:
    r <- read uint
    if r is not less than length of refs:
        the reader has lost its place
    (k, i) <- refs[r]
    if k is not want:
        the reader has lost its place
    the element is i of the section k
```

{{dump unit Obj 2 | PosBase, "s" | The object of `area`: seven references, each a section and a number, and then 28 bytes of fields.}}

The seven references of `area` take the bytes up to `000f`, where the fields begin. The first four bytes of the fields are a place in the source: a bool that says there is one, then `00`, the reference 0, which is `PosBase 0`, the file, then line 9 and column 4. The same four bytes come three times more, for `s`, for the result and at the end. The file is named four times and is in the list once.

An element's list obeys three rules:

1. Each address is in it once.
2. The addresses stand in the order in which the fields first use them. So the first reference that is used is 0, and one that has not been used before is always the next.
3. All of them are used.

A reader needs none of the three. They make files the same for the same input, and they are a good test of a reader: one that has lost its place soon asks for the reference 5 before 4. One element breaks all three, the `Pkg` of the package itself in its export data. The page on [writing](writing.md#moving-elements-to-another-file) says how, and why a program that copies a file must keep the lists as it finds them.

Do not reserve memory for `n` references before they are read. In a damaged file `n` may be any number, and the loop ends by itself when the bytes do.

The field does not say of which section the element is, although the list does. The reader knows it from the field, and compares. A type where a string should be is found at once.

**Why there is a list.** The other way would be to write the address at each place of use. Then the second and every later use would cost two bytes or more, and not one. But the real reason is the moving of elements. In another file the elements have other numbers, so each address in an element has to be changed. With the list this is done without knowing the fields: read the list, write a new one, and copy the bytes behind it as they are. Without it, a program would have to understand every field of every kind of element to find the numbers in it.

## Strings

An element of `String` is the bytes of the text and nothing else: no list, no length. The length follows from the ends. Any bytes may stand in it, not only UTF-8. A field that is a string is a reference to the section `String`.

Each text is in the file once, whoever uses it. This is called [[interning]]. For a reader it has a second use: two strings of one file are equal if their numbers are.

## Constants

You can skip this section at first. What comes after it needs only that a constant is a code and its fields.

The value of a constant is a number of any size, or a fraction, and the format keeps it exact. The checker's [[exact values => 2.9]] are all that is needed from before: a whole number without a limit, a fraction of two of them, and a binary number with 512 bits of precision for what is too large for a fraction.

A value is a bool, which is 1 for a complex number, and then a code with its fields. A complex number has two codes with their fields, the real part and the imaginary part. Gloss has no such numbers. Only packages of the runtime that came from Go use them.

{{check pkgbits-constants}}
| Constant | Type | Code | Fields of the code | |
| --- | --- | --- | --- | --- |
| `true` | `bool` | `ValBool`, 0 | `1` | a bool |
| `"area"` | `string` | `ValString`, 1 | `"area"` | a string |
| `-1` | `int` | `ValInt64`, 2 | `-1` | an int |
| `'a'` | `rune` | `ValInt64`, 2 | `97` | the same |
| `1 << 63` | `u64` | `ValBigInt`, 3 | `"\x80\x00\x00\x00\x00\x00\x00\x00" 0` | the size as a string of bytes, the highest first; a bool, 1 for a negative number |
| `3.14` | `f64` | `ValBigRat`, 4 | `"\x9d" 0 "2" 0` | the two parts of the fraction, each written like a `ValBigInt`: 157 and 50 |
| `-2.5` | `f64` | `ValBigRat`, 4 | `"\x05" 1 "\x02" 0` | the sign is on the first part |
| `0.0` | `f64` | `ValBigRat`, 4 | `"" 0 "\x01" 0` | 0 has no bytes, and the second part is 1 |
| `3.0` | `f64` | `ValBigRat`, 4 | `"\x03" 0 "\x01" 0` | written with a dot, so it is a fraction |
| `3` | `f64` | `ValInt64`, 2 | `3` | a declared constant keeps the form in which it was written |
| `1e1233 / 1e1233 * 1.5` | `f64` | `ValBigFloat`, 5 | `"0x.cp+1"` | a string, see below |

The form is chosen by the value:

1. A whole number that fits into an `i64` is a `ValInt64`, and any other a `ValBigInt`. The string has no zero bytes at its start.
2. A number with a fraction, or one that was made a floating-point number, is a `ValBigRat`, in its lowest terms and with a positive second part. It stays one if it happens to be whole: `3.0` is 3 and 1.
3. If it is too large for that, or too close to 0, it is a `ValBigFloat`. A literal is so when, written as *m* · 2^*e* with *m* from ½ up to 1, *e* is -4096 or less, or 4096 or more. The result of an operation is when one of the two parts of the fraction has 4096 bits or more.
4. What is computed from a `ValBigFloat` is one too, however small it is. The last row of the table is such a value.

{{check pkgbits-limits}}
| Constant | Code | Text | |
| --- | --- | --- | --- |
| `0x1p4094` | `ValBigRat` | | ½ · 2^4095 |
| `0x1p4095` | `ValBigFloat` | `0x.8p+4096` | ½ · 2^4096 |
| `0x1p-4096` | `ValBigRat` | | ½ · 2^-4095 |
| `0x1p-4097` | `ValBigFloat` | `0x.8p-4096` | ½ · 2^-4096 |
| `0x1p4094 * 1.0` | `ValBigRat` | | the first part has 4095 bits |
| `0x1p4094 * 2.0` | `ValBigFloat` | `0x.8p+4096` | it has 4096 |
| `0x1p-4094 * 0.5` | `ValBigFloat` | `0x.8p-4094` | the second part has 4096 |

The text of a `ValBigFloat` is a `-` if the number is negative, `0x.`, hexadecimal digits in lower case, `p`, a sign, and the power of two in decimal. The first digit is `8` or more and the last is not `0`. `0x.cp+1` is ¾ · 2, which is 1.5. A 0 is only `0`. The number has 512 bits, which are 128 digits, so the text holds all of it, and neither the writer nor the reader rounds. What was rounded was rounded before, when [[the checker worked the value out => 2.9]]. Such constants are rare: in all the export data of the toolchain and the library there is none.

A reader has to take a `ValInt64` where the type is a floating-point type, as the line with `3` shows. In the body of a function the front end changes the value to the kind of the type first, so there a `3` for an `f64` is 3 and 1.

## The fields of one element

With what this page has so far, `Obj 0` of `tau` can be read to its end. Its list is `PosBase 0`, `Type 0`, `String 3` and `String 4`.

| Bytes | Field |
| --- | --- |
| `01` | a bool: there is a place in the source |
| `00` | the reference 0, the file |
| `03` `0b` | two uints: line 3, column 11 |
| `00` | a bool: the type is not made of type parameters |
| `01` | the reference 1, the type |
| `00` | a bool: the value is not complex |
| `04` | the code `ValBigRat` |
| `02` `00` | the reference 2, a string with the byte `9d`, 157; not negative |
| `03` `00` | the reference 3, a string with the byte `19`, 25; not negative |

157 / 25 is 6.28. That a constant has a place, a type and a value, in this order, is said by [the page of codes](../ref/unit-codes.md), and nowhere in the file. That page has the fields of every element, in the notation that it explains at its start.

## Cost

| The export data of the toolchain, the library and the runtime | |
| --- | --- |
| files | {{m pkgbits.files}} |
| size | {{m pkgbits.megabytes}} million bytes |
| elements | {{m pkgbits.elements}}, and {{m pkgbits.most}} in the file that has the most |
| part taken by the ends of the elements | {{m pkgbits.endsShare}} % |
| part taken by the lists of references | {{m pkgbits.refsShare}} % |
| part taken by the strings | {{m pkgbits.stringsShare}} % |
| bytes for each reference in a list | {{m pkgbits.bytesPerRef}} |

Opening a file costs a step for each element, because the ends are read, but no element is looked at. After that the cost is that of the elements that are asked for.

## Why not something simpler

- **One stream, read from the start.** The type `f64` would be written at its first use and referred to after that. The file would be smaller, and no reader could begin anywhere but at the front.
- **Records of a fixed size.** They could be used in place, without decoding. A place in the source would take 12 bytes and not 4, and every reference 8.
- **A general format such as JSON.** It carries the names of the fields, so a reader finds its own mistakes. This format carries nothing, and what replaces it for finding mistakes are the [sync markers](writing.md#sync-markers).
