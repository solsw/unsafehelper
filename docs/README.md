# unsafehelper

[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/unsafehelper.svg)](https://pkg.go.dev/github.com/solsw/unsafehelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/unsafehelper)

`unsafehelper` lets you view the same Go value through a different pointer
type. Use `Cast` for types with compatible layouts, or a named helper to
view an integer as signed, unsigned, or a fixed-size array of bytes.

## Installation

```sh
go get github.com/solsw/unsafehelper
```

```go
import "github.com/solsw/unsafehelper"
```

## The `Cast` primitive

```go
func Cast[From, To any](f *From) *To
```

`Cast` checks the sizes of `From` and `To` first. A size mismatch panics,
even when `f` is nil. For equal-sized types, nil returns nil and a non-nil
address must satisfy the alignment of `To` or the call panics.

The caller must ensure that the types have compatible memory layouts, including
Go pointers at the same offsets. The garbage collector uses the original
layout and can reclaim an object whose only reference was written into a
field it treats as ordinary data.

Writing through the returned pointer updates the original value.

```go
i := int32(-1)
u := unsafehelper.Cast[int32, uint32](&i)
fmt.Println(*u) // 4294967295
*u = 7
fmt.Println(i) // 7
```

## Convenience wrappers

The signed/unsigned and byte-array helpers return pointers and accept nil.
The indexed helpers read a byte and require a non-nil pointer.

### Signed ⇄ unsigned

Reinterpret a value as its same-width counterpart of the opposite signedness.
The underlying bits are untouched.

| Function | Converts |
|----------|----------|
| `ByteInt8`   / `Int8Byte`     | `byte` ⇄ `int8` |
| `Int16Uint16` / `Uint16Int16` | `int16` ⇄ `uint16` |
| `Int32Uint32` / `Uint32Int32` | `int32` ⇄ `uint32` |
| `Int64Uint64` / `Uint64Int64` | `int64` ⇄ `uint64` |

### Value ⇄ fixed-size byte array

View an integer as its raw byte array, or a byte array as an integer. The bytes
follow the platform's native memory layout (little-endian on x86/amd64).
Converting a byte array to an integer pointer panics if the address is
misaligned for the integer type. A byte array has byte alignment and can start
at an odd address, for example when it follows a one-byte field in a struct.

| Function | Converts |
|----------|----------|
| `Int16Byte2`  / `Byte2Int16`  | `int16`  ⇄ `[2]byte` |
| `Uint16Byte2` / `Byte2Uint16` | `uint16` ⇄ `[2]byte` |
| `Int32Byte4`  / `Byte4Int32`  | `int32`  ⇄ `[4]byte` |
| `Uint32Byte4` / `Byte4Uint32` | `uint32` ⇄ `[4]byte` |
| `Int64Byte8`  / `Byte8Int64`  | `int64`  ⇄ `[8]byte` |
| `Uint64Byte8` / `Byte8Uint64` | `uint64` ⇄ `[8]byte` |

### Indexed byte access

Index zero reads the byte at the lowest memory address. This is the least
significant byte on little-endian hosts and the most significant byte on
big-endian hosts. A nil pointer or an out-of-range index panics.

| Function | Value type | Valid `i` |
|----------|-----------|-----------|
| `Int16Byte`  / `Uint16Byte` | `int16`  / `uint16` | `0..1` |
| `Int32Byte`  / `Uint32Byte` | `int32`  / `uint32` | `0..3` |
| `Int64Byte`  / `Uint64Byte` | `int64`  / `uint64` | `0..7` |

## Examples

### View an aligned integer as bytes

```go
v := uint32(0x04030201)
b := unsafehelper.Uint32Byte4(&v)
fmt.Printf("% x\n", *b) // little-endian: 01 02 03 04, big-endian: 04 03 02 01
fmt.Println(unsafehelper.Byte4Uint32(b) == &v) // true
```

### Read an integer at a byte offset

For a buffer with arbitrary alignment, use `encoding/binary`. Choose the
order specified by the data format, or `binary.NativeEndian` for host-native
data. This example reads a little-endian field following a one-byte header.

```go
buf := []byte{0xff, 0x01, 0x02, 0x03, 0x04}
v := binary.LittleEndian.Uint32(buf[1:])
fmt.Printf("%#x\n", v) // 0x4030201
```
