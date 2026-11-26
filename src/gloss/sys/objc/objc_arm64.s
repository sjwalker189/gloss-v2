//go:build darwin && arm64

#include "textflag.h"

TEXT ·objc_objc_getClass_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_objc_getClass(SB)
TEXT ·objc_sel_registerName_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_sel_registerName(SB)
TEXT ·objc_objc_msgSend_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_objc_msgSend(SB)
TEXT ·objc_objc_autoreleasePoolPush_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_objc_autoreleasePoolPush(SB)
TEXT ·objc_objc_autoreleasePoolPop_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_objc_autoreleasePoolPop(SB)
TEXT ·objc_NSApplicationLoad_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_NSApplicationLoad(SB)
TEXT ·objc_CGColorSpaceCreateDeviceRGB_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGColorSpaceCreateDeviceRGB(SB)
TEXT ·objc_CGColorSpaceRelease_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGColorSpaceRelease(SB)
TEXT ·objc_CGBitmapContextCreate_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGBitmapContextCreate(SB)
TEXT ·objc_CGBitmapContextCreateImage_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGBitmapContextCreateImage(SB)
TEXT ·objc_CGContextRelease_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGContextRelease(SB)
TEXT ·objc_CGImageRelease_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGImageRelease(SB)
TEXT ·objc_CGContextTranslateCTM_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGContextTranslateCTM(SB)
TEXT ·objc_CGContextScaleCTM_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGContextScaleCTM(SB)
TEXT ·objc_CGContextSaveGState_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGContextSaveGState(SB)
TEXT ·objc_CGContextRestoreGState_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGContextRestoreGState(SB)
TEXT ·objc_CGContextClipToRect_trampoline(SB),NOSPLIT,$0-0
	JMP	objc_CGContextClipToRect(SB)
