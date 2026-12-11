package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// Cell представляет модель ячейки склада КГТ
type Cell struct {
	ID          int64     `json:"id"`
	OzonID      int64     `json:"ozon_id"`
	Name        string    `json:"name"`
	Barcode     string    `json:"barcode"`
	Status      string    `json:"status"` // "free" или "occupied"
	ItemBarcode string    `json:"item_barcode"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// HistoryEntry представляет запись в журнале действий
type HistoryEntry struct {
	ID          int64     `json:"id"`
	Action      string    `json:"action"`
	CellName    string    `json:"cell_name"`
	ItemBarcode string    `json:"item_barcode"`
	Details     string    `json:"details"`
	CreatedAt   time.Time `json:"created_at"`
}

// DBManager управляет подключением к SQLite
type DBManager struct {
	db *sql.DB
	mu sync.RWMutex
}

// NewDBManager инициализирует соединение с базой данных SQLite
func NewDBManager(dbPath string, cellRanges []CellRangeConfig) (*DBManager, error) {
	dsn := fmt.Sprintf("%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия SQLite: %w", err)
	}

	db.SetMaxOpenConns(1)

	mgr := &DBManager{db: db}
	if err := mgr.createTables(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ошибка создания таблиц: %w", err)
	}

	if err := mgr.seedCells(cellRanges); err != nil {
		db.Close()
		return nil, fmt.Errorf("ошибка начальной инициализации ячеек: %w", err)
	}

	return mgr, nil
}

// createTables создает необходимые таблицы в SQLite
func (m *DBManager) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS cells (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ozon_id INTEGER DEFAULT 0,
		name TEXT UNIQUE NOT NULL,
		barcode TEXT DEFAULT '',
		status TEXT NOT NULL DEFAULT 'free',
		item_barcode TEXT DEFAULT '',
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS auth_state (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		bearer_token TEXT DEFAULT '',
		cookies TEXT DEFAULT '',
		user_agent TEXT DEFAULT '',
		headers_json TEXT DEFAULT '{}',
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		action TEXT NOT NULL,
		cell_name TEXT DEFAULT '',
		item_barcode TEXT DEFAULT '',
		details TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_cells_status ON cells(status);
	`
	if _, err := m.db.Exec(schema); err != nil {
		return err
	}

	// Миграции для существующих БД
	_, _ = m.db.Exec("ALTER TABLE cells ADD COLUMN ozon_id INTEGER DEFAULT 0")
	_, _ = m.db.Exec("ALTER TABLE cells ADD COLUMN barcode TEXT DEFAULT ''")

	return nil
}

// seedCells заполняет таблицу ячейками из конфигурации, если они отсутствуют
func (m *DBManager) seedCells(cellRanges []CellRangeConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO cells (name, status, item_barcode, updated_at) VALUES (?, 'free', '', CURRENT_TIMESTAMP)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, cr := range cellRanges {
		for i := cr.Start; i <= cr.End; i++ {
			cellName := fmt.Sprintf("%s%d", cr.Prefix, i)
			if _, err := stmt.Exec(cellName); err != nil {
				return fmt.Errorf("ошибка вставки ячейки %s: %w", cellName, err)
			}
		}
	}

	return tx.Commit()
}

// SyncCellRanges обновляет набор ячеек в БД при изменении диапазонов в настройках:
// добавляет новые ячейки и удаляет свободные ячейки, не входящие ни в один диапазон (занятые сохраняются).
func (m *DBManager) SyncCellRanges(cellRanges []CellRangeConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	validNames := make(map[string]bool)
	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO cells (name, status, item_barcode, updated_at) VALUES (?, 'free', '', CURRENT_TIMESTAMP)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, cr := range cellRanges {
		for i := cr.Start; i <= cr.End; i++ {
			cellName := fmt.Sprintf("%s%d", cr.Prefix, i)
			validNames[cellName] = true
			if _, err := stmt.Exec(cellName); err != nil {
				return fmt.Errorf("ошибка вставки ячейки %s: %w", cellName, err)
			}
		}
	}

	rows, err := tx.Query(`SELECT name FROM cells WHERE status = 'free'`)
	if err != nil {
		return err
	}
	var toDelete []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			if !validNames[name] {
				toDelete = append(toDelete, name)
			}
		}
	}
	rows.Close()

	if len(toDelete) > 0 {
		delStmt, err := tx.Prepare(`DELETE FROM cells WHERE name = ? AND status = 'free'`)
		if err != nil {
			return err
		}
		defer delStmt.Close()
		for _, name := range toDelete {
			if _, err := delStmt.Exec(name); err != nil {
				return fmt.Errorf("ошибка удаления свободной ячейки %s: %w", name, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("[DB] Синхронизированы диапазоны ячеек: активно=%d, удалено свободных вне диапазонов=%d", len(validNames), len(toDelete))
	return nil
}

// BulkUpdateShelves обновляет Ozon ID и штрихкоды для ячеек на основе ответа /api2/address-storage/Movement/shelves
func (m *DBManager) BulkUpdateShelves(shelves []OzonShelf) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`UPDATE cells SET ozon_id = ?, barcode = ?, updated_at = CURRENT_TIMESTAMP WHERE name = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	matchedCount := 0
	for _, s := range shelves {
		res, err := stmt.Exec(s.ID, s.Barcode, s.Address)
		if err == nil {
			if count, _ := res.RowsAffected(); count > 0 {
				matchedCount++
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("[DB] Обновлены Ozon ID для %d ячеек склада.", matchedCount)
	return nil
}

// GetTrackedShelfIDs возвращает список строковых Ozon ID для ячеек и карту id -> name
func (m *DBManager) GetTrackedShelfIDs() ([]string, map[int64]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	query := `SELECT ozon_id, name FROM cells WHERE ozon_id > 0`
	rows, err := m.db.Query(query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var elementIDs []string
	idToName := make(map[int64]string)

	for rows.Next() {
		var ozonID int64
		var name string
		if err := rows.Scan(&ozonID, &name); err != nil {
			return nil, nil, err
		}
		elementIDs = append(elementIDs, strconv.FormatInt(ozonID, 10))
		idToName[ozonID] = name
	}

	return elementIDs, idToName, nil
}

// GetNextFreeCell возвращает первую свободную ячейку (с наименьшим ID)
// Если передан rangeCfg, ищет свободную ячейку только внутри этого диапазона
func (m *DBManager) GetNextFreeCell(rangeCfg *CellRangeConfig) (*Cell, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var query string
	var args []interface{}

	if rangeCfg != nil {
		var names []string
		for i := rangeCfg.Start; i <= rangeCfg.End; i++ {
			names = append(names, fmt.Sprintf("%s%d", rangeCfg.Prefix, i))
		}
		if len(names) > 0 {
			placeholders := make([]string, len(names))
			for i, n := range names {
				placeholders[i] = "?"
				args = append(args, n)
			}
			query = fmt.Sprintf(`SELECT id, ozon_id, name, barcode, status, item_barcode, updated_at FROM cells WHERE status = 'free' AND name IN (%s) ORDER BY id ASC LIMIT 1`, strings.Join(placeholders, ","))
		}
	}

	if query == "" {
		query = `SELECT id, ozon_id, name, barcode, status, item_barcode, updated_at FROM cells WHERE status = 'free' ORDER BY id ASC LIMIT 1`
	}

	row := m.db.QueryRow(query, args...)

	var c Cell
	var updatedAtRaw interface{}
	err := row.Scan(&c.ID, &c.OzonID, &c.Name, &c.Barcode, &c.Status, &c.ItemBarcode, &updatedAtRaw)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	c.UpdatedAt = parseDBTime(updatedAtRaw)
	return &c, nil
}

// GetCellByName возвращает ячейку по её имени
func (m *DBManager) GetCellByName(name string) (*Cell, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	query := `SELECT id, ozon_id, name, barcode, status, item_barcode, updated_at FROM cells WHERE name = ? LIMIT 1`
	row := m.db.QueryRow(query, name)

	var c Cell
	var updatedAtRaw interface{}
	err := row.Scan(&c.ID, &c.OzonID, &c.Name, &c.Barcode, &c.Status, &c.ItemBarcode, &updatedAtRaw)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	c.UpdatedAt = parseDBTime(updatedAtRaw)
	return &c, nil
}

// MarkCellOccupied помечает ячейку как занятую и привязывает штрихкод товара
func (m *DBManager) MarkCellOccupied(cellName string, barcode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	query := `UPDATE cells SET status = 'occupied', item_barcode = ?, updated_at = CURRENT_TIMESTAMP WHERE name = ?`
	res, err := m.db.Exec(query, barcode, cellName)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("ячейка %s не найдена", cellName)
	}

	m.logHistory("occupy", cellName, barcode, "Ячейка локально занята товаром")
	return nil
}

// MarkCellFree освобождает ячейку
func (m *DBManager) MarkCellFree(cellName string, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	query := `UPDATE cells SET status = 'free', item_barcode = '', updated_at = CURRENT_TIMESTAMP WHERE name = ?`
	res, err := m.db.Exec(query, cellName)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("ячейка %s не найдена", cellName)
	}

	details := "Ячейка освобождена"
	if reason != "" {
		details = fmt.Sprintf("Ячейка освобождена: %s", reason)
	}
	m.logHistory("free", cellName, "", details)
	return nil
}

// GetAllCells возвращает список всех ячеек
func (m *DBManager) GetAllCells() ([]Cell, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	query := `SELECT id, ozon_id, name, barcode, status, item_barcode, updated_at FROM cells ORDER BY id ASC`
	rows, err := m.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cells []Cell
	for rows.Next() {
		var c Cell
		var updatedAtRaw interface{}
		if err := rows.Scan(&c.ID, &c.OzonID, &c.Name, &c.Barcode, &c.Status, &c.ItemBarcode, &updatedAtRaw); err != nil {
			return nil, err
		}
		c.UpdatedAt = parseDBTime(updatedAtRaw)
		cells = append(cells, c)
	}

	return cells, nil
}

// BulkSyncWithOzon обновляет состояние ячеек на основе данных из отчета Ozon
func (m *DBManager) BulkSyncWithOzon(occupiedCellsMap map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE cells SET status = 'free', item_barcode = '', updated_at = CURRENT_TIMESTAMP`); err != nil {
		return err
	}

	stmt, err := tx.Prepare(`
		UPDATE cells 
		SET status = 'occupied', item_barcode = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE name = ? 
		   OR (ozon_id > 0 AND ozon_id = ?) 
		   OR (barcode != '' AND barcode = ?)
		   OR LOWER(REPLACE(REPLACE(name, '-', ''), ' ', '')) = LOWER(REPLACE(REPLACE(?, '-', ''), ' ', ''))
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	occupiedCount := 0
	for key, barcode := range occupiedCellsMap {
		var ozonID int64
		if id, err := strconv.ParseInt(key, 10, 64); err == nil {
			ozonID = id
		}

		res, err := stmt.Exec(barcode, key, ozonID, key, key)
		if err == nil {
			if count, _ := res.RowsAffected(); count > 0 {
				occupiedCount++
				log.Printf("[DB] Ячейка '%s' успешно помечена как занятая в БД (ШК: %s)", key, barcode)
			} else {
				log.Printf("[DB:WARN] Не найдена ячейка в БД для ключа '%s' (ШК: %s)", key, barcode)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	m.logHistory("sync_ozon", "", "", fmt.Sprintf("Синхронизация с Ozon: занято %d ячеек", occupiedCount))
	log.Printf("[DB] Синхронизация с Ozon завершена. Занято %d ячеек.", occupiedCount)
	return nil
}

// SaveAuth сохраняет актуальные учетные данные авторизации
func (m *DBManager) SaveAuth(auth *AuthData) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	headersJSON, _ := json.Marshal(auth.Headers)
	query := `
	INSERT INTO auth_state (id, bearer_token, cookies, user_agent, headers_json, updated_at)
	VALUES (1, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	ON CONFLICT(id) DO UPDATE SET
		bearer_token = excluded.bearer_token,
		cookies = excluded.cookies,
		user_agent = excluded.user_agent,
		headers_json = excluded.headers_json,
		updated_at = CURRENT_TIMESTAMP
	`
	_, err := m.db.Exec(query, auth.BearerToken, auth.Cookies, auth.UserAgent, string(headersJSON))
	return err
}

// LoadAuth загружает сохраненные учетные данные авторизации
func (m *DBManager) LoadAuth() (*AuthData, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	query := `SELECT bearer_token, cookies, user_agent, headers_json FROM auth_state WHERE id = 1`
	row := m.db.QueryRow(query)

	var auth AuthData
	var headersJSON string
	err := row.Scan(&auth.BearerToken, &auth.Cookies, &auth.UserAgent, &headersJSON)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if headersJSON != "" {
		_ = json.Unmarshal([]byte(headersJSON), &auth.Headers)
	}

	return &auth, nil
}

// LogHistory записывает событие в историю
func (m *DBManager) LogHistory(action, cellName, barcode, details string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logHistory(action, cellName, barcode, details)
}

func (m *DBManager) logHistory(action, cellName, barcode, details string) {
	query := `INSERT INTO history (action, cell_name, item_barcode, details, created_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)`
	_, _ = m.db.Exec(query, action, cellName, barcode, details)
}

// GetRecentHistory возвращает последние N записей журнала
func (m *DBManager) GetRecentHistory(limit int) ([]HistoryEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if limit <= 0 {
		limit = 50
	}

	query := `SELECT id, action, cell_name, item_barcode, details, created_at FROM history ORDER BY id DESC LIMIT ?`
	rows, err := m.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []HistoryEntry
	for rows.Next() {
		var e HistoryEntry
		var createdAtRaw interface{}
		if err := rows.Scan(&e.ID, &e.Action, &e.CellName, &e.ItemBarcode, &e.Details, &createdAtRaw); err != nil {
			return nil, err
		}
		e.CreatedAt = parseDBTime(createdAtRaw)
		entries = append(entries, e)
	}

	return entries, nil
}

// parseDBTime корректно парсит временные метки из SQLite
func parseDBTime(raw interface{}) time.Time {
	if raw == nil {
		return time.Now()
	}

	switch v := raw.(type) {
	case time.Time:
		return v
	case string:
		formats := []string{
			"2006-01-02 15:04:05",
			"2006-01-02T15:04:05Z",
			"2006-01-02T15:04:05.999999999Z07:00",
			time.RFC3339,
			time.RFC3339Nano,
		}
		for _, f := range formats {
			if t, err := time.Parse(f, v); err == nil {
				return t
			}
		}
	}
	return time.Now()
}

// Close закрывает соединение с БД
func (m *DBManager) Close() error {
	return m.db.Close()
}
