//go:build windows && amd64

package main

var (
	procGetWindowLongPtrW = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW = user32.NewProc("SetWindowLongPtrW")
)

func setWndProc(hwnd, newProc uintptr) uintptr {
	const gwlWndProc = ^uintptr(3) // -4
	prev, _, _ := procSetWindowLongPtrW.Call(hwnd, gwlWndProc, newProc)
	return prev
}
