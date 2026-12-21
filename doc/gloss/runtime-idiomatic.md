# The runtime in idiomatic Gloss

No-go step 5, the last open item in Toolchain and platforms. The user
chose on 6 Dec 2026 to go all the way: the runtime drops its
translated-code exemption (`types.isLegacyPkg`) completely, nil pointers
included. That reverses the 4 Dec decision to keep the exemption through
1.0. Done on 21 Dec 2026: see Where it stands.

## Scope

The runtime layer: `runtime` and `internal/runtime/...` (allocator, GC,
scheduler, maps, atomics, system calls), and the small `internal`
packages they stand on (`abi`, `goarch`, `cpu`, `bytealg`,
`stringslite`, and `core`, their prelude). `types.isRuntimeLayer` is
the list.

Not in scope: `runtime/debug`, `runtime/metrics`, `runtime/pprof` and
`runtime/trace`. Only the translated toolchain imports them; they are
Go's API, and they moved to `cmd/glossc/internal/golang/runtime/...` with
the rest of the toolchain's copy of Go's library. (That copy is gone
since 2026-12-21: what the toolchain uses of them is
`cmd/glossc/internal/pprof`, `rtrace` and `metrics`.)

## Where it stands (21 Dec)

Done. The runtime layer is out of `isLegacyPkg` and in `isShrunkPkg`:
the compiler checks it by Gloss's rules on every build, for every
target, and check's TestStd checks it with the standard library (111
of 111 packages). `runtime` and `gloss/std/sync` are `types.isTaskPkg`,
the two packages that may write `go`, `chan`, send, receive and
`select` among those the rules check.

Errors by Gloss's rules (`glosstool idiom -list`, one line an error,
with `GLOSS_OS` and `GLOSS_ARCH` for the Linux targets), other than
goroutines and channels in `runtime` (51 on each target, legal there
since step 8):

| After | darwin/arm64 | linux/arm64 | linux/amd64 |
|---|---|---|---|
| 6 Dec, bd9e4af774 | ~1,835 | | |
| 21 Dec, 8e9fd49e11 | 181 | 311 | 342 |
| sizeof of `T()` (d28341f78d) | 156 | 286 | 315 |
| the scheduler (ec28c12827) | 108 | 238 | 267 |
| a const that is a sizeof (ed618a05a1) | 104 | 230 | 259 |
| the allocator and the collector (d61929511f) | 56 | 182 | 211 |
| channels, select, timers, the rest (bc6cc9e649) | 0 | 131 | 160 |
| the Linux files (0fcd7b9249) | 0 | 0 | 0 |

The counts understated the work while it went on: each fix uncovers
the next layer.

What the layer still is, on purpose: of the base layer (`isBasePkg`),
with Go's names, internal/core for a prelude, and `uintptr` and
`rawptr` wherever unsafe is imported, which is most of it.

Still exempt (`isLegacyPkg`), and not this plan's: the Go-shaped
packages beside the runtime (`reflect`, `strconv`, `syscall`, `math`,
`sync`, `internal/strconv`, ..., and `runtime/cgo` and
`runtime/secret`), `gloss/...` for nil pointers, and the toolchain's
translated back end.

## Decisions

- **uintptr stays, with unsafe.** Gloss already has `uintptr` where
  `unsafe` is imported; since 6 Dec that is any file of a package that
  imports it, because uintptr values pass between a package's files.
  The two runtime packages that never imported unsafe
  (internal/runtime/math and gc) do now, for their word size.
- **A pointer that may be nil is `?*T`,** stored as a plain pointer.
  Unwrapping must not cost the runtime more than Go's nil check did, so
  the compiler narrows: after `p == None` returns, or inside
  `if p != None`, `p` is `*T`, as `is` narrows unions. No `.expect()`
  noise.
- **A lookup that a caller's own check makes certain doesn't return
  `?*T`.** internal/abi's Elem, Key and kind casts (StructType, ...)
  panic for a type of the wrong kind, as reflect's do, and the few
  callers that probed for nil test `Kind()` first; nearly every caller
  has switched on the kind already, and an Option would make each
  unwrap it. What may really be absent is an Option: `Uncommon()`,
  `Name.Bytes`. In unsafe code a `rawptr` converts to and from `?*T`
  (nil is None), as pointers that may be nil come from atomic loads
  and offsets into type data.
- **A runtime invariant that a value is present throws where it is
  read,** as Go's nil dereference would have crashed: a select case
  in the lock order has a channel (`scase.ch()`), a page with the
  specials bit has a span, `spanOfUnchecked` finds one. Lazy
  initialisation is `cached ?? make()` with the slow path in its own
  function (`stackpoolGrow`), and a lookup that can fail returns an
  Option of what it found (`findObject` gives `?heapObject`: base,
  span and index).
- **A struct that forwards to an embedded pointer keeps it as `*T`**
  (sweepLocked, liveUserArenaChunk): its methods are the embedding's
  forwarders, and the nil Go stored there only invalidated it.
- **g.m, m.curg and the P pointers say when they may be absent.** About
  280 sites use `gp.m.` and 140 `getg().m.` against about 20 that test
  it, so the design keeps the reads short where presence is an
  invariant and makes the tests honest where it is not:
  - `getg()` stays `*g`: code runs on a goroutine. The few places that
    can run with no g (signal handlers on foreign threads, early
    startup) call `getgOrNone() ?*g` instead.
  - `g.m`, `m.curg`, `m.gsignal`, `m.alllink`, `allm` and `sudog.g`
    become Options. A running goroutine always has an M, so
    `curm() *m` (the current M) replaces `getg().m`, and `gp.mp()`
    throws "g has no m" where the code requires one; a test of
    presence is `if val mp = gp.m`.
  - `m.g0` stays `*g`: every M is created with one.
  - The handle types `guintptr`, `muintptr` and `puintptr` return
    Options from `ptr()`, since 0 is their idle state. `m.p` is read
    through `mp.curp() *p`, which throws "m has no p" where Go would
    have dereferenced nil, and `mp.p.ptr()` remains for the tests.
  - Scheduler results that may find nothing (`runqget`, `globrunqget`,
    `findRunnable`'s parts, `netpollunblock`, `pidleget`, `mget`)
    return Options, and queue walks narrow the link in the loop condition
    as the other lists do.
  Each field is converted on its own, survey-driven, and committed after
  the suite.
- **Goroutines and channels stay in the runtime and gloss/std/sync.**
  They are what Gloss's tasks and channels are made of: sync.spawn and
  sync.Channel are `go` and `chan` underneath, and the runtime's own
  background goroutines (sweeper, scavenger, finalizers, mark workers,
  trace reader, signal handling) use them as sync does. A runtime
  spawn(f) helper is no replacement: the runtime may not allocate
  implicitly, and a closure passed to a helper escapes, where a `go`
  statement's closure is an explicit allocation. Step 8 gives these
  two packages their own predicate for `go`, `chan`, send, receive and
  `select`, instead of the translated-code exemption.
- **The runtime keeps its capitalised public names** (`runtime.GC`,
  `KeepAlive`, `SetFinalizer`) while the translated toolchain calls them;
  renaming them is part of moving the toolchain off Go's library (1.x).
  Those that carried Go's name are renamed already (`MaxProcs`, `OS`,
  `Arch`, `Root`, `Yield`, `ExitTask`: doc/gloss/migrating.md, section 8).

## Steps

Each step builds with the current bootstrap unless it says otherwise,
and is committed and pushed on its own after the full suite, the
self-host check and the bootstrap check.

1. The idiom passes (params, rawptr, unsafe, new). Done: bd9e4af774,
   268 errors.
2. Strict checking keeps the base layer's imports, prelude and names
   (`isBasePkg` ignores `strictPkg`), so the survey shows the runtime's
   own errors rather than import cascades. Done: 342f148920.
3. Move runtime/debug, metrics, pprof and trace to the toolchain's
   library. Done: their linknames name the new paths, and pprof's one
   pull of a runtime symbol is a push from the runtime, which old
   linkers accept.
4. `uintptr` (done: allowed package-wide with unsafe); `goto` (done:
   each is a labeled `for`, `continue L` back and `break L` forward;
   after a runtime edit, run a program before installing, since a loop
   that never exits hangs the toolchain at startup); `new` (done: `&T()`,
   and `&(&cell<T>(v: x)).v` for a value that is not a struct, since the
   runtime allocates only explicitly); complex numbers (done: the
   helpers the compiler calls for the toolchain's library take a
   complex value's parts, passed as the value is); channels and `go`
   (they stay: see Decisions); struct embedding (done: named fields,
   `_ sys.NotInHeap` for the not-in-heap marker); assignments to
   parameters and receivers (done: `var x = x`, `var self = self` in a
   value method that changes its copy). Types with no zero value are
   left to step 7: nearly all are structs with pointer fields.
5. Compiler: `?*T` narrows on `== None` and `!= None`, for locals and
   for selector paths with no write or call between the test and the
   use. Done (check/narrow.gl): the then block of `p != None`, the
   else of `p == None`, after `if p == None { return }`, the body and
   post statement of `for p != None`, the right of `&&` and `||`. A
   narrowed read is the Option's payload (unified writes it so), not a
   new variable, so `p = p.next` assigns the Option. An assignment to
   p ends it; a call or a store ends every selector path's; a loop
   ends, as it starts, what it assigns; a closure's body starts with
   nothing narrowed, and a name a closure assigns is never narrowed.
6. A bootstrap release, since the bootstrap compiler builds the runtime
   and the runtime can't use narrowing before one exists. Done:
   bootstrap-20261205-2931fafdd0.
7. Option moves down. The base layer has no prelude (gloss/core stands
   on the runtime), so the runtime had no `?T`, `None` or `Some`.
   - 7a. The compiler treats internal/core as a core package (its
     Option and Result are the core ones) and as the base layer's
     prelude: its pub names are in scope in every base package. Done:
     9ccc06e70a, then a bootstrap release.
   - 7b. internal/core holds Option, Result (with their methods),
     ContextError and the error helper; gloss/core re-exports them with
     generic aliases and sets the formatter internal/core prints
     payloads with. internal/core is a base package, so it spells
     Go's method names (`Error`, `Unwrap`) and the interfaces it
     satisfies see them. Then a bootstrap release.
   - 7c. Nil pointers to `?*T`, package by package: internal/abi first
     (done, with the rawptr conversion, e6c694b88b and a release),
     then internal/runtime and the small packages (done: a nil map is
     a None `?*Map` at the entry points the compiler calls, the map
     iterator's fields are Options, and an interface's type word is)
     (its accessors, Elem, StructType, Uncommon, Key, ripple into about
     330 call sites in reflect, runtime and the backend), then
     internal/runtime, then runtime by subsystem (scheduler,
     allocator, GC, the rest). Done in the runtime: sudog lists,
     channels, timers and synctest bubbles, heap spans; then, each
     with the runtime's code compared function by function before and
     after, the scheduler (ec28c12827), the allocator and the
     collector (d61929511f; malloc_generated.gl by hand, its
     generator not being in the tree), channels, select, timers,
     netpoll and the rest (bc6cc9e649), and the Linux files, for arm64
     and amd64 (0fcd7b9249). Two rules of the compiler changed for
     it: `unsafe.sizeof(T())` measures a type that has no zero value
     without making one (d28341f78d), and a const that is a sizeof is
     a constant (ed618a05a1).
8. Remove the runtime layer from `isLegacyPkg` and `isShrunkPkg`, with
   a predicate for the two packages that implement tasks (runtime and
   gloss/std/sync) keeping `go`, `chan` and `select`;
   TestStd checks it strictly from then on. It stays in `isBasePkg`: its
   prelude is internal/core (gloss/core stands on the runtime), it
   resolves its imports to the base layer, and it keeps the symbol
   names that assembly and linknames refer to. Done: 5ea58f9566,
   `types.isRuntimeLayer` and `types.isTaskPkg`. The layer's sources
   are accepted by the bootstrap release, which checks them by Go's
   rules, and by this compiler, which does not; both build the same
   code from them (the layer's listings are the same with the
   predicate off and on, on the three targets). One constant had to
   be respelled: by Gloss's rules `const n = len(T().field)` is a
   value computed at startup, where translated code had it folded
   (mProfCycleWrap, 513101627b).
