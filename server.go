package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"image/png"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
	"kgt-agent/regular"
)

type ServerManager struct {
	port      int
	db        *DBManager
	ozon      *OzonClient
	printer   *PrinterManager
	hook      *KeyboardHookManager
	regular   *regular.Manager
	cfg       *Config
	syncMu    sync.Mutex
	isSyncing bool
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

// Start запускает HTTP-сервер
func (sm *ServerManager) Start() error {
	mux := http.NewServeMux()

	corsWrapper := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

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
	hasAuth := sm.ozon.HasValidAuth()

	var regCfg interface{}
	if sm.regular != nil {
		regCfg = sm.regular.GetConfig()
	}

	resp := map[string]interface{}{
		"state":           sm.hook.GetState(),
		"active_range":    sm.hook.GetActiveRange(),
		"cell_ranges":     sm.cfg.CellRanges,
		"has_auth":        hasAuth,
		"has_token":       hasAuth,
		"needs_reauth":    sm.ozon.NeedsAuth(),
		"auth_updated":    auth.UpdatedAt.Format("02.01.2006 15:04:05"),
		"cells_total":     len(cells),
		"cells_free":      freeCount,
		"cells_occupied":  occupiedCount,
		"cells":           cells,
		"printer_name":    sm.cfg.PrinterName,
		"printer_mode":    sm.cfg.PrinterMode,
		"trigger_codes":   sm.cfg.TriggerCodes,
		"regular_parcels": sm.regular != nil && sm.regular.IsEnabled(),
		"regular_config":  regCfg,
		"server_time":     time.Now().Format("15:04:05"),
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
	if sm.cfg == nil {
		return list
	}

	// 1. Диапазоны КГТ
	for _, cr := range sm.cfg.CellRanges {
		trigger := cr.Name
		// Первое попадание в массиве слов trigger_codes
		if len(cr.TriggerCodes) > 0 && strings.TrimSpace(cr.TriggerCodes[0]) != "" {
			trigger = strings.TrimSpace(cr.TriggerCodes[0])
		}

		item := QRCodeItem{
			ID:          cr.Name,
			Name:        cr.Name,
			Title:       cr.Name,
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
	if len(sm.cfg.ExitTriggerCodes) > 0 && strings.TrimSpace(sm.cfg.ExitTriggerCodes[0]) != "" {
		exitTrigger = strings.TrimSpace(sm.cfg.ExitTriggerCodes[0])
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
	if sm.cfg == nil {
		return list
	}

	for _, cr := range sm.cfg.CellRanges {
		rangeText := fmt.Sprintf("%d-%d", cr.Start, cr.End)
		if cr.Start == cr.End {
			rangeText = fmt.Sprintf("%d", cr.Start)
		}

		item := LargeRangeItem{
			ID:        rangeText,
			RangeText: rangeText,
		}

		img, err := RenderLargeRangeImage(rangeText)
		if err == nil && img != nil {
			var buf bytes.Buffer
			if pErr := png.Encode(&buf, img); pErr == nil {
				item.ImageData = "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
			}
		}

		if item.ImageData == "" {
			// Векторный SVG fallback для предпросмотра, если TTF недоступен
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 464 320" width="464" height="320"><rect width="464" height="320" fill="white"/><text x="232" y="60" font-family="Arial,sans-serif" font-weight="bold" font-size="28" text-anchor="middle" fill="black">КГТ</text><line x1="35" y1="76" x2="429" y2="76" stroke="black" stroke-width="2"/><text x="232" y="215" font-family="Arial,sans-serif" font-weight="bold" font-size="64" text-anchor="middle" fill="black">%s</text></svg>`, rangeText)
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

func (sm *ServerManager) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.New("dashboard").Parse(dashboardHTML)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = tmpl.Execute(w, nil)
}

const dashboardHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Ozon КГТ Автоматизация</title>
  <style>
    :root {
      --bg: #0f172a;
      --card-bg: #1e293b;
      --border: #334155;
      --text: #f8fafc;
      --text-muted: #94a3b8;
      --ozon-blue: #005bff;
      --free-green: #22c55e;
      --occupied-red: #ef4444;
      --waiting-yellow: #f59e0b;
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
      background: var(--bg);
      color: var(--text);
      padding: 24px;
      line-height: 1.5;
    }
    .container { max-width: 1400px; margin: 0 auto; width: 100%; }
    header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 24px;
      padding-bottom: 16px;
      border-bottom: 1px solid var(--border);
    }
    .brand { display: flex; align-items: center; gap: 12px; }
    .brand h1 { font-size: 22px; font-weight: 700; color: #fff; }
    .brand span { color: var(--ozon-blue); }
    
    .status-badge {
      padding: 6px 14px;
      border-radius: 20px;
      font-weight: 700;
      font-size: 13px;
      letter-spacing: 0.5px;
      text-transform: uppercase;
      display: inline-flex;
      align-items: center;
      gap: 6px;
    }
    .state-idle { background: #334155; color: #cbd5e1; }
    .state-waiting { background: #78350f; color: #fde68a; animation: pulse 1.5s infinite; }
    @keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.6; } }

    .grid-stats {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
      gap: 16px;
      margin-bottom: 24px;
    }
    .stat-card {
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 16px;
    }
    .stat-label { font-size: 13px; color: var(--text-muted); margin-bottom: 4px; }
    .stat-value { font-size: 24px; font-weight: 700; }
    .stat-value.green { color: var(--free-green); }
    .stat-value.red { color: var(--occupied-red); }
    .stat-value.blue { color: #38bdf8; }

    .controls-card {
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 16px;
      margin-bottom: 24px;
    }
    .controls-title { font-size: 15px; font-weight: 600; margin-bottom: 12px; }
    .btn-group { display: flex; flex-wrap: wrap; gap: 10px; }
    .btn {
      background: #334155;
      color: #fff;
      border: 1px solid var(--border);
      padding: 8px 16px;
      border-radius: 8px;
      font-size: 13px;
      font-weight: 600;
      cursor: pointer;
      transition: all 0.15s;
    }
    .btn:hover { background: #475569; }
    .btn-primary { background: var(--ozon-blue); border-color: var(--ozon-blue); }
    .btn-primary:hover { background: #0047cc; }
    .btn-trigger { background: #d97706; border-color: #b45309; }
    .btn-trigger:hover { background: #b45309; }

    .section-title { font-size: 18px; font-weight: 600; margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center; }
    
    .cells-container {
      display: flex;
      flex-direction: column;
      gap: 24px;
      margin-bottom: 32px;
      width: 100%;
    }
    .cell-group {
      width: 100%;
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 16px;
      box-shadow: 0 2px 8px rgba(0, 0, 0, 0.18);
    }
    .cell-group.floor-group {
      background: rgba(15, 23, 42, 0.45);
      border-color: rgba(56, 189, 248, 0.25);
    }
    .cell-group-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 12px;
      padding: 9px 14px;
      background: rgba(30, 41, 59, 0.7);
      border: 1px solid var(--border);
      border-left: 4px solid var(--ozon-blue);
      border-radius: 8px;
      cursor: pointer;
      user-select: none;
      transition: background 0.15s, border-color 0.15s;
    }
    .cell-group.floor-group .cell-group-header {
      border-left-color: #38bdf8;
    }
    .cell-group-header:hover {
      background: rgba(51, 65, 85, 0.7);
      border-color: #475569;
    }
    .cell-group-header.collapsed {
      margin-bottom: 0;
      background: rgba(30, 41, 59, 0.45);
    }
    .cell-group-title {
      font-size: 14px;
      font-weight: 700;
      color: #f8fafc;
      display: flex;
      align-items: center;
      gap: 10px;
    }
    .cell-group-toggle-arrow {
      font-size: 11px;
      color: #94a3b8;
      width: 14px;
      display: inline-block;
      text-align: center;
    }
    .cell-group-range-tag {
      font-size: 12px;
      font-weight: 600;
      color: #38bdf8;
      background: rgba(56, 189, 248, 0.12);
      padding: 2px 8px;
      border-radius: 4px;
      border: 1px solid rgba(56, 189, 248, 0.25);
      font-family: ui-monospace, SFMono-Regular, monospace;
    }
    .cell-group-header-right {
      display: flex;
      align-items: center;
      gap: 14px;
    }
    .cell-group-stats {
      font-size: 12px;
      color: var(--text-muted);
    }
    .cell-group-stats b.stat-free { color: var(--free-green); }
    .cell-group-toggle-btn {
      font-size: 11px;
      font-weight: 600;
      color: #cbd5e1;
      background: rgba(255, 255, 255, 0.08);
      border: 1px solid var(--border);
      padding: 3px 10px;
      border-radius: 6px;
      pointer-events: none;
      transition: all 0.15s;
    }
    .cell-group-header:hover .cell-group-toggle-btn {
      background: rgba(255, 255, 255, 0.16);
      color: #fff;
      border-color: #64748b;
    }

    /* Горизонтальный ряд для группы 1-19 (пол) */
    .cells-horizontal-row {
      display: flex;
      flex-wrap: wrap;
      gap: 7px;
      align-items: center;
      padding: 2px 0;
    }
    .cell-chip {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 6px 11px;
      border-radius: 7px;
      border: 1.5px solid var(--border);
      background: var(--card-bg);
      font-size: 13px;
      font-weight: 600;
      white-space: nowrap;
      transition: all 0.15s;
      cursor: default;
    }
    .cell-chip.free {
      border-color: #166534;
      background: rgba(34, 197, 94, 0.09);
    }
    .cell-chip.occupied {
      border-color: #991b1b;
      background: rgba(239, 68, 68, 0.14);
    }
    .cell-chip-name {
      font-weight: 700;
      font-size: 13px;
      color: #f8fafc;
    }
    .cell-chip-status {
      font-size: 10px;
      font-weight: 700;
      padding: 2px 6px;
      border-radius: 4px;
      text-transform: uppercase;
      letter-spacing: 0.3px;
    }
    .cell-chip.free .cell-chip-status {
      background: #14532d;
      color: #86efac;
    }
    .cell-chip.occupied .cell-chip-status {
      background: #7f1d1d;
      color: #fca5a5;
    }
    .cell-chip-barcode {
      font-size: 11px;
      color: #cbd5e1;
      background: rgba(0, 0, 0, 0.3);
      padding: 1px 6px;
      border-radius: 4px;
      max-width: 130px;
      overflow: hidden;
      text-overflow: ellipsis;
      font-family: ui-monospace, monospace;
    }

    .cells-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
      gap: 12px;
    }
    .cell-card {
      background: var(--card-bg);
      border: 2px solid var(--border);
      border-radius: 10px;
      padding: 14px 10px;
      text-align: center;
      transition: all 0.2s;
      cursor: default;
      position: relative;
    }
    .cell-card.free {
      border-color: #166534;
      background: rgba(34, 197, 94, 0.08);
    }
    .cell-card.occupied {
      border-color: #991b1b;
      background: rgba(239, 68, 68, 0.12);
    }
    .cell-name { font-size: 16px; font-weight: 700; margin-bottom: 4px; }
    .cell-status-tag {
      display: inline-block;
      font-size: 11px;
      font-weight: 600;
      padding: 2px 6px;
      border-radius: 4px;
      text-transform: uppercase;
    }
    .cell-card.free .cell-status-tag { background: #14532d; color: #86efac; }
    .cell-card.occupied .cell-status-tag { background: #7f1d1d; color: #fca5a5; }
    .cell-barcode {
      font-size: 11px;
      color: var(--text-muted);
      margin-top: 6px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .history-card {
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 16px;
    }
    .log-table { width: 100%; border-collapse: collapse; font-size: 13px; }
    .log-table th { text-align: left; padding: 8px 12px; border-bottom: 1px solid var(--border); color: var(--text-muted); }
    .log-table td { padding: 8px 12px; border-bottom: 1px solid rgba(51, 65, 85, 0.5); }
    .log-table tr:last-child td { border-bottom: none; }

    .qr-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
      gap: 16px;
      margin-bottom: 32px;
    }
    .qr-card {
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 14px 12px;
      text-align: center;
      transition: all 0.2s;
      position: relative;
    }
    .qr-card:hover {
      border-color: #38bdf8;
    }
    .qr-card.selected {
      border-color: var(--ozon-blue);
      background: rgba(0, 91, 255, 0.08);
    }
    .qr-checkbox {
      position: absolute;
      top: 12px;
      left: 12px;
      width: 20px;
      height: 20px;
      cursor: pointer;
      accent-color: var(--ozon-blue);
    }
    .qr-title {
      font-size: 16px;
      font-weight: 700;
      color: #fff;
      margin-bottom: 2px;
    }
    .qr-desc {
      font-size: 12px;
      color: var(--text-muted);
      margin-bottom: 6px;
    }
    .qr-img {
      width: 230px;
      height: 230px;
      background: #fff;
      border-radius: 8px;
      padding: 6px;
      margin: 0 auto 6px auto;
      display: block;
      box-shadow: 0 4px 12px rgba(0,0,0,0.3);
    }
    .qr-code-text {
      font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
      font-size: 18px;
      font-weight: 800;
      color: #38bdf8;
      background: #0f172a;
      padding: 5px 12px;
      border-radius: 6px;
      display: inline-block;
      margin-bottom: 8px;
      border: 1px solid rgba(56, 189, 248, 0.3);
      letter-spacing: 0.5px;
    }
    .btn-qr-single {
      width: 100%;
      font-size: 12px;
      padding: 6px 10px;
    }

    .large-ranges-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
      gap: 16px;
      margin-bottom: 32px;
    }
    .large-range-card {
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 14px 12px;
      text-align: center;
      transition: all 0.2s;
      position: relative;
    }
    .large-range-card:hover {
      border-color: #38bdf8;
    }
    .large-range-card.selected {
      border-color: #0284c7;
      background: rgba(2, 132, 199, 0.08);
    }
    .large-range-checkbox {
      position: absolute;
      top: 12px;
      left: 12px;
      width: 20px;
      height: 20px;
      cursor: pointer;
      accent-color: #0284c7;
    }
    .range-label-img {
      width: 220px;
      height: 152px;
      background: #fff;
      border-radius: 6px;
      padding: 4px;
      margin: 8px auto 10px auto;
      display: block;
      box-shadow: 0 4px 12px rgba(0,0,0,0.3);
      border: 1px solid rgba(255, 255, 255, 0.15);
      object-fit: contain;
    }

    @media print {
      body { background: #fff !important; color: #000 !important; padding: 10px !important; }
      header, .grid-stats, .controls-card, .cells-container, .cell-group, .cells-grid, .cells-horizontal-row, .cell-chip, .cell-card, .history-card, .section-title, #cellsGrid, #logTable, footer, .btn, .qr-checkbox, .large-range-checkbox, .btn-qr-single {
        display: none !important;
      }
      .container { max-width: 100% !important; margin: 0 !important; }
      body.print-large-ranges-only .qr-grid { display: none !important; }
      body.print-qr-only .large-ranges-grid { display: none !important; }
      .qr-grid, .large-ranges-grid {
        display: grid !important;
        grid-template-columns: repeat(2, 1fr) !important;
        gap: 16px !important;
      }
      .qr-card, .large-range-card {
        border: 2px dashed #64748b !important;
        background: #fff !important;
        color: #000 !important;
        padding: 16px 12px !important;
        page-break-inside: avoid !important;
        break-inside: avoid !important;
      }
      .qr-card.unselected-for-print, .large-range-card.unselected-for-print {
        display: none !important;
      }
      .qr-title { color: #000 !important; font-size: 18px !important; font-weight: 800 !important; margin-bottom: 2px !important; }
      .qr-desc { color: #475569 !important; font-size: 13px !important; margin-bottom: 6px !important; }
      .qr-img { width: 280px !important; height: 280px !important; margin: 4px auto 6px auto !important; border: 1px solid #cbd5e1 !important; padding: 4px !important; }
      .qr-code-text { color: #000 !important; background: #f1f5f9 !important; font-size: 24px !important; font-weight: 800 !important; border: 2px solid #000 !important; padding: 6px 16px !important; margin-bottom: 2px !important; display: inline-block !important; }
      .range-label-img {
        width: 100% !important;
        max-width: 380px !important;
        height: auto !important;
        border: 1px solid #000 !important;
        box-shadow: none !important;
      }
    }
  </style>
</head>
<body>
  <div class="container">
    <header>
      <div class="brand">
        <h1>📦 OZON <span>КГТ-АГЕНТ</span></h1>
      </div>
      <div>
        <span id="agentStateBadge" class="status-badge state-idle">● IDLE (ОЖИДАНИЕ ТРИГГЕРА)</span>
      </div>
    </header>

    <div class="grid-stats">
      <div class="stat-card">
        <div class="stat-label">Свободно ячеек</div>
        <div id="freeCount" class="stat-value green">0</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">Занято ячеек</div>
        <div id="occupiedCount" class="stat-value red">0</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">Авторизация Ozon</div>
        <div id="authStatus" class="stat-value blue">Проверка...</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">Принтер (TSPL)</div>
        <div id="printerStatus" class="stat-value" style="font-size: 16px; font-weight: 600; padding-top: 6px;">—</div>
      </div>
    </div>

    <div class="controls-card">
      <div class="controls-title">⚡ Быстрые действия</div>
      <div id="btnGroup" class="btn-group">
        <button id="btnSyncOzon" class="btn btn-primary" onclick="syncOzon()">🔄 Синхронизировать с Ozon</button>
        <button id="btnTestPrint" class="btn" onclick="testPrint()">🖨️ Тестовая печать TSPL</button>
        <button id="btnPrintAllRangesQuick" class="btn" style="background: #0284c7; border-color: #0369a1;" onclick="printRangesLarge(true)">🏷️ Печать всех диапазонов крупно (58x40)</button>
      </div>
    </div>

    <div class="section-title">
      <span>Сетка ячеек КГТ</span>
    </div>
    <div id="cellsGrid" class="cells-container"></div>

    <div class="section-title">
      <span>📱 QR-коды активации диапазонов</span>
      <div style="display: flex; gap: 8px; flex-wrap: wrap;">
        <button class="btn" style="font-size: 12px; padding: 4px 10px;" onclick="toggleSelectAllQRs()">Выбрать все</button>
        <button id="btnPrintSelectedQRs" class="btn btn-primary" style="font-size: 12px; padding: 4px 12px;" onclick="printSelectedQRs()">🖨️ Печать на Xprinter (58x40)</button>
        <button class="btn" style="font-size: 12px; padding: 4px 12px;" onclick="printA4Sheet()">📄 Печать листа А4</button>
      </div>
    </div>
    <div id="qrGrid" class="qr-grid">
      <div style="color: var(--text-muted); font-size: 13px;">Загрузка QR-кодов...</div>
    </div>

    <div class="section-title">
      <span>🏷️ Крупные этикетки диапазонов (58x40 мм, без имени и QR)</span>
      <div style="display: flex; gap: 8px; flex-wrap: wrap;">
        <button class="btn" style="font-size: 12px; padding: 4px 10px;" onclick="toggleSelectAllLargeRanges()">Выбрать все</button>
        <button id="btnPrintSelectedLargeRanges" class="btn btn-primary" style="font-size: 12px; padding: 4px 12px; background: #0284c7; border-color: #0369a1;" onclick="printSelectedLargeRanges()">🖨️ Печать на Xprinter (58x40)</button>
        <button class="btn" style="font-size: 12px; padding: 4px 12px;" onclick="printLargeRangesBrowser()">📄 Печать в браузере</button>
      </div>
    </div>
    <div id="largeRangesGrid" class="large-ranges-grid">
      <div style="color: var(--text-muted); font-size: 13px;">Загрузка диапазонов...</div>
    </div>

    <div class="section-title">Журнал последних событий</div>
    <div class="history-card">
      <table class="log-table">
        <thead>
          <tr>
            <th>Время</th>
            <th>Событие</th>
            <th>Ячейка</th>
            <th>Штрихкод</th>
            <th>Детали</th>
          </tr>
        </thead>
        <tbody id="historyBody"></tbody>
      </table>
    </div>
  </div>

  <script>
    let collapsedGroups = new Set();
    try {
      const saved = localStorage.getItem('kgt_collapsed_groups');
      if (saved) {
        collapsedGroups = new Set(JSON.parse(saved));
      }
    } catch (e) {}

    function toggleGroup(groupId) {
      if (collapsedGroups.has(groupId)) {
        collapsedGroups.delete(groupId);
      } else {
        collapsedGroups.add(groupId);
      }
      try {
        localStorage.setItem('kgt_collapsed_groups', JSON.stringify(Array.from(collapsedGroups)));
      } catch (e) {}

      const content = document.getElementById('content_' + groupId);
      const header = document.getElementById('header_' + groupId);
      const btn = document.getElementById('btn_' + groupId);
      const arrow = document.getElementById('arrow_' + groupId);
      const isCollapsed = collapsedGroups.has(groupId);

      if (content) content.style.display = isCollapsed ? 'none' : '';
      if (header) header.classList.toggle('collapsed', isCollapsed);
      if (btn) btn.textContent = isCollapsed ? 'Развернуть' : 'Свернуть';
      if (arrow) arrow.textContent = isCollapsed ? '▶' : '▼';
    }

    async function loadStatus() {
      try {
        const res = await fetch('/api/v1/status');
        const data = await res.json();

        // Обновление состояния агента и активного диапазона
        const badge = document.getElementById('agentStateBadge');
        if (data.state === 'WAITING_KGT') {
          let rangeText = 'ВСЕ ЯЧЕЙКИ';
          if (data.active_range) {
            rangeText = data.active_range.name + ' (' + data.active_range.prefix + data.active_range.start + '..' + data.active_range.prefix + data.active_range.end + ')';
          }
          badge.textContent = '⚡ РЕЖИМ КГТ: ' + rangeText;
          badge.className = 'status-badge state-waiting';
        } else {
          badge.textContent = '● IDLE (ОЖИДАНИЕ ТРИГГЕРА)';
          badge.className = 'status-badge state-idle';
        }

        // Обновление счетчиков
        document.getElementById('freeCount').textContent = data.cells_free;
        document.getElementById('occupiedCount').textContent = data.cells_occupied;
        document.getElementById('printerStatus').textContent = data.printer_name + ' (' + data.printer_mode + ')';
        
        const authEl = document.getElementById('authStatus');
        if (data.has_auth) {
          authEl.textContent = 'Активна';
          authEl.style.color = '#22c55e';
        } else {
          authEl.textContent = 'Ожидание токена';
          authEl.style.color = '#f59e0b';
        }

        // Рендер ячеек с группировкой по диапазонам и сортировкой по возрастанию
        const container = document.getElementById('cellsGrid');
        container.innerHTML = '';

        // 1. Сортируем все ячейки по естественному возрастанию номеров
        const cells = (data.cells || []).slice();
        cells.sort((a, b) => {
          const numA = parseInt((a.name || '').replace(/\D+/g, ''), 10) || 0;
          const numB = parseInt((b.name || '').replace(/\D+/g, ''), 10) || 0;
          if (numA !== numB) return numA - numB;
          return (a.name || '').localeCompare(b.name || '', undefined, { numeric: true, sensitivity: 'base' });
        });

        // 2. Сортируем диапазоны: группа 1-19 (пол) строго ПЕРВАЯ, затем остальные по возрастанию start
        const ranges = (data.cell_ranges || []).slice().sort((a, b) => {
          const isAFloor = (a.start === 1 && a.end <= 20) || (a.name && a.name.toLowerCase().includes('пол'));
          const isBFloor = (b.start === 1 && b.end <= 20) || (b.name && b.name.toLowerCase().includes('пол'));
          if (isAFloor && !isBFloor) return -1;
          if (!isAFloor && isBFloor) return 1;
          return (a.start || 0) - (b.start || 0);
        });

        if (!ranges.length) {
          const grid = document.createElement('div');
          grid.className = 'cells-grid';
          cells.forEach(cell => grid.appendChild(createCellCard(cell)));
          container.appendChild(grid);
        } else {
          const usedCells = new Set();
          ranges.forEach(r => {
            const rangeCells = [];
            cells.forEach(c => {
              if (usedCells.has(c.name)) return;
              const num = parseInt((c.name || '').replace(/\D+/g, ''), 10) || 0;
              if (num >= r.start && num <= r.end) {
                usedCells.add(c.name);
                rangeCells.push(c);
              }
            });

            if (rangeCells.length > 0) {
              const groupId = 'group_' + (r.prefix || 'KGT_').replace(/\W/g, '') + '_' + r.start + '_' + r.end;
              const isFloor = (r.start === 1 && r.end <= 20) || (r.name && r.name.toLowerCase().includes('пол'));
              const isCollapsed = collapsedGroups.has(groupId);

              const groupDiv = document.createElement('div');
              groupDiv.className = 'cell-group' + (isFloor ? ' floor-group' : '');

              const freeInGroup = rangeCells.filter(c => c.status === 'free').length;
              const rangeTag = rangeCells[0].name + (rangeCells.length > 1 ? '..' + rangeCells[rangeCells.length - 1].name : '');

              groupDiv.innerHTML =
                '<div class="cell-group-header' + (isCollapsed ? ' collapsed' : '') + '" id="header_' + groupId + '" onclick="toggleGroup(\'' + groupId + '\')">' +
                  '<div class="cell-group-title">' +
                    '<span class="cell-group-toggle-arrow" id="arrow_' + groupId + '">' + (isCollapsed ? '▶' : '▼') + '</span>' +
                    '<span>📁 ' + r.name + '</span>' +
                    '<span class="cell-group-range-tag">' + rangeTag + '</span>' +
                  '</div>' +
                  '<div class="cell-group-header-right">' +
                    '<div class="cell-group-stats">' +
                      'Свободно: <b class="stat-free">' + freeInGroup + '</b> из ' + rangeCells.length +
                    '</div>' +
                    '<span class="cell-group-toggle-btn" id="btn_' + groupId + '">' + (isCollapsed ? 'Развернуть' : 'Свернуть') + '</span>' +
                  '</div>' +
                '</div>' +
                '<div class="cell-group-content" id="content_' + groupId + '" style="' + (isCollapsed ? 'display: none;' : '') + '">' +
                  '<div class="cells-grid" id="cells_' + groupId + '"></div>' +
                '</div>';

              const cellsContainer = groupDiv.querySelector('#cells_' + groupId);
              rangeCells.forEach(cell => cellsContainer.appendChild(createCellCard(cell)));

              container.appendChild(groupDiv);
            }
          });

          // Оставшиеся ячейки вне диапазонов (если есть)
          const remaining = cells.filter(c => !usedCells.has(c.name));
          if (remaining.length > 0) {
            const groupId = 'group_remaining';
            const isCollapsed = collapsedGroups.has(groupId);
            const groupDiv = document.createElement('div');
            groupDiv.className = 'cell-group';
            const freeInRem = remaining.filter(c => c.status === 'free').length;
            groupDiv.innerHTML =
              '<div class="cell-group-header' + (isCollapsed ? ' collapsed' : '') + '" id="header_' + groupId + '" onclick="toggleGroup(\'' + groupId + '\')">' +
                '<div class="cell-group-title">' +
                  '<span class="cell-group-toggle-arrow" id="arrow_' + groupId + '">' + (isCollapsed ? '▶' : '▼') + '</span>' +
                  '<span>📦 Прочие ячейки</span>' +
                '</div>' +
                '<div class="cell-group-header-right">' +
                  '<div class="cell-group-stats">' +
                    'Свободно: <b class="stat-free">' + freeInRem + '</b> из ' + remaining.length +
                  '</div>' +
                  '<span class="cell-group-toggle-btn" id="btn_' + groupId + '">' + (isCollapsed ? 'Развернуть' : 'Свернуть') + '</span>' +
                '</div>' +
              '</div>' +
              '<div class="cell-group-content" id="content_' + groupId + '" style="' + (isCollapsed ? 'display: none;' : '') + '">' +
                '<div class="cells-grid" id="cells_' + groupId + '"></div>' +
              '</div>';
            const cellsContainer = groupDiv.querySelector('#cells_' + groupId);
            remaining.forEach(cell => cellsContainer.appendChild(createCellCard(cell)));
            container.appendChild(groupDiv);
          }
        }

      } catch (e) {
        console.error('Ошибка загрузки статуса:', e);
      }
    }

    function createCellChip(cell) {
      const chip = document.createElement('div');
      const isFree = cell.status === 'free';
      chip.className = 'cell-chip ' + (isFree ? 'free' : 'occupied');
      chip.title = cell.name + ': ' + (isFree ? 'Свободна' : ('Занята' + (cell.item_barcode ? ' (' + cell.item_barcode + ')' : '')));
      let inner = '<span class="cell-chip-name">' + cell.name + '</span>' +
        '<span class="cell-chip-status">' + (isFree ? 'Свободна' : 'Занята') + '</span>';
      if (cell.item_barcode) {
        inner += '<span class="cell-chip-barcode" title="' + cell.item_barcode + '">' + cell.item_barcode + '</span>';
      }
      chip.innerHTML = inner;
      return chip;
    }

    function createCellCard(cell) {
      const div = document.createElement('div');
      const isFree = cell.status === 'free';
      div.className = 'cell-card ' + (isFree ? 'free' : 'occupied');
      let inner = '<div class="cell-name">' + cell.name + '</div>' +
        '<span class="cell-status-tag">' + (isFree ? 'Свободна' : 'Занята') + '</span>';
      if (cell.item_barcode) {
        inner += '<div class="cell-barcode" title="' + cell.item_barcode + '">' + cell.item_barcode + '</div>';
      }
      div.innerHTML = inner;
      return div;
    }

    async function loadHistory() {
      try {
        const res = await fetch('/api/v1/history');
        const list = await res.json();
        const tbody = document.getElementById('historyBody');
        tbody.innerHTML = '';
        (list || []).forEach(h => {
          const tr = document.createElement('tr');
          const timeStr = new Date(h.created_at).toLocaleTimeString();
          tr.innerHTML = '<td>' + timeStr + '</td>' +
            '<td><b>' + h.action + '</b></td>' +
            '<td>' + (h.cell_name || '—') + '</td>' +
            '<td><code>' + (h.item_barcode || '—') + '</code></td>' +
            '<td>' + (h.details || '') + '</td>';
          tbody.appendChild(tr);
        });
      } catch (e) {
        console.error(e);
      }
    }

    async function syncOzon() {
      const btn = document.getElementById('btnSyncOzon');
      btn.disabled = true;
      btn.textContent = '⏳ Синхронизация...';
      try {
        const res = await fetch('/api/v1/sync', { method: 'POST' });
        const data = await res.json();
        if (res.ok) {
          alert('✅ ' + data.message);
        } else {
          alert('❌ Ошибка: ' + (data.error || 'Сбой синхронизации'));
        }
      } catch (e) {
        alert('❌ Ошибка сети: ' + e.message);
      } finally {
        btn.disabled = false;
        btn.textContent = '🔄 Синхронизировать с Ozon';
        loadStatus();
        loadHistory();
      }
    }

    async function testPrint() {
      try {
        const res = await fetch('/api/v1/test-print', { method: 'POST' });
        const data = await res.json();
        if (res.ok) {
          alert('🖨️ ' + data.message);
        } else {
          alert('❌ Ошибка печати: ' + data.error);
        }
      } catch (e) {
        alert('❌ Ошибка сети: ' + e.message);
      }
    }

    let qrItems = [];

    async function loadQRCodes() {
      try {
        const res = await fetch('/api/v1/qr/list');
        const data = await res.json();
        qrItems = data.items || [];
        renderQRCodes();
      } catch (e) {
        console.error('Ошибка загрузки QR-кодов:', e);
      }
    }

    function renderQRCodes() {
      const grid = document.getElementById('qrGrid');
      if (!grid) return;
      grid.innerHTML = '';

      if (qrItems.length === 0) {
        grid.innerHTML = '<div style="color: var(--text-muted); padding: 10px;">Нет настроенных диапазонов</div>';
        return;
      }

      qrItems.forEach(item => {
        const card = document.createElement('div');
        card.className = 'qr-card selected';
        card.id = 'qrCard_' + item.id;

        card.innerHTML =
          '<input type="checkbox" class="qr-checkbox" id="qrCheck_' + item.id + '" checked onchange="toggleQRSelect(\'' + item.id + '\')">' +
          '<div class="qr-title">' + item.title + '</div>' +
          '<div class="qr-desc">' + item.description + '</div>' +
          '<img class="qr-img" src="' + item.image_data + '" alt="' + item.trigger_code + '" />' +
          '<div><span class="qr-code-text">' + item.trigger_code + '</span></div>' +
          '<button class="btn btn-qr-single" onclick="printSingleQR(\'' + item.id + '\')">🖨️ Печать на Xprinter</button>';
        grid.appendChild(card);
      });
    }

    function toggleQRSelect(id) {
      const chk = document.getElementById('qrCheck_' + id);
      const card = document.getElementById('qrCard_' + id);
      if (chk && card) {
        if (chk.checked) card.classList.add('selected');
        else card.classList.remove('selected');
      }
    }

    function toggleSelectAllQRs() {
      const checkboxes = document.querySelectorAll('.qr-checkbox');
      if (!checkboxes.length) return;
      const allChecked = Array.from(checkboxes).every(c => c.checked);
      checkboxes.forEach(c => {
        c.checked = !allChecked;
        const id = c.id.replace('qrCheck_', '');
        toggleQRSelect(id);
      });
    }

    async function printSelectedQRs() {
      const selected = [];
      qrItems.forEach(item => {
        const chk = document.getElementById('qrCheck_' + item.id);
        if (chk && chk.checked) {
          selected.push(item.id);
        }
      });

      if (selected.length === 0) {
        alert('Выберите хотя бы один диапазон для печати!');
        return;
      }

      const btn = document.getElementById('btnPrintSelectedQRs');
      if (btn) {
        btn.disabled = true;
        btn.textContent = '⏳ Печать...';
      }

      try {
        const res = await fetch('/api/v1/qr/print', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ ranges: selected })
        });
        const data = await res.json();
        if (res.ok) {
          alert('✅ ' + data.message);
        } else {
          alert('❌ Ошибка печати: ' + (data.error || 'Сбой'));
        }
      } catch (e) {
        alert('❌ Ошибка сети: ' + e.message);
      } finally {
        if (btn) {
          btn.disabled = false;
          btn.textContent = '🖨️ Печать на Xprinter (58x40)';
        }
        loadHistory();
      }
    }

    async function printSingleQR(id) {
      try {
        const res = await fetch('/api/v1/qr/print', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ ranges: [id] })
        });
        const data = await res.json();
        if (res.ok) {
          alert('✅ ' + data.message);
        } else {
          alert('❌ Ошибка печати: ' + (data.error || 'Сбой'));
        }
      } catch (e) {
        alert('❌ Ошибка сети: ' + e.message);
      }
    }

    function printA4Sheet() {
      document.body.classList.add('print-qr-only');
      document.body.classList.remove('print-large-ranges-only');
      qrItems.forEach(item => {
        const chk = document.getElementById('qrCheck_' + item.id);
        const card = document.getElementById('qrCard_' + item.id);
        if (chk && card) {
          if (!chk.checked) card.classList.add('unselected-for-print');
          else card.classList.remove('unselected-for-print');
        }
      });
      window.print();
    }

    let largeRangeItems = [];

    async function loadLargeRanges() {
      try {
        const res = await fetch('/api/v1/ranges/large-list');
        const data = await res.json();
        largeRangeItems = data.items || [];
        renderLargeRanges();
      } catch (e) {
        console.error('Ошибка загрузки диапазонов:', e);
      }
    }

    function renderLargeRanges() {
      const grid = document.getElementById('largeRangesGrid');
      if (!grid) return;
      grid.innerHTML = '';

      if (largeRangeItems.length === 0) {
        grid.innerHTML = '<div style="color: var(--text-muted); padding: 10px;">Нет настроенных диапазонов</div>';
        return;
      }

      largeRangeItems.forEach(item => {
        const card = document.createElement('div');
        card.className = 'large-range-card selected';
        card.id = 'largeRangeCard_' + item.id;

        card.innerHTML =
          '<input type="checkbox" class="large-range-checkbox" id="largeRangeCheck_' + item.id + '" checked onchange="toggleLargeRangeSelect(\'' + item.id + '\')">' +
          '<div class="qr-title">Диапазон ' + item.range_text + '</div>' +
          '<div class="qr-desc">58x40 мм • КГТ • без QR</div>' +
          '<img class="range-label-img" src="' + item.image_data + '" alt="' + item.range_text + '" />' +
          '<button class="btn btn-qr-single" onclick="printSingleLargeRange(\'' + item.id + '\')">🖨️ Печать на Xprinter</button>';
        grid.appendChild(card);
      });
    }

    function toggleLargeRangeSelect(id) {
      const chk = document.getElementById('largeRangeCheck_' + id);
      const card = document.getElementById('largeRangeCard_' + id);
      if (chk && card) {
        if (chk.checked) card.classList.add('selected');
        else card.classList.remove('selected');
      }
    }

    function toggleSelectAllLargeRanges() {
      const checkboxes = document.querySelectorAll('.large-range-checkbox');
      if (!checkboxes.length) return;
      const allChecked = Array.from(checkboxes).every(c => c.checked);
      checkboxes.forEach(c => {
        c.checked = !allChecked;
        const id = c.id.replace('largeRangeCheck_', '');
        toggleLargeRangeSelect(id);
      });
    }

    async function printRangesLarge(all) {
      const btn = document.getElementById('btnPrintAllRangesQuick');
      if (btn) {
        btn.disabled = true;
        btn.textContent = '⏳ Печать...';
      }

      try {
        const res = await fetch('/api/v1/ranges/print-large', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ all: true })
        });
        const data = await res.json();
        if (res.ok) {
          alert('✅ ' + data.message);
        } else {
          alert('❌ Ошибка печати: ' + (data.error || 'Сбой'));
        }
      } catch (e) {
        alert('❌ Ошибка сети: ' + e.message);
      } finally {
        if (btn) {
          btn.disabled = false;
          btn.textContent = '🏷️ Печать всех диапазонов крупно (58x40)';
        }
        loadHistory();
      }
    }

    async function printSelectedLargeRanges() {
      const selected = [];
      largeRangeItems.forEach(item => {
        const chk = document.getElementById('largeRangeCheck_' + item.id);
        if (chk && chk.checked) {
          selected.push(item.id);
        }
      });

      if (selected.length === 0) {
        alert('Выберите хотя бы один диапазон для печати!');
        return;
      }

      const btn = document.getElementById('btnPrintSelectedLargeRanges');
      if (btn) {
        btn.disabled = true;
        btn.textContent = '⏳ Печать...';
      }

      try {
        const res = await fetch('/api/v1/ranges/print-large', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ ranges: selected })
        });
        const data = await res.json();
        if (res.ok) {
          alert('✅ ' + data.message);
        } else {
          alert('❌ Ошибка печати: ' + (data.error || 'Сбой'));
        }
      } catch (e) {
        alert('❌ Ошибка сети: ' + e.message);
      } finally {
        if (btn) {
          btn.disabled = false;
          btn.textContent = '🖨️ Печать на Xprinter (58x40)';
        }
        loadHistory();
      }
    }

    async function printSingleLargeRange(id) {
      try {
        const res = await fetch('/api/v1/ranges/print-large', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ ranges: [id] })
        });
        const data = await res.json();
        if (res.ok) {
          alert('✅ ' + data.message);
        } else {
          alert('❌ Ошибка печати: ' + (data.error || 'Сбой'));
        }
      } catch (e) {
        alert('❌ Ошибка сети: ' + e.message);
      }
    }

    function printLargeRangesBrowser() {
      document.body.classList.add('print-large-ranges-only');
      document.body.classList.remove('print-qr-only');
      largeRangeItems.forEach(item => {
        const chk = document.getElementById('largeRangeCheck_' + item.id);
        const card = document.getElementById('largeRangeCard_' + item.id);
        if (chk && card) {
          if (!chk.checked) card.classList.add('unselected-for-print');
          else card.classList.remove('unselected-for-print');
        }
      });
      window.print();
    }

    setInterval(() => {
      loadStatus();
      loadHistory();
    }, 2000);

    loadStatus();
    loadHistory();
    loadQRCodes();
    loadLargeRanges();
  </script>
</body>
</html>`
