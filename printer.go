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
	printerName string
	mode        string
	config      LabelConfig
}

// NewPrinterManager создает новый экземпляр PrinterManager
func NewPrinterManager(printerName string, mode string, config LabelConfig) *PrinterManager {
	if config.WidthMM == 0 {
		config.WidthMM = 58
	}
	if config.HeightMM == 0 {
		config.HeightMM = 40
	}
	if config.GapMM == 0 {
		config.GapMM = 2
	}
	if config.Codepage == "" {
		config.Codepage = "1251"
	}

	return &PrinterManager{
		printerName: printerName,
		mode:        mode,
		config:      config,
	}
}

// GenerateTSPL формирует TSPL команды для этикетки 58x40 мм:
// Слева (на 50%): крупный номер ячейки с переносом строки ("KGT" + номер), дата без года ("DD.MM HH:MM") и текст ШК.
// Справа (на 50%): крупный квадратный 2D QR-код с номером отправления без описания товара.
func (pm *PrinterManager) GenerateTSPL(cellName string, barcode string) []byte {
	var buf bytes.Buffer

	shortDate := time.Now().Format("02.01 15:04")

	// Настройка страницы 58x40 мм
	buf.WriteString(fmt.Sprintf("SIZE %d mm, %d mm\r\n", pm.config.WidthMM, pm.config.HeightMM))
	buf.WriteString(fmt.Sprintf("GAP %d mm, 0 mm\r\n", pm.config.GapMM))
	buf.WriteString(fmt.Sprintf("DIRECTION %d\r\n", pm.config.Direction))
	buf.WriteString("CLS\r\n")

	// Установка кодовой страницы для кириллицы
	if pm.config.Codepage == "UTF-8" {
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
	num = strings.TrimSpace(num)

	// 1. Слева: заголовок "KGT" (шрифт 5, масштаб 2x)
	buf.WriteString("TEXT 20,20,\"5\",0,2,2,\"KGT\"\r\n")

	// 2. Слева: номер ячейки с переносом строки крупным шрифтом
	if len(num) <= 2 {
		buf.WriteString(fmt.Sprintf("TEXT 20,110,\"5\",0,3,3,\"%s\"\r\n", num))
	} else {
		buf.WriteString(fmt.Sprintf("TEXT 20,115,\"5\",0,2,2,\"%s\"\r\n", num))
	}

	// 3. Слева: дата и время без года ("DD.MM HH:MM")
	buf.WriteString(fmt.Sprintf("TEXT 20,230,\"2\",0,1,1,\"%s\"\r\n", shortDate))

	cleanBarcode := cleanBarcodeForPrint(barcode)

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

	// Завершение и печать 1 копии
	buf.WriteString("PRINT 1,1\r\n")

	return buf.Bytes()
}

// PrintCellLabel печатает этикетку с номером ячейки и штрихкодом
func (pm *PrinterManager) PrintCellLabel(cellName string, barcode string) error {
	tsplData := pm.GenerateTSPL(cellName, barcode)
	log.Printf("[Printer] Подготовка печати этикетки для ячейки %s (ШК: %s)", cellName, barcode)

	if pm.mode == "mock" {
		log.Printf("[Printer:MOCK] Успешная эмуляция печати на %s:\n%s", pm.printerName, string(tsplData))
		return nil
	}

	// Попытка прямой RAW печати через Win32 Spooler API
	err := pm.printRawWinspool(pm.printerName, tsplData)
	if err != nil {
		log.Printf("[Printer] Ошибка winspool direct print: %v. Пробуем fallback...", err)

		// Fallback через PowerShell Out-Printer
		psErr := pm.printPowerShell(pm.printerName, tsplData)
		if psErr != nil {
			return fmt.Errorf("ошибка печати (winspool: %v, powershell: %v)", err, psErr)
		}
	}

	log.Printf("[Printer] Этикетка для %s успешно отправлена в очередь печати %s", cellName, pm.printerName)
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

// GenerateQRCodeTSPL формирует TSPL команды для этикетки с QR-кодом диапазона (58x40 мм)
// Имя диапазона печатается сверху на русском языке, посередине крупный центрированный QR-код,
// снизу код триггера (например, KGT_20_50). Все элементы идеально выровнены по центру, отступы безопасны.
func (pm *PrinterManager) GenerateQRCodeTSPL(title string, triggerCode string) []byte {
	var buf bytes.Buffer

	// Настройка страницы 58x40 мм
	buf.WriteString(fmt.Sprintf("SIZE %d mm, %d mm\r\n", pm.config.WidthMM, pm.config.HeightMM))
	buf.WriteString(fmt.Sprintf("GAP %d mm, 0 mm\r\n", pm.config.GapMM))
	buf.WriteString(fmt.Sprintf("DIRECTION %d\r\n", pm.config.Direction))
	buf.WriteString("CLS\r\n")

	parsedFont, err := getQRFont()
	if err != nil || parsedFont == nil {
		// Fallback для окружений без TrueType шрифтов
		displayTitle := strings.ReplaceAll(title, "КГТ", "KGT")
		displayTitle = strings.ReplaceAll(displayTitle, "кгт", "KGT")
		if strings.Contains(displayTitle, "ВЫХОД") {
			displayTitle = "EXIT KGT MODE"
		}
		titleX := (464 - len(displayTitle)*18) / 2
		if titleX < 10 {
			titleX = 10
		}
		buf.WriteString(fmt.Sprintf("TEXT %d,20,\"4\",0,1,1,\"%s\"\r\n", titleX, displayTitle))
		buf.WriteString("BAR 20,52,424,2\r\n")
		buf.WriteString(fmt.Sprintf("QRCODE 148,65,M,7,A,0,\"%s\"\r\n", triggerCode))
		triggerX := (464 - len(triggerCode)*20) / 2
		if triggerX < 10 {
			triggerX = 10
		}
		buf.WriteString(fmt.Sprintf("TEXT %d,255,\"4\",0,1,1,\"%s\"\r\n", triggerX, triggerCode))
		buf.WriteString("PRINT 1,1\r\n")
		return buf.Bytes()
	}

	width := 464
	height := 320
	widthBytes := width / 8 // 58 байт

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	// 1. Имя диапазона (Arial Bold, 13 pt, при длинном названии 11 pt)
	titleFontSize := 13.0
	if len([]rune(title)) > 14 {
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
		if titleX < 10 {
			titleX = 10
		}
		titleY := 52

		dTitle := &font.Drawer{
			Dst:  img,
			Src:  image.Black,
			Face: faceTitle,
			Dot:  fixed.P(titleX, titleY),
		}
		dTitle.DrawString(title)
	}

	// 2. Линия-разделитель (Y = 64..65, отступ 25 точек по краям)
	for x := 25; x < width-25; x++ {
		img.Set(x, 64, color.Black)
		img.Set(x, 65, color.Black)
	}

	// 3. Большой QR-код по центру (168x168 точек при moduleSize=8)
	q, err := qrcode.New(triggerCode, qrcode.Medium)
	if err == nil {
		q.DisableBorder = true
		bm := q.Bitmap()
		numModules := len(bm)

		moduleSize := 8
		qrWidth := numModules * moduleSize
		qrStartX := (width - qrWidth) / 2
		qrStartY := 74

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

		// 4. Текст триггера внизу под QR (например, "KGT_20_50", 15 pt Bold)
		faceBottom, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
			Size:    15,
			DPI:     203,
			Hinting: font.HintingFull,
		})
		if err == nil {
			defer faceBottom.Close()
			botWidth := font.MeasureString(faceBottom, triggerCode).Ceil()
			botX := (width - botWidth) / 2
			botY := qrStartY + qrWidth + 40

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
	log.Printf("[Printer] Подготовка печати QR-кода '%s' (код: %s)", title, triggerCode)

	if pm.mode == "mock" {
		log.Printf("[Printer:MOCK] Успешная эмуляция печати QR-кода на %s:\n%s", pm.printerName, string(tsplData))
		return nil
	}

	// Попытка прямой RAW печати через Win32 Spooler API
	err := pm.printRawWinspool(pm.printerName, tsplData)
	if err != nil {
		log.Printf("[Printer] Ошибка winspool direct print QR: %v. Fallback PowerShell...", err)
		psErr := pm.printPowerShell(pm.printerName, tsplData)
		if psErr != nil {
			return fmt.Errorf("ошибка печати QR (winspool: %v, powershell: %v)", err, psErr)
		}
	}

	log.Printf("[Printer] ✅ QR-код '%s' (%s) успешно отправлен на печать (%s)", title, triggerCode, pm.printerName)
	return nil
}

// RenderLargeRangeImage отрисовывает крупную этикетку диапазона (464x320 px, 58x40 мм при 203 DPI):
// сверху надпись "КГТ", снизу во весь стикер крупный номер диапазона (например, "111-140")
func RenderLargeRangeImage(rangeText string) (*image.RGBA, error) {
	width := 464
	height := 320

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	parsedFont, err := getQRFont()
	if err != nil || parsedFont == nil {
		return nil, fmt.Errorf("шрифт не найден: %v", err)
	}

	// 1. Надпись "КГТ" сверху (Arial Bold, 26 pt)
	faceTitle, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    26,
		DPI:     203,
		Hinting: font.HintingFull,
	})
	if err == nil {
		defer faceTitle.Close()
		title := "КГТ"
		titleWidth := font.MeasureString(faceTitle, title).Ceil()
		titleX := (width - titleWidth) / 2
		if titleX < 10 {
			titleX = 10
		}
		titleY := 62

		dTitle := &font.Drawer{
			Dst:  img,
			Src:  image.Black,
			Face: faceTitle,
			Dot:  fixed.P(titleX, titleY),
		}
		dTitle.DrawString(title)
	}

	// 2. Разделительная линия (Y = 76..77, отступ 35 точек)
	for x := 35; x < width-35; x++ {
		img.Set(x, 76, color.Black)
		img.Set(x, 77, color.Black)
	}

	// 3. Подбор максимального размера шрифта для диапазона (например, "111-140")
	// Зона: Y=82..312 (высота 230 точек), макс. ширина 420 точек
	maxW := 420
	maxH := 180

	var bestFace font.Face
	var bestMetrics font.Metrics
	var bestW int

	for sz := 68.0; sz >= 22.0; sz -= 2.0 {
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

		if w <= maxW && h <= maxH || sz <= 22.0 {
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
		if rangeX < 10 {
			rangeX = 10
		}
		centerY := (82 + 312) / 2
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

// GenerateLargeRangeTSPL формирует TSPL команды для крупной этикетки диапазона 58x40 мм
// (сверху по-русски "КГТ", снизу во весь стикер крупный номер диапазона без имени и QR)
func (pm *PrinterManager) GenerateLargeRangeTSPL(rangeText string) []byte {
	var buf bytes.Buffer

	// Настройка страницы 58x40 мм
	buf.WriteString(fmt.Sprintf("SIZE %d mm, %d mm\r\n", pm.config.WidthMM, pm.config.HeightMM))
	buf.WriteString(fmt.Sprintf("GAP %d mm, 0 mm\r\n", pm.config.GapMM))
	buf.WriteString(fmt.Sprintf("DIRECTION %d\r\n", pm.config.Direction))
	buf.WriteString("CLS\r\n")

	img, err := RenderLargeRangeImage(rangeText)
	if err != nil || img == nil {
		// Fallback для окружений без TrueType шрифтов
		buf.WriteString("TEXT 180,25,\"4\",0,1,1,\"KGT\"\r\n")
		buf.WriteString("BAR 30,75,404,2\r\n")
		rangeX := (464 - len(rangeText)*36) / 2
		if rangeX < 10 {
			rangeX = 10
		}
		buf.WriteString(fmt.Sprintf("TEXT %d,130,\"5\",0,2,2,\"%s\"\r\n", rangeX, rangeText))
		buf.WriteString("PRINT 1,1\r\n")
		return buf.Bytes()
	}

	width := 464
	height := 320
	widthBytes := width / 8 // 58 байт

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

// PrintLargeRangeLabel печатает крупную этикетку диапазона (58x40 мм)
func (pm *PrinterManager) PrintLargeRangeLabel(rangeText string) error {
	tsplData := pm.GenerateLargeRangeTSPL(rangeText)
	log.Printf("[Printer] Подготовка печати крупной этикетки диапазона '%s'", rangeText)

	if pm.mode == "mock" {
		log.Printf("[Printer:MOCK] Успешная эмуляция печати этикетки диапазона '%s' на %s:\n%s", rangeText, pm.printerName, string(tsplData))
		return nil
	}

	// Попытка прямой RAW печати через Win32 Spooler API
	err := pm.printRawWinspool(pm.printerName, tsplData)
	if err != nil {
		log.Printf("[Printer] Ошибка winspool direct print диапазона '%s': %v. Fallback PowerShell...", rangeText, err)
		psErr := pm.printPowerShell(pm.printerName, tsplData)
		if psErr != nil {
			return fmt.Errorf("ошибка печати диапазона (winspool: %v, powershell: %v)", err, psErr)
		}
	}

	log.Printf("[Printer] ✅ Крупная этикетка диапазона '%s' успешно отправлена на печать (%s)", rangeText, pm.printerName)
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
)

type DOC_INFO_1 struct {
	DocName    *uint16
	OutputFile *uint16
	Datatype   *uint16
}

// GetPrinterName возвращает имя принтера
func (pm *PrinterManager) GetPrinterName() string {
	return pm.printerName
}

// GetMode возвращает режим работы ("winspool" или "mock")
func (pm *PrinterManager) GetMode() string {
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
