//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	k32     = syscall.NewLazyDLL("kernel32.dll")
	getMode = k32.NewProc("GetConsoleMode")
	setMode = k32.NewProc("SetConsoleMode")
	getInfo = k32.NewProc("GetConsoleScreenBufferInfo")
)

// enableVT turns on ANSI colour sequences (needed on classic consoles).
func enableVT() {
	h := syscall.Handle(os.Stdout.Fd())
	var m uint32
	if r, _, _ := getMode.Call(uintptr(h), uintptr(unsafe.Pointer(&m))); r != 0 {
		setMode.Call(uintptr(h), uintptr(m|0x0004))
	}
}

type coord struct{ X, Y int16 }
type smallRect struct{ L, T, R, B int16 }
type csbi struct {
	Size, Pos coord
	Attr      uint16
	Win       smallRect
	Max       coord
}

func termSize() (int, int) {
	var i csbi
	if r, _, _ := getInfo.Call(uintptr(os.Stdout.Fd()), uintptr(unsafe.Pointer(&i))); r != 0 {
		w, h := int(i.Win.R-i.Win.L+1), int(i.Win.B-i.Win.T)
		if w > 0 && h > 1 {
			return w, h
		}
	}
	return 80, 24
}
