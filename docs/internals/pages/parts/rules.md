title: The machine-independent rules
tab: The general rules
chapter: 4.14
place: 1
need: Required.
search: What happens to values of several words in the Gloss compiler, step by step, with the algorithm, a worked example, its cost and its test, for those who write their own compiler and need every detail of it.

{{check parts-needed}}
| Rules that begin with | What |
| --- | --- |
| `(ConstString {str})` | a |
| `(ConstSlice)` | a |
| `(ConstInterface)` | a |
| `(PtrIndex <t> ptr idx)` | a |
| `(EqInter x y)` | a |
| `(NeqInter x y)` | a |
| `(EqSlice x y)` | a |
| `(NeqSlice x y)` | a |
| `(Load <t> _ _) && t.isStruct()` | a |
| `(Load <t> ptr mem) && t.isArray()` | a |
