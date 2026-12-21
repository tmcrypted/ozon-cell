//go:build windows

package main

import (
	"log"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

const (
	wmNull           = 0x0000
	wmLButtonUp      = 0x0202
	wmLButtonDblClk  = 0x0203
	wmRButtonUp      = 0x0205
	wmContextMenu    = 0x007B
	wmUserTray          = 0x0400 + 42
	wmAppExitProgram    = 0x8000 + 43
	ninBalloonUserClick = 0x0405

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004
	nifInfo    = 0x00000010
	niifInfo   = 0x00000001

	mfString     = 0x00000000
	mfSeparator  = 0x00000800
	tpmRightBtn  = 0x0002
	tpmReturnCmd = 0x0100
	swHide       = 0

	idTrayOpen   = 3001
	idTrayExit   = 3002
	idTrayUpdate = 3003
)

var (
	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	procCallWindowProcW  = user32.NewProc("CallWindowProcW")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procAppendMenuW      = user32.NewProc("AppendMenuW")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procPostMessageW     = user32.NewProc("PostMessageW")
	procSetMenuDefault   = user32.NewProc("SetMenuDefaultItem")
)

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
}

type appTray struct {
	mu                 sync.Mutex
	mainHwnd           uintptr
	trayHwnd           uintptr
	prevWndProc        uintptr
	hIcon              uintptr
	exiting            int32
	ballooned          int32
	active             int32
	updateVersion      string
	lastNotifiedUpdate string
}

var (
	globalTray     *appTray
	trayHookOnce   sync.Once
	trayWndCb      uintptr
	mainSubclassCb uintptr
)

func copyUTF16(dst []uint16, s string) {
	if len(dst) == 0 {
		return
	}
	u, err := syscall.UTF16FromString(s)
	if err != nil {
		return
	}
	copy(dst, u)
	dst[len(dst)-1] = 0
}

func (t *appTray) addIcon() {
	if t == nil || t.trayHwnd == 0 {
		return
	}
	nid := notifyIconDataW{
		CbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:             t.trayHwnd,
		UID:              1,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmUserTray,
		HIcon:            t.hIcon,
	}
	copyUTF16(nid.SzTip[:], "Ozon Cell — работает в фоне")
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
}

func (t *appTray) removeIcon() {
	if t == nil || t.trayHwnd == 0 {
		return
	}
	nid := notifyIconDataW{
		CbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:   t.trayHwnd,
		UID:    1,
	}
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func (t *appTray) showBalloonOnce() {
	if t == nil || t.trayHwnd == 0 {
		return
	}
	if !atomic.CompareAndSwapInt32(&t.ballooned, 0, 1) {
		return
	}
	nid := notifyIconDataW{
		CbSize:      uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:        t.trayHwnd,
		UID:         1,
		UFlags:      nifInfo,
		DwInfoFlags: niifInfo,
	}
	copyUTF16(nid.SzInfoTitle[:], "Ozon Cell свёрнута в трей")
	copyUTF16(nid.SzInfo[:], "Программа продолжает работать. Чтобы выйти полностью, нажмите «Закрыть программу».")
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (t *appTray) showMainWindow() {
	if t == nil || t.mainHwnd == 0 {
		return
	}
	procShowWindow.Call(t.mainHwnd, swShow)
	procShowWindow.Call(t.mainHwnd, swRestore)
	procSetForegroundWindow.Call(t.mainHwnd)
}

func (t *appTray) hideMainWindow() {
	if t == nil || t.mainHwnd == 0 {
		return
	}
	procShowWindow.Call(t.mainHwnd, swHide)
	t.showBalloonOnce()
}

func (t *appTray) requestExit() {
	if t == nil {
		return
	}
	atomic.StoreInt32(&t.exiting, 1)
	t.removeIcon()
	if t.mainHwnd != 0 {
		procPostMessageW.Call(t.mainHwnd, wmClose, 0, 0)
	}
}

func (t *appTray) showContextMenu() {
	if t == nil || t.trayHwnd == 0 {
		return
	}
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	t.mu.Lock()
	updateVer := t.updateVersion
	t.mu.Unlock()

	if updateVer != "" {
		updateText, _ := syscall.UTF16PtrFromString("✨ Доступно обновление " + updateVer)
		procAppendMenuW.Call(menu, mfString, idTrayUpdate, uintptr(unsafe.Pointer(updateText)))
		procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	}

	openText, _ := syscall.UTF16PtrFromString("Открыть Ozon Cell")
	exitText, _ := syscall.UTF16PtrFromString("Закрыть программу")
	procAppendMenuW.Call(menu, mfString, idTrayOpen, uintptr(unsafe.Pointer(openText)))
	procSetMenuDefault.Call(menu, idTrayOpen, 0)
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	procAppendMenuW.Call(menu, mfString, idTrayExit, uintptr(unsafe.Pointer(exitText)))

	var pt guiPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(t.trayHwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmRightBtn|tpmReturnCmd, uintptr(pt.X), uintptr(pt.Y), 0, t.trayHwnd, 0)
	procPostMessageW.Call(t.trayHwnd, wmNull, 0, 0)

	switch cmd {
	case idTrayUpdate, idTrayOpen:
		t.showMainWindow()
	case idTrayExit:
		t.requestExit()
	}
}

func trayWindowProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	t := globalTray
	if t != nil {
		switch msg {
		case wmUserTray:
			event := uint32(lParam & 0xFFFF)
			switch event {
			case wmLButtonUp, wmLButtonDblClk, ninBalloonUserClick:
				t.showMainWindow()
			case wmRButtonUp, wmContextMenu:
				t.showContextMenu()
			}
			return 0
		case wmAppExitProgram:
			t.requestExit()
			return 0
		}
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func mainWindowSubclassProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	t := globalTray
	if t != nil {
		switch msg {
		case wmClose:
			if atomic.LoadInt32(&t.exiting) == 0 && atomic.LoadInt32(&t.active) == 1 {
				t.hideMainWindow()
				return 0
			}
		case wmAppExitProgram:
			t.requestExit()
			return 0
		}
		if t.prevWndProc != 0 {
			ret, _, _ := procCallWindowProcW.Call(t.prevWndProc, hwnd, uintptr(msg), wParam, lParam)
			return ret
		}
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

// attachSystemTray добавляет иконку в системный трей Windows и переводит нажатие ✕ в сворачивание в трей.
// Полный выход выполняется через RequestAppExit() (кнопка «Закрыть программу» или пункт меню трея).
// Вызывать из UI-потока сразу после создания главного окна.
func attachSystemTray(mainHwnd uintptr) *appTray {
	if mainHwnd == 0 {
		return nil
	}

	trayHookOnce.Do(func() {
		trayWndCb = syscall.NewCallback(trayWindowProc)
		mainSubclassCb = syscall.NewCallback(mainWindowSubclassProc)
	})

	hInst, _, _ := procGetModuleHandleW.Call(0)
	clsName, _ := syscall.UTF16PtrFromString("OzonCellTrayMessageWindow")
	icon, _, _ := procLoadIconW.Call(0, idiApplication)

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   trayWndCb,
		HInstance:     hInst,
		HIcon:         icon,
		LpszClassName: clsName,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	trayHwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(clsName)),
		0, 0, 0, 0, 0,
		0, 0, hInst, 0,
	)

	t := &appTray{
		mainHwnd: mainHwnd,
		trayHwnd: trayHwnd,
		hIcon:    icon,
	}
	atomic.StoreInt32(&t.active, 1)
	globalTray = t

	t.prevWndProc = setWndProc(mainHwnd, mainSubclassCb)
	t.addIcon()
	log.Printf("[Tray] Иконка в системном трее активирована (крестик сворачивает в трей)")
	return t
}

func (t *appTray) cleanup() {
	if t == nil {
		return
	}
	atomic.StoreInt32(&t.active, 0)
	t.removeIcon()
	if t.trayHwnd != 0 {
		procDestroyWindow.Call(t.trayHwnd)
		t.trayHwnd = 0
	}
	if globalTray == t {
		globalTray = nil
	}
}

// ShowTrayUpdateNotification запоминает доступную версию для меню трея и один раз показывает
// системное уведомление Windows (клик открывает главное окно приложения).
func ShowTrayUpdateNotification(version string) {
	t := globalTray
	if t == nil || t.trayHwnd == 0 || version == "" {
		return
	}
	t.mu.Lock()
	t.updateVersion = version
	shouldNotify := t.lastNotifiedUpdate != version
	if shouldNotify {
		t.lastNotifiedUpdate = version
	}
	t.mu.Unlock()

	if !shouldNotify {
		return
	}

	nid := notifyIconDataW{
		CbSize:      uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:        t.trayHwnd,
		UID:         1,
		UFlags:      nifInfo,
		DwInfoFlags: niifInfo,
	}
	copyUTF16(nid.SzInfoTitle[:], "Доступно обновление Ozon Cell "+version)
	copyUTF16(nid.SzInfo[:], "Нажмите сюда, чтобы посмотреть изменения и обновиться в 1 клик.")
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

// RequestAppExit безопасно инициирует полное завершение программы из любой горутины.
func RequestAppExit() {
	t := globalTray
	if t != nil && t.mainHwnd != 0 {
		atomic.StoreInt32(&t.exiting, 1)
		procPostMessageW.Call(t.mainHwnd, wmAppExitProgram, 0, 0)
		return
	}
	if activeGUI != nil && activeGUI.hwnd != 0 {
		procPostMessageW.Call(activeGUI.hwnd, wmClose, 0, 0)
	}
}
