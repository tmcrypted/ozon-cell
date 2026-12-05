package regular

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"
)

// PrinterInterface интерфейс для печати этикеток (совместим с PrinterManager)
type PrinterInterface interface {
	PrintRawWinspool(printerName string, data []byte) error
	GetPrinterName() string
	GetMode() string
}

// VoiceInterface интерфейс для голосового оповещения (совместим с VoiceManager)
type VoiceInterface interface {
	Speak(text string)
}

// DBInterface интерфейс для записи истории (совместим с DBManager)
// DBInterface интерфейс для записи истории (совместим с DBManager)
type DBInterface interface {
	LogHistory(action string, cellName string, itemBarcode string, details string)
}

// OzonInterface интерфейс для поиска информации о товаре в Ozon API
type OzonInterface interface {
	LookupItemDetails(barcode string, shelfID int64, shelfName string) (itemName string, postingNumber string, err error)
}

// Config настройки модуля обычных товаров
type Config struct {
	Enabled      bool   `json:"enabled"`
	AutoPrint    bool   `json:"auto_print"`
	VoiceEnabled bool   `json:"voice_enabled"`
	WidthMM      int    `json:"width_mm"`
	HeightMM     int    `json:"height_mm"`
	GapMM        int    `json:"gap_mm"`
	Direction    int    `json:"direction"`
	Codepage     string `json:"codepage"`
}

// PrintRequest запрос на печать обычной полки
type PrintRequest struct {
	Shelf     string `json:"shelf"`
	Barcode   string `json:"barcode"`
	ArticleID int64  `json:"article_id"`
	ShelfID   int64  `json:"shelf_id"`
	ItemName  string `json:"item_name"`
}

// Manager управляет обработкой и печатью обычных товаров
type Manager struct {
	cfg          Config
	printer      PrinterInterface
	voice        VoiceInterface
	db           DBInterface
	ozon         OzonInterface
	recentPrints map[string]time.Time
	mu           sync.RWMutex
}

// NewManager создает новый экземпляр менеджера обычных товаров
func NewManager(cfg Config, printer PrinterInterface, voice VoiceInterface, db DBInterface, ozon OzonInterface) *Manager {
	if cfg.WidthMM == 0 {
		cfg.WidthMM = 58
	}
	if cfg.HeightMM == 0 {
		cfg.HeightMM = 40
	}
	if cfg.GapMM == 0 {
		cfg.GapMM = 2
	}
	if cfg.Direction == 0 {
		cfg.Direction = 1
	}
	if cfg.Codepage == "" {
		cfg.Codepage = "UTF-8"
	}

	return &Manager{
		cfg:          cfg,
		printer:      printer,
		voice:        voice,
		db:           db,
		ozon:         ozon,
		recentPrints: make(map[string]time.Time),
	}
}

// NormalizeShelfName убирает суффиксы субячеек: "13-1" -> "13", "2-3" -> "2", "КГТ-5" не трогает
func NormalizeShelfName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}

	// Если это КГТ ячейка, оставляем без изменений
	upper := strings.ToUpper(s)
	if strings.HasPrefix(upper, "КГТ") || strings.HasPrefix(upper, "KGT") {
		return s
	}

	// Для обычных полок отрезаем суффикс субячейки/места (например: "13-1" -> "13", "2-3" -> "2")
	if idx := strings.Index(s, "-"); idx > 0 {
		base := strings.TrimSpace(s[:idx])
		if base != "" {
			return base
		}
	}

	return s
}

// IsKGTAddress проверяет, относится ли адрес к КГТ
func IsKGTAddress(address string) bool {
	upper := strings.ToUpper(strings.TrimSpace(address))
	return strings.HasPrefix(upper, "КГТ") || strings.HasPrefix(upper, "KGT")
}

var ruToEnLayoutMap = map[rune]rune{
	'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't', 'н': 'y', 'г': 'u', 'ш': 'i', 'щ': 'o', 'з': 'p', 'х': '[', 'ъ': ']',
	'ф': 'a', 'ы': 's', 'в': 'd', 'а': 'f', 'п': 'g', 'р': 'h', 'о': 'j', 'л': 'k', 'д': 'l', 'ж': ';', 'э': '\'',
	'я': 'z', 'ч': 'x', 'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n', 'ь': 'm', 'б': ',', 'ю': '.',
	'Й': 'Q', 'Ц': 'W', 'У': 'E', 'К': 'R', 'Е': 'T', 'Н': 'Y', 'Г': 'U', 'Ш': 'I', 'Щ': 'O', 'З': 'P', 'Х': '{', 'Ъ': '}',
	'Ф': 'A', 'Ы': 'S', 'В': 'D', 'А': 'F', 'П': 'G', 'Р': 'H', 'О': 'J', 'Л': 'K', 'Д': 'L', 'Ж': ':', 'Э': '"',
	'Я': 'Z', 'Ч': 'X', 'С': 'C', 'М': 'V', 'И': 'B', 'Т': 'N', 'Ь': 'M', 'Б': '<', 'Ю': '>',
}

// ConvertRuLayoutToEn переводит текст из русской раскладки в английскую (например, "шш18496597218" -> "ii18496597218")
func ConvertRuLayoutToEn(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if en, ok := ruToEnLayoutMap[r]; ok {
			b.WriteRune(en)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// CleanBarcodeForCode128 оставляет только печатные символы ASCII (без кавычек и спецсимволов) с автотранслитерацией раскладки
func CleanBarcodeForCode128(s string) string {
	converted := ConvertRuLayoutToEn(s)
	var clean strings.Builder
	for _, r := range converted {
		if r >= 32 && r <= 126 && r != '"' {
			clean.WriteRune(r)
		}
	}
	return clean.String()
}

// Карта транслитерации для гарантированной четкой печати названия товара без кракозябр
var cyrillicToLatinMap = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "yo",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
	'А': "A", 'Б': "B", 'В': "V", 'Г': "G", 'Д': "D", 'Е': "E", 'Ё': "Yo",
	'Ж': "Zh", 'З': "Z", 'И': "I", 'Й': "Y", 'К': "K", 'Л': "L", 'М': "M",
	'Н': "N", 'О': "O", 'П': "P", 'Р': "R", 'С': "S", 'Т': "T", 'У': "U",
	'Ф': "F", 'Х': "H", 'Ц': "Ts", 'Ч': "Ch", 'Ш': "Sh", 'Щ': "Sch",
	'Ъ': "", 'Ы': "Y", 'Ь': "", 'Э': "E", 'Ю': "Yu", 'Я': "Ya",
}

// Utf8ToCp1251 преобразует UTF-8 строку в байты Windows-1251 для прямой печати кириллицы на термопринтере
func Utf8ToCp1251(s string) []byte {
	res := make([]byte, 0, len(s))
	for _, r := range s {
		if r >= 0x0410 && r <= 0x042F { // А-Я
			res = append(res, byte(r-0x0410+0xC0))
		} else if r >= 0x0430 && r <= 0x044F { // а-я
			res = append(res, byte(r-0x0430+0xE0))
		} else if r == 0x0401 { // Ё
			res = append(res, 0xA8)
		} else if r == 0x0451 { // ё
			res = append(res, 0xB8)
		} else if r == 0x2116 { // №
			res = append(res, 0xB9)
		} else if r >= 32 && r <= 126 && r != '"' { // ASCII (без двойных кавычек TSPL)
			res = append(res, byte(r))
		} else if r == '"' {
			res = append(res, '\'')
		} else {
			res = append(res, ' ')
		}
	}
	return res
}

// GenerateTSPL формирует TSPL команды для обычной полки:
// Слева (на 50%): огромный номер полки ("1", "72", "115"), дата без года ("DD.MM HH:MM") и текст ШК.
// Справа (на 50%): крупный квадратный 2D QR-код с номером отправления без описания товара.
func (m *Manager) GenerateTSPL(shelf string, barcode string, itemName string) []byte {
	var buf bytes.Buffer

	shortDate := time.Now().Format("02.01 15:04")
	cleanShelf := NormalizeShelfName(shelf)
	cleanBarcode := CleanBarcodeForCode128(barcode)

	// Настройка страницы 58x40 мм
	buf.WriteString(fmt.Sprintf("SIZE %d mm, %d mm\r\n", m.cfg.WidthMM, m.cfg.HeightMM))
	buf.WriteString(fmt.Sprintf("GAP %d mm, 0 mm\r\n", m.cfg.GapMM))
	buf.WriteString(fmt.Sprintf("DIRECTION %d\r\n", m.cfg.Direction))
	buf.WriteString("CLS\r\n")

	// Установка кодовой страницы
	if m.cfg.Codepage == "UTF-8" {
		buf.WriteString("CODEPAGE UTF-8\r\n")
	} else {
		buf.WriteString("CODEPAGE 1251\r\n")
	}

	// 1. Слева: Огромный номер полки
	if len(cleanShelf) <= 2 {
		buf.WriteString(fmt.Sprintf("TEXT 25,60,\"5\",0,3,3,\"%s\"\r\n", cleanShelf))
	} else if len(cleanShelf) <= 4 {
		buf.WriteString(fmt.Sprintf("TEXT 20,80,\"5\",0,2,2,\"%s\"\r\n", cleanShelf))
	} else {
		buf.WriteString(fmt.Sprintf("TEXT 15,90,\"4\",0,2,2,\"%s\"\r\n", cleanShelf))
	}

	// 2. Слева: Дата и время без года ("DD.MM HH:MM")
	buf.WriteString(fmt.Sprintf("TEXT 20,230,\"2\",0,1,1,\"%s\"\r\n", shortDate))

	// 3. Слева: Читаемый текст номера отправления внизу
	if len(cleanBarcode) > 16 {
		buf.WriteString(fmt.Sprintf("TEXT 20,265,\"1\",0,1,1,\"%s\"\r\n", cleanBarcode))
	} else if cleanBarcode != "" {
		buf.WriteString(fmt.Sprintf("TEXT 20,265,\"2\",0,1,1,\"%s\"\r\n", cleanBarcode))
	}

	// 4. Справа (на полстикера): крупный квадратный QR-код без обрезки по ширине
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

// PrintShelfLabel обрабатывает запрос и отправляет этикетку обычной полки на печать
func (m *Manager) PrintShelfLabel(req PrintRequest) (err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Regular:PANIC_RECOVERED] Перехвачена ошибка при обработке этикетки: %v", r)
			err = fmt.Errorf("внутренняя ошибка обработки: %v", r)
		}
	}()

	m.mu.Lock()
	if !m.cfg.Enabled {
		m.mu.Unlock()
		return fmt.Errorf("модуль обычных товаров отключен в конфигурации")
	}

	rawShelf := strings.TrimSpace(req.Shelf)
	if rawShelf == "" {
		m.mu.Unlock()
		return fmt.Errorf("пустой номер полки")
	}

	// Пропускаем КГТ ячейки - ими занимается отдельный модуль KGT
	if IsKGTAddress(rawShelf) {
		m.mu.Unlock()
		log.Printf("[Regular:Skip] Ячейка '%s' относится к КГТ, обработка обычным модулем пропущена", rawShelf)
		return nil
	}

	shelfNumber := NormalizeShelfName(rawShelf)
	itemBarcode := strings.TrimSpace(ConvertRuLayoutToEn(req.Barcode))

	// Если штрихкод пустой, но передан ArticleID товара Ozon - используем ArticleID
	if itemBarcode == "" && req.ArticleID > 0 {
		itemBarcode = strconv.FormatInt(req.ArticleID, 10)
		log.Printf("[Regular] Используем подтвержденный Ozon ArticleID %d в качестве штрихкода", req.ArticleID)
	}

	// Надежная дедупликация:
	// 1) По номеру полки (одна и та же полка не может печататься чаще раза в 2.5 сек)
	// 2) По articleId (один и тот же ID товара не печатается повторно в течение 2.5 сек)
	// 3) По штрихкоду
	now := time.Now()
	shelfKey := "shelf:" + shelfNumber
	if lastTime, exists := m.recentPrints[shelfKey]; exists && now.Sub(lastTime) < 2500*time.Millisecond {
		m.mu.Unlock()
		log.Printf("[Regular:Dedup] Повторный запрос печати для полки '%s' пропущен (дедупликация)", shelfNumber)
		return nil
	}

	if req.ArticleID > 0 {
		artKey := fmt.Sprintf("art:%d", req.ArticleID)
		if lastTime, exists := m.recentPrints[artKey]; exists && now.Sub(lastTime) < 2500*time.Millisecond {
			m.mu.Unlock()
			log.Printf("[Regular:Dedup] Повторный запрос печати для товара ID %d пропущен (дедупликация)", req.ArticleID)
			return nil
		}
		m.recentPrints[artKey] = now
	}

	if itemBarcode != "" {
		bcKey := "bc:" + itemBarcode
		if lastTime, exists := m.recentPrints[bcKey]; exists && now.Sub(lastTime) < 2500*time.Millisecond {
			m.mu.Unlock()
			log.Printf("[Regular:Dedup] Повторный запрос печати для ШК '%s' пропущен (дедупликация)", itemBarcode)
			return nil
		}
		m.recentPrints[bcKey] = now
	}

	m.recentPrints[shelfKey] = now

	// Очистка старых записей дедупликации
	if len(m.recentPrints) > 100 {
		for k, t := range m.recentPrints {
			if now.Sub(t) > 10*time.Second {
				delete(m.recentPrints, k)
			}
		}
	}
	m.mu.Unlock()

	// Если название товара не передано или отфильтровано, запрашиваем прямо у Ozon API
	finalItemName := CleanItemName(req.ItemName, itemBarcode)
	if m.ozon != nil && itemBarcode != "" {
		ozonName, ozonPosting, err := m.ozon.LookupItemDetails(itemBarcode, req.ShelfID, shelfNumber)
		if err == nil && ozonName != "" {
			if finalItemName == "" {
				finalItemName = CleanItemName(ozonName, itemBarcode)
			}
			if req.ArticleID == 0 && ozonPosting != "" && (len(itemBarcode) > 20 || !strings.Contains(itemBarcode, "-")) {
				itemBarcode = ozonPosting
			}
			log.Printf("[Regular:Ozon] Успешно получено название из Ozon API: '%s' (Номер: '%s')", ozonName, ozonPosting)
		}
	}

	log.Printf("[Regular] 📦 Печать этикетки обычного товара: Полка '%s' (ШК: '%s', Товар: '%s')",
		shelfNumber, itemBarcode, finalItemName)

	// Генерация TSPL
	tsplData := m.GenerateTSPL(shelfNumber, itemBarcode, finalItemName)

	// Печать
	if m.printer != nil {
		if m.printer.GetMode() == "mock" {
			log.Printf("[Regular:MOCK] Эмуляция печати этикетки:\n%s", string(tsplData))
		} else {
			err := m.printer.PrintRawWinspool(m.printer.GetPrinterName(), tsplData)
			if err != nil {
				log.Printf("[Regular:ERROR] Ошибка печати через Winspool: %v", err)
				if m.db != nil {
					m.db.LogHistory("regular_print_error", shelfNumber, itemBarcode, fmt.Sprintf("Ошибка печати: %v", err))
				}
				return fmt.Errorf("ошибка winspool печати: %w", err)
			}
		}
	}

	// Запись в историю SQLite
	if m.db != nil {
		historyDetail := fmt.Sprintf("Успешная печать обычной полки %s (%s)", shelfNumber, req.ItemName)
		m.db.LogHistory("regular_print_success", shelfNumber, itemBarcode, historyDetail)
	}

	// Голосовое озвучивание (если включено для обычных товаров)
	m.mu.RLock()
	voiceEnabled := m.cfg.VoiceEnabled
	m.mu.RUnlock()

	if voiceEnabled && m.voice != nil {
		m.voice.Speak(fmt.Sprintf("Полка %s", shelfNumber))
	}

	return nil
}

// IsEnabled возвращает статус активности модуля
func (m *Manager) IsEnabled() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg.Enabled
}

// SetEnabled включает или отключает модуль
func (m *Manager) SetEnabled(enabled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg.Enabled = enabled
	log.Printf("[Regular] Модуль обычных товаров установлен в: %t", enabled)
}

// SetVoiceEnabled включает или отключает голос для обычных товаров
func (m *Manager) SetVoiceEnabled(voiceEnabled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg.VoiceEnabled = voiceEnabled
	log.Printf("[Regular] Голос обычных товаров установлен в: %t", voiceEnabled)
}

// GetConfig возвращает копию текущей конфигурации
func (m *Manager) GetConfig() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg
}
