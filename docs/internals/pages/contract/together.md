title: Tasks, threads and processors as data
tab: Tasks, threads, processors
chapter: 7.2
place: 2
need: Required. A first runtime with one thread needs the task, its saved registers and one queue, and can add the rest when it gets a second thread.
search: The records of the Gloss runtime for tasks, threads, processors and what they share: how they point to each other, every change of a task's state and who makes it, which thread may write which field under which lock, the fields that a rebuild needs, and the links that the garbage collector does not see.

{{dump contract-snapshot on darwin/arm64 | status=1, curg=21, status=2() | What the runtime prints of itself while [a program](#the-program-of-the-figure) with four tasks runs on two processors. A line for each processor P, each thread M and each task G. One task computes, and three wait. The other four are the runtime's own.}}

A program may have a hundred thousand tasks, and the system would not stand as many threads. So the runtime runs tasks on a few threads, and changes from one task to the next by itself, without asking the system. For this it needs a record of each task that says where to go on. That makes two kinds: the [[task]], `g`, and the [[thread]], `m`.

Why is there a third? A thread that runs tasks needs things of its own to be fast: a queue of tasks, [[memory to give out => 8.3]], a buffer for the collector. If they belonged to the thread, a thread that waits in a system call for a second would keep them for a second. So they are in a record that can be handed on, the [[processor]], `p`. A thread has to hold one to run code of the program. There are as many as tasks may run at the same time, by default one for each core, and any number of threads.

What all threads share is in one variable, `sched`, of the type `schedt`.

## How they hold each other

```graph right | A thread with a processor, and the task that it runs. Each pair of links is set and cleared together.
sched : schedt / runq / pidle / midle
m : m / curg / p / g0
g : g / m / sched
p : p / m / runq
m.2 -> g
g.2 -> m
m.3 -> p
p.2 -> m
sched.2 -> g : ready
sched.3 -> p : idle
sched.4 -> m : idle
```

Six rules hold whenever nobody is just changing something. They are what the figure at the top shows, and the site's check holds that figure and new runs of the program to them.

1. A processor and its thread have each other: `p.m` is m just if `m.p` is p. A processor has a thread just if its state is 1, running. One exception: when all are stopped, `gcwaiting` is true and all have the state 3, also the one whose thread stopped them, and that one keeps its thread.
2. The thread of a task and the task of a thread have each other: `g.m` is m just if `m.curg` is g.
3. A task has a thread if its state is running (2) or in a system call (3), and else none. Two exceptions: a task whose stack is being copied (8), or that [only says that it waits](#the-states-of-a-task) (4), still has its thread, and then rule 2 holds for the two; and a record for a thread of C (11) has that thread. `_Gscan`, 0x1000, is not counted.
4. A task and a thread that are tied to each other name each other: `g.lockedm` and `m.lockedg`.
5. A thread that looks for work, `m.spinning`, runs no task.
6. The counts in `sched` agree with the records: there are as many processors with the state idle as `npidle` says, as many processors in all as `gomaxprocs`, and as many threads as were made and have not ended. No processor, thread or task is there twice.

In the figure the thread 0 has the processor 1 and runs the task 21. The processor 0 is idle: nothing is ready to run. The thread 1 never has a processor. It is the [[monitor]], which looks after the others, and holds two locks just now, to print this. The thread 2 sleeps until somebody needs it. The thread 3 waits in the system for the next event or the time when a sleeping task is due.

A thread also has **a task of its own**, `m.g0`. It is a record of the type `g`, but not a task that could wait or be passed on: it stands for the thread's own stack, and the code of the scheduler runs there. When the runtime says "the current task" while it chooses the next one, this is it. A second one, `m.gsignal`, has the [[signal stack]].

## The states of a task

`g.atomicstatus` says what a task does, and also **who may touch its stack**. The meaning of the numbers is on [the reference page](../ref/task-records.md#the-states-of-a-task). These are all changes that the runtime makes, and the functions that make them:

{{check contract-moves}}
| From | To | By | When |
| --- | --- | --- | --- |
| `_Gidle` | `_Gdead` | `newDeadG` | the record is new. It gets a stack and this state before it is put into the list of all tasks |
| `_Gdead` | `_Grunnable` | `newproc1` | `go`: the record gets a function to run |
| `_Gdead` | `_Gwaiting` | `newproc1` | [[a coroutine => 8.28]], which begins when it is switched to |
| `_Grunnable` | `_Grunning` | `execute`, `coroswitch_m` | a thread takes it |
| `_Grunning` | `_Gwaiting` | `park_m`, `coroswitch_m` | it waits: for a channel, a lock, a time |
| `_Gwaiting` | `_Grunnable` | `ready`, `findRunnable`, `injectglist`, `coroswitch_m`, `park_m`, `gcControllerState.findRunnableGCWorker`, `debugCallWrap1` | what it waited for is there. `park_m` does it if the wait turns out to be over at once |
| `_Grunning` | `_Grunnable` | `goschedImpl`, `goyield_m`, `exitsyscallNoP`, `debugCallWrap1` | its time is up, or it gives way, or it comes from a system call and there is no processor |
| `_Grunning` | `_Gsyscall` | `reentersyscall`, `entersyscallblock` | it calls the system or C |
| `_Gsyscall` | `_Grunning` | `exitsyscall` | it comes back |
| `_Grunning` | `_Gdead` | `gdestroy` | it ended. The record waits for the next `go` |
| `_Grunning` | `_Gcopystack` | `newstack` | its stack [[is copied to a larger place => 8.17]] |
| `_Gcopystack` | `_Grunning` | `newstack` | the copy is done |
| `_Grunning` | `_Gscanpreempted` | `preemptPark` | it was asked to stop, and stops |
| `_Gscanpreempted` | `_Gpreempted` | `preemptPark` | its thread has let go of it |
| `_Gpreempted` | `_Gwaiting` | `suspendG` | the one who asked takes over the duty to wake it |
| `_Grunning` | `_Gscanrunning` | `suspendG` | for a moment, to write the request to stop |
| `_Gscanrunning` | `_Grunning` | `suspendG` | the request is written |
| `_Grunning` | `_Gwaiting` | `stopTheWorldWithSema`, `forEachP`, `gcMarkTermination`, `gcBgMarkWorker`, `markroot`, `gcAssistAlloc1`, `traceAdvance`, `writeheapdump_m`, `debugCallWrap` | it does not wait at all: it goes on working on the stack of its thread, and only says so. See below |
| `_Gwaiting` | `_Grunning` | `stopTheWorldWithSema`, `forEachP`, `gcMarkTermination`, `gcBgMarkWorker`, `markroot`, `gcAssistAlloc1`, `traceAdvance`, `writeheapdump_m`, `coroswitch_m` | and back. In `coroswitch_m` it is the first of two tries to take the other task |
| `_Gwaiting` | `_Gleaked` | `findTaskLeaks` | nothing can wake it any more |
| `_Gleaked` | `_Gwaiting` | `findTaskLeaks`, `allGsSnapshotSortedForGC` | the question is asked anew |
| `_Gidle` | `_Gdeadextra` | `oneNewExtraM` | a record for a thread [[that C made => 8.30]] |
| `_Gdeadextra` | `_Gsyscall` | `needm` | such a thread calls into Gloss |
| `_Gsyscall` | `_Gdeadextra` | `dropm` | and goes back |

The two rows with nine functions are a trick. The function goes on running, but on the stack of its thread, and tells the others that the task waits. So the collector, or another task that has to stop all, may look at the task's stack meanwhile. If both said "running", each would wait for the other to stop.

### Changing it

No state is written with a plain store, but always by [[compare-and-swap]]. Two threads may want to change it at the same time, and one of them has to fail.

```pseudo | cas(x, old, new) is one atomic step: if x is old, it becomes new and the answer is yes. The lowest 12 bits are the state, and _Gscan is 0x1000.
change(g, old, new):
    if old or new has _Gscan, or they are
            the same: stop the program
    until cas(g.atomicstatus, old, new):
        if old is _Gwaiting and the state
                is _Grunnable now:
            stop the program: it was
                woken twice
        wait a little, longer each time

claim(g, s):
    if s is not ready, running, waiting,
            in a system call, 10 or 11:
        stop the program
    return cas(g.atomicstatus,
               s, s + _Gscan)

release(g, s):
    if not cas(g.atomicstatus,
               s + _Gscan, s):
        stop the program
```

`_Gscan` is a **lock on the stack**. Whoever has set it may read the stack, move it, or take the processor away from a task in a system call. The state below it stays, and any `change` waits until the bit is gone. So a task that is made ready while the collector reads its stack is made ready a little later. `claim` may be used on tasks that do not run: ready, waiting, in a system call. For a running one the bit means only "hold still while I write a request".

`change` spins for 5 microseconds, since the bit is never held long. After that it asks the system to let another thread run, and again after every 2.5 microseconds.

| State | Whose the stack is |
| --- | --- |
| running | the task's |
| copying | of the thread that copies it |
| ready, waiting, in a system call, stopped | of whoever sets `_Gscan` |
| waiting for a channel | besides, a sender may write a value [[to an address in it => 8.25]], while it has the channel's lock |
| dead | of the thread that ended it, or that took the record from the list of free ones |

### Taking and letting go

A task passes from one thread to another without either knowing the other. The order of the steps is what makes this safe.

```pseudo | What a thread m does on its own stack. The rest of choosing a task is in chapter 8.11.
-- g is ready, and in no queue now.
-- new: it gets a new time to run
run(g, new):
    m.curg <- g
    g.m <- m
    change(g, _Grunnable, _Grunning)
    g.waitsince <- 0
    g.preempt <- false
    g.stackguard0 <- g.stack.lo + 928
    if new:
        p.schedtick <- p.schedtick + 1
    load the registers in g.sched

-- in park and yield g is m.curg, and its
-- state is running
park(g, unlock):
    change(g, _Grunning, _Gwaiting)
    g.m <- none
    m.curg <- none
    if unlock says that the wait is over:
        change(g, _Gwaiting, _Grunnable)
        run(g, no)     -- does not return
    choose another task

yield(g):
    change(g, _Grunning, _Grunnable)
    g.m <- none
    m.curg <- none
    put g into a queue
    choose another task
```

**The links are set before the state says "running", and cut before anyone can find the task again.** So while `change` in `run` still waits for somebody's `_Gscan`, `m.curg` and `g.m` are set and the state is "ready". In `yield` it is put into the queue last. In `park` the task is already in some list, a channel's for example, where another thread could find it and run it, while this one is still clearing `g.m`. That is why the lock of that list is held until now. `unlock` is a function that the waiting code hands over, and it is called here, on another stack, when the task has let go of everything. `m.waitunlockf` and `m.waitlock` carry it there.

`p.schedtick` counts the times that are given out. `new` is no if a task goes on in the time that it had, as in `park`, or in that of the task before it. The monitor reads this number to find a task that has run for 10 milliseconds.

## The states of a processor

{{check contract-processors}}
| State | Set by | When |
| --- | --- | --- |
| `_Pidle` | `releasepNoTrace`, `procresize`, `syscallingThread.releaseP` | the thread gives it back. It goes into the list in `sched` next, or to another thread |
| `_Prunning` | `wirep`, `procresize` | a thread takes it |
| `_Pgcstop` | `gcstopm`, `handoffp`, `stopTheWorldWithSema`, `entersyscallHandleGCWait`, `p.init`, `syscallingThread.releaseP` | all have to stand still |
| `_Pdead` | `p.destroy` | there are fewer now. The record stays |

```pseudo | A thread takes a processor and gives it back. Both are done with the thread's own m, and with a p that nobody else can reach. A processor that is stopped or dead cannot be taken: it has to be made idle first.
take(m, p):
    if m.p is not 0 or p.m is not 0 or
            p.status is not _Pidle:
        stop the program
    m.p <- p; p.m <- m
    p.status <- _Prunning

give(m) returns p:
    p <- m.p
    if p.m is not m or p.status is not
            _Prunning: stop the program
    m.p <- 0; p.m <- 0
    p.status <- _Pidle
    return p
```

Between `give` and the next `take` the processor is in the hands of one thread alone, though no field says so. It can put it into the list, under `sched.lock`, or into `m.nextp` of a thread that it wakes.

**A system call keeps the processor.** Most calls are short, and giving the processor away and getting it back would cost more than they do. So a task in the state `_Gsyscall` has a thread, and that thread still has its processor, whose state is "running". If the call takes too long, the monitor takes the processor: it sets `_Gscan` on the task, so that it cannot come back in this moment, cuts `m.p` and `p.m`, counts `p.syscalltick` up, and removes the bit. The task finds on its return that `m.p` is 0. It then tries `m.oldp`, the one that it had, next any idle one, and else goes into the common queue.

## What a thread does

A thread has no field for its state. These say it:

| It | `m.p` | `m.curg` | Besides |
| --- | --- | --- | --- |
| runs a task | set | the task | |
| is in a system call | set, or 0 if it took long | the task, in `_Gsyscall` | |
| looks for work | set | none | `spinning` is true |
| has nothing to do | 0 | none | it is in `sched.midle` and sleeps on `m.park` |
| waits for the network and for times | 0 | none | it is in no list; `sched.lastpoll` is 0 |
| waits for the task that is tied to it | 0 | none | `lockedg` is set; it sleeps on `m.park` |
| is the monitor | never | none | `sched.nmsys` counts it |

`m.locks` is not the number of its locks: a lock of the runtime adds 16 to it, and [`acquirem`](rules.md#no-stop-in-the-middle) 1. All that matters mostly is whether it is 0.

## Who may write what

There are few locks, because most fields have an owner.

- **A field of `p`** is written by the thread that has the processor, without a lock. This is what the processor is for. The exceptions are atomic: other processors take tasks from `runq`, and set `preempt`.
- **A field of `g`** is written by the task itself while it runs, or by the thread that has just changed its state, which is the only one that knows the task then. Requests to stop come from others: `preempt`, and `stackguard0`, one word, for which it does not matter who comes last.
- **A field of `m`** is written by the thread itself. `m.nextp` is set by the one who wakes it, before it wakes it.
- **A list** has a lock:

| Lock | What it is for |
| --- | --- |
| `sched.lock` | the idle threads and processors, the common queue, the counts, the list of all threads while one is added or taken out |
| `allglock` | adding to `allgs`, the list of all tasks |
| `allpLock` | a change of the length of `allp`, the list of processors, and who reads it without a processor |
| `sched.gFree.lock` | the records of tasks that ended |
| `sched.sudoglock`, `sched.deferlock` | the common stores of small records |
| `p.timers.mu` | [[the timers => 8.23]] of a processor, since others look into them too |
| the lock of a channel, of a [[semaphore => 8.27]] | the tasks that wait there |

[Lock ranks](../ref/settings.md) says in which order they are taken.

## The fields that a rebuild needs

Of the some 65 fields of `g` and 75 of `m` many are for profiles, traces, tests and C. These are the rest. The names under *Written by* are some of the functions of the runtime that do it, for looking up; [the reference pages](../ref/task-records.md) have all.

### Of a task

{{check contract-needed g}}
| Field | What for | Written by | Protected by |
| --- | --- | --- | --- |
| `stack`, `stackguard0`, `stackguard1` | the stack and its limits | `malg`, `gfget`, `copystack` | its own thread; the limit by anyone |
| `sched` | the registers while it does not run | `mcall`, `save`, `newproc1`, `systemstack` | its own thread |
| `atomicstatus` | the state | `casgstatus`, `castogscanstatus`, `casfrom_Gscanstatus` | atomic |
| `m` | its thread | `execute`, `dropg` | the thread |
| `goid` | its number | `newproc1` | written once |
| `schedlink` | the next in a queue | `gQueue.push`, `gQueue.pushBack`, `gList.push` | whoever has the queue |
| `waitreason` | why it waits, for messages and for [[two decisions => 8.13]] | `gopark`, `casGToWaiting` | written before the state |
| `param`, `waiting`, `selectDone` | what it waits for, and what woke it | `chansend`, `chanrecv`, `selectgo` | the lock of the channel; the last is atomic |
| `activeStackChans`, `parkingOnChan` | that others may write to its stack | `chanparkcommit`, `selparkcommit` | the lock of the channel; the last is atomic |
| `preempt`, `preemptStop`, `preemptShrink` | it is asked to stop | `suspendG`, `preemptone`, `scanstack` | the second and third by `_Gscan` |
| `asyncSafePoint`, `syncSafePoint` | how it stopped | `asyncPreempt2`, `newstack` | the task |
| `throwsplit`, `syscallsp`, `syscallpc`, `syscallbp` | in a system call: the stack stays, and where its frames begin | `reentersyscall`, `entersyscallblock` | the task |
| `stktopsp` | where a walk over the frames ends | `newproc1`, `copystack` | the task |
| `_panic`, `_defer` | what runs when it panics or ends | `deferproc`, `recovery`, `gdestroy` | the task |
| `lockedm` | the thread that it is tied to | `dolockOSThread`, `dounlockOSThread` | the task |
| `startpc`, `gopc`, `parentGoid` | where it comes from, for messages | `newproc1` | written once |
| `gcscandone`, `gcAssistBytes` | for the collector | `markroot`, `gcResetMarkState`, `gcAssistAlloc` | `_Gscan`; the task |
| `glossctx` | the implicit context | `newproc1`, `glossSetContext` | the task |

### Of a thread

{{check contract-needed m}}
| Field | What for | Written by | Protected by |
| --- | --- | --- | --- |
| `g0`, `gsignal` | the tasks for its own stack and for signals | `allocm`, `mpreinit` | written once |
| `curg`, `p` | what it runs, and with what | `execute`, `dropg`, `wirep`, `releasepNoTrace` | the thread |
| `nextp`, `oldp` | the processor to take next, and the one before a system call | `startm`, `newm`, `reentersyscall` | the one who wakes it; the thread |
| `tls` | on amd64 with Linux, where the current task is found | `newm1` | the thread |
| `mstartfn` | what it runs first | `allocm` | written once |
| `morebuf` | the registers of the function whose stack is too small | `newstack` | the thread |
| `id`, `procid` | its number, and the system's | `mcommoninit`, `minit` | written once |
| `locks`, `mallocing`, `preemptoff`, `throwing`, `dying` | it must not be stopped now, or the program ends | `acquirem`, `lock2`, `stopTheWorld`, `fatalthrow`, `startpanic_m` | the thread |
| `spinning` | it looks for work | `findRunnable`, `resetspinning`, `mspinning` | the thread |
| `park`, `blocked` | where it sleeps | `mPark`, `notesleep` | a [[note => 7.7]] |
| `alllink`, `schedlink`, `idleNode`, `freelink` | the next in the list of all, in a list for the moment, among the idle, among those that ended | `mcommoninit`, `newm`, `mexit` | `sched.lock` |
| `lockedg`, `lockedExt`, `lockedInt` | the task that is tied to it, and how often the user and the runtime asked for that | `dolockOSThread`, `LockOSThread`, `lockOSThread` | the thread |
| `waitunlockf`, `waitlock` | what `park` calls when the task has let go | `gopark` | the thread |
| `syscalltick` | `p.syscalltick` when the system call began | `reentersyscall` | the thread |
| `mWaitList` | its place among threads that wait for a lock | `lock2` | the lock |
| `freeWait` | whether its stack may be freed | `mexit` | atomic |
| `preemptGen`, `signalPending` | signals that ask to stop | `doSigPreempt`, `preemptM` | atomic |
| `chacha8`, `cheaprand` | random numbers | `mrandinit`, `cheaprand` | the thread |

### Of a processor

{{check contract-needed p}}
| Field | What for | Written by | Protected by |
| --- | --- | --- | --- |
| `id`, `status`, `m` | who it is, and who has it | `p.init`, `wirep`, `releasepNoTrace` | the thread; the state is read by others |
| `link` | the next idle one | `pidleput` | `sched.lock` |
| `oldm` | the thread that had it last | `acquirepNoTrace` | the thread |
| `runq`, `runqhead`, `runqtail`, `runnext` | [[its queue => 8.11]] | `runqput`, `runqget`, `runqgrab` | atomic, in a fixed order |
| `schedtick`, `syscalltick`, `sysmontick` | what the monitor compares | `execute`, `exitsyscall`, `retake` | the thread; the last is the monitor's |
| `goidcache`, `goidcacheend` | 16 numbers for new tasks at a time | `newproc1` | the thread |
| `gFree`, `sudogcache`, `deferpool` | records to be used again | `gfput`, `releaseSudog`, `newdefer` | the thread |
| `mcache`, `pcache`, `mspancache`, `palloc` | [[memory => 8.3]] | `p.init`, `mheap.allocSpan`, `mheap.allocMSpanLocked`, `persistentalloc1` | the thread |
| `wbBuf`, `gcw`, `gcMarkWorkerMode` | [[the collector => 8.18]] | `wbBufFlush1`, `gcMarkDone`, `gcBgMarkWorker` | the thread |
| `timers` | timers | `timer.maybeAdd` | its own lock |
| `preempt` | go to the scheduler soon | `preemptone`, `schedule` | one byte that anyone sets |

### Of what all share

{{check contract-needed schedt}}
| Field | What for | Written by | Protected by |
| --- | --- | --- | --- |
| `lock` | of most that follows | `schedule`, `startm` | |
| `goidgen` | the last number of a task that was given out | `newproc1` | atomic |
| `midle`, `nmidle` | idle threads | `mput`, `mget` | `lock` |
| `pidle`, `npidle` | idle processors | `pidleput`, `pidleget` | `lock`; the count is read without |
| `mnext`, `maxmcount`, `nmsys`, `nmidlelocked`, `nmfreed` | the counts of threads, from which one sees that all sleep | `mReserveID`, `schedinit`, `sysmon`, `incidlelocked`, `mexit` | `lock` |
| `nmspinning`, `needspinning` | how many look for work | `wakep`, `resetspinning`, `findRunnable`, `pidlegetSpinning` | atomic |
| `runq` | the common queue | `globrunqput`, `globrunqget` | `lock` |
| `gFree` | records of tasks | `gfput`, `gfget` | its own lock |
| `freem` | threads that ended | `mexit`, `allocm` | `lock` |
| `gcwaiting`, `stopwait`, `stopnote` | [[stopping all => 8.13]] | `stopTheWorldWithSema`, `gcstopm` | the first is atomic, `lock` |
| `sysmonwait`, `sysmonnote` | the monitor sleeps | `sysmon`, `entersyscallWakeSysmon` | `lock` |
| `lastpoll`, `pollUntil` | who waits for the network, and how long | `findRunnable` | atomic |

A new task gets its number from `p.goidcache`, and 16 are taken from `sched.goidgen` at once, so the numbers do not say in which order tasks were made. In the figure `main` is 1, and the task that it made first is 21.

## Links the collector does not see

`schedlink`, `lockedm`, `nextp`, `m.p`, `p.m`, `p.runq` and the lists in `sched` are numbers and not pointers: `guintptr`, `muintptr`, `puintptr`. There are two reasons. The scheduler changes them [at times when no write barrier may run](rules.md#no-write-barrier). And `g.m` and `m.curg`, which are pointers, are written without one in the same places.

A number does not keep anything alive. So each record is held in a second way:

| Record | Is held by | Until |
| --- | --- | --- |
| `g` | `allgs`, a list that only grows | for ever. A task that ended leaves its record for a later one |
| `m` | `allm`, linked by `alllink` | the thread ends. It is taken out under `sched.lock`, and the record waits in `sched.freem` until its stack is not used any more |
| `p` | `allp` | for ever. If there are fewer processors, the list is made shorter, but keeps its memory and the records behind its end |

`p.oldm` may outlive the thread that it means. It is a pointer to a word with the thread's address, and the word is cleared when the thread ends.

A list that is read without its lock has to be right at each moment. When `allgs` moves to a larger place, the address is written first and the length after it, and whoever reads takes the length first. So the length is never too large for the list. A thread is linked to the next one before `allm` points to it.

## The program of the figure

{{code docs/internals/running/contract.gl main}}

It was run with `GLOSS_MAXPROCS=2` and `GLOSS_DEBUG=schedtrace=20,scheddetail=1`, which prints all records every 20 milliseconds. The lines that begin with `G` have the state as a number and the reason of a wait.

## What can be left out at first

- **One thread.** With one `m` and one `p` the lists of idle ones, `spinning` and the monitor fall away, and `change` never has to wait. A task that calculates without end then stops all others.
- The state `_Gcopystack`, with stacks of a fixed size; `_Gpreempted` and all of `_Gscan`, if the collector runs only while nothing else does and [[from a place where all tasks have stopped by themselves => 8.13]].
- Tying tasks to threads, the coroutines, the threads of C, `_Gleaked`.

Keep the distinction between a thread and its `g0` from the start. Code that chooses the next task on the stack of the last one works only until a second thread runs that one.

## How to test your own

- **A snapshot.** Write the function that prints all records, first of all. It is needed more often than any other. Then hold what it prints to the six rules, by a program: the site's check has one of about sixty lines, and tries it on snapshots with a mistake for each rule and with each exception. In a snapshot that is taken while others run a line may be older than the next, so do it at a time when the program is quiet, as with the figure.
- **Forbidden changes.** Let `change` refuse a pair of states that is not in the table.
- **Races.** Tasks that wake each other through channels, more threads than cores, a stop of all at every tenth allocation. Leave the checks of `take` and `give` in the finished runtime: they cost two comparisons, and a processor with two threads is found at once.
