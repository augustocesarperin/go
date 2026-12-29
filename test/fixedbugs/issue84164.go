// run

//go:build linux || darwin

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Loads must not be moved before the bounds check that guards them,
// not even to pair them with a load that is already done.

package main

import (
	"encoding/binary"
	"fmt"
	"syscall"
	"unsafe"
)

//go:noinline
func header(b []byte) (tag, length uint32) {
	return binary.BigEndian.Uint32(b[0:4]), binary.BigEndian.Uint32(b[4:8])
}

//go:noinline
func sum32(s []uint32) uint32 {
	x := s[0]
	if len(s) > 1 {
		x += s[1]
	}
	return x
}

//go:noinline
func sum64(s []uint64) uint64 {
	x := s[0]
	if len(s) > 1 {
		x += s[1]
	}
	return x
}

//go:noinline
func sumFloat64(s []float64) float64 {
	x := s[0]
	if len(s) > 1 {
		x += s[1]
	}
	return x
}

//go:noinline
func sumBigArray(p unsafe.Pointer, n int) uint64 {
	s := (*[1 << 20]uint64)(p)[:n:n]
	x := s[0]
	if len(s) > 1 {
		x += s[1]
	}
	return x
}

func main() {
	// Allocate 2 pages of memory.
	p := syscall.Getpagesize()
	b, err := syscall.Mmap(-1, 0, 2*p, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		panic(err)
	}
	// Mark the second page as faulting.
	if err := syscall.Mprotect(b[p:], syscall.PROT_NONE); err != nil {
		panic(err)
	}

	// Use the last bytes of the good page.
	end4 := unsafe.Pointer(&b[p-4])
	end8 := unsafe.Pointer(&b[p-8])

	sum32(unsafe.Slice((*uint32)(end4), 1))
	sum64(unsafe.Slice((*uint64)(end8), 1))
	sumFloat64(unsafe.Slice((*float64)(end8), 1))
	sumBigArray(end8, 1)

	defer func() {
		want := "runtime error: slice bounds out of range [:8] with capacity 4"
		if got := fmt.Sprint(recover()); got != want {
			panic("got panic " + got + ", want " + want)
		}
	}()
	header(b[p-4 : p : p])
}
