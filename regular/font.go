package regular

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var (
	fontOnce   sync.Once
	cachedFont *opentype.Font
	fontErr    error
)

// getArialFont возвращает распарсенный шрифт Arial из системы
func getArialFont() (*opentype.Font, error) {
	fontOnce.Do(func() {
		fontPaths := []string{
			"C:\\Windows\\Fonts\\arial.ttf",
			"C:\\Windows\\Fonts\\segoeui.ttf",
			"C:\\Windows\\Fonts\\tahoma.ttf",
		}
		for _, path := range fontPaths {
			if data, err := os.ReadFile(path); err == nil {
				cachedFont, fontErr = opentype.Parse(data)
				if fontErr == nil {
					return
				}
			}
		}
		if cachedFont == nil {
			fontErr = fmt.Errorf("не удалось найти системный шрифт Arial в C:\\Windows\\Fonts")
		}
	})
	return cachedFont, fontErr
}

// adultKeywords список ключевых слов для автоматического скрытия названий товаров для взрослых
var adultKeywords = []string{
	"для взрослых",
	"18+",
	"секс",
	"интим",
	"презерватив",
	"лубрикант",
	"смазка",
	"вибратор",
	"мастурбатор",
	"дилдо",
	"эротик",
	"эротическ",
	"adult",
	"intimate",
	"фаллоимитатор",
	"фалло",
	"вагина",
	"анал",
	"анальн",
	"бдсм",
	"bdsm",
	"возбужд",
	"эротич",
	"порно",
}

// IsAdultProduct проверяет, относится ли товар к категории 18+ / для взрослых
func IsAdultProduct(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return true // Если название пустое, скрываем
	}
	for _, kw := range adultKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// IsBarcodeLike проверяет, является ли строка штрихкодом, номером отправления или артикулом
// (например: "39162000-0159-1", "01046062...", "851429051739000", "ii18382135912")
func IsBarcodeLike(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return true
	}

	// Если есть кириллица или пробелы - это реальный человекочитаемый текст
	hasRussian := strings.ContainsAny(trimmed, "йцукенгшщзхъфывапролджэячсмитьбюЙЦУКЕНГШЩЗХЪФЫВАПРОЛДЖЭЯЧСМИТЬБЮ")
	hasSpaces := strings.Contains(trimmed, " ")

	if hasRussian || hasSpaces {
		// Исключаем триггеры типа "КГТ-20"
		upper := strings.ToUpper(trimmed)
		if strings.HasPrefix(upper, "КГТ") || strings.HasPrefix(upper, "KGT") {
			return true
		}
		return false
	}

	// Если нет пробелов и нет кириллицы - это точно технический код (ШК, артикул, DataMatrix)
	return true
}

// CleanItemName очищает название товара: отбрасывает штрихкоды, артикулы и товары 18+
func CleanItemName(name string, barcode string) string {
	s := strings.TrimSpace(name)
	if s == "" {
		return ""
	}

	// Если совпадает со штрихкодом
	if strings.EqualFold(s, strings.TrimSpace(barcode)) {
		return ""
	}

	// Если вместо названия передан штрихкод или технический идентификатор
	if IsBarcodeLike(s) {
		return ""
	}

	// Если это товар для взрослых (18+)
	if IsAdultProduct(s) {
		return ""
	}

	return s
}

// RenderRussianTextToTSPLBitmap рендерит русский текст шрифтом Arial в 1-битный растр TSPL BITMAP
func RenderRussianTextToTSPLBitmap(text string, startY int, maxWidthDots int) (result []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("ошибка рендеринга шрифта: %v", r)
			result = nil
		}
	}()

	parsedFont, err := getArialFont()
	if err != nil {
		return nil, err
	}

	cleanText := strings.TrimSpace(text)
	if cleanText == "" {
		return nil, nil
	}

	// Ограничиваем ширину 400 точек (50 байт) для 58 мм этикетки
	if maxWidthDots <= 0 {
		maxWidthDots = 400
	}
	widthBytes := maxWidthDots / 8

	face, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    10.5,
		DPI:     203, // 203 DPI для термопринтера 8 точек/мм
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}
	defer face.Close()

	// Разбиваем текст на 1 или 2 строки по рунам (а не по байтам!)
	runes := []rune(cleanText)
	line1 := string(runes)
	line2 := ""

	maxLine1 := 30
	maxLine2 := 32

	if len(runes) > maxLine1 {
		splitIdx := maxLine1
		// Ищем последний пробел в рунах
		for i := maxLine1 - 1; i >= 12; i-- {
			if runes[i] == ' ' {
				splitIdx = i
				break
			}
		}

		if splitIdx > len(runes) {
			splitIdx = len(runes)
		}

		line1 = strings.TrimSpace(string(runes[:splitIdx]))
		if splitIdx < len(runes) {
			rem := strings.TrimSpace(string(runes[splitIdx:]))
			remRunes := []rune(rem)
			if len(remRunes) > maxLine2 {
				rem = string(remRunes[:maxLine2])
			}
			line2 = rem
		}
	}

	lines := []string{line1}
	if line2 != "" {
		lines = append(lines, line2)
	}

	metrics := face.Metrics()
	lineHeight := (metrics.Ascent + metrics.Descent).Ceil()
	heightDots := lineHeight + 2

	var tsplBuf bytes.Buffer
	curY := startY

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		img := image.NewGray(image.Rect(0, 0, maxWidthDots, heightDots))
		draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

		d := &font.Drawer{
			Dst:  img,
			Src:  image.Black,
			Face: face,
			Dot:  fixed.P(0, metrics.Ascent.Ceil()),
		}
		d.DrawString(line)

		// Упаковываем в 1-битный TSPL растр: 1 = черный пиксель (печать), 0 = белый
		bmpData := make([]byte, widthBytes*heightDots)
		idx := 0
		for y := 0; y < heightDots; y++ {
			for bx := 0; bx < widthBytes; bx++ {
				var b byte
				for bit := 0; bit < 8; bit++ {
					x := bx*8 + bit
					if x < maxWidthDots {
						if img.GrayAt(x, y).Y < 128 {
							b |= (1 << (7 - bit))
						}
					}
				}
				bmpData[idx] = b
				idx++
			}
		}

		// TSPL команда BITMAP x, y, width_bytes, height_dots, mode, data
		tsplBuf.WriteString(fmt.Sprintf("BITMAP 30,%d,%d,%d,1,", curY, widthBytes, heightDots))
		tsplBuf.Write(bmpData)
		tsplBuf.WriteString("\r\n")

		curY += heightDots + 2
	}

	return tsplBuf.Bytes(), nil
}
