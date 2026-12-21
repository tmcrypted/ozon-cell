<div align="center">

# 📦 Ozon Ячейка / Ozon Cell — Автоматизация приемки КГТ и печати этикеток для ПВЗ Ozon

**Windows 10 / 11 GUI-приложение на Go + Chrome Extension (Manifest V3) для ускоренной приемки крупногабаритных (КГТ) и обычных товаров в Ozon Turbo-PVZ с мгновенной печатью термоэтикеток (40×30 и 58×40 мм) на Xprinter XP-365B и встроенным редактором стикеров.**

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
- **🌐 Встроенный веб-дашборд (`http://localhost:8080`):** интерактивная карта ячеек в реальном времени, печать QR-триггеров и крупных табличек диапазонов, журнал операций и симулятор сканирования.
- **✏️ Мини-редактор стикеров (`http://localhost:8080/editor`):** печать любых произвольных наклеек под выбранный формат (`40×30`, `58×40` или свой размер в мм) с перетаскиванием текста и выбором числа копий.
- **💾 Сохранение настроек при обновлениях:** `config.json` и `kgt.db` автоматически хранятся в `%APPDATA%\OzonCell\` (с автоматической миграцией старых файлов рядом с `kgt-agent.exe`).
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
├── main.go                 # Точка входа, загрузка конфигурации и запуск сервисов
├── hook.go                 # Windows WH_KEYBOARD_LL перехватчик сканера и конечный автомат
├── ozon.go                 # Клиент Ozon Turbo-PVZ API (3-шаговая приемка и синхронизация)
├── db.go                   # Хранилище SQLite (ячейки, история операций, сессия)
├── printer.go              # Генератор TSPL-команд, печать через WinSpool / Mock
├── voice.go                # Звуковые сигналы и голосовое озвучивание Windows SAPI
├── gui.go                  # Графическое окно приложения (статус, кнопки, журнал событий)
├── server.go               # Встроенный HTTP-сервер, веб-дашборд и настройки диапазонов
├── regular/                # Модуль автоматической печати для обычных посылок
├── extension/              # Chrome Extension (Manifest V3) для перехвата сессии Turbo-PVZ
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

### 2. Установка Chrome Extension
1. Откройте в браузере `chrome://extensions/`.
2. Включите **«Режим разработчика»** (Developer mode).
3. Нажмите **«Загрузить распакованное расширение»** (Load unpacked) и выберите папку `extension/`.
4. Откройте вкладку `https://turbo-pvz.ozon.ru` — расширение автоматически передаст сессию агенту.

### 3. Запуск программы
Перед началом приемки просто запустите **`kgt-agent.exe`** двойным кликом:
- Откроется графическое окно **«Ozon Cell — Автоматизация приемки ПВЗ»** со статусом принтера, Ozon, ячеек и кнопкой **«Открыть панель и настройки»** (`http://localhost:8080`).
- По завершении работы просто закройте окно программы крестиком `✕` — программа полностью остановится (никаких скрытых фоновых процессов).

**Флаги командной строки:**
- `-config path/to/config.json` — путь к файлу настроек (по умолчанию `config.json`).
- `-db path/to/kgt.db` — путь к файлу SQLite БД (по умолчанию `kgt.db`).
- `-mock-printer` — режим эмуляции принтера (вывод TSPL в лог без физической печати).
- `-no-gui` — запуск без графического окна (для отладки).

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

---

## 📦 Сценарий работы оператора ПВЗ

1. **Обычный режим (`IDLE`):** сканер работает штатно в браузере. При включенном модуле `regular_parcels` для обычных посылок автоматически печатаются стикеры полок.
2. **Активация КГТ (`WAITING_KGT`):** оператор сканирует управляющий QR-код нужной зоны (например, `KGT_20_50`). Агент перехватывает ввод и подает звуковой сигнал.
3. **Приемка посылки:** оператор сканирует штрихкод коробки Ozon. Агент резервирует первую свободную ячейку в SQLite, мгновенно печатает термоэтикетку на Xprinter и асинхронно привязывает посылку в Ozon Turbo-PVZ.

---

## 🛠️ API эндпоинты

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/` | Веб-дашборд оператора |
| `POST` | `/api/v1/auth` | Прием токена и cookies от Chrome Extension |
| `GET` | `/api/v1/status` | Статус агента, карта ячеек и состояние сессии |
| `POST` | `/api/v1/sync` | Синхронизация занятых ячеек с Ozon Turbo-PVZ |
| `POST` | `/api/v1/test-print` | Печать тестовой этикетки 58×40 мм |
| `POST` | `/api/v1/cells/free` | Ручное освобождение ячейки (`{"name": "КГТ-24"}`) |
| `POST` | `/api/v1/cells/occupy` | Ручное занятие ячейки (`{"name": "КГТ-24", "barcode": "..."}`) |
| `POST` | `/api/v1/scan-simulate` | Симуляция сканирования из браузера (`{"barcode": "..."}`) |
| `GET` | `/api/v1/history` | Журнал последних 50 операций |
| `GET` / `POST` | `/api/v1/qr/list`, `/api/v1/qr/print` | Генерация и печать QR-триггеров диапазонов |
| `GET` / `POST` | `/api/v1/ranges/large-list`, `/api/v1/ranges/print-large` | Печать крупных складских этикеток зон КГТ |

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
