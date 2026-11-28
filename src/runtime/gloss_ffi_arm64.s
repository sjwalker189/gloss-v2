// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || linux

#include "go_asm.h"
#include "textflag.h"

// gloss_ffi_trampoline calls the C function of a gloss_ffiCall struct,
// with integer arguments in R0-R7 and floating-point ones in F0-F7, and
// stores R0, R1 and F0-F3 back.
TEXT runtime·gloss_ffi_trampoline(SB),NOSPLIT,$0
	SUB	$16, RSP	// push structure pointer
	MOVD	R0, (RSP)
	MOVD	R0, R9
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
	MOVD	(RSP), R9	// pop structure pointer
	ADD	$16, RSP
	MOVD	R0, 136(R9)
	MOVD	R1, 144(R9)
	FMOVD	F0, 152(R9)
	FMOVD	F1, 160(R9)
	FMOVD	F2, 168(R9)
	FMOVD	F3, 176(R9)
	RET
