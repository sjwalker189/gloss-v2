title: Numbers, text and flags
tab: Numbers, text, flags
chapter: L.3
place: 2
need: Required where numbers and names are written into files. The rules for flags and argument files are required only of what the build command uses.
search: How the Gloss toolchain writes numbers into files, in both byte orders and in as few bytes as they need, which hashes and checksums it uses, how it makes text of values, and how it reads flags, argument files and quoted lists. With the algorithms, a table of cases for each, and a way to put a question to the real packages.

{{check seams-order}}
| 258 in | The lowest byte first | The highest byte first |
| --- | --- | --- |
| 2 bytes | `02 01` | `01 02` |
| 4 bytes | `02 01 00 00` | `00 00 01 02` |
| 8 bytes | `02 01 00 00 00 00 00 00` | `00 00 00 00 00 00 01 02` |

A number in memory has an order of bytes that the machine chooses. A number in a file has the one that the format chooses, and the program that writes it may run on another machine. So a stage never copies a number from memory to a file. It writes the bytes one by one.

All three machines of Gloss, and nearly all its formats, have the lowest byte first: the container, the object, the instructions of both machines, ELF, Mach-O, the debugging information. The highest byte comes first in the signature of an executable for macOS, and in the length before a packed section. The hashes below have the highest first too, inside.

## Numbers of a few bytes

Where most numbers are small, they are written as a [[varint]]. [The page on the container](../pkgbits/container.md#numbers-and-bools) has the encoding and its reader. The back end and the linker have a second reader for the same bytes. They use it for the [tables by program counter](../ref/program-tables.md) and for the names in type descriptors. It works on a list, and says how many bytes it has used, since the next number begins there:

```pseudo | Reading a number without a sign from the list b: the number, and how many bytes it had. 0 for "the bytes end too soon", and a count below 0 for "more than 64 bits". x has 64 bits.
uvarint(b):
    x <- 0
    for each place i of b, from 0 on:
        if i = 10:
            return 0, -11
        if b[i] < 128:
            if i = 9 and b[i] > 1:
                return 0, -10
            x <- x + (b[i] << 7*i)
            return x, i + 1
        x <- x + ((b[i] mod 128) << 7*i)
    return 0, 0

varint(b):              -- with a sign
    u, k <- uvarint(b)
    n <- u >> 1
    if u is odd:
        n <- n with every bit turned over
    return n, k
```

{{check seams-uvarint}}
| Bytes | Without a sign | With one |
| --- | --- | --- |
| `ac 02` | `300 2` | `150 2` |
| `ac 02 ff` | `300 2` | `150 2` |
| `01` | `1 1` | `-1 1` |
| `80 00` | `0 2` | `0 2` |
| `80` | `0 0` | `0 0` |
| `ff ff ff ff ff ff ff ff ff 01` | `18446744073709551615 10` | `-9223372036854775808 10` |
| `ff ff ff ff ff ff ff ff ff 02` | `0 -10` | `0 -10` |
| `ff ff ff ff ff ff ff ff ff ff 01` | `0 -11` | `0 -11` |

The fourth row is a number with a byte that it does not need. It is taken. Whoever writes makes the shortest form, always, for the bytes of two compilers are compared.

[DWARF](../ref/dwarf.md) has numbers of a few bytes too. Without a sign they are the same. *With* one they are not: DWARF has the two's complement cut into pieces of seven bits, and not [[zigzag]]. -2 is `03` here and `7e` there.

## Hashes and checksums

One hash is enough for the toolchain: SHA-256, as the standard FIPS 180-4 has it. It is used in [three forms](../ref/object-file.md#hashes), and in most places only its first bytes are kept. It is taken wherever equal things have to be found, or a file must be known again, and also where a name is too long and is cut. None of these uses needs a hash that nobody can forge. A different one would do, if both sides had it. For the same bytes it must be this one. The table has the first eight bytes of two of the forms, and beside them the CRC-32 that the box below explains.

{{check seams-hash}}
| Text | SHA-256, its first byte inverted | SHA-256 with a byte 1 before the text | CRC-32 |
| --- | --- | --- | --- |
| nothing | `1cb0c44298fc1c14` | `4bf5122f344554c5` | `00000000` |
| `abc` | `457816bf8f01cfea` | `1e18834c426d00e5` | `352441c2` |
| `area` | `b591ee5f0106c2b3` | `df3171470318a255` | `d7943d68` |

A checksum of 32 bits, CRC-32, only serves as a seed for [random numbers](order.md#the-random-numbers), and is part of the packed forms *gzip* and *zip*:

```pseudo | CRC-32 of a row of bytes. c has 32 bits and no sign.
c <- 0xffffffff
for each byte b:
    c <- c xor b
    8 times:
        if c is odd:
            c <- (c >> 1) xor 0xedb88320
        else:
            c <- c >> 1
the result is c with every bit turned over
```

## Text from values

Messages are made from a pattern with places in it, `%d` for a number. Most of this only concerns messages, where a difference is ugly and no more. But the back end makes *names* of symbols in this way too, and a name is written to the object, compared, sorted and hashed. The compiler, the assembler and the linker use these forms and no others:

{{check seams-verbs}}
| Pattern | Value | Text | |
| --- | --- | --- | --- |
| `%d` | `-42` | `-42` | in decimal |
| `%x` | `255` | `ff` | in hexadecimal, lower case |
| `%#x` | `255` | `0xff` | with `0x` in front |
| `%+d` | `7` | `+7` | with a sign, always |
| `%6d` | `42` | `    42` | six characters at least, spaces in front |
| `%-6d` | `42` | `42    ` | spaces behind |
| `%06d` | `-42` | `-00042` | zeros after the sign |
| `%016x` | `255` | `00000000000000ff` | the name of a constant: `$f64.` and this |
| `%.5d` | `42` | `00042` | five digits at least |
| `%c` | `97` | `a` | the character with this number |
| `%b` | `5` | `101` | in binary |
| `%o` | `8` | `10` | in octal |
| `%s` | `"a b"` | `a b` | a text as it is |
| `%q` | `"a\tb\"é\x01"` | `"a\tb\"é\x01"` | a text as it stands in source: between quotes, with escapes |
| `%x` | `"area"` | `61726561` | the bytes of a text |
| `%v` | `"a b"` | `a b` | whatever suits the value |
| `%v` | `true` | `true` | |
| `%v` | `[1 2]` | `[1 2]` | a list |
| `%5s` | `"ab"` | `   ab` | |
| `%-5s` | `"ab"` | `ab   ` | |
| `%.17g` | `0.1` | `0.10000000000000001` | 17 digits: enough to tell any two `f64` apart |
| `%.2f` | `3.14159` | `3.14` | two digits after the point |
| `%g` | `0.1` | `0.1` | the shortest text that gives the same `f64` again |
| `%%` | `0` | `%` | a percent sign, and no value |

`*` in place of a width takes it from the values. `%T` gives the type of a value, `%p` an address, and `%w` an error that is kept inside a new one. They only occur in messages.

Types, nodes of the tree and positions have a method that writes them, and `%v`, `%+v`, `%s`, `%S`, `%L` and `%-S` call it. What it writes for a type is a name in the object. It belongs to the stage and not to the plumbing: see [[symbols and names => 6.1]].

## Flags

The three tools read their [flags](../ref/flags.md) alike. The build command writes them, and two things in how it does so decide what has to be read: a flag with a value may be `-p main` or `-buildid=x`, and a flag that is only on or off never takes the next word.

```pseudo | Reading the words after the tool's name. A flag has a kind: a bool, or something with a value.
while there is a word w:
    if w is shorter than 2, or
            does not begin with '-':
        stop
    if w is '--':
        take it away; stop
    name <- w without its '-',
            or without both if it has two
    if name is empty, or
            begins with '-' or '=':
        error: bad flag syntax
    take w away
    if there is a '=' in name:
        value <- all after the first '='
        name <- all before it
    if there is no flag with this name:
        error: provided but not defined
    if it is a bool:
        set it to value, or to true
            if there was no '='
    else:
        if there was no '=':
            if no word is left:
                error: needs an argument
            value <- the next word;
                take it away
        set it to value
        if value does not fit its kind:
            error: invalid value
the words that are left are the files
```

A flag given twice has the last value. A bool can be `1`, `t`, `T`, `true`, `TRUE`, `True`, and the same for false. A whole number may be `0x10`, `0b1`, `0o17`, and with a `0` in front it is octal, so `08` is no number. It may have a `_` between digits. A flag that *counts*, such as `-N`, `-l` and `-m`, is a bool that goes up by one each time it stands there: `-l -l` is `-l=2`. For it `true` adds one, `false` is 0, and a number is that number.

{{check seams-flags}}
| Words | Read as |
| --- | --- |
| `-b -n 3 -count -count x -s` | `b=true n=3 s="" count=2 rest=["x" "-s"]` |
| `--b=false -n=0x10 -count=7 -s -b -- -n` | `b=false n=16 s="-b" count=7 rest=["-n"]` |
| `-b true` | `b=true n=0 s="" count=0 rest=["true"]` |
| `-n 3 -n 4 -` | `b=false n=4 s="" count=0 rest=["-"]` |
| `-s=a=b -s=` | `b=false n=0 s="" count=0 rest=[]` |
| `-n 08` | `error: invalid value "08" for flag -n: parse error` |
| `-b=yes` | `error: invalid boolean value "yes" for -b: parse error` |
| `-z` | `error: flag provided but not defined: -z` |
| `-s` | `error: flag needs an argument: -s` |
| `---b` | `error: bad flag syntax: ---b` |

`-b`, `-n`, `-s` and `-count` in this table are a bool, a number, a text and a counter.

The front end looks at the same words before the back end does, and only for [the few flags it needs](../ref/flags.md). It does not know which of the others take a value. That is why a source file is any word that ends in `.gl` and does not begin with `-`, wherever it stands. And the value of a flag of the back end cannot end in `.gl`.

### Words from a file

A system limits how long a command may be. So a word `@FILE` stands for the words in the file FILE, which may have such words too. The build command does not use it. It is there for a build command that does, and it is optional.

```pseudo | The words in a file. A blank is a space, a tab, a line feed or a carriage return. "Begun" is what makes an empty word between two quotes count.
word <- empty; begun <- no; mode <- plain
while bytes are left:
    c <- the next byte
    if mode is single:
        if c is ':  mode <- plain
        else:       add c to word
    else if mode is double:
        if c is ":  mode <- plain
        else if c is not \:  add c to word
        else if a line end is next:
            skip the line end
        else if \ " $ or ` is next:
            add that byte; skip it
        else:       add c to word
    else if c is a blank:
        if word is not empty, or begun:
            give the word out
            word <- empty; begun <- no
    else if c is ':
        mode <- single; begun <- yes
    else if c is ":
        mode <- double; begun <- yes
    else if c is not \:
        add c to word
    else if a line end is next:
        skip the line end
    else if a byte is next:
        add that byte; skip it
        begun <- yes
if word is not empty, or begun:
    give the word out
```

A line end is a line feed, or a carriage return with a line feed behind it. A quote that is never closed is closed by the end of the file, and nobody is told.

{{check seams-args}}
| In the file | Words |
| --- | --- |
| `"a b  c"` | `["a" "b" "c"]` |
| `"a'b c'd"` | `["ab cd"]` |
| `"a '' b"` | `["a" "" "b"]` |
| `"a\\ b \\n"` | `["a b" "n"]` |
| `"'a\\n' \"a\\n\\\"\""` | `["a\\n" "a\\n\""]` |
| `"a\\\nb"` | `["ab"]` |
| `"\"a\\\r\nb\" c\\"` | `["ab" "c"]` |
| `"'a b"` | `["a b"]` |

### Lists inside a flag

`-extldflags 'a "b c"'` gives a list of words as one value. It is split by a simpler rule. Blanks separate the words. A word that *begins* with a quote goes up to the next quote of the same kind, blanks and all. Nothing is escaped, a quote inside a word is a character like any other, and what follows a closing quote is a new word, even without a blank between. A quote that is not closed is an error.

{{check seams-split}}
| Value | Words |
| --- | --- |
| `"a 'b c' d"` | `["a" "b c" "d"]` |
| `"a'b c'"` | `["a'b" "c'"]` |
| `"'a'b \"\""` | `["a" "b" ""]` |
| `"\"a'b\""` | `["a'b"]` |
| `"'a"` | `unterminated ' string` |

## Messages and the end of a program

What a tool has to say about a place in the source is a [[diagnostic]], and [[has rules of its own => 2.6]]. All else is a line on standard error, with a name in front: `compile: `, `asm: ` or `link: `, or for errors that the linker finds late the path it was started by. There is one line feed at the end, and a second is not added if the text has one.

How a program ends is the one thing that every caller reads. These are the statuses of the three tools:

{{check seams-status}}
| Status | From | When |
| --- | --- | --- |
| `0` | `glossc`, `glossasm`, `glosslink` | it is done; warnings may have been printed |
| `1` | `glossc parse` | a file has a syntax error, or is missing |
| `1` | `glossasm` | a file is missing, or a line of it is wrong |
| `1` | `glosslink` | the importcfg is missing |
| `2` | `glossc` | the source is wrong, or a file or a flag is |
| `2` | `glossasm` | a flag is wrong |
| `2` | `glosslink` | a flag is wrong, an archive is missing, or it cannot be linked |
| `3` | `glossc` | the compiler itself is wrong: an [[internal error => 1.1]] |

The build command tells 3 from the rest, and asks for a report. A test should do the same. A compiler that stops with 2 at a wrong program is right, and one that stops with 3 never is.

## Asking the real ones

Most of these pieces are small packages of the compiler. The build command does not let a program outside the compiler import them. The compiler has no such rule: it finds a package if the [[importcfg]] says where it is. So a program can use them if it is compiled by hand:

```file seams/ask.gl | It uses the compiler's own random numbers, and its rule for splitting words.
import std.cmd.glossc.internal.objabi;
import std.cmd.glossc.internal.prng;
import std.fmt;

fn main() {
	fmt.println(prng.seeded(1).perm(10));
	fmt.println(len(objabi.parseArgs(List<byte>("a 'b c' d"))));
}
```

```file seams/byhand.sh | The importcfg is made by the build command, which knows where the compiled packages are.
# usage: byhand.sh NAME PACKAGE...: compiles seams/NAME.gl to NAME
name=$1
shift
(cd "$ROOT" && gloss list -deps -export -f \
	'{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' "$@") >importcfg
"$T/glossc" -p main -importcfg importcfg -pack -o $name.a seams/$name.gl
"$T/glosslink" -importcfg importcfg -o $name $name.a
```

```run slow | T is the directory with the toolchain's programs, and ROOT the tree.
sh -eu seams/byhand.sh ask gloss/std/fmt \
	cmd/glossc/internal/objabi cmd/glossc/internal/prng
./ask
```

```output
[8 3 7 6 5 9 1 0 4 2]
3
```

The tables on this page and the next were made with such a program, `docs/internals/running/seamsprobe.gl`. It reads a question from each line of its input: a heap and what is done to it, a list to sort, a seed, some bytes, a row of words. Whatever language your own version is in, print its answers in the same form and compare the two.

## How to test yours

Run the tables. Then make inputs, thousands of them, and compare with the real packages: for numbers the powers of two with their neighbours, and all rows of up to eleven bytes out of `00`, `01`, `02`, `7f`, `80` and `ff`; for flags and words short rows out of the few characters that mean something. Three or four characters of `a`, a blank, both quotes and the backslash, in all orders, reach every line of the boxes above. Compare the errors too.
