package unsafehelper

import (
	"testing"

	"github.com/solsw/errorhelper"
)

func TestByte4Uint32Misaligned(t *testing.T) {
	var s struct {
		_    uint32
		_    byte
		data [4]byte
	}
	defer func() {
		if got := recover(); got != "unsafehelper.Cast: address is misaligned for To" {
			t.Errorf("Byte4Uint32 panic = %v, want alignment panic", got)
		}
	}()
	Byte4Uint32(&s.data)
}

func TestByte4Uint32Aligned(t *testing.T) {
	var u uint32
	b := Uint32Byte4(&u)
	if got := Byte4Uint32(b); got != &u {
		t.Errorf("Byte4Uint32 returned %p, want original address %p", got, &u)
	}
	if got := Byte4Uint32(nil); got != nil {
		t.Errorf("Byte4Uint32(nil) = %p, want nil", got)
	}
}

func TestCastSizeMismatch(t *testing.T) {
	tests := []struct {
		name              string
		wantErrPanicError string
		fn                func()
	}{
		{name: "byte to int32",
			wantErrPanicError: "unsafehelper.Cast: From and To have different sizes",
			fn: func() {
				var b byte
				_ = Cast[byte, int32](&b)
			},
		},
		{name: "int64 to int16",
			wantErrPanicError: "unsafehelper.Cast: From and To have different sizes",
			fn: func() {
				var i int64
				_ = Cast[int64, int16](&i)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotErrPanic := func() (errPanic error) {
				defer func() {
					errorhelper.PanicToError(recover(), &errPanic)
				}()
				tt.fn()
				return nil
			}()
			gotErrPanicError := ""
			if gotErrPanic != nil {
				gotErrPanicError = gotErrPanic.Error()
			}
			if gotErrPanicError != tt.wantErrPanicError {
				t.Errorf("Cast() panic = '%v', want '%v'", gotErrPanicError, tt.wantErrPanicError)
			}
		})
	}
}
