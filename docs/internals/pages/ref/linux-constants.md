title: Constants of the package syscall on Linux
tab: Linux constants
chapter: R.35
place: 3
need: Reference. A listing, made from the source each time the site is. The compiler and the runtime do not need it.
search: Every constant that the Gloss package syscall has on Linux, by name, with its value on arm64 and on amd64: address families, open flags, socket options, terminal modes, message types and the rest.

The package `syscall` names what the calls of Linux take. This is a listing for looking up; only the few that `std` uses matter to a rebuild. Errors are [on another page](system-structures.md#errors), and [signals](signals.md) on theirs. An empty cell means that the machine does not have the name.

Most values are the same on both machines. Flags of `open` and requests of `ioctl` are where they differ.

One value is wrong: `O_TMPFILE` on arm64 is 0x410000 here, and 0x404000 in the kernel. The part 0x10000 asks for O_DIRECT on that machine, where it is O_DIRECTORY on amd64. Nothing in Gloss uses it.

{{table system-constants | Linux}}

The values were once compared with the headers of glibc and Linux for both machines, on 26 December 2026. Besides `O_TMPFILE` only those differed that count what a kernel has, such as `AF_MAX`, `RTM_MAX` and `SOMAXCONN`, and `MS_RMT_MASK`: a newer system has more. `MS_NOUSER` is the highest of 32 bits, which C takes for a positive number. Several hundred names were not in the headers that were included, most of them sizes and names that only this package has.
