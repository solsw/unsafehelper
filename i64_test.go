package unsafehelper

import (
	"encoding/binary"
	"testing"

	"github.com/solsw/errorhelper"
)

func TestInt64Uint64(t *testing.T) {
	type args struct {
		i64 int64
	}
	tests := []struct {
		name string
		args args
		want uint64
	}{
		{name: "0",
			args: args{i64: 0},
			want: 0,
		},
		{name: "1",
			args: args{i64: 1},
			want: 1,
		},
		{name: "-1",
			args: args{i64: -1},
			want: ^uint64(0),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := *Int64Uint64(&tt.args.i64); got != tt.want {
				t.Errorf("Int64Uint64() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInt64Byte8(t *testing.T) {
	for _, value := range []int64{1, 256, 65536, 0x1122334455667788, -1} {
		var want [8]byte
		binary.NativeEndian.PutUint64(want[:], uint64(value))
		if got := *Int64Byte8(&value); got != want {
			t.Errorf("Int64Byte8(%d) = % x, want % x", value, got, want)
		}
	}
}

func TestByte8Int64(t *testing.T) {
	// Give each byte array the alignment required by the integer view.
	tests := []struct {
		_    [0]int64
		data [8]byte
	}{
		{data: [8]byte{0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
		{data: [8]byte{0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
		{data: [8]byte{0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00}},
		{data: [8]byte{0x88, 0x77, 0x66, 0x55, 0x44, 0x33, 0x22, 0x11}},
	}
	for i := range tests {
		data := &tests[i].data
		want := int64(binary.NativeEndian.Uint64(data[:]))
		if got := *Byte8Int64(data); got != want {
			t.Errorf("Byte8Int64(% x) = %d, want %d", *data, got, want)
		}
	}
}

func TestInt64Byte(t *testing.T) {
	var native [8]byte
	binary.NativeEndian.PutUint64(native[:], 0x1122334455667788)
	type args struct {
		i64 int64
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
				i64: 0x1122334455667788,
				i:   -1,
			},
			wantErrPanicError: "runtime error: index out of range [-1]",
		},
		{name: "index out of range 2",
			args: args{
				i64: 0x1122334455667788,
				i:   8,
			},
			wantErrPanicError: "runtime error: index out of range [8] with length 8",
		},
		{name: "0",
			args: args{i64: 0x1122334455667788, i: 0},
			want: native[0],
		},
		{name: "1",
			args: args{i64: 0x1122334455667788, i: 1},
			want: native[1],
		},
		{name: "6",
			args: args{i64: 0x1122334455667788, i: 6},
			want: native[6],
		},
		{name: "7",
			args: args{i64: 0x1122334455667788, i: 7},
			want: native[7],
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got byte
			gotErrPanic := func() (errPanic error) {
				defer func() {
					errorhelper.PanicToError(recover(), &errPanic)
				}()
				got = Int64Byte(&tt.args.i64, tt.args.i)
				return nil
			}()
			if tt.wantErrPanicError != "" {
				gotErrPanicError := ""
				if gotErrPanic != nil {
					gotErrPanicError = gotErrPanic.Error()
				}
				if gotErrPanicError != tt.wantErrPanicError {
					t.Errorf("Int64Byte() panic = '%v', want '%v'", gotErrPanicError, tt.wantErrPanicError)
				}
				return
			}
			if got != tt.want {
				t.Errorf("Int64Byte() = %#x, want %#x", got, tt.want)
			}
		})
	}
}
