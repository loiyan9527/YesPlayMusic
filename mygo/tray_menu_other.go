//go:build !windows

package main

// pollOutsideClick is Windows-only; other platforms use the window's blur.
func pollOutsideClick(hwnd uintptr, wasDown bool) (outside, down bool) {
	return false, false
}
