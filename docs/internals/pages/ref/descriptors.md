title: Type descriptors, field by field
tab: Descriptor records
chapter: R.30
place: 1
need: Reference. Offsets, sizes and readers are made from the source each time the site is; what a field holds is written by hand.
search: The records of Gloss's type descriptors: every field of Type, ArrayType, StructType, MapType, UncommonType, Method, ITab and the caches of type switches, with its offset, its size, what it holds, who writes it and who reads it, and a whole descriptor in bytes.

The [[garbage collector]] has to know where the pointers in an object are, a `match` on a type has to know the type, and printing a value has to know its fields. For all of this the compiler writes a [[type descriptor]] into the program for each type that needs one. The compiler that writes it and the runtime that reads it agree on nothing but the offsets below. [[8.1]] explains how the descriptors are used, and [[3.39]] how they are written.

## How to read the tables

- **Offset** and **size** are in bytes, and those that the compiler itself uses: `unsafe.Offsetof` and `unsafe.Sizeof` of each field, compiled for the three machines. One number is right for all of them. Where they differ there are three, `linux/arm64 / linux/amd64 / darwin/arm64`, but on this page there is no such case.
- Between two fields there may be unused bytes. They are 0, and so are fields named `_`, which the tables leave out.
- A number is little-endian. An address is 8 bytes. A list is 24 bytes: the address of its elements, their number, and the room there is; a text is its address and its length. An offset such as `NameOff` is a signed number of 4 bytes.
- **Written by** names the function of the compiler that writes the field, and one of the runtime if it makes such records too. Reflection also makes descriptors, in functions such as `ArrayOf`.
- **Read by** names functions of the runtime, of `internal/abi`, `internal/runtime/maps` and `reflect` that read the field, those with the most places first. A name after `&` takes the field's address, or passes the record on inside it. The compiler's checker finds them, so a reader that goes round it, through an address that it worked out itself, is missing: compiled code reads `ITab.Hash`, for example, and `reflect` keeps some records under other names.

{{table records | Descriptors}}

## The order of the parts

A descriptor is one piece of memory with up to four parts, one after another without a gap.

```layout | A whole descriptor. Only the first part is always there.
? record : `Type`, or the record of the kind, which begins with a `Type`
? UncommonType : if the flag `TFlagUncommon` is set: the type has a name or methods
? parts : for a function the addresses of its parameters' and results' descriptors, for an interface its `Imethod`s, for a struct its `StructField`s
? methods : `Mcount` records `Method`
```

The size of a descriptor follows from this, and the runtime uses it: it walks through all descriptors of types without a name, from `moduledata.types` + 8 on, by adding the size of each and rounding up to 8. They end `moduledata.typedesclen` bytes after `types`.

This is the descriptor of a small struct, for a program that prints one:

{{code docs/internals/running/records.gl Rect}}

{{dump descriptor Rect in running/records.gl | TFlag, Kind_, Moff | The whole descriptor of `Rect`: a `StructType`, an `UncommonType`, three `StructField`s and one `Method`. The flags are 1, 2 and 4: more follows, the text has a star too many, and the type has a name. A `Moff` of 88 leads from the `UncommonType`, at 50, over itself and the three fields.}}

An interface has the same parts. Its methods are `Imethod`s, and a list of `Method` is never there.

{{dump descriptor Shape in running/records.gl | Methods, Moff | The descriptor of the interface `Shape`, with one method. Nothing is at `Moff`, since `Mcount` is 0.}}

## Names

A name is not a Gloss text but bytes of its own form, so that it needs no address to be moved:

```layout | A name. `StructField.Name` and each `PkgPath` of 8 bytes is its address, and a `NameOff` its distance from `moduledata.types`.
1 flags : 1: public, 2: a tag follows, 4: a package follows, 8: an embedded field
? length : a [[varint]]
? name
? length of the tag : a varint, if flag 2 is set
? tag
4 package : a `NameOff`, if flag 4 is set; not aligned
```

The package is there only for a method or a field that is not public and whose package is not that of the type.

## The records

{{table descriptor-fields}}

## The constants

{{table record-values | Kinds of types | Flags of types}}

## What holds this page

The names, their order, their offsets and sizes come from the source and the compiler. A name under *Written by* has to be a function that has the field's name in it. On both machines with Linux the site's check walks through all descriptors without a name of the running program by the rule for the size, and has to end at `typedesclen`; it compares the hash of some of them with the rule in the table. What a field holds is otherwise not checked by a program.

To test your own descriptors, let the released runtime read them: link an object with them, and print a value of each kind with `fmt.println`.
