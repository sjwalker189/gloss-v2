// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux

#include "go_asm.h"
#include "textflag.h"

// gloss_ffi_trampoline calls the C function of a gloss_ffiCall struct
// (System V): integer arguments x[0..5] in DI, SI, DX, CX, R8, R9 and
// x[6], x[7] on the stack, floating-point ones in X0-X7 (AL says 8, for
// variadic functions), and stores AX, DX and X0, X1 back.
TEXT runtime·gloss_ffi_trampoline(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	SUBQ	$24, SP	// 16-byte aligned, with x[6], x[7] at 0(SP), 8(SP)
	MOVQ	DI, BX
	MOVQ	56(BX), AX
	MOVQ	AX, 0(SP)
	MOVQ	64(BX), AX
	MOVQ	AX, 8(SP)
	MOVSD	72(BX), X0
	MOVSD	80(BX), X1
	MOVSD	88(BX), X2
	MOVSD	96(BX), X3
	MOVSD	104(BX), X4
	MOVSD	112(BX), X5
	MOVSD	120(BX), X6
	MOVSD	128(BX), X7
	MOVQ	8(BX), DI
	MOVQ	16(BX), SI
	MOVQ	24(BX), DX
	MOVQ	32(BX), CX
	MOVQ	40(BX), R8
	MOVQ	48(BX), R9
	MOVQ	0(BX), R10
	MOVL	$8, AX
	CALL	R10
	MOVQ	AX, 136(BX)
	MOVQ	DX, 144(BX)
	MOVSD	X0, 152(BX)
	MOVSD	X1, 160(BX)
	ADDQ	$24, SP
	POPQ	BX
	POPQ	BP
	RET
