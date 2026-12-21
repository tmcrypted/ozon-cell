<div align="center">

# 📦 Ozon Cell — Автоматизация приемки КГТ и печати этикеток для ПВЗ Ozon

**Полноценное десктоп-приложение для Windows 10 / 11 (Go + WebView2) + встроенное Chrome Extension (Manifest V3) для ускоренной приемки крупногабаритных (КГТ) и обычных товаров в Ozon Turbo-PVZ с печатью термоэтикеток (40×30 и 58×40 мм) на Xprinter XP-365B и редактором стикеров.**

🌐 **Страница скачивания и инструкция:** [tmcrypted.github.io/ozon-cell](https://tmcrypted.github.io/ozon-cell/)  
🧊 **Архив для Windows 7 (заморожен):** [tmcrypted/ozon-cell-win7](https://github.com/tmcrypted/ozon-cell-win7)

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%20x64-0078D6?style=for-the-badge&logo=windows&logoColor=white)](#)
[![Chrome Extension](https://img.shields.io/badge/Chrome%20Extension-Manifest%20V3-4285F4?style=for-the-badge&logo=googlechrome&logoColor=white)](#)
[![Printer](https://img.shields.io/badge/Printer-TSPL%20%2F%20Xprinter-FF6B00?style=for-the-badge)](#)
[![License: MIT](https://img.shields.io/badge/License-MIT-22C55E?style=for-the-badge)](LICENSE)

[Возможности](#-ключевые-возможности) •
[Архитектура](#️-архитектура) •
[Быстрый старт](#-быстрый-старт) •
[Конфигурация](#️-настройка-configjson) •
[API](#-api-эндпоинты) •
[Автор](#-автор-и-контакты)

</div>

---

## ✨ Ключевые возможности

- **⚡ Мгновенная приемка КГТ по зонам:** перехват USB-сканера штрихкодов через низкоуровневый Windows Hook (`WH_KEYBOARD_LL`) с поддержкой нескольких диапазонов ячеек (`КГТ-1..19`, `КГТ-20..50` и т.д.) и активацией по QR-триггерам.
- **🖨️ Прямая RAW TSPL печать (`winspool.drv`):** отправка готовых этикеток `58×40 мм` с крупным номером ячейки, датой и QR-кодом на термопринтер Xprinter XP-365B за миллисекунды — без системных диалогов.
- **📦 Модуль обычных посылок (`regular`):** автоматическая печать стикеров с номером полки при обычной приемке с защитой от дубликатов.
- **🔐 Прозрачная авторизация (Chrome Extension MV3):** расширение автоматически считывает активную сессию `turbo-pvz.ozon.ru` и передает ее локальному Go-агенту.
- **🔄 3-шаговая синхронизация с Ozon API:** фоновая привязка посылки к выбранной полке в Ozon Turbo-PVZ с автоматическим откатом ячейки при ошибке.
- **🔊 Звуковая и голосовая индикация:** сигналы `Beep` + оффлайн голосовое озвучивание номера ячейки (Windows SAPI).
- **🖥️ Полноценное десктоп-окно (WebView2, pure Go + Per-Monitor V2 DPI):** современный тёмный интерфейс с боковым меню прямо внутри окна `Ozon Cell` (Обзор и КГТ, Стикеры, QR и зоны, Расширение, Настройки, Журнал и живые логи), чётким отображением на HiDPI-ноутбуках (125% / 150% / 200%) и fallback на классическое Win32-окно.
- **🟢 Работа в системном трее:** нажатие `✕` сворачивает программу в трей без прерывания работы сканера; возврат — кликом по иконке (или повторным запуском `kgt-agent.exe`), полный выход — кнопкой **«⛔ Закрыть программу»** или через меню трея.
- **📡 Честный статус синхронизации с Ozon:** интерфейс разделяет живой сигнал от браузерного расширения, наличие старой сессии в БД и реальный результат синхронизации API (ошибки 401/403/редиректа отображаются сразу).
- **🧩 Встроенное расширение (`//go:embed`):** при каждом запуске `kgt-agent.exe` автоматически распаковывает и обновляет расширение в постоянную папку `%APPDATA%\OzonCell\extension` (достаточно подключить один раз по мастеру внутри приложения).
- **✏️ Мини-редактор стикеров (вкладка «Стикеры» и `/editor`):** печать любых произвольных наклеек под выбранный формат (`40×30`, `58×40` или свой размер в мм) с перетаскиванием текста, рамкой и выбором числа копий.
- **💾 Сохранение настроек при обновлениях:** `config.json` и `kgt.db` автоматически хранятся в `%APPDATA%\OzonCell\` (с автоматической миграцией старых файлов рядом с `kgt-agent.exe`).
- **🔄 Обновление в 1 клик по согласию (GitHub Releases):** программа сама не обновляется — она проверяет новые релизы (при запуске и раз в 6 часов, с `ETag` и резервным `update.json` без лимитов API), настойчиво предлагает обновиться (автопоказ окна «Что нового», пульсирующий бейдж в шапке, баннер и уведомление в трее) и только после клика пользователя скачивает нужную сборку (`x64`/`x86`) с проверкой `SHA-256` и PE-заголовка, подменяет `.exe` с откатом при ошибке и перезапускается.
- **🗂️ Простая настройка зон КГТ:** пользователь задаёт только название, префикс и диапазон `От`/`До` — все QR-триггеры генерируются и сохраняются автоматически.
- **🗄️ Встроенная SQLite БД (`modernc.org/sqlite`):** автономная работа без CGO и внешних серверов БД.

---

## 🏗️ Архитектура

```mermaid
flowchart LR
    Scanner[USB-сканер ШК] -->|WH_KEYBOARD_LL| Agent[Go Agent<br/>Windows Background]
    Browser[Chrome / Яндекс.Браузер<br/>turbo-pvz.ozon.ru] -->|Auth Bridge Extension<br/>POST /api/v1/auth| Agent
    Agent -->|RAW TSPL<br/>winspool.drv| Printer[Термопринтер<br/>Xprinter XP-365B]
    Agent <-->|Локальное резервирование| DB[(SQLite<br/>kgt.db)]
    Agent <-->|3-шаговая приемка| OzonAPI[Ozon Turbo-PVZ API]
    Agent -->|HTTP :8080| UI[Веб-дашборд оператора]
```

---

## 📁 Структура проекта

```text
.
├── main.go                 # Точка входа, DPI-инициализация, загрузка конфига и запуск сервисов
├── desktop.go              # Десктоп-окно WebView2 (тёмная рамка, HiDPI, fallback на Win32)
├── desktop_ui.go           # Единый интерфейс (Обзор, Стикеры, QR, Расширение, Настройки, Логи)
├── tray.go                 # Системный трей Windows (tray_amd64.go / tray_386.go)
├── updater.go              # Бесплатное автообновление через GitHub Releases (SHA-256, fallback)
├── updater_windows.go      # Win32 ожидание выхода старого процесса при перезапуске
├── paths.go                # Постоянное хранилище %APPDATA%\OzonCell\ и авто-миграция
├── extension_embed.go      # Встраивание и авто-синхронизация расширения (//go:embed)
├── editor.go               # API печати кастомных стикеров и отдельная страница /editor
├── hook.go                 # Windows WH_KEYBOARD_LL перехватчик сканера и конечный автомат
├── ozon.go                 # Клиент Ozon Turbo-PVZ API и честный статус синхронизации
├── db.go                   # Хранилище SQLite (ячейки, история операций, сессия)
├── printer.go              # Генератор TSPL-команд, печать через WinSpool / Mock
├── voice.go                # Звуковые сигналы и голосовое озвучивание Windows SAPI
├── gui.go                  # Запасное классическое Win32-окно и защита от повторного запуска
├── server.go               # Встроенный HTTP-сервер и REST API
├── regular/                # Модуль автоматической печати для обычных посылок
├── extension/              # Chrome Extension (Manifest V3), вшиваемое внутрь kgt-agent.exe
├── docs/                   # Лендинг GitHub Pages (tmcrypted.github.io/ozon-cell)
└── config.example.json     # Шаблон конфигурации зон, триггеров и принтера
```

---

## 🚀 Быстрый старт

### Требования
- **OS:** Windows 10 / 11 (x64)
- **Go:** 1.25+ (для сборки из исходников)
- **Браузер:** Google Chrome / Яндекс.Браузер / Edge
- **Принтер:** Xprinter XP-365B или любой совместимый TSPL термопринтер (`58×40 мм`)

### 1. Сборка и настройка
```powershell
git clone https://github.com/tmcrypted/ozon-cell.git
cd ozon-cell

# Скопируйте шаблон конфигурации и настройте диапазоны ячеек под ваш ПВЗ
Copy-Item config.example.json config.json

# Соберите бинарный файл
go build -o kgt-agent.exe .
```

### 2. Запуск программы
Перед началом приемки просто запустите **`kgt-agent.exe`** двойным кликом:
- Откроется тёмное десктоп-окно **`Ozon Cell`** со всеми разделами (Обзор и КГТ, Стикеры, QR и зоны, Расширение, Настройки, Журнал и логи).
- Программа сама распакует и будет обновлять расширение в постоянной папке **`%APPDATA%\OzonCell\extension`**, а настройки и базу сохранит в **`%APPDATA%\OzonCell\`**.
- Крестик `✕` сворачивает программу в системный трей (сканер продолжает работать). Для полного выхода нажмите **«⛔ Закрыть программу»** или выберите **«Закрыть программу»** в меню трея.

### 3. Подключение Chrome Extension (один раз)
1. Откройте вкладку **«🧩 Расширение»** внутри `Ozon Cell` и нажмите **«📋 Скопировать путь»** (`%APPDATA%\OzonCell\extension`).
2. Откройте в браузере `chrome://extensions/` → включите **«Режим разработчика»** → **«Загрузить распакованное»** → вставьте скопированный путь.
3. Откройте вкладку `https://turbo-pvz.ozon.ru` — индикатор в шапке `Ozon Cell` загорится зелёным **«✅ Ozon: подключено»**.

**Флаги командной строки:**
- `-config path/to/config.json` — путь к файлу настроек (по умолчанию `%APPDATA%\OzonCell\config.json`).
- `-db path/to/kgt.db` — путь к файлу SQLite БД (по умолчанию `%APPDATA%\OzonCell\kgt.db`).
- `-mock-printer` — режим эмуляции принтера (вывод TSPL в лог без физической печати).
- `-classic-gui` — запуск запасного классического Win32-окна вместо WebView2.
- `-no-gui` — запуск без графического окна (для отладки).
- `-app-version vX.Y.Z` — переопределение текущей версии (для локальной проверки автообновлений).

---

## ⚙️ Настройка `config.json`

Полный пример доступен в [`config.example.json`](config.example.json). Основные параметры:

| Параметр | Описание | По умолчанию |
|---|---|---|
| `server_port` | Порт локального веб-дашборда и API | `8080` |
| `printer_name` | Точное имя принтера в системе Windows | `"Xprinter XP-365B"` |
| `printer_mode` | Режим печати: `"winspool"`, `"powershell"`, `"mock"` | `"winspool"` |
| `cell_ranges` | Массив зон КГТ (название, префикс, `start`..`end`, `trigger_codes`) | — |
| `continuous_scan` | Серийное сканирование без повторного триггера | `false` |
| `inactivity_timeout_seconds` | Таймаут автосброса режима ожидания КГТ | `30` |
| `sound_enabled` / `voice_enabled` | Звуковые сигналы и голосовая озвучка номера ячейки | `true` / `true` |
| `regular_parcels` | Настройки автопечати для обычных посылок | `enabled: true` |
| `auto_check_updates` | Автоматическая проверка обновлений на GitHub Releases | `true` |
| `skipped_version` | Версия обновления, уведомления о которой пропущены | `""` |

---

## 📦 Сценарий работы оператора ПВЗ

1. **Обычный режим (`IDLE`):** сканер работает штатно в браузере. При включенном модуле `regular_parcels` для обычных посылок автоматически печатаются стикеры полок.
2. **Активация КГТ (`WAITING_KGT`):** оператор сканирует управляющий QR-код нужной зоны (например, `KGT_20_50`). Агент перехватывает ввод и подает звуковой сигнал.
3. **Приемка посылки:** оператор сканирует штрихкод коробки Ozon. Агент резервирует первую свободную ячейку в SQLite, мгновенно печатает термоэтикетку на Xprinter и асинхронно привязывает посылку в Ozon Turbo-PVZ.

---

## 🛠️ API эндпоинты

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/` | Единый десктоп-интерфейс Ozon Cell |
| `GET` | `/editor` | Отдельная страница редактора стикера |
| `POST` | `/api/v1/sticker/print` | Печать произвольного стикера (PNG → TSPL BITMAP) |
| `POST` | `/api/v1/auth` | Прием токена и cookies от Chrome Extension |
| `GET` | `/api/v1/status` | Статус агента, реальный `ozon_sync`, карта ячеек, пути |
| `POST` | `/api/v1/sync` | Синхронизация занятых ячеек с Ozon Turbo-PVZ |
| `POST` | `/api/v1/test-print` | Печать тестовой этикетки |
| `POST` | `/api/v1/cells/free` | Ручное освобождение ячейки (`{"name": "КГТ-24"}`) |
| `POST` | `/api/v1/cells/occupy` | Ручное занятие ячейки (`{"name": "КГТ-24", "barcode": "..."}`) |
| `POST` | `/api/v1/scan-simulate` | Симуляция сканирования из интерфейса (`{"barcode": "..."}`) |
| `GET` | `/api/v1/history` | Журнал последних 50 операций |
| `GET` | `/api/v1/logs` | Живые технические логи агента |
| `GET` / `POST` | `/api/v1/qr/list`, `/api/v1/qr/print` | Генерация и печать QR-триггеров диапазонов |
| `GET` / `POST` | `/api/v1/ranges/large-list`, `/api/v1/ranges/print-large` | Печать крупных складских этикеток зон КГТ |
| `POST` | `/api/v1/extension/open-folder` | Открыть папку `%APPDATA%\OzonCell\extension` в Проводнике |
| `POST` | `/api/v1/appdata/open-folder` | Открыть папку `%APPDATA%\OzonCell` в Проводнике |
| `POST` | `/api/v1/app/quit` | Полное завершение работы приложения |
| `GET` | `/api/v1/update/status` | Статус и прогресс автообновления (только локальный UI) |
| `POST` | `/api/v1/update/check` | Принудительная проверка обновлений (только локальный UI) |
| `POST` | `/api/v1/update/install` | Скачивание, проверка SHA-256, замена `.exe` и перезапуск (только локальный UI) |
| `POST` | `/api/v1/update/skip` | Пропуск уведомления о конкретной версии или сброс пропуска |
| `POST` | `/api/v1/update/open-release` | Открытие страницы релиза на GitHub в браузере |

---

## 🧪 Тестирование

```powershell
go vet ./...
go test -v ./...
```

---

## 👤 Автор и контакты

Разработал **Тимофей Гарский**

[![Telegram](https://img.shields.io/badge/Telegram-@timfroz-26A5E4?style=for-the-badge&logo=telegram&logoColor=white)](https://t.me/timfroz)
[![Email](https://img.shields.io/badge/Email-timothygarskiy@gmail.com-EA4335?style=for-the-badge&logo=gmail&logoColor=white)](mailto:timothygarskiy@gmail.com)
[![GitHub](https://img.shields.io/badge/GitHub-tmcrypted-181717?style=for-the-badge&logo=github&logoColor=white)](https://github.com/tmcrypted)

---

## 📄 Лицензия

Проект распространяется под лицензией [MIT](LICENSE).
