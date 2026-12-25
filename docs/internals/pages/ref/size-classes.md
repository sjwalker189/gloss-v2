title: Size classes
tab: Size classes
chapter: R.32
need: Reference. The table is worked out by a program, which the page shows, and compared with the runtime's own.
search: The 67 sizes in which the Gloss runtime hands out small objects, with the pages of a span, the objects in it, and what is lost. It gives the program that works the sizes out, and the rules for finding an object's class.

The allocator does not hand out an object of 100 bytes. It hands out one of 112, the next of a fixed list of sizes, because a [[span]] that holds objects of one size needs no record of where each begins. A size of the list with its span is a **size class**. The longer the list, the less is lost in each object, and the more spans stand half empty.

## How the sizes are chosen

The sizes start 8 bytes apart, and the steps grow with them: from 128 bytes on, a step is an eighth of the size or less. For each size the span is made long enough that at most an eighth of it is left over at its end. A size is dropped if the next one fits as often into the same pages. In the end every size grows until the span is full, or nearly.

{{code docs/internals/gen/sizes.gl sizesClasses}}

This is the generator's own code. The check of the site runs it and compares all it gives with the arrays `SizeClassToSize` and `SizeClassToNPages` in `runtime/lib/internal/runtime/gc/sizeclasses.gl`. The runtime has the finished arrays, and no program that makes them: the original was a tool of Go's.

## From a size to its class

{{code docs/internals/gen/sizes.gl sizesClassOf}}

The runtime does not search. Two arrays have the answers: `SizeToSizeClass8`, one entry for every 8 bytes, for sizes up to 1016, and `SizeToSizeClass128`, one for every 128 bytes from 1024 on, for the rest. The size is divided and rounded up to find the entry. This is why sizes above 1024 are multiples of 128.

To find the object that an address inside a span belongs to, its distance from the start of the span is divided by the size. Division is slow, so a third array, `SizeClassToDivMagic`, has a number for each class to multiply by: 2^32 - 1 divided by the size, rounded down, plus 1. The upper 32 bits of the product of 64 are the quotient. The check holds all three arrays to these rules.

## The classes

A page is 8192 bytes here, whatever the system's pages are. Class 0 is left out: it stands for objects of more than 32768 bytes, which have a span of their own. *Lost at worst* is the part of a span that holds nothing of use when every object is one byte larger than the class before could hold.

{{table size-classes}}
