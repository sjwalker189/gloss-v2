title: The allocators for one size, given by a program
tab: Allocators by program
chapter: R.36
place: 3
need: Optional. Without these functions the runtime allocates by the general way, and small objects take longer.
search: A program in Gloss that writes the 17 functions of the Gloss runtime that each allocate objects of one size class, and the two tables that lead from a size to its function.

The general allocator looks up the size class, asks whether the object has pointers and whether anything is to be recorded, and then takes a few instructions to find a free object. For small objects the questions cost more than the work. So the runtime has a function for each of the first seven classes with pointers, one for each class from 16 to 80 bytes without, and one for objects of less than 16 bytes. In each the class and the size are constants, and the compiler drops what does not apply. [[8.3]] explains the allocator, and how compiled code calls these functions.

Each of the 14 fast functions gives up at its start if the collector marks or something is to be recorded, and calls one of three slow ones, which do all of it for every class.

The functions differ in little, so they come from two templates. A template is text with four kinds of marks, and the program below fills it in. In the runtime's source the same is said in another way: `malloc_stubs.gl` has the functions with constants whose names end in `_`, and a program of Go's put these functions into one another. That program is not in the tree, and the comments in the stubs are not in its output.

## The templates

```file made/malloc.gl | An object of one size class. `sizeclass` and `elemsize` are constants in the fast functions, and parameters in the slow ones.
// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Prints the functions of malloc_generated.gl, each of which allocates
// objects of one size class, or with the word tables the two tables that
// lead from a size to its function, malloc_tables_generated.gl.

import std.fmt;
import std.os;

// The templates. A line %if, %else or %end chooses, %use puts another
// template in its place, as far in as it stands itself, and a word with $
// is replaced.

// The function for objects of one size class, with pointers (scan) or
// without (noscan). The slow one is for all classes.
const smallText = `
fn $NAME($PARAMS) rawptr { unsafe {
%if fast
%if scan
	if typ == None {
		throw("$NAME: scan allocation without a type");
	}
%end
%else

%end
%use phase

%if fast
%use fast

		val spc = spanClass($CLASS << 1) | spanClass($NOSCAN);
		val elemsize = uintptr($SIZE);
		return $SLOW(size, typ, needzero, spc, elemsize);

	}

	lockRankMayQueueFinalizer();

	val sizeclass = $CLASS;
	val elemsize = $SIZE;
%else
%use slow
%end

	if doubleCheckMalloc {

%if scan
		doubleCheckSmallScanNoHeader(size, Some(typ), mp);
%else
		doubleCheckSmallNoScan(typ, mp);
%end

	}
	mp.mallocing = 1;

	var checkGCTrigger = false;
	val c = getMCache(mp);
%if fast
	val spc = spanClass(sizeclass << 1) | spanClass($NOSCAN);
%else

%end
	var span = c.alloc[spc];

	var v: gclinkptr;
	var x: rawptr;

%if scan
%use allocate
%else
%if fast
%use allocate
%else
	post: {
		%use allocate
	}
%end
%end
%if slow
	val gp = getg();
	if goexperiment.RuntimeSecret && gp.secret > 0 {

		addSecret(x, size);
	}

%use after
%end

	return x;
}}
`;
```

```file made/malloc.gl | What is between the start and the end of both.
// Takes an object from the span, or a new span, and prepares it.
const allocateText = `
%if noscan
	if runtimeFreegcEnabled && c.hasReusableNoscan(spc) {

		x = mallocgcSmallNoscanReuse(c, span, spc, elemsize, needzero);
		mp.mallocing = 0;
		releasem(mp);

%if fast
		return x;
%else
		break post;
%end

	}

%end
%use next

%if scan
%use bits
%else
	if needzero && span.needzero != 0 {
		memclrNoHeapPointers(x, elemsize);
	}
%end

%use publish
`;
```

Objects of less than 16 bytes without pointers share a block of 16. The next one goes behind the last, moved up to a multiple of 8, 4 or 2 if its size is one.

```file made/malloc.gl | A tiny object.
// The function for objects of less than 16 bytes without pointers, which
// share a block.
const tinyText = `
fn $NAME($PARAMS) rawptr { unsafe {
%use phase

%if fast
%use fast

		return $SLOW(size, typ, needzero);

	}

	lockRankMayQueueFinalizer();
%else
	val gp = getg();
	if goexperiment.RuntimeSecret && gp.secret > 0 {
		return mallocgcSmallNoScanSC2(size, typ, needzero);
	}

%use slow
%end

	val elemsize = $SIZE;

	if doubleCheckMalloc {
		doubleCheckTiny(size, typ, mp);
	}
	mp.mallocing = 1;

	val c = getMCache(mp);
	var off = c.tinyoffset;

	if size & 7 == 0 {
		off = alignUp(off, 8);
	} else if goarch.PtrSize == 4 && size == 12 {

		off = alignUp(off, 8);
	} else if size & 3 == 0 {
		off = alignUp(off, 4);
	} else if size & 1 == 0 {
		off = alignUp(off, 2);
	}
	if off + size <= maxTinySize && c.tiny != 0 {

		val x = unsafe.Pointer(c.tiny + off);
		c.tinyoffset = off + size;
		c.tinyAllocs++;
		mp.mallocing = 0;
		releasem(mp);
%if slow
		val elemsize = 0;
		%use after
%end

		return x;
	}

	var checkGCTrigger = false;
	var span = c.alloc[tinySpanClass];

	val nbytes = 8192;
	val nelems = u$SIZE((nbytes - unsafe.Sizeof(spanInlineMarkBits())) / $SIZE);
	var nextFreeFastResult: gclinkptr;
	if span.allocCache != 0 {
		val theBit = sys.TrailingZeros64(span.allocCache);
		val result = span.freeindex + u$SIZE(theBit);
		if result < nelems {
			val freeidx = result + 1;
			if !(freeidx % 64 == 0 && freeidx != nelems) {
				span.allocCache >>= uint(theBit + 1);
				span.freeindex = freeidx;
				span.allocCount++;
				nextFreeFastResult = gclinkptr(uintptr(result) * $SIZE + span.base());
			}
		}
	}
	var v = nextFreeFastResult;
	if v == 0 {
		v, span, checkGCTrigger = c.nextFree(tinySpanClass);
	}
	val x = unsafe.Pointer(v);
	(*Array<u64, 2>)(x)[0] = 0;
	(*Array<u64, 2>)(x)[1] = 0;

	if !raceenabled && (size < c.tinyoffset || c.tiny == 0) {

		c.tiny = uintptr(x);
		c.tinyoffset = size;
	}

%use publish
%if slow
%use after
%end

	return x;
}}
`;
```

The rest are the pieces that the templates have in common.

```file made/malloc.gl | What comes before an allocation.
// Nobody allocates while marking is brought to its end.
const phaseText = `
	if doubleCheckMalloc {
		if gcphase == _GCmarktermination {
			throw("mallocgc called with gcphase == _GCmarktermination");
		}
	}
`;

// The fast way ends here if the collector marks, or anything is to be
// recorded.
const fastText = `
	val mp = acquirem();

	val forceSlowPath = debug.malloc || gcBlackenEnabled != 0 || (goexperiment.RuntimeSecret && getg().secret > 0);

	if forceSlowPath {
		releasem(mp);
`;

// What the slow way does before it allocates.
const slowText = `
	lockRankMayQueueFinalizer();

	if debug.malloc {
		if val x = preMallocgcDebug(size, $TYP); x != nil {
			return x;
		}
	}

	if gcBlackenEnabled != 0 {

%use credit
	}

	val mp = acquirem();
`;

// A task that allocates while the collector marks has to help it.
const creditText = `
		var assistG = getg();
		if assistG.mp().curg != None {
			assistG = assistG.mp().running();
		}
		assistG.gcAssistBytes -= i64(size);
		if assistG.gcAssistBytes < 0 {
			gcAssistAlloc(assistG);
		}
`;
```

```file made/malloc.gl | Taking a free object, and its pointer mask. Objects of up to 512 bytes have the mask at the end of their span, a bit for each word.
// The next free object: the lowest bit of allocCache. nextFree is asked
// if there is none, or if the cache has to be filled again.
const nextText = `
	{

		var nextFreeFastResult: gclinkptr;
		if span.allocCache != 0 {
			val theBit = sys.TrailingZeros64(span.allocCache);
			val result = span.freeindex + u16(theBit);
			if result < span.nelems {
				val freeidx = result + 1;
				if !(freeidx % 64 == 0 && freeidx != span.nelems) {
					span.allocCache >>= uint(theBit + 1);
					span.freeindex = freeidx;
					span.allocCount++;
					nextFreeFastResult = gclinkptr(uintptr(result) * elemsize + span.base());
				}
			}
		}
		v = nextFreeFastResult;
		if v == 0 {
			v, span, checkGCTrigger = c.nextFree(spc);
		}
		x = unsafe.Pointer(v);
	}
`;

// Clears the object, and writes its pointer mask to the end of the span.
const bitsText = `
	if span.needzero != 0 {
		memclrNoHeapPointers(x, elemsize);
	}
	if goarch.PtrSize == 8 && elemsize == 8 {

		c.scanAlloc += 8;
	} else {
		val dataSize = size;
		val x = uintptr(x);

		if doubleCheckHeapSetType && (!heapBitsInSpan(dataSize) || !heapBitsInSpan($SIZE)) {
			throw("tried to write heap bits, but no heap bits in span");
		}

		val src0 = readUintptr(getGCMask(typ));

%if fast
		val elemsize = $SIZE;

%end
		var scanSize: uintptr;
		var src = src0;
		if typ.Size_ == goarch.PtrSize {
			src = (1 << (dataSize / goarch.PtrSize)) - 1;

			scanSize = dataSize;
		} else {

			if doubleCheckHeapSetType && !asanenabled && dataSize % typ.Size_ != 0 {
				throw("runtime: (*mspan).writeHeapBitsSmall: dataSize is not a multiple of typ.Size_");
			}
			scanSize = typ.PtrBytes;
			for var i = typ.Size_; i < dataSize; i += typ.Size_ {
				src |= src0 << (i / goarch.PtrSize);
				scanSize += typ.Size_;
			}
		}

		val dstBase, _ = spanHeapBitsRange(span.base(), pageSize, elemsize);
		val dst = unsafe.Pointer(dstBase);
		val o = (x - span.base()) / goarch.PtrSize;
		val i = o / ptrBits;
		val j = o % ptrBits;
		var bits: uintptr = elemsize / goarch.PtrSize;

		var bitsIsPowerOfTwo = bits & (bits - 1) == 0;
		if bits > ptrBits || (!bitsIsPowerOfTwo && j + bits > ptrBits) {

			val bits0 = ptrBits - j;
			val bits1 = bits - bits0;
			val dst0 = (*uintptr)(add(dst, (i + 0) * goarch.PtrSize));
			val dst1 = (*uintptr)(add(dst, (i + 1) * goarch.PtrSize));
			*dst0 = (*dst0) & (^uintptr(0) >> bits0) | (src << j);
			*dst1 = (*dst1) &^ ((1 << bits1) - 1) | (src >> bits0);
		} else {

			val dst = (*uintptr)(add(dst, i * goarch.PtrSize));
			*dst = (*dst) &^ (((1 << (min(bits, ptrBits))) - 1) << j) | (src << j);
		}

		val doubleCheck = false;
		if doubleCheck {
			writeHeapBitsDoubleCheck(span, x, dataSize, src, src0, i, j, bits, typ);
		}
		if doubleCheckHeapSetType {
			doubleCheckHeapType(x, dataSize, typ, None, span);
		}
		c.scanAlloc += scanSize;
	}
`;
```

```file made/malloc.gl | What comes after it.
// Makes the object known to the collector, and counts it.
const publishText = `
	publicationBarrier();

%if slow
	if writeBarrier.enabled {

		gcmarknewobject(span, uintptr(x));
	} else {

		span.freeIndexForScan = span.freeindex;
	}
%else
	span.freeIndexForScan = span.freeindex;
%end

	c.nextSample -= i64(elemsize);
	if c.nextSample < 0 || MemProfileRate != c.memProfRate {
		profilealloc(mp, x, elemsize);
	}
	mp.mallocing = 0;
	releasem(mp);

	if checkGCTrigger {
		if val t = (gcTrigger(kind: gcTriggerHeap)); t.test() {
			gcStart(t);
		}
	}
`;

// What the slow way does with the object.
const afterText = `
	if gcBlackenEnabled != 0 && elemsize != 0 {
		if val assistG = curm().curg; assistG != None {
			assistG.gcAssistBytes -= i64(elemsize - size);
		}
	}

	if debug.malloc {
		postMallocgcDebug(x, elemsize, $TYP);
	}
`;
```

## Filling them in

```file made/malloc.gl | The program that fills them in, the functions in their order, and the tables.
const templates: Map<string, string> = {
	"small": smallText,
	"allocate": allocateText,
	"tiny": tinyText,
	"phase": phaseText,
	"fast": fastText,
	"slow": slowText,
	"credit": creditText,
	"next": nextText,
	"bits": bitsText,
	"publish": publishText,
	"after": afterText,
};

// expand gives a template as code: in is what stands before each line.
fn expand(name: string, before: string, flags: Map<string, bool>, words: Map<string, string>) string {
	var out = "";
	var on: List<bool> = [];
	for l in templates[name].trimPrefix("\n").trimSuffix("\n").split("\n") {
		val t = l.trim();
		if val Some(flag) = t.cutPrefix("%if ") {
			on.push(flags[flag]);
		} else if t == "%else" {
			on[len(on) - 1] = !on[len(on) - 1];
		} else if t == "%end" {
			on = on[:len(on) - 1];
		} else if on.any(o => !o) {
			continue;
		} else if val Some(other) = t.cutPrefix("%use ") {
			out += expand(other, before + l[:len(l) - len(l.trimStart())].trimPrefix("\t"), flags, words);
		} else {
			var code = l;
			for word, value in words {
				code = code.replace("$" + word, value);
			}
			out += if code == "" { "\n" } else { before + code + "\n" };
		}
	}
	return out;
}

// The sizes of the first classes, by their numbers.
const sizes = [0, 8, 16, 24, 32, 48, 64, 80];

fn function(template: string, scan: bool, class: int, name: string, slowName: string) {
	val slow = class == 0;
	val more = if slow && template == "small" { ", spc: spanClass, elemsize: uintptr" } else { "" };
	fmt.println();
	fmt.print(expand(template, "", {"slow": slow, "fast": !slow, "scan": scan, "noscan": !scan}, {
		"NAME":   name,
		"SLOW":   slowName,
		"PARAMS": "size: uintptr, typ: " + (if slow && scan { "*_type" } else { "?*_type" }) + ", needzero: bool" + more,
		"CLASS":  fmt.sprint(class),
		"NOSCAN": if scan { "0" } else { "1" },
		"SIZE":   if template == "tiny" { "16" } else if slow { "elemsize_" } else { fmt.sprint(sizes[class]) },
		"TYP":    if scan { "Some(typ)" } else { "typ" },
	}));
}

fn functions() {
	fmt.print(`
import std.unsafe;

import runtime.internal.goarch;
import runtime.internal.goexperiment;
import runtime.internal.runtime.sys;
`);
	for var class = 1; class < len(sizes); class++ {
		function("small", true, class, `mallocgcSmallScanNoHeaderSC${class}`, "mallocgcSmallScanSlowPath");
	}
	function("tiny", false, 2, "mallocgcTinySC2", "mallocgcTinySlowPath");
	for var class = 2; class < len(sizes); class++ {
		function("small", false, class, `mallocgcSmallNoScanSC${class}`, "mallocgcSmallNoScanSlowPath");
	}
	function("tiny", false, 0, "mallocgcTinySlowPath", "");
	function("small", true, 0, "mallocgcSmallScanSlowPath", "");
	function("small", false, 0, "mallocgcSmallNoScanSlowPath", "");
}

// table prints the functions for the sizes from 0 to 80 bytes.
fn table(name: string, prefix: string, least: int) {
	fmt.print(`
var ${name} = Array<fn(size: uintptr, typ: ?*_type, needzero: bool) rawptr, ${sizes[len(sizes) - 1] + 1}>([mallocPanic,
`);
	for var size = 1; size <= sizes[len(sizes) - 1]; size++ {
		val class = sizes.findIndex(s => s >= size).unwrap(0);
		fmt.println(if size < least { "\tmallocPanic," } else { `	${prefix}${class},` });
	}
	fmt.println("]);");
}

fn main() {
	if os.args().first() == Some("tables") {
		fmt.print("\nimport std.unsafe;\n");
		table("mallocScanTable", "mallocgcSmallScanNoHeaderSC", 1);
		// Smaller ones are for the tiny allocator.
		table("mallocNoScanTable", "mallocgcSmallNoScanSC", 16);
	} else {
		functions();
	}
}
```

## What holds this page

```run | Both files are what the program gives.
gloss build -o malloc made/malloc.gl
./malloc >functions.txt
sed '1,/^package /d' "$ROOT/runtime/lib/malloc_generated.gl" | cmp - functions.txt
./malloc tables >tables.txt
sed '1,/^package /d' "$ROOT/runtime/lib/malloc_tables_generated.gl" | cmp - tables.txt
```

The sizes in the program are the first of [the size classes](size-classes.md#the-classes), and a change there has to be made here too.

One test in the slow function for objects with pointers is weaker than in the fast ones. It asks whether `elemsize_` fits, a constant of the stubs that is always 8, and not `elemsize`. The program gives it as the file has it. The test runs only with `doubleCheckHeapSetType`, which is off.
