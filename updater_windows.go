//go:build windows

package main

import (
	"os"
	"time"
)

const (
	winSynchronize = 0x00100000
)

var (
	procOpenProcess         = kernel32GUI.NewProc("OpenProcess")
	procWaitForSingleObject = kernel32GUI.NewProc("WaitForSingleObject")
	procCloseHandle         = kernel32GUI.NewProc("CloseHandle")
)

// waitForProcessExit ожидает завершения предыдущего экземпляра Ozon Cell перед захватом mutex и порта.
func waitForProcessExit(pid int, timeout time.Duration) {
	if pid <= 0 || pid == os.Getpid() {
		return
	}
	h, _, _ := procOpenProcess.Call(winSynchronize, 0, uintptr(pid))
	if h == 0 {
		// Процесс уже завершился или недоступен
		return
	}
	defer procCloseHandle.Call(h)

	ms := uint32(timeout.Milliseconds())
	if timeout <= 0 {
		ms = 10000
	}
	_, _, _ = procWaitForSingleObject.Call(h, uintptr(ms))
}
