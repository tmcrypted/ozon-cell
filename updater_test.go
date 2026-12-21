package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCompareSemver(t *testing.T) {
	tests := []struct {
		a, b   string
		want   int
		wantOK bool
	}{
		{"v1.5.1", "v1.6.0", -1, true},
		{"v1.9.0", "v1.10.0", -1, true},
		{"v1.5.1", "1.5.1", 0, true},
		{"v2", "v1.9.9", 1, true},
		{"v1.6.0-beta.1", "v1.6.0", -1, true},
		{"v1.6.0", "v1.6.0-beta.1", 1, true},
		{"v1.6.0-beta.2", "v1.6.0-beta.10", -1, true},
		{"v1.6.0+build.12", "v1.6.0", 0, true},
		{"dev", "v1.5.1", 0, false},
		{"v1.5.1", "invalid", 0, false},
	}

	for _, tc := range tests {
		got, ok := CompareSemver(tc.a, tc.b)
		if ok != tc.wantOK || got != tc.want {
			t.Errorf("CompareSemver(%q, %q) = (%d, %v), want (%d, %v)", tc.a, tc.b, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestUpdateCheck_GitHubAPIAndETag(t *testing.T) {
	var apiHits int32
	var gotIfNoneMatch atomic.Value

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			atomic.AddInt32(&apiHits, 1)
			inm := r.Header.Get("If-None-Match")
			gotIfNoneMatch.Store(inm)
			if inm == `"etag-v160"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"etag-v160"`)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"tag_name":     "v1.6.0",
				"body":         "## Что нового\n- Автообновление",
				"html_url":     srv.URL + "/releases/tag/v1.6.0",
				"published_at": "2026-12-21T10:00:00Z",
				"assets": []map[string]interface{}{
					{
						"name":                 "OzonCell-Windows-x64.exe",
						"size":                 2048,
						"browser_download_url": srv.URL + "/download/OzonCell-Windows-x64.exe",
						"digest":               "sha256:" + strings.Repeat("a", 64),
					},
					{
						"name":                 "OzonCell-Windows-x86.exe",
						"size":                 1024,
						"browser_download_url": srv.URL + "/download/OzonCell-Windows-x86.exe",
					},
					{
						"name":                 "SHA256SUMS.txt",
						"size":                 180,
						"browser_download_url": srv.URL + "/download/SHA256SUMS.txt",
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	um := NewUpdateManager(&Config{}, "", nil)
	um.allowInsecureTestURLs = true
	um.apiURL = srv.URL + "/releases/latest"
	um.manifestURL = srv.URL + "/update.json"
	um.currentVersion = "v1.5.1"
	um.goarch = "amd64"
	um.exePath = filepath.Join(t.TempDir(), "OzonCell.exe")
	_ = os.WriteFile(um.exePath, []byte("MZold"), 0755)

	var notified []string
	um.SetOnUpdateAvailable(func(v string) {
		notified = append(notified, v)
	})

	st := um.CheckNow(false)
	if !st.UpdateAvailable || st.State != UpdateStateAvailable {
		t.Fatalf("expected available update, got: %+v", st)
	}
	if st.LatestVersion != "v1.6.0" || st.AssetName != "OzonCell-Windows-x64.exe" || st.AssetSize != 2048 {
		t.Fatalf("unexpected update status: %+v", st)
	}
	if st.Source != "github_api" {
		t.Fatalf("expected source=github_api, got %q", st.Source)
	}
	if len(notified) != 1 || notified[0] != "v1.6.0" {
		t.Fatalf("expected notification for v1.6.0, got %v", notified)
	}

	// Второй вызов должен отправить ETag и корректно обработать 304 Not Modified
	st2 := um.CheckNow(false)
	if got, _ := gotIfNoneMatch.Load().(string); got != `"etag-v160"` {
		t.Fatalf("expected If-None-Match header to be sent, got %q", got)
	}
	if !st2.UpdateAvailable || st2.LatestVersion != "v1.6.0" {
		t.Fatalf("expected cached release after 304, got %+v", st2)
	}

	// Проверка выбора x86 для goarch=386
	um386 := NewUpdateManager(&Config{}, "", nil)
	um386.allowInsecureTestURLs = true
	um386.apiURL = srv.URL + "/releases/latest"
	um386.manifestURL = srv.URL + "/update.json"
	um386.currentVersion = "v1.5.1"
	um386.goarch = "386"
	um386.exePath = filepath.Join(t.TempDir(), "OzonCell.exe")
	_ = os.WriteFile(um386.exePath, []byte("MZold"), 0755)
	st386 := um386.CheckNow(true)
	if st386.AssetName != "OzonCell-Windows-x86.exe" || st386.AssetSize != 1024 {
		t.Fatalf("expected x86 asset selection, got %+v", st386)
	}
}

func TestUpdateCheck_FallbackManifestOnRateLimit(t *testing.T) {
	validSHA := strings.Repeat("b", 64)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/latest":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"API rate limit exceeded"}`))
		case "/update.json":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"version":       "v1.7.0",
				"published_at":  "2026-12-21T12:00:00Z",
				"release_url":   "https://github.com/tmcrypted/ozon-cell/releases/tag/v1.7.0",
				"release_notes": "- Быстрый fallback",
				"assets": map[string]interface{}{
					"amd64": map[string]interface{}{
						"name":   "OzonCell-Windows-x64.exe",
						"url":    srv.URL + "/OzonCell-Windows-x64.exe",
						"size":   4096,
						"sha256": validSHA,
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	um := NewUpdateManager(&Config{}, "", nil)
	um.allowInsecureTestURLs = true
	um.apiURL = srv.URL + "/api/latest"
	um.manifestURL = srv.URL + "/update.json"
	um.currentVersion = "v1.5.1"
	um.goarch = "amd64"

	st := um.CheckNow(true)
	if !st.UpdateAvailable || st.LatestVersion != "v1.7.0" || st.Source != "manifest" {
		t.Fatalf("expected manifest fallback update v1.7.0, got %+v", st)
	}
}

func TestUpdateCheck_DevBuildAndSkippedVersion(t *testing.T) {
	var hits int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"tag_name": "v1.6.0",
			"assets": []map[string]interface{}{
				{
					"name":                 "OzonCell-Windows-x64.exe",
					"size":                 100,
					"browser_download_url": srv.URL + "/x64.exe",
				},
			},
		})
	}))
	defer srv.Close()

	// 1. dev-сборка: автопроверка не дёргает сеть
	umDev := NewUpdateManager(&Config{}, "", nil)
	umDev.allowInsecureTestURLs = true
	umDev.apiURL = srv.URL
	umDev.currentVersion = "dev"
	umDev.goarch = "amd64"
	umDev.CheckNow(false)
	if atomic.LoadInt32(&hits) != 0 {
		t.Fatalf("dev build auto-check should not call network, hits=%d", hits)
	}
	stDev := umDev.CheckNow(true)
	if stDev.UpdateAvailable || !stDev.IsDevBuild || stDev.LatestVersion != "v1.6.0" {
		t.Fatalf("unexpected dev manual check status: %+v", stDev)
	}

	// 2. Пропущенная версия не вызывает уведомление
	umSkip := NewUpdateManager(&Config{SkippedVersion: "v1.6.0"}, "", nil)
	umSkip.allowInsecureTestURLs = true
	umSkip.apiURL = srv.URL
	umSkip.currentVersion = "v1.5.1"
	umSkip.goarch = "amd64"
	notified := false
	umSkip.SetOnUpdateAvailable(func(string) { notified = true })
	stSkip := umSkip.CheckNow(false)
	if !stSkip.UpdateAvailable || !stSkip.IsSkipped || notified {
		t.Fatalf("expected skipped update without notification, got status=%+v notified=%v", stSkip, notified)
	}
}

func TestVerifyExecutableSwapRollbackAndCleanup(t *testing.T) {
	dir := t.TempDir()
	exePath := filepath.Join(dir, "OzonCell.exe")
	newPath := exePath + ".new"

	oldData := []byte("MZ_OLD_BINARY_DATA")
	newData := append([]byte("MZ"), bytes.Repeat([]byte{0x42}, 256)...)
	sum := sha256.Sum256(newData)
	goodSHA := hex.EncodeToString(sum[:])

	if err := os.WriteFile(exePath, oldData, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newPath, newData, 0755); err != nil {
		t.Fatal(err)
	}

	// Успешная валидация
	if err := verifyDownloadedExecutable(newPath, int64(len(newData)), int64(len(newData)), 64, 1024*1024, true, goodSHA, goodSHA); err != nil {
		t.Fatalf("expected valid executable, got error: %v", err)
	}
	// Ошибка SHA-256
	if err := verifyDownloadedExecutable(newPath, int64(len(newData)), int64(len(newData)), 64, 1024*1024, true, strings.Repeat("0", 64), goodSHA); err == nil {
		t.Fatal("expected SHA-256 mismatch error")
	}
	// Ошибка слишком маленького файла
	if err := verifyDownloadedExecutable(newPath, 10, 10, 64, 1024*1024, true, "", ""); err == nil {
		t.Fatal("expected minSize error")
	}
	// Ошибка отсутствия PE сигнатуры MZ
	badPE := filepath.Join(dir, "bad.exe")
	_ = os.WriteFile(badPE, bytes.Repeat([]byte("X"), 128), 0755)
	if err := verifyDownloadedExecutable(badPE, 128, 128, 64, 1024*1024, true, "", ""); err == nil {
		t.Fatal("expected MZ signature error")
	}

	// Swap
	backupPath, err := swapExecutable(exePath, newPath)
	if err != nil {
		t.Fatalf("swapExecutable failed: %v", err)
	}
	got, _ := os.ReadFile(exePath)
	if !bytes.Equal(got, newData) {
		t.Fatal("exePath does not contain new binary after swap")
	}
	gotOld, _ := os.ReadFile(backupPath)
	if !bytes.Equal(gotOld, oldData) {
		t.Fatal("backupPath does not contain old binary after swap")
	}

	// Rollback
	if err := rollbackExecutable(exePath, backupPath); err != nil {
		t.Fatalf("rollbackExecutable failed: %v", err)
	}
	restored, _ := os.ReadFile(exePath)
	if !bytes.Equal(restored, oldData) {
		t.Fatal("exePath does not contain restored binary after rollback")
	}

	// Cleanup
	_ = os.WriteFile(exePath+".old", []byte("tmp"), 0755)
	_ = os.WriteFile(exePath+".old.12345", []byte("tmp"), 0755)
	_ = os.WriteFile(exePath+".new", []byte("tmp"), 0755)
	cleanupOldExecutableAt(exePath, 2, 10*time.Millisecond)
	for _, p := range []string{exePath + ".old", exePath + ".old.12345", exePath + ".new"} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("expected temp file %s to be removed", p)
		}
	}
	if _, err := os.Stat(exePath); err != nil {
		t.Errorf("main executable must remain after cleanup: %v", err)
	}
}

func TestInstallWorker_RejectsBadChecksumWithoutTouchingExe(t *testing.T) {
	dir := t.TempDir()
	exePath := filepath.Join(dir, "OzonCell.exe")
	orig := []byte("MZ_ORIGINAL_APP")
	_ = os.WriteFile(exePath, orig, 0755)

	payload := append([]byte("MZ"), bytes.Repeat([]byte{0x11}, 512)...)
	wrongSHA := strings.Repeat("f", 64)

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/latest":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"tag_name": "v2.0.0",
				"assets": []map[string]interface{}{
					{
						"name":                 "OzonCell-Windows-x64.exe",
						"size":                 len(payload),
						"browser_download_url": srv.URL + "/OzonCell-Windows-x64.exe",
					},
					{
						"name":                 "SHA256SUMS.txt",
						"size":                 100,
						"browser_download_url": srv.URL + "/SHA256SUMS.txt",
					},
				},
			})
		case "/SHA256SUMS.txt":
			_, _ = fmt.Fprintf(w, "%s  OzonCell-Windows-x64.exe\n", wrongSHA)
		case "/OzonCell-Windows-x64.exe":
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(payload)))
			_, _ = w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	um := NewUpdateManager(&Config{}, "", nil)
	um.allowInsecureTestURLs = true
	um.apiURL = srv.URL + "/api/latest"
	um.manifestURL = srv.URL + "/missing.json"
	um.currentVersion = "v1.5.1"
	um.goarch = "amd64"
	um.exePath = exePath
	um.minAssetSize = 64

	st := um.CheckNow(true)
	if !st.UpdateAvailable {
		t.Fatalf("expected update available, got %+v", st)
	}
	if err := um.StartInstall(); err != nil {
		t.Fatalf("StartInstall returned unexpected error: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		cur := um.GetStatus()
		if cur.State == UpdateStateError {
			if !strings.Contains(cur.Error, "SHA-256") {
				t.Fatalf("expected SHA-256 error, got: %s", cur.Error)
			}
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if um.GetStatus().State != UpdateStateError {
		t.Fatalf("expected error state after bad checksum, got: %+v", um.GetStatus())
	}

	after, _ := os.ReadFile(exePath)
	if !bytes.Equal(after, orig) {
		t.Fatal("original executable must not be modified on failed verification")
	}
	if _, err := os.Stat(exePath + ".new"); !os.IsNotExist(err) {
		t.Fatal("temporary .new file must be deleted after failed verification")
	}
}

func TestBuildRestartArgs(t *testing.T) {
	in := []string{"-config", `C:\Data\config.json`, "--wait-pid=99", "-updated-from", "v1.4.0", "-app-version", "v1.5.0", "-mock-printer"}
	got := buildRestartArgs(in, 4242, "v1.5.1")
	want := []string{"-config", `C:\Data\config.json`, "-mock-printer", "-wait-pid", "4242", "-updated-from", "v1.5.1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("buildRestartArgs = %v, want %v", got, want)
	}
}

func TestParseSHA256SumsAndTrustedURL(t *testing.T) {
	h1 := strings.Repeat("1", 64)
	h2 := strings.Repeat("2", 64)
	txt := h1 + "  OzonCell-Windows-x64.exe\n" + h2 + " *./OzonCell-Windows-x86.exe\n"

	got1, err := parseSHA256Sums(txt, "OzonCell-Windows-x64.exe")
	if err != nil || got1 != h1 {
		t.Fatalf("parseSHA256Sums x64 = (%q, %v), want %q", got1, err, h1)
	}
	got2, err := parseSHA256Sums(txt, "OzonCell-Windows-x86.exe")
	if err != nil || got2 != h2 {
		t.Fatalf("parseSHA256Sums x86 = (%q, %v), want %q", got2, err, h2)
	}

	um := NewUpdateManager(&Config{}, "", nil)
	if !um.isTrustedURL("https://objects.githubusercontent.com/abc/OzonCell-Windows-x64.exe") {
		t.Error("expected objects.githubusercontent.com HTTPS URL to be trusted")
	}
	if um.isTrustedURL("http://github.com/tmcrypted/ozon-cell/releases/latest") {
		t.Error("expected plain HTTP github.com URL to be rejected")
	}
	if um.isTrustedURL("https://evil.example/OzonCell-Windows-x64.exe") {
		t.Error("expected untrusted host to be rejected")
	}
}

func TestUpdateEndpoints_LocalOriginGuardAndConfigPreservation(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")
	autoCheck := false
	cfg := &Config{
		ServerPort:       8080,
		PrinterName:      "MockPrinter",
		PrinterMode:      "mock",
		CellRanges:       defaultCellRanges(),
		AutoCheckUpdates: &autoCheck,
		SkippedVersion:   "v1.6.0",
	}
	sm := &ServerManager{cfg: cfg, port: 8080, configPath: cfgPath}
	um := NewUpdateManager(cfg, "", sm.PersistSkippedVersion)
	sm.SetUpdater(um)

	guardedStatus := localOnlyWrapper(sm.handleUpdateStatus)
	guardedInstall := localOnlyWrapper(sm.handleUpdateInstall)

	// Посторонний Origin должен быть отклонен
	evilReq := httptest.NewRequest(http.MethodPost, "/api/v1/update/install", nil)
	evilReq.RemoteAddr = "127.0.0.1:50000"
	evilReq.Host = "127.0.0.1:8080"
	evilReq.Header.Set("Origin", "https://evil.example")
	evilRec := httptest.NewRecorder()
	guardedInstall(evilRec, evilReq)
	if evilRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for evil origin, got %d", evilRec.Code)
	}

	// Null Origin должен быть отклонен
	nullReq := httptest.NewRequest(http.MethodPost, "/api/v1/update/install", nil)
	nullReq.RemoteAddr = "127.0.0.1:50000"
	nullReq.Host = "127.0.0.1:8080"
	nullReq.Header.Set("Origin", "null")
	nullRec := httptest.NewRecorder()
	guardedInstall(nullRec, nullReq)
	if nullRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for null origin, got %d", nullRec.Code)
	}

	// DNS rebinding Host должен быть отклонен
	rebindReq := httptest.NewRequest(http.MethodGet, "/api/v1/update/status", nil)
	rebindReq.RemoteAddr = "127.0.0.1:50000"
	rebindReq.Host = "evil.example:8080"
	rebindRec := httptest.NewRecorder()
	guardedStatus(rebindRec, rebindReq)
	if rebindRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for untrusted Host header, got %d", rebindRec.Code)
	}

	// Локальный запрос разрешён и не ставит wildcard CORS
	localReq := httptest.NewRequest(http.MethodGet, "/api/v1/update/status", nil)
	localReq.RemoteAddr = "127.0.0.1:50000"
	localReq.Host = "127.0.0.1:8080"
	localReq.Header.Set("Origin", "http://127.0.0.1:8080")
	localRec := httptest.NewRecorder()
	guardedStatus(localRec, localReq)
	if localRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for local status request, got %d", localRec.Code)
	}
	if localRec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unexpected CORS header on update endpoint: %q", localRec.Header().Get("Access-Control-Allow-Origin"))
	}

	// PUT /api/v1/config без полей обновления не должен сбрасывать auto_check_updates и skipped_version
	body := `{"server_port":8080,"printer_name":"MockPrinter","printer_mode":"mock","cell_ranges":[{"name":"Зона 1","prefix":"КГТ-","start":1,"end":5,"trigger_codes":["KGT_1_5"]}]}`
	cfgReq := httptest.NewRequest(http.MethodPut, "/api/v1/config", strings.NewReader(body))
	cfgRec := httptest.NewRecorder()
	sm.handleConfig(cfgRec, cfgReq)
	if cfgRec.Code != http.StatusOK {
		t.Fatalf("PUT /api/v1/config failed: %d %s", cfgRec.Code, cfgRec.Body.String())
	}
	if sm.cfg.IsAutoCheckUpdatesEnabled() {
		t.Fatal("expected auto_check_updates=false to be preserved")
	}
	if sm.cfg.SkippedVersion != "v1.6.0" {
		t.Fatalf("expected skipped_version=v1.6.0 to be preserved, got %q", sm.cfg.SkippedVersion)
	}
}
