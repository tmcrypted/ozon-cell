package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"kgt-agent/regular"
)

func TestServerManager_RegularPrintEndpoint(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &Config{
		ServerPort: 8080,
		RegularParcels: regular.Config{
			Enabled:   true,
			AutoPrint: true,
			WidthMM:   58,
			HeightMM:  40,
			GapMM:     2,
			Direction: 1,
			Codepage:  "UTF-8",
		},
	}

	printer := NewPrinterManager("TestPrinter", "mock", LabelConfig{})
	voice := NewVoiceManager(false)
	regMgr := regular.NewManager(cfg.RegularParcels, printer, voice, db, nil)
	server := NewServerManager(cfg, db, nil, printer, nil, regMgr)

	reqBody := []byte(`{"shelf":"13-2","barcode":"52121763-0048-1","article_id":251421324232000}`)
	req, _ := http.NewRequest("POST", "/api/v1/regular/print", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	server.handleRegularPrint(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]interface{}
	_ = json.Unmarshal(rr.Body.Bytes(), &resp)

	if resp["shelf"] != "13" {
		t.Fatalf("Expected shelf '13', got: %v", resp["shelf"])
	}
}

func TestPrinter_GenerateQRCodeTSPL(t *testing.T) {
	printer := NewPrinterManager("TestPrinter", "mock", LabelConfig{
		WidthMM:   58,
		HeightMM:  40,
		GapMM:     2,
		Direction: 1,
	})

	tspl := string(printer.GenerateQRCodeTSPL("СРЕДНИЙ СПРАВА", "KGT_20_50"))

	if !bytes.Contains([]byte(tspl), []byte("SIZE 58 mm, 40 mm")) {
		t.Errorf("Expected TSPL to set SIZE 58 mm, 40 mm")
	}
	if !bytes.Contains([]byte(tspl), []byte("PRINT 1,1")) {
		t.Errorf("Expected TSPL to contain PRINT command, got: %s", tspl)
	}
	if !bytes.Contains([]byte(tspl), []byte("BITMAP 0,0,58,320,1,")) && !bytes.Contains([]byte(tspl), []byte("QRCODE")) {
		t.Errorf("Expected TSPL to contain BITMAP or QRCODE command, got: %s", tspl)
	}
}

func TestServerManager_QRCodeEndpoints(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &Config{
		ServerPort: 8080,
		CellRanges: []CellRangeConfig{
			{
				Name:         "KGT_1_19",
				Prefix:       "КГТ-",
				Start:        1,
				End:          19,
				TriggerCodes: []string{"KGT_1_19", "TRIGGER_KGT_1_19", "КГТ_1_19"},
			},
			{
				Name:         "KGT_20_40",
				Prefix:       "КГТ-",
				Start:        20,
				End:          40,
				TriggerCodes: []string{"KGT_20_40", "TRIGGER_KGT_20_40", "КГТ_20_40"},
			},
			{
				Name:         "KGT_60_80",
				Prefix:       "КГТ-",
				Start:        60,
				End:          80,
				TriggerCodes: []string{"KGT_60_80", "TRIGGER_KGT_60_80", "КГТ_60_80"},
			},
		},
		ExitTriggerCodes: []string{"EXIT_KGT_MODE", "KGT_EXIT"},
	}

	printer := NewPrinterManager("TestPrinter", "mock", LabelConfig{})
	server := NewServerManager(cfg, db, nil, printer, nil, nil)

	// 1. Проверка GetAvailableQRCodes (строго первое попадание в массиве слов)
	items := server.GetAvailableQRCodes()
	if len(items) != 4 {
		t.Fatalf("Expected 4 items (3 ranges + 1 exit), got %d", len(items))
	}

	if items[0].TriggerCode != "KGT_1_19" {
		t.Errorf("Expected first item trigger 'KGT_1_19', got %q", items[0].TriggerCode)
	}
	if items[1].TriggerCode != "KGT_20_40" {
		t.Errorf("Expected second item trigger 'KGT_20_40', got %q", items[1].TriggerCode)
	}
	if items[2].TriggerCode != "KGT_60_80" {
		t.Errorf("Expected third item trigger 'KGT_60_80', got %q", items[2].TriggerCode)
	}
	if items[3].TriggerCode != "EXIT_KGT_MODE" {
		t.Errorf("Expected exit trigger 'EXIT_KGT_MODE', got %q", items[3].TriggerCode)
	}

	for _, it := range items {
		if !bytes.HasPrefix([]byte(it.ImageData), []byte("data:image/png;base64,")) {
			t.Errorf("Item %s has invalid image data", it.Name)
		}
	}

	// 2. GET /api/v1/qr/list
	reqList, _ := http.NewRequest("GET", "/api/v1/qr/list", nil)
	rrList := httptest.NewRecorder()
	server.handleQRList(rrList, reqList)

	if rrList.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for qr/list, got %d", rrList.Code)
	}

	var listResp struct {
		Status string       `json:"status"`
		Items  []QRCodeItem `json:"items"`
	}
	_ = json.Unmarshal(rrList.Body.Bytes(), &listResp)
	if len(listResp.Items) != 4 {
		t.Fatalf("Expected 4 items in JSON, got %d", len(listResp.Items))
	}

	// 3. POST /api/v1/qr/print (выборочная печать одного диапазона)
	printBody := []byte(`{"ranges":["KGT_20_40"]}`)
	reqPrint, _ := http.NewRequest("POST", "/api/v1/qr/print", bytes.NewBuffer(printBody))
	reqPrint.Header.Set("Content-Type", "application/json")
	rrPrint := httptest.NewRecorder()
	server.handleQRPrint(rrPrint, reqPrint)

	if rrPrint.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for qr/print, got %d: %s", rrPrint.Code, rrPrint.Body.String())
	}

	var printResp struct {
		Status       string   `json:"status"`
		PrintedCount int      `json:"printed_count"`
		PrintedNames []string `json:"printed_names"`
	}
	_ = json.Unmarshal(rrPrint.Body.Bytes(), &printResp)
	if printResp.PrintedCount != 1 {
		t.Fatalf("Expected printed_count 1, got %d", printResp.PrintedCount)
	}
	if len(printResp.PrintedNames) != 1 || printResp.PrintedNames[0] != "KGT_20_40" {
		t.Fatalf("Expected printed name 'KGT_20_40', got %v", printResp.PrintedNames)
	}

	// 4. POST /api/v1/qr/print (печать всех диапазонов)
	printAllBody := []byte(`{"all":true}`)
	reqPrintAll, _ := http.NewRequest("POST", "/api/v1/qr/print", bytes.NewBuffer(printAllBody))
	reqPrintAll.Header.Set("Content-Type", "application/json")
	rrPrintAll := httptest.NewRecorder()
	server.handleQRPrint(rrPrintAll, reqPrintAll)

	if rrPrintAll.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for qr/print all, got %d", rrPrintAll.Code)
	}
	_ = json.Unmarshal(rrPrintAll.Body.Bytes(), &printResp)
	if printResp.PrintedCount != 4 {
		t.Fatalf("Expected printed_count 4, got %d", printResp.PrintedCount)
	}
}

func TestPrinter_GenerateLargeRangeTSPL(t *testing.T) {
	printer := NewPrinterManager("TestPrinter", "mock", LabelConfig{
		WidthMM:   58,
		HeightMM:  40,
		GapMM:     2,
		Direction: 1,
	})

	tspl := string(printer.GenerateLargeRangeTSPL("111-140"))

	if !bytes.Contains([]byte(tspl), []byte("SIZE 58 mm, 40 mm")) {
		t.Errorf("Expected TSPL to set SIZE 58 mm, 40 mm")
	}
	if !bytes.Contains([]byte(tspl), []byte("PRINT 1,1")) {
		t.Errorf("Expected TSPL to contain PRINT command, got: %s", tspl)
	}
	if !bytes.Contains([]byte(tspl), []byte("BITMAP 0,0,58,320,1,")) && !bytes.Contains([]byte(tspl), []byte("111-140")) {
		t.Errorf("Expected TSPL to contain BITMAP or 111-140 text, got: %s", tspl)
	}
}

func TestServerManager_LargeRangesEndpoints(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &Config{
		ServerPort: 8080,
		CellRanges: []CellRangeConfig{
			{
				Name:         "KGT_1_19",
				Prefix:       "КГТ-",
				Start:        1,
				End:          19,
				TriggerCodes: []string{"KGT_1_19"},
			},
			{
				Name:         "KGT_20_40",
				Prefix:       "КГТ-",
				Start:        20,
				End:          40,
				TriggerCodes: []string{"KGT_20_40"},
			},
			{
				Name:         "KGT_111_140",
				Prefix:       "КГТ-",
				Start:        111,
				End:          140,
				TriggerCodes: []string{"KGT_111_140"},
			},
		},
	}

	printer := NewPrinterManager("TestPrinter", "mock", LabelConfig{WidthMM: 58, HeightMM: 40})
	server := NewServerManager(cfg, db, nil, printer, nil, nil)

	// 1. Проверка GetLargeRangeItems
	items := server.GetLargeRangeItems()
	if len(items) != 3 {
		t.Fatalf("Expected 3 items, got %d", len(items))
	}
	if items[0].RangeText != "1-19" {
		t.Errorf("Expected first range '1-19', got %q", items[0].RangeText)
	}
	if items[1].RangeText != "20-40" {
		t.Errorf("Expected second range '20-40', got %q", items[1].RangeText)
	}
	if items[2].RangeText != "111-140" {
		t.Errorf("Expected third range '111-140', got %q", items[2].RangeText)
	}

	for _, it := range items {
		if !bytes.HasPrefix([]byte(it.ImageData), []byte("data:image/")) {
			t.Errorf("Item %s has invalid image data", it.RangeText)
		}
	}

	// 2. GET /api/v1/ranges/large-list
	reqList, _ := http.NewRequest("GET", "/api/v1/ranges/large-list", nil)
	rrList := httptest.NewRecorder()
	server.handleLargeRangesList(rrList, reqList)

	if rrList.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for ranges/large-list, got %d", rrList.Code)
	}

	var listResp struct {
		Status string           `json:"status"`
		Items  []LargeRangeItem `json:"items"`
	}
	_ = json.Unmarshal(rrList.Body.Bytes(), &listResp)
	if len(listResp.Items) != 3 {
		t.Fatalf("Expected 3 items in JSON, got %d", len(listResp.Items))
	}

	// 3. POST /api/v1/ranges/print-large (выборочная печать одного диапазона)
	printBody := []byte(`{"ranges":["111-140"]}`)
	reqPrint, _ := http.NewRequest("POST", "/api/v1/ranges/print-large", bytes.NewBuffer(printBody))
	reqPrint.Header.Set("Content-Type", "application/json")
	rrPrint := httptest.NewRecorder()
	server.handleLargeRangesPrint(rrPrint, reqPrint)

	if rrPrint.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for ranges/print-large, got %d: %s", rrPrint.Code, rrPrint.Body.String())
	}

	var printResp struct {
		Status        string   `json:"status"`
		PrintedCount  int      `json:"printed_count"`
		PrintedRanges []string `json:"printed_ranges"`
	}
	_ = json.Unmarshal(rrPrint.Body.Bytes(), &printResp)
	if printResp.PrintedCount != 1 {
		t.Fatalf("Expected printed_count 1, got %d", printResp.PrintedCount)
	}
	if len(printResp.PrintedRanges) != 1 || printResp.PrintedRanges[0] != "111-140" {
		t.Fatalf("Expected printed range '111-140', got %v", printResp.PrintedRanges)
	}

	// 4. POST /api/v1/ranges/print-large (печать всех диапазонов: all = true)
	printAllBody := []byte(`{"all":true}`)
	reqPrintAll, _ := http.NewRequest("POST", "/api/v1/ranges/print-large", bytes.NewBuffer(printAllBody))
	reqPrintAll.Header.Set("Content-Type", "application/json")
	rrPrintAll := httptest.NewRecorder()
	server.handleLargeRangesPrint(rrPrintAll, reqPrintAll)

	if rrPrintAll.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for ranges/print-large all, got %d", rrPrintAll.Code)
	}
	_ = json.Unmarshal(rrPrintAll.Body.Bytes(), &printResp)
	if printResp.PrintedCount != 3 {
		t.Fatalf("Expected printed_count 3, got %d", printResp.PrintedCount)
	}
}
