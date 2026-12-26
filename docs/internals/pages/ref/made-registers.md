title: Saving all registers, given by a program
tab: Made: saving registers
chapter: R.36
place: 4
need: Reference. The program is run by the site's check, and its output is compared with the files of the runtime.
search: A program in Gloss that writes asyncPreempt for arm64 and amd64, the function that saves every register of a task that a signal stopped and loads them again, with the struct that holds the vector registers.

The runtime can stop a task at nearly any instruction. A signal comes, and its handler changes the interrupted program counter so that the thread goes on in `asyncPreempt`, as if the instruction had called it. No instruction expects a call at its place, so every register may be in use, and `asyncPreempt` has to give each one back as it was. [[8.15]] explains when the runtime does this.

The function is a list of moves, one for each register, and in the way back the same in the opposite order. A mistake in one offset would change a value in some program once in a while, and nobody would find it. So the program below lays the registers out once and prints both halves from that.

## Where the registers go

The general registers, the flags and, on arm64, the state of floating-point arithmetic go on the task's own stack. The vector registers would take up to 2112 bytes more, which a task may not have left. They go to a place in the [[processor]]'s record, `p.xRegs.scratch`. `asyncPreempt2` copies them from there at once, before another task can use the place, and leaves the address of the copy in `p.xRegs.cache` when the task goes on.

On amd64 there are three sets of vector registers, for processors of different age, and Gloss uses the oldest: 16 registers of 16 bytes. The code for the others is there and is compiled only with the experiment `simd`, since without it no compiled code uses them.

```file made/preempt.gl | A layout: what is saved, where, and by which instruction.
// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Prints asyncPreempt, which saves every register of a task that a
// signal stopped, and loads them again: preempt_arm64.s, preempt_amd64.s.
// With the word regs it prints the struct that holds the vector
// registers, in preempt_arm64.gl and preempt_amd64.gl.

import std.fmt;
import std.os;
import std.text;

// A Saved is a register, or several that one instruction moves, with its
// place and the instructions that store and load it.
struct Saved {
	store: string,
	load: string,
	regs: string,
	at: int,
}

// A Layout gives out places, one after another.
struct Layout {
	size: int,
	saved: List<Saved> = [],
}

impl Layout {
	fn add(&self, store: string, load: string, regs: string, size: int) {
		self.saved.push(Saved(store: store, load: load, regs: regs, at: self.size));
		self.size += size;
	}

	// store and load go through the registers forwards and backwards.
	fn store(self, base: string) {
		for s in self.saved {
			line(`${s.store} ${s.regs}, ${s.at}(${base})`);
		}
	}

	fn load(self, base: string) {
		for i in len(self.saved) {
			val s = self.saved[len(self.saved) - 1 - i];
			line(`${s.load} ${s.at}(${base}), ${s.regs}`);
		}
	}
}

fn line(s: string) {
	fmt.println("\t" + s);
}

fn lines(s: string) {
	for l in s.trim().lines() {
		line(l.trim());
	}
}

fn head(includes: List<string>) {
	fmt.println();
	for i in includes {
		fmt.println(`#include "${i}"`);
	}
	fmt.println("\nTEXT ·asyncPreempt(SB),NOSPLIT|NOFRAME,$0-0");
}
```

## arm64

Two registers are moved at a time. The frame's size is a multiple of 16, because the processor refuses any other stack pointer. The address to go on at cannot be in a register that has to keep its value, and a jump needs one, so R27 is lost: the assembler uses it for itself, and marks the places in its code where that matters as unsafe to stop at.

```file made/preempt.gl | `asyncPreempt` for arm64.
fn arm64() {
	head(["go_asm.h", "textflag.h"]);
	// The general registers, two at a time, from 8(RSP) on: at 0(RSP) is
	// the link register. Left out are R18, which belongs to the system,
	// R27, which the assembler uses, R28, which holds the task, and R29
	// and R30, which are saved as every function does.
	var l = Layout(size: 8);
	var free: List<int> = [];
	for i in 27 {
		if i != 18 {
			free.push(i);
		}
	}
	for var i = 0; i < len(free); i += 2 {
		l.add("STP", "LDP", `(R${free[i]}, R${free[i + 1]})`, 16);
	}
	val flags = l.size;
	val floats = flags + 8;
	// The stack pointer is a multiple of 16.
	val size = (floats + 8 + 15) / 16 * 16;
	lines(`
MOVD R30, ${-size}(RSP)
SUB $${size}, RSP
MOVD R29, -8(RSP)
SUB $8, RSP, R29
#ifdef GOOS_ios
MOVD R30, (RSP)
#endif
// Save GPs`);
	l.store("RSP");
	lines(`
MOVD NZCV, R0
MOVD R0, ${flags}(RSP)
MOVD FPSR, R0
MOVD R0, ${floats}(RSP)
// Save extended register state to p.xRegs.scratch
MOVD g_m(g), R0
MOVD m_p(R0), R0
ADD $(p_xRegs+xRegPerP_scratch), R0, R0`);
	val four = (i: int) => text.join([i, i + 1, i + 2, i + 3].map(n => `V${n}.B16`), ", ");
	for var i = 0; i < 32; i += 4 {
		line(`VST1.P [${four(i)}], 64(R0)`);
	}
	lines(`
CALL ·asyncPreempt2(SB)
// Restore non-GPs from *p.xRegs.cache
MOVD g_m(g), R0
MOVD m_p(R0), R0
MOVD (p_xRegs+xRegPerP_cache)(R0), R0`);
	for var i = 0; i < 32; i += 4 {
		line(`VLD1.P 64(R0), [${four(i)}]`);
	}
	lines(`
// Restore GPs
MOVD ${floats}(RSP), R0
MOVD R0, FPSR
MOVD ${flags}(RSP), R0
MOVD R0, NZCV`);
	l.load("RSP");
	// The signal handler has put the link register at the place above this
	// frame, and the address to go on at in R30.
	lines(`
MOVD ${size}(RSP), R30
MOVD -8(RSP), R29
MOVD (RSP), R27
ADD $${size + 16}, RSP
RET (R27)`);
}
```

## amd64

The flags are saved before anything can change them. The return goes over the stack here, so no register is lost.

```file made/preempt.gl | `asyncPreempt` for amd64.
// vectors is the registers of one of the three sets that a processor may
// have. All three put register i at 64 * i.
fn vectors(move: string, letter: string, n: int) Layout {
	var l = Layout(size: 0);
	for i in n {
		l.add(move, move, `${letter}${i}`, 64);
	}
	return l;
}

fn amd64() {
	head(["go_asm.h", "go_tls.h", "asm_amd64.h", "textflag.h"]);
	var l = Layout(size: 0);
	for r in ["AX", "CX", "DX", "BX", "SI", "DI", "R8", "R9", "R10", "R11", "R12", "R13", "R14", "R15"] {
		l.add("MOVQ", "MOVQ", r, 8);
	}
	val sse, avx2 = vectors("MOVUPS", "X", 16), vectors("VMOVDQU", "Y", 16);
	var avx512 = vectors("VMOVDQU64", "Z", 32);
	for i in 8 {
		avx512.add("KMOVQ", "KMOVQ", `K${i}`, 8);
	}
	val sets = [("SSE", sse), ("AVX2", avx2), ("AVX512", avx512)];
	val choose = (what: string) => lines(`
#ifdef GOEXPERIMENT_simd
CMPB internal∕cpu·X86+const_offsetX86HasAVX512(SB), $1
JE ${what}AVX512
CMPB internal∕cpu·X86+const_offsetX86HasAVX2(SB), $1
JE ${what}AVX2
#endif`);
	lines(`
PUSHQ BP
MOVQ SP, BP
// Save flags before clobbering them
PUSHFQ
// obj doesn't understand ADD/SUB on SP, but does understand ADJSP
ADJSP $${l.size}
// But vet doesn't know ADJSP, so suppress vet stack checking
NOP SP
// Save GPs`);
	l.store("SP");
	lines(`
// Save extended register state to p.xRegs.scratch
// Don't make assumptions about ABI register state. See mkpreempt.go
get_tls(CX)
MOVQ g(CX), R14
MOVQ g_m(R14), AX
MOVQ m_p(AX), AX
LEAQ (p_xRegs+xRegPerP_scratch)(AX), AX`);
	choose("save");
	for s in sets {
		fmt.println(`save${s.0}:`);
		s.1.store("AX");
		line("JMP preempt");
	}
	fmt.println("preempt:");
	lines(`
CALL ·asyncPreempt2(SB)
// Restore non-GPs from *p.xRegs.cache
MOVQ g_m(R14), AX
MOVQ m_p(AX), AX
MOVQ (p_xRegs+xRegPerP_cache)(AX), AX`);
	choose("restore");
	for s in sets {
		fmt.println(`restore${s.0}:`);
		s.1.load("AX");
		line("JMP restoreGPs");
	}
	fmt.println("restoreGPs:");
	line("// Restore GPs");
	l.load("SP");
	lines(`
ADJSP $-${l.size}
POPFQ
POPQ BP
RET`);
}
```

```file made/preempt.gl | The structs, and the choice between the four outputs.
// registers is the struct for the largest set of a machine.
fn registers(letter: string, bytes: int, masks: int) {
	fmt.println("\nstruct xRegs {");
	for i in 32 {
		line(`pub ${letter}${i}: Array<byte, ${bytes}>,`);
	}
	for i in masks {
		line(`pub K${i}: u64,`);
	}
	fmt.println("}");
}

fn main() {
	match text.join(os.args(), " ") {
		"arm64" => arm64(),
		"amd64" => amd64(),
		"arm64 regs" => registers("V", 16, 0),
		"amd64 regs" => registers("Z", 64, 8),
		_ => fmt.eprintln("preempt arm64|amd64 [regs]"),
	}
}
```

## What holds this page

```run | All four files are what the program gives.
gloss build -o preempt made/preempt.gl
for arch in arm64 amd64; do
	./preempt $arch >code.txt
	sed 1d "$ROOT/runtime/lib/preempt_$arch.s" | cmp - code.txt
	./preempt $arch regs >struct.txt
	sed '1,/^package /d' "$ROOT/runtime/lib/preempt_$arch.gl" | cmp - struct.txt
done
```

The struct has to have the registers where the assembly puts them. On arm64 they follow one another, 16 bytes each. On amd64 register i is at 64 * i for all three sets, so the small ones leave most of the struct unused, and the eight masks come at 2048.
