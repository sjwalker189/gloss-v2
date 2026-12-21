// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || linux

#include "go_asm.h"
#include "textflag.h"

// gloss_ffi_trampoline calls the C function of a gloss_ffiCall struct,
// with integer arguments in R0-R7 (s[0..3] on the stack) and
// floating-point ones in F0-F7, and
// stores R0, R1 and F0-F3 back.
TEXT runtime·gloss_ffi_trampoline(SB),NOSPLIT,$0
	SUB	$48, RSP	// the stack arguments, then the structure pointer
	MOVD	R0, 32(RSP)
	MOVD	R0, R9
	MOVD	184(R9), R10	// s[0..3]: the 9th to 12th integer arguments
	MOVD	R10, 0(RSP)
	MOVD	192(R9), R10
	MOVD	R10, 8(RSP)
	MOVD	200(R9), R10
	MOVD	R10, 16(RSP)
	MOVD	208(R9), R10
	MOVD	R10, 24(RSP)
	MOVD	0(R9), R12	// fn
	FMOVD	72(R9), F0
	FMOVD	80(R9), F1
	FMOVD	88(R9), F2
	FMOVD	96(R9), F3
	FMOVD	104(R9), F4
	FMOVD	112(R9), F5
	FMOVD	120(R9), F6
	FMOVD	128(R9), F7
	MOVD	16(R9), R1
	MOVD	24(R9), R2
	MOVD	32(R9), R3
	MOVD	40(R9), R4
	MOVD	48(R9), R5
	MOVD	56(R9), R6
	MOVD	64(R9), R7
	MOVD	8(R9), R0
	BL	(R12)
	MOVD	32(RSP), R9	// pop structure pointer
	ADD	$48, RSP
	MOVD	R0, 136(R9)
	MOVD	R1, 144(R9)
	FMOVD	F0, 152(R9)
	FMOVD	F1, 160(R9)
	FMOVD	F2, 168(R9)
	FMOVD	F3, 176(R9)
	RET

// gloss_ffi_trampoline2 calls the C function of a gloss_ffiCall2 struct
// (gloss_ffi.gl): x[0..7] in R0-R7, d[0..7] in F0-F7, x8 (where a large
// struct result goes) in R8, and n bytes from stk on the stack; it stores
// R0, R1 and F0-F3 back.
TEXT runtime·gloss_ffi_trampoline2(SB),NOSPLIT|NOFRAME,$0
	SUB	$32, RSP
	STP	(R29, R30), 0(RSP)
	STP	(R19, R20), 16(RSP)
	MOVD	RSP, R29
	MOVD	R0, R19	// the struct
	MOVD	RSP, R20	// to come back to
	MOVD	192(R19), R10	// n, a multiple of 8
	ADD	$15, R10, R11
	AND	$~15, R11
	MOVD	RSP, R13
	SUB	R11, R13, R13
	MOVD	R13, RSP
	MOVD	200(R19), R12	// stk
copy:
	CBZ	R10, copied
	MOVD.P	8(R12), R14
	MOVD.P	R14, 8(R13)
	SUB	$8, R10
	B	copy
copied:
	FMOVD	72(R19), F0
	FMOVD	80(R19), F1
	FMOVD	88(R19), F2
	FMOVD	96(R19), F3
	FMOVD	104(R19), F4
	FMOVD	112(R19), F5
	FMOVD	120(R19), F6
	FMOVD	128(R19), F7
	MOVD	8(R19), R0
	MOVD	16(R19), R1
	MOVD	24(R19), R2
	MOVD	32(R19), R3
	MOVD	40(R19), R4
	MOVD	48(R19), R5
	MOVD	56(R19), R6
	MOVD	64(R19), R7
	MOVD	184(R19), R8
	MOVD	0(R19), R12
	BL	(R12)
	MOVD	R20, RSP
	MOVD	R0, 136(R19)
	MOVD	R1, 144(R19)
	FMOVD	F0, 152(R19)
	FMOVD	F1, 160(R19)
	FMOVD	F2, 168(R19)
	FMOVD	F3, 176(R19)
	LDP	16(RSP), (R19, R20)
	LDP	0(RSP), (R29, R30)
	ADD	$32, RSP
	RET
