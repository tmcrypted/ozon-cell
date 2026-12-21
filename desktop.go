package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2"
)

const desktopWindowTitle = "Ozon Cell"

var (
	dwmapi                           = syscall.NewLazyDLL("dwmapi.dll")
	shcore                           = syscall.NewLazyDLL("shcore.dll")
	procDwmSetWindowAttribute        = dwmapi.NewProc("DwmSetWindowAttribute")
	procSetProcessDpiAwarenessCtx    = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDpiAwareness       = shcore.NewProc("SetProcessDpiAwareness")
	procSetProcessDPIAware           = user32.NewProc("SetProcessDPIAware")
	procGetDpiForSystem              = user32.NewProc("GetDpiForSystem")
)

// enableDPIAwareness включает поддержку чёткого масштабирования (Per-Monitor V2 DPI Aware)
// на ноутбуках и HiDPI-экранах Windows 10/11 (125%, 150%, 200%).
// Должна вызываться в самом начале main() до создания любых окон.
func enableDPIAwareness() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (HANDLE)-4
	if procSetProcessDpiAwarenessCtx.Find() == nil {
		if ret, _, _ := procSetProcessDpiAwarenessCtx.Call(^uintptr(3)); ret != 0 {
			return
		}
	}
	// Fallback: PROCESS_PER_MONITOR_DPI_AWARE = 2 (Windows 8.1+)
	if procSetProcessDpiAwareness.Find() == nil {
		if ret, _, _ := procSetProcessDpiAwareness.Call(2); ret == 0 {
			return
		}
	}
	// Последний fallback: системный DPI aware
	if procSetProcessDPIAware.Find() == nil {
		_, _, _ = procSetProcessDPIAware.Call()
	}
}

func getSystemScaleFactor() float64 {
	if procGetDpiForSystem.Find() == nil {
		dpi, _, _ := procGetDpiForSystem.Call()
		if dpi >= 96 && dpi <= 480 {
			return float64(dpi) / 96.0
		}
	}
	return 1.0
}

func scaledWindowSize(logicalW, logicalH int) (int, int) {
	scale := getSystemScaleFactor()
	w := int(float64(logicalW) * scale)
	h := int(float64(logicalH) * scale)

	scrW, _, _ := procGetSystemMetrics.Call(smCxScreen)
	scrH, _, _ := procGetSystemMetrics.Call(smCyScreen)
	if scrW > 0 {
		maxW := int(scrW) - 60
		if maxW > 480 && w > maxW {
			w = maxW
		}
	}
	if scrH > 0 {
		maxH := int(scrH) - 80
		if maxH > 360 && h > maxH {
			h = maxH
		}
	}
	return w, h
}

// applyDarkTitleBar включает тёмную системную рамку окна на Windows 10 (1903+) и Windows 11.
func applyDarkTitleBar(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	var enabled int32 = 1
	// Windows 10 20H1+ / Windows 11: DWMWA_USE_IMMERSIVE_DARK_MODE = 20
	ret, _, _ := procDwmSetWindowAttribute.Call(
		hwnd,
		20,
		uintptr(unsafe.Pointer(&enabled)),
		unsafe.Sizeof(enabled),
	)
	if ret != 0 {
		// Fallback для Windows 10 1809–1909 (атрибут 19)
		_, _, _ = procDwmSetWindowAttribute.Call(
			hwnd,
			19,
			uintptr(unsafe.Pointer(&enabled)),
			unsafe.Sizeof(enabled),
		)
	}
}

// waitForLocalServer ждёт готовности локального HTTP-сервера перед показом WebView2.
func waitForLocalServer(url string, timeout time.Duration) {
	client := &http.Client{Timeout: 300 * time.Millisecond}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			return
		}
		time.Sleep(80 * time.Millisecond)
	}
}

// RunDesktopApp запускает полноценное десктоп-окно Ozon Cell на базе встроенного WebView2.
// Если WebView2 Runtime недоступен на ПК, автоматически вызывается fallback (классическое Win32 окно).
func RunDesktopApp(cfg *Config, dataDir string, fallback func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	port := 8080
	if cfg != nil && cfg.ServerPort > 0 {
		port = cfg.ServerPort
	}
	baseURL := fmt.Sprintf("http://127.0.0.1:%d/", port)
	statusURL := fmt.Sprintf("http://127.0.0.1:%d/api/v1/status", port)
	waitForLocalServer(statusURL, 3*time.Second)

	wvDataDir := filepath.Join(dataDir, "webview2")
	_ = os.MkdirAll(wvDataDir, 0755)

	winW, winH := scaledWindowSize(1240, 820)
	minW, minH := scaledWindowSize(920, 600)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		DataPath:  wvDataDir,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  desktopWindowTitle,
			Width:  uint(winW),
			Height: uint(winH),
			Center: true,
		},
	})
	if w == nil {
		log.Printf("[Desktop:WARN] WebView2 Runtime недоступен — переключение на классическое окно Win32")
		if fallback != nil {
			fallback()
		}
		return
	}
	defer w.Destroy()

	hwnd := uintptr(w.Window())
	applyDarkTitleBar(hwnd)
	w.SetSize(minW, minH, webview2.HintMin)

	tray := attachSystemTray(hwnd)
	if tray != nil {
		defer tray.cleanup()
	}

	log.Printf("[Desktop] Открыто десктоп-окно WebView2 (%s)", baseURL)
	w.Navigate(baseURL)
	w.Run()
}
