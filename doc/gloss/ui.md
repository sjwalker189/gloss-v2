# gloss/ui

A reactive interface library with renderers for any target. Code is in
`src/gloss/ui`; examples are in `misc/gloss/ui`.

## Layers

```
your code          components, and optionally your own primitives over
                   several renderers (misc/gloss/ui/portable)
renderers          gloss/ui/html   Div, Button, Input, ... ; renderToString, serve
                   gloss/ui/tui    Box, Text, Button, Input, Checkbox ; run, mount
                   gloss/ui/uitest El ; a recording renderer for tests
gloss/ui           signals, memos, effects, owners, context (key/use/provide),
                   nodes (text, textOf, dynamic, show, each, component, ...)
```

`gloss/ui` defines no elements, styles, layout or events. A renderer
brings all of these: it names an instance type `I`, which is the node of
its tree and implements `ui.Instance<I>` (`newText`, `newMarker`,
`setText`, `insert`, `remove`). It also defines primitives, which are
structs implementing `ui.Node<I>`. Primitives of different renderers
can't be mixed: a `tui.Box`'s children are `List<ui.Node<*tui.Elem>>`.

To target several renderers with one API, as react-native-web does, a
program writes its own primitives for each, behind a build tag.

## The reactive model

Signals hold values, memos derive values from them, and effects run code
that reads them. A read made while an effect or memo runs subscribes it
to the value it read.

- **Updates are glitch-free.** A `set` marks what depends on the value:
  direct dependents are marked dirty, and dependents of memos are marked
  for a check. Effects then run once, in creation order, so owners run
  before what they own. A memo is recomputed only when it is read and one
  of its sources changed, and an equal result stops the update there.
  `batch` defers effects until the batch ends.
- **Owners own effects and cleanups.** An effect running again first
  disposes of what it made during its last run. `root` makes an owner
  that its parent doesn't dispose of. `onCleanup` registers a function to
  run when the current owner is disposed of.
- **Runtimes.** A graph is a `ui.Runtime`, used from one task. That
  task names it in its implicit context (`withRuntime`). Signals and
  effects keep a pointer to their runtime, so reads and writes never look
  it up. Other tasks hand work to a runtime with `rt.post(f)`, and
  the renderer's loop runs it. Each live HTML session and each `tui.run`
  has its own runtime.

## Developing: `gloss watch -hot`

`gloss watch .` runs a program and builds and starts it again whenever a
file of its packages changes. A build that fails prints its errors and
leaves the running program alone.

With `-hot` the new program starts where the old one was:

- **Signals keep their values.** A runtime that is kept (`rt.keep(name)`;
  each live HTML session and each `tui.run` is) writes its signals'
  values, as JSON, whenever one changes, and the next program's signals
  start with them. Signals are matched by the order they are made in and
  by type: a signal an edit adds, moves or gives another type starts
  afresh. Only plain data is kept: numbers, strings, booleans, and the
  lists, maps and structs (of pub fields) of those. A signal holding
  anything else, such as a list of rows with signals of their own,
  starts afresh.
- **A live HTML page isn't loaded again.** Its stream of operations
  reconnects to the new server, which draws the page in place.
- **A program that isn't run by `gloss watch -hot` pays nothing**: `keep`
  does nothing unless `GLOSS_HOT` names the directory to keep state in.

## Nodes

A node is a description. Mounting it builds instances once.
Components run once too, untracked (`component`). After that, effects
change the tree in place: they set a text or an attribute, swap a
region (`dynamic`, `show`), or keep keyed rows (`each`, `eachKeyed`).
Keyed rows are moved by a longest-increasing-subsequence pass, so one
moved row costs one insert. There is no virtual DOM and no tree
comparison.

`mount` returns a function that lists the node's instances at the time
it is called. A region that changes includes its current contents, so
moving or removing a row also moves or removes what was mounted inside
it later.

Properties are `ui.Prop<T>`: `Unset`, `Static(v)` or `Reactive(() => v)`.
`ui.bind` applies a constant once and a reactive value in an effect,
skipping values equal to the last one applied. Event handlers are
`?fn(...)`.

Context: `ui.key(name, fallback)` makes a key, `provide(k, v, node)` gives
`v` to a subtree, and `ui.use(k)` reads it while components run.
Renderers use keys to offer services, such as `html.Location` and
`tui.quit`.

## Writing a renderer

1. Define the instance type and implement `ui.Instance<I>` on its pointer
   type. `insert` of an existing child must move it.
2. Define the primitives: structs with `ui.Prop` fields, handlers and
   `children List<ui.Node<I>>`. Each `mount` makes an instance, binds its
   properties with `ui.bind`, mounts its children with `ui.mountAll`,
   inserts the instance and returns `() => [e]`.
3. Re-export the core nodes for `I`: `text`, `textOf`, `show`, `each`,
   and the rest. Go can't infer `I` from an expected type.
4. Write a loop that owns a runtime: it takes events, runs handlers in
   `rt.batch`, runs `rt.posted()` functions, and then flushes changes
   (sends operations, redraws).

## Renderers

- **html.** `renderToString(node)` for static pages, `renderPage` for a
  whole document. `serve(app:, title:, head:)` serves an app live: each
  page view runs on the server in its own task and runtime, from
  the request for the page, which arrives rendered. A ~70-line script
  attaches to it (hydration: the server sends the ids of the page's
  nodes in document order) and then applies tree operations streamed as
  Server-Sent Events, POSTing events back. A stream for a session that
  no longer exists builds the page afresh. Operations are listed in
  `live.gl`. The page's path is `html.Location`. There is no
  WebAssembly. Element structs are generated by `gloss/ui/html/gen`.
  `<option>` is `OptionEl`, because `Option` is the prelude's type.
  Attributes named after keywords are fields of that name (`type`, `for`).
- **tui.** `Box` lays out children flexbox-like (direction, gap,
  padding, border, title, width, height, grow). `Text`, `Button`, `Input`
  and `Checkbox` are the other primitives. Tab and the arrow keys move
  the focus. A box's `onKey` gets the keys the focused widget doesn't
  handle. `run` uses `gloss/sys/os`'s terminal functions: raw mode, the
  alternate screen, and only changed cells redrawn. East Asian wide
  characters and emoji take two cells. `mount(app, w, h)` runs an
  interface without a terminal, for tests.
- **gui.** Native windows, drawing everything itself, in two parts.
  The core is the same on every platform:
  - elements and their flexbox-like layout, in points;
  - styles;
  - animation;
  - input and focus;
  - the accessibility tree;
  - the scene, a list of primitives;
  - the software renderer.

  A platform provides the window and its events, fonts, a GPU renderer
  of scenes and the bridge to its screen readers. macOS's (the `_darwin`
  files) has no cgo. `gloss/sys/objc` calls Objective-C through
  `gloss/sys/ffi`, and Objective-C calls back into Gloss through ffi's
  callbacks (`objc.defineClass` makes classes whose methods are Gloss
  functions).
  - **ffi.** `gloss/sys/ffi` calls C on darwin/arm64, linux/arm64 and
    linux/amd64. It provides:
    - `ffi.call(fn, args...)`, with up to 8 integer and 8 floating-point
      arguments in registers (on amd64 the 7th and 8th integers go on
      the stack);
    - `ffi.callback(f)`, a C function pointer running a Gloss function,
      which C may call during a call into C (256 of them). A panic in a
      callback comes out of the call;
    - `ffi.open(lib)` and `symbol(name)`, through dlopen and dlsym.

    On Linux there is no runtime/cgo, so ffi stands in for it. It sets
    `runtime.iscgo` and defines the runtime's cgo hooks (`_cgo_init`,
    `_cgo_thread_start`, `_cgo_setenv`, ...) in Gloss and assembly
    (`cgo_linux*.s`), so every thread is made by `pthread_create`. C
    then finds the C library's thread-local storage on all of them
    (errno, malloc's arenas, a driver's threads), and callbacks find
    `g` in it. Importing ffi makes a program dynamically linked against
    libc.so.6 (glibc 2.34 or later); other programs stay static. Its
    tests run on Linux in containers: build them with `GLOSS_OS=linux
    GLOSS_ARCH=arm64 gloss test -c ./gloss/sys/ffi`, then run the binary
    under `docker run --platform linux/arm64 debian:stable-slim` (and
    the same for amd64).
  - **Wayland.** `gloss/sys/wayland` speaks the Wayland wire protocol
    in Gloss, with no libwayland. It has the socket, fd passing,
    messages, per-object handlers, and memfd-backed shared memory.
    `wayland_linux.gl` is the Linux platform on top of it:
    - each window is an `xdg_toplevel` (title, app id, minimum size,
      full screen) with the compositor's decorations (xdg-decoration)
      where it offers them;
    - frames come from the software renderer, converted to ARGB8888 in
      `wl_shm` buffers, one frame per frame callback;
    - the scale is the compositor's preferred fractional scale
      (wp_fractional_scale_v1). The frame is drawn at that scale and
      shown at the window's size in points by a viewport (wp_viewporter).
      Without those, it's the surface's `preferred_buffer_scale`, or the
      largest scale of its outputs;
    - the seat's pointer and keyboard go to the window they're over or
      focused on. Wheels and touchpads send wheel phases (finger
      scrolling begins, and lifts at `axis_stop`). Keys go through the
      compositor's keymap (`gloss/sys/xkb`, dlopened libxkbcommon), with
      repeat done in the loop. Ctrl is the shortcut modifier, as Cmd is
      on macOS;
    - cursors are named (cursor-shape-v1). Where the compositor lacks
      that (or `GLOSS_GUI_XCURSOR` is set), they come from the Xcursor
      theme (`xcursor_linux.gl`): `XCURSOR_THEME` and the themes it
      inherits, in the icon directories, at the size nearest
      `XCURSOR_SIZE` times the scale, set by `wl_pointer.set_cursor`;
    - the clipboard is the data device's selection. Copying offers UTF-8
      text from a data source; pasting reads the selection's offer
      through a pipe. A field's selection becomes the primary selection,
      and the middle button pastes it where it's clicked;
    - drags from other programs reach `onDrop`: a `text/uri-list` as
      file paths, or text. `dragData` drags out through `start_drag`.
    - input methods speak text-input-v3. The text input is enabled
      while a field of the window has the focus, with the caret's
      rectangle for the candidate window. The input method's preedit is
      the field's marked text. Its commits are inserted, and its
      deletions of the text around the caret applied, at each `done`.

    - frames are drawn by Vulkan when there is a device (and
      `GLOSS_GUI_SOFT` isn't set), else by the software renderer.

    - the dialogs (`dialogs_linux.gl`, on X11 too): files are chosen
      through the desktop portal's FileChooser on the session bus, the
      desktop's own dialog. Its answer is a `Response` signal on a
      request path predicted from our name and a token, and subscribed
      to before asking. Alerts have no portal, so Gloss draws them in a
      modal window of their own. `misc/gloss/ui/linux/dialogs.sh` checks
      them with a stand-in portal (`linux/portal`) on sway and on Xvfb.

    - decorations are the compositor's where it draws them. Where it
      doesn't (GNOME, any compositor without xdg-decoration, or one
      that answers "client side"), Gloss draws them (`csd_linux.gl`):
      - a title bar with the title and buttons to minimize, maximize
        and close; the bar moves the window (`xdg_toplevel.move`), and
        a double-click maximizes it;
      - edges that resize the window (`resize`), with resize cursors;
      - with a hidden or transparent title bar, only the buttons, over
        the content's top right, reported as the title bar's height.

      `GLOSS_GUI_CSD=1` forces them.

  - **X11.** For desktops without Wayland, `x11_linux.gl` speaks the
    X11 protocol in Gloss (`gloss/sys/x11`: the connection, its cookie
    authentication, requests, and replies matched to them by sequence
    among the events).
    - A window is an X window (`WM_DELETE_WINDOW`, minimum size,
      `_NET_WM_NAME`). Its frames, drawn by Vulkan or the software
      renderer, go out by `PutImage` in bands of rows within the
      longest request.
    - Keys go through the server's keyboard mapping (keysyms, shifted
      and caps-locked; Latin-1 and Unicode keysyms to text). Ctrl is the
      shortcut modifier.
    - Buttons 4 to 7 are the wheel, and cursors come from the cursor
      font.
    - The scale is `Xft.dpi`'s over 96, and full screen is
      `_NET_WM_STATE`'s.
    - The clipboard is the CLIPBOARD selection: owned with
      `UTF8_STRING` and `TARGETS`, and pasted by `ConvertSelection`. A
      field's selection becomes PRIMARY, and the middle button pastes
      it.
    - Drag and drop is XDND, version 5 (`x11_data_linux.gl`). Windows
      are `XdndAware` and answer enter, position, leave and drop, taking
      a `text/uri-list` as paths, or text, from `XdndSelection`.
      `dragData` drags out: the pointer is grabbed, and the aware window
      under it is told.
    - Input methods are IBus's, over D-Bus (`ibus_linux.gl`): ibus-daemon,
      or Fcitx5's IBus frontend, found by `IBUS_ADDRESS` or the file
      ibus-daemon writes for the display. An input context is focused
      while a field is, told where the caret is, and given each key
      first. Its preedit is shown marked in the field, and what it
      commits is typed. `GLOSS_GUI_NO_IME` leaves it out.

    `misc/gloss/ui/linux/x11.sh [arm64|amd64]` runs the test app on
    Xvfb, typing and clicking with xdotool and checking the clipboard
    with xclip. It also drags between two app windows, and checks the
    primary selection both ways. Screen readers reach X11's windows
    through the same AT-SPI bridge as Wayland's. A stand-in IBus
    (`linux/ibus`) composes 你好 into a field.
  - **AT-SPI2.** `atspi_linux.gl` shows the accessibility tree to Linux's
    screen readers (Orca) on the accessibility bus. It speaks D-Bus
    through `gloss/sys/dbus`, a client in Gloss: EXTERNAL authentication,
    marshalling by signature, calls, replies, signals, and answering
    calls to exported objects.
    - The application embeds itself in the registry's desktop at
      `/org/a11y/atspi/accessible/root`. Its children are the windows
      (frames), and theirs the tree's nodes, one object each.
    - A node answers Accessible (name, role, states, parent, children,
      index), Component (extents in the window's points, hit testing,
      focus), Action (click, and its accessible actions), Value
      (sliders, progress), Text and EditableText (fields), and
      Properties.
    - Focus changes are sent as `state-changed:focused` events, and the
      live regions' and toasts' announcements as `Announcement` events.
      The loop polls the bus beside the compositor.

    The bridge works through the `A11yWindow` and `A11yHost`
    interfaces, which both Wayland's and X11's windows implement.
    `misc/gloss/ui/linux/atspi.sh [arm64|amd64]` reads the test app
    with pyatspi in a D-Bus session, as Orca would, on sway and then on
    Xvfb. It walks the tree,
    presses the button by its action, moves the focus and hears the
    event. `GLOSS_GUI_NO_ATSPI` turns the bridge off.
  - **Vulkan.** `vulkan_linux.gl` draws scenes as Metal's renderer does,
    sharing `gpu.gl` (the instance encoding and the glyph atlases).
    `gloss/sys/vulkan` dlopens the loader and lays Vulkan's structs out
    by hand.
    - `shaders/gloss.glsl` is the MSL translated to GLSL 450, compiled
      to SPIR-V (`shaders/*.spv`, embedded) by
      `misc/gloss/ui/linux/shaders.sh`. Change it with the MSL and
      shade.gl.
    - Fragments can't read the target in Vulkan. So primitives blend by
      the pipeline, over or plus, in runs. The blend modes that read the
      target draw one at a time, from a copy of it.
    - Groups (filters, masks, opacity, drop shadows) and backdrops get
      their passes, as on Metal. Images stay in the general layout, with
      a barrier between passes.
    - On Wayland, frames are drawn on a GPU worker task
      (`gpuworker_linux.gl`). The main thread builds the scene and hands
      it over with the `wl_shm` buffer it goes into. The worker draws it
      and wakes the loop through a pipe, and the loop commits the
      buffer; input is handled meanwhile.
    - Where the device can import the program's memory
      (`VK_EXT_external_memory_host`), the GPU's copy lands in the
      shared-memory buffer itself, with no readback copy. Buffers are
      rounded to whole pages for that. Elsewhere, and on X11 (which
      draws synchronously), the frame is read back.
    - `gpu_linux_test.gl` compares Vulkan's drawing with the software
      renderer's on Mesa's lavapipe, in the container
      `misc/gloss/ui/linux/vulkan/Dockerfile` builds.

    - Pipelines compile through a pipeline cache, kept between runs in
      `$XDG_CACHE_HOME/gloss`. lavapipe's own shader cache sits beside
      it, and takes a start from 2.5 s to 0.2 s.

    Not yet: dma-buf presentation, where the compositor reads the GPU's
    image with no copy at all. It needs a GPU to test, and containers
    have no DRM device.
    `misc/gloss/ui/linux/wayland.sh [arm64|amd64]` runs a test app on a
    headless sway in a container. It types into the app by a virtual
    keyboard (wtype), clicks by a virtual pointer (`linux/vptr`), and
    checks both arrived. It also checks the clipboard both ways, and
    the primary selection, against wl-clipboard. An input method in
    Gloss (`linux/ime`, input-method-v2) composes and commits text into
    a field. `linux/dnd`, a client that drags text or a file and takes
    drops, checks drags into the app and out of it. The decorations
    Gloss draws are checked on a floating window: resized by its edge,
    moved by its bar, closed by its button.
  - **Fonts on Linux.** `text_linux.gl` is the desktop's fonts, through
    `gloss/sys/fontlib`. That package dlopens FreeType, HarfBuzz and
    fontconfig when text is first measured; without them, the fonts are
    plain.
    - fontconfig maps a Font to a file: its family (sans-serif, serif,
      monospace) or name, weight and slant. It also finds a fallback
      font for a rune the font lacks. Emoji prefer a colour font.
    - Each word is laid out as CoreText does one. Its runs of one
      direction are put in the order they show (bidi.gl's rules, inside
      the word), with trailing spaces last, on the right. HarfBuzz
      shapes each run of one face in its direction (kerning, ligatures,
      marks, Arabic joining). Carets come from its clusters, and a
      ligature's width is shared among its runes.
    - FreeType draws glyphs with light hinting at a quarter of a pixel's
      offsets, and colour glyphs as images. A bitmap emoji font's strike
      is scaled to size. An italic the font lacks is slanted.
    - Pictures are PNG, decoded by `gloss/std/image/png`.

    The Linux goldens (`testdata/*-linux.png`) are made in the
    container `misc/gloss/ui/linux/Dockerfile` builds: Debian stable
    with DejaVu, Noto Color Emoji and WenQuanYi Zen Hei. Run
    `misc/gloss/ui/linux/test.sh [arm64|amd64] [flags]` for the suite;
    `GLOSS_GUI_UPDATE=1` remakes the goldens.
  - **Primitives.** Boxes have per-corner radii and round, cut or
    squircle corners. Borders are solid, dashed, dotted or double, and
    painted by any fill. Fills are a color, linear, radial and conic
    gradients, or animated effects: swirl, ripple, aurora, plasma and
    shimmer. Shadows drop or are inset. `shade.gl` shades a primitive per
    pixel; `metal_darwin.gl`'s MSL is the same functions, drawing
    instanced quads. Layout snaps edges to the screen's pixels.
  - **Pictures.** `Image` draws SVG and GIF itself, the same on every
    platform. Other formats (PNG, JPEG, ...) are the platform's.
    - SVG (`svg.gl`) parses the parts icons and illustrations use:
      paths with every command (arcs too), shapes, groups and `use`,
      transforms, fills and strokes (joins, caps, miter limits), even-odd
      and nonzero rules, opacity, and linear and radial gradients.
      `currentColor` is the Image's `color`. It is rasterized
      anti-aliased at the size and scale shown, so it stays sharp.
    - GIF (`gif.gl`) decodes every frame, with local palettes,
      interlacing, transparency and disposal. It animates on the main
      thread, all images in step, waking only for the next frame.
      With motion reduced it shows its first frame.
  - **Writing systems.** Words are shaped by the platform, right to left
    inside if they are. `bidi.gl` orders a line's words by Unicode's
    bidirectional algorithm, at the level of words:
    - a paragraph's direction is its first strong letter's, or the Text's
      `direction`;
    - numbers after right-to-left text stay left to right inside it;
    - neutrals between two words of one direction take it.

    Right-to-left paragraphs start at the right, and selection follows
    the words where they show. East Asian text breaks between
    characters, never before closing punctuation. `vertical` text runs
    in columns. A word too long for its line breaks at a soft hyphen,
    or by Liang's algorithm when `setHyphenation` has patterns (TeX's
    format; `gloss/ui/gui/hyphen/en` bundles American English's, from
    `hyph-en-us.tex`, and `en.use()` sets them).
  - **Text.** The platform shapes each line (on macOS, CTLine: kerning,
    ligatures, fallback fonts for emoji and other scripts, carets).
    Glyphs are rasterised one at a time and cached, by font, glyph, scale
    and quarter-pixel offset. Each glyph is placed to a quarter of a pixel
    on a whole-pixel baseline. Colour glyphs are RGBA, in a second atlas.
  - **Compositing.** As in a browser, animation doesn't need the main
    thread. The main thread publishes a `Frame` (`compose.gl`): the
    scene's primitives, and its layers. A layer is an element whose
    transition changes only its translation, scale and opacity; the frame
    holds the transition itself. The render thread has its own run loop
    and `CAMetalDisplayLink`. At each refresh it resolves the latest frame
    for the time it will be shown and draws it:
    - effects move;
    - layers animate;
    - it pauses when nothing changes.

    Colour, size, shadow and the controls' own animations run on the main
    thread, as in browsers.

    Scrolling is composited too. A scroll's content is a layer of the
    frame, and so is its bar's thumb. A wheel moves only the scroll's
    offset and hands it to the render thread, which moves the layers:
    nothing is laid out and no frame is made. The elements' places
    catch up once scrolling rests (0.15s), or at once when the pointer
    needs them. Scrolls that snap, bounce or have sticky children, and
    windows drawn by the software renderer, lay out and draw on each
    wheel, as before.

    The render thread draws only what changed (`damage.gl`). It keeps
    the last frame in a back buffer and fingerprints each primitive.
    The next frame's damage is the area of primitives that differ, plus
    effects that move with the time. Damage reaching a group or a
    backdrop takes in its whole region, since blurs read around them.
    It is drawn again, as at most four rectangles, each pass scissored
    to them. An unchanged frame isn't drawn at all.

    Groups, blurs and backdrops draw into textures the size of their
    region, not the window's. Blurs wider than 12 pixels take at most 25
    taps a pass, read between pixels. The software renderer does the
    same. With `GLOSS_GUI_DEBUG=1` the render thread also reports how
    much of the screen it redrew. `GLOSS_GUI_NODAMAGE=1` draws all of
    every frame, for comparison. In the todo app these took the GPU from
    5.4ms to 2.5ms a frame. Its animated blurs damage most of what
    changes, so there the gain is from the smaller textures and blur. The todo app's `-jank 300ms` blocks the main
    thread every second, to show the difference.
  - **Controls.** Box (with `onPress` it is a button), Text (wrapping,
    headings), Button, Input, Checkbox, Switch, RadioGroup and Radio,
    Slider, Select (with its menu), Segmented, Progress (determinate or
    not), Scroll, Spacer and TextArea (many lines: wrapping, line moves,
    scrolling). Input has:
    - a caret and a selection;
    - word and line moves;
    - the clipboard;
    - double and triple clicks;
    - the platform's input methods (`NSTextInputClient`).
  - **Overlays.** `Overlay` shows its children above everything else
    when `open`, though it lives where it is written in the tree (its
    content reactive and owned there).
    - **Placement:** it is placed against its parent: below, above,
      before, after, centred, or at a point (`placement`,
      `anchorAlign`, `offset`). It flips when there is no room and stays
      within the window.
    - **Pointer:** it is drawn last and the pointer finds it first.
    - **Modal:** a `modal` one dims the screen and takes the pointer;
      Tab stays inside it (`trapFocus` alone does that too). The focus
      moves in when it opens and back when it closes.
    - **Dismissing:** Escape, or a press outside that isn't on its
      anchor, calls `onDismiss`.

    `Popover` is an Overlay styled as a card. Menus are lists of
    `MenuItem`s (`item`, `checkItem`, `separator`, `submenu`), drawn by
    the screen above everything:
    - an element's `menu` opens below it on a press (Enter or Space);
    - its `contextMenu` opens at the pointer on a secondary click or a
      control-click;
    - the pointer and the arrows choose, and hovering or Right opens a
      submenu;
    - Escape and Left close a level;
    - the open menu is its owner's accessible menu.

    `tooltip` shows a label after the pointer rests 0.6s, and names an
    element that has no name of its own.

    `Dialog` is a modal Overlay in the middle of the window, styled as a
    card; screen readers see it as a dialog. Toasts come from
    `useToasts()`:
    - kinds: `info`, `success`, `warning`, `failure`, or `withAction`
      (an Undo);
    - they stack at the bottom right and go by themselves after a
      while, but not while the pointer is on them;
    - a click dismisses one;
    - screen readers announce them (an NSAccessibility announcement on
      macOS).
  - **Virtual lists.** `VirtualList` is a Scroll of `count` rows,
    `rowHeight` points each, that mounts only those in view (and a
    screenful beyond); `row(i)` makes row i, in the tree's context. The
    window of mounted rows moves only when the view nears its edge, so
    scrolling within it stays on the render thread. With 100,000 rows,
    scrolling to the middle and drawing takes about 2ms. Rows are one
    height.
  - **Tabs, grids and trees.**
    - `Tabs`: a strip of tabs and the chosen one's `panel(i)`. Left and
      Right move between tabs; screen readers see a tab group.
    - `DataGrid`: `columns` (`column(title, width)`: a width of 0 takes
      a share of what's left) and `count` rows of `cell(row, col)`,
      virtualized.
      - A header's press calls `onSort(col, descending)`; the program
        sorts what `cell` reads.
      - A row's press, or the arrows, Page Up/Down, Home and End,
        select it (`onSelect`). Selection scrolls into view.
      - Enter or a double press activates (`onActivate`).
      - Screen readers see a table of rows of cells.
    - `Tree`: `nodes` (`leaf`, `branch`), flattened to virtual rows, so
      large trees cost little.
      - The disclosure or Right expands a node; Left collapses it or
        goes to its parent.
      - Up and Down move, and a press or Enter selects (`onSelect`, with
        the node's id).
      - Screen readers see an outline.

  - **Fields and pickers.**
    - `NumberField`: a number within `min` and `max`. Typing is kept
      while it parses and set within range on Enter; Up, Down and its
      arrows step it.
    - `Stepper`: − and + by `step`, each disabled at its end.
    - `Split`: two panes sharing their space by `fraction`, moved by
      dragging the handle between them or, focused, the arrows.
    - `DatePicker`: a button opening a month's calendar, weeks from
      Monday, with today outlined. A press, or the arrows and Enter,
      chooses a day; Page Up and Down change the month. It uses
      `time.Date`.
    - `ColorPicker`: a swatch opening a saturation-and-value square and
      a hue bar (both dragged), a hex field and swatches.

  - **Pointers.** A pointer is a mouse, a finger or a pen; controls
    behave the same under each.
    - A Box's `onPointer` gets every event of a pointer pressed on it,
      captured to the release: its kind, phase, position in the box,
      pressure and a pen's tilt. On macOS, tablet events are pens
      (`setPointerDetail`).
    - Platforms with touch screens call `App.touch(id, phase, x, y)`:
      - a tap clicks;
      - a drag pans the scroll under it and flings on when let go,
        slowing, or drags a slider or handle;
      - a long press (0.5s) is a secondary click.

    Every element also takes the ARIA-like `accessibleRole`,
    `selectedState`, `expandedState` and `focusable` (a container
    taking the keys, or `focusable={false}`: pressed but not a Tab
    stop).
  - **Shared properties.** Every control takes those of:
    - looks: `fill`, `bg`, `border*`, `radius`, `corners`, `cornerShape`,
      `shadow(s)`, `opacity`, `dx`, `dy`, `scale`, `rotate`;
    - layout: `width`, `height`, `minWidth`, `maxWidth`, `grow`, `z`
      (drawn above siblings of lower `z`);
    - animation: `transition`, `layoutTransition`, `enter`, `exit`,
      `animation`;
    - overlays: `menu`, `contextMenu`, `tooltip`;
    - accessibility: `label`, `disabled`.

    The controls are drawn in a `Theme` (`light`, `dark`), set through
    `useTheme()`, and changing it animates every color.
  - **Animation.** A `transition` animates changes of an element's looks
    with an easing (ease, spring, bounce). `enter` and `exit` looks
    (`rise`, `pop`, `fade`, `collapse`) animate elements as they mount,
    and before they are removed. Collapsing shrinks the element's place in
    the layout. Presses ripple, and the controls animate their own states:
    the tick, the switch's knob, the segment's highlight, the progress bar,
    the focus ring and the menu.
    - `layoutTransition` glides an element to where layout moves it (a
      reordered row, one pushed by an insertion or a collapse), from where
      it shows; scrolling and moving parents don't start it.
    - Keyframe `animation`s play `Look`s. Their transform and opacity run
      on the render thread. Their paint (`fill`, `borderFill`, `border`,
      `radius`, `shadows`, text `color`), which replaces the element's,
      runs on the main thread. Each keyframe can have its own easing;
      `Steps(n)` ticks; `paused` holds an animation where it is. Enter and
      exit looks can set paint too.
  - **Motion and contrast.** `useReducedMotion()` and
    `useIncreasedContrast()` follow macOS's accessibility display
    settings, and apps can set them. With motion reduced, movement and
    size changes and layout transitions are immediate, enter and exit
    looks only fade, and animated effects hold still (a shimmer goes on).
    With contrast increased, the theme is drawn `contrasted()` and the
    focus ring is wider.
  - **Accessibility.** `access.gl` makes a tree of roles, names, values,
    states and actions from the elements:
    - controls, and texts and headings;
    - boxes that mean something: a `label`, a press, a radio group;
    - parts: segments, menu items.

    `ax_darwin.gl` shows it to VoiceOver through `GlossAXElement`, an
    `NSAccessibilityElement` subclass, and posts focus, value and layout
    changes. Each window has its own bridge.

    Three Box props reach deeper into screen readers:
    - `accessibleActions={[action("Delete", f)]}` adds custom actions
      (VoiceOver's Actions menu, VO-Cmd-Space), besides pressing;
    - `rotor="Unread"` lists the element in a rotor of that name. The
      view's rotors (NSAccessibilityCustomRotor) are Headings and Links,
      when there are some, and the named ones. VoiceOver moves through
      them in reading order, with its filter;
    - `live={Live.Polite}` (or `Assertive`) makes a live region: when
      what screen readers read of it changes, it's announced, politely
      after what is being said, or at once.

    `App.rotors`, `rotorItems`, `AXNode.actions` and `perform`, and
    `takeAnnouncements` and `takePoliteAnnouncements` let tests check
    all of it. `GLOSS_GUI_AXDUMP=1` prints the tree as NSAccessibility
    shows it, with custom actions, and walks each rotor as VoiceOver
    does. With `=act` it also presses, increments and sets values, and
    performs a custom action. Announcements are printed as they're
    posted. These were checked through NSAccessibility's own calls, not
    by listening to VoiceOver.
  - **The menu bar.** On macOS the window has the standard menus:
    - the app menu (About, Hide, Hide Others, Show All, Quit);
    - Edit (Undo, Redo, Cut, Copy, Paste, Select All), whose commands
      reach the focused control as their keys;
    - View, where AppKit adds Enter Full Screen;
    - Window (Minimize, Zoom, Close).

    The program adds its own menus between Edit and View with
    `useMenuBar(() => [topMenu(title, items)])`. They follow the
    signals they read, and an item's shortcut ("⇧⌘S") works whether or
    not the menu is open. Key events go to the menu bar first. Without
    a native bar, the core matches the shortcuts. Fields keep an undo
    history: typing coalesces, and ⌘Z and ⇧⌘Z step back and forth.
    `GLOSS_GUI_MENUDUMP=1` prints the built menu bar.
  - **Running.** `gui.run(app:, title:, width:, height:)` opens a window.
    It renders with Metal on the render thread, or with the software
    renderer on the main thread (`GLOSS_GUI_SOFT=1`, or no GPU). Frames
    are timed by display links. With `GLOSS_GUI_DEBUG=1`, both threads
    report their frame gaps every two seconds.
  - **Platforms.** `driver.gl` is the one loop every platform runs: it
    waits for events, runs what other tasks posted, opens the
    windows asked for, shows the key window's menus, closes windows, and
    serves each one. A platform provides two things:
    - a `Platform`: open a window, wait for and dispatch events, the key
      window, full screen, the modal dialogs;
    - a `Surface` per window: its clock, whether its display paces
      frames, whether it's still shown, its menus, its work between
      waits, and closing.

    The interface's side is the same everywhere:
    - **Events in:** the App's input methods (`pointerMove`/`Down`/`Up`,
      `wheel` with `setWheelPhase`, `touch`, `key`, `insertText` and
      `setMarked` for input methods, `dragOver`/`drop`, `pinch`,
      `swipe`, `contextClick`).
    - **Frames out:** `scene()` gives the primitives and layers for a
      renderer, and `frame()` is the software renderer's.
    - **Accessibility:** `axRoots`, `takeEvents`, `takeAnnouncements`,
      `takePoliteAnnouncements`, `rotors`.
    - **The rest:** a `Clipboard` and `Fonts` passed to `mountWith`, the
      cursor (`cursor()`), the menus (`menuBar`), and the window's state
      (`setWindowState`).

    `newPlatform` picks the platform: AppKit's on macOS; on Linux,
    Wayland's (when `WAYLAND_DISPLAY` is set), else X11's (when
    `DISPLAY` is); none elsewhere yet. A fake platform in `driver_test.gl` runs the loop headlessly.
  - **Window looks.** `runWith(app, WindowOptions(...))` and
    `openWindowWith` take a window's title, size, minimum size and
    looks:
    - `titleBar`: `Standard`, `Transparent` (the content runs under the
      title bar, and the title shows), or `Hidden` (only the window's
      buttons show);
    - `material`: `Sidebar`, `Window`, `Content`, `Titlebar`, `Menu`,
      `Popover`, `HUD` or `UnderWindow`. The window's background is then
      clear, and an NSVisualEffectView behind it shows the desktop,
      blurred (vibrancy) wherever the interface doesn't paint. Those
      frames are always drawn whole;
    - `fullScreen`: start in full screen.

    `useWindowState()` follows the window as a signal: `fullScreen`,
    `key` (dim a sidebar when the window isn't key), and
    `titleBarHeight`, how far a title bar comes over the content (pad by
    it). `toggleFullScreen()` takes the key window into full screen or
    out (View ▸ Enter Full Screen does too). A Box with `windowDrag`
    moves the window when pressed where nothing else takes the press.
    Double-clicked, it does what double-clicking a title bar does in the
    system's settings: zoom, minimize or nothing. That replaces a hidden
    title bar.
  - **Windows and dialogs.** `openWindow(app, title, width, height)`
    opens another window, cascaded from the last. The windows share the
    program's runtime, so a signal read in two windows updates both. The
    program ends when its last window closes. Quit closes them all, and
    setting `App.done` closes that window only. Each window has its own
    display link and compositor. Events go to the window they're for,
    and keys go to the key window. The menu bar shows the key window's
    menus. The modal dialogs return when answered:
    - `chooseFiles(OpenOptions(title:, types:, multiple:, directories:,
      dir:))` returns the chosen paths, none if cancelled;
    - `chooseSaveFile(SaveOptions(title:, name:, types:, dir:))` returns
      a path, if one was chosen;
    - `alert(message, detail, buttons...)` returns the index of the
      button pressed. The first button is the default, and "OK" is used
      when none are given.

    On Linux, files are chosen through the desktop portal, and alerts
    are drawn by Gloss. Elsewhere these return nothing for now.
  - **Drag and drop.** These props on a Box work with other programs
    (Finder, a browser) and between windows:
    - `onDrop={d => ...}` takes the files (`d.files`, paths) and text
      (`d.text`) dropped on it, and reports whether it took them;
    - `onDropHover={over => ...}` hears a drag come over it and leave,
      so it can light up;
    - `dragData={() => Some(DragData(text:))}`, or `files:`, drags the
      element out once a press moves 4 points. The press then doesn't
      click. Files drag with their Finder icons, and text with a symbol.

    In tests, `App.dragOver`, `dragLeave` and `drop` stand in for the
    platform. Dragging within a window is still `onDrag`'s job.
  - **Trackpad gestures.** Scrolling knows its phase: fingers on the
    pad, lifted, or the momentum after them (`WheelPhase`, which the
    platform reports through `App.setWheelPhase`).
    - A bouncing scroll stretches only under the fingers and holds the
      stretch while they rest. When they lift, it springs back (or
      snaps).
    - Momentum that runs past an end overshoots a little, by its speed,
      and the rest is dropped as the scroll springs back.
    - `onPinch={p => ...}` on a Box follows a pinch and turn:
      `p.scale` and `p.rotation` (degrees, counterclockwise) since it
      began, its centre, and its phase. It comes from the trackpad's
      magnify and rotate events, or from two fingers on a touch screen.
    - `onSwipe={d => ...}` hears a swipe (`SwipeDirection`, the way the
      content is pushed). That is a scroll gesture of 60 points or more,
      mostly one way, that no scroll moved for, or a three-finger swipe.
  - **Tests.** `gui.mount(app, w, h, scale)` runs an interface without a
    window: `click`, `press`, `typeText`, `wheel`, `advance`, `settle`,
    `frame` (the software renderer's pixels) and `accessibility` (the
    tree).

  - **Tooling.**
    - `gloss/ui/gui/guitest` compares an interface with golden PNGs, one
      per platform. `GLOSS_GUI_UPDATE=1` writes them anew.
    - The inspector (Cmd-Option-I in any window) highlights elements and
      shows the tree, layout, style and frame timing.
    - `misc/gloss/ui/guidev` reloads an app when its sources change. The
      window's frame, the theme and values given to `gui.persist` are
      kept.

  `misc/gloss/ui/gallery` shows every control, layout, style and
  animation, each sample live beside its source. `misc/gloss/ui/todo-gui`
  is a stress test of all of it. `-demo` plays a scripted session.

## A first GUI app

A window is a function returning a node. Signals hold the state; an
attribute or `{...}` that reads one follows it:

```gloss
import std.os;
import std.ui;
import std.ui.gui.*;

fn app() Node {
	val th = useTheme();
	val count = ui.signal(0);
	return <Box grow={1} padding={24} gap={12} align={Align.Center} justify={Justify.Center} bg={th.get().bg}>
		<Text heading={1} size={28} weight={Weight.Bold}>Clicked {count.get()} times</Text>
		<Button onPress={() => count.update(n => n + 1)} fill={linear(135, blue, violet)} color={white}
			hover={Sheet(scale: Some(1.05))} transition={transition(0.15)}>Click me</Button>
		<Switch checked={th.get().dark} onToggle={d => th.set(if d { dark } else { light })}>Dark</Switch>
	</Box>;
}

fn main() {
	if val err = run(app: app, title: "Counter", width: 420, height: 300); err != nil {
		os.stderr.writeString(err.error() + "\n");
		os.exit(1);
	}
}
```

- **Run it** with `gloss run .` in its directory. Run it with
  `gloss run ./misc/gloss/ui/guidev <dir>` to rebuild and restart it as
  you save. Cmd-Option-I opens the inspector.
- **Test it** without a window. `mount` runs the interface, and
  `guitest.golden` compares its pixels with `testdata/<name>-<os>.png`
  (`GLOSS_GUI_UPDATE=1` writes them):

  ```gloss
  pub fn testCounter(t: *testing.T) {
  	val a = mount(app, 420, 300);
  	a.settle();
  	a.clickText("Click me");
  	a.settle();
  	if val None = a.find("Clicked 1 times") {
  		t.fatal("the count didn't change");
  	}
  	guitest.golden(t, "testdata", "counter", app, 420, 300);
  }
  ```

- **Find what to use** in `misc/gloss/ui/gallery` (`gloss run .`; toggle
  a sample's Source to see its code), and in the CSS table below.
  `-render dir` writes each of its sections as a PNG.

## Styling the GUI, as CSS does

gloss/ui/gui's elements take properties that match CSS's. They are
plain properties and values, not selectors and cascades: a `Sheet` is a
reusable set of them.

| CSS | gloss/ui/gui |
|---|---|
| `background` | `bg`, `fill`: colors, `linear`, `radial`, `conic` (8 stops; `repeating()`, `oklab()`), animated `effect`s |
| `border`, per side | `border`, `borderColor`, `borderFill`, `borderStyle` (solid, dashed, dotted, double); `borders`, `borderColors` |
| `border-radius`, `corner-shape` | `radius`, `corners`; `cornerShape` (round, cut, squircle) |
| `outline` | `outline` (width, color, offset, style) |
| `box-shadow` | `shadow`, `shadows` (inset or not) |
| `opacity`, `isolation` | `opacity` (a group's: children don't show through each other), `isolate` |
| `mix-blend-mode` | `blend` (multiply, screen, overlay, darken, lighten, dodge, burn, hard and soft light, difference, exclusion, plus) |
| `filter` | `filter`: `Blur`, `Brightness`, `Contrast`, `Saturate`, `Grayscale`, `Sepia`, `Invert`, `HueRotate`, `DropShadow` |
| `backdrop-filter` | `backdrop`: the same filters on what is behind (frosted glass) |
| `mask` | `mask`: a fill whose alpha masks the element |
| `transform`, `transform-origin` | `dx`, `dy`, `scale`, `rotate`, `skewX`, `skewY` (children inherit them); `origin` |
| `transition` | `transition`; `transitions` per channel (`on(Channel.Opacity, …)`); easings `Bezier` (cubic-bezier), `SpringOf` (physical, keeping velocity) |
| `@keyframes`, `animation` | `animation`: keyframes of transform and opacity (on the render thread) and of fill, border, radius, shadows and text color; iterations or forever, alternating, per-keyframe easing, `paused` (`animation-play-state`); `spin`, `pulse` |
| `steps()` | `Easing.Steps(n)` |
| View Transitions, FLIP | `layoutTransition`: elements glide to their new places in layout |
| `prefers-reduced-motion`, `prefers-contrast` | `useReducedMotion()`, `useIncreasedContrast()`: the system's settings, applied by the renderer too |
| `@starting-style`, exits | `enter`, `exit` (`rise`, `pop`, `fade`, `collapse`) |
| `:hover`, `:focus`, `:active` | `hover`, `focusStyle`, `pressed`: Sheets applied in the state, animated |
| classes | `sheet`: a Sheet applied before the element's own properties |
| `display: flex` | Box: `direction`, `wrap`, `justify` (start, center, end, between, around, evenly), `align`, `gap`; items: `grow`, `shrink`, `basis`, `alignSelf`, `order` |
| `display: grid` | Box `columns` (`Px`, `Fr`, `Auto`); items `span` |
| sizes | `width`, `height`, `widthPct`, `heightPct`, `minWidth`, `maxWidth`, `minHeight`, `maxHeight`, `aspectRatio`; `margin`, `margins`; `padding`, `padX`, `padY`, `pad` |
| `position` | `position` (relative, absolute, fixed, sticky) with `top`, `right`, `bottom`, `left`; `z` |
| `overflow` | `clip`; Scroll (`horizontal`, `both`, `snap`, `bounce`) |
| fonts and text | `size`, `weight`, `bold`, `italic`, `family`, `font` (by name), `tracking`, `color`; Text `wrap`, `align` (start, center, end, justify), `lineHeight`, `maxLines` (ellipsis), `underline`, `strike`, `textShadow`, `selectable`; `Span`s within a Text (styled runs; with `onPress`, links) |
| `text-decoration` | `underline`, `overline`, `strike`; `decorationStyle` (solid, double, dotted, dashed, wavy), `decorationColor`, `decorationThickness` |
| `background-clip: text` | `textFill`: a gradient or effect across the whole text |
| `text-transform` | `textTransform` (upper, lower, capitalize) |
| `direction`, `unicode-bidi` | right-to-left and mixed text by Unicode's bidirectional algorithm; Text `direction` (auto, left to right, right to left) |
| `writing-mode: vertical-rl` | Text `vertical`: columns right to left, East Asian characters upright, others turned |
| `hyphens`, `&shy;` | soft hyphens break words (shown as "-"); Text `hyphens` (manual, auto, none); `setHyphenation(patterns)` gives auto TeX's patterns; `gloss/ui/gui/hyphen/en`'s `en.use()` sets English's |
| `line-break` (CJK) | lines break between East Asian characters, not before closing punctuation |
| `cursor`, `pointer-events` | `cursor`, `pointerEvents` |
| `prefers-color-scheme` | windows follow the system's appearance (`useSystemDark()`); `useTheme()` sets the theme |
| `<img>`, inline `<svg>` | `Image` (`src`: a file, or SVG markup; `fit`: cover, contain, stretch; `color`: an SVG's `currentColor`). SVG and GIF are drawn by Gloss; other formats by the platform |

The `gpu_darwin_test.gl` tests draw scenes of all of these with Metal
offscreen and with the software renderer, and compare them pixel by
pixel. The todo app's `-render file.png` draws it without a window.

## Element syntax

Elements are part of the language (GLOSS.md, "Elements"). The compiler
lowers them in the type checker (`types2/gloss_element.gl`), by the
types of the tag's fields, before anything in them is checked:

| Written | Lowered |
|---|---|
| `<Div class="x" onClick={f}>...</Div>` | `Div(class: .Static("x"), onClick: Some(f), children: [...])` |
| `attr="text"` or bare `attr`, field `Prop<T>` | `.Static("text")`, `.Static(true)` |
| `attr={e}`, field `Prop<T>` | `.Reactive(() => e)`; an effect that reads no signal is dropped after its first run, so a constant costs nothing |
| `attr={e}`, field `?T` | `Some(e)` (`{None}` as it is) |
| `type="text"` | `type: ...`: fields may be named by keywords |
| `data-id="x"`, a name no field has | `attrs: {"data-id": ...}` |
| text between tags | `ui.text<I>("...")`, with white space trimmed as in JSX |
| `{e}` between tags | `ui.child<I>(() => e)`: a node, a list or sequence of nodes, an Option of one, or any value shown as text, followed reactively |
| `<Counter start={1}/>`, `Counter` a function (or `<counter/>`, for a `fn counter`: a function tag is written as the function is declared) | `ui.component<I>(() => Counter(start: 1))` |
| `<>...</>` | `ui.fragment<I>(...)`, with `Node<I>` the expected type |

`I` comes from the field's (or function result's) type `Node<I>`, and
`text`, `child`, `component` and `fragment` from that type's package,
found through the type (the file needn't import gloss/ui: the compiler
imports it in full when a file reaches it only through a renderer).
Tags resolve by scope like any other name.

## Limits

- **GUI renderer.**
  - Windows are macOS's only, on arm64. Other platforms compile the core,
    with plain fonts, and `run` returns an error.
  - A TextArea scrolls to follow the caret, not with the wheel.
  - SVG has no text, embedded images, filters, masks, clip paths,
    patterns, markers or CSS selectors. Animated PNG and WebP aren't
    decoded.
  - Layers aren't rasterized apart: a moving layer's primitives are
    shaded again each frame (scrolling, transitions). Unchanged areas
    come from the back buffer.
  - Clips in three or more frames (nested inside differently turned
    elements) keep the inner two: the outermost is dropped.
  - Keyframes of paint and layout transitions draw on the main thread
    (as browsers draw colour animations). A layout transition moves an
    element; a change of its size is immediate.
  - There is no `:hover` on selectors (no selectors): state sheets are
    per element.
  - While a modal dialog is open (`alert`, the file panels), the windows
    don't animate: their loop waits for the dialog.
  - Bidirectional text is ordered by words. Explicit embeddings and
    isolates (LRE, RLI, ...) aren't read, and a word mixing directions
    is shaped by the platform as a whole. Inputs' carets are the
    platform's.
  - Vertical text has no selection or carets, and its sideways runs
    aren't shaped vertically (no vertical glyph forms).
  - Only American English's hyphenation patterns are bundled
    (`gloss/ui/gui/hyphen/en`, TeX's `hyph-en-us.tex`): other languages'
    need `setHyphenation` with their TeX patterns, and the patterns are
    one language for the whole program, not per Text.
  - Touch is one finger at a time: pinching and rotating, and the
    trackpad's gestures (macOS completeness), aren't read yet.
  - Calls from C into Gloss must come from a thread inside a call into C,
    as AppKit's do.
- **Hydration.** The HTML parser must build the tree the server has:
  markup it rearranges (a `<div>` inside a `<p>`, text directly in a
  `<table>`) won't attach.
- **Go packages.** `gloss/ui/html` imports Go's `net/http`,
  `encoding/json` and `crypto/rand`; there are no Gloss versions yet.
