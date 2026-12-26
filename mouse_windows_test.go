package main

import (
	"testing"
	"unsafe"
)

func TestInputSize(t *testing.T) {
	want := uintptr(40) // 64bit の sizeof(INPUT)
	if unsafe.Sizeof(uintptr(0)) == 4 {
		want = 28
	}
	if got := unsafe.Sizeof(input{}); got != want {
		t.Errorf("sizeof(INPUT) = %d, want %d", got, want)
	}
}
