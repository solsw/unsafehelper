package unsafehelper

import (
	"encoding/binary"
	"testing"

	"github.com/solsw/errorhelper"
)

func TestInt16Uint16(t *testing.T) {
	type args struct {
		i16 int16
	}
	tests := []struct {
		name string
		args args
		want uint16
	}{
		{name: "0",
			args: args{i16: 0},
			want: 0,
		},
		{name: "1",
			args: args{i16: 1},
			want: 1,
		},
		{name: "-1",
			args: args{i16: -1},
			want: 0b_1111111111111111,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := *Int16Uint16(&tt.args.i16); got != tt.want {
				t.Errorf("Int16Uint16() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInt16Byte2(t *testing.T) {
	for _, value := range []int16{1, 256, 0x1122, -1} {
		var want [2]byte
		binary.NativeEndian.PutUint16(want[:], uint16(value))
		if got := *Int16Byte2(&value); got != want {
			t.Errorf("Int16Byte2(%d) = % x, want % x", value, got, want)
		}
	}
}

func TestByte2Int16(t *testing.T) {
	// Give each byte array the alignment required by the integer view.
	tests := []struct {
		_    [0]int16
		data [2]byte
	}{
		{data: [2]byte{0x01, 0x00}},
		{data: [2]byte{0x00, 0x01}},
		{data: [2]byte{0x22, 0x11}},
	}
	for i := range tests {
		data := &tests[i].data
		want := int16(binary.NativeEndian.Uint16(data[:]))
		if got := *Byte2Int16(data); got != want {
			t.Errorf("Byte2Int16(% x) = %d, want %d", *data, got, want)
		}
	}
}

func TestInt16Byte(t *testing.T) {
	var native [2]byte
	binary.NativeEndian.PutUint16(native[:], 0x1122)
	type args struct {
		i16 int16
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
				i16: 0x1122,
				i:   -1,
			},
			wantErrPanicError: "runtime error: index out of range [-1]",
		},
		{name: "index out of range 2",
			args: args{
				i16: 0x1122,
				i:   2,
			},
			wantErrPanicError: "runtime error: index out of range [2] with length 2",
		},
		{name: "0",
			args: args{i16: 0x1122, i: 0},
			want: native[0],
		},
		{name: "1",
			args: args{i16: 0x1122, i: 1},
			want: native[1],
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got byte
			gotErrPanic := func() (errPanic error) {
				defer func() {
					errorhelper.PanicToError(recover(), &errPanic)
				}()
				got = Int16Byte(&tt.args.i16, tt.args.i)
				return nil
			}()
			if tt.wantErrPanicError != "" {
				gotErrPanicError := ""
				if gotErrPanic != nil {
					gotErrPanicError = gotErrPanic.Error()
				}
				if gotErrPanicError != tt.wantErrPanicError {
					t.Errorf("Int16Byte() panic = '%v', want '%v'", gotErrPanicError, tt.wantErrPanicError)
				}
				return
			}
			if got != tt.want {
				t.Errorf("Int16Byte() = %#x, want %#x", got, tt.want)
			}
		})
	}
}
