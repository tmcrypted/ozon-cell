package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func setupTestDB(t *testing.T) (*DBManager, func()) {
	tmpFile, err := os.CreateTemp("", "kgt_test_*.db")
	if err != nil {
		t.Fatalf("Failed to create temp db: %v", err)
	}
	dbPath := tmpFile.Name()
	tmpFile.Close()

	cellRanges := []CellRangeConfig{
		{Name: "KGT_1_19", Prefix: "КГТ-", Start: 1, End: 19, TriggerCodes: []string{"KGT_1_19"}},
		{Name: "KGT_20_40", Prefix: "КГТ-", Start: 20, End: 40, TriggerCodes: []string{"KGT_20_40"}},
	}

	db, err := NewDBManager(dbPath, cellRanges)
	if err != nil {
		os.Remove(dbPath)
		t.Fatalf("Failed to init DBManager: %v", err)
	}

	cleanup := func() {
		db.Close()
		os.Remove(dbPath)
	}

	return db, cleanup
}

func TestDBManager_RangeSelection(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	range1 := &CellRangeConfig{Prefix: "КГТ-", Start: 1, End: 19}
	range2 := &CellRangeConfig{Prefix: "КГТ-", Start: 20, End: 40}

	// 1. Поиск свободной ячейки в диапазоне 20..40
	cell20, err := db.GetNextFreeCell(range2)
	if err != nil || cell20 == nil || cell20.Name != "КГТ-20" {
		t.Fatalf("Expected first free cell in range 20..40 to be КГТ-20, got %+v (err: %v)", cell20, err)
	}

	// 2. Поиск свободной ячейки в диапазоне 1..19
	cell1, err := db.GetNextFreeCell(range1)
	if err != nil || cell1 == nil || cell1.Name != "КГТ-1" {
		t.Fatalf("Expected first free cell in range 1..19 to be КГТ-1, got %+v (err: %v)", cell1, err)
	}

	// 3. Занимаем КГТ-20
	if err := db.MarkCellOccupied("КГТ-20", "OZON-999"); err != nil {
		t.Fatalf("MarkCellOccupied error: %v", err)
	}

	// 4. Следующая свободная в диапазоне 20..40 должна стать КГТ-21
	nextCell20, _ := db.GetNextFreeCell(range2)
	if nextCell20 == nil || nextCell20.Name != "КГТ-21" {
		t.Fatalf("Expected next free cell in range 20..40 to be КГТ-21, got %+v", nextCell20)
	}

	// 5. В диапазоне 1..19 первой свободной по-прежнему должна быть КГТ-1
	nextCell1, _ := db.GetNextFreeCell(range1)
	if nextCell1 == nil || nextCell1.Name != "КГТ-1" {
		t.Fatalf("Expected next free cell in range 1..19 to still be КГТ-1, got %+v", nextCell1)
	}
}

func TestOzonClient_Full3StepSequence(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	var resolveCalled, receiveCalled, putCalled bool

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/api2/address-storage/Movement/shelves":
			resp := map[string]interface{}{
				"shelves": []map[string]interface{}{
					{"id": 80820186, "address": "КГТ-1", "barcode": "80820186"},
					{"id": 80823477, "address": "КГТ-20", "barcode": "80823477"},
				},
			}
			_ = json.NewEncoder(w).Encode(resp)

		case "/api2/inbound/articles/resolve-v4":
			resolveCalled = true
			var req map[string]interface{}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req["barcode"] != "851428638099000" {
				http.Error(w, "invalid barcode", http.StatusBadRequest)
				return
			}
			resp := map[string]interface{}{
				"id":          851428638099000,
				"barcode":     "851428638099000",
				"label":       "48477573-0262-1",
				"articleType": "ArticlePosting",
			}
			_ = json.NewEncoder(w).Encode(resp)

		case "/api2/inbound/clearing/articles/receive":
			receiveCalled = true
			var req map[string]interface{}
			_ = json.NewDecoder(r.Body).Decode(&req)
			resp := map[string]interface{}{
				"state": map[string]interface{}{
					"articleId":    851428638099000,
					"articleName":  "48477573-0262-1",
					"articleState": "Taken",
					"success":      true,
				},
			}
			_ = json.NewEncoder(w).Encode(resp)

		case "/api2/address-storage/Movement/put/v2":
			putCalled = true
			var req map[string]interface{}
			_ = json.NewDecoder(r.Body).Decode(&req)
			resp := map[string]interface{}{
				"articlePositions": []map[string]interface{}{
					{
						"articleId": 851428638099000,
						"shelfId":   80823477,
					},
				},
			}
			_ = json.NewEncoder(w).Encode(resp)

		default:
			http.NotFound(w, r)
		}
	}))
	defer mockServer.Close()

	client := NewOzonClient(mockServer.URL, db)
	_ = client.UpdateAuth(&AuthData{BearerToken: "test_token"})

	// Вызываем 3-шаговую приемку
	_, err := client.PlaceItemInCell("КГТ-20", "851428638099000")
	if err != nil {
		t.Fatalf("PlaceItemInCell error: %v", err)
	}

	if !resolveCalled || !receiveCalled || !putCalled {
		t.Fatalf("Expected all 3 steps called: resolve=%v, receive=%v, put=%v", resolveCalled, receiveCalled, putCalled)
	}
}

func TestStateMachine_MultiRangeWorkflow(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &Config{
		ServerPort:  8080,
		PrinterName: "Xprinter XP-365B",
		PrinterMode: "mock",
		CellRanges: []CellRangeConfig{
			{Name: "KGT_1_19", Prefix: "КГТ-", Start: 1, End: 19, TriggerCodes: []string{"KGT_1_19"}},
			{Name: "KGT_20_40", Prefix: "КГТ-", Start: 20, End: 40, TriggerCodes: []string{"KGT_20_40"}},
		},
		ExitTriggerCodes: []string{"EXIT_KGT_MODE"},
		SoundEnabled:     false,
		OzonBaseURL:      "https://turbo-pvz.ozon.ru",
		LabelConfig:      LabelConfig{WidthMM: 58, HeightMM: 40, GapMM: 2, Codepage: "UTF-8"},
	}

	sound := NewSoundManager(false)
	voice := NewVoiceManager(false)
	printer := NewPrinterManager(cfg.PrinterName, "mock", cfg.LabelConfig)
	ozon := NewOzonClient(cfg.OzonBaseURL, db)
	hookMgr := NewKeyboardHookManager(cfg, db, printer, ozon, sound, voice)

	// 1. Сканируем QR диапазона в виде "kGT-20_40" (со сканера со сдвигом/дефисом)
	intercepted := hookMgr.ProcessScannedString("kGT-20_40")
	if !intercepted || hookMgr.GetState() != StateWaitingKGT {
		t.Fatalf("Expected kGT-20_40 normalized, intercepted, and state WAITING_KGT")
	}
	if hookMgr.GetActiveRange() == nil || hookMgr.GetActiveRange().Name != "KGT_20_40" {
		t.Fatalf("Expected active range KGT_20_40, got %+v", hookMgr.GetActiveRange())
	}

	// 2. Сканируем товар -> должна быть назначена КГТ-20
	intercepted = hookMgr.ProcessScannedString("OZON-ITEM-2001")
	if !intercepted || hookMgr.GetState() != StateIdle {
		t.Fatalf("Expected item scan intercepted and state returned to IDLE")
	}

	time.Sleep(30 * time.Millisecond)

	cell20, _ := db.GetCellByName("КГТ-20")
	if cell20.Status != "occupied" || cell20.ItemBarcode != "OZON-ITEM-2001" {
		t.Fatalf("Expected КГТ-20 to be occupied with OZON-ITEM-2001, got %+v", cell20)
	}

	// 3. Теперь сканируем QR диапазона в виде "кгт-1-19" (русская раскладка / дефисы)
	intercepted = hookMgr.ProcessScannedString("кгт-1-19")
	if !intercepted || hookMgr.GetState() != StateWaitingKGT {
		t.Fatalf("Expected кгт-1-19 normalized, intercepted, and state WAITING_KGT")
	}
	if hookMgr.GetActiveRange() == nil || hookMgr.GetActiveRange().Name != "KGT_1_19" {
		t.Fatalf("Expected active range KGT_1_19, got %+v", hookMgr.GetActiveRange())
	}

	// 4. Сканируем второй товар -> должна быть назначена ячейка КГТ-1 (из диапазона 1..19)
	intercepted = hookMgr.ProcessScannedString("OZON-ITEM-1001")
	if !intercepted || hookMgr.GetState() != StateIdle {
		t.Fatalf("Expected item scan intercepted and state returned to IDLE")
	}

	time.Sleep(30 * time.Millisecond)

	cell1, _ := db.GetCellByName("КГТ-1")
	if cell1.Status != "occupied" || cell1.ItemBarcode != "OZON-ITEM-1001" {
		t.Fatalf("Expected КГТ-1 to be occupied with OZON-ITEM-1001, got %+v", cell1)
	}
}

func TestOzonClient_SyncWarehouseRemains(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path == "/api2/address-storage/Movement/shelves" {
			resp := map[string]interface{}{
				"shelves": []map[string]interface{}{
					{"id": 80820186, "address": "КГТ-1", "barcode": "80820186"},
					{"id": 80823477, "address": "КГТ-20", "barcode": "80823477"},
				},
			}
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		if r.URL.Path == "/p-api/reports/WarehouseRemains/GetWarehouseRemains" {
			resp := map[string]interface{}{
				"remains": []map[string]interface{}{
					{
						"id":              "901919203221000",
						"articleType":     "GRPC_ARTICLE_TYPE_POSTING",
						"typeDescription": "Отправление",
						"stateName":       "Готово к выдаче",
						"label":           []string{"ii16339662173"},
						"itemName":        "Центробежная соковыжималка",
						"address":         "КГТ-20-1",
					},
				},
				"count": 1,
			}
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		http.NotFound(w, r)
	}))
	defer mockServer.Close()

	client := NewOzonClient(mockServer.URL, db)
	_ = client.UpdateAuth(&AuthData{BearerToken: "test_token"})

	if err := client.SyncWarehouseRemains(); err != nil {
		t.Fatalf("SyncWarehouseRemains error: %v", err)
	}

	cell20, _ := db.GetCellByName("КГТ-20")
	if cell20.Status != "occupied" || cell20.ItemBarcode != "ii16339662173" {
		t.Fatalf("Expected cell КГТ-20 to be occupied with ii16339662173 in SQLite, got: %+v", cell20)
	}

	cell1, _ := db.GetCellByName("КГТ-1")
	if cell1.Status != "free" {
		t.Fatalf("Expected cell КГТ-1 to be free, got: %+v", cell1)
	}
}

func TestOzonClient_ComplexDataMatrixBarcode(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	rawBarcode := "0104604049105939215rDD\"9\u001d93uME+"

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api2/inbound/articles/resolve-v4" {
			var payload map[string]interface{}
			_ = json.NewDecoder(r.Body).Decode(&payload)
			if payload["barcode"] == rawBarcode && payload["isArticlePositionRecommendationEnabled"] == true {
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"id":      "251421324232000",
					"label":   "52121763-0048-1",
					"barcode": rawBarcode,
				})
				return
			}
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}

		if r.URL.Path == "/api2/inbound/clearing/articles/receive" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"state": map[string]interface{}{"success": true}})
			return
		}

		if r.URL.Path == "/api2/address-storage/Movement/put/v2" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"articlePositions": []map[string]interface{}{
					{
						"articleId": 251421324232000,
						"shelfId":   80823477,
					},
				},
			})
			return
		}
	}))
	defer mockServer.Close()

	_ = db.BulkUpdateShelves([]OzonShelf{{ID: 80823477, Address: "КГТ-20"}})

	client := NewOzonClient(mockServer.URL, db)
	_ = client.UpdateAuth(&AuthData{BearerToken: "test_token"})

	resolved, err := client.PlaceItemInCell("КГТ-20", rawBarcode)
	if err != nil {
		t.Fatalf("Failed to resolve and place complex DataMatrix barcode: %v", err)
	}

	if resolved.ID != 251421324232000 || resolved.Label != "52121763-0048-1" {
		t.Fatalf("Unexpected resolved data: %+v", resolved)
	}
}

func TestRussianLayoutScans(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &Config{
		CellRanges: []CellRangeConfig{
			{Name: "KGT_20_40", Prefix: "КГТ-", Start: 20, End: 40, TriggerCodes: []string{"KGT_20_40"}},
		},
		TriggerCodes:     []string{"KGT_MODE"},
		ExitTriggerCodes: []string{"EXIT_KGT_MODE"},
		ContinuousScan:   false,
	}

	printer := NewPrinterManager("TestPrinter", "mock", LabelConfig{})
	ozon := NewOzonClient("http://mock", db)
	sound := NewSoundManager(false)
	voice := NewVoiceManager(false)

	hookMgr := NewKeyboardHookManager(cfg, db, printer, ozon, sound, voice)

	// Сканирование QR-кода KGT_20_40 в русской раскладке (ЛПЕ_20_40)
	intercepted := hookMgr.ProcessScannedString("ЛПЕ_20_40")
	if !intercepted {
		t.Fatalf("Expected ЛПЕ_20_40 to be intercepted")
	}

	if hookMgr.GetState() != StateWaitingKGT {
		t.Fatalf("Expected state StateWaitingKGT after ЛПЕ_20_40, got: %s", hookMgr.GetState())
	}

	activeRange := hookMgr.GetActiveRange()
	if activeRange == nil || activeRange.Name != "KGT_20_40" {
		t.Fatalf("Expected active range KGT_20_40, got: %+v", activeRange)
	}

	// Проверяем транслитерацию штрихкода в русской раскладке
	lat := ConvertRuLayoutToEn("шш18819879763")
	if lat != "ii18819879763" {
		t.Fatalf("Expected ii18819879763, got: %s", lat)
	}
}

func TestPutArticleToShelf_RejectionWhenEmpty(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api2/inbound/articles/resolve-v4" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": 111, "label": "test-pkg"})
			return
		}
		if r.URL.Path == "/api2/inbound/clearing/articles/receive" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"state": map[string]interface{}{"success": true}})
			return
		}
		if r.URL.Path == "/api2/address-storage/Movement/put/v2" {
			// Ozon возвращает HTTP 200, но пустой articlePositions (отклонение привязки)
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"articlePositions": []interface{}{}})
			return
		}
		http.NotFound(w, r)
	}))
	defer mockServer.Close()

	_ = db.BulkUpdateShelves([]OzonShelf{{ID: 80823477, Address: "КГТ-20"}})
	client := NewOzonClient(mockServer.URL, db)
	_ = client.UpdateAuth(&AuthData{BearerToken: "test_token"})

	_, err := client.PlaceItemInCell("КГТ-20", "test-pkg")
	if err == nil {
		t.Fatalf("Expected error when Ozon returns empty articlePositions, but got nil")
	}
	if !strings.Contains(err.Error(), "отклонил размещение") {
		t.Fatalf("Expected rejection error message, got: %v", err)
	}
}

func TestPrinter_GenerateTSPL_NewQRLayout(t *testing.T) {
	pm := NewPrinterManager("TestPrinter", "mock", LabelConfig{
		WidthMM:  58,
		HeightMM: 40,
		GapMM:    2,
	})

	tsplBytes := pm.GenerateTSPL("КГТ-85", "52121763-0048-1")
	tspl := string(tsplBytes)

	// Проверяем элементы нового согласованного макета
	if !strings.Contains(tspl, `"KGT"`) {
		t.Errorf("Expected TSPL to contain KGT header, got: %s", tspl)
	}
	if !strings.Contains(tspl, `"85"`) {
		t.Errorf("Expected TSPL to contain cell number 85, got: %s", tspl)
	}
	if !strings.Contains(tspl, "QRCODE 235,45,M,") {
		t.Errorf("Expected TSPL to contain QRCODE on right half, got: %s", tspl)
	}
	if !strings.Contains(tspl, `"52121763-0048-1"`) {
		t.Errorf("Expected TSPL to contain barcode, got: %s", tspl)
	}
	// Убеждаемся, что старый линейный штрихкод и описание удалены
	if strings.Contains(tspl, "BARCODE ") {
		t.Errorf("TSPL must NOT contain BARCODE command in new QR layout")
	}
}
