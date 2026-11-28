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
