// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

TEXT ·ffi_dlopen_trampoline(SB),NOSPLIT,$0-0
	JMP	ffi_dlopen(SB)
TEXT ·ffi_dlsym_trampoline(SB),NOSPLIT,$0-0
	JMP	ffi_dlsym(SB)
TEXT ·ffi_dlerror_trampoline(SB),NOSPLIT,$0-0
	JMP	ffi_dlerror(SB)

// The runtime calls these, if they are set, when the environment
// changes (runtime/lib/env_posix.gl).
DATA	runtime·_cgo_setenv+0(SB)/8, $·cgoSetenv(SB)
GLOBL	runtime·_cgo_setenv(SB), NOPTR, $8
DATA	runtime·_cgo_unsetenv+0(SB)/8, $·cgoUnsetenv(SB)
GLOBL	runtime·_cgo_unsetenv(SB), NOPTR, $8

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
