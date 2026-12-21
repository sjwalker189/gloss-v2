# runtime: the runtime, and what is below the standard library

The code every Gloss program carries: the scheduler, the garbage
collector, the allocator, maps, channels and panics (`lib/`), and the
packages that came with it from Go and are still written in its style,
which the standard library is built on: `sync`, `strconv`, `math`,
`reflect`, `syscall`, `errors`, `slices`, `iter`, `cmp`, `unicode`,
`unsafe`, and `internal/...`. A program names them `std.runtime` and
`std.runtime.<name>` (`std.runtime.sync` is not `std.sync`, which is
the standard library's and is built on it).

- `lib/` is the package `runtime`, with its assembly and the headers
  that assembly includes (`textflag.h`, `funcdata.h`), which
  `scripts/install.sh` copies to `pkg/include`. `lib/cgo` and
  `lib/secret` are `runtime/cgo` and `runtime/secret`.
- Every other directory of `lib/` is a package with a path of its own:
  `lib/sync` is `sync`, `lib/internal/abi` is `internal/abi`.
- There is no `bin/`.

```sh
cd runtime
gloss build ./lib ./lib/sync    # compiles the runtime, and a package beside it
```

It has no tests of its own: every program is one, and the language
tests and the standard library's are what hold it. After a change to
`lib/` itself, build and run a program before installing (`gloss run
./docs/byexample/examples/hello-world` from the root): a toolchain
built with a broken runtime does not run. (`lib/unsafe` is the
compiler's own and is not built alone.)

It imports nothing outside itself: not the prelude, not `sys`, not
`std`. The compiler and the linker know its symbols by name, so a
package's path here does not change when its directory does.
