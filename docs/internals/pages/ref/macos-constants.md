title: Constants of the package syscall on macOS
tab: macOS constants
chapter: R.35
place: 4
need: Reference. A listing, made from the source each time the site is. The compiler and the runtime do not need it.
search: Every constant that the Gloss package syscall has on macOS, by name, with its value: address families, open flags, socket options, terminal modes, routing messages and the rest.

The package `syscall` names what the calls of macOS take. This is a listing for looking up; only the few that `std` uses matter to a rebuild. Errors are [on another page](system-structures.md#errors), and [signals](signals.md) on theirs.

{{table system-constants | macOS}}

The values were once compared with the headers of macOS, on 26 December 2026. Those that count what a system has were smaller here than there: `AF_MAX`, `EVFILT_SYSCOUNT`, `EVFILT_THREADMARKER` and `NET_RT_MAXID`. `IPV6_FRAGTTL` is 120 here, in half seconds, and 60 there, in seconds. 64 names were not in the headers that were included.
