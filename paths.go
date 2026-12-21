package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const appDataFolderName = "OzonCell"

// ResolveAppDataDir возвращает постоянную папку данных пользователя (%APPDATA%\OzonCell на Windows)
// и создает её при необходимости.
func ResolveAppDataDir() (string, error) {
	baseDir, err := os.UserConfigDir()
	if err != nil || baseDir == "" {
		return "", fmt.Errorf("не удалось определить системную папку конфигурации: %w", err)
	}
	dir := filepath.Join(baseDir, appDataFolderName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("не удалось создать папку данных %s: %w", dir, err)
	}
	return dir, nil
}

// ResolveDataPaths определяет итоговые пути к config.json и kgt.db.
// Если пользователь не передавал явные флаги -config/-db, файлы хранятся в %APPDATA%\OzonCell\
// с автоматической одноразовой миграцией старых файлов из папки программы/текущей папки.
func ResolveDataPaths(configFlag, dbFlag string, configFlagSet, dbFlagSet bool) (configPath, dbPath, dataDir string, migrated []string) {
	appDir, err := ResolveAppDataDir()
	if err != nil {
		// Безопасный fallback на текущую папку, если UserConfigDir недоступен
		return configFlag, dbFlag, ".", nil
	}

	var legacyDirs []string
	if exePath, exeErr := os.Executable(); exeErr == nil {
		legacyDirs = append(legacyDirs, filepath.Dir(exePath))
	}
	if cwd, cwdErr := os.Getwd(); cwdErr == nil {
		legacyDirs = append(legacyDirs, cwd)
	}

	return resolveDataPathsWithDirs(appDir, legacyDirs, configFlag, dbFlag, configFlagSet, dbFlagSet)
}

func resolveDataPathsWithDirs(appDir string, legacyDirs []string, configFlag, dbFlag string, configFlagSet, dbFlagSet bool) (configPath, dbPath, dataDir string, migrated []string) {
	dataDir = appDir
	_ = os.MkdirAll(appDir, 0755)

	if configFlagSet {
		configPath = configFlag
	} else {
		configPath = filepath.Join(appDir, "config.json")
		if src, ok := migrateIfNeeded(configPath, "config.json", legacyDirs); ok {
			migrated = append(migrated, fmt.Sprintf("config.json (%s -> %s)", src, configPath))
		}
	}

	if dbFlagSet {
		dbPath = dbFlag
	} else {
		dbPath = filepath.Join(appDir, "kgt.db")
		if src, ok := migrateIfNeeded(dbPath, "kgt.db", legacyDirs); ok {
			migrated = append(migrated, fmt.Sprintf("kgt.db (%s -> %s)", src, dbPath))
			// Если база использовала WAL-режим, переносим companion-файлы рядом с исходной БД
			srcDir := filepath.Dir(src)
			for _, suffix := range []string{"-wal", "-shm"} {
				sideSrc := filepath.Join(srcDir, "kgt.db"+suffix)
				sideDst := dbPath + suffix
				if fileExists(sideSrc) && !fileExists(sideDst) {
					_ = copyFileAtomic(sideSrc, sideDst)
				}
			}
		}
	}

	return configPath, dbPath, dataDir, migrated
}

func migrateIfNeeded(dstPath, fileName string, legacyDirs []string) (string, bool) {
	if fileExists(dstPath) {
		return "", false
	}

	dstAbs, _ := filepath.Abs(dstPath)
	seen := make(map[string]bool)

	for _, dir := range legacyDirs {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, fileName)
		candAbs, err := filepath.Abs(candidate)
		if err != nil {
			candAbs = candidate
		}
		if seen[candAbs] || candAbs == dstAbs {
			continue
		}
		seen[candAbs] = true

		if fileExists(candidate) {
			if err := copyFileAtomic(candidate, dstPath); err == nil {
				return candidate, true
			}
		}
	}
	return "", false
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func copyFileAtomic(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := dst + ".migrate.tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
