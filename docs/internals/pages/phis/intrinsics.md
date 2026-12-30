title: Calls that become operations
tab: Intrinsic calls
chapter: 4.11
need: Partly required.
search: x.

{{check phiscalls-types}}
| Operation | What comes out | Its type |
| --- | --- | --- |
| `Sqrt`, `Floor`, `Ceil`, `Trunc`, `Round`, `RoundToEven`, `Abs`, `FMA` | a value | `float64` |
| `Ctz8`, `Ctz16`, `Ctz32`, `Ctz64`, `BitLen8`, `BitLen16`, `BitLen32`, `BitLen64`, `PopCount16`, `PopCount32`, `PopCount64` | a value | `int` |
| `Bswap32`, `BitRev32`, `RotateLeft32` | a value | `uint32` |
| `Bswap64`, `BitRev64`, `RotateLeft64` | a value | `uint64` |
| `BitRev16`, `RotateLeft16` | a value | `uint16` |
| `BitRev8`, `RotateLeft8` | a value | `uint8` |
| `GetCallerPC`, `GetClosurePtr` | a value | `uintptr` |
| `GetCallerSP` | a value, from the memory | `uintptr` |
| `Mul64uhilo`, `Add64carry`, `Sub64borrow`, `Div128u` | two values | `uint64` |
| `Mul64uover` | two values | `uint` |
| `AtomicLoad8`, `AtomicExchange8`, `AtomicAnd8value`, `AtomicOr8value` | a value and the memory | `uint8` |
| `AtomicLoad32`, `AtomicExchange32`, `AtomicAdd32`, `AtomicAnd32value`, `AtomicOr32value` | a value and the memory | `uint32` |
| `AtomicLoad64`, `AtomicExchange64`, `AtomicAdd64`, `AtomicAnd64value`, `AtomicOr64value` | a value and the memory | `uint64` |
| `AtomicLoadPtr` | a value and the memory | `*uint8` |
| `AtomicCompareAndSwap32`, `AtomicCompareAndSwap64` | a value and the memory | `bool` |
| `AtomicStore8`, `AtomicStore32`, `AtomicStore64`, `AtomicStorePtrNoWB`, `AtomicAnd8`, `AtomicAnd32`, `AtomicOr8`, `AtomicOr32`, `PrefetchCache`, `PrefetchCacheStreamed` | the memory | |
