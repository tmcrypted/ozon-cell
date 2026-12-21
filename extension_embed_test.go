package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSyncEmbeddedExtension(t *testing.T) {
	dataDir := t.TempDir()

	// 1. Первичная распаковка всех файлов расширения
	extDir, version, updated, err := SyncEmbeddedExtension(dataDir)
	if err != nil {
		t.Fatalf("first sync failed: %v", err)
	}
	wantDir := filepath.Join(dataDir, "extension")
	if extDir != wantDir {
		t.Fatalf("extDir = %q, want %q", extDir, wantDir)
	}
	if version == "" {
		t.Fatalf("expected non-empty extension version from manifest.json")
	}
	if updated < 7 {
		t.Fatalf("expected at least 7 extracted files, got %d", updated)
	}

	required := []string{
		"manifest.json",
		"background.js",
		"content.js",
		"injected.js",
		"popup.html",
		"popup.js",
		filepath.Join("icons", "icon.png"),
	}
	for _, rel := range required {
		if !fileExists(filepath.Join(extDir, rel)) {
			t.Fatalf("missing extracted extension file: %s", rel)
		}
	}

	// 2. Повторный запуск — ничего не перезаписывается
	_, _, updatedAgain, err := SyncEmbeddedExtension(dataDir)
	if err != nil {
		t.Fatalf("second sync failed: %v", err)
	}
	if updatedAgain != 0 {
		t.Fatalf("expected 0 updated files on idempotent sync, got %d", updatedAgain)
	}

	// 3. При изменении файла на диске он автоматически восстанавливается
	bgPath := filepath.Join(extDir, "background.js")
	if err := os.WriteFile(bgPath, []byte("// outdated"), 0644); err != nil {
		t.Fatalf("corrupt background.js: %v", err)
	}
	_, _, updatedRestored, err := SyncEmbeddedExtension(dataDir)
	if err != nil {
		t.Fatalf("restore sync failed: %v", err)
	}
	if updatedRestored != 1 {
		t.Fatalf("expected 1 restored file, got %d", updatedRestored)
	}
	restored, _ := os.ReadFile(bgPath)
	if string(restored) == "// outdated" || len(restored) < 100 {
		t.Fatalf("background.js was not properly restored")
	}
}
