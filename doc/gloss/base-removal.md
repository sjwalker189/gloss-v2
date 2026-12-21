# Removing the base layer

The base layer is Go's standard library translated to Gloss with Go's rules
(src/archive, src/bytes, ..., src/vendor). The decision (2026-11-27): delete
it, except the runtime, replacing what Gloss uses with Gloss.

Outcome: the OS layer, testing, net, DNS, url and HTTP were rewritten
natively (stages 1 to 3). For the rest, the second decision
(2026-11-27) was to relocate rather than rewrite: what remains of Go's
library was the tree's own implementation under `gloss/internal`, behind
the v2 API, and got native a package at a time. On 2026-12-04
gloss/internal went (stage 7): the standard library, gloss/sys, gloss/ui
and the tools are native, and the translated toolchain kept the 85 Go
packages it still used in `cmd/glossc/internal/golang`. On 2026-12-21 that
copy went too (stage 8). The root holds only the runtime layer, the
toolchain (`cmd`) and `gloss`.

## What stays: the runtime layer

The runtime and what it is built on (`gloss list -deps runtime reflect
syscall`): runtime and runtime/*, reflect, syscall, sync, sync/atomic,
errors, iter, math, math/bits, strconv, unicode, unicode/utf8, unsafe and
the internal/* packages they import (abi, bytealg, cpu, goarch, ...): 43
packages. Gloss's own packages reach the operating system through syscall
and the runtime's hooks (os.runtime_args, syscall.runtime_envs, time.Sleep,
os/signal.signal_enable, internal/poll.runtime_poll*), never through the
rest of the base layer.

## What goes: 294 packages, 234 of them in use

`gloss list -deps -test gloss/... cmd/...` minus the runtime layer: 188 are
used by the library (`gloss/...`, mostly through facades: http over
net/http, json over encoding/base64, testing, gloss/sys over os, time,
io/fs and os/signal) and 46 more only by the toolchain.

| Group | Packages | Replacement |
|---|---|---|
| Operating system | os, os/exec, os/signal, io/fs, path/filepath, internal/poll, internal/syscall/unix, time | a native OS layer in gloss/sys over syscall and the runtime's hooks; fs, os, process, time and io on it |
| Tests | testing, testing/internal/testdeps, internal/testlog | a native testing package, and the test main `gloss test` writes |
| Network | net, net/netip, net/url, net/textproto, net/http (+ http2, httptrace, ...), x/net | native sockets on the OS layer and the runtime's poller; native HTTP/1.1; DNS; TLS from the ported crypto |
| Libraries | bufio, bytes, strings, sort, slices, maps, container/*, compress/*, hash/*, encoding/*, regexp, math/big, math/rand, text/*, html, image/*, mime/*, uuid, crypto/*, x/crypto, x/text | the Gloss ports of the `stdlib` branch (glosstool port + idiom pass), brought up to date, under gloss/std (internal where the v2 API covers them) |
| Toolchain only | go/*, debug/*, archive/zip, flag, internal/buildcfg, pkgbits, exportdata, platform, gover, goversion, txtar, diff, profile, xcoff, zstd, ... | moved into cmd/glossc/internal as part of the compiler's own translated code; the go command's module download (net/http, crypto/tls, x509, zip) removed, as Gloss has no modules |

Then the compiler and tools import the v2 library (fs, os, process, text,
cli, json, regex, ...) or their own internal packages instead of
`golang/P`; the Go-shaped gloss/std ports (fmt, strings, strconv, ...) go
once nothing uses them; `golang/` imports and the base layer's
directories are deleted.

## Stages

1. Native OS layer in gloss/sys; fs, os, process, io, time on it.
2. Native testing.
3. Network: sockets, DNS, HTTP/1.1; TLS with ported crypto.
4. Libraries from the `stdlib` branch ports.
5. Toolchain: internal copies, module download removed, call sites moved
   to the v2 library.
6. Delete the base layer outside the runtime layer, and the `golang/`
   import prefix.

Progress is measured by the number of base packages outside the runtime
layer that `gloss/...` and `cmd/...` still depend on: 234 at the start.

## Status

| Stage | State |
|---|---|
| 1 | done: gloss/sys/host (args, env, files, directories, processes, signals, clocks, build info) over syscall and runtime hooks; io, fs, os, process and time native on it (time with its own TZif and POSIX TZ zones); context deadlines are monotonic (Mono). Bridges left for stage 3: io/io_go.gl, sync.toGoContext. glossc fixes found on the way: match as a switch-expression arm, conversions of switch/match values, importcfg packagefile before importmap, struct field tags |
| 2 | done: gloss/std/testing is native (T, B, F, M, subtests, examples, benchmarks with b.loop, the -test.* flags, the test log for the cache, the timeout); the program gloss test writes imports it and gives it fmt and regex (Deps), since their tests import testing; examples are found in .gl files; gloss/sys/testing is deleted. Not supported: coverage, fuzzing beyond the seed corpus, parallel tests (they run one at a time) |
| 3 | done: sockets on the runtime's poller in gloss/sys/host (internal/poll's linknames, deadlines from the context); net native (IPv4/IPv6, TCP, UDP, /etc/hosts, a DNS client over UDP and TCP from resolv.conf); url native (RFC 3986 parsing and resolution); http native (HTTP/1.1 server with keep-alive, chunked bodies, files with Range and If-Modified-Since, events, shutdown; client with pooling and redirects; WebSocket); io.BufferedReader. Bridges left for stage 4: TLS from Go's crypto/tls (http/tls_go.gl), gzip in http's compress, sql's context (sql/context_go.gl) (io/io_go.gl is gone: fmt and strings use gloss/std/io, the toolchain's translated code golang/fmt). http.raw and toGo* are gone; http.chunks streams a body |
| 4 | done, by relocation (2026-11-27 decision): the 292 packages outside the runtime layer moved from src/P to src/gloss/internal/P. The go command and glossc resolve the tree's imports there (gloss/std/P, then the runtime layer, then gloss/internal/P); code outside the tree can't import gloss/internal. Runtime linknames, assembly symbols and the compiler's and linker's special paths follow. Bootstrapping across the move needs a toolchain from commit 044a653d6b or later (it resolves gloss/internal) |
| 5 | done: Gloss-native code moved to the v2 API where it bypassed it (ui/html's live server on http, ui/tui and html/gen on the host layer and io, the portable example's web target). The translated toolchain keeps Go's API, now gloss/internal's; the go command's module code stays (unused: Gloss has no modules). Implementation imports of gloss/internal remain behind the v2 API (crypto, regexp, compress, math/big, encoding, TLS) |
| 6 | done: no base-layer directories remain at the root but the runtime layer; golang/P names the runtime layer (and, inside the tree, gloss/internal/P) |
| 7 | done 2026-12-04: gloss/internal deleted. Nothing outside the toolchain imported 132 of its 247 packages (Go's net, net/http, crypto/tls, x509, image, text/template, database/sql, coverage, ...): deleted, with runtime/coverage. gloss/std/fmt orders map keys itself (no internal/fmtsort); testgloss, guidev, gallery, todo-gui and the by-example generator run on gloss/std; the toolchain's SHA-256, HMAC, zlib and CRC-32 are gloss/std's (so Go's crypto goes too). The 85 packages the translated toolchain still uses (fmt, os, io, bufio, bytes, go/constant, debug/elf, encoding/json, math/big, regexp, ...) moved to src/cmd/glossc/internal/golang, resolved only there: golang/P outside the toolchain names the runtime layer. Bootstrapping across the move needs a toolchain from commit 781004f3f6 or later (it resolves cmd/glossc/internal/golang) |
| 8 | done 2026-12-21: cmd/glossc/internal/golang deleted. The toolchain replaced the copy a group at a time with packages of its own in cmd/glossc/internal, each holding what the toolchain called and no more: fmt, log, flag, pathx and extcmd (subprocesses, on gloss/std's process); stream, bufstream, bytesx and binary (Go-shaped readers and writers, which the back end is written against); pprof, rtrace and metrics (the runtime supplies some of their functions); and last osfile, in place of os: files with stream's shapes and Go's error texts ("open x.o: no such file or directory") over gloss/sys/host and syscall, the program's arguments, environment and exit from gloss/std's os. The checker, the build and the linker still resolve the copy's paths (golang/P inside the toolchain tries cmd/glossc/internal/golang/P first), so that a bootstrap release made from this tree builds a tree that has the copy; that goes when no branch has it. The runtime still pushes its hooks to the copy's names (cmd/glossc/internal/golang/os.runtime_args, .../time.now, .../internal/poll.runtime_pollOpen, ...): gloss/sys/host pulls them by those names |
| TLS | done 2026-12-04: gloss/std/crypto/tls (TLS 1.3 and 1.2, client and server, ECDHE with AES-GCM and ChaCha20-Poly1305), crypto/x509 (parsing, chain verification, name constraints, the macOS trust store and Linux bundles), crypto/pem, RSA-PSS and PKCS #1 signing and ECDSA signing are native; http/tls_go.gl is gone, and gloss/std, gloss/sys and gloss/ui import no golang/ package |
