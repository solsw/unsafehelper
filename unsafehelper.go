package unsafehelper

import (
	"unsafe"
)

// Cast returns f reinterpreted as a *To pointing to the same storage.
// It panics if From and To have different sizes or f is misaligned for To.
// For equal-sized types, a nil f returns nil.
//
// The caller must ensure that From and To have compatible memory layouts,
// including Go pointers at the same offsets. The garbage collector scans the
// storage using its original layout.
func Cast[From, To any](f *From) *To {
	if unsafe.Sizeof(*new(From)) != unsafe.Sizeof(*new(To)) {
		panic("unsafehelper.Cast: From and To have different sizes")
	}
	if uintptr(unsafe.Pointer(f))%unsafe.Alignof(*new(To)) != 0 {
		panic("unsafehelper.Cast: address is misaligned for To")
	}
	return (*To)(unsafe.Pointer(f))
}
