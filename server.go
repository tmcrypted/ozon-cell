package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
	"kgt-agent/regular"
)

type ServerManager struct {
	port       int
	db         *DBManager
	ozon       *OzonClient
	printer    *PrinterManager
	hook       *KeyboardHookManager
	regular    *regular.Manager
	sound      *SoundManager
	voice      *VoiceManager
	cfg        *Config
	configPath string
	dataDir    string
	extPath    string
	extVersion string
	extUpdated int
	logBuf     *guiLogBuffer
	updater    *UpdateManager
	cfgMu      sync.RWMutex
	syncMu     sync.Mutex
	isSyncing  bool
}

func NewServerManager(
	cfg *Config,
	db *DBManager,
	ozon *OzonClient,
	printer *PrinterManager,
	hook *KeyboardHookManager,
	regularMgr *regular.Manager,
) *ServerManager {
	return &ServerManager{
		port:    cfg.ServerPort,
		db:      db,
		ozon:    ozon,
		printer: printer,
		hook:    hook,
		regular: regularMgr,
		cfg:     cfg,
	}
}

// SetConfigRuntime привязывает путь к config.json и аудио-менеджеры для горячего сохранения настроек
func (sm *ServerManager) SetConfigRuntime(configPath string, sound *SoundManager, voice *VoiceManager) {
	sm.cfgMu.Lock()
	defer sm.cfgMu.Unlock()
	sm.configPath = configPath
	sm.sound = sound
	sm.voice = voice
}

// SetDesktopRuntime привязывает пути папки данных, встроенного расширения и буфер живых логов для десктоп-UI
func (sm *ServerManager) SetDesktopRuntime(dataDir, extPath, extVersion string, extUpdated int, logBuf *guiLogBuffer) {
	sm.cfgMu.Lock()
	defer sm.cfgMu.Unlock()
	sm.dataDir = dataDir
	sm.extPath = extPath
	sm.extVersion = extVersion
	sm.extUpdated = extUpdated
	sm.logBuf = logBuf
}

// SetUpdater привязывает менеджер автообновлений к HTTP-серверу.
func (sm *ServerManager) SetUpdater(updater *UpdateManager) {
	sm.cfgMu.Lock()
	defer sm.cfgMu.Unlock()
	sm.updater = updater
}

// PersistSkippedVersion атомарно сохраняет пропущенную версию обновления в config.json.
func (sm *ServerManager) PersistSkippedVersion(version string) error {
	sm.cfgMu.Lock()
	defer sm.cfgMu.Unlock()
	if sm.cfg == nil {
		return nil
	}
	sm.cfg.SkippedVersion = strings.TrimSpace(version)
	if sm.configPath != "" {
		return saveConfig(sm.configPath, sm.cfg)
	}
	return nil
}

func isLoopbackIPOrName(host string) bool {
	h := strings.TrimSpace(strings.ToLower(host))
	h = strings.TrimPrefix(h, "[")
	h = strings.TrimSuffix(h, "]")
	if h == "localhost" || h == "127.0.0.1" || h == "::1" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

func isLocalRequest(r *http.Request) bool {
	// 1. Проверяем IP источника
	if addr := strings.TrimSpace(r.RemoteAddr); addr != "" {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			host = addr
		}
		if !isLoopbackIPOrName(host) {
			return false
		}
	}

	// 2. Защита от DNS rebinding через заголовок Host
	if r.Host != "" {
		host := r.Host
		if h, _, err := net.SplitHostPort(r.Host); err == nil {
			host = h
		}
		if !isLoopbackIPOrName(host) {
			return false
		}
	}

	// 3. Блокируем кросс-доменные запросы с посторонних сайтов (например, evil.example или null)
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Scheme, "http") || !isLoopbackIPOrName(u.Hostname()) {
			return false
		}
	}
	return true
}

func localOnlyWrapper(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isLocalRequest(r) {
			http.Error(w, "Forbidden: local UI only", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

// Start запускает HTTP-сервер
func (sm *ServerManager) Start() error {
	mux := http.NewServeMux()

	corsWrapper := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
			w.Header().Set("Access-Control-Allow-Private-Network", "true")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
			h(w, r)
		}
	}

	mux.HandleFunc("/api/v1/auth", corsWrapper(sm.handleAuth))
	mux.HandleFunc("/api/v1/status", corsWrapper(sm.handleStatus))
	mux.HandleFunc("/api/v1/sync", corsWrapper(sm.handleSync))
	mux.HandleFunc("/api/v1/test-print", corsWrapper(sm.handleTestPrint))
	mux.HandleFunc("/api/v1/cells/free", corsWrapper(sm.handleFreeCell))
	mux.HandleFunc("/api/v1/cells/occupy", corsWrapper(sm.handleOccupyCell))
	mux.HandleFunc("/api/v1/scan-simulate", corsWrapper(sm.handleScanSimulate))
	mux.HandleFunc("/api/v1/history", corsWrapper(sm.handleHistory))
	mux.HandleFunc("/api/v1/regular/print", corsWrapper(sm.handleRegularPrint))
	mux.HandleFunc("/api/v1/regular/status", corsWrapper(sm.handleRegularStatus))
	mux.HandleFunc("/api/v1/regular/toggle", corsWrapper(sm.handleRegularToggle))
	mux.HandleFunc("/api/v1/qr/list", corsWrapper(sm.handleQRList))
	mux.HandleFunc("/api/v1/qr/print", corsWrapper(sm.handleQRPrint))
	mux.HandleFunc("/api/v1/ranges/large-list", corsWrapper(sm.handleLargeRangesList))
	mux.HandleFunc("/api/v1/ranges/print-large", corsWrapper(sm.handleLargeRangesPrint))
	mux.HandleFunc("/api/v1/config", corsWrapper(sm.handleConfig))
	mux.HandleFunc("/api/v1/printers", corsWrapper(sm.handleListPrinters))
	mux.HandleFunc("/api/v1/sticker/print", corsWrapper(sm.handleStickerPrint))
	mux.HandleFunc("/api/v1/logs", corsWrapper(sm.handleLogs))
	mux.HandleFunc("/api/v1/extension/open-folder", corsWrapper(sm.handleOpenExtensionFolder))
	mux.HandleFunc("/api/v1/appdata/open-folder", corsWrapper(sm.handleOpenAppDataFolder))
	mux.HandleFunc("/api/v1/app/quit", corsWrapper(sm.handleAppQuit))

	mux.HandleFunc("/api/v1/update/status", localOnlyWrapper(sm.handleUpdateStatus))
	mux.HandleFunc("/api/v1/update/check", localOnlyWrapper(sm.handleUpdateCheck))
	mux.HandleFunc("/api/v1/update/install", localOnlyWrapper(sm.handleUpdateInstall))
	mux.HandleFunc("/api/v1/update/skip", localOnlyWrapper(sm.handleUpdateSkip))
	mux.HandleFunc("/api/v1/update/open-release", localOnlyWrapper(sm.handleUpdateOpenRelease))

	mux.HandleFunc("/editor", corsWrapper(sm.handleStickerEditor))
	mux.HandleFunc("/", corsWrapper(sm.handleDashboard))

	addr := fmt.Sprintf("0.0.0.0:%d", sm.port)
	log.Printf("[Server] HTTP-сервер запущен на http://localhost:%d", sm.port)
	return http.ListenAndServe(addr, mux)
}

func (sm *ServerManager) handleAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	var authData AuthData
	if err := json.Unmarshal(body, &authData); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if authData.BearerToken == "" && authData.Cookies == "" {
		http.Error(w, "Отсутствует bearer_token или cookies", http.StatusBadRequest)
		return
	}

	if err := sm.ozon.UpdateAuth(&authData); err != nil {
		log.Printf("[Server:Auth] Ошибка сохранения auth: %v", err)
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	sm.ozon.MarkExtensionSeen()

	log.Printf("[Server:Auth] Получены свежие токены от Chrome Extension.")
	sm.db.LogHistory("auth_received", "", "", "Получены авторизационные данные от Chrome Extension")

	go func() {
		sm.syncMu.Lock()
		if sm.isSyncing {
			sm.syncMu.Unlock()
			return
		}
		sm.isSyncing = true
		sm.syncMu.Unlock()

		defer func() {
			sm.syncMu.Lock()
			sm.isSyncing = false
			sm.syncMu.Unlock()
		}()

		log.Printf("[Server:Auth] Автоматическая синхронизация ячеек с Ozon по свежим токенам...")
		time.Sleep(300 * time.Millisecond)
		if err := sm.ozon.SyncWarehouseRemains(); err != nil {
			log.Printf("[Server:Auth:WARN] Ошибка синхронизации с Ozon: %v", err)
		} else {
			log.Printf("[Server:Auth] Синхронизация с Ozon успешно завершена!")
		}
	}()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"message": "Auth credentials received and saved",
		"time":    time.Now().Format(time.RFC3339),
	})
}

func (sm *ServerManager) handleStatus(w http.ResponseWriter, r *http.Request) {
	cells, err := sm.db.GetAllCells()
	if err != nil {
		http.Error(w, "DB error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	freeCount := 0
	occupiedCount := 0
	for _, c := range cells {
		if c.Status == "free" {
			freeCount++
		} else {
			occupiedCount++
		}
	}

	auth := sm.ozon.GetAuth()
	syncStatus := sm.ozon.GetSyncStatus()
	hasAuth := syncStatus.State == "connected" && !syncStatus.SyncInProgress

	var regCfg interface{}
	if sm.regular != nil {
		regCfg = sm.regular.GetConfig()
	}

	sm.cfgMu.RLock()
	cfgSnapshot := *sm.cfg
	cfgSnapshot.CellRanges = append([]CellRangeConfig(nil), sm.cfg.CellRanges...)
	cfgSnapshot.TriggerCodes = append([]string(nil), sm.cfg.TriggerCodes...)
	cfgPath := sm.configPath
	extPath := sm.extPath
	extVersion := sm.extVersion
	extUpdated := sm.extUpdated
	updater := sm.updater
	sm.cfgMu.RUnlock()

	updateStatus := UpdateStatus{
		CurrentVersion:   AppVersion,
		IsDevBuild:       IsDevVersion(AppVersion),
		State:            UpdateStateIdle,
		AutoCheckEnabled: cfgSnapshot.IsAutoCheckUpdatesEnabled(),
		SkippedVersion:   cfgSnapshot.SkippedVersion,
	}
	if updater != nil {
		updateStatus = updater.GetStatus()
	}

	labelCfg := cfgSnapshot.LabelConfig
	if sm.printer != nil {
		labelCfg = sm.printer.GetLabelConfig()
	}

	resp := map[string]interface{}{
		"state":           sm.hook.GetState(),
		"active_range":    sm.hook.GetActiveRange(),
		"cell_ranges":     cfgSnapshot.CellRanges,
		"has_auth":          hasAuth,
		"has_saved_auth":    syncStatus.HasSavedAuth,
		"has_token":         syncStatus.HasSavedAuth,
		"extension_live":    syncStatus.ExtensionLive,
		"ozon_sync":         syncStatus,
		"needs_reauth":      sm.ozon.NeedsAuth(),
		"auth_updated":    auth.UpdatedAt.Format("02.01.2006 15:04:05"),
		"cells_total":     len(cells),
		"cells_free":      freeCount,
		"cells_occupied":  occupiedCount,
		"cells":           cells,
		"printer_name":    cfgSnapshot.PrinterName,
		"printer_mode":    cfgSnapshot.PrinterMode,
		"label_config":    labelCfg,
		"trigger_codes":   cfgSnapshot.TriggerCodes,
		"regular_parcels":   sm.regular != nil && sm.regular.IsEnabled(),
		"regular_config":    regCfg,
		"config_path":       cfgPath,
		"extension_path":    extPath,
		"extension_version": extVersion,
		"extension_updated": extUpdated,
		"app_version":       AppVersion,
		"update":            updateStatus,
		"server_time":       time.Now().Format("15:04:05"),
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(resp)
}

func (sm *ServerManager) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := sm.ozon.SyncWarehouseRemains()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"message": "Синхронизация с Ozon выполнена успешно",
	})
}

func (sm *ServerManager) handleTestPrint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Cell    string `json:"cell"`
		Barcode string `json:"barcode"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	cellName := req.Cell
	if cellName == "" {
		cellName = "КГТ-ТЕСТ"
	}
	barcode := req.Barcode
	if barcode == "" {
		barcode = "OZON-TEST-123456"
	}

	err := sm.printer.PrintCellLabel(cellName, barcode)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"message": fmt.Sprintf("Тестовая этикетка для '%s' отправлена на печать", cellName),
	})
}

func (sm *ServerManager) handleFreeCell(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name   string `json:"name"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "Invalid cell name", http.StatusBadRequest)
		return
	}

	if err := sm.db.MarkCellFree(req.Name, req.Reason); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"message": fmt.Sprintf("Ячейка %s освобождена", req.Name),
	})
}

func (sm *ServerManager) handleOccupyCell(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name    string `json:"name"`
		Barcode string `json:"barcode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := sm.db.MarkCellOccupied(req.Name, req.Barcode); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"message": fmt.Sprintf("Ячейка %s помечена как занятая", req.Name),
	})
}

func (sm *ServerManager) handleScanSimulate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Barcode string `json:"barcode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Barcode == "" {
		http.Error(w, "Invalid barcode", http.StatusBadRequest)
		return
	}

	intercepted := sm.hook.ProcessScannedString(req.Barcode)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       "ok",
		"intercepted":  intercepted,
		"state":        sm.hook.GetState(),
		"active_range": sm.hook.GetActiveRange(),
		"barcode":      req.Barcode,
	})
}

func (sm *ServerManager) handleHistory(w http.ResponseWriter, r *http.Request) {
	entries, err := sm.db.GetRecentHistory(50)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(entries)
}

func (sm *ServerManager) handleRegularPrint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req regular.PrintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Shelf == "" {
		http.Error(w, "Invalid regular print request: shelf is required", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if sm.regular == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "модуль обычных товаров не инициализирован",
		})
		return
	}

	err := sm.regular.PrintShelfLabel(req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"shelf":   regular.NormalizeShelfName(req.Shelf),
		"message": fmt.Sprintf("Этикетка обычной полки '%s' напечатана", regular.NormalizeShelfName(req.Shelf)),
	})
}

func (sm *ServerManager) handleRegularStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if sm.regular == nil {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"enabled": false})
		return
	}
	_ = json.NewEncoder(w).Encode(sm.regular.GetConfig())
}

func (sm *ServerManager) handleRegularToggle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Enabled      *bool `json:"enabled"`
		VoiceEnabled *bool `json:"voice_enabled"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	if sm.regular != nil {
		if req.Enabled != nil {
			sm.regular.SetEnabled(*req.Enabled)
		}
		if req.VoiceEnabled != nil {
			sm.regular.SetVoiceEnabled(*req.VoiceEnabled)
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
		"config": sm.regular.GetConfig(),
	})
}

// QRCodeItem модель данных QR-кода для диапазона или действия
type QRCodeItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	TriggerCode string `json:"trigger_code"` // Первое попадание в массиве слов trigger_codes
	Description string `json:"description"`
	IsExit      bool   `json:"is_exit"`
	ImageData   string `json:"image_data"` // data:image/png;base64,...
}

// QRPrintRequest запрос на печать выбранных QR-кодов
type QRPrintRequest struct {
	Ranges []string `json:"ranges"`
	All    bool     `json:"all"`
}

// GetAvailableQRCodes формирует список QR-кодов по всем диапазонам из конфигурации,
// строго выбирая первое попадание в массиве слов (trigger_codes)
func (sm *ServerManager) GetAvailableQRCodes() []QRCodeItem {
	var list []QRCodeItem
	sm.cfgMu.RLock()
	if sm.cfg == nil {
		sm.cfgMu.RUnlock()
		return list
	}
	cellRanges := append([]CellRangeConfig(nil), sm.cfg.CellRanges...)
	exitCodes := append([]string(nil), sm.cfg.ExitTriggerCodes...)
	sm.cfgMu.RUnlock()

	// 1. Диапазоны КГТ
	for _, cr := range cellRanges {
		id := strings.TrimSpace(cr.Name)
		if id == "" {
			id = fmt.Sprintf("RANGE_%d_%d", cr.Start, cr.End)
		}
		title := strings.TrimSpace(cr.Name)
		if title == "" {
			title = fmt.Sprintf("Диапазон %s%d..%s%d", cr.Prefix, cr.Start, cr.Prefix, cr.End)
		}
		trigger := fmt.Sprintf("KGT_%d_%d", cr.Start, cr.End)
		// Первое попадание в массиве слов trigger_codes
		if len(cr.TriggerCodes) > 0 && strings.TrimSpace(cr.TriggerCodes[0]) != "" {
			trigger = strings.TrimSpace(cr.TriggerCodes[0])
		} else if strings.TrimSpace(cr.Name) != "" {
			trigger = strings.TrimSpace(cr.Name)
		}

		item := QRCodeItem{
			ID:          id,
			Name:        title,
			Title:       title,
			TriggerCode: trigger,
			Description: fmt.Sprintf("Ячейки %s%d..%s%d", cr.Prefix, cr.Start, cr.Prefix, cr.End),
			IsExit:      false,
		}

		// Генерация PNG изображения QR-кода (высокое разрешение 360px)
		if pngBytes, err := qrcode.Encode(trigger, qrcode.Medium, 360); err == nil {
			item.ImageData = "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
		}

		list = append(list, item)
	}

	// 2. Выход из режима КГТ (первое попадание в exit_trigger_codes)
	exitTrigger := "EXIT_KGT_MODE"
	if len(exitCodes) > 0 && strings.TrimSpace(exitCodes[0]) != "" {
		exitTrigger = strings.TrimSpace(exitCodes[0])
	}
	exitItem := QRCodeItem{
		ID:          "EXIT",
		Name:        "EXIT",
		Title:       "ВЫХОД ИЗ КГТ",
		TriggerCode: exitTrigger,
		Description: "Сброс режима в ожидание (IDLE)",
		IsExit:      true,
	}
	if pngBytes, err := qrcode.Encode(exitTrigger, qrcode.Medium, 360); err == nil {
		exitItem.ImageData = "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
	}
	list = append(list, exitItem)

	return list
}

func (sm *ServerManager) handleQRList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	items := sm.GetAvailableQRCodes()
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
		"items":  items,
	})
}

func (sm *ServerManager) handleQRPrint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req QRPrintRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	if sm.printer == nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Принтер не инициализирован",
		})
		return
	}

	available := sm.GetAvailableQRCodes()
	selectedMap := make(map[string]bool)
	for _, id := range req.Ranges {
		selectedMap[strings.ToUpper(strings.TrimSpace(id))] = true
	}

	var printedCount int
	var printedNames []string

	for _, item := range available {
		shouldPrint := req.All || len(req.Ranges) == 0 || selectedMap[strings.ToUpper(item.ID)]
		if shouldPrint {
			err := sm.printer.PrintQRCodeLabel(item.Title, item.TriggerCode)
			if err != nil {
				log.Printf("[Server:QR:ERROR] Ошибка печати QR-кода '%s': %v", item.Title, err)
			} else {
				printedCount++
				printedNames = append(printedNames, item.Name)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":        "ok",
		"printed_count": printedCount,
		"printed_names": printedNames,
		"message":       fmt.Sprintf("Отправлено на печать %d этикеток QR-кодов", printedCount),
	})
}

// LargeRangeItem модель данных крупной этикетки диапазона без имени и QR (58x40 мм)
type LargeRangeItem struct {
	ID        string `json:"id"`
	RangeText string `json:"range_text"`
	ImageData string `json:"image_data"`
}

// LargeRangePrintRequest запрос на печать крупных этикеток диапазонов
type LargeRangePrintRequest struct {
	Ranges []string `json:"ranges"`
	All    bool     `json:"all"`
}

// GetLargeRangeItems формирует список диапазонов КГТ с графическим предпросмотром
func (sm *ServerManager) GetLargeRangeItems() []LargeRangeItem {
	var list []LargeRangeItem
	sm.cfgMu.RLock()
	if sm.cfg == nil {
		sm.cfgMu.RUnlock()
		return list
	}
	cellRanges := append([]CellRangeConfig(nil), sm.cfg.CellRanges...)
	lc := sm.cfg.LabelConfig
	sm.cfgMu.RUnlock()

	if sm.printer != nil {
		lc = sm.printer.GetLabelConfig()
	}
	lc = normalizeLabelConfig(lc)

	for _, cr := range cellRanges {
		rangeText := fmt.Sprintf("%d-%d", cr.Start, cr.End)
		if cr.Start == cr.End {
			rangeText = fmt.Sprintf("%d", cr.Start)
		}

		item := LargeRangeItem{
			ID:        rangeText,
			RangeText: rangeText,
		}

		img, err := RenderLargeRangeImageSized(rangeText, lc.WidthMM, lc.HeightMM)
		if err == nil && img != nil {
			var buf bytes.Buffer
			if pErr := png.Encode(&buf, img); pErr == nil {
				item.ImageData = "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
			}
		}

		if item.ImageData == "" {
			// Векторный SVG fallback для предпросмотра, если TTF недоступен
			wDots, hDots := labelDotsSize(lc)
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d"><rect width="%d" height="%d" fill="white"/><text x="%d" y="%d" font-family="Arial,sans-serif" font-weight="bold" font-size="24" text-anchor="middle" fill="black">КГТ</text><line x1="20" y1="%d" x2="%d" y2="%d" stroke="black" stroke-width="2"/><text x="%d" y="%d" font-family="Arial,sans-serif" font-weight="bold" font-size="52" text-anchor="middle" fill="black">%s</text></svg>`,
				wDots, hDots, wDots, hDots, wDots, hDots, wDots/2, hDots/5, hDots/4, wDots-20, hDots/4, wDots/2, hDots*2/3, rangeText)
			item.ImageData = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
		}

		list = append(list, item)
	}

	return list
}

func (sm *ServerManager) handleLargeRangesList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	items := sm.GetLargeRangeItems()
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
		"items":  items,
	})
}

func (sm *ServerManager) handleLargeRangesPrint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LargeRangePrintRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	if sm.printer == nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Принтер не инициализирован",
		})
		return
	}

	items := sm.GetLargeRangeItems()
	selectedMap := make(map[string]bool)
	for _, id := range req.Ranges {
		selectedMap[strings.ToUpper(strings.TrimSpace(id))] = true
	}

	var printedCount int
	var printedRanges []string

	for _, item := range items {
		shouldPrint := req.All || len(req.Ranges) == 0 || selectedMap[strings.ToUpper(item.ID)] || selectedMap[strings.ToUpper(item.RangeText)]
		if shouldPrint {
			err := sm.printer.PrintLargeRangeLabel(item.RangeText)
			if err != nil {
				log.Printf("[Server:Range:ERROR] Ошибка печати крупной этикетки диапазона '%s': %v", item.RangeText, err)
			} else {
				printedCount++
				printedRanges = append(printedRanges, item.RangeText)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":         "ok",
		"printed_count":  printedCount,
		"printed_ranges": printedRanges,
		"message":        fmt.Sprintf("Отправлено на печать %d крупных этикеток диапазонов КГТ", printedCount),
	})
}

// handleConfig отдает (GET) и обновляет (PUT/POST) конфигурацию агента с сохранением в config.json и hot-reload
func (sm *ServerManager) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method == http.MethodGet {
		sm.cfgMu.RLock()
		cfgCopy := *sm.cfg
		cfgCopy.CellRanges = append([]CellRangeConfig(nil), sm.cfg.CellRanges...)
		cfgCopy.TriggerCodes = append([]string(nil), sm.cfg.TriggerCodes...)
		cfgCopy.ExitTriggerCodes = append([]string(nil), sm.cfg.ExitTriggerCodes...)
		sm.cfgMu.RUnlock()

		if sm.printer != nil {
			cfgCopy.LabelConfig = sm.printer.GetLabelConfig()
		}
		if sm.regular != nil {
			cfgCopy.RegularParcels = sm.regular.GetConfig()
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "ok",
			"config": cfgCopy,
		})
		return
	}

	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Не удалось прочитать тело запроса: " + err.Error(),
		})
		return
	}
	var rawFields map[string]json.RawMessage
	_ = json.Unmarshal(rawBody, &rawFields)

	var newCfg Config
	if err := json.Unmarshal(rawBody, &newCfg); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Некорректный JSON конфигурации: " + err.Error(),
		})
		return
	}

	// Валидация и нормализация
	if newCfg.ServerPort <= 0 || newCfg.ServerPort > 65535 {
		newCfg.ServerPort = sm.port
		if newCfg.ServerPort <= 0 {
			newCfg.ServerPort = 8080
		}
	}
	newCfg.PrinterName = strings.TrimSpace(newCfg.PrinterName)
	if newCfg.PrinterName == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Имя принтера не может быть пустым",
		})
		return
	}
	if newCfg.PrinterMode != "winspool" && newCfg.PrinterMode != "powershell" && newCfg.PrinterMode != "mock" {
		newCfg.PrinterMode = "winspool"
	}
	if newCfg.OzonBaseURL == "" {
		newCfg.OzonBaseURL = "https://turbo-pvz.ozon.ru"
	}
	if newCfg.InactivityTimeoutSeconds < 0 {
		newCfg.InactivityTimeoutSeconds = 0
	}
	if newCfg.VoiceRate < -10 {
		newCfg.VoiceRate = -10
	}
	if newCfg.VoiceRate > 10 {
		newCfg.VoiceRate = 10
	}

	if len(newCfg.CellRanges) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Добавьте хотя бы один диапазон ячеек КГТ",
		})
		return
	}
	for i := range newCfg.CellRanges {
		cr := &newCfg.CellRanges[i]
		cr.Name = strings.TrimSpace(cr.Name)
		cr.Prefix = strings.TrimSpace(cr.Prefix)
		if cr.Prefix == "" {
			cr.Prefix = "КГТ-"
		}
		if cr.Start < 1 || cr.End < cr.Start {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status": "error",
				"error":  fmt.Sprintf("Некорректный диапазон #%d (%s): начало=%d, конец=%d", i+1, cr.Name, cr.Start, cr.End),
			})
			return
		}
		if cr.End-cr.Start > 1000 {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status": "error",
				"error":  fmt.Sprintf("Слишком большой диапазон #%d (%d..%d): максимум 1000 ячеек за раз", i+1, cr.Start, cr.End),
			})
			return
		}
		if cr.Name == "" {
			cr.Name = fmt.Sprintf("Зона %d (%d-%d)", i+1, cr.Start, cr.End)
		}
		var cleanTriggers []string
		for _, tc := range cr.TriggerCodes {
			tc = strings.TrimSpace(tc)
			if tc != "" {
				cleanTriggers = append(cleanTriggers, tc)
			}
		}
		if len(cleanTriggers) == 0 {
			cleanTriggers = []string{
				fmt.Sprintf("KGT_%d_%d", cr.Start, cr.End),
				fmt.Sprintf("TRIGGER_KGT_%d_%d", cr.Start, cr.End),
				fmt.Sprintf("КГТ_%d_%d", cr.Start, cr.End),
			}
		}
		cr.TriggerCodes = cleanTriggers
	}

	var cleanExit []string
	for _, ec := range newCfg.ExitTriggerCodes {
		ec = strings.TrimSpace(ec)
		if ec != "" {
			cleanExit = append(cleanExit, ec)
		}
	}
	if len(cleanExit) == 0 {
		cleanExit = []string{"EXIT_KGT_MODE", "KGT_EXIT"}
	}
	newCfg.ExitTriggerCodes = cleanExit

	newCfg.LabelConfig = normalizeLabelConfig(newCfg.LabelConfig)
	if newCfg.RegularParcels.WidthMM <= 0 {
		newCfg.RegularParcels.WidthMM = newCfg.LabelConfig.WidthMM
	}
	if newCfg.RegularParcels.HeightMM <= 0 {
		newCfg.RegularParcels.HeightMM = newCfg.LabelConfig.HeightMM
	}
	if newCfg.RegularParcels.GapMM <= 0 {
		newCfg.RegularParcels.GapMM = newCfg.LabelConfig.GapMM
	}
	if newCfg.RegularParcels.Codepage == "" {
		newCfg.RegularParcels.Codepage = "UTF-8"
	}

	// Сохранение в файл config.json
	sm.cfgMu.Lock()
	cfgPath := sm.configPath
	portChanged := sm.cfg != nil && sm.cfg.ServerPort != newCfg.ServerPort
	if sm.cfg != nil {
		if _, hasAutoCheck := rawFields["auto_check_updates"]; !hasAutoCheck {
			newCfg.AutoCheckUpdates = sm.cfg.AutoCheckUpdates
		}
		if _, hasSkipped := rawFields["skipped_version"]; !hasSkipped {
			newCfg.SkippedVersion = sm.cfg.SkippedVersion
		}
	}
	if cfgPath != "" {
		if err := saveConfig(cfgPath, &newCfg); err != nil {
			sm.cfgMu.Unlock()
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status": "error",
				"error":  "Не удалось сохранить config.json: " + err.Error(),
			})
			return
		}
	}
	*sm.cfg = newCfg
	sound := sm.sound
	voice := sm.voice
	updater := sm.updater
	sm.cfgMu.Unlock()

	if updater != nil {
		updater.UpdateConfig(newCfg.IsAutoCheckUpdatesEnabled(), newCfg.SkippedVersion)
	}

	// Горячее применение во всех сервисах
	if sm.printer != nil {
		sm.printer.UpdateConfig(newCfg.PrinterName, newCfg.PrinterMode, newCfg.LabelConfig)
	}
	if sm.regular != nil {
		sm.regular.UpdateConfig(newCfg.RegularParcels)
	}
	if sm.hook != nil {
		sm.hook.UpdateConfig(&newCfg)
	}
	if sound != nil {
		sound.SetEnabled(newCfg.SoundEnabled)
	}
	if voice != nil {
		voice.UpdateConfig(newCfg.VoiceEnabled, newCfg.VoiceRate)
	}
	if sm.db != nil {
		if err := sm.db.SyncCellRanges(newCfg.CellRanges); err != nil {
			log.Printf("[Server:Config:WARN] Ошибка синхронизации ячеек в БД: %v", err)
		}
		sm.db.LogHistory("config_updated", "", "", fmt.Sprintf("Настройки обновлены: принтер=%s, этикетка=%dx%d мм, диапазонов=%d",
			newCfg.PrinterName, newCfg.LabelConfig.WidthMM, newCfg.LabelConfig.HeightMM, len(newCfg.CellRanges)))
	}

	msg := "Настройки сохранены и применены"
	if portChanged {
		msg += " (для смены порта требуется перезапуск агента)"
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       "ok",
		"message":      msg,
		"port_changed": portChanged,
		"config":       newCfg,
	})
}

func (sm *ServerManager) handleListPrinters(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	printers := EnumWindowsPrinters()
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "ok",
		"printers": printers,
	})
}

func (sm *ServerManager) handleLogs(w http.ResponseWriter, r *http.Request) {
	sm.cfgMu.RLock()
	lb := sm.logBuf
	sm.cfgMu.RUnlock()

	text := ""
	var ver uint64
	if lb != nil {
		text, ver = lb.Snapshot()
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"text":    text,
		"version": ver,
	})
}

func (sm *ServerManager) handleOpenExtensionFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sm.cfgMu.RLock()
	extPath := sm.extPath
	sm.cfgMu.RUnlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if extPath == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "error", "error": "Путь расширения не инициализирован"})
		return
	}
	if err := OpenFolderInExplorer(extPath); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "error", "error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "path": extPath})
}

func (sm *ServerManager) handleOpenAppDataFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sm.cfgMu.RLock()
	dir := sm.dataDir
	sm.cfgMu.RUnlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if dir == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "error", "error": "Папка данных не инициализирована"})
		return
	}
	if err := OpenFolderInExplorer(dir); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "error", "error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "path": dir})
}

func (sm *ServerManager) handleAppQuit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"message": "Закрытие программы...",
	})
	go func() {
		time.Sleep(100 * time.Millisecond)
		RequestAppExit()
	}()
}

func (sm *ServerManager) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sm.cfgMu.RLock()
	updater := sm.updater
	sm.cfgMu.RUnlock()
	if updater == nil {
		_ = json.NewEncoder(w).Encode(UpdateStatus{
			CurrentVersion: AppVersion,
			IsDevBuild:     IsDevVersion(AppVersion),
			State:          UpdateStateIdle,
		})
		return
	}
	_ = json.NewEncoder(w).Encode(updater.GetStatus())
}

func (sm *ServerManager) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sm.cfgMu.RLock()
	updater := sm.updater
	sm.cfgMu.RUnlock()
	if updater == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Менеджер обновлений не инициализирован",
		})
		return
	}
	st := updater.CheckNow(true)
	_ = json.NewEncoder(w).Encode(st)
}

func (sm *ServerManager) handleUpdateInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sm.cfgMu.RLock()
	updater := sm.updater
	sm.cfgMu.RUnlock()
	if updater == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Менеджер обновлений не инициализирован",
		})
		return
	}
	if err := updater.StartInstall(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
		"update": updater.GetStatus(),
	})
}

func (sm *ServerManager) handleUpdateSkip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sm.cfgMu.RLock()
	updater := sm.updater
	sm.cfgMu.RUnlock()
	if updater == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Менеджер обновлений не инициализирован",
		})
		return
	}

	var req struct {
		Version string `json:"version"`
		Clear   bool   `json:"clear"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	target := strings.TrimSpace(req.Version)
	if req.Clear {
		target = ""
	} else if target == "" {
		target = updater.GetStatus().LatestVersion
	}

	if err := updater.SkipVersion(target); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Не удалось сохранить пропуск версии: " + err.Error(),
		})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
		"update": updater.GetStatus(),
	})
}

func (sm *ServerManager) handleUpdateOpenRelease(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sm.cfgMu.RLock()
	updater := sm.updater
	sm.cfgMu.RUnlock()
	releaseURL := "https://github.com/" + defaultUpdateRepo + "/releases/latest"
	if updater != nil {
		releaseURL = updater.ReleaseURL()
	}
	OpenBrowserURL(releaseURL)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
		"url":    releaseURL,
	})
}

func (sm *ServerManager) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(desktopUIHTML))
}
