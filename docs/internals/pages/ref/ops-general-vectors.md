title: General operations on vectors
tab: General vector operations
chapter: R.12
place: 3
need: Optional. Nothing in the tree makes these operations; a rebuild can leave them out.
search: The general SSA operations of the Gloss compiler on vectors, which serve an experiment that is off and are not used by any program. The table gives the arguments, the auxiliary value and the flags of each.

No program makes these operations: the experiment that they serve is off. They are here because the compiler has them, and because each takes a number, which [counts for the ones after it](ops.md#the-order-of-the-numbers).

A name is what is done, and then the vector: `AddFloat32x4` adds two vectors of four `f32`. `Masked` stands for a third argument that says which elements are wanted. The names are all that is known here of what they compute.

{{table ops-generic-vectors}}
