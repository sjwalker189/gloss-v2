# ui: user interfaces

One model of an interface, signals and the elements that read them
(`lib/`), and three places to show it: `lib/html` (pages rendered on
the server and made live in the browser), `lib/tui` (the terminal) and
`lib/gui` (native windows, drawn by Gloss itself on Metal or Vulkan).
Programs import it as `std.ui` and `std.ui.<name>`; it is experimental,
and its API is not under the compatibility promise.
[docs/ui.md](../docs/ui.md) describes it.

- `lib/` is the library: `lib/` itself is the package `gloss/ui`, and
  `lib/gui` is `gloss/ui/gui`.
- `bin/` has the demos, each a program: `bin/gallery` (every control),
  `bin/todo-web`, `bin/todo-tui` and `bin/todo-gui` (one application
  three ways), `bin/guidev` and `bin/portable`.
- `tests/linux` runs the GUI's tests in a Linux container, under X11
  and Wayland.

```sh
cd ui
gloss test ./lib/...        # the library's tests
gloss run ./bin/gallery     # a demo
gloss build                 # every demo, into this directory
```

It may import the standard library, the prelude, `std.sys` and
`std.runtime`. Nothing in `std` imports it.
