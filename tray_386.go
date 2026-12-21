//go:build windows && 386

package main

var (
	procSetWindowLongW = user32.NewProc("SetWindowLongW")
)

func setWndProc(hwnd, newProc uintptr) uintptr {
	const gwlWndProc = ^uintptr(3) // -4
	prev, _, _ := procSetWindowLongW.Call(hwnd, gwlWndProc, newProc)
	return prev
}
