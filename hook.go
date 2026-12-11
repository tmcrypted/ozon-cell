package main

import (
	"fmt"
	"log"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Состояния агента
type AgentState string

const (
	StateIdle       AgentState = "IDLE"
	StateWaitingKGT AgentState = "WAITING_KGT"
)

// SoundManager воспроизводит звуковые сигналы через kernel32.dll Beep
type SoundManager struct {
	mu       sync.RWMutex
	enabled  bool
	procBeep *syscall.LazyProc
}

func NewSoundManager(enabled bool) *SoundManager {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	return &SoundManager{
		enabled:  enabled,
		procBeep: kernel32.NewProc("Beep"),
	}
}

func (s *SoundManager) SetEnabled(enabled bool) {
	s.mu.Lock()
	s.enabled = enabled
	s.mu.Unlock()
}

func (s *SoundManager) isEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.enabled
}

func (s *SoundManager) PlayBeep(freq, durationMs uint32) {
	if !s.isEnabled() || s.procBeep == nil {
		return
	}
	go func() {
		_, _, _ = s.procBeep.Call(uintptr(freq), uintptr(durationMs))
	}()
}

// Звук активации режима КГТ (высокий чистый тон)
func (s *SoundManager) PlayActivation() {
	s.PlayBeep(1200, 150)
}

// Звук успешного назначения ячейки и печати (мажорный восходящий аккорд)
func (s *SoundManager) PlaySuccess() {
	if !s.isEnabled() {
		return
	}
	go func() {
		s.procBeep.Call(uintptr(880), uintptr(100))
		time.Sleep(30 * time.Millisecond)
		s.procBeep.Call(uintptr(1320), uintptr(160))
	}()
}

// Звук ошибки / нет свободных ячеек / сбой Ozon (низкий двойной гудок)
func (s *SoundManager) PlayError() {
	if !s.isEnabled() {
		return
	}
	go func() {
		s.procBeep.Call(uintptr(350), uintptr(300))
		time.Sleep(50 * time.Millisecond)
		s.procBeep.Call(uintptr(350), uintptr(400))
	}()
}

// Звук выхода из режима КГТ
func (s *SoundManager) PlayExit() {
	s.PlayBeep(600, 120)
}

// KeyboardHookManager управляет низкоуровневым перехватом ввода и State Machine
type KeyboardHookManager struct {
	state             AgentState
	activeRange       *CellRangeConfig
	cellRanges        []CellRangeConfig
	mu                sync.RWMutex
	triggerCodes      []string
	exitCodes         []string
	timeoutSec        int
	continuous        bool
	timer             *time.Timer
	db                *DBManager
	printer           *PrinterManager
	ozon              *OzonClient
	sound             *SoundManager
	voice             *VoiceManager
	buffer            strings.Builder
	lastKeyTime       time.Time
	lastProcessedCode string
	lastProcessedTime time.Time
	hookHandle        uintptr
	onStateChanged    func(AgentState)
}

// Windows Hook константы
const (
	WH_KEYBOARD_LL = 13
	WM_KEYDOWN     = 0x0100
	WM_SYSKEYDOWN  = 0x0104
	VK_RETURN      = 0x0D
	VK_BACK        = 0x08
	VK_ESCAPE      = 0x1B
)

type KBDLLHOOKSTRUCT struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	procSetWindowsHookExW   = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procKeybdEvent          = user32.NewProc("keybd_event")
	procGetKeyState         = user32.NewProc("GetKeyState")
	procToUnicode           = user32.NewProc("ToUnicode")
	procGetKeyboardState    = user32.NewProc("GetKeyboardState")
	globalHookMgr           *KeyboardHookManager
)

// NewKeyboardHookManager инициализирует менеджер перехвата
func NewKeyboardHookManager(
	cfg *Config,
	db *DBManager,
	printer *PrinterManager,
	ozon *OzonClient,
	sound *SoundManager,
	voice *VoiceManager,
) *KeyboardHookManager {
	mgr := &KeyboardHookManager{
		state:        StateIdle,
		cellRanges:   cfg.CellRanges,
		triggerCodes: cfg.TriggerCodes,
		exitCodes:    cfg.ExitTriggerCodes,
		timeoutSec:   cfg.InactivityTimeoutSeconds,
		continuous:   cfg.ContinuousScan,
		db:           db,
		printer:      printer,
		ozon:         ozon,
		sound:        sound,
		voice:        voice,
	}
	globalHookMgr = mgr
	return mgr
}

// ruToEnMap транслитерирует русскую раскладку клавиатуры (ЙЦУКЕН) в английскую (QWERTY)
var ruToEnMap = map[rune]rune{
	'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't', 'н': 'y', 'г': 'u', 'ш': 'i', 'щ': 'o', 'з': 'p', 'х': '[', 'ъ': ']',
	'ф': 'a', 'ы': 's', 'в': 'd', 'а': 'f', 'п': 'g', 'р': 'h', 'о': 'j', 'л': 'k', 'д': 'l', 'ж': ';', 'э': '\'',
	'я': 'z', 'ч': 'x', 'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n', 'ь': 'm', 'б': ',', 'ю': '.',
	'Й': 'Q', 'Ц': 'W', 'У': 'E', 'К': 'R', 'Е': 'T', 'Н': 'Y', 'Г': 'U', 'Ш': 'I', 'Щ': 'O', 'З': 'P', 'Х': '{', 'Ъ': '}',
	'Ф': 'A', 'Ы': 'S', 'В': 'D', 'А': 'F', 'П': 'G', 'Р': 'H', 'О': 'J', 'Л': 'K', 'Д': 'L', 'Ж': ':', 'Э': '"',
	'Я': 'Z', 'Ч': 'X', 'С': 'C', 'М': 'V', 'И': 'B', 'Т': 'N', 'Ь': 'M', 'Б': '<', 'Ю': '>',
}

// ConvertRuLayoutToEn переводит текст из русской раскладки в английскую
func ConvertRuLayoutToEn(s string) string {
	var b strings.Builder
	for _, r := range s {
		if en, ok := ruToEnMap[r]; ok {
			b.WriteRune(en)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// normalizeTriggerString приводит любые варианты написания триггеров к единому виду:
// "kGT-20_40" -> "KGT_20_40", "КГТ-20-40" -> "KGT_20_40", "ЛПЕ_20_40" -> "KGT_20_40"
func normalizeTriggerString(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ToUpper(s)
	s = strings.ReplaceAll(s, "ЛПЕ", "KGT")
	s = strings.ReplaceAll(s, "КГТ", "KGT")
	s = strings.ReplaceAll(s, "ТРИГГЕР", "TRIGGER")
	s = strings.ReplaceAll(s, "ЕКШГГУК", "TRIGGER")
	s = strings.ReplaceAll(s, "УЧШЕ", "EXIT")
	s = strings.ToUpper(ConvertRuLayoutToEn(s))
	s = strings.ReplaceAll(s, "-", "_")
	return s
}

// GetState возвращает текущее состояние
func (km *KeyboardHookManager) GetState() AgentState {
	km.mu.RLock()
	defer km.mu.RUnlock()
	return km.state
}

// GetActiveRange возвращает текущий выбранный диапазон ячеек
func (km *KeyboardHookManager) GetActiveRange() *CellRangeConfig {
	km.mu.RLock()
	defer km.mu.RUnlock()
	if km.activeRange == nil {
		return nil
	}
	copyRange := *km.activeRange
	return &copyRange
}

// UpdateConfig обновляет диапазоны, триггеры, таймаут и режим серийного сканирования на лету
func (km *KeyboardHookManager) UpdateConfig(cfg *Config) {
	if cfg == nil {
		return
	}
	km.mu.Lock()
	defer km.mu.Unlock()

	km.cellRanges = append([]CellRangeConfig(nil), cfg.CellRanges...)
	km.triggerCodes = append([]string(nil), cfg.TriggerCodes...)
	km.exitCodes = append([]string(nil), cfg.ExitTriggerCodes...)
	km.timeoutSec = cfg.InactivityTimeoutSeconds
	km.continuous = cfg.ContinuousScan

	// Если активный диапазон был удален, сбрасываем его
	if km.activeRange != nil {
		found := false
		for i := range km.cellRanges {
			if km.cellRanges[i].Name == km.activeRange.Name {
				r := km.cellRanges[i]
				km.activeRange = &r
				found = true
				break
			}
		}
		if !found {
			km.activeRange = nil
		}
	}
	log.Printf("[Hook] Конфигурация обновлена: диапазонов=%d, timeout=%dс, continuous=%t",
		len(km.cellRanges), km.timeoutSec, km.continuous)
}

// SetState изменяет состояние агента
func (km *KeyboardHookManager) SetState(newState AgentState) {
	km.mu.Lock()
	oldState := km.state
	km.state = newState

	if km.timer != nil {
		km.timer.Stop()
		km.timer = nil
	}

	if newState == StateWaitingKGT && km.timeoutSec > 0 {
		km.timer = time.AfterFunc(time.Duration(km.timeoutSec)*time.Second, func() {
			log.Printf("[State] Истек таймаут ожидания (%d сек). Возврат в StateIdle.", km.timeoutSec)
			km.mu.Lock()
			km.activeRange = nil
			km.mu.Unlock()
			km.SetState(StateIdle)
			km.sound.PlayExit()
			if km.voice != nil {
				km.voice.Speak("Время ожидания истекло")
			}
		})
	} else if newState == StateIdle {
		km.activeRange = nil
	}
	callback := km.onStateChanged
	km.mu.Unlock()

	if oldState != newState {
		log.Printf("[State] Переключение состояния: %s -> %s", oldState, newState)
		if callback != nil {
			callback(newState)
		}
	}
}

// SetStateChangedCallback регистрирует колбэк для уведомления UI
func (km *KeyboardHookManager) SetStateChangedCallback(cb func(AgentState)) {
	km.mu.Lock()
	defer km.mu.Unlock()
	km.onStateChanged = cb
}

// ProcessScannedString обрабатывает отсканированную строку (из хука или через Web UI)
// Возвращает true, если ввод был перехвачен/поглощен агентом (не должен оставаться в браузере)
func (km *KeyboardHookManager) ProcessScannedString(raw string) bool {
	scanned := strings.TrimSpace(raw)
	if scanned == "" {
		return false
	}

	norm := normalizeTriggerString(scanned)
	now := time.Now()

	km.mu.Lock()
	if km.lastProcessedCode == norm && now.Sub(km.lastProcessedTime) < 1200*time.Millisecond {
		km.mu.Unlock()
		log.Printf("[Scanner] Дедупликация повторного вызова для '%s'", scanned)
		return true
	}
	km.lastProcessedCode = norm
	km.lastProcessedTime = now
	km.mu.Unlock()

	currentState := km.GetState()
	log.Printf("[Scanner] Обработка ввода: '%s' (Нормализовано: '%s', Текущее состояние: %s)", scanned, norm, currentState)

	// 1. Проверка на команду выхода
	for _, exitCode := range km.exitCodes {
		if norm == normalizeTriggerString(exitCode) {
			km.SetState(StateIdle)
			km.sound.PlayExit()
			if km.voice != nil {
				km.voice.Speak("Выход из режима КГТ")
			}
			km.db.LogHistory("exit_trigger", "", scanned, "Выход из режима КГТ по штрихкоду")
			return true
		}
	}

	// 2. Проверка на индивидуальные триггеры диапазонов (например, KGT_20_40, KGT_1_19, KGT_60_80)
	for _, cr := range km.cellRanges {
		if norm == normalizeTriggerString(cr.Name) {
			km.activateRange(cr, scanned)
			return true
		}
		for _, trigger := range cr.TriggerCodes {
			if norm == normalizeTriggerString(trigger) {
				km.activateRange(cr, scanned)
				return true
			}
		}
	}

	// 3. Проверка на общие триггеры активации режима КГТ
	for _, trigger := range km.triggerCodes {
		if norm == normalizeTriggerString(trigger) {
			km.mu.Lock()
			km.activeRange = nil
			km.mu.Unlock()
			km.SetState(StateWaitingKGT)
			km.sound.PlayActivation()
			if km.voice != nil {
				km.voice.Speak("Режим КГТ")
			}
			km.db.LogHistory("trigger_activated", "", scanned, "Активирован общий режим ожидания КГТ-товара")
			return true
		}
	}

	// 4. Если агент находится в режиме ожидания КГТ-товара (StateWaitingKGT)
	if currentState == StateWaitingKGT {
		km.handleKGTItemScanned(scanned)
		return true // Поглощаем ввод товара
	}

	// 5. В режиме StateIdle любой обычный ШК свободно проходит в активное окно браузера
	return false
}

func (km *KeyboardHookManager) activateRange(cr CellRangeConfig, triggerScanned string) {
	km.mu.Lock()
	rangeCopy := cr
	km.activeRange = &rangeCopy
	km.mu.Unlock()

	km.SetState(StateWaitingKGT)
	km.sound.PlayActivation()

	// Голосовое оповещение о выбранном диапазоне
	if km.voice != nil {
		km.voice.Speak(fmt.Sprintf("КГТ %d %d", cr.Start, cr.End))
	}

	desc := fmt.Sprintf("Активирован диапазон %s (%s%d..%s%d)", cr.Name, cr.Prefix, cr.Start, cr.Prefix, cr.End)
	km.db.LogHistory("trigger_range_activated", "", triggerScanned, desc)
	log.Printf("[KGT] 🎯 %s", desc)
}

// handleKGTItemScanned выполняет бизнес-логику привязки, печати и голосового озвучивания
func (km *KeyboardHookManager) handleKGTItemScanned(itemBarcode string) {
	// Если штрихкод содержит символы русской раскладки (например, "шш18819879763"),
	// нормализуем в латиницу ("ii18819879763")
	barcode := strings.TrimSpace(itemBarcode)
	if strings.ContainsAny(barcode, "йцукенгшщзхъфывапролджэячсмитьбюЙЦУКЕНГШЩЗХЪФЫВАПРОЛДЖЭЯЧСМИТЬБЮ") {
		latinBarcode := ConvertRuLayoutToEn(barcode)
		log.Printf("[Scanner] Штрихкод содержит символы русской раскладки '%s' -> нормализован в '%s'", barcode, latinBarcode)
		barcode = latinBarcode
	}

	km.mu.RLock()
	currentRange := km.activeRange
	km.mu.RUnlock()

	rangeInfo := "все ячейки"
	if currentRange != nil {
		rangeInfo = fmt.Sprintf("%s (%s%d..%s%d)", currentRange.Name, currentRange.Prefix, currentRange.Start, currentRange.Prefix, currentRange.End)
	}

	log.Printf("[KGT] === Начат процесс приемки КГТ-товара: %s (Целевой диапазон: %s) ===", barcode, rangeInfo)

	// Поиск свободной ячейки в локальной SQLite
	cell, err := km.db.GetNextFreeCell(currentRange)
	if err != nil {
		log.Printf("[KGT:ERROR] Ошибка запроса к SQLite: %v", err)
		km.sound.PlayError()
		if km.voice != nil {
			km.voice.Speak("Ошибка базы данных")
		}
		return
	}

	if cell == nil {
		log.Printf("[KGT:ERROR] ВНИМАНИЕ: Нет свободных ячеек в диапазоне %s!", rangeInfo)
		km.sound.PlayError()
		if km.voice != nil {
			km.voice.Speak("Нет свободных ячеек")
		}
		km.db.LogHistory("no_free_cells", "", itemBarcode, fmt.Sprintf("ОШИБКА: Нет свободных ячеек в диапазоне %s", rangeInfo))
		km.SetState(StateIdle)
		return
	}

	cellName := cell.Name
	log.Printf("[KGT] Выбрана свободная ячейка: %s (Ozon ShelfID: %d). Отправка запроса в Ozon...", cellName, cell.OzonID)

	// Выполняем 3-шаговую приемку Ozon, и ТОЛЬКО после успешного ответа печатаем этикетку
	go func(assignedCell, barcode string) {
		log.Printf("[KGT:Ozon] Запуск 3-шаговой приемки в Ozon API для %s -> %s...", barcode, assignedCell)

		if !km.ozon.HasValidAuth() {
			// В mock-режиме (юнит-тесты) разрешаем локальную симуляцию
			if km.printer.mode == "mock" {
				log.Printf("[KGT:MOCK] Тестовый режим: локальная фиксация %s -> %s", barcode, assignedCell)
				_ = km.db.MarkCellOccupied(assignedCell, barcode)
				_ = km.printer.PrintCellLabel(assignedCell, barcode)
				return
			}

			log.Printf("[KGT:Ozon:ERROR] ВНИМАНИЕ: Токен Ozon отсутствует или устарел. Печать отменена.")
			km.sound.PlayError()
			if km.voice != nil {
				km.voice.Speak("Нет авторизации Озон")
			}
			km.db.LogHistory("ozon_no_auth", assignedCell, barcode, "Ошибка: нет авторизации Озон, печать отменена")
			return
		}

		// Шаг 1-3: Вызов Ozon API (resolve -> receive -> put/v2)
		resolved, err := km.ozon.PlaceItemInCell(assignedCell, barcode)
		if err != nil {
			log.Printf("[KGT:Ozon:ERROR] Сбой размещения в Ozon API: %v. Этикетка НЕ печатается, ячейка %s остается свободной.", err, assignedCell)
			km.sound.PlayError()
			if km.voice != nil {
				km.voice.Speak("Ошибка Озон, ячейка не привязана")
			}
			km.db.LogHistory("ozon_placement_rejected", assignedCell, barcode, fmt.Sprintf("Ошибка размещения Ozon: %v", err))
			return
		}

		// Для этикетки и отображения берем читаемый номер отправления (Label),
		// например "52121763-0048-1", если отсканирован был криптохвост/DataMatrix Честный Знак
		displayBarcode := barcode
		if resolved != nil && resolved.Label != "" {
			displayBarcode = resolved.Label
		}

		// ТОЛЬКО ПОСЛЕ УСПЕШНОГО РАЗМЕЩЕНИЯ В OZON:
		log.Printf("[KGT:Ozon:SUCCESS] Товар %s (%s) успешно принят и размещен в ячейку %s в Ozon API!", barcode, displayBarcode, assignedCell)
		km.db.LogHistory("ozon_success", assignedCell, displayBarcode, "Успешная 3-шаговая приемка в Ozon API")

		// 1. Фиксируем статус ячейки как занятой в локальной SQLite
		if err := km.db.MarkCellOccupied(assignedCell, displayBarcode); err != nil {
			log.Printf("[KGT:ERROR] Не удалось занять ячейку %s в SQLite: %v", assignedCell, err)
		}

		// 2. Печать этикетки на термопринтере Xprinter
		printErr := km.printer.PrintCellLabel(assignedCell, displayBarcode)
		if printErr != nil {
			log.Printf("[KGT:WARN] Ошибка печати этикетки: %v", printErr)
			km.db.LogHistory("print_error", assignedCell, displayBarcode, fmt.Sprintf("Ошибка печати: %v", printErr))
		} else {
			km.db.LogHistory("print_success", assignedCell, displayBarcode, "Этикетка успешно напечатана")
		}

		// 3. Звуковое и голосовое подтверждение номера ячейки
		km.sound.PlaySuccess()
		if km.voice != nil {
			km.voice.SpeakCellName(assignedCell)
		}
	}(cellName, itemBarcode)

	// Управление возвратом состояния
	if km.continuous {
		km.SetState(StateWaitingKGT)
	} else {
		km.SetState(StateIdle)
	}
}

// sendBackspaces стирает введенные символы из активного поля ввода браузера
func sendBackspaces(count int) {
	if count <= 0 {
		return
	}
	go func() {
		time.Sleep(10 * time.Millisecond)
		for i := 0; i < count; i++ {
			procKeybdEvent.Call(uintptr(VK_BACK), 0, 0, 0)
			procKeybdEvent.Call(uintptr(VK_BACK), 0, 2, 0)
		}
	}()
}

// StartHookThread запускает цикл обработки сообщений Windows Hook в отдельном потоке
func (km *KeyboardHookManager) StartHookThread() {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		callback := syscall.NewCallback(lowLevelKeyboardProc)
		hHook, _, err := procSetWindowsHookExW.Call(
			WH_KEYBOARD_LL,
			callback,
			0,
			0,
		)

		if hHook == 0 {
			log.Fatalf("[Hook] Критическая ошибка: не удалось установить Windows Hook: %v", err)
		}
		km.hookHandle = hHook
		log.Printf("[Hook] Windows Low-Level Keyboard Hook успешно установлен (Handle: 0x%X)", hHook)

		var msg struct {
			Hwnd    syscall.Handle
			Message uint32
			Wparam  uintptr
			Lparam  uintptr
			Time    uint32
			Pt      struct{ X, Y int32 }
		}

		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
		}

		procUnhookWindowsHookEx.Call(km.hookHandle)
		log.Printf("[Hook] Windows Hook отключен.")
	}()
}

// Stop останавливает хук
func (km *KeyboardHookManager) Stop() {
	if km.hookHandle != 0 {
		procUnhookWindowsHookEx.Call(km.hookHandle)
		km.hookHandle = 0
	}
}

// lowLevelKeyboardProc колбэк функция для полного перехвата сканера и триггеров
func lowLevelKeyboardProc(nCode int, wParam uintptr, lParam *KBDLLHOOKSTRUCT) uintptr {
	if nCode < 0 || globalHookMgr == nil || lParam == nil {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, uintptr(unsafe.Pointer(lParam)))
		return r
	}

	if wParam == WM_KEYDOWN || wParam == WM_SYSKEYDOWN {
		vk := lParam.VkCode

		now := time.Now()
		elapsed := now.Sub(globalHookMgr.lastKeyTime)
		globalHookMgr.lastKeyTime = now

		// Сброс буфера если между нажатиями прошло больше 400 мс (ручной ввод с клавиатуры)
		if elapsed > 400*time.Millisecond {
			globalHookMgr.buffer.Reset()
		}

		if vk == VK_RETURN {
			scannedText := globalHookMgr.buffer.String()
			globalHookMgr.buffer.Reset()

			if scannedText != "" {
				intercepted := globalHookMgr.ProcessScannedString(scannedText)
				if intercepted {
					// Очищаем активное поле ввода в браузере
					sendBackspaces(len(scannedText) + 2)
					return 1 // Блокируем Enter
				}
			}
		} else if vk == VK_ESCAPE {
			globalHookMgr.buffer.Reset()
			if globalHookMgr.GetState() == StateWaitingKGT {
				globalHookMgr.SetState(StateIdle)
				globalHookMgr.sound.PlayExit()
				if globalHookMgr.voice != nil {
					globalHookMgr.voice.Speak("Отмена")
				}
				return 1
			}
		} else {
			char := vkToUnicodeChar(vk, lParam.ScanCode)
			if char != 0 {
				globalHookMgr.buffer.WriteRune(char)
			}
		}
	}

	r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, uintptr(unsafe.Pointer(lParam)))
	return r
}

func vkToUnicodeChar(vk uint32, scanCode uint32) rune {
	var keyState [256]byte
	procGetKeyboardState.Call(uintptr(unsafe.Pointer(&keyState[0])))

	r, _, _ := procGetKeyState.Call(uintptr(0x10)) // VK_SHIFT = 0x10
	if int16(r) < 0 {
		keyState[0x10] = 0x80
	} else {
		keyState[0x10] = 0x00
	}

	var buff [4]uint16
	ret, _, _ := procToUnicode.Call(
		uintptr(vk),
		uintptr(scanCode),
		uintptr(unsafe.Pointer(&keyState[0])),
		uintptr(unsafe.Pointer(&buff[0])),
		uintptr(len(buff)),
		0,
	)

	if int32(ret) > 0 {
		ch := rune(buff[0])
		// Пропускаем символы ниже 32, кроме GS (ASCII 29 - разделитель групп DataMatrix)
		if ch >= 32 || ch == 29 {
			return ch
		}
	}

	// Fallback для основных клавиш
	if vk >= '0' && vk <= '9' {
		return rune(vk)
	}
	if vk >= 'A' && vk <= 'Z' {
		return rune(vk)
	}
	if vk >= 0x60 && vk <= 0x69 {
		return rune('0' + (vk - 0x60))
	}
	if vk == 0x6D {
		return '-'
	}
	if vk == 0xBD {
		if int16(r) < 0 {
			return '_'
		}
		return '-'
	}
	if vk == 0x20 {
		return ' '
	}
	return 0
}
