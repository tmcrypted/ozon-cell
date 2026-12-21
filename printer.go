package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/skip2/go-qrcode"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// LabelConfig параметры этикетки
type LabelConfig struct {
	WidthMM   int    `json:"width_mm"`
	HeightMM  int    `json:"height_mm"`
	GapMM     int    `json:"gap_mm"`
	Direction int    `json:"direction"`
	Codepage  string `json:"codepage"`
}

// PrinterManager управляет печатью этикеток
type PrinterManager struct {
	mu          sync.RWMutex
	printerName string
	mode        string
	config      LabelConfig
}

// NewPrinterManager создает новый экземпляр PrinterManager
func NewPrinterManager(printerName string, mode string, config LabelConfig) *PrinterManager {
	config = normalizeLabelConfig(config)

	return &PrinterManager{
		printerName: printerName,
		mode:        mode,
		config:      config,
	}
}

func normalizeLabelConfig(config LabelConfig) LabelConfig {
	if config.WidthMM <= 0 {
		config.WidthMM = 58
	}
	if config.HeightMM <= 0 {
		config.HeightMM = 40
	}
	if config.GapMM <= 0 {
		config.GapMM = 2
	}
	if config.Codepage == "" {
		config.Codepage = "1251"
	}
	return config
}

// isCompactLabel определяет компактный формат этикетки (например, 40x30 мм)
func isCompactLabel(cfg LabelConfig) bool {
	return cfg.WidthMM <= 45 || cfg.HeightMM <= 32
}

// labelDotsSize вычисляет размер холста в точках (203 DPI = 8 точек/мм, ширина кратна 8)
func labelDotsSize(cfg LabelConfig) (int, int) {
	cfg = normalizeLabelConfig(cfg)
	w := (cfg.WidthMM * 8) &^ 7
	if w < 160 {
		w = 160
	}
	h := cfg.HeightMM * 8
	if h < 120 {
		h = 120
	}
	return w, h
}

// UpdateConfig обновляет имя принтера, режим и параметры этикетки без перезапуска
func (pm *PrinterManager) UpdateConfig(printerName string, mode string, config LabelConfig) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if printerName != "" {
		pm.printerName = printerName
	}
	if mode != "" {
		pm.mode = mode
	}
	pm.config = normalizeLabelConfig(config)
	log.Printf("[Printer] Конфигурация обновлена: принтер='%s', режим='%s', этикетка=%dx%d мм",
		pm.printerName, pm.mode, pm.config.WidthMM, pm.config.HeightMM)
}

// GetLabelConfig возвращает текущие параметры этикетки
func (pm *PrinterManager) GetLabelConfig() LabelConfig {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.config
}

// GenerateTSPL формирует TSPL команды для этикетки КГТ (поддерживает 58x40 мм и 40x30 мм):
// Слева (на 50%): крупный номер ячейки с переносом строки ("KGT" + номер), дата без года ("DD.MM HH:MM") и текст ШК.
// Справа (на 50%): крупный квадратный 2D QR-код с номером отправления без описания товара.
func (pm *PrinterManager) GenerateTSPL(cellName string, barcode string) []byte {
	var buf bytes.Buffer
	cfg := pm.GetLabelConfig()

	shortDate := time.Now().Format("02.01 15:04")

	// Настройка страницы (например, 58x40 мм или 40x30 мм)
	buf.WriteString(fmt.Sprintf("SIZE %d mm, %d mm\r\n", cfg.WidthMM, cfg.HeightMM))
	buf.WriteString(fmt.Sprintf("GAP %d mm, 0 mm\r\n", cfg.GapMM))
	buf.WriteString(fmt.Sprintf("DIRECTION %d\r\n", cfg.Direction))
	buf.WriteString("CLS\r\n")

	// Установка кодовой страницы для кириллицы
	if cfg.Codepage == "UTF-8" {
		buf.WriteString("CODEPAGE UTF-8\r\n")
	} else {
		buf.WriteString("CODEPAGE 1251\r\n")
	}

	// Выделяем префикс и номер ячейки для переноса строки
	upper := strings.ToUpper(strings.TrimSpace(cellName))
	upper = strings.ReplaceAll(upper, "КГТ", "KGT")
	num := upper
	if strings.HasPrefix(upper, "KGT-") {
		num = strings.TrimPrefix(upper, "KGT-")
	} else if strings.HasPrefix(upper, "KGT") {
		num = strings.TrimPrefix(upper, "KGT")
		num = strings.TrimPrefix(num, "-")
	}
	num = transliterateToASCII(strings.TrimSpace(num))

	cleanBarcode := cleanBarcodeForPrint(barcode)

	if isCompactLabel(cfg) {
		// Компактная раскладка для этикеток 40x30 мм (320x240 точек при 203 DPI)
		// Левая колонка: x=10..158 (ширина 148 точек), QR справа: x=170..305 (зазор 12+ точек)
		// 1. Слева: заголовок "KGT" (3 * 32 = 96 точек)
		buf.WriteString("TEXT 10,12,\"5\",0,1,1,\"KGT\"\r\n")

		// 2. Слева: крупный номер ячейки с гарантией, что ширина <= 144 точек и не залезет на QR
		switch {
		case len(num) <= 2:
			// 2 * 64 = 128 точек (x=10..138)
			buf.WriteString(fmt.Sprintf("TEXT 10,66,\"5\",0,2,2,\"%s\"\r\n", num))
		case len(num) <= 4:
			// 4 * 32 = 128 точек, высота 96 (x=10..138)
			buf.WriteString(fmt.Sprintf("TEXT 10,66,\"5\",0,1,2,\"%s\"\r\n", num))
		case len(num) <= 6:
			// 6 * 24 = 144 точек (x=10..154)
			buf.WriteString(fmt.Sprintf("TEXT 10,78,\"4\",0,1,2,\"%s\"\r\n", num))
		default:
			shortNum := num
			if len(shortNum) > 9 {
				shortNum = shortNum[:9]
			}
			buf.WriteString(fmt.Sprintf("TEXT 10,88,\"3\",0,1,2,\"%s\"\r\n", shortNum))
		}

		// 3. Снизу (ниже QR-кода, y=176): дата и время без года ("DD.MM HH:MM")
		buf.WriteString(fmt.Sprintf("TEXT 10,176,\"2\",0,1,1,\"%s\"\r\n", shortDate))

		// 4. В самом низу на всю ширину (y=206): читаемый текст номера отправления
		if cleanBarcode != "" {
			buf.WriteString(fmt.Sprintf("TEXT 10,206,\"1\",0,1,1,\"%s\"\r\n", cleanBarcode))
		}

		// 5. Справа: квадратный QR-код без обрезки (x=170..305, y=14..150)
		if cleanBarcode != "" {
			qrCellWidth := 5
			if len(cleanBarcode) > 20 {
				qrCellWidth = 4
			}
			if len(cleanBarcode) > 35 {
				qrCellWidth = 3
			}
			buf.WriteString(fmt.Sprintf("QRCODE 170,14,M,%d,A,0,\"%s\"\r\n", qrCellWidth, cleanBarcode))
		}
	} else {
		// Стандартная раскладка 58x40 мм (464x320 точек при 203 DPI)
		// Левая колонка: x=20..220 (ширина 200 точек), QR справа: x=235..445
		// 1. Слева: заголовок "KGT" (шрифт 5, масштаб 2x)
		buf.WriteString("TEXT 20,20,\"5\",0,2,2,\"KGT\"\r\n")

		// 2. Слева: номер ячейки крупным шрифтом без наложения на QR
		switch {
		case len(num) <= 2:
			buf.WriteString(fmt.Sprintf("TEXT 20,110,\"5\",0,3,3,\"%s\"\r\n", num))
		case len(num) == 3:
			buf.WriteString(fmt.Sprintf("TEXT 20,115,\"5\",0,2,2,\"%s\"\r\n", num))
		case len(num) == 4:
			buf.WriteString(fmt.Sprintf("TEXT 20,120,\"4\",0,2,2,\"%s\"\r\n", num))
		default:
			shortNum := num
			if len(shortNum) > 8 {
				shortNum = shortNum[:8]
			}
			buf.WriteString(fmt.Sprintf("TEXT 20,125,\"4\",0,1,2,\"%s\"\r\n", shortNum))
		}

		// 3. Слева: дата и время без года ("DD.MM HH:MM")
		buf.WriteString(fmt.Sprintf("TEXT 20,230,\"2\",0,1,1,\"%s\"\r\n", shortDate))

		// 4. Слева: читаемый текст номера отправления внизу
		if len(cleanBarcode) > 16 {
			buf.WriteString(fmt.Sprintf("TEXT 20,265,\"1\",0,1,1,\"%s\"\r\n", cleanBarcode))
		} else if cleanBarcode != "" {
			buf.WriteString(fmt.Sprintf("TEXT 20,265,\"2\",0,1,1,\"%s\"\r\n", cleanBarcode))
		}

		// 5. Справа (на полстикера): крупный квадратный QR-код без обрезки по ширине
		if cleanBarcode != "" {
			qrCellWidth := 8
			if len(cleanBarcode) > 20 {
				qrCellWidth = 7
			}
			if len(cleanBarcode) > 35 {
				qrCellWidth = 6
			}
			buf.WriteString(fmt.Sprintf("QRCODE 235,45,M,%d,A,0,\"%s\"\r\n", qrCellWidth, cleanBarcode))
		}
	}

	// Завершение и печать 1 копии
	buf.WriteString("PRINT 1,1\r\n")

	return buf.Bytes()
}

// PrintCellLabel печатает этикетку с номером ячейки и штрихкодом
func (pm *PrinterManager) PrintCellLabel(cellName string, barcode string) error {
	tsplData := pm.GenerateTSPL(cellName, barcode)
	printerName := pm.GetPrinterName()
	mode := pm.GetMode()
	log.Printf("[Printer] Подготовка печати этикетки для ячейки %s (ШК: %s)", cellName, barcode)

	if mode == "mock" {
		log.Printf("[Printer:MOCK] Успешная эмуляция печати на %s:\n%s", printerName, string(tsplData))
		return nil
	}

	// Попытка прямой RAW печати через Win32 Spooler API
	err := pm.printRawWinspool(printerName, tsplData)
	if err != nil {
		log.Printf("[Printer] Ошибка winspool direct print: %v. Пробуем fallback...", err)

		// Fallback через PowerShell Out-Printer
		psErr := pm.printPowerShell(printerName, tsplData)
		if psErr != nil {
			return fmt.Errorf("ошибка печати (winspool: %v, powershell: %v)", err, psErr)
		}
	}

	log.Printf("[Printer] Этикетка для %s успешно отправлена в очередь печати %s", cellName, printerName)
	return nil
}

var (
	qrFontOnce   sync.Once
	cachedQRFont *opentype.Font
	qrFontErr    error
)

func getQRFont() (*opentype.Font, error) {
	qrFontOnce.Do(func() {
		paths := []string{
			"C:\\Windows\\Fonts\\arialbd.ttf",
			"C:\\Windows\\Fonts\\arial.ttf",
			"C:\\Windows\\Fonts\\segoeui.ttf",
			"C:\\Windows\\Fonts\\tahoma.ttf",
		}
		for _, p := range paths {
			if data, err := os.ReadFile(p); err == nil {
				cachedQRFont, qrFontErr = opentype.Parse(data)
				if qrFontErr == nil {
					return
				}
			}
		}
		if cachedQRFont == nil {
			qrFontErr = fmt.Errorf("шрифт Arial не найден в C:\\Windows\\Fonts")
		}
	})
	return cachedQRFont, qrFontErr
}

// GenerateQRCodeTSPL формирует TSPL команды для этикетки с QR-кодом диапазона (58x40 мм или 40x30 мм)
// Имя диапазона печатается сверху на русском языке, посередине крупный центрированный QR-код,
// снизу код триггера (например, KGT_20_50). Все элементы идеально выровнены по центру, отступы безопасны.
func (pm *PrinterManager) GenerateQRCodeTSPL(title string, triggerCode string) []byte {
	var buf bytes.Buffer
	cfg := pm.GetLabelConfig()
	width, height := labelDotsSize(cfg)
	widthBytes := width / 8
	compact := isCompactLabel(cfg)

	// Настройка страницы
	buf.WriteString(fmt.Sprintf("SIZE %d mm, %d mm\r\n", cfg.WidthMM, cfg.HeightMM))
	buf.WriteString(fmt.Sprintf("GAP %d mm, 0 mm\r\n", cfg.GapMM))
	buf.WriteString(fmt.Sprintf("DIRECTION %d\r\n", cfg.Direction))
	buf.WriteString("CLS\r\n")

	parsedFont, err := getQRFont()
	if err != nil || parsedFont == nil {
		// Fallback для окружений без TrueType шрифтов
		displayTitle := strings.ReplaceAll(title, "КГТ", "KGT")
		displayTitle = strings.ReplaceAll(displayTitle, "кгт", "KGT")
		if strings.Contains(displayTitle, "ВЫХОД") {
			displayTitle = "EXIT KGT MODE"
		}
		if compact {
			titleX := (width - len(displayTitle)*12) / 2
			if titleX < 8 {
				titleX = 8
			}
			buf.WriteString(fmt.Sprintf("TEXT %d,12,\"2\",0,1,1,\"%s\"\r\n", titleX, displayTitle))
			buf.WriteString(fmt.Sprintf("BAR 16,38,%d,2\r\n", width-32))
			buf.WriteString(fmt.Sprintf("QRCODE 98,48,M,5,A,0,\"%s\"\r\n", triggerCode))
			triggerX := (width - len(triggerCode)*12) / 2
			if triggerX < 8 {
				triggerX = 8
			}
			buf.WriteString(fmt.Sprintf("TEXT %d,195,\"2\",0,1,1,\"%s\"\r\n", triggerX, triggerCode))
		} else {
			titleX := (width - len(displayTitle)*18) / 2
			if titleX < 10 {
				titleX = 10
			}
			buf.WriteString(fmt.Sprintf("TEXT %d,20,\"4\",0,1,1,\"%s\"\r\n", titleX, displayTitle))
			buf.WriteString(fmt.Sprintf("BAR 20,52,%d,2\r\n", width-40))
			buf.WriteString(fmt.Sprintf("QRCODE 148,65,M,7,A,0,\"%s\"\r\n", triggerCode))
			triggerX := (width - len(triggerCode)*20) / 2
			if triggerX < 10 {
				triggerX = 10
			}
			buf.WriteString(fmt.Sprintf("TEXT %d,255,\"4\",0,1,1,\"%s\"\r\n", triggerX, triggerCode))
		}
		buf.WriteString("PRINT 1,1\r\n")
		return buf.Bytes()
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	// 1. Имя диапазона сверху
	titleFontSize := 13.0
	titleY := 52
	dividerY := 64
	dividerMargin := 25
	if compact {
		titleFontSize = 10.0
		if len([]rune(title)) > 14 {
			titleFontSize = 8.5
		}
		titleY = 34
		dividerY = 44
		dividerMargin = 16
	} else if len([]rune(title)) > 14 {
		titleFontSize = 11.0
	}

	faceTitle, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    titleFontSize,
		DPI:     203,
		Hinting: font.HintingFull,
	})
	if err == nil {
		defer faceTitle.Close()
		titleWidth := font.MeasureString(faceTitle, title).Ceil()
		titleX := (width - titleWidth) / 2
		if titleX < 8 {
			titleX = 8
		}

		dTitle := &font.Drawer{
			Dst:  img,
			Src:  image.Black,
			Face: faceTitle,
			Dot:  fixed.P(titleX, titleY),
		}
		dTitle.DrawString(title)
	}

	// 2. Линия-разделитель
	for x := dividerMargin; x < width-dividerMargin; x++ {
		img.Set(x, dividerY, color.Black)
		img.Set(x, dividerY+1, color.Black)
	}

	// 3. Большой QR-код по центру
	q, err := qrcode.New(triggerCode, qrcode.Medium)
	if err == nil {
		q.DisableBorder = true
		bm := q.Bitmap()
		numModules := len(bm)

		moduleSize := 8
		qrStartY := 74
		botFontSize := 15.0
		botOffset := 40

		if compact {
			maxQR := 132
			moduleSize = maxQR / numModules
			if moduleSize > 6 {
				moduleSize = 6
			}
			if moduleSize < 3 {
				moduleSize = 3
			}
			qrStartY = dividerY + 8
			botFontSize = 11.0
			if len(triggerCode) > 16 {
				botFontSize = 9.5
			}
			botOffset = 32
		}

		qrWidth := numModules * moduleSize
		qrStartX := (width - qrWidth) / 2

		for my := 0; my < numModules; my++ {
			for mx := 0; mx < numModules; mx++ {
				if bm[my][mx] {
					for dy := 0; dy < moduleSize; dy++ {
						for dx := 0; dx < moduleSize; dx++ {
							img.Set(qrStartX+mx*moduleSize+dx, qrStartY+my*moduleSize+dy, color.Black)
						}
					}
				}
			}
		}

		// 4. Текст триггера внизу под QR (например, "KGT_20_50")
		faceBottom, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
			Size:    botFontSize,
			DPI:     203,
			Hinting: font.HintingFull,
		})
		if err == nil {
			defer faceBottom.Close()
			botWidth := font.MeasureString(faceBottom, triggerCode).Ceil()
			botX := (width - botWidth) / 2
			if botX < 6 {
				botX = 6
			}
			botY := qrStartY + qrWidth + botOffset
			if botY > height-8 {
				botY = height - 8
			}

			dBot := &font.Drawer{
				Dst:  img,
				Src:  image.Black,
				Face: faceBottom,
				Dot:  fixed.P(botX, botY),
			}
			dBot.DrawString(triggerCode)
		}
	}

	// 5. Упаковка в 1-битный TSPL растр BITMAP
	// В TSPL: 0 = печать черной точки, 1 = белый фон (без печати)
	bmpData := make([]byte, widthBytes*height)
	for i := range bmpData {
		bmpData[i] = 0xFF // все белое по умолчанию
	}
	for y := 0; y < height; y++ {
		for bx := 0; bx < widthBytes; bx++ {
			for bit := 0; bit < 8; bit++ {
				x := bx*8 + bit
				if x < width {
					r, g, blk, _ := img.At(x, y).RGBA()
					luminance := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(blk)) / 256.0
					if luminance < 128 {
						// Черная точка -> сбрасываем бит в 0 (печать)
						bmpData[y*widthBytes+bx] &= ^(1 << (7 - bit))
					}
				}
			}
		}
	}

	buf.WriteString(fmt.Sprintf("BITMAP 0,0,%d,%d,1,", widthBytes, height))
	buf.Write(bmpData)
	buf.WriteString("\r\n")
	buf.WriteString("PRINT 1,1\r\n")

	return buf.Bytes()
}

// PrintQRCodeLabel печатает этикетку с QR-кодом для активации диапазона
func (pm *PrinterManager) PrintQRCodeLabel(title string, triggerCode string) error {
	tsplData := pm.GenerateQRCodeTSPL(title, triggerCode)
	printerName := pm.GetPrinterName()
	mode := pm.GetMode()
	log.Printf("[Printer] Подготовка печати QR-кода '%s' (код: %s)", title, triggerCode)

	if mode == "mock" {
		log.Printf("[Printer:MOCK] Успешная эмуляция печати QR-кода на %s:\n%s", printerName, string(tsplData))
		return nil
	}

	// Попытка прямой RAW печати через Win32 Spooler API
	err := pm.printRawWinspool(printerName, tsplData)
	if err != nil {
		log.Printf("[Printer] Ошибка winspool direct print QR: %v. Fallback PowerShell...", err)
		psErr := pm.printPowerShell(printerName, tsplData)
		if psErr != nil {
			return fmt.Errorf("ошибка печати QR (winspool: %v, powershell: %v)", err, psErr)
		}
	}

	log.Printf("[Printer] ✅ QR-код '%s' (%s) успешно отправлен на печать (%s)", title, triggerCode, printerName)
	return nil
}

// RenderLargeRangeImage отрисовывает крупную этикетку диапазона (58x40 мм, 464x320 px при 203 DPI)
func RenderLargeRangeImage(rangeText string) (*image.RGBA, error) {
	return RenderLargeRangeImageSized(rangeText, 58, 40)
}

// RenderLargeRangeImageSized отрисовывает крупную этикетку диапазона под заданный размер (мм, 203 DPI):
// сверху надпись "КГТ", снизу во весь стикер крупный номер диапазона (например, "111-140")
func RenderLargeRangeImageSized(rangeText string, widthMM, heightMM int) (*image.RGBA, error) {
	width, height := labelDotsSize(LabelConfig{WidthMM: widthMM, HeightMM: heightMM})

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	parsedFont, err := getQRFont()
	if err != nil || parsedFont == nil {
		return nil, fmt.Errorf("шрифт не найден: %v", err)
	}

	scaleX := float64(width) / 464.0
	scaleY := float64(height) / 320.0
	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}

	// 1. Надпись "КГТ" сверху
	titleSize := 26.0 * scale
	if titleSize < 14.0 {
		titleSize = 14.0
	}
	titleY := int(62.0 * scaleY)
	divY := int(76.0 * scaleY)
	divMargin := int(35.0 * scaleX)
	if divMargin < 12 {
		divMargin = 12
	}

	faceTitle, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    titleSize,
		DPI:     203,
		Hinting: font.HintingFull,
	})
	if err == nil {
		defer faceTitle.Close()
		title := "КГТ"
		titleWidth := font.MeasureString(faceTitle, title).Ceil()
		titleX := (width - titleWidth) / 2
		if titleX < 8 {
			titleX = 8
		}

		dTitle := &font.Drawer{
			Dst:  img,
			Src:  image.Black,
			Face: faceTitle,
			Dot:  fixed.P(titleX, titleY),
		}
		dTitle.DrawString(title)
	}

	// 2. Разделительная линия
	for x := divMargin; x < width-divMargin; x++ {
		img.Set(x, divY, color.Black)
		img.Set(x, divY+1, color.Black)
	}

	// 3. Подбор максимального размера шрифта для диапазона (например, "111-140")
	zoneTop := divY + 6
	zoneBottom := height - 8
	maxW := int(float64(width) * 0.90)
	maxH := int(float64(zoneBottom-zoneTop) * 0.80)

	var bestFace font.Face
	var bestMetrics font.Metrics
	var bestW int

	startSz := 68.0 * scale
	if startSz < 32.0 {
		startSz = 32.0
	}
	minSz := 16.0

	for sz := startSz; sz >= minSz; sz -= 2.0 {
		faceCandidate, fErr := opentype.NewFace(parsedFont, &opentype.FaceOptions{
			Size:    sz,
			DPI:     203,
			Hinting: font.HintingFull,
		})
		if fErr != nil {
			continue
		}
		w := font.MeasureString(faceCandidate, rangeText).Ceil()
		m := faceCandidate.Metrics()
		h := (m.Ascent + m.Descent).Ceil()

		if w <= maxW && h <= maxH || sz <= minSz {
			bestFace = faceCandidate
			bestMetrics = m
			bestW = w
			break
		}
		_ = faceCandidate.Close()
	}

	if bestFace != nil {
		defer bestFace.Close()
		rangeX := (width - bestW) / 2
		if rangeX < 8 {
			rangeX = 8
		}
		centerY := (zoneTop + zoneBottom) / 2
		baselineY := centerY + (bestMetrics.Ascent.Ceil()-bestMetrics.Descent.Ceil())/2

		dRange := &font.Drawer{
			Dst:  img,
			Src:  image.Black,
			Face: bestFace,
			Dot:  fixed.P(rangeX, baselineY),
		}
		dRange.DrawString(rangeText)
	}

	return img, nil
}

// GenerateLargeRangeTSPL формирует TSPL команды для крупной этикетки диапазона (58x40 мм или 40x30 мм)
// (сверху по-русски "КГТ", снизу во весь стикер крупный номер диапазона без имени и QR)
func (pm *PrinterManager) GenerateLargeRangeTSPL(rangeText string) []byte {
	var buf bytes.Buffer
	cfg := pm.GetLabelConfig()
	width, height := labelDotsSize(cfg)
	widthBytes := width / 8

	// Настройка страницы
	buf.WriteString(fmt.Sprintf("SIZE %d mm, %d mm\r\n", cfg.WidthMM, cfg.HeightMM))
	buf.WriteString(fmt.Sprintf("GAP %d mm, 0 mm\r\n", cfg.GapMM))
	buf.WriteString(fmt.Sprintf("DIRECTION %d\r\n", cfg.Direction))
	buf.WriteString("CLS\r\n")

	img, err := RenderLargeRangeImageSized(rangeText, cfg.WidthMM, cfg.HeightMM)
	if err != nil || img == nil {
		// Fallback для окружений без TrueType шрифтов
		if isCompactLabel(cfg) {
			buf.WriteString("TEXT 120,16,\"4\",0,1,1,\"KGT\"\r\n")
			buf.WriteString(fmt.Sprintf("BAR 20,56,%d,2\r\n", width-40))
			rangeX := (width - len(rangeText)*24) / 2
			if rangeX < 8 {
				rangeX = 8
			}
			buf.WriteString(fmt.Sprintf("TEXT %d,100,\"4\",0,2,2,\"%s\"\r\n", rangeX, rangeText))
		} else {
			buf.WriteString("TEXT 180,25,\"4\",0,1,1,\"KGT\"\r\n")
			buf.WriteString("BAR 30,75,404,2\r\n")
			rangeX := (464 - len(rangeText)*36) / 2
			if rangeX < 10 {
				rangeX = 10
			}
			buf.WriteString(fmt.Sprintf("TEXT %d,130,\"5\",0,2,2,\"%s\"\r\n", rangeX, rangeText))
		}
		buf.WriteString("PRINT 1,1\r\n")
		return buf.Bytes()
	}

	// Упаковка в 1-битный TSPL растр BITMAP
	// 0 = печать точки, 1 = белый фон
	bmpData := make([]byte, widthBytes*height)
	for i := range bmpData {
		bmpData[i] = 0xFF
	}
	for y := 0; y < height; y++ {
		for bx := 0; bx < widthBytes; bx++ {
			for bit := 0; bit < 8; bit++ {
				x := bx*8 + bit
				if x < width {
					r, g, blk, _ := img.At(x, y).RGBA()
					luminance := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(blk)) / 256.0
					if luminance < 128 {
						bmpData[y*widthBytes+bx] &= ^(1 << (7 - bit))
					}
				}
			}
		}
	}

	buf.WriteString(fmt.Sprintf("BITMAP 0,0,%d,%d,1,", widthBytes, height))
	buf.Write(bmpData)
	buf.WriteString("\r\n")
	buf.WriteString("PRINT 1,1\r\n")

	return buf.Bytes()
}

// PrintLargeRangeLabel печатает крупную этикетку диапазона
func (pm *PrinterManager) PrintLargeRangeLabel(rangeText string) error {
	tsplData := pm.GenerateLargeRangeTSPL(rangeText)
	printerName := pm.GetPrinterName()
	mode := pm.GetMode()
	log.Printf("[Printer] Подготовка печати крупной этикетки диапазона '%s'", rangeText)

	if mode == "mock" {
		log.Printf("[Printer:MOCK] Успешная эмуляция печати этикетки диапазона '%s' на %s:\n%s", rangeText, printerName, string(tsplData))
		return nil
	}

	// Попытка прямой RAW печати через Win32 Spooler API
	err := pm.printRawWinspool(printerName, tsplData)
	if err != nil {
		log.Printf("[Printer] Ошибка winspool direct print диапазона '%s': %v. Fallback PowerShell...", rangeText, err)
		psErr := pm.printPowerShell(printerName, tsplData)
		if psErr != nil {
			return fmt.Errorf("ошибка печати диапазона (winspool: %v, powershell: %v)", err, psErr)
		}
	}

	log.Printf("[Printer] ✅ Крупная этикетка диапазона '%s' успешно отправлена на печать (%s)", rangeText, printerName)
	return nil
}

// GenerateCustomImageTSPL формирует TSPL команды (1-битный BITMAP) из произвольного изображения стикера
func (pm *PrinterManager) GenerateCustomImageTSPL(img image.Image, widthMM, heightMM, copies int) []byte {
	cfg := pm.GetLabelConfig()
	if widthMM > 0 {
		if widthMM < 20 {
			widthMM = 20
		} else if widthMM > 120 {
			widthMM = 120
		}
		cfg.WidthMM = widthMM
	}
	if heightMM > 0 {
		if heightMM < 15 {
			heightMM = 15
		} else if heightMM > 200 {
			heightMM = 200
		}
		cfg.HeightMM = heightMM
	}
	if copies < 1 {
		copies = 1
	} else if copies > 50 {
		copies = 50
	}

	width, height := labelDotsSize(cfg)
	widthBytes := width / 8

	var buf bytes.Buffer
	buf.WriteString(fmt.Sprintf("SIZE %d mm, %d mm\r\n", cfg.WidthMM, cfg.HeightMM))
	buf.WriteString(fmt.Sprintf("GAP %d mm, 0 mm\r\n", cfg.GapMM))
	buf.WriteString(fmt.Sprintf("DIRECTION %d\r\n", cfg.Direction))
	buf.WriteString("CLS\r\n")

	bmpData := make([]byte, widthBytes*height)
	for i := range bmpData {
		bmpData[i] = 0xFF // белый фон по умолчанию (в TSPL 1 = белый, 0 = черный)
	}

	if img != nil {
		bounds := img.Bounds()
		srcW := bounds.Dx()
		srcH := bounds.Dy()
		if srcW > 0 && srcH > 0 {
			for y := 0; y < height; y++ {
				sy := bounds.Min.Y + (y*srcH)/height
				for bx := 0; bx < widthBytes; bx++ {
					for bit := 0; bit < 8; bit++ {
						x := bx*8 + bit
						if x < width {
							sx := bounds.Min.X + (x*srcW)/width
							r, g, blk, a := img.At(sx, sy).RGBA()
							// Композиция на белый фон с учетом альфа-канала
							alpha := float64(a) / 65535.0
							rr := (float64(r)/65535.0)*alpha + (1.0 - alpha)
							gg := (float64(g)/65535.0)*alpha + (1.0 - alpha)
							bb := (float64(blk)/65535.0)*alpha + (1.0 - alpha)
							luminance := (0.299*rr + 0.587*gg + 0.114*bb) * 255.0
							if luminance < 160 {
								bmpData[y*widthBytes+bx] &= ^(1 << (7 - bit))
							}
						}
					}
				}
			}
		}
	}

	buf.WriteString(fmt.Sprintf("BITMAP 0,0,%d,%d,1,", widthBytes, height))
	buf.Write(bmpData)
	buf.WriteString("\r\n")
	buf.WriteString(fmt.Sprintf("PRINT %d,1\r\n", copies))

	return buf.Bytes()
}

// PrintCustomImage печатает произвольный стикер из редактора на термопринтере
func (pm *PrinterManager) PrintCustomImage(img image.Image, widthMM, heightMM, copies int) error {
	if img == nil {
		return fmt.Errorf("пустое изображение стикера")
	}
	if copies < 1 {
		copies = 1
	} else if copies > 50 {
		copies = 50
	}

	tsplData := pm.GenerateCustomImageTSPL(img, widthMM, heightMM, copies)
	printerName := pm.GetPrinterName()
	mode := pm.GetMode()
	cfg := pm.GetLabelConfig()
	w := cfg.WidthMM
	h := cfg.HeightMM
	if widthMM > 0 {
		w = widthMM
	}
	if heightMM > 0 {
		h = heightMM
	}

	log.Printf("[Printer] Подготовка печати кастомного стикера %dx%d мм (копий: %d)", w, h, copies)

	if mode == "mock" {
		log.Printf("[Printer:MOCK] Успешная эмуляция печати кастомного стикера %dx%d мм (копий: %d) на %s (TSPL %d байт)",
			w, h, copies, printerName, len(tsplData))
		return nil
	}

	err := pm.printRawWinspool(printerName, tsplData)
	if err != nil {
		log.Printf("[Printer] Ошибка winspool direct print кастомного стикера: %v. Fallback PowerShell...", err)
		psErr := pm.printPowerShell(printerName, tsplData)
		if psErr != nil {
			return fmt.Errorf("ошибка печати стикера (winspool: %v, powershell: %v)", err, psErr)
		}
	}

	log.Printf("[Printer] ✅ Кастомный стикер %dx%d мм (копий: %d) успешно отправлен на печать (%s)", w, h, copies, printerName)
	return nil
}

// Win32 Spooler API структуры и вызовы
var (
	winspool             = syscall.NewLazyDLL("winspool.drv")
	procOpenPrinterW     = winspool.NewProc("OpenPrinterW")
	procStartDocPrinterW = winspool.NewProc("StartDocPrinterW")
	procStartPagePrinter = winspool.NewProc("StartPagePrinter")
	procWritePrinter     = winspool.NewProc("WritePrinter")
	procEndPagePrinter   = winspool.NewProc("EndPagePrinter")
	procEndDocPrinter    = winspool.NewProc("EndDocPrinter")
	procClosePrinter     = winspool.NewProc("ClosePrinter")
	procEnumPrintersW    = winspool.NewProc("EnumPrintersW")
)

const (
	printerEnumLocal       = 0x00000002
	printerEnumConnections = 0x00000004
	printerAttrWorkOffline = 0x00000400
	printerStatusOffline   = 0x00000080
)

// printerInfo2W соответствует Win32 структуре PRINTER_INFO_2W (одинаково работает на x86 и x64)
type printerInfo2W struct {
	ServerName         *uint16
	PrinterName        *uint16
	ShareName          *uint16
	PortName           *uint16
	DriverName         *uint16
	Comment            *uint16
	Location           *uint16
	DevMode            uintptr
	SepFile            *uint16
	PrintProcessor     *uint16
	Datatype           *uint16
	Parameters         *uint16
	SecurityDescriptor uintptr
	Attributes         uint32
	Priority           uint32
	DefaultPriority    uint32
	StartTime          uint32
	UntilTime          uint32
	Status             uint32
	Jobs               uint32
	AveragePPM         uint32
}

// SystemPrinterInfo описывает установленный в Windows принтер
type SystemPrinterInfo struct {
	Name        string `json:"name"`
	Port        string `json:"port"`
	Status      string `json:"status"`
	WorkOffline bool   `json:"work_offline"`
}

func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	var buf []uint16
	for i := uintptr(0); i < 1024; i++ {
		v := *(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + i*2))
		if v == 0 {
			break
		}
		buf = append(buf, v)
	}
	return syscall.UTF16ToString(buf)
}

// EnumWindowsPrinters возвращает список установленных принтеров напрямую через Win32 EnumPrintersW (работает на Windows 7/8/10/11 x86/x64 без PowerShell)
func EnumWindowsPrinters() []SystemPrinterInfo {
	flags := uintptr(printerEnumLocal | printerEnumConnections)
	var needed, returned uint32

	_, _, _ = procEnumPrintersW.Call(
		flags,
		0,
		2, // Level 2 = PRINTER_INFO_2W
		0,
		0,
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)
	if needed == 0 {
		return nil
	}

	buf := make([]byte, needed)
	r1, _, _ := procEnumPrintersW.Call(
		flags,
		0,
		2,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(needed),
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)
	if r1 == 0 || returned == 0 {
		return nil
	}

	elemSize := unsafe.Sizeof(printerInfo2W{})
	printers := make([]SystemPrinterInfo, 0, returned)
	for i := uint32(0); i < returned; i++ {
		info := (*printerInfo2W)(unsafe.Pointer(&buf[uintptr(i)*elemSize]))
		name := utf16PtrToString(info.PrinterName)
		if name == "" {
			continue
		}
		port := utf16PtrToString(info.PortName)
		offline := (info.Attributes&printerAttrWorkOffline) != 0 || (info.Status&printerStatusOffline) != 0
		status := "Normal"
		if offline {
			status = "Offline"
		}
		printers = append(printers, SystemPrinterInfo{
			Name:        name,
			Port:        port,
			Status:      status,
			WorkOffline: offline,
		})
	}
	return printers
}

type DOC_INFO_1 struct {
	DocName    *uint16
	OutputFile *uint16
	Datatype   *uint16
}

// GetPrinterName возвращает имя принтера
func (pm *PrinterManager) GetPrinterName() string {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.printerName
}

// GetMode возвращает режим работы ("winspool" или "mock")
func (pm *PrinterManager) GetMode() string {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.mode
}

// PrintRawWinspool экспортированный метод для RAW печати
func (pm *PrinterManager) PrintRawWinspool(printerName string, data []byte) error {
	return pm.printRawWinspool(printerName, data)
}

// printRawWinspool отправляет RAW байты напрямую в Windows Print Spooler
func (pm *PrinterManager) printRawWinspool(printerName string, data []byte) error {
	pPrinterName, err := syscall.UTF16PtrFromString(printerName)
	if err != nil {
		return err
	}

	var hPrinter syscall.Handle
	r1, _, errSys := procOpenPrinterW.Call(
		uintptr(unsafe.Pointer(pPrinterName)),
		uintptr(unsafe.Pointer(&hPrinter)),
		0,
	)
	if r1 == 0 {
		return fmt.Errorf("OpenPrinterW failed for '%s': %v", printerName, errSys)
	}
	defer procClosePrinter.Call(uintptr(hPrinter))

	pDocName, _ := syscall.UTF16PtrFromString("KGT_Label")
	pDataType, _ := syscall.UTF16PtrFromString("RAW")

	docInfo := DOC_INFO_1{
		DocName:    pDocName,
		OutputFile: nil,
		Datatype:   pDataType,
	}

	r1, _, errSys = procStartDocPrinterW.Call(
		uintptr(hPrinter),
		1,
		uintptr(unsafe.Pointer(&docInfo)),
	)
	if r1 == 0 {
		return fmt.Errorf("StartDocPrinterW failed: %v", errSys)
	}
	defer procEndDocPrinter.Call(uintptr(hPrinter))

	r1, _, errSys = procStartPagePrinter.Call(uintptr(hPrinter))
	if r1 == 0 {
		return fmt.Errorf("StartPagePrinter failed: %v", errSys)
	}
	defer procEndPagePrinter.Call(uintptr(hPrinter))

	var bytesWritten uint32
	r1, _, errSys = procWritePrinter.Call(
		uintptr(hPrinter),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		uintptr(unsafe.Pointer(&bytesWritten)),
	)
	if r1 == 0 || int(bytesWritten) != len(data) {
		return fmt.Errorf("WritePrinter failed (written %d/%d bytes): %v", bytesWritten, len(data), errSys)
	}

	return nil
}

// printPowerShell отправляет данные на печать через временный файл и Out-Printer
func (pm *PrinterManager) printPowerShell(printerName string, data []byte) error {
	tmpFile, err := os.CreateTemp("", "kgt_label_*.raw")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return err
	}
	tmpFile.Close()

	cmdStr := fmt.Sprintf("Get-Content -Path '%s' -Raw -Encoding Byte | Out-Printer -Name '%s'", tmpPath, printerName)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", cmdStr)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("powershell print failed: %w (output: %s)", err, string(out))
	}

	return nil
}

// cleanBarcodeForPrint оставляет только печатные символы ASCII (без кавычек и спецсимволов) с автотранслитерацией раскладки
func cleanBarcodeForPrint(s string) string {
	converted := ConvertRuLayoutToEn(s)
	var clean strings.Builder
	for _, r := range converted {
		if r >= 32 && r <= 126 && r != '"' {
			clean.WriteRune(r)
		}
	}
	return clean.String()
}

var tsplCyrillicMap = map[rune]string{
	'А': "A", 'Б': "B", 'В': "V", 'Г': "G", 'Д': "D", 'Е': "E", 'Ё': "E",
	'Ж': "ZH", 'З': "Z", 'И': "I", 'Й': "Y", 'К': "K", 'Л': "L", 'М': "M",
	'Н': "N", 'О': "O", 'П': "P", 'Р': "R", 'С': "S", 'Т': "T", 'У': "U",
	'Ф': "F", 'Х': "H", 'Ц': "TS", 'Ч': "CH", 'Ш': "SH", 'Щ': "SH",
	'Ъ': "", 'Ы': "Y", 'Ь': "", 'Э': "E", 'Ю': "YU", 'Я': "YA",
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sh",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

// transliterateToASCII переводит кириллицу в чистый ASCII для встроенных TSPL-шрифтов (без кракозябр)
func transliterateToASCII(s string) string {
	var b strings.Builder
	for _, r := range s {
		if lat, ok := tsplCyrillicMap[r]; ok {
			b.WriteString(lat)
		} else if r >= 32 && r <= 126 && r != '"' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// detectOnlinePrinter проверяет доступность preferred-принтера через Win32 EnumPrintersW (совместимо с Windows 7/8/10/11).
// Если он отсутствует или оффлайн, автоматически ищет подключенный онлайн термопринтер (Xprinter / XP- / TSC / Gprinter).
func detectOnlinePrinter(preferred string) string {
	printers := EnumWindowsPrinters()
	if len(printers) == 0 {
		return preferred
	}

	// 1. Если preferred найден и онлайн — оставляем его
	for _, p := range printers {
		if strings.EqualFold(strings.TrimSpace(p.Name), strings.TrimSpace(preferred)) && !p.WorkOffline {
			return p.Name
		}
	}

	// 2. Ищем любой онлайн-термопринтер (Xprinter / XP- / TSC / Gprinter / Label)
	keywords := []string{"xprinter", "xp-", "tsc", "gprinter", "label", "thermal"}
	for _, p := range printers {
		if p.WorkOffline {
			continue
		}
		lower := strings.ToLower(p.Name)
		for _, kw := range keywords {
			if strings.Contains(lower, kw) {
				return p.Name
			}
		}
	}

	return preferred
}
