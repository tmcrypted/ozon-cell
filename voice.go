package main

import (
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// VoiceManager управляет синтезом речи (TTS) для голосового озвучивания ячеек и событий
type VoiceManager struct {
	enabled    bool
	rate       int
	queue      chan string
	mu         sync.Mutex
	workerOnce sync.Once
}

// NewVoiceManager инициализирует менеджер голосового оповещения
func NewVoiceManager(enabled bool, rate ...int) *VoiceManager {
	r := 5 // Высокая скорость по умолчанию (значительно быстрее обычной, диапазон -10..+10)
	if len(rate) > 0 && rate[0] != 0 {
		r = rate[0]
	}

	vm := &VoiceManager{
		enabled: enabled,
		rate:    r,
		queue:   make(chan string, 20),
	}

	if enabled {
		vm.workerOnce.Do(func() {
			go vm.worker()
		})
		log.Printf("[Voice] Голосовое озвучивание включено (скорость речи Rate=%d, Windows TTS SAPI).", r)
	}

	return vm
}

// UpdateConfig обновляет настройки голосового оповещения на лету
func (v *VoiceManager) UpdateConfig(enabled bool, rate int) {
	v.mu.Lock()
	v.enabled = enabled
	if rate != 0 {
		v.rate = rate
	}
	v.mu.Unlock()

	if enabled {
		v.workerOnce.Do(func() {
			go v.worker()
		})
	}
	log.Printf("[Voice] Конфигурация обновлена: enabled=%t, rate=%d", enabled, rate)
}

// SpeakCellName озвучивает номер ячейки (например: "КГТ-24" -> "КГТ двадцать четыре")
func (v *VoiceManager) SpeakCellName(cellName string) {
	v.mu.Lock()
	en := v.enabled
	v.mu.Unlock()
	if !en {
		return
	}

	text := formatCellNameToRussian(cellName)
	v.Speak(text)
}

// Speak озвучивает произвольный текст на русском языке
func (v *VoiceManager) Speak(text string) {
	v.mu.Lock()
	en := v.enabled
	v.mu.Unlock()
	if !en || strings.TrimSpace(text) == "" {
		return
	}

	select {
	case v.queue <- text:
	default:
		// Если очередь переполнена, не блокируем
		log.Printf("[Voice:WARN] Очередь озвучивания переполнена, пропуск: %s", text)
	}
}

// worker фоновый обработчик очереди фраз
func (v *VoiceManager) worker() {
	for phrase := range v.queue {
		v.executeTTS(phrase)
	}
}

// executeTTS вызывает Windows Speech Synthesis через PowerShell SAPI
func (v *VoiceManager) executeTTS(text string) {
	// Экранируем одинарные кавычки для PowerShell
	cleanText := strings.ReplaceAll(text, "'", "''")

	v.mu.Lock()
	rateVal := v.rate
	v.mu.Unlock()
	if rateVal == 0 {
		rateVal = 5
	}

	// PowerShell скрипт для быстрого воспроизведения через SAPI / System.Speech
	psScript := fmt.Sprintf(`
		Add-Type -AssemblyName System.Speech -ErrorAction SilentlyContinue
		try {
			$synth = New-Object System.Speech.Synthesis.SpeechSynthesizer
			$synth.Rate = %d
			$synth.Speak('%s')
		} catch {
			$voice = New-Object -ComObject SAPI.SpVoice
			$voice.Rate = %d
			$voice.Speak('%s')
		}
	`, rateVal, cleanText, rateVal, cleanText)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psScript)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	if err := cmd.Run(); err != nil {
		log.Printf("[Voice:ERROR] Ошибка озвучивания фразы '%s': %v", text, err)
	}
}

// formatCellNameToRussian преобразует "КГТ-24" в человекочитаемую фразу "КГТ 24"
func formatCellNameToRussian(cellName string) string {
	clean := strings.TrimSpace(cellName)
	re := regexp.MustCompile(`(?i)(кгт)[-_ ]*(\d+)`)
	matches := re.FindStringSubmatch(clean)
	if len(matches) == 3 {
		num, err := strconv.Atoi(matches[2])
		if err == nil {
			return fmt.Sprintf("КГТ %d", num)
		}
	}
	return clean
}
