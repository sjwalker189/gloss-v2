// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux

#include "go_asm.h"
#include "textflag.h"

// gloss_ffi_trampoline calls the C function of a gloss_ffiCall struct
// (System V): integer arguments x[0..5] in DI, SI, DX, CX, R8, R9 and
// x[6], x[7], s[0..3] on the stack, floating-point ones in X0-X7 (AL says 8, for
// variadic functions), and stores AX, DX and X0, X1 back.
TEXT runtime·gloss_ffi_trampoline(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	SUBQ	$56, SP	// 16-byte aligned: x[6], x[7], s[0..3] at 0-40(SP)
	MOVQ	DI, BX
	MOVQ	56(BX), AX
	MOVQ	AX, 0(SP)
	MOVQ	64(BX), AX
	MOVQ	AX, 8(SP)
	MOVQ	184(BX), AX
	MOVQ	AX, 16(SP)
	MOVQ	192(BX), AX
	MOVQ	AX, 24(SP)
	MOVQ	200(BX), AX
	MOVQ	AX, 32(SP)
	MOVQ	208(BX), AX
	MOVQ	AX, 40(SP)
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
	ADDQ	$56, SP
	POPQ	BX
	POPQ	BP
	RET

// gloss_ffi_trampoline2 calls the C function of a gloss_ffiCall2 struct
// (gloss_ffi.gl): x[0..5] in DI, SI, DX, CX, R8, R9, d[0..7] in X0-X7
// (AL says 8, for variadic functions), and n bytes from stk on the stack;
// it stores AX, DX and X0, X1 back.
TEXT runtime·gloss_ffi_trampoline2(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	PUSHQ	R12
	MOVQ	DI, BX	// the struct
	MOVQ	192(BX), CX	// n, a multiple of 8
	ADDQ	$15, CX
	ANDQ	$~15, CX
	SUBQ	CX, SP
	MOVQ	192(BX), CX
	MOVQ	200(BX), SI	// stk
	MOVQ	SP, DI
	SHRQ	$3, CX
	CLD
	REP;	MOVSQ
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
	LEAQ	-16(BP), SP
	POPQ	R12
	POPQ	BX
	POPQ	BP
	RET
