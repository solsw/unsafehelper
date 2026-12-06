package unsafehelper

import (
	"encoding/binary"
	"testing"

	"github.com/solsw/errorhelper"
)

func TestInt32Uint32(t *testing.T) {
	type args struct {
		i32 int32
	}
	tests := []struct {
		name string
		args args
		want uint32
	}{
		{name: "0",
			args: args{i32: 0},
			want: 0,
		},
		{name: "1",
			args: args{i32: 1},
			want: 1,
		},
		{name: "-1",
			args: args{i32: -1},
			want: 0b_11111111111111111111111111111111,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := *Int32Uint32(&tt.args.i32); got != tt.want {
				t.Errorf("Int32Uint32() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInt32Byte4(t *testing.T) {
	for _, value := range []int32{1, 256, 65536, 12345678, 0x11223344, -1} {
		var want [4]byte
		binary.NativeEndian.PutUint32(want[:], uint32(value))
		if got := *Int32Byte4(&value); got != want {
			t.Errorf("Int32Byte4(%d) = % x, want % x", value, got, want)
		}
	}
}

func TestByte4Int32(t *testing.T) {
	// Give each byte array the alignment required by the integer view.
	tests := []struct {
		_    [0]int32
		data [4]byte
	}{
		{data: [4]byte{0x01, 0x00, 0x00, 0x00}},
		{data: [4]byte{0x00, 0x01, 0x00, 0x00}},
		{data: [4]byte{0x00, 0x00, 0x01, 0x00}},
		{data: [4]byte{0x4e, 0x61, 0xbc, 0x00}},
		{data: [4]byte{0x44, 0x33, 0x22, 0x11}},
	}
	for i := range tests {
		data := &tests[i].data
		want := int32(binary.NativeEndian.Uint32(data[:]))
		if got := *Byte4Int32(data); got != want {
			t.Errorf("Byte4Int32(% x) = %d, want %d", *data, got, want)
		}
	}
}

func TestInt32Byte(t *testing.T) {
	var native [4]byte
	binary.NativeEndian.PutUint32(native[:], 0x44332211)
	type args struct {
		i32 int32
		i   int
	}
	tests := []struct {
		name              string
		args              args
		wantErrPanicError string
		want              byte
	}{
		{name: "index out of range 1",
			args: args{
				i32: 0x44332211,
				i:   -1,
			},
			wantErrPanicError: "runtime error: index out of range [-1]",
		},
		{name: "index out of range 2",
			args: args{
				i32: 0x44332211,
				i:   12,
			},
			wantErrPanicError: "runtime error: index out of range [12] with length 4",
		},
		{name: "0",
			args: args{i32: 0x44332211, i: 0},
			want: native[0],
		},
		{name: "1",
			args: args{i32: 0x44332211, i: 1},
			want: native[1],
		},
		{name: "2",
			args: args{i32: 0x44332211, i: 2},
			want: native[2],
		},
		{name: "3",
			args: args{i32: 0x44332211, i: 3},
			want: native[3],
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got byte
			gotErrPanic := func() (errPanic error) {
				defer func() {
					errorhelper.PanicToError(recover(), &errPanic)
				}()
				got = Int32Byte(&tt.args.i32, tt.args.i)
				return nil
			}()
			if tt.wantErrPanicError != "" {
				gotErrPanicError := ""
				if gotErrPanic != nil {
					gotErrPanicError = gotErrPanic.Error()
				}
				if gotErrPanicError != tt.wantErrPanicError {
					t.Errorf("Int32Byte() panic = '%v', want '%v'", gotErrPanicError, tt.wantErrPanicError)
				}
				return
			}
			if got != tt.want {
				t.Errorf("Int32Byte() = %#x, want %#x", got, tt.want)
			}
		})
	}
}
