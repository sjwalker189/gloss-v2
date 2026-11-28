// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux

#include "textflag.h"

TEXT ·ffi_dlopen_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_dlopen(SB)
TEXT ·ffi_dlsym_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_dlsym(SB)
TEXT ·ffi_dlerror_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_dlerror(SB)
TEXT ·ffi_malloc_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_malloc(SB)
TEXT ·ffi_free_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_free(SB)
TEXT ·ffi_setenv_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_setenv(SB)
TEXT ·ffi_unsetenv_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_unsetenv(SB)
TEXT ·ffi_abort_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_abort(SB)
TEXT ·ffi_pthread_create_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_pthread_create(SB)
TEXT ·ffi_pthread_attr_init_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_pthread_attr_init(SB)
TEXT ·ffi_pthread_attr_getstacksize_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_pthread_attr_getstacksize(SB)
TEXT ·ffi_pthread_attr_destroy_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_pthread_attr_destroy(SB)
TEXT ·ffi_pthread_detach_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_pthread_detach(SB)
TEXT ·ffi_pthread_sigmask_trampoline(SB),NOSPLIT|NOFRAME,$0-0
	JMP	ffi_pthread_sigmask(SB)

// The runtime's cgo hooks, which it calls (with the C calling convention)
// when iscgo is set: these definitions take the place of its empty ones.
DATA	_cgo_init+0(SB)/8, $·cgoInit(SB)
GLOBL	_cgo_init(SB), NOPTR, $8
DATA	_cgo_thread_start+0(SB)/8, $·cgoThreadStartC(SB)
GLOBL	_cgo_thread_start(SB), NOPTR, $8
DATA	_cgo_notify_runtime_init_done+0(SB)/8, $·cgoNoop(SB)
GLOBL	_cgo_notify_runtime_init_done(SB), NOPTR, $8
DATA	runtime·_cgo_setenv+0(SB)/8, $·cgoSetenv(SB)
GLOBL	runtime·_cgo_setenv(SB), NOPTR, $8
DATA	runtime·_cgo_unsetenv+0(SB)/8, $·cgoUnsetenv(SB)
GLOBL	runtime·_cgo_unsetenv(SB), NOPTR, $8
DATA	_cgo_pthread_key_created+0(SB)/8, $·pthreadKeyCreated(SB)
GLOBL	_cgo_pthread_key_created(SB), NOPTR, $8
GLOBL	·pthreadKeyCreated(SB), NOPTR, $8

TEXT ·cgoNoop(SB),NOSPLIT|NOFRAME,$0
	RET

// _cgo_init(g, setg, tlsg, tlsbase): keeps setg. The main thread's g0
// keeps the stack bounds the runtime gave it.
TEXT ·cgoInit(SB),NOSPLIT|NOFRAME,$0
	MOVD	R1, ·setgGcc(SB)
	RET

// _cgo_thread_start(ts), on g0: cgoThreadStart(ts).
TEXT ·cgoThreadStartC(SB),NOSPLIT,$16-0
	MOVD	R0, 8(RSP)
	CALL	·cgoThreadStart(SB)
	RET

// _cgo_setenv(arg): setenv(arg[0], arg[1], 1).
TEXT ·cgoSetenv(SB),NOSPLIT|NOFRAME,$0
	MOVD	R0, R9
	MOVD	0(R9), R0
	MOVD	8(R9), R1
	MOVD	$1, R2
	B	ffi_setenv(SB)

// _cgo_unsetenv(arg): unsetenv(arg[0]).
TEXT ·cgoUnsetenv(SB),NOSPLIT|NOFRAME,$0
	MOVD	0(R0), R0
	B	ffi_unsetenv(SB)

// threadEntry(ts) starts a thread: it frees ts, sets g (setg_gcc) and
// runs ts's function (mstart), which never returns.
TEXT ·threadEntry(SB),NOSPLIT|NOFRAME,$0
	MOVD	0(R0), R19	// g
	MOVD	16(R0), R20	// fn
	BL	ffi_free(SB)
	MOVD	R19, R0
	MOVD	·setgGcc(SB), R9
	BL	(R9)
	BL	(R20)
	BRK

// ccall(fn, a0, a1, a2, a3) calls C on the current stack.
TEXT ·ccall(SB),NOSPLIT,$16-48
	MOVD	fn_+0(FP), R9
	MOVD	a0+8(FP), R0
	MOVD	a1+16(FP), R1
	MOVD	a2+24(FP), R2
	MOVD	a3+32(FP), R3
	BL	(R9)
	MOVD	R0, ret+40(FP)
	RET
