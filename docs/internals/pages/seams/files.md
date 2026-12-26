title: Files, readers and writers
tab: Files and buffers
chapter: L.3
place: 1
need: Required, but any library will do that keeps the promises listed here. Memory-mapped files can be left out of a first version.
search: What the Gloss compiler, assembler and linker take for granted when they read and write files. The page says what a read may return, how a buffered writer keeps its first error, how a size is filled in that is known only at the end, when files are mapped into memory, and what happens to a file that is only half written.

```timeline | An archive member is written. The size stands in front of the contents, and is known when the contents are written. So the writer goes back.
lanes the compiler | the buffer | the file
1 | 60 zero bytes | holds 60 | |
2 | asks for the offset | is emptied | 68 bytes
3 | writes the contents | fills up, and is emptied again and again | grows
4 | asks for the offset | is emptied | 68 + size
5 | *goes back to 8 | | |
6 | writes the header | is emptied | the same size, with a header
7 | goes to the end | | |
```

Under every stage lies code that has nothing to do with compiling: it reads files, collects bytes, counts, prints. You have a library for that. But the stages expect certain things of it, and nobody writes them down, because the usual library does them. This page and [the next](numbers.md) write them down. For each piece they give what its users rely on. How it is done inside is up to you, but for the [three pieces](order.md) whose way of working can be seen in the output.

The front end uses the library that every Gloss program has. The back end, the assembler and the linker were translated from Go, and still have small packages of their own in the shape of Go's: a function returns a number *and* an error, where today's Gloss returns one or the other. The pages about these stages quote such code.

## Reading

A **reader** has one function: `read(p)` puts up to `len(p)` bytes into the list `p`. It returns the number of bytes, *n*, and an error or none. The end of the input is reported as an error too, `EOF`. These are all the ways a call can end:

| *n* | Error | Meaning |
| --- | --- | --- |
| `len(p)` | none | all that was asked for |
| from 1 to `len(p)` - 1 | none | fewer. It says nothing about the end: ask again |
| 1 or more | `EOF` or another | the bytes are good. Use them first, and then look at the error |
| 0 | `EOF` | the end |
| 0 | another | it failed |
| 0 | none | nothing happened, and it is not the end. For an empty `p` this is the normal answer |

The second row is where new code goes wrong. A file nearly always gives all bytes that are asked for, and a pipe does not. So whoever wants exactly *n* bytes asks until they are there:

```pseudo | Exactly len(p) bytes, or an error. p[n:] is p without its first n places.
read full(p):
    n <- 0
    while n < len(p):
        k, error <- read(p[n:])
        n <- n + k
        if n = len(p):
            return n, none
        if there is an error:
            if it is EOF and n > 0:
                return n, "unexpected EOF"
            return n, the error
    return n, none
```

The two ends are told apart on purpose. `EOF` with no byte read is a file that ends where a record might begin, and is fine. `unexpected EOF` is a record cut in two.

Between the file and its user stands a **buffer** of 4,096 bytes. It lets the user take one byte at a time, or a line, without a system call for each, look at bytes without taking them, and put one byte back. A read of 4,096 bytes or more, when the buffer is empty, goes past it straight into the user's memory. After 100 reads that gave neither a byte nor an error the reader gives up.

With a buffer there are two positions in a file. The system has read further than the user has. The user's position is the system's less what is still in the buffer, and a step relative to the present position has to be corrected by that. After any step the buffer is emptied. [[Archives => 6.3]] are read so: a header, a look at the contents, a step to the next member.

## Writing

A **writer** has the function `write(p)`. It either writes all of `p` and returns no error, or it returns an error. Fewer bytes without an error do not occur.

The buffered writer has 4,096 bytes too. `flush` writes out what is in it. Four things are relied on:

1. **The first error stays.** After a write has failed, all later ones, and `flush`, do nothing and return the same error. So the compiler makes thousands of small writes without looking at one result, and looks once at the end.
2. **Nothing is written until the buffer is full, or `flush` is called.** Whoever closes the file without a `flush` loses the end of it. Closing the toolchain's own files flushes them.
3. **To ask for the position, or to change it, flushes first.** That is what the first figure shows.
4. **Large writes go past the buffer** if it is empty, and are not copied.

The order of bytes in the file is that of the calls, whatever the buffer does. No one may rely on how many writes the system sees.

### A size that is known at the end

There are two ways to write a file whose beginning says how long the rest is. The [container](../pkgbits/container.md) is put together in memory first. An archive member and an object are written as they come, with zeros where the numbers belong, and then the writer goes back.

```pseudo | A member of an archive. offset is the position in the file, after a flush.
write the 60 bytes 0
start <- offset
write the contents
size <- offset - start
if size is odd:
    write the byte 0
go to start - 60
write the header, with size in it
go to start + size + (size mod 2)
```

The byte that fills up is not counted in `size`. The [object](../ref/object-file.md#the-blocks) inside the member does the same once more: its header of 96 bytes has the offsets of its 19 blocks, and it is written twice, first with zeros. These offsets count from the start of the object and not of the file, so the object's writer counts for itself, one number that grows with each write.

Such a file cannot be written to a pipe. `-o /dev/null` works, since the system lets anybody take steps in it. If your library cannot go back, put the member together in memory. The result is the same.

## A growing row of bytes

Most of what the compiler makes is first collected in memory: the bytes of a function, the text of a name, a table. Any list of bytes that can grow will do, if adding to it costs the same on average however long it is. Doubling the room when it is full gives that.

One thing in it is a trap. A list that is cut from another, `b[i:j]`, shares its memory with it. When something is then added to the first and there is room behind it, it overwrites what the second one sees. The toolchain does this in many places and takes care each time. A rebuild does best to copy whatever is kept.

## Files in memory

A system can **map** a file: it makes the bytes of the file appear at some address, and reads them when they are first touched. The linker reads the objects of a program in this way, and touches a small part of them.

```pseudo | The next n bytes of a file, from the offset at. The result is shared with the file and must not be changed.
if n < 16,384, or too many are mapped:
    read them into new memory
    return it; it may be changed
first <- at, rounded down to a page
map the bytes first to at + n, read only
if that fails:
    read them into new memory
    return it; it may be changed
go to at + n in the file
return the mapping from at on, read only
```

- "Too many" is 30,000 on Linux, which allows 65,530 for one program. On macOS there is no limit.
- An address handed to the system must be a multiple of the page, 4,096 or 16,384 bytes, so the mapping may begin before what was asked for.
- A mapping stays until the program ends. The linker keeps names of symbols that point into it and does not copy them. Take a mapping away, and a name points to nothing. Cut the file short while it is mapped, and touching it ends the program with a signal.
- Whoever wants to change the bytes, for example to fill in the address of a relocation, copies them first. The answer "read only" is there for that.

A first version reads each file whole. It costs memory and a little time, and nothing else changes.

The output of the linker is mapped as well, and written to. When all sizes are known, the file is given its full length and mapped, and each symbol is copied to its place. Several tasks do this at once, each in a part of its own. What is written behind the end that was planned goes to an ordinary list first, and is added when it has more than 10 MiB, and at the end. Three details have cost somebody a day:

- Room on the disk is asked for before the file is mapped. Otherwise a full disk shows as a signal in the middle of a copy, and not as an error. If the file system does not know the request, the linker goes on without.
- The linker removes an old output file before it makes the new one, if it is a regular file. Many systems refuse to write to a program that is running. On macOS the kernel remembers the signature of a file it has run, and kills the program if other bytes appear in the same file. For the same reason the [scripts](compare.md#a-tool-in-place-of-the-installed-one) that install a tool delete the old one and do not copy over it.
- macOS may also remember that a mapped file had *no* signature. When the signature is in place, the linker tells the system to forget what it knows about these pages.

## Names, errors and half a file

An error in opening or reading a file names what was tried, the file and the reason, in this form:

```run fails | The linker and a file that is not there.
"$T/glosslink" -importcfg none -o prog main.a
```

```output
link: -importcfg: open none: no such file or directory
```

The reason is in the system's own words. `link: ` is [the name that the tool gives itself](numbers.md#messages-and-the-end-of-a-program).

A few more habits belong to files:

- A system call that was interrupted by a signal is made again. The standard streams may be in a mode in which they say "not now" when a pipe is full. Then the writer waits a thousandth of a second and tries again, or the end of a long message is lost.
- One read or write asks the system for at most 2^30 bytes. macOS refuses 2^31 and more.
- **Half a file must not look like a whole one.** The compiler and the assembler write to the name after `-o` at once, and on an error remove the file before they exit. The linker does too. The build command gives them names in a directory of its own, and copies the file to the cache only when the tool has ended with status 0. If the compiler is killed, no one takes its half file for an archive. Whoever runs a tool by hand has to look at its status.
- **Temporary files** stand where the variable `TMPDIR` says, or else in `/tmp`. Two compilers run at the same time, so a name has to be one that no other has. The front end uses the number of its process, `glossunit-` and the number. The linker makes a directory whose name ends in a random number of 32 bits, and tries another if it exists, up to 10,000 times. A program that is killed leaves its files behind. That is why a name made of the process's number has to be overwritten without a complaint.

## Sizes that come from a file

A damaged file may say that it has 2^60 entries. A reader that believes it asks for memory and dies, and does not say what is wrong. So where the linker reads files of others, C's objects for example, it takes at most 10 MiB on trust. A row of bytes that is longer is read in pieces of 10 MiB, and grows as they arrive. For a list the room is limited at the start, and the list grows if the entries are there after all:

```pseudo | For how many entries of size bytes to make room at once, if a file says that there are count. Both are numbers of 64 bits without a sign.
room for(size, count):
    if count >= 2^63:
        return -1     -- it cannot be true
    if size > 0 and
            count > (2^64 - 1) div size:
        return -1
    if count * size > 10,485,760:
        count <- 10,485,760 div size
        if count = 0:
            count <- 1
    return count
```

{{check seams-room}}
| Size | Count | Room |
| --- | --- | --- |
| `8` | `100` | `100` |
| `8` | `1310720` | `1310720` |
| `8` | `1310721` | `1310720` |
| `20000000` | `3` | `1` |
| `0` | `5000000` | `5000000` |
| `16` | `1152921504606846976` | `-1` |

Export data and objects of Gloss are not read with this care, since the build command has made them itself. A test of your own reader, with files cut short and bytes changed, will show whether you want more.

Compressed data comes in with foreign objects too, whose debugging information may be packed with *zlib*. The linker packs its own for Linux [[in the same way => 6.18]]. Both are optional: the packed form is marked in the file, and the plain one is always allowed.

## How to test yours

Give your buffered reader an input that hands out one byte at a time, one that hands out bytes together with `EOF`, and one that fails in the middle. Give your writer an output that fails after 1,000 bytes: the error has to come out of the last call, and nothing may be written after it. Then write an archive with your writer, and [compare it](stages.md) with the compiler's.
