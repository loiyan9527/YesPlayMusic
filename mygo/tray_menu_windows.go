//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

type winPoint struct{ X, Y int32 }

type winRect struct{ Left, Top, Right, Bottom int32 }

// pollOutsideClick reports a new mouse press outside the popup window. The
// cursor and window rect are both in physical pixels, so per-monitor DPI
// needs no conversion.
func pollOutsideClick(hwnd uintptr, wasDown bool) (outside, down bool) {
	const vkLButton, vkRButton = 0x01, 0x02
	held := func(vk uintptr) bool {
		r, _, _ := procGetAsyncKeyState.Call(vk)
		return int16(r) < 0
	}
	if !held(vkLButton) && !held(vkRButton) {
		return false, false
	}
	if wasDown {
		return false, true
	}
	var pt winPoint
	if r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); r == 0 {
		return false, true
	}
	var rect winRect
	if r, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); r == 0 {
		return false, true
	}
	return pt.X < rect.Left || pt.X >= rect.Right || pt.Y < rect.Top || pt.Y >= rect.Bottom, true
}
