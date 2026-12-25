title: amd64 rules: masks inside vector instructions
tab: amd64 rules: masks
chapter: R.18
place: 9
need: Not needed. No program makes the operations of these rules.
search: The rewrite rules of the Gloss compiler that move a mask into a vector instruction of amd64. They serve an experiment that is off, so nothing applies them.

An instruction for vectors can take a mask, and then gives a result only for the parts that the mask chooses. These rules move a mask that stands after an instruction into it. [Vectors, masks, loads and stores](rules-amd64-vectors.md) says why nothing applies them, and [General rules](rules-generic.md) how to read them.

## The other parts are zero

`VMOVDQU8Masked128 x mask` keeps the parts of `x` that the mask chooses and makes the others 0. An instruction and this move after it are the masked form of the instruction.

{{rules simdAMD64 | * :: (VMOVDQU8Masked128 (VPABSB128 x) mask) :: (VMOVDQU64Masked512 (VPSRLQ512const [a] x) mask)}}

## The other parts come from another vector

`Merging` in a name says so: the first argument has the parts that the mask does not choose.

{{rules simdAMD64 | * :: (VPBLENDMBMasked512 dst (VGF2P8MULB512 x y) mask) :: (VPBLENDVB256 dst (VSUBPS256 x y) mask)}}
