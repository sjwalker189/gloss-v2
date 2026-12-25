title: Runtime settings, wait reasons, lock ranks
tab: Runtime settings
chapter: R.33
need: Reference. Names, defaults, texts and orders are read from the runtime's source each time the site is made; what each is for is written by hand.
search: What the environment sets in the Gloss runtime, with every setting of GLOSS_DEBUG and its default, the reasons for which a task waits and their texts in a traceback, and the order in which the runtime's locks may be taken.

## The variables

The runtime reads these when the program starts, except `GLOSS_ROOT`. [[Settings => 7.6]] has the code, and why some of them are read before there is an allocator.

{{table settings-variables}}

A program that runs with more rights than who started it, by its file's setuid bit, behaves as if `GLOSS_TRACEBACK` were `none`.

## GLOSS_DEBUG

The value is a list, `gctrace=1,schedtrace=1000`. It is read from the left, and a later setting wins over an earlier one. Values are whole numbers of 32 bits. A part without `=`, a value that is no number, and a name that the runtime does not know are passed over without a word. No package of the library has settings here, as those of Go have. Settings that the linker put into the program are read before those of the environment.

{{table settings-debug}}

The runtime looks at the variable again when the program changes it. Then only the settings with a *yes* under *Can change later* are taken over, and the list is read from the right, the first of a name being the one that counts. One of these that is not in the new list becomes 0. That is so for `tracebacklabels` too, which is 1 without the variable.

`gccheckmark`, a debugging aid, turns `asyncpreemptoff` on, because the stack of a task that was interrupted is read word by word, and what looks like a pointer there counts as one. The second marking could then find an object that is truly dead, and call it a mistake of the first.

### Features of the processor

A setting `cpu.NAME=off` makes the runtime believe that the processor lacks a feature, so that the code for older processors can be tested on a new one. `cpu.all=off` is for all of them. `on` is allowed only for a feature that is there. This is the one kind of setting with messages for what is wrong:

```run
gloss build -o area main.gl
GLOSS_DEBUG=cpu.aes,cpu.nothing=off,nothing=1 ./area 2>&1
```

```output
GLOSS_DEBUG: no value specified for "cpu.aes"
GLOSS_DEBUG: unknown cpu feature "nothing"
total 15.14
```

{{table settings-cpu}}

### Settings that are gone

These were settings of Go. The runtime refuses the value that asked for the old behaviour, because the program would not get what it relies on. It ends with an error before `main`, and any other value is passed over.

```run
gloss build -o area main.gl
GLOSS_DEBUG=x509sha1=1 ./area 2>&1 | head -n 1
```

```output
fatal error: removed GLOSS_DEBUG setting "x509sha1" set to old value "1" in environment (https://go.dev/doc/godebug#go-124)
```

{{table settings-removed}}

## GLOSS_TRACEBACK

The level says which functions a traceback shows: 0 none, 1 those of the program, 2 those of the runtime too. *Ends with a signal* means that the program then stops itself with `SIGABRT`, so that the system can write a core file.

{{table settings-traceback}}

A number may stand for the word: it is the level, for all tasks, so 2 is the same as `system`. Any other word is level 0, which shows no task. An error inside the runtime itself is shown at level 2, with all tasks, whatever the variable says.

The runtime keeps the three in one word of 32 bits: bit 0 for the signal, bit 1 for all tasks, and the level from bit 2 up. If C has started the runtime, in a library, bit 0 is always set, because a program in C does not expect to be ended with a mere status.

## Why a task waits

A task that stops leaves the [[wait reason]] in the field `waitreason` of its record, a byte. A traceback prints it behind the task's number, `task 7 [chan receive]:`. Some tasks have a reason while they run. They say that they wait, so that the collector may read their stacks: a task has to wait for that, and these are on the thread's stack at the time, which leaves their own at rest. They have a *yes* under *Still runs*. `DumpingHeap` runs too, on the thread's stack like these, but the world is stopped then and nobody asks. [[Tasks and queues => 8.11]] has the function `gopark`, to which the reason is given.

The brackets in a traceback have the reason only if the task's state is waiting or leaked. For another state they have its name: `running`, `runnable`, `syscall`. After the text there may be, in this order, `(leaked)`, `(scan)` while the collector reads the stack, `(durable)` for a test with a clock of its own if the text does not say so itself, `, 5 minutes` from the first full minute on, counted from the first collection that found the task waiting, `, locked to thread`, and `, synctest bubble 3`.

*Idle for synctest* is for tests with a clock of their own: the clock goes on when every task of the test waits for such a reason.

{{table settings-waits}}

The numbers have an order that code relies on: those from `SyncCondWait` to `SyncWaitGroupWait` are the waits of the library's locks, and are asked for as a range.

## The order of the locks

Two threads that take two locks in opposite order can wait for each other for ever. So each lock of the runtime has a [[rank => lock rank]], and a thread that holds a lock takes only locks of a higher one. The rank is not enough in itself, for some pairs should never be held together. The last column therefore lists, for each lock, the ranks of those that may be held when it is taken.

The lists are whole, so a check has to compare a lock only with the one that the thread took last. If `sched` may be held when `allg` is taken, all that may be held when `sched` is taken is in the list of `allg` too; the check of the site tries this for every pair. A lock with its own rank in its list may be taken while another of the same rank is held, in an order that the code has to choose: two channels by their addresses. A lock without a rank has the number 1000. It is a leaf: it may be taken while any lock with a rank is held, and nothing may be taken while it is held.

{{table settings-ranks}}

*Locks* is what the source gives the rank to, and the file where it does. `mheap.lock` there is the field `lock` of each value of the type `mheap`. A lock for reading and writing, `allocmLock` and `execLock`, takes three ranks: one for reading, one for the mutex that writers hold, and one for the mutex inside.

Nothing in Gloss checks the order when a program runs. Go's runtime can be built with a check. Gloss has kept the ranks and the calls, and `lockrank_off.gl`, in which they do nothing. The other half is not in the tree. Someone who builds the runtime again should write it: with it a wrong order fails the first time that it is taken, and without it only when two threads meet in it. The record of a thread still has the list, `locksHeld`, with room for 10. The check is short:

```pseudo
lock(l):
  if l is paniclk or debuglock:
    take l and return
  r = rank of l, or 1000 if it has none
  if the thread holds a lock:
    p = rank of the one it took last
    if r = 1000: ok = p < 1000
    else: ok = p is in the list of r
    if not ok: print the list, and stop
  add (l, r) to what the thread holds
  take l
unlock(l):
  remove the last (l, _) from the list
  release l
```

`paniclk` and `debuglock`, which `print` holds, are left out because the message about a wrong order needs them. That is why the list of `panic` can be empty, though a panic may come while any lock is held.
