package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var (
	gdi32                    = syscall.NewLazyDLL("gdi32.dll")
	shell32                  = syscall.NewLazyDLL("shell32.dll")
	kernel32GUI              = syscall.NewLazyDLL("kernel32.dll")
	procGetModuleHandleW     = kernel32GUI.NewProc("GetModuleHandleW")
	procCreateMutexW         = kernel32GUI.NewProc("CreateMutexW")
	procRegisterClassExW     = user32.NewProc("RegisterClassExW")
	procCreateWindowExW      = user32.NewProc("CreateWindowExW")
	procDefWindowProcW       = user32.NewProc("DefWindowProcW")
	procShowWindow           = user32.NewProc("ShowWindow")
	procUpdateWindow         = user32.NewProc("UpdateWindow")
	procDestroyWindow        = user32.NewProc("DestroyWindow")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessageW     = user32.NewProc("DispatchMessageW")
	procSendMessageW         = user32.NewProc("SendMessageW")
	procSetWindowTextW       = user32.NewProc("SetWindowTextW")
	procSetTimer             = user32.NewProc("SetTimer")
	procKillTimer            = user32.NewProc("KillTimer")
	procLoadCursorW          = user32.NewProc("LoadCursorW")
	procLoadIconW            = user32.NewProc("LoadIconW")
	procFindWindowW          = user32.NewProc("FindWindowW")
	procSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	procGetSystemMetrics     = user32.NewProc("GetSystemMetrics")
	procCreateFontW          = gdi32.NewProc("CreateFontW")
	procDeleteObject         = gdi32.NewProc("DeleteObject")
	procShellExecuteW        = shell32.NewProc("ShellExecuteW")
)

const (
	wsOverlapped       = 0x00000000
	wsCaption          = 0x00C00000
	wsSysMenu          = 0x00080000
	wsMinimizeBox      = 0x00020000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	wsTabStop          = 0x00010000
	wsVScroll          = 0x00200000
	wsBorder           = 0x00800000
	wsExClientEdge     = 0x00000200
	esMultiline        = 0x0004
	esAutoVScroll      = 0x0040
	esReadOnly         = 0x0800
	bsPushButton       = 0x0000
	bsDefPushButton    = 0x0001
	ssLeft             = 0x0000
	wmDestroy          = 0x0002
	wmClose            = 0x0010
	wmCommand          = 0x0111
	wmTimer            = 0x0113
	wmSetFont          = 0x0030
	emSetSel           = 0x00B1
	emScrollCaret      = 0x00B7
	swShow             = 5
	swRestore          = 9
	colorBtnFace       = 15
	idcArrow           = 32512
	idiApplication     = 32512
	smCxScreen         = 0
	smCyScreen         = 1
	errorAlreadyExists = 183

	idBtnOpenWeb   = 1001
	idBtnTestPrint = 1002
	idBtnSyncOzon  = 1003
	idBtnExit      = 1004
	idTimerRefresh = 2001
)

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type guiPoint struct {
	X int32
	Y int32
}

type guiMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      guiPoint
}

// guiLogBuffer хранит последние строки лога для отображения в окне приложения
type guiLogBuffer struct {
	mu      sync.Mutex
	lines   []string
	version uint64
}

func (b *guiLogBuffer) Write(p []byte) (int, error) {
	text := strings.ReplaceAll(string(p), "\r\n", "\n")
	parts := strings.Split(text, "\n")

	b.mu.Lock()
	for _, line := range parts {
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			continue
		}
		b.lines = append(b.lines, line)
	}
	if len(b.lines) > 120 {
		b.lines = b.lines[len(b.lines)-120:]
	}
	b.version++
	b.mu.Unlock()

	return len(p), nil
}

func (b *guiLogBuffer) Snapshot() (string, uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Join(b.lines, "\r\n"), b.version
}

// AgentGUI управляет нативным окном Windows приложения
type AgentGUI struct {
	cfg     *Config
	db      *DBManager
	ozon    *OzonClient
	printer *PrinterManager
	hook    *KeyboardHookManager
	server  *ServerManager
	logBuf  *guiLogBuffer

	hwnd           uintptr
	lblTitle       uintptr
	lblStatus      uintptr
	lblPrinter     uintptr
	lblOzon        uintptr
	lblCells       uintptr
	editLog        uintptr
	fontTitle      uintptr
	fontNormal     uintptr
	fontMono       uintptr
	lastLogVersion uint64
}

var activeGUI *AgentGUI

const guiWindowClassName = "OzonCellKGTAgentWindowClass"

// AcquireSingleInstance проверяет, не запущена ли уже копия программы.
// Если запущена — выводит существующее окно на передний план и возвращает (0, false).
func AcquireSingleInstance() (uintptr, bool) {
	mutexName, _ := syscall.UTF16PtrFromString("Local\\OzonCellKGTAgentSingleInstance")
	h, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(mutexName)))
	if err == syscall.Errno(errorAlreadyExists) {
		titlePtr, _ := syscall.UTF16PtrFromString(desktopWindowTitle)
		existing, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
		if existing == 0 {
			cls, _ := syscall.UTF16PtrFromString(guiWindowClassName)
			existing, _, _ = procFindWindowW.Call(uintptr(unsafe.Pointer(cls)), 0)
		}
		if existing != 0 {
			procShowWindow.Call(existing, swShow)
			procShowWindow.Call(existing, swRestore)
			procSetForegroundWindow.Call(existing)
		}
		return 0, false
	}
	return h, true
}

// SetupGUILogging подключает перехват логов для окна программы
func SetupGUILogging() *guiLogBuffer {
	buf := &guiLogBuffer{}
	log.SetOutput(io.MultiWriter(os.Stdout, buf))
	return buf
}

// OpenBrowserURL открывает URL в браузере по умолчанию
func OpenBrowserURL(url string) {
	verb, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(url)
	procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, swShow)
}

func createWinFont(height int32, weight int32, faceName string) uintptr {
	face, _ := syscall.UTF16PtrFromString(faceName)
	h, _, _ := procCreateFontW.Call(
		uintptr(height),
		0, 0, 0,
		uintptr(weight),
		0, 0, 0,
		1, // DEFAULT_CHARSET
		0, 0,
		5, // CLEARTYPE_QUALITY
		0,
		uintptr(unsafe.Pointer(face)),
	)
	return h
}

func setControlText(hwnd uintptr, text string) {
	if hwnd == 0 {
		return
	}
	ptr, _ := syscall.UTF16PtrFromString(text)
	procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(ptr)))
}

func setControlFont(hwnd uintptr, font uintptr) {
	if hwnd != 0 && font != 0 {
		procSendMessageW.Call(hwnd, wmSetFont, font, 1)
	}
}

func createChildControl(hInst, parent uintptr, className, text string, style, exStyle uint32, x, y, w, h int32, id uintptr) uintptr {
	cls, _ := syscall.UTF16PtrFromString(className)
	txt, _ := syscall.UTF16PtrFromString(text)
	hwnd, _, _ := procCreateWindowExW.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(txt)),
		uintptr(style),
		uintptr(x),
		uintptr(y),
		uintptr(w),
		uintptr(h),
		parent,
		id,
		hInst,
		0,
	)
	return hwnd
}

func (g *AgentGUI) refreshUI() {
	if g == nil || g.hwnd == 0 {
		return
	}

	// 1. Статус агента и КГТ
	stateStr := "IDLE (Ожидание сканера)"
	if g.hook != nil && g.hook.GetState() == StateWaitingKGT {
		rng := g.hook.GetActiveRange()
		if rng != nil {
			stateStr = fmt.Sprintf("⚡ РЕЖИМ КГТ: %s (%s%d..%d)", rng.Name, rng.Prefix, rng.Start, rng.End)
		} else {
			stateStr = "⚡ РЕЖИМ КГТ: Активен"
		}
	}
	setControlText(g.lblStatus, fmt.Sprintf("Статус: ● Запущено (http://localhost:%d)  |  %s", g.cfg.ServerPort, stateStr))

	// 2. Принтер и размер этикеток
	if g.printer != nil {
		lc := g.printer.GetLabelConfig()
		setControlText(g.lblPrinter, fmt.Sprintf("Принтер: %s (%s)  |  Этикетка: %d×%d мм",
			g.printer.GetPrinterName(), g.printer.GetMode(), lc.WidthMM, lc.HeightMM))
	}

	// 3. Авторизация и синхронизация Ozon
	if g.ozon != nil {
		st := g.ozon.GetSyncStatus()
		switch st.State {
		case "connected":
			setControlText(g.lblOzon, fmt.Sprintf("Ozon Turbo-PVZ: ✅ Подключено (синхр. %s)", st.LastSyncAt))
		case "token_only":
			setControlText(g.lblOzon, fmt.Sprintf("Ozon Turbo-PVZ: ⚠️ Сессия работает (синхр. %s), браузер не активен", st.LastSyncAt))
		case "extension_only":
			setControlText(g.lblOzon, "Ozon Turbo-PVZ: ⏳ Браузер онлайн, ожидание синхронизации")
		case "error":
			setControlText(g.lblOzon, "Ozon Turbo-PVZ: ❌ Ошибка сессии — откройте turbo-pvz.ozon.ru")
		case "syncing":
			setControlText(g.lblOzon, "Ozon Turbo-PVZ: 🔄 Синхронизация...")
		case "token_unchecked":
			setControlText(g.lblOzon, fmt.Sprintf("Ozon Turbo-PVZ: ⏳ Старый токен (%s), браузер не открыт", st.AuthUpdatedAt))
		default:
			setControlText(g.lblOzon, "Ozon Turbo-PVZ: ⏳ Не подключено (откройте turbo-pvz.ozon.ru)")
		}
	}

	// 4. Ячейки КГТ
	if g.db != nil {
		if cells, err := g.db.GetAllCells(); err == nil {
			freeCount, occCount := 0, 0
			for _, c := range cells {
				if c.Status == "free" {
					freeCount++
				} else {
					occCount++
				}
			}
			setControlText(g.lblCells, fmt.Sprintf("Ячейки КГТ: всего %d  |  свободно: %d  |  занято: %d", len(cells), freeCount, occCount))
		}
	}

	// 5. Обновление журнала логов
	if g.logBuf != nil {
		text, ver := g.logBuf.Snapshot()
		if ver != g.lastLogVersion {
			g.lastLogVersion = ver
			setControlText(g.editLog, text)
			// Прокрутка в самый низ
			textLen := uintptr(len(text))
			procSendMessageW.Call(g.editLog, emSetSel, textLen, textLen)
			procSendMessageW.Call(g.editLog, emScrollCaret, 0, 0)
		}
	}
}

func guiWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmTimer:
		if wParam == idTimerRefresh && activeGUI != nil {
			activeGUI.refreshUI()
		}
		return 0

	case wmCommand:
		cmdID := uint16(wParam & 0xFFFF)
		if activeGUI != nil {
			switch cmdID {
			case idBtnOpenWeb:
				OpenBrowserURL(fmt.Sprintf("http://localhost:%d", activeGUI.cfg.ServerPort))
			case idBtnTestPrint:
				go func() {
					if err := activeGUI.printer.PrintCellLabel("КГТ-ТЕСТ", "OZON-TEST-123456"); err != nil {
						log.Printf("[GUI:ERROR] Ошибка тестовой печати: %v", err)
					}
				}()
			case idBtnSyncOzon:
				go func() {
					log.Printf("[GUI] Запуск ручной синхронизации с Ozon...")
					if err := activeGUI.ozon.SyncWarehouseRemains(); err != nil {
						log.Printf("[GUI:WARN] Ошибка синхронизации с Ozon: %v", err)
					} else {
						log.Printf("[GUI] ✅ Синхронизация с Ozon выполнена успешно!")
					}
				}()
			case idBtnExit:
				procDestroyWindow.Call(hwnd)
			}
		}
		return 0

	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		procKillTimer.Call(hwnd, idTimerRefresh)
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

// RunGUI запускает главное окно приложения (блокируется до закрытия окна пользователем)
func RunGUI(cfg *Config, db *DBManager, ozon *OzonClient, printer *PrinterManager, hook *KeyboardHookManager, server *ServerManager, logBuf *guiLogBuffer) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	g := &AgentGUI{
		cfg:     cfg,
		db:      db,
		ozon:    ozon,
		printer: printer,
		hook:    hook,
		server:  server,
		logBuf:  logBuf,
	}
	activeGUI = g

	hInst, _, _ := procGetModuleHandleW.Call(0)
	clsName, _ := syscall.UTF16PtrFromString(guiWindowClassName)
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	icon, _, _ := procLoadIconW.Call(0, idiApplication)

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(guiWndProc),
		HInstance:     hInst,
		HIcon:         icon,
		HCursor:       cursor,
		HbrBackground: uintptr(colorBtnFace + 1),
		LpszClassName: clsName,
		HIconSm:       icon,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	const winW, winH int32 = 640, 470
	scrW, _, _ := procGetSystemMetrics.Call(smCxScreen)
	scrH, _, _ := procGetSystemMetrics.Call(smCyScreen)
	posX := (int32(scrW) - winW) / 2
	posY := (int32(scrH) - winH) / 2
	if posX < 0 {
		posX = 50
	}
	if posY < 0 {
		posY = 50
	}

	winTitle := "Ozon Cell — Автоматизация приемки ПВЗ"
	headingTitle := "📦 Ozon Cell — Приемка и печать этикеток"
	if !IsDevVersion(AppVersion) {
		winTitle = "Ozon Cell " + AppVersion + " — Автоматизация приемки ПВЗ"
		headingTitle = "📦 Ozon Cell " + AppVersion + " — Приемка и печать этикеток"
	}
	title, _ := syscall.UTF16PtrFromString(winTitle)
	style := uint32(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox | wsVisible)

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(title)),
		uintptr(style),
		uintptr(posX),
		uintptr(posY),
		uintptr(winW),
		uintptr(winH),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		log.Printf("[GUI:ERROR] Не удалось создать окно приложения")
		return
	}
	g.hwnd = hwnd

	g.fontTitle = createWinFont(-18, 700, "Segoe UI")
	g.fontNormal = createWinFont(-14, 400, "Segoe UI")
	g.fontMono = createWinFont(-12, 400, "Consolas")
	defer func() {
		if g.fontTitle != 0 {
			procDeleteObject.Call(g.fontTitle)
		}
		if g.fontNormal != 0 {
			procDeleteObject.Call(g.fontNormal)
		}
		if g.fontMono != 0 {
			procDeleteObject.Call(g.fontMono)
		}
	}()

	// Заголовок
	g.lblTitle = createChildControl(hInst, hwnd, "STATIC", headingTitle, wsChild|wsVisible|ssLeft, 0, 16, 12, 595, 28, 0)
	setControlFont(g.lblTitle, g.fontTitle)

	// Статусные строки
	g.lblStatus = createChildControl(hInst, hwnd, "STATIC", "Статус: запуск...", wsChild|wsVisible|ssLeft, 0, 16, 48, 595, 22, 0)
	g.lblPrinter = createChildControl(hInst, hwnd, "STATIC", "Принтер: проверка...", wsChild|wsVisible|ssLeft, 0, 16, 74, 595, 22, 0)
	g.lblOzon = createChildControl(hInst, hwnd, "STATIC", "Ozon Turbo-PVZ: проверка...", wsChild|wsVisible|ssLeft, 0, 16, 100, 595, 22, 0)
	g.lblCells = createChildControl(hInst, hwnd, "STATIC", "Ячейки КГТ: загрузка...", wsChild|wsVisible|ssLeft, 0, 16, 126, 595, 22, 0)
	setControlFont(g.lblStatus, g.fontNormal)
	setControlFont(g.lblPrinter, g.fontNormal)
	setControlFont(g.lblOzon, g.fontNormal)
	setControlFont(g.lblCells, g.fontNormal)

	// Кнопки управления
	btnWeb := createChildControl(hInst, hwnd, "BUTTON", "🌐 Открыть панель и настройки", wsChild|wsVisible|wsTabStop|bsDefPushButton, 0, 16, 158, 210, 34, idBtnOpenWeb)
	btnPrint := createChildControl(hInst, hwnd, "BUTTON", "🖨️ Тестовая печать", wsChild|wsVisible|wsTabStop|bsPushButton, 0, 234, 158, 130, 34, idBtnTestPrint)
	btnSync := createChildControl(hInst, hwnd, "BUTTON", "🔄 Синхр. Ozon", wsChild|wsVisible|wsTabStop|bsPushButton, 0, 372, 158, 115, 34, idBtnSyncOzon)
	btnExit := createChildControl(hInst, hwnd, "BUTTON", "⛔ Выход", wsChild|wsVisible|wsTabStop|bsPushButton, 0, 495, 158, 115, 34, idBtnExit)
	setControlFont(btnWeb, g.fontNormal)
	setControlFont(btnPrint, g.fontNormal)
	setControlFont(btnSync, g.fontNormal)
	setControlFont(btnExit, g.fontNormal)

	// Подпись лога и поле журнала событий
	lblLog := createChildControl(hInst, hwnd, "STATIC", "Журнал работы (для остановки просто закройте это окно):", wsChild|wsVisible|ssLeft, 0, 16, 202, 595, 20, 0)
	setControlFont(lblLog, g.fontNormal)

	g.editLog = createChildControl(hInst, hwnd, "EDIT", "", wsChild|wsVisible|wsVScroll|wsBorder|esMultiline|esAutoVScroll|esReadOnly, wsExClientEdge, 16, 224, 594, 195, 0)
	setControlFont(g.editLog, g.fontMono)

	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	g.refreshUI()
	procSetTimer.Call(hwnd, idTimerRefresh, 1000, 0)

	var m guiMsg
	for {
		r1, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r1) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
