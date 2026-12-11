package regular

import (
	"strings"
	"testing"
)

type mockPrinter struct {
	lastData []byte
	mode     string
	name     string
}

func (m *mockPrinter) PrintRawWinspool(printerName string, data []byte) error {
	m.lastData = data
	return nil
}

func (m *mockPrinter) GetPrinterName() string {
	return m.name
}

func (m *mockPrinter) GetMode() string {
	return m.mode
}

type mockVoice struct {
	lastSpoken string
}

func (m *mockVoice) Speak(text string) {
	m.lastSpoken = text
}

type mockDB struct {
	actions []string
}

func (m *mockDB) LogHistory(action string, cellName string, itemBarcode string, details string) {
	m.actions = append(m.actions, action+":"+cellName+":"+itemBarcode)
}

func TestNormalizeShelfName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"1", "1"},
		{"13", "13"},
		{"13-1", "13"},
		{"15-3", "15"},
		{"2-2", "2"},
		{"КГТ-24", "КГТ-24"},
		{"KGT-20", "KGT-20"},
		{"", ""},
	}

	for _, tc := range tests {
		got := NormalizeShelfName(tc.input)
		if got != tc.expected {
			t.Errorf("NormalizeShelfName(%q) = %q; expected %q", tc.input, got, tc.expected)
		}
	}
}

func TestRegularManager_PrintShelfLabel(t *testing.T) {
	p := &mockPrinter{mode: "mock", name: "Xprinter XP-365B"}
	v := &mockVoice{}
	d := &mockDB{}

	cfg := Config{
		Enabled:      true,
		AutoPrint:    true,
		VoiceEnabled: true,
		WidthMM:      58,
		HeightMM:     40,
		GapMM:        2,
		Direction:    1,
		Codepage:     "UTF-8",
	}

	mgr := NewManager(cfg, p, v, d, nil)

	// 1. Обычная полка "13-2" -> должна стать "13", с названием товара
	err := mgr.PrintShelfLabel(PrintRequest{
		Shelf:     "13-2",
		Barcode:   "52121763-0048-1",
		ArticleID: 251421324232000,
		ItemName:  "Футболка мужская",
	})
	if err != nil {
		t.Fatalf("PrintShelfLabel error: %v", err)
	}

	if v.lastSpoken != "Полка 13" {
		t.Errorf("Expected voice 'Полка 13', got %q", v.lastSpoken)
	}

	tspl := string(mgr.GenerateTSPL("13-2", "52121763-0048-1", "Футболка мужская"))
	if !strings.Contains(tspl, `"13"`) {
		t.Errorf("Expected TSPL to contain \"13\", got: %s", tspl)
	}
	if !strings.Contains(tspl, `"52121763-0048-1"`) {
		t.Errorf("Expected TSPL to contain barcode, got: %s", tspl)
	}
	if !strings.Contains(tspl, "QRCODE 235,45,M,") {
		t.Errorf("Expected TSPL to contain QRCODE command, got: %s", tspl)
	}

	// Проверка фильтрации товаров 18+ (для взрослых)
	if !IsAdultProduct("Товары для взрослых 18+") {
		t.Errorf("Expected adult product to be detected")
	}
	if !IsAdultProduct("Интимный гель лубрикант") {
		t.Errorf("Expected adult product to be detected")
	}
	if IsAdultProduct("Футболка мужская хлопок") {
		t.Errorf("Regular product should NOT be detected as adult")
	}

	// 2. Дедупликация: повторный запрос в течение 2.5 сек не дублирует
	v.lastSpoken = ""
	err = mgr.PrintShelfLabel(PrintRequest{
		Shelf:     "13",
		Barcode:   "52121763-0048-1",
		ArticleID: 251421324232000,
	})
	if err != nil {
		t.Fatalf("PrintShelfLabel error on dedup: %v", err)
	}
	if v.lastSpoken != "" {
		t.Errorf("Expected deduplication to suppress second voice, but got %q", v.lastSpoken)
	}

	// 3. Пропуск КГТ адресов
	v.lastSpoken = ""
	err = mgr.PrintShelfLabel(PrintRequest{
		Shelf:     "КГТ-27",
		Barcode:   "OZON-9999",
		ArticleID: 1111,
	})
	if err != nil {
		t.Fatalf("PrintShelfLabel error on KGT: %v", err)
	}
	if v.lastSpoken != "" {
		t.Errorf("Expected KGT shelf to be skipped by regular manager, got %q", v.lastSpoken)
	}
}

func TestRegularManager_DisabledModule(t *testing.T) {
	p := &mockPrinter{mode: "mock"}
	cfg := Config{Enabled: false}
	mgr := NewManager(cfg, p, nil, nil, nil)

	err := mgr.PrintShelfLabel(PrintRequest{Shelf: "1", Barcode: "123"})
	if err == nil {
		t.Fatalf("Expected error when module is disabled")
	}

	mgr.SetEnabled(true)
	err = mgr.PrintShelfLabel(PrintRequest{Shelf: "1", Barcode: "123"})
	if err != nil {
		t.Fatalf("Expected success when enabled: %v", err)
	}
}

func TestRegularManager_ArticleIDFallback(t *testing.T) {
	p := &mockPrinter{mode: "winspool"}
	v := &mockVoice{}
	d := &mockDB{}
	cfg := Config{
		Enabled:      true,
		AutoPrint:    true,
		VoiceEnabled: true,
		WidthMM:      58,
		HeightMM:     40,
		GapMM:        2,
		Direction:    1,
		Codepage:     "UTF-8",
	}
	mgr := NewManager(cfg, p, v, d, nil)

	// Запрос на печать полки 50 с пустым штрихкодом, но известным ArticleID 251539313105000
	err := mgr.PrintShelfLabel(PrintRequest{
		Shelf:     "50",
		Barcode:   "",
		ArticleID: 251539313105000,
	})
	if err != nil {
		t.Fatalf("PrintShelfLabel returned error: %v", err)
	}

	tsplOutput := string(p.lastData)

	// TSPL ДОЛЖЕН содержать полку 50
	if !strings.Contains(tsplOutput, `"50"`) {
		t.Errorf("Expected TSPL to contain shelf '50', got:\n%s", tsplOutput)
	}

	// TSPL ДОЛЖЕН содержать точный номер ArticleID 251539313105000
	if !strings.Contains(tsplOutput, "251539313105000") {
		t.Errorf("Expected TSPL to contain ArticleID '251539313105000', got:\n%s", tsplOutput)
	}
}

func TestRegularManager_Label40x30AndUpdateConfig(t *testing.T) {
	p := &mockPrinter{mode: "winspool", name: "Xprinter XP-365B"}
	v := &mockVoice{}
	d := &mockDB{}
	cfg := Config{
		Enabled:      true,
		AutoPrint:    true,
		VoiceEnabled: false,
		WidthMM:      58,
		HeightMM:     40,
		GapMM:        2,
		Direction:    1,
		Codepage:     "UTF-8",
	}
	mgr := NewManager(cfg, p, v, d, nil)

	// Обновляем на лету до 40x30 мм
	cfg.WidthMM = 40
	cfg.HeightMM = 30
	mgr.UpdateConfig(cfg)

	tspl := string(mgr.GenerateTSPL("13-2", "52121763-0048-1", "Футболка"))
	if !strings.Contains(tspl, "SIZE 40 mm, 30 mm") {
		t.Errorf("Expected SIZE 40 mm, 30 mm, got:\n%s", tspl)
	}
	if !strings.Contains(tspl, `QRCODE 170,14,M,5,A,0,"52121763-0048-1"`) {
		t.Errorf("Expected compact QR coordinates for 40x30, got:\n%s", tspl)
	}
	if !strings.Contains(tspl, `TEXT 12,35,"5",0,2,2,"13"`) {
		t.Errorf("Expected compact shelf number for 40x30, got:\n%s", tspl)
	}
}
