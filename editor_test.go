package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGenerateCustomImageTSPL(t *testing.T) {
	pm := NewPrinterManager("TestPrinter", "mock", LabelConfig{
		WidthMM:   58,
		HeightMM:  40,
		GapMM:     2,
		Direction: 1,
		Codepage:  "1251",
	})

	// Создаем 40x30 мм изображение (320x240 px) с черным верхним левым пикселем
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			img.Set(x, y, color.White)
		}
	}
	img.Set(0, 0, color.Black)

	tspl := pm.GenerateCustomImageTSPL(img, 40, 30, 3)
	s := string(tspl)

	if !strings.Contains(s, "SIZE 40 mm, 30 mm\r\n") {
		t.Fatalf("expected SIZE 40 mm, 30 mm in TSPL output")
	}
	if !strings.Contains(s, "BITMAP 0,0,40,240,1,") {
		t.Fatalf("expected BITMAP 0,0,40,240,1, header in TSPL output")
	}
	if !strings.Contains(s, "PRINT 3,1\r\n") {
		t.Fatalf("expected PRINT 3,1 in TSPL output")
	}

	// Проверяем первый байт растра: бит 7 должен быть 0 (черный пиксель 0,0), остальные 1 -> 0x7F
	marker := []byte("BITMAP 0,0,40,240,1,")
	idx := bytes.Index(tspl, marker)
	if idx < 0 {
		t.Fatalf("BITMAP marker not found")
	}
	firstByte := tspl[idx+len(marker)]
	if firstByte != 0x7F {
		t.Fatalf("expected first bitmap byte 0x7F for black (0,0) pixel, got 0x%02X", firstByte)
	}
}

func TestHandleStickerEditorAndPrint(t *testing.T) {
	pm := NewPrinterManager("MockPrinter", "mock", LabelConfig{
		WidthMM:   58,
		HeightMM:  40,
		GapMM:     2,
		Direction: 1,
	})
	sm := &ServerManager{printer: pm}

	// 1. Проверяем GET /editor
	reqGet := httptest.NewRequest(http.MethodGet, "/editor", nil)
	recGet := httptest.NewRecorder()
	sm.handleStickerEditor(recGet, reqGet)
	if recGet.Code != http.StatusOK {
		t.Fatalf("GET /editor status = %d, want 200", recGet.Code)
	}
	body := recGet.Body.String()
	if !strings.Contains(body, "stickerCanvas") || !strings.Contains(body, "/api/v1/sticker/print") {
		t.Fatalf("GET /editor missing expected editor markup")
	}

	// 2. Проверяем POST /api/v1/sticker/print с валидным PNG
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	img.Set(1, 1, color.Black)
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("png encode failed: %v", err)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBuf.Bytes())

	payload, _ := json.Marshal(stickerPrintRequest{
		ImageBase64: dataURL,
		WidthMM:     40,
		HeightMM:    30,
		Copies:      2,
		PreviewText: "Тестовый стикер",
	})
	reqPost := httptest.NewRequest(http.MethodPost, "/api/v1/sticker/print", bytes.NewReader(payload))
	recPost := httptest.NewRecorder()
	sm.handleStickerPrint(recPost, reqPost)

	if recPost.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/sticker/print status = %d, body = %s", recPost.Code, recPost.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(recPost.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if resp["status"] != "ok" {
		t.Fatalf("expected status=ok, got %v", resp["status"])
	}

	// 3. Проверяем пустой запрос -> 400
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/sticker/print", strings.NewReader(`{}`))
	recBad := httptest.NewRecorder()
	sm.handleStickerPrint(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty image_base64, got %d", recBad.Code)
	}
}
