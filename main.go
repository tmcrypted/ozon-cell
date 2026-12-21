package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"kgt-agent/regular"
)

// CellRangeConfig задает префикс, диапазон номеров ячеек и индивидуальные триггер-коды
type CellRangeConfig struct {
	Name         string   `json:"name"`          // например, "KGT_20_40"
	Prefix       string   `json:"prefix"`        // например, "КГТ-"
	Start        int      `json:"start"`         // например, 20
	End          int      `json:"end"`           // например, 40
	TriggerCodes []string `json:"trigger_codes"` // список QR кодов для выбора этого диапазона
}

// Config структура файла конфигурации config.json
type Config struct {
	ServerPort               int               `json:"server_port"`
	PrinterName              string            `json:"printer_name"`
	PrinterMode              string            `json:"printer_mode"` // "winspool", "powershell", "mock"
	CellRanges               []CellRangeConfig `json:"cell_ranges"`
	TriggerCodes             []string          `json:"trigger_codes"`
	ExitTriggerCodes         []string          `json:"exit_trigger_codes"`
	InactivityTimeoutSeconds int               `json:"inactivity_timeout_seconds"`
	ContinuousScan           bool              `json:"continuous_scan"`
	SoundEnabled             bool              `json:"sound_enabled"`
	VoiceEnabled             bool              `json:"voice_enabled"`
	VoiceRate                int               `json:"voice_rate"`
	OzonBaseURL              string            `json:"ozon_base_url"`
	LabelConfig              LabelConfig       `json:"label_config"`
	RegularParcels           regular.Config    `json:"regular_parcels"`
	AutoCheckUpdates         *bool             `json:"auto_check_updates,omitempty"`
	SkippedVersion           string            `json:"skipped_version,omitempty"`
}

// IsAutoCheckUpdatesEnabled возвращает true, если автоматическая проверка обновлений включена (по умолчанию true).
func (c *Config) IsAutoCheckUpdatesEnabled() bool {
	if c == nil || c.AutoCheckUpdates == nil {
		return true
	}
	return *c.AutoCheckUpdates
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Создаем конфигурацию по умолчанию
			defaultAutoCheck := true
			defaultCfg := &Config{
				ServerPort:  8080,
				PrinterName: "Xprinter XP-365B",
				PrinterMode: "winspool",
				CellRanges: defaultCellRanges(),
				TriggerCodes: []string{
					"TRIGGER_KGT_20_40",
					"KGT_MODE",
					"КГТ_РЕЖИМ",
				},
				ExitTriggerCodes: []string{
					"EXIT_KGT_MODE",
					"KGT_EXIT",
				},
				InactivityTimeoutSeconds: 30,
				ContinuousScan:           false,
				SoundEnabled:             true,
				VoiceEnabled:             true,
				VoiceRate:                5,
				OzonBaseURL:              "https://turbo-pvz.ozon.ru",
				LabelConfig: LabelConfig{
					WidthMM:   40,
					HeightMM:  30,
					GapMM:     2,
					Direction: 1,
					Codepage:  "UTF-8",
				},
				RegularParcels: regular.Config{
					Enabled:      true,
					AutoPrint:    true,
					VoiceEnabled: false,
					WidthMM:      40,
					HeightMM:     30,
					GapMM:        2,
					Direction:    1,
					Codepage:     "UTF-8",
				},
				AutoCheckUpdates: &defaultAutoCheck,
			}
			outBytes, _ := json.MarshalIndent(defaultCfg, "", "  ")
			if dir := filepath.Dir(path); dir != "" && dir != "." {
				_ = os.MkdirAll(dir, 0755)
			}
			_ = os.WriteFile(path, outBytes, 0644)
			return defaultCfg, nil
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Дефолты
	if cfg.ServerPort == 0 {
		cfg.ServerPort = 8080
	}
	if cfg.PrinterName == "" {
		cfg.PrinterName = "Xprinter XP-365B"
	}
	if cfg.PrinterMode == "" {
		cfg.PrinterMode = "winspool"
	}
	if len(cfg.CellRanges) == 0 {
		cfg.CellRanges = defaultCellRanges()
	}
	if len(cfg.TriggerCodes) == 0 {
		cfg.TriggerCodes = []string{"TRIGGER_KGT_20_40", "KGT_MODE"}
	}
	if cfg.OzonBaseURL == "" {
		cfg.OzonBaseURL = "https://turbo-pvz.ozon.ru"
	}
	if cfg.VoiceRate == 0 {
		cfg.VoiceRate = 5
	}

	return &cfg, nil
}

func defaultCellRanges() []CellRangeConfig {
	return []CellRangeConfig{
		{
			Name:         "Зона 1 (Низ / Пол)",
			Prefix:       "КГТ-",
			Start:        1,
			End:          19,
			TriggerCodes: []string{"KGT_1_19", "TRIGGER_KGT_1_19", "КГТ_1_19"},
		},
		{
			Name:         "Зона 2 (Средний ряд)",
			Prefix:       "КГТ-",
			Start:        20,
			End:          50,
			TriggerCodes: []string{"KGT_20_50", "TRIGGER_KGT_20_50", "КГТ_20_50"},
		},
		{
			Name:         "Зона 3 (Верх слева)",
			Prefix:       "КГТ-",
			Start:        51,
			End:          80,
			TriggerCodes: []string{"KGT_51_80", "TRIGGER_KGT_51_80", "КГТ_51_80"},
		},
		{
			Name:         "Зона 4 (Верх справа)",
			Prefix:       "КГТ-",
			Start:        81,
			End:          110,
			TriggerCodes: []string{"KGT_81_110", "TRIGGER_KGT_81_110", "КГТ_81_110"},
		},
	}
}

// saveConfig атомарно сохраняет конфигурацию в JSON-файл
func saveConfig(path string, cfg *Config) error {
	if path == "" {
		return nil
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("ошибка создания папки конфига: %w", err)
		}
	}
	outBytes, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка сериализации конфига: %w", err)
	}
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, outBytes, 0644); err != nil {
		return fmt.Errorf("ошибка записи временного конфига: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		// Fallback для Windows, если целевой файл временно занят
		_ = os.Remove(tmpPath)
		if wErr := os.WriteFile(path, outBytes, 0644); wErr != nil {
			return fmt.Errorf("ошибка сохранения конфига: %w", wErr)
		}
	}
	return nil
}

func main() {
	enableDPIAwareness()

	configFlag := flag.String("config", "config.json", "Путь к файлу конфигурации (по умолчанию %APPDATA%\\OzonCell\\config.json)")
	dbFlag := flag.String("db", "kgt.db", "Путь к файлу SQLite базы данных (по умолчанию %APPDATA%\\OzonCell\\kgt.db)")
	mockPrinter := flag.Bool("mock-printer", false, "Принудительный режим эмуляции принтера")
	noGUI := flag.Bool("no-gui", false, "Запуск без графического окна (для отладки)")
	classicGUI := flag.Bool("classic-gui", false, "Запуск классического окна Win32 вместо WebView2")
	waitPID := flag.Int("wait-pid", 0, "PID предыдущего процесса для ожидания завершения после автообновления")
	updatedFrom := flag.String("updated-from", "", "Предыдущая версия (передаётся после автообновления)")
	appVersionFlag := flag.String("app-version", "", "Переопределить текущую версию (для локальной проверки обновлений)")
	flag.Parse()

	if v := strings.TrimSpace(*appVersionFlag); v != "" {
		AppVersion = v
	}

	// После автообновления дожидаемся завершения старого процесса до захвата mutex и порта
	if *waitPID > 0 {
		waitForProcessExit(*waitPID, 15*time.Second)
	}

	configFlagSet := false
	dbFlagSet := false
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "config":
			configFlagSet = true
		case "db":
			dbFlagSet = true
		}
	})

	// Защита от повторного запуска: если окно уже открыто, выводим его на передний план
	if !*noGUI {
		if _, ok := AcquireSingleInstance(); !ok {
			return
		}
	}

	logBuf := SetupGUILogging()
	log.Printf("[Main] Запуск Ozon Cell %s (автоматизация приемки ПВЗ)...", AppVersion)
	if prev := strings.TrimSpace(*updatedFrom); prev != "" {
		log.Printf("[Main] 🎉 Программа успешно обновлена: %s -> %s", prev, AppVersion)
	}
	CleanupOldExecutable()

	resolvedConfigPath, resolvedDBPath, dataDir, migrated := ResolveDataPaths(*configFlag, *dbFlag, configFlagSet, dbFlagSet)
	log.Printf("[Paths] Папка данных: %s", dataDir)
	for _, m := range migrated {
		log.Printf("[Paths] Авто-миграция данных: %s", m)
	}
	log.Printf("[Paths] Конфиг: %s | БД: %s", resolvedConfigPath, resolvedDBPath)

	extPath, extVersion, extUpdated, extErr := SyncEmbeddedExtension(dataDir)
	if extErr != nil {
		log.Printf("[Extension:WARN] Ошибка авто-синхронизации расширения: %v", extErr)
	} else {
		log.Printf("[Extension] Статическая папка расширения: %s (v%s, обновлено файлов: %d)", extPath, extVersion, extUpdated)
		if extUpdated > 0 {
			log.Printf("[Extension] Если расширение уже добавлено в браузер — нажмите ↻ на его карточке в chrome://extensions/")
		}
	}

	// 1. Загрузка конфигурации
	cfg, err := loadConfig(resolvedConfigPath)
	if err != nil {
		log.Fatalf("[Main:FATAL] Ошибка загрузки конфига: %v", err)
	}
	if *mockPrinter {
		cfg.PrinterMode = "mock"
	} else if detected := detectOnlinePrinter(cfg.PrinterName); detected != "" && detected != cfg.PrinterName {
		log.Printf("[Config] Автоопределение принтера: '%s' недоступен/оффлайн, выбран активный '%s'", cfg.PrinterName, detected)
		cfg.PrinterName = detected
	}

	log.Printf("[Config] Принтер: %s (%s)", cfg.PrinterName, cfg.PrinterMode)
	log.Printf("[Config] Диапазоны ячеек: %+v", cfg.CellRanges)
	log.Printf("[Config] Триггер-коды: %v", cfg.TriggerCodes)

	// 2. Инициализация SQLite
	db, err := NewDBManager(resolvedDBPath, cfg.CellRanges)
	if err != nil {
		log.Fatalf("[Main:FATAL] Ошибка инициализации SQLite: %v", err)
	}
	defer db.Close()
	log.Printf("[DB] База данных SQLite подключена: %s", resolvedDBPath)

	// 3. Инициализация звукового и голосового менеджеров
	sound := NewSoundManager(cfg.SoundEnabled)
	voice := NewVoiceManager(cfg.VoiceEnabled, cfg.VoiceRate)

	// 4. Инициализация менеджера печати
	printer := NewPrinterManager(cfg.PrinterName, cfg.PrinterMode, cfg.LabelConfig)

	// 5. Инициализация клиента Ozon API
	ozon := NewOzonClient(cfg.OzonBaseURL, db)

	// Восстановление сохраненной авторизации из БД (при наличии)
	savedAuth, err := db.LoadAuth()
	if err == nil && savedAuth != nil && (savedAuth.BearerToken != "" || savedAuth.Cookies != "") {
		ozon.RestoreAuth(savedAuth)
		log.Printf("[Main] Восстановлена сохраненная сессия Ozon из базы данных (от: %v). Проверка синхронизации...", savedAuth.UpdatedAt.Format("02.01.2006 15:04:05"))

		// Попытка фоновой синхронизации остатков
		go func() {
			log.Printf("[Main] Фоновая синхронизация остатков склада с Ozon API...")
			if err := ozon.SyncWarehouseRemains(); err != nil {
				log.Printf("[Main:WARN] Не удалось синхронизировать остатки при старте: %v", err)
			} else {
				log.Printf("[Main] Первичная синхронизация при запуске агента успешно завершена!")
			}
		}()
	} else {
		log.Printf("[Main] Ожидание подключения Chrome Extension для получения первого токена...")
	}

	// 6. Инициализация низкоуровневого перехвата клавиатуры и State Machine
	hookMgr := NewKeyboardHookManager(cfg, db, printer, ozon, sound, voice)
	hookMgr.StartHookThread()

	// 6.5. Инициализация менеджера обычных товаров (не-КГТ)
	regularMgr := regular.NewManager(cfg.RegularParcels, printer, voice, db, ozon)
	log.Printf("[Main] Модуль обычных товаров (Regular): активен=%t, автопечать=%t, голос=%t",
		regularMgr.IsEnabled(), cfg.RegularParcels.AutoPrint, cfg.RegularParcels.VoiceEnabled)

	// 7. Инициализация и запуск локального веб-сервера и менеджера автообновлений
	server := NewServerManager(cfg, db, ozon, printer, hookMgr, regularMgr)
	server.SetConfigRuntime(resolvedConfigPath, sound, voice)
	server.SetDesktopRuntime(dataDir, extPath, extVersion, extUpdated, logBuf)

	updater := NewUpdateManager(cfg, *updatedFrom, func(ver string) error {
		return server.PersistSkippedVersion(ver)
	})
	updater.SetOnUpdateAvailable(func(version string) {
		ShowTrayUpdateNotification(version)
	})
	server.SetUpdater(updater)
	updater.StartBackgroundLoop()
	defer updater.Stop()

	// Запуск HTTP-сервера в отдельной горутине
	go func() {
		if err := server.Start(); err != nil {
			log.Printf("[Server:ERROR] Ошибка работы HTTP-сервера: %v", err)
		}
	}()

	log.Printf("[Main] ✅ Программа активна. Веб-панель: http://localhost:%d", cfg.ServerPort)
	log.Printf("[Main] ✅ Слушатель сканера активен. Ожидание штрихкодов...")

	// 8. Запуск графического интерфейса (закрытие окна полностью завершает программу)
	if *noGUI {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
	} else if *classicGUI {
		RunGUI(cfg, db, ozon, printer, hookMgr, server, logBuf)
	} else {
		RunDesktopApp(cfg, dataDir, func() {
			RunGUI(cfg, db, ozon, printer, hookMgr, server, logBuf)
		})
	}

	log.Printf("[Main] Завершение работы служб...")
	hookMgr.Stop()
	log.Printf("[Main] Программа остановлена.")
}
