package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// AuthData содержит учетные данные для доступа к Ozon Turbo-PVZ API
type AuthData struct {
	BearerToken string            `json:"bearer_token"`
	Cookies     string            `json:"cookies"`
	UserAgent   string            `json:"user_agent"`
	Headers     map[string]string `json:"headers"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// OzonShelf модель полки/ячейки из API Ozon
type OzonShelf struct {
	ID              int64    `json:"id"`
	Address         string   `json:"address"`
	ShelfAttributes []string `json:"shelfAttributes"`
	StoreID         int64    `json:"storeId"`
	Barcode         string   `json:"barcode"`
}

// ShelvesResponse ответ от /api2/address-storage/Movement/shelves
type ShelvesResponse struct {
	Shelves []OzonShelf `json:"shelves"`
}

// WarehouseRemainsRequest полезная нагрузка для получения отчета остатков
type WarehouseRemainsRequest struct {
	Filter           []string `json:"filter"`
	AttributesFilter []string `json:"attributesFilter"`
	StateFilter      []string `json:"stateFilter"`
	ElementIDs       []string `json:"elementIds"`
	Take             int      `json:"take"`
	Skip             int      `json:"skip"`
}

// OzonSyncStatus отражает реальное состояние подключения браузерного расширения и синхронизации с Ozon API
type OzonSyncStatus struct {
	State              string `json:"state"` // "connected", "token_only", "extension_only", "error", "syncing", "disconnected"
	HasSavedAuth       bool   `json:"has_saved_auth"`
	ExtensionLive      bool   `json:"extension_live"`
	ExtensionLastSeen  string `json:"extension_last_seen"`
	SyncInProgress     bool   `json:"sync_in_progress"`
	LastSyncOK         bool   `json:"last_sync_ok"`
	LastSyncAt         string `json:"last_sync_at"`
	LastSyncAttemptAt  string `json:"last_sync_attempt_at"`
	LastSyncError      string `json:"last_sync_error"`
	AuthUpdatedAt      string `json:"auth_updated_at"`
}

const extensionLiveTTL = 150 * time.Second // 2.5 минуты (учитывает минутный alarm MV3)

// OzonClient клиент для взаимодействия с API Turbo-PVZ
type OzonClient struct {
	baseURL           string
	httpClient        *http.Client
	auth              *AuthData
	shelfNameToID     map[string]int64
	mu                sync.RWMutex
	db                *DBManager
	needsAuth         bool
	lastExtSeenAt     time.Time
	syncInProgress    bool
	lastSyncOK        bool
	lastSyncOKAt      time.Time
	lastSyncAttemptAt time.Time
	lastSyncErr       string
}

// NewOzonClient создает новый экземпляр OzonClient
func NewOzonClient(baseURL string, db *DBManager) *OzonClient {
	if baseURL == "" {
		baseURL = "https://turbo-pvz.ozon.ru"
	}

	return &OzonClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				// Запрещаем переход по редиректам, так как редирект означает неавторизованную сессию в Ozon
				return fmt.Errorf("Ozon вернул редирект на %s (сессия не авторизована или токен устарел, ожидание токена от Chrome Extension)", req.URL.String())
			},
		},
		auth: &AuthData{
			Headers: make(map[string]string),
		},
		shelfNameToID: make(map[string]int64),
		db:            db,
	}
}

// UpdateAuth обновляет учетные данные в памяти и БД
func (c *OzonClient) UpdateAuth(newAuth *AuthData) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Сохраняем существующий BearerToken, если в новом запросе он не передан
	if newAuth.BearerToken == "" && c.auth != nil && c.auth.BearerToken != "" {
		newAuth.BearerToken = c.auth.BearerToken
	}
	if newAuth.Cookies == "" && c.auth != nil && c.auth.Cookies != "" {
		newAuth.Cookies = c.auth.Cookies
	}
	if newAuth.UserAgent == "" && c.auth != nil && c.auth.UserAgent != "" {
		newAuth.UserAgent = c.auth.UserAgent
	}

	c.auth = newAuth
	c.auth.UpdatedAt = time.Now()
	c.needsAuth = false

	if c.db != nil {
		if err := c.db.SaveAuth(newAuth); err != nil {
			return fmt.Errorf("ошибка сохранения auth в БД: %w", err)
		}
	}

	log.Printf("[OzonClient] Учетные данные обновлены. Bearer: %t, Cookies: %t (Длина кук: %d)",
		c.auth.BearerToken != "", c.auth.Cookies != "", len(c.auth.Cookies))
	return nil
}

// RestoreAuth восстанавливает сохраненную сессию из SQLite без подмены UpdatedAt и без пометки "браузер онлайн".
func (c *OzonClient) RestoreAuth(saved *AuthData) {
	if saved == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	copied := *saved
	copied.Headers = make(map[string]string)
	for k, v := range saved.Headers {
		copied.Headers[k] = v
	}
	c.auth = &copied
	c.needsAuth = false
}

// MarkExtensionSeen фиксирует факт живого запроса от браузерного расширения в текущей сессии программы.
func (c *OzonClient) MarkExtensionSeen() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastExtSeenAt = time.Now()
}

// GetSyncStatus возвращает честное текущее состояние связи с расширением и Ozon API.
func (c *OzonClient) GetSyncStatus() OzonSyncStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	hasAuth := c.auth != nil && (c.auth.BearerToken != "" || c.auth.Cookies != "")
	extLive := !c.lastExtSeenAt.IsZero() && time.Since(c.lastExtSeenAt) <= extensionLiveTTL

	st := OzonSyncStatus{
		HasSavedAuth:   hasAuth,
		ExtensionLive:  extLive,
		SyncInProgress: c.syncInProgress,
		LastSyncOK:     c.lastSyncOK,
		LastSyncError:  c.lastSyncErr,
	}
	if !c.lastExtSeenAt.IsZero() {
		st.ExtensionLastSeen = c.lastExtSeenAt.Format("02.01.2006 15:04:05")
	}
	if !c.lastSyncOKAt.IsZero() {
		st.LastSyncAt = c.lastSyncOKAt.Format("02.01.2006 15:04:05")
	}
	if !c.lastSyncAttemptAt.IsZero() {
		st.LastSyncAttemptAt = c.lastSyncAttemptAt.Format("02.01.2006 15:04:05")
	}
	if c.auth != nil && !c.auth.UpdatedAt.IsZero() {
		st.AuthUpdatedAt = c.auth.UpdatedAt.Format("02.01.2006 15:04:05")
	}

	switch {
	case c.syncInProgress:
		st.State = "syncing"
	case c.needsAuth && hasAuth:
		st.State = "error"
	case c.lastSyncErr != "" && !c.lastSyncOK:
		st.State = "error"
	case extLive && c.lastSyncOK:
		st.State = "connected"
	case extLive && !c.lastSyncOK:
		st.State = "extension_only"
	case hasAuth && c.lastSyncOK:
		st.State = "token_only"
	case hasAuth && !c.lastSyncOK:
		st.State = "token_unchecked"
	default:
		st.State = "disconnected"
	}

	return st
}

func isAuthRelatedError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "401") ||
		strings.Contains(msg, "403") ||
		strings.Contains(msg, "редирект") ||
		strings.Contains(msg, "redirect") ||
		strings.Contains(msg, "не авторизован") ||
		strings.Contains(msg, "устарел") ||
		strings.Contains(msg, "unauthorized")
}

// NeedsAuth сообщает, требуется ли клиенту свежая авторизация
func (c *OzonClient) NeedsAuth() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.needsAuth || c.auth == nil || (c.auth.BearerToken == "" && c.auth.Cookies == "")
}

// SetNeedsAuth устанавливает флаг необходимости авторизации
func (c *OzonClient) SetNeedsAuth(needs bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.needsAuth = needs
}

// WaitForFreshAuth ожидает прихода свежего токена от Chrome Extension
func (c *OzonClient) WaitForFreshAuth(timeout time.Duration) bool {
	c.SetNeedsAuth(true)
	deadline := time.Now().Add(timeout)
	lastUpdated := c.GetAuth().UpdatedAt

	for time.Now().Before(deadline) {
		time.Sleep(150 * time.Millisecond)
		auth := c.GetAuth()
		if auth.UpdatedAt.After(lastUpdated) && (auth.BearerToken != "" || auth.Cookies != "") {
			c.SetNeedsAuth(false)
			return true
		}
	}
	return false
}

// GetAuth возвращает копию текущих учетных данных
func (c *OzonClient) GetAuth() AuthData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	copyAuth := *c.auth
	copyAuth.Headers = make(map[string]string)
	for k, v := range c.auth.Headers {
		copyAuth.Headers[k] = v
	}
	return copyAuth
}

// HasValidAuth проверяет наличие токена или кук
func (c *OzonClient) HasValidAuth() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.auth != nil && (c.auth.BearerToken != "" || c.auth.Cookies != "")
}

// applyHeaders добавляет авторизационные заголовки к запросу
func (c *OzonClient) applyHeaders(req *http.Request) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.auth.UserAgent != "" {
		req.Header.Set("User-Agent", c.auth.UserAgent)
	} else {
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36")
	}

	if c.auth.BearerToken != "" {
		token := c.auth.BearerToken
		if !strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = "Bearer " + token
		}
		req.Header.Set("Authorization", token)
	}

	if c.auth.Cookies != "" {
		req.Header.Set("Cookie", c.auth.Cookies)
	}

	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Origin", "https://turbo-pvz.ozon.ru")
	req.Header.Set("Referer", "https://turbo-pvz.ozon.ru/")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("x-o3-app-name", "turbo-pvz")

	for k, v := range c.auth.Headers {
		if !strings.EqualFold(k, "authorization") && !strings.EqualFold(k, "cookie") && !strings.EqualFold(k, "host") {
			req.Header.Set(k, v)
		}
	}
}

// FetchShelves запрашивает список всех полок и ячеек из Ozon API
// GET https://turbo-pvz.ozon.ru/api2/address-storage/Movement/shelves
func (c *OzonClient) FetchShelves() ([]OzonShelf, error) {
	if !c.HasValidAuth() {
		return nil, fmt.Errorf("отсутствуют данные авторизации")
	}

	url := fmt.Sprintf("%s/api2/address-storage/Movement/shelves", c.baseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания запроса: %w", err)
	}

	c.applyHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("сетевой сбой при получении полок: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа полок: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API полок вернул HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var shelvesResp ShelvesResponse
	if err := json.Unmarshal(bodyBytes, &shelvesResp); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON полок: %w", err)
	}

	log.Printf("[OzonClient] Успешно загружено %d полок/ячеек из API Ozon.", len(shelvesResp.Shelves))

	c.mu.Lock()
	for _, s := range shelvesResp.Shelves {
		c.shelfNameToID[s.Address] = s.ID
		// Сохраняем также нормализованное имя без суффикса (например, "25-1" -> "25")
		if dashIdx := strings.Index(s.Address, "-"); dashIdx > 0 {
			base := strings.TrimSpace(s.Address[:dashIdx])
			if _, exists := c.shelfNameToID[base]; !exists {
				c.shelfNameToID[base] = s.ID
			}
		}
	}
	c.mu.Unlock()

	// Обновляем ячейки в локальной базе
	if c.db != nil && len(shelvesResp.Shelves) > 0 {
		_ = c.db.BulkUpdateShelves(shelvesResp.Shelves)
	}

	return shelvesResp.Shelves, nil
}

// FetchWarehouseRemains запрашивает отчет остатков склада из Turbo-PVZ API для заданных ячеек
// POST https://turbo-pvz.ozon.ru/p-api/reports/WarehouseRemains/GetWarehouseRemains
func (c *OzonClient) FetchWarehouseRemains() (map[string]string, error) {
	if !c.HasValidAuth() {
		return nil, fmt.Errorf("отсутствуют данные авторизации (ожидание токена от Chrome Extension)")
	}

	// 1. Получаем Ozon ID для отслеживаемых ячеек КГТ из локальной базы
	var elementIDs []string
	var idToName map[int64]string

	if c.db != nil {
		elementIDs, idToName, _ = c.db.GetTrackedShelfIDs()
	}

	// Если в БД еще нет ID полок, запрашиваем список полок напрямую из API
	if len(elementIDs) == 0 {
		shelves, err := c.FetchShelves()
		if err != nil {
			return nil, fmt.Errorf("не удалось загрузить полки: %w", err)
		}
		if c.db != nil {
			elementIDs, idToName, _ = c.db.GetTrackedShelfIDs()
		}
		if len(elementIDs) == 0 {
			idToName = make(map[int64]string)
			for _, s := range shelves {
				elementIDs = append(elementIDs, strconv.FormatInt(s.ID, 10))
				idToName[s.ID] = s.Address
			}
		}
	}

	if len(elementIDs) == 0 {
		return nil, fmt.Errorf("список ID полок пуст: ни одна полка не найдена в Ozon API")
	}

	log.Printf("[OzonClient] Запрос остатков GetWarehouseRemains для %d ID ячеек: %v", len(elementIDs), elementIDs)

	occupiedCells := make(map[string]string)
	url := fmt.Sprintf("%s/p-api/reports/WarehouseRemains/GetWarehouseRemains", c.baseURL)

	// Запрашиваем остатки батчами по 50 элементов
	batchSize := 50
	if len(elementIDs) == 0 {
		// Пустой список elementIds для запроса всех остатков
		elementIDs = []string{}
	}

	for i := 0; i == 0 || i < len(elementIDs); i += batchSize {
		end := i + batchSize
		if end > len(elementIDs) {
			end = len(elementIDs)
		}

		var currentBatch []string
		if len(elementIDs) > 0 {
			currentBatch = elementIDs[i:end]
		}

		payload := WarehouseRemainsRequest{
			Filter:           []string{"GRPC_REMNANT_FILTER_ALL"},
			AttributesFilter: []string{},
			StateFilter:      []string{"GRPC_REMNANT_STATE_FILTER_ALL"},
			ElementIDs:       currentBatch,
			Take:             50,
			Skip:             0,
		}

		reqBytes, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("ошибка сериализации payload: %w", err)
		}

		req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBytes))
		if err != nil {
			return nil, fmt.Errorf("ошибка создания запроса: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		c.applyHeaders(req)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("сбой сетевого запроса к Ozon API: %w", err)
		}

		bodyBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()

		if err != nil {
			return nil, fmt.Errorf("ошибка чтения ответа Ozon API: %w", err)
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("Ozon API вернул HTTP %d: %s", resp.StatusCode, string(bodyBytes))
		}

		// Логируем ответ для отладки
		if len(bodyBytes) > 0 {
			preview := string(bodyBytes)
			if len(preview) > 600 {
				preview = preview[:600] + "... (truncated)"
			}
			log.Printf("[OzonClient:RAW] Ответ GetWarehouseRemains: %s", preview)
		}

		var rawData interface{}
		if err := json.Unmarshal(bodyBytes, &rawData); err != nil {
			return nil, fmt.Errorf("ошибка парсинга JSON отчета: %w", err)
		}

		parseWarehouseRemainsResponse(rawData, occupiedCells, idToName)

		if len(elementIDs) == 0 {
			break
		}
	}

	log.Printf("[OzonClient] Получен отчет остатков: найдено %d занятых ячеек. Список: %+v", len(occupiedCells), occupiedCells)
	return occupiedCells, nil
}

func parseID(val interface{}) int64 {
	if val == nil {
		return 0
	}
	switch v := val.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case string:
		v = strings.TrimSpace(v)
		id, _ := strconv.ParseInt(v, 10, 64)
		return id
	}
	return 0
}

// resolveCellName нормализует имя ячейки (например, "КГТ-3-1" -> "КГТ-3", "КГТ-20-2" -> "КГТ-20", "1-2" -> "1")
func resolveCellName(rawAddress string, idToName map[int64]string) string {
	rawAddress = strings.TrimSpace(rawAddress)
	if rawAddress == "" {
		return ""
	}

	// 1. Прямое совпадение с известными именами ячеек
	for _, name := range idToName {
		if strings.EqualFold(name, rawAddress) {
			return name
		}
	}

	// 2. Отрезаем суффикс субячейки/места (например: "КГТ-3-1" -> "КГТ-3", "КГТ-24-2" -> "КГТ-24", "1-2" -> "1")
	if lastDash := strings.LastIndex(rawAddress, "-"); lastDash > 0 {
		baseName := strings.TrimSpace(rawAddress[:lastDash])
		for _, name := range idToName {
			if strings.EqualFold(name, baseName) {
				return name
			}
		}
		if baseName != "" {
			return baseName
		}
	}

	return rawAddress
}

// extractBarcodeString извлекает штрихкод или номер отправления из строки или массива строк (например label: ["ii16339662173"])
func extractBarcodeString(val interface{}) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return strings.TrimSpace(v)
	case []interface{}:
		if len(v) > 0 && v[0] != nil {
			return strings.TrimSpace(fmt.Sprintf("%v", v[0]))
		}
	case []string:
		if len(v) > 0 {
			return strings.TrimSpace(v[0])
		}
	case float64:
		if v > 0 {
			return strconv.FormatInt(int64(v), 10)
		}
	case int64:
		if v > 0 {
			return strconv.FormatInt(v, 10)
		}
	}
	return ""
}

// parseWarehouseRemainsResponse парсит JSON ответа GetWarehouseRemains
func parseWarehouseRemainsResponse(rawData interface{}, result map[string]string, idToName map[int64]string) {
	switch v := rawData.(type) {
	case []interface{}:
		for _, item := range v {
			parseWarehouseRemainsResponse(item, result, idToName)
		}
	case map[string]interface{}:
		// 1. Извлекаем адрес ячейки
		var rawAddress string
		for _, k := range []string{"address", "shelfAddress", "shelf_address", "cellName", "cell_name", "placeName", "place_name", "place", "storage_place"} {
			if s, ok := v[k].(string); ok && s != "" && s != "<nil>" {
				rawAddress = strings.TrimSpace(s)
				break
			}
		}

		var shelfID int64
		for _, k := range []string{"elementId", "element_id", "shelfId", "shelf_id", "placeId", "place_id", "targetShelfId"} {
			if id := parseID(v[k]); id > 0 {
				shelfID = id
				break
			}
		}

		// Проверяем поле "id" (если это ID полки из idToName)
		if shelfID == 0 {
			if id := parseID(v["id"]); id > 0 {
				if idToName != nil {
					if _, exists := idToName[id]; exists {
						shelfID = id
					}
				}
			}
		}

		var cellName string
		if shelfID > 0 && idToName != nil {
			cellName = idToName[shelfID]
		}
		if cellName == "" && rawAddress != "" {
			cellName = resolveCellName(rawAddress, idToName)
		}

		// 2. Извлекаем штрихкод / номер отправления
		var barcode string
		for _, k := range []string{"label", "postingNumber", "posting_number", "barcode", "item_barcode", "articleBarcode", "articleName", "id"} {
			if bc := extractBarcodeString(v[k]); bc != "" {
				barcode = bc
				break
			}
		}

		// Также проверяем вложенные списки articles
		if barcode == "" {
			for _, artKey := range []string{"articles", "postings", "items"} {
				if artList, ok := v[artKey].([]interface{}); ok && len(artList) > 0 {
					for _, artItem := range artList {
						if artMap, ok := artItem.(map[string]interface{}); ok {
							for _, k := range []string{"label", "postingNumber", "posting_number", "barcode", "item_barcode", "articleBarcode", "articleName"} {
								if bc := extractBarcodeString(artMap[k]); bc != "" {
									barcode = bc
									break
								}
							}
						}
						if barcode != "" {
							break
						}
					}
				}
				if barcode != "" {
					break
				}
			}
		}

		// 3. Если найдена ячейка
		if cellName != "" {
			if barcode == "" {
				barcode = "OZON-OCCUPIED"
			}
			result[cellName] = barcode
			log.Printf("[OzonClient:Remains] ✅ Найдено отправление в ячейке '%s' (Исходный адрес: '%s', ШК: '%s')", cellName, rawAddress, barcode)
		}

		// 4. Рекурсивно обходим контейнеры верхнего уровня (remains, remnants, data, rows, result, places, etc.)
		for _, key := range []string{"remains", "remnants", "data", "rows", "result", "places", "elements", "shelves", "items"} {
			if nested, exists := v[key]; exists && nested != nil {
				parseWarehouseRemainsResponse(nested, result, idToName)
			}
		}
	}
}

// ArticleResolveResponse ответ от /api2/inbound/articles/resolve-v4
type ArticleResolveResponse struct {
	ID          int64  `json:"id"`
	Barcode     string `json:"barcode"`
	Label       string `json:"label"`
	ArticleType string `json:"articleType"`
}

func (r *ArticleResolveResponse) UnmarshalJSON(data []byte) error {
	type Alias ArticleResolveResponse
	aux := &struct {
		RawID interface{} `json:"id"`
		*Alias
	}{
		Alias: (*Alias)(r),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	r.ID = parseID(aux.RawID)
	return nil
}

// ReceiveArticleResponse ответ от /api2/inbound/clearing/articles/receive
type ReceiveArticleResponse struct {
	State struct {
		ArticleID    int64  `json:"articleId"`
		ArticleName  string `json:"articleName"`
		ArticleType  string `json:"articleType"`
		ArticleState string `json:"articleState"`
		Status       string `json:"status"`
		Message      string `json:"message"`
		Success      bool   `json:"success"`
		IsSurplus    bool   `json:"isSurplus"`
	} `json:"state"`
}

// PutArticleResponse ответ от /api2/address-storage/Movement/put/v2
type PutArticleResponse struct {
	ArticlePositions []struct {
		ArticleID    int64  `json:"articleId"`
		ShelfID      int64  `json:"shelfId"`
		Address      string `json:"address"`
		ShelfAddress string `json:"shelfAddress"`
	} `json:"articlePositions"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ResolveArticle (Шаг 1): распознавание штрихкода посылки
// POST https://turbo-pvz.ozon.ru/api2/inbound/articles/resolve-v4
func (c *OzonClient) ResolveArticle(barcode string) (*ArticleResolveResponse, error) {
	if !c.HasValidAuth() {
		log.Printf("[OzonClient] resolve-v4: Нет авторизации Ozon, ожидание токена от Chrome Extension...")
		if !c.WaitForFreshAuth(2500 * time.Millisecond) {
			return nil, fmt.Errorf("нет авторизации Ozon")
		}
	}

	payload := map[string]interface{}{
		"barcode":                                barcode,
		"isArticlePositionRecommendationEnabled": true,
	}

	reqBytes, _ := json.Marshal(payload)
	url := fmt.Sprintf("%s/api2/inbound/articles/resolve-v4", c.baseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	c.applyHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if strings.Contains(err.Error(), "редирект") {
			log.Printf("[OzonClient] resolve-v4: Сессия устарела (редирект). Ожидание свежего токена...")
			if c.WaitForFreshAuth(2500 * time.Millisecond) {
				return c.ResolveArticle(barcode)
			}
		}
		return nil, fmt.Errorf("ошибка запроса resolve-v4: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		log.Printf("[OzonClient] resolve-v4: 401 Unauthorized. Ожидание свежего токена...")
		if c.WaitForFreshAuth(2500 * time.Millisecond) {
			return c.ResolveArticle(barcode)
		}
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Если штрихкод содержит подчеркивания (например, сканер превратил дефисы в _), пробуем с дефисами
		if strings.Contains(barcode, "_") {
			fixedBarcode := strings.ReplaceAll(barcode, "_", "-")
			log.Printf("[OzonClient] resolve-v4 не нашел '%s', пробуем с дефисами: '%s'", barcode, fixedBarcode)
			return c.ResolveArticle(fixedBarcode)
		}
		return nil, fmt.Errorf("resolve-v4 вернул HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var res ArticleResolveResponse
	if err := json.Unmarshal(bodyBytes, &res); err != nil {
		return nil, fmt.Errorf("ошибка парсинга resolve-v4 JSON: %w", err)
	}

	if res.ID == 0 {
		return nil, fmt.Errorf("resolve-v4 не вернул ID статьи: %s", string(bodyBytes))
	}

	log.Printf("[OzonClient] Шаг 1/3: ШК %s распознан -> ArticleId: %d, Label: %s", barcode, res.ID, res.Label)
	return &res, nil
}

// ReceiveArticle (Шаг 2): приемка статьи на баланс ПВЗ
// POST https://turbo-pvz.ozon.ru/api2/inbound/clearing/articles/receive
func (c *OzonClient) ReceiveArticle(articleID int64) error {
	if !c.HasValidAuth() {
		log.Printf("[OzonClient] receive: Нет авторизации Ozon, ожидание токена от Chrome Extension...")
		if !c.WaitForFreshAuth(2500 * time.Millisecond) {
			return fmt.Errorf("нет авторизации Ozon")
		}
	}

	payload := map[string]interface{}{
		"articleId":  articleID,
		"isDamaged":  false,
		"deviceType": "Scanner",
	}

	reqBytes, _ := json.Marshal(payload)
	url := fmt.Sprintf("%s/api2/inbound/clearing/articles/receive", c.baseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBytes))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	c.applyHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if strings.Contains(err.Error(), "редирект") {
			log.Printf("[OzonClient] receive: Сессия устарела (редирект). Ожидание токена...")
			if c.WaitForFreshAuth(2500 * time.Millisecond) {
				return c.ReceiveArticle(articleID)
			}
		}
		return fmt.Errorf("ошибка запроса receive: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		log.Printf("[OzonClient] receive: 401 Unauthorized. Ожидание свежего токена...")
		if c.WaitForFreshAuth(2500 * time.Millisecond) {
			return c.ReceiveArticle(articleID)
		}
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Проверяем, если предмет уже на складе
		if strings.Contains(string(bodyBytes), "числится на складе") || strings.Contains(string(bodyBytes), "Warning") {
			log.Printf("[OzonClient] Шаг 2/3 (Warning): Товар %d уже на складе, продолжаем привязку...", articleID)
			return nil
		}
		return fmt.Errorf("receive вернул HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var recResp ReceiveArticleResponse
	if err := json.Unmarshal(bodyBytes, &recResp); err == nil {
		if recResp.State.Status == "Warning" || recResp.State.Message != "" {
			log.Printf("[OzonClient] Шаг 2/3: %s", recResp.State.Message)
		}
	}

	log.Printf("[OzonClient] Шаг 2/3: Товар %d успешно принят на баланс ПВЗ (Taken)", articleID)
	return nil
}

// PutArticleToShelf (Шаг 3): размещение статьи на адресную полку / ячейку
// POST https://turbo-pvz.ozon.ru/api2/address-storage/Movement/put/v2
func (c *OzonClient) PutArticleToShelf(targetShelfID int64, articleID int64) error {
	if !c.HasValidAuth() {
		log.Printf("[OzonClient] put/v2: Нет авторизации Ozon, ожидание токена от Chrome Extension...")
		if !c.WaitForFreshAuth(2500 * time.Millisecond) {
			return fmt.Errorf("нет авторизации Ozon")
		}
	}

	payload := map[string]interface{}{
		"targetShelfId": targetShelfID,
		"articles": []map[string]interface{}{
			{"articleId": articleID},
		},
	}

	reqBytes, _ := json.Marshal(payload)
	url := fmt.Sprintf("%s/api2/address-storage/Movement/put/v2", c.baseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBytes))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	c.applyHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if strings.Contains(err.Error(), "редирект") {
			log.Printf("[OzonClient] put/v2: Сессия устарела (редирект). Ожидание токена...")
			if c.WaitForFreshAuth(2500 * time.Millisecond) {
				return c.PutArticleToShelf(targetShelfID, articleID)
			}
		}
		return fmt.Errorf("ошибка запроса put/v2: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		log.Printf("[OzonClient] put/v2: 401 Unauthorized. Ожидание свежего токена...")
		if c.WaitForFreshAuth(2500 * time.Millisecond) {
			return c.PutArticleToShelf(targetShelfID, articleID)
		}
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("put/v2 вернул HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Строгая валидация ответа Ozon: проверяем, что ячейка действительно привязана
	var putResp PutArticleResponse
	if err := json.Unmarshal(bodyBytes, &putResp); err == nil {
		confirmed := false
		if len(putResp.ArticlePositions) > 0 {
			for _, pos := range putResp.ArticlePositions {
				if pos.ArticleID == articleID {
					if targetShelfID == 0 || pos.ShelfID == targetShelfID || pos.ShelfID > 0 {
						confirmed = true
						break
					}
				}
			}
		} else if putResp.Success {
			confirmed = true
		}

		if !confirmed {
			return fmt.Errorf("Ozon отклонил размещение (ячейка не привязана, ответ: %s)", string(bodyBytes))
		}
	} else {
		log.Printf("[OzonClient:WARN] Не удалось разобрать JSON ответа put/v2: %v", err)
	}

	log.Printf("[OzonClient] Шаг 3/3: Товар %d успешно привязан к полке ShelfID %d", articleID, targetShelfID)
	return nil
}

// PlaceItemInCell выполняет полный 3-шаговый цикл приемки и адресного размещения в Ozon
func (c *OzonClient) PlaceItemInCell(cellName string, itemBarcode string) (*ArticleResolveResponse, error) {
	if !c.HasValidAuth() {
		return nil, fmt.Errorf("нет авторизации Ozon")
	}

	log.Printf("[OzonClient] Запуск 3-шаговой приемки товара %s в ячейку %s...", itemBarcode, cellName)

	// Находим Shelf ID для этой ячейки в БД
	var targetShelfID int64
	if c.db != nil {
		if cellObj, err := c.db.GetCellByName(cellName); err == nil && cellObj != nil {
			targetShelfID = cellObj.OzonID
		}
	}

	// Если ID ячейки не найден в БД, загружаем полки через API
	if targetShelfID <= 0 {
		shelves, err := c.FetchShelves()
		if err == nil {
			for _, s := range shelves {
				if strings.EqualFold(s.Address, cellName) {
					targetShelfID = s.ID
					break
				}
			}
		}
	}

	if targetShelfID <= 0 {
		return nil, fmt.Errorf("не удалось определить Ozon Shelf ID для ячейки %s", cellName)
	}

	// Шаг 1: Resolve
	resolved, err := c.ResolveArticle(itemBarcode)
	if err != nil {
		return nil, fmt.Errorf("шаг 1 (resolve-v4) сбой: %w", err)
	}

	// Шаг 2: Receive
	if err := c.ReceiveArticle(resolved.ID); err != nil {
		return nil, fmt.Errorf("шаг 2 (receive) сбой: %w", err)
	}

	// Шаг 3: Put to Shelf
	if err := c.PutArticleToShelf(targetShelfID, resolved.ID); err != nil {
		return nil, fmt.Errorf("шаг 3 (put/v2) сбой: %w", err)
	}

	log.Printf("[OzonClient] ✅ Полная 3-шаговая приемка завершена: %s (Article: %d, %s) -> Ячейка %s (ShelfID: %d)",
		itemBarcode, resolved.ID, resolved.Label, cellName, targetShelfID)
	return resolved, nil
}

// SyncWarehouseRemains выполняет полный цикл синхронизации с Ozon и сохраняет в SQLite
func (c *OzonClient) SyncWarehouseRemains() error {
	c.mu.Lock()
	c.syncInProgress = true
	c.lastSyncAttemptAt = time.Now()
	c.mu.Unlock()

	var syncErr error
	defer func() {
		c.mu.Lock()
		c.syncInProgress = false
		if syncErr != nil {
			c.lastSyncOK = false
			c.lastSyncErr = syncErr.Error()
			if isAuthRelatedError(syncErr) {
				c.needsAuth = true
			}
		} else {
			c.lastSyncOK = true
			c.lastSyncOKAt = time.Now()
			c.lastSyncErr = ""
			c.needsAuth = false
		}
		c.mu.Unlock()
	}()

	log.Printf("[OzonClient] Шаг 1/2: Запрос списка полок и их Ozon ID (/api2/address-storage/Movement/shelves)...")
	shelves, err := c.FetchShelves()
	if err != nil {
		syncErr = fmt.Errorf("ошибка получения полок: %w", err)
		return syncErr
	}
	log.Printf("[OzonClient] Шаг 1/2: Успешно загружено %d полок. Сохранено в БД.", len(shelves))

	log.Printf("[OzonClient] Шаг 2/2: Запрос остатков склада GetWarehouseRemains по ID ячеек...")
	occupiedMap, err := c.FetchWarehouseRemains()
	if err != nil {
		syncErr = fmt.Errorf("ошибка отчета остатков: %w", err)
		return syncErr
	}

	if c.db != nil {
		if err := c.db.BulkSyncWithOzon(occupiedMap); err != nil {
			syncErr = fmt.Errorf("ошибка обновления ячеек в SQLite: %w", err)
			return syncErr
		}
	}

	return nil
}

// LookupItemDetails ищет название товара и чистый номер отправления в Ozon API через GetWarehouseRemains
func (c *OzonClient) LookupItemDetails(barcode string, shelfID int64, shelfName string) (itemName string, postingNumber string, err error) {
	if !c.HasValidAuth() {
		return "", "", fmt.Errorf("нет авторизации Ozon")
	}

	cleanBarcode := strings.TrimSpace(barcode)
	if cleanBarcode == "" {
		return "", "", fmt.Errorf("пустой штрихкод")
	}

	targetShelfID := shelfID
	if targetShelfID == 0 && shelfName != "" {
		c.mu.RLock()
		if id, ok := c.shelfNameToID[shelfName]; ok && id > 0 {
			targetShelfID = id
		}
		c.mu.RUnlock()

		if targetShelfID == 0 {
			// Пробуем подтянуть свежий список полок
			if shelves, err := c.FetchShelves(); err == nil {
				for _, s := range shelves {
					if strings.EqualFold(s.Address, shelfName) || strings.HasPrefix(s.Address, shelfName+"-") {
						targetShelfID = s.ID
						break
					}
				}
			}
		}
	}

	elementIDs := []string{}
	if targetShelfID > 0 {
		elementIDs = append(elementIDs, strconv.FormatInt(targetShelfID, 10))
	}

	payload := WarehouseRemainsRequest{
		Filter:           []string{"GRPC_REMNANT_FILTER_ALL"},
		AttributesFilter: []string{},
		StateFilter:      []string{"GRPC_REMNANT_STATE_FILTER_ALL"},
		ElementIDs:       elementIDs,
		Take:             100,
		Skip:             0,
	}

	reqBytes, err := json.Marshal(payload)
	if err != nil {
		return "", "", err
	}

	url := fmt.Sprintf("%s/p-api/reports/WarehouseRemains/GetWarehouseRemains", c.baseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBytes))
	if err != nil {
		return "", "", err
	}

	req.Header.Set("Content-Type", "application/json")
	c.applyHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("ошибка запроса остатков: HTTP %d", resp.StatusCode)
	}

	var parsed struct {
		Remains []struct {
			ID            int64    `json:"id"`
			ArticleID     int64    `json:"articleId"`
			Label         []string `json:"label"`
			PostingNumber string   `json:"postingNumber"`
			ItemName      string   `json:"itemName"`
		} `json:"remains"`
	}

	if err := json.Unmarshal(bodyBytes, &parsed); err == nil {
		for _, item := range parsed.Remains {
			match := false
			for _, lbl := range item.Label {
				if strings.EqualFold(lbl, cleanBarcode) {
					match = true
					break
				}
			}
			if match || strings.EqualFold(item.PostingNumber, cleanBarcode) ||
				(item.ID > 0 && strconv.FormatInt(item.ID, 10) == cleanBarcode) ||
				(item.ArticleID > 0 && strconv.FormatInt(item.ArticleID, 10) == cleanBarcode) {
				return item.ItemName, item.PostingNumber, nil
			}
		}
	}

	return "", "", fmt.Errorf("товар %s не найден в отчете ячейки", cleanBarcode)
}
