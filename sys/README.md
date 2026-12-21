# sys: the operating system

What the standard library asks the machine for: files, processes,
sockets and the clock (`lib/os`, `lib/host`), calls into C and
Objective-C (`lib/ffi`, `lib/objc`), atomics, and the window systems the
GUI draws on (`lib/wayland`, `lib/x11`, `lib/vulkan`, `lib/dbus`).
Programs import it as `std.sys.<name>`; it is experimental, and its API
is not under the compatibility promise.

- `lib/` is the library: `lib/os` is the package `gloss/sys/os`.
- There is no `bin/`.

```sh
cd sys
gloss test                  # every package
gloss test ./lib/ffi        # one
```

It is the lowest of the Gloss packages: it does not import the prelude
(which is built on it), and may import only the runtime's packages
(`std.runtime.syscall`, `std.runtime.unsafe`). The seam between Gloss and
the machine is here and in `runtime`, and nowhere else.
