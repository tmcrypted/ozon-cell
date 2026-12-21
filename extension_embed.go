package main

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed extension
var embeddedExtensionFS embed.FS

// SyncEmbeddedExtension распаковывает встроенное браузерное расширение в постоянную папку
// <dataDir>\extension (%APPDATA%\OzonCell\extension на Windows).
// Файлы перезаписываются атомарно только при отсутствии или несовпадении SHA-256.
func SyncEmbeddedExtension(dataDir string) (extDir string, version string, updatedFiles int, err error) {
	if dataDir == "" {
		return "", "", 0, fmt.Errorf("пустой путь директории данных")
	}

	extDir = filepath.Join(dataDir, "extension")
	if err := os.MkdirAll(extDir, 0755); err != nil {
		return "", "", 0, fmt.Errorf("не удалось создать папку расширения %s: %w", extDir, err)
	}

	// Читаем версию расширения из встроенного manifest.json
	if manifestData, mErr := embeddedExtensionFS.ReadFile("extension/manifest.json"); mErr == nil {
		var meta struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(manifestData, &meta) == nil {
			version = strings.TrimSpace(meta.Version)
		}
	}

	walkErr := fs.WalkDir(embeddedExtensionFS, "extension", func(path string, d fs.DirEntry, wErr error) error {
		if wErr != nil {
			return wErr
		}
		rel := strings.TrimPrefix(path, "extension")
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			return nil
		}

		dstPath := filepath.Join(extDir, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(dstPath, 0755)
		}

		embeddedBytes, rErr := embeddedExtensionFS.ReadFile(path)
		if rErr != nil {
			return fmt.Errorf("ошибка чтения встроенного файла %s: %w", path, rErr)
		}

		wantHash := sha256.Sum256(embeddedBytes)
		if existingBytes, eErr := os.ReadFile(dstPath); eErr == nil {
			if sha256.Sum256(existingBytes) == wantHash {
				return nil
			}
		}

		if err := writeFileAtomic(dstPath, embeddedBytes, 0644); err != nil {
			return fmt.Errorf("ошибка обновления файла расширения %s: %w", dstPath, err)
		}
		updatedFiles++
		return nil
	})
	if walkErr != nil {
		return extDir, version, updatedFiles, walkErr
	}

	return extDir, version, updatedFiles, nil
}

func writeFileAtomic(dstPath string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return err
	}
	tmpPath := dstPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dstPath); err != nil {
		_ = os.Remove(tmpPath)
		return os.WriteFile(dstPath, data, perm)
	}
	return nil
}

// OpenFolderInExplorer открывает указанную директорию в Проводнике Windows
func OpenFolderInExplorer(dir string) error {
	clean := filepath.Clean(dir)
	if clean == "" || clean == "." {
		return fmt.Errorf("путь к папке не задан")
	}
	if err := os.MkdirAll(clean, 0755); err != nil {
		return fmt.Errorf("не удалось открыть или создать папку %s: %w", clean, err)
	}
	return exec.Command("explorer.exe", clean).Start()
}
