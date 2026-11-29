// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || linux

// Calls from C into Gloss, for gloss/sys/ffi: C function pointers
// (gloss_callbackEntry) whose calls run a Gloss function on the
// goroutine whose gloss_ffiCall is under them, as cgo's callbacks do.

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "funcdata.h"
#include "cgo/abi_arm64.h"

// gloss_callbackasm is a table of 256 entries of 8 bytes, each loading
// its index into R12 and branching to gloss_callbackasm1.
TEXT runtime·gloss_callbackasm(SB),NOSPLIT|NOFRAME,$0
	MOVD	$0, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$1, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$2, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$3, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$4, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$5, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$6, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$7, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$8, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$9, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$10, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$11, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$12, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$13, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$14, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$15, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$16, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$17, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$18, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$19, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$20, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$21, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$22, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$23, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$24, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$25, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$26, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$27, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$28, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$29, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$30, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$31, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$32, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$33, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$34, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$35, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$36, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$37, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$38, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$39, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$40, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$41, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$42, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$43, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$44, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$45, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$46, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$47, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$48, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$49, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$50, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$51, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$52, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$53, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$54, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$55, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$56, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$57, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$58, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$59, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$60, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$61, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$62, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$63, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$64, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$65, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$66, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$67, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$68, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$69, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$70, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$71, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$72, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$73, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$74, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$75, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$76, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$77, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$78, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$79, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$80, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$81, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$82, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$83, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$84, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$85, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$86, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$87, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$88, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$89, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$90, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$91, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$92, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$93, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$94, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$95, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$96, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$97, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$98, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$99, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$100, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$101, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$102, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$103, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$104, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$105, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$106, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$107, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$108, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$109, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$110, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$111, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$112, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$113, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$114, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$115, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$116, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$117, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$118, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$119, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$120, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$121, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$122, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$123, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$124, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$125, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$126, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$127, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$128, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$129, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$130, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$131, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$132, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$133, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$134, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$135, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$136, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$137, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$138, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$139, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$140, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$141, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$142, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$143, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$144, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$145, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$146, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$147, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$148, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$149, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$150, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$151, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$152, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$153, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$154, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$155, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$156, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$157, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$158, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$159, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$160, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$161, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$162, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$163, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$164, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$165, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$166, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$167, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$168, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$169, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$170, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$171, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$172, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$173, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$174, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$175, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$176, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$177, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$178, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$179, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$180, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$181, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$182, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$183, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$184, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$185, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$186, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$187, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$188, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$189, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$190, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$191, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$192, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$193, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$194, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$195, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$196, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$197, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$198, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$199, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$200, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$201, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$202, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$203, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$204, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$205, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$206, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$207, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$208, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$209, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$210, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$211, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$212, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$213, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$214, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$215, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$216, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$217, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$218, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$219, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$220, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$221, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$222, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$223, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$224, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$225, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$226, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$227, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$228, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$229, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$230, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$231, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$232, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$233, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$234, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$235, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$236, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$237, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$238, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$239, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$240, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$241, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$242, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$243, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$244, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$245, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$246, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$247, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$248, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$249, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$250, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$251, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$252, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$253, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$254, R12
	B	runtime·gloss_callbackasm1(SB)
	MOVD	$255, R12
	B	runtime·gloss_callbackasm1(SB)

// gloss_callbackasm1 is called from C with the arguments in R0-R7 and
// F0-F7 and an entry's index in R12. It saves the registers C expects
// kept, builds a glossCallbackArgs (index, x[8], d[8], r[2], f[4]) in
// its frame, calls gloss_callbackWrap through cgocallback, and returns
// r[0], r[1] in R0, R1 and f[0..3] in F0-F3.
//
// It makes its frame itself (NOFRAME): a Go prologue would use R20 as a
// temporary before it is saved. Frame, from RSP: 8-32 cgocallback's
// arguments; 32-216 the glossCallbackArgs; 216-296 R19-R28; 296-360
// F8-F15; 368-384 R29, R30.
TEXT runtime·gloss_callbackasm1(SB),NOSPLIT|NOFRAME,$0
	SUB	$400, RSP
	STP	(R29, R30), 384(RSP)
	ADD	$384, RSP, R29
	SAVE_R19_TO_R28(232)
	SAVE_F8_TO_F15(312)
	MOVD	R12, 32(RSP)
	ADD	$400, RSP, R12	// C's stack arguments
	MOVD	R12, 216(RSP)
	MOVD	R8, 224(RSP)	// where a large struct result goes
	STP	(R0, R1), 40(RSP)
	STP	(R2, R3), 56(RSP)
	STP	(R4, R5), 72(RSP)
	STP	(R6, R7), 88(RSP)
	FSTPD	(F0, F1), 104(RSP)
	FSTPD	(F2, F3), 120(RSP)
	FSTPD	(F4, F5), 136(RSP)
	FSTPD	(F6, F7), 152(RSP)
	STP	(ZR, ZR), 168(RSP)
	STP	(ZR, ZR), 184(RSP)
	STP	(ZR, ZR), 200(RSP)

	MOVD	$runtime·gloss_callbackWrap<ABIInternal>(SB), R0
	ADD	$32, RSP, R1
	MOVD	$0, R2
	STP	(R0, R1), 8(RSP)
	MOVD	R2, 24(RSP)
	BL	runtime·cgocallback(SB)

	MOVD	168(RSP), R0
	MOVD	176(RSP), R1
	FLDPD	184(RSP), (F0, F1)
	FLDPD	200(RSP), (F2, F3)
	RESTORE_R19_TO_R28(232)
	RESTORE_F8_TO_F15(312)
	LDP	384(RSP), (R29, R30)
	ADD	$400, RSP
	RET
