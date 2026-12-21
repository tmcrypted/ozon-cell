package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDesktopUIAndLogsEndpoint(t *testing.T) {
	lb := &guiLogBuffer{}
	_, _ = lb.Write([]byte("line 1\nline 2\n"))

	sm := &ServerManager{
		cfg: &Config{
			ServerPort:  8080,
			PrinterName: "MockPrinter",
			PrinterMode: "mock",
		},
	}
	sm.SetDesktopRuntime(`C:\Test\OzonCell`, `C:\Test\OzonCell\extension`, "1.2.2", 7, lb)

	// 1. GET / должен отдавать новый десктоп-интерфейс со всеми вкладками
	reqUI := httptest.NewRequest(http.MethodGet, "/", nil)
	recUI := httptest.NewRecorder()
	sm.handleDashboard(recUI, reqUI)
	if recUI.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", recUI.Code)
	}
	body := recUI.Body.String()
	for _, needle := range []string{"tab-overview", "tab-editor", "tab-labels", "tab-extension", "tab-settings", "tab-logs", "stickerCanvas", "topbarVersionPill", "topUpdatePill", "updateBanner", "updateModal", "btnModalCheckUpdates", "cfgAutoCheckUpdates", "autoPromptedVersion", "bannerSnoozeUntil", "updatePulse"} {
		if !strings.Contains(body, needle) {
			t.Fatalf("GET / missing expected desktop UI section: %s", needle)
		}
	}
	if strings.Contains(body, `id="topUpdatePill" class="pill update" style="display:none;"`) {
		t.Fatal("topUpdatePill must stay visible in header to show update status")
	}

	// 2. GET /api/v1/logs должен возвращать строки из буфера
	reqLogs := httptest.NewRequest(http.MethodGet, "/api/v1/logs", nil)
	recLogs := httptest.NewRecorder()
	sm.handleLogs(recLogs, reqLogs)
	if recLogs.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/logs status = %d, want 200", recLogs.Code)
	}
	var logsResp struct {
		Status string `json:"status"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal(recLogs.Body.Bytes(), &logsResp); err != nil {
		t.Fatalf("invalid json from /api/v1/logs: %v", err)
	}
	if logsResp.Status != "ok" || !strings.Contains(logsResp.Text, "line 1") || !strings.Contains(logsResp.Text, "line 2") {
		t.Fatalf("unexpected logs response: %+v", logsResp)
	}
}
