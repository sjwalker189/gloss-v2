# std: the standard library

The packages a Gloss program imports as `std.<name>`: `std.fmt`,
`std.json`, `std.http`, `std.crypto.sha256`. They are written in Gloss,
on the prelude, on `sys` for what the operating system does, and on the
runtime's packages (`std.runtime.sync` is the `sync` that `std.sync` is
built on). [The reference](../docs/reference) is generated from them.

- `lib/` is the library. `lib/fmt` is the package `gloss/std/fmt`, which
  programs import as `std.fmt`. The directories named `internal`
  (`lib/internal`, `lib/crypto/internal`) are for the standard library
  and the toolchain only.
- There is no `bin/`.

The project is named `gloss/std`, but its packages do not take their
paths from that name as another project's would: the toolchain knows
where the standard library is (`compiler/lib/internal/importpath`), and
no project lists it in `[dependencies]`.

```sh
cd std
gloss test                  # every package
gloss test ./lib/json       # one
gloss test gloss/std/json   # the same, by its path, from anywhere
```

It may import the prelude (implicitly, as every package does), `std.sys`
and `std.runtime`. It imports nothing of `ui`, `compiler` or `tools`.
Compatibility is promised for what `lib/` exports
([docs/compatibility.md](../docs/compatibility.md)).
