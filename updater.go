package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// AppVersion переопределяется при сборке релиза в CI через:
// -ldflags="-X main.AppVersion=v1.6.0"
var AppVersion = "dev"

const (
	defaultUpdateRepo        = "tmcrypted/ozon-cell"
	defaultGitHubAPIRelease  = "https://api.github.com/repos/tmcrypted/ozon-cell/releases/latest"
	defaultManifestFallback  = "https://github.com/tmcrypted/ozon-cell/releases/latest/download/update.json"
	defaultInitialCheckDelay = 3 * time.Second
	defaultCheckInterval     = 6 * time.Hour
	defaultMinAssetSize      = int64(1 << 20)   // 1 МБ
	defaultMaxAssetSize      = int64(150 << 20) // 150 МБ
	maxMetadataResponseSize  = int64(2 << 20)   // 2 МБ
)

var trustedGitHubHosts = map[string]bool{
	"github.com":                           true,
	"api.github.com":                       true,
	"objects.githubusercontent.com":        true,
	"release-assets.githubusercontent.com": true,
	"github-releases.githubusercontent.com": true,
}

// Состояния автообновления
const (
	UpdateStateIdle        = "idle"
	UpdateStateChecking    = "checking"
	UpdateStateAvailable   = "available"
	UpdateStateUpToDate    = "up_to_date"
	UpdateStateDownloading = "downloading"
	UpdateStateVerifying   = "verifying"
	UpdateStateInstalling  = "installing"
	UpdateStateRestarting  = "restarting"
	UpdateStateError       = "error"
)

// UpdateStatus — потокобезопасный снапшот состояния автообновления для API и UI.
type UpdateStatus struct {
	CurrentVersion   string `json:"current_version"`
	LatestVersion    string `json:"latest_version,omitempty"`
	UpdateAvailable  bool   `json:"update_available"`
	IsSkipped        bool   `json:"is_skipped"`
	IsDevBuild       bool   `json:"is_dev_build"`
	State            string `json:"state"`
	ReleaseNotes     string `json:"release_notes,omitempty"`
	ReleaseURL       string `json:"release_url,omitempty"`
	AssetName        string `json:"asset_name,omitempty"`
	AssetSize        int64  `json:"asset_size,omitempty"`
	DownloadedBytes  int64  `json:"downloaded_bytes,omitempty"`
	TotalBytes       int64  `json:"total_bytes,omitempty"`
	ProgressPercent  int    `json:"progress_percent,omitempty"`
	PublishedAt      string `json:"published_at,omitempty"`
	LastCheckedAt    string `json:"last_checked_at,omitempty"`
	AutoCheckEnabled bool   `json:"auto_check_enabled"`
	SkippedVersion   string `json:"skipped_version,omitempty"`
	JustUpdatedFrom  string `json:"just_updated_from,omitempty"`
	Error            string `json:"error,omitempty"`
	CanSelfUpdate    bool   `json:"can_self_update"`
	SelfUpdateReason string `json:"self_update_reason,omitempty"`
	ChecksumVerified bool   `json:"checksum_verified,omitempty"`
	Source           string `json:"source,omitempty"`
}

// releaseCandidate — нормализованные метаданные последнего релиза.
type releaseCandidate struct {
	TagName        string
	Body           string
	HTMLURL        string
	PublishedAt    string
	AssetName      string
	DownloadURL    string
	AssetSize      int64
	ExpectedSHA256 string
	SHA256SumsURL  string
	Source         string // "github_api" | "manifest"
}

// githubReleaseResponse — минимальная схема ответа GitHub Releases API.
type githubReleaseResponse struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	Assets      []struct {
		Name               string `json:"name"`
		Size               int64  `json:"size"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Digest             string `json:"digest"`
	} `json:"assets"`
}

// updateManifestResponse — схема статического файла update.json в релизе (fallback без лимитов API).
type updateManifestResponse struct {
	Version      string `json:"version"`
	TagName      string `json:"tag_name"`
	PublishedAt  string `json:"published_at"`
	ReleaseURL   string `json:"release_url"`
	ReleaseNotes string `json:"release_notes"`
	Assets       map[string]struct {
		Name   string `json:"name"`
		URL    string `json:"url"`
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
	} `json:"assets"`
}

// UpdateManager управляет проверкой, скачиванием, проверкой целостности и установкой обновлений.
type UpdateManager struct {
	mu      sync.RWMutex
	checkMu sync.Mutex

	repo            string
	apiURL          string
	manifestURL     string
	currentVersion  string
	goarch          string
	exePath         string
	autoCheck       bool
	skippedVersion  string
	justUpdatedFrom string
	etag            string
	cachedRelease   *releaseCandidate
	pendingRelease  *releaseCandidate
	status          UpdateStatus

	apiClient      *http.Client
	downloadClient *http.Client

	initialDelay          time.Duration
	checkInterval         time.Duration
	minAssetSize          int64
	maxAssetSize          int64
	requirePESignature    bool
	allowInsecureTestURLs bool

	onUpdateAvailable func(version string)
	onRequestExit     func()
	persistSkipFn     func(version string) error

	stopOnce sync.Once
	stopCh   chan struct{}
}

// NewUpdateManager создаёт менеджер автообновлений для Ozon Cell.
func NewUpdateManager(cfg *Config, justUpdatedFrom string, persistSkipFn func(version string) error) *UpdateManager {
	autoCheck := true
	skipped := ""
	if cfg != nil {
		autoCheck = cfg.IsAutoCheckUpdatesEnabled()
		skipped = strings.TrimSpace(cfg.SkippedVersion)
	}

	exePath := ""
	if p, err := os.Executable(); err == nil {
		if resolved, rErr := filepath.EvalSymlinks(p); rErr == nil {
			exePath = resolved
		} else {
			exePath = p
		}
	}

	um := &UpdateManager{
		repo:            defaultUpdateRepo,
		apiURL:          defaultGitHubAPIRelease,
		manifestURL:     defaultManifestFallback,
		currentVersion:  strings.TrimSpace(AppVersion),
		goarch:          runtime.GOARCH,
		exePath:         exePath,
		autoCheck:       autoCheck,
		skippedVersion:  skipped,
		justUpdatedFrom: strings.TrimSpace(justUpdatedFrom),
		initialDelay:    defaultInitialCheckDelay,
		checkInterval:   defaultCheckInterval,
		minAssetSize:    defaultMinAssetSize,
		maxAssetSize:    defaultMaxAssetSize,
		requirePESignature: true,
		persistSkipFn:   persistSkipFn,
		onRequestExit:   RequestAppExit,
		stopCh:          make(chan struct{}),
	}

	if um.currentVersion == "" {
		um.currentVersion = "dev"
	}

	canSelf, reason := checkExecutableWritable(um.exePath)
	um.status = UpdateStatus{
		CurrentVersion:   um.currentVersion,
		IsDevBuild:       IsDevVersion(um.currentVersion),
		State:            UpdateStateIdle,
		AutoCheckEnabled: autoCheck,
		SkippedVersion:   skipped,
		JustUpdatedFrom:  um.justUpdatedFrom,
		CanSelfUpdate:    canSelf,
		SelfUpdateReason: reason,
	}

	um.apiClient = um.newHTTPClient(15 * time.Second)
	um.downloadClient = um.newHTTPClient(5 * time.Minute)
	return um
}

func (um *UpdateManager) newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("слишком много перенаправлений при скачивании обновления")
			}
			if !um.isTrustedURL(req.URL.String()) {
				return fmt.Errorf("перенаправление на недоверенный адрес: %s", req.URL.Host)
			}
			return nil
		},
	}
}

// SetOnUpdateAvailable регистрирует callback для уведомления (например, системный трей).
func (um *UpdateManager) SetOnUpdateAvailable(fn func(version string)) {
	um.mu.Lock()
	defer um.mu.Unlock()
	um.onUpdateAvailable = fn
}

// SetOnRequestExit задаёт функцию мягкого завершения старого процесса после запуска нового.
func (um *UpdateManager) SetOnRequestExit(fn func()) {
	um.mu.Lock()
	defer um.mu.Unlock()
	um.onRequestExit = fn
}

// UpdateConfig обновляет настройки автопроверки и пропущенной версии на лету.
func (um *UpdateManager) UpdateConfig(autoCheck bool, skippedVersion string) {
	skipped := strings.TrimSpace(skippedVersion)
	um.mu.Lock()
	defer um.mu.Unlock()
	um.autoCheck = autoCheck
	um.skippedVersion = skipped
	um.status.AutoCheckEnabled = autoCheck
	um.status.SkippedVersion = skipped
	um.status.IsSkipped = um.status.LatestVersion != "" && skipped != "" && versionsEqual(um.status.LatestVersion, skipped)
}

// IsAutoCheckEnabled возвращает текущее значение флага автопроверки обновлений.
func (um *UpdateManager) IsAutoCheckEnabled() bool {
	um.mu.RLock()
	defer um.mu.RUnlock()
	return um.autoCheck
}

// GetStatus возвращает копию текущего состояния обновления.
func (um *UpdateManager) GetStatus() UpdateStatus {
	um.mu.RLock()
	defer um.mu.RUnlock()
	return um.status
}

// ReleaseURL возвращает проверенную ссылку на страницу релиза в GitHub.
func (um *UpdateManager) ReleaseURL() string {
	um.mu.RLock()
	defer um.mu.RUnlock()
	u := strings.TrimSpace(um.status.ReleaseURL)
	expectedPrefix := "https://github.com/" + um.repo + "/"
	if u != "" && strings.HasPrefix(strings.ToLower(u), strings.ToLower(expectedPrefix)) {
		return u
	}
	return "https://github.com/" + um.repo + "/releases/latest"
}

// StartBackgroundLoop запускает фоновую проверку обновлений через задержку после старта и далее по расписанию.
func (um *UpdateManager) StartBackgroundLoop() {
	go func() {
		delay := um.initialDelay
		if delay <= 0 {
			delay = defaultInitialCheckDelay
		}
		select {
		case <-time.After(delay):
		case <-um.stopCh:
			return
		}

		if um.IsAutoCheckEnabled() && !IsDevVersion(um.currentVersion) {
			um.CheckNow(false)
		}

		interval := um.checkInterval
		if interval <= 0 {
			interval = defaultCheckInterval
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if um.IsAutoCheckEnabled() && !IsDevVersion(um.currentVersion) {
					um.CheckNow(false)
				}
			case <-um.stopCh:
				return
			}
		}
	}()
}

// Stop останавливает фоновый цикл проверки обновлений.
func (um *UpdateManager) Stop() {
	um.stopOnce.Do(func() {
		close(um.stopCh)
	})
}

// SkipVersion сохраняет указанную версию как пропущенную (пустая строка сбрасывает пропуск).
func (um *UpdateManager) SkipVersion(version string) error {
	v := strings.TrimSpace(version)
	if um.persistSkipFn != nil {
		if err := um.persistSkipFn(v); err != nil {
			return err
		}
	}
	um.mu.Lock()
	um.skippedVersion = v
	um.status.SkippedVersion = v
	um.status.IsSkipped = um.status.LatestVersion != "" && v != "" && versionsEqual(um.status.LatestVersion, v)
	um.mu.Unlock()
	return nil
}

// CheckNow проверяет наличие новой версии на GitHub Releases (с ETag и fallback на update.json).
func (um *UpdateManager) CheckNow(manual bool) UpdateStatus {
	um.checkMu.Lock()
	defer um.checkMu.Unlock()

	um.mu.Lock()
	if isActiveInstallState(um.status.State) {
		st := um.status
		um.mu.Unlock()
		return st
	}
	currentVer := um.currentVersion
	if !manual && IsDevVersion(currentVer) {
		st := um.status
		um.mu.Unlock()
		return st
	}
	prevETag := um.etag
	prevCached := um.cachedRelease
	um.status.State = UpdateStateChecking
	um.status.Error = ""
	canSelf, reason := checkExecutableWritable(um.exePath)
	um.status.CanSelfUpdate = canSelf
	um.status.SelfUpdateReason = reason
	um.mu.Unlock()

	rel, newETag, notModified, err := um.fetchLatestRelease(prevETag)
	checkedAt := time.Now().Format("02.01.2006 15:04:05")

	if notModified && prevCached != nil {
		rel = prevCached
		err = nil
	}

	if err != nil {
		log.Printf("[Updater:WARN] Не удалось проверить обновления: %v", err)
		um.mu.Lock()
		um.status.LastCheckedAt = checkedAt
		um.status.Error = err.Error()
		if um.pendingRelease != nil && um.status.UpdateAvailable {
			um.status.State = UpdateStateAvailable
		} else {
			um.status.State = UpdateStateError
		}
		st := um.status
		um.mu.Unlock()
		return st
	}

	var notifyFn func(string)
	var notifyVer string

	um.mu.Lock()
	if newETag != "" {
		um.etag = newETag
	}
	um.cachedRelease = rel
	um.status.LastCheckedAt = checkedAt
	um.status.LatestVersion = rel.TagName
	um.status.ReleaseNotes = rel.Body
	um.status.ReleaseURL = rel.HTMLURL
	um.status.PublishedAt = rel.PublishedAt
	um.status.AssetName = rel.AssetName
	um.status.AssetSize = rel.AssetSize
	um.status.Source = rel.Source
	um.status.Error = ""

	skipped := um.skippedVersion
	um.status.SkippedVersion = skipped
	um.status.IsSkipped = skipped != "" && versionsEqual(rel.TagName, skipped)
	um.status.IsDevBuild = IsDevVersion(currentVer)

	if IsDevVersion(currentVer) {
		um.pendingRelease = nil
		um.status.UpdateAvailable = false
		um.status.State = UpdateStateUpToDate
		log.Printf("[Updater] Режим разработки (%s). Последний релиз на GitHub: %s", currentVer, rel.TagName)
	} else {
		cmp, ok := CompareSemver(currentVer, rel.TagName)
		if !ok {
			um.pendingRelease = nil
			um.status.UpdateAvailable = false
			um.status.State = UpdateStateError
			um.status.Error = fmt.Sprintf("Не удалось сравнить версии (%s vs %s)", currentVer, rel.TagName)
		} else if cmp < 0 {
			um.pendingRelease = rel
			um.status.UpdateAvailable = true
			um.status.State = UpdateStateAvailable
			log.Printf("[Updater] ✨ Доступно обновление: %s -> %s (%s, источник: %s)", currentVer, rel.TagName, rel.AssetName, rel.Source)
			if !um.status.IsSkipped && um.onUpdateAvailable != nil {
				notifyFn = um.onUpdateAvailable
				notifyVer = rel.TagName
			}
		} else {
			um.pendingRelease = nil
			um.status.UpdateAvailable = false
			um.status.State = UpdateStateUpToDate
			log.Printf("[Updater] Установлена актуальная версия %s (последний релиз: %s)", currentVer, rel.TagName)
		}
	}

	st := um.status
	um.mu.Unlock()

	if notifyFn != nil && notifyVer != "" {
		notifyFn(notifyVer)
	}
	return st
}

func (um *UpdateManager) fetchLatestRelease(etag string) (rel *releaseCandidate, newETag string, notModified bool, err error) {
	rel, newETag, notModified, apiErr := um.fetchFromGitHubAPI(etag)
	if apiErr == nil {
		return rel, newETag, notModified, nil
	}

	log.Printf("[Updater] GitHub API недоступен или ограничен (%v), пробую fallback-манифест update.json...", apiErr)
	manifestRel, manifestErr := um.fetchFromManifest()
	if manifestErr == nil {
		return manifestRel, "", false, nil
	}

	return nil, "", false, fmt.Errorf("ошибка проверки обновлений (API: %v; манифест: %v)", apiErr, manifestErr)
}

func (um *UpdateManager) fetchFromGitHubAPI(etag string) (rel *releaseCandidate, newETag string, notModified bool, err error) {
	if !um.isTrustedURL(um.apiURL) {
		return nil, "", false, errors.New("недоверенный адрес GitHub API")
	}

	req, err := http.NewRequest(http.MethodGet, um.apiURL, nil)
	if err != nil {
		return nil, "", false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "OzonCell/"+um.currentVersion)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}

	resp, err := um.apiClient.Do(req)
	if err != nil {
		return nil, "", false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		return nil, etag, true, nil
	}
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return nil, "", false, fmt.Errorf("превышен лимит запросов GitHub API (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, "", false, fmt.Errorf("HTTP %d от GitHub API", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMetadataResponseSize))
	if err != nil {
		return nil, "", false, err
	}

	var gh githubReleaseResponse
	if err := json.Unmarshal(body, &gh); err != nil {
		return nil, "", false, fmt.Errorf("некорректный JSON ответа GitHub API: %w", err)
	}
	if gh.Draft || gh.Prerelease {
		return nil, "", false, errors.New("последний релиз помечен как draft/prerelease")
	}
	if strings.TrimSpace(gh.TagName) == "" {
		return nil, "", false, errors.New("в ответе GitHub API отсутствует tag_name")
	}

	targetAsset := assetNameForArch(um.goarch)
	if targetAsset == "" {
		return nil, "", false, fmt.Errorf("неподдерживаемая архитектура: %s", um.goarch)
	}

	cand := &releaseCandidate{
		TagName:     strings.TrimSpace(gh.TagName),
		Body:        gh.Body,
		HTMLURL:     strings.TrimSpace(gh.HTMLURL),
		PublishedAt: strings.TrimSpace(gh.PublishedAt),
		AssetName:   targetAsset,
		Source:      "github_api",
	}

	for _, a := range gh.Assets {
		name := strings.TrimSpace(a.Name)
		if strings.EqualFold(name, targetAsset) {
			cand.AssetName = name
			cand.DownloadURL = strings.TrimSpace(a.BrowserDownloadURL)
			cand.AssetSize = a.Size
			if sha, ok := parseSHA256Digest(a.Digest); ok {
				cand.ExpectedSHA256 = sha
			}
		} else if strings.EqualFold(name, "SHA256SUMS.txt") {
			cand.SHA256SumsURL = strings.TrimSpace(a.BrowserDownloadURL)
		}
	}

	if cand.DownloadURL == "" {
		return nil, "", false, fmt.Errorf("в релизе %s не найден файл %s", cand.TagName, targetAsset)
	}
	if !um.isTrustedURL(cand.DownloadURL) {
		return nil, "", false, errors.New("ссылка на файл обновления ведёт на недоверенный домен")
	}
	if cand.SHA256SumsURL != "" && !um.isTrustedURL(cand.SHA256SumsURL) {
		cand.SHA256SumsURL = ""
	}
	if cand.HTMLURL == "" {
		cand.HTMLURL = fmt.Sprintf("https://github.com/%s/releases/tag/%s", um.repo, cand.TagName)
	}

	return cand, strings.TrimSpace(resp.Header.Get("ETag")), false, nil
}

func (um *UpdateManager) fetchFromManifest() (*releaseCandidate, error) {
	if !um.isTrustedURL(um.manifestURL) {
		return nil, errors.New("недоверенный адрес update.json")
	}

	req, err := http.NewRequest(http.MethodGet, um.manifestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "OzonCell/"+um.currentVersion)

	resp, err := um.apiClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d при загрузке update.json", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMetadataResponseSize))
	if err != nil {
		return nil, err
	}

	var m updateManifestResponse
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("некорректный update.json: %w", err)
	}

	tag := strings.TrimSpace(m.TagName)
	if tag == "" {
		tag = strings.TrimSpace(m.Version)
	}
	if tag == "" {
		return nil, errors.New("в update.json не указана версия")
	}

	asset, ok := m.Assets[um.goarch]
	if !ok || strings.TrimSpace(asset.URL) == "" {
		return nil, fmt.Errorf("в update.json нет файла для архитектуры %s", um.goarch)
	}
	if !um.isTrustedURL(asset.URL) {
		return nil, errors.New("ссылка в update.json ведёт на недоверенный домен")
	}

	expectedSHA := strings.ToLower(strings.TrimSpace(asset.SHA256))
	if expectedSHA != "" && !isValidSHA256Hex(expectedSHA) {
		return nil, errors.New("некорректный формат sha256 в update.json")
	}

	releaseURL := strings.TrimSpace(m.ReleaseURL)
	if releaseURL == "" {
		releaseURL = fmt.Sprintf("https://github.com/%s/releases/tag/%s", um.repo, tag)
	}

	return &releaseCandidate{
		TagName:        tag,
		Body:           m.ReleaseNotes,
		HTMLURL:        releaseURL,
		PublishedAt:    strings.TrimSpace(m.PublishedAt),
		AssetName:      strings.TrimSpace(asset.Name),
		DownloadURL:    strings.TrimSpace(asset.URL),
		AssetSize:      asset.Size,
		ExpectedSHA256: expectedSHA,
		Source:         "manifest",
	}, nil
}

func (um *UpdateManager) fetchExpectedSHA256FromSums(sumsURL, assetName string) (string, error) {
	if !um.isTrustedURL(sumsURL) {
		return "", errors.New("недоверенный адрес SHA256SUMS.txt")
	}
	req, err := http.NewRequest(http.MethodGet, sumsURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "OzonCell/"+um.currentVersion)

	resp, err := um.apiClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d при загрузке SHA256SUMS.txt", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if err != nil {
		return "", err
	}

	return parseSHA256Sums(string(body), assetName)
}

// StartInstall запускает фоновое скачивание, проверку целостности, подмену exe и перезапуск.
func (um *UpdateManager) StartInstall() error {
	um.mu.Lock()
	if isActiveInstallState(um.status.State) {
		um.mu.Unlock()
		return errors.New("обновление уже выполняется")
	}
	rel := um.pendingRelease
	if rel == nil || !um.status.UpdateAvailable {
		um.mu.Unlock()
		return errors.New("нет доступного обновления для установки")
	}
	canSelf, reason := checkExecutableWritable(um.exePath)
	um.status.CanSelfUpdate = canSelf
	um.status.SelfUpdateReason = reason
	if !canSelf {
		um.mu.Unlock()
		return errors.New(reason)
	}

	um.status.State = UpdateStateDownloading
	um.status.Error = ""
	um.status.DownloadedBytes = 0
	um.status.TotalBytes = rel.AssetSize
	um.status.ProgressPercent = 0
	um.status.ChecksumVerified = false
	relCopy := *rel
	um.mu.Unlock()

	go um.installWorker(relCopy)
	return nil
}

func (um *UpdateManager) failInstall(err error) {
	log.Printf("[Updater:ERROR] %v", err)
	um.mu.Lock()
	defer um.mu.Unlock()
	um.status.State = UpdateStateError
	um.status.Error = err.Error()
}

func (um *UpdateManager) installWorker(rel releaseCandidate) {
	// 1. Уточняем ожидаемую контрольную сумму SHA-256 (если в релизе есть SHA256SUMS.txt)
	expectedSHA := strings.ToLower(strings.TrimSpace(rel.ExpectedSHA256))
	if rel.SHA256SumsURL != "" {
		sumFromFile, err := um.fetchExpectedSHA256FromSums(rel.SHA256SumsURL, rel.AssetName)
		if err != nil {
			um.failInstall(fmt.Errorf("не удалось получить контрольную сумму SHA256SUMS.txt: %w", err))
			return
		}
		if expectedSHA != "" && expectedSHA != sumFromFile {
			um.failInstall(errors.New("контрольная сумма из SHA256SUMS.txt не совпадает с метаданными релиза"))
			return
		}
		expectedSHA = sumFromFile
	}

	if !um.isTrustedURL(rel.DownloadURL) {
		um.failInstall(errors.New("недоверенный адрес загрузки обновления"))
		return
	}

	// 2. Потоковое скачивание в <exePath>.new
	newPath := um.exePath + ".new"
	actualSHA, written, err := um.downloadAsset(rel.DownloadURL, newPath, rel.AssetSize)
	if err != nil {
		_ = os.Remove(newPath)
		um.failInstall(fmt.Errorf("ошибка скачивания обновления: %w", err))
		return
	}

	// 3. Проверка целостности (размер, заголовок PE, SHA-256)
	um.mu.Lock()
	um.status.State = UpdateStateVerifying
	um.status.DownloadedBytes = written
	um.status.TotalBytes = written
	um.status.ProgressPercent = 100
	um.mu.Unlock()

	if err := verifyDownloadedExecutable(newPath, written, rel.AssetSize, um.minAssetSize, um.maxAssetSize, um.requirePESignature, expectedSHA, actualSHA); err != nil {
		_ = os.Remove(newPath)
		um.failInstall(fmt.Errorf("проверка файла обновления не пройдена: %w", err))
		return
	}

	um.mu.Lock()
	um.status.ChecksumVerified = expectedSHA != ""
	um.status.State = UpdateStateInstalling
	um.mu.Unlock()

	log.Printf("[Updater] Файл %s проверен (%d байт, SHA-256 проверен: %t). Выполняю замену...", rel.AssetName, written, expectedSHA != "")

	// 4. Атомарная замена текущего exe через переименование
	backupPath, err := swapExecutable(um.exePath, newPath)
	if err != nil {
		_ = os.Remove(newPath)
		um.failInstall(fmt.Errorf("не удалось заменить файл программы: %w", err))
		return
	}

	// 5. Запуск обновлённого процесса с ожиданием выхода текущего PID
	um.mu.Lock()
	um.status.State = UpdateStateRestarting
	um.mu.Unlock()

	restartArgs := buildRestartArgs(os.Args[1:], os.Getpid(), um.currentVersion)
	cmd := exec.Command(um.exePath, restartArgs...)
	cmd.Dir = filepath.Dir(um.exePath)
	if err := cmd.Start(); err != nil {
		log.Printf("[Updater:ERROR] Не удалось запустить новую версию (%v), выполняю откат...", err)
		if rbErr := rollbackExecutable(um.exePath, backupPath); rbErr != nil {
			log.Printf("[Updater:ERROR] Ошибка отката exe: %v", rbErr)
		}
		um.failInstall(fmt.Errorf("не удалось перезапустить программу (выполнен откат): %w", err))
		return
	}

	log.Printf("[Updater] ✅ Запущена новая версия %s (PID=%d). Завершаю старый процесс...", rel.TagName, cmd.Process.Pid)

	// Небольшая пауза, чтобы UI успел получить статус restarting
	time.Sleep(350 * time.Millisecond)

	um.mu.RLock()
	exitFn := um.onRequestExit
	um.mu.RUnlock()
	if exitFn != nil {
		exitFn()
	}

	// Страховочный выход, если окно или цикл сообщений не закрылись за 4 секунды
	go func() {
		time.Sleep(4 * time.Second)
		os.Exit(0)
	}()
}

func (um *UpdateManager) downloadAsset(downloadURL, dstPath string, expectedSize int64) (shaHex string, written int64, err error) {
	req, err := http.NewRequest(http.MethodGet, downloadURL, nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("User-Agent", "OzonCell/"+um.currentVersion)

	resp, err := um.downloadClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("HTTP %d при скачивании файла", resp.StatusCode)
	}

	total := expectedSize
	if resp.ContentLength > 0 {
		total = resp.ContentLength
		if expectedSize > 0 && resp.ContentLength != expectedSize {
			return "", 0, fmt.Errorf("размер ответа (%d) не совпадает с ожидаемым (%d)", resp.ContentLength, expectedSize)
		}
	}

	um.mu.Lock()
	um.status.TotalBytes = total
	um.mu.Unlock()

	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return "", 0, err
	}
	defer func() {
		if out != nil {
			_ = out.Close()
		}
	}()

	hasher := sha256.New()
	limited := io.LimitReader(resp.Body, um.maxAssetSize+1)

	buf := make([]byte, 32*1024)
	var lastUpdate time.Time

	for {
		n, rErr := limited.Read(buf)
		if n > 0 {
			if _, wErr := out.Write(buf[:n]); wErr != nil {
				return "", written, wErr
			}
			_, _ = hasher.Write(buf[:n])
			written += int64(n)
			if written > um.maxAssetSize {
				return "", written, fmt.Errorf("размер файла превышает допустимый лимит (%d МБ)", um.maxAssetSize/(1<<20))
			}

			now := time.Now()
			if lastUpdate.IsZero() || now.Sub(lastUpdate) >= 50*time.Millisecond || rErr == io.EOF {
				pct := 0
				if total > 0 {
					pct = int((written * 100) / total)
					if pct > 100 {
						pct = 100
					}
				}
				um.mu.Lock()
				um.status.DownloadedBytes = written
				um.status.TotalBytes = total
				um.status.ProgressPercent = pct
				um.mu.Unlock()
				lastUpdate = now
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			return "", written, rErr
		}
	}

	if err := out.Close(); err != nil {
		out = nil
		return "", written, err
	}
	out = nil

	if resp.ContentLength > 0 && written != resp.ContentLength {
		return "", written, fmt.Errorf("файл скачан не полностью (%d из %d байт)", written, resp.ContentLength)
	}

	return hex.EncodeToString(hasher.Sum(nil)), written, nil
}

func (um *UpdateManager) isTrustedURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if um.allowInsecureTestURLs {
		return scheme == "http" || scheme == "https"
	}
	if scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return trustedGitHubHosts[host]
}

// verifyDownloadedExecutable проверяет размер, PE-заголовок (MZ) и SHA-256.
func verifyDownloadedExecutable(path string, written, expectedSize, minSize, maxSize int64, requirePE bool, expectedSHA, actualSHA string) error {
	if written < minSize {
		return fmt.Errorf("файл слишком мал (%d байт)", written)
	}
	if maxSize > 0 && written > maxSize {
		return fmt.Errorf("файл слишком велик (%d байт)", written)
	}
	if expectedSize > 0 && written != expectedSize {
		return fmt.Errorf("размер файла (%d) не совпадает с указанным в релизе (%d)", written, expectedSize)
	}

	if requirePE {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		var header [2]byte
		_, rErr := io.ReadFull(f, header[:])
		_ = f.Close()
		if rErr != nil {
			return fmt.Errorf("не удалось прочитать заголовок файла: %w", rErr)
		}
		if header[0] != 'M' || header[1] != 'Z' {
			return errors.New("скачанный файл не является корректным Windows .exe (нет сигнатуры MZ)")
		}
	}

	if expectedSHA != "" {
		if !isValidSHA256Hex(expectedSHA) {
			return errors.New("некорректная эталонная контрольная сумма SHA-256")
		}
		if !strings.EqualFold(expectedSHA, actualSHA) {
			return fmt.Errorf("несовпадение SHA-256 (ожидалось %s, получено %s)", expectedSHA, actualSHA)
		}
	}
	return nil
}

// swapExecutable безопасно подменяет запущенный исполняемый файл через переименование.
func swapExecutable(exePath, newPath string) (backupPath string, err error) {
	backupPath = exePath + ".old"
	if err := os.Remove(backupPath); err != nil && !os.IsNotExist(err) {
		// Если предыдущий .old ещё занят (например, антивирусом), выбираем уникальное имя
		backupPath = fmt.Sprintf("%s.old.%d", exePath, time.Now().UnixNano())
	}

	if err := os.Rename(exePath, backupPath); err != nil {
		return "", fmt.Errorf("не удалось переименовать текущий файл: %w", err)
	}

	if err := os.Rename(newPath, exePath); err != nil {
		if rbErr := os.Rename(backupPath, exePath); rbErr != nil {
			return "", fmt.Errorf("сбой установки (%v) и отката (%v)", err, rbErr)
		}
		return "", fmt.Errorf("не удалось поместить новый файл на место: %w", err)
	}

	return backupPath, nil
}

// rollbackExecutable возвращает резервный файл на место после неудачного запуска нового.
func rollbackExecutable(exePath, backupPath string) error {
	if backupPath == "" {
		return errors.New("путь резервной копии пуст")
	}
	if _, err := os.Stat(backupPath); err != nil {
		return err
	}
	if err := os.Remove(exePath); err != nil && !os.IsNotExist(err) {
		failedPath := fmt.Sprintf("%s.failed.%d", exePath, time.Now().UnixNano())
		_ = os.Rename(exePath, failedPath)
	}
	return os.Rename(backupPath, exePath)
}

// CleanupOldExecutable удаляет оставшиеся после обновления файлы *.old / *.old.* / *.new.
func CleanupOldExecutable() {
	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		return
	}
	go cleanupOldExecutableAt(exePath, 5, 300*time.Millisecond)
}

func cleanupOldExecutableAt(exePath string, retries int, pause time.Duration) {
	dir := filepath.Dir(exePath)
	base := filepath.Base(exePath)
	lowerBase := strings.ToLower(base)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		lower := strings.ToLower(name)
		isTemp := lower == lowerBase+".old" ||
			lower == lowerBase+".new" ||
			strings.HasPrefix(lower, lowerBase+".old.") ||
			strings.HasPrefix(lower, lowerBase+".failed.")
		if !isTemp {
			continue
		}

		fullPath := filepath.Join(dir, name)
		for i := 0; i < retries; i++ {
			if rmErr := os.Remove(fullPath); rmErr == nil || os.IsNotExist(rmErr) {
				if rmErr == nil {
					log.Printf("[Updater] Удалён временный файл обновления: %s", name)
				}
				break
			}
			time.Sleep(pause)
		}
	}
}

// checkExecutableWritable проверяет, можно ли заменить текущий бинарник на месте.
func checkExecutableWritable(exePath string) (bool, string) {
	if strings.TrimSpace(exePath) == "" {
		return false, "Не удалось определить путь к файлу программы"
	}
	lower := strings.ToLower(filepath.Clean(exePath))
	if strings.Contains(lower, string(filepath.Separator)+"go-build") {
		return false, "Запуск через go run — автообновление доступно только для собранного .exe"
	}
	dir := filepath.Dir(exePath)
	tmp, err := os.CreateTemp(dir, ".ozoncell-write-check-*.tmp")
	if err != nil {
		return false, "Нет прав на запись в папку программы (например, Program Files). Скачайте обновление вручную."
	}
	tmpName := tmp.Name()
	_ = tmp.Close()
	_ = os.Remove(tmpName)
	return true, ""
}

// buildRestartArgs формирует аргументы для перезапуска новой версии с сохранением пользовательских флагов.
func buildRestartArgs(origArgs []string, currentPID int, currentVersion string) []string {
	skipFlags := map[string]bool{
		"wait-pid":     true,
		"updated-from": true,
		"app-version":  true,
	}

	var out []string
	passThrough := false
	for i := 0; i < len(origArgs); i++ {
		arg := origArgs[i]
		if passThrough {
			out = append(out, arg)
			continue
		}
		if arg == "--" {
			passThrough = true
			out = append(out, arg)
			continue
		}
		if strings.HasPrefix(arg, "-") {
			trimmed := strings.TrimLeft(arg, "-")
			name, _, hasEq := strings.Cut(trimmed, "=")
			if skipFlags[name] {
				if !hasEq && i+1 < len(origArgs) && !strings.HasPrefix(origArgs[i+1], "-") {
					i++
				}
				continue
			}
		}
		out = append(out, arg)
	}

	out = append(out, "-wait-pid", strconv.Itoa(currentPID), "-updated-from", currentVersion)
	return out
}

func isActiveInstallState(state string) bool {
	switch state {
	case UpdateStateDownloading, UpdateStateVerifying, UpdateStateInstalling, UpdateStateRestarting:
		return true
	default:
		return false
	}
}

// assetNameForArch возвращает ожидаемое имя релизного файла для целевой архитектуры Windows.
func assetNameForArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "OzonCell-Windows-x64.exe"
	case "386":
		return "OzonCell-Windows-x86.exe"
	default:
		return ""
	}
}

// IsDevVersion сообщает, является ли версия локальной сборкой без тега релиза.
func IsDevVersion(v string) bool {
	s := strings.TrimSpace(v)
	return s == "" || strings.EqualFold(s, "dev")
}

func versionsEqual(a, b string) bool {
	cmp, ok := CompareSemver(a, b)
	return ok && cmp == 0
}

type parsedSemver struct {
	major int
	minor int
	patch int
	pre   []string
}

func parseSemver(raw string) (parsedSemver, bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if s == "" {
		return parsedSemver{}, false
	}
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	var pre []string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		preStr := strings.TrimSpace(s[idx+1:])
		if preStr == "" {
			return parsedSemver{}, false
		}
		pre = strings.Split(preStr, ".")
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return parsedSemver{}, false
	}
	nums := [3]int{}
	for i, p := range parts {
		if p == "" {
			return parsedSemver{}, false
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return parsedSemver{}, false
		}
		nums[i] = n
	}
	return parsedSemver{
		major: nums[0],
		minor: nums[1],
		patch: nums[2],
		pre:   pre,
	}, true
}

// CompareSemver сравнивает две семантические версии.
// Возвращает (-1, true) если a < b, (0, true) если a == b, (1, true) если a > b.
func CompareSemver(a, b string) (int, bool) {
	pa, okA := parseSemver(a)
	pb, okB := parseSemver(b)
	if !okA || !okB {
		return 0, false
	}
	if pa.major != pb.major {
		if pa.major < pb.major {
			return -1, true
		}
		return 1, true
	}
	if pa.minor != pb.minor {
		if pa.minor < pb.minor {
			return -1, true
		}
		return 1, true
	}
	if pa.patch != pb.patch {
		if pa.patch < pb.patch {
			return -1, true
		}
		return 1, true
	}

	// Без pre-release версия выше, чем с pre-release (1.6.0 > 1.6.0-beta.1)
	if len(pa.pre) == 0 && len(pb.pre) == 0 {
		return 0, true
	}
	if len(pa.pre) == 0 {
		return 1, true
	}
	if len(pb.pre) == 0 {
		return -1, true
	}

	minLen := len(pa.pre)
	if len(pb.pre) < minLen {
		minLen = len(pb.pre)
	}
	for i := 0; i < minLen; i++ {
		xa, xb := pa.pre[i], pb.pre[i]
		if xa == xb {
			continue
		}
		na, errA := strconv.Atoi(xa)
		nb, errB := strconv.Atoi(xb)
		if errA == nil && errB == nil {
			if na < nb {
				return -1, true
			}
			return 1, true
		}
		if errA == nil {
			return -1, true
		}
		if errB == nil {
			return 1, true
		}
		if xa < xb {
			return -1, true
		}
		return 1, true
	}
	if len(pa.pre) < len(pb.pre) {
		return -1, true
	}
	if len(pa.pre) > len(pb.pre) {
		return 1, true
	}
	return 0, true
}

func parseSHA256Digest(digest string) (string, bool) {
	d := strings.TrimSpace(digest)
	if strings.HasPrefix(strings.ToLower(d), "sha256:") {
		d = strings.TrimSpace(d[len("sha256:"):])
	}
	d = strings.ToLower(d)
	if isValidSHA256Hex(d) {
		return d, true
	}
	return "", false
}

func parseSHA256Sums(content, assetName string) (string, error) {
	target := strings.ToLower(strings.TrimSpace(assetName))
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hash := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		name = filepath.Base(name)
		if strings.ToLower(name) == target {
			if !isValidSHA256Hex(hash) {
				return "", fmt.Errorf("некорректный SHA-256 для %s", assetName)
			}
			return hash, nil
		}
	}
	return "", fmt.Errorf("файл %s не найден в SHA256SUMS.txt", assetName)
}

func isValidSHA256Hex(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
