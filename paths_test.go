package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDataPaths_MigratesLegacyFiles(t *testing.T) {
	appDir := filepath.Join(t.TempDir(), "OzonCell")
	legacyDir := filepath.Join(t.TempDir(), "legacy")
	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		t.Fatalf("mkdir legacy: %v", err)
	}

	wantCfg := `{"server_port":8080,"printer_name":"MyXprinter"}`
	wantDB := "sqlite-bytes"
	if err := os.WriteFile(filepath.Join(legacyDir, "config.json"), []byte(wantCfg), 0644); err != nil {
		t.Fatalf("write legacy config: %v", err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "kgt.db"), []byte(wantDB), 0644); err != nil {
		t.Fatalf("write legacy db: %v", err)
	}

	cfgPath, dbPath, dataDir, migrated := resolveDataPathsWithDirs(
		appDir, []string{legacyDir}, "config.json", "kgt.db", false, false,
	)

	if dataDir != appDir {
		t.Fatalf("dataDir = %q, want %q", dataDir, appDir)
	}
	if cfgPath != filepath.Join(appDir, "config.json") {
		t.Fatalf("cfgPath = %q, want %q", cfgPath, filepath.Join(appDir, "config.json"))
	}
	if dbPath != filepath.Join(appDir, "kgt.db") {
		t.Fatalf("dbPath = %q, want %q", dbPath, filepath.Join(appDir, "kgt.db"))
	}
	if len(migrated) != 2 {
		t.Fatalf("expected 2 migrated entries, got %d: %v", len(migrated), migrated)
	}

	gotCfg, err := os.ReadFile(cfgPath)
	if err != nil || string(gotCfg) != wantCfg {
		t.Fatalf("migrated config mismatch: %q (err=%v)", string(gotCfg), err)
	}
	gotDB, err := os.ReadFile(dbPath)
	if err != nil || string(gotDB) != wantDB {
		t.Fatalf("migrated db mismatch: %q (err=%v)", string(gotDB), err)
	}

	// Повторный вызов не должен перезаписывать уже существующие файлы в appDir
	updatedCfg := `{"server_port":9090}`
	if err := os.WriteFile(cfgPath, []byte(updatedCfg), 0644); err != nil {
		t.Fatalf("update appDir config: %v", err)
	}
	_, _, _, migratedAgain := resolveDataPathsWithDirs(
		appDir, []string{legacyDir}, "config.json", "kgt.db", false, false,
	)
	if len(migratedAgain) != 0 {
		t.Fatalf("expected 0 migrated entries on second run, got %v", migratedAgain)
	}
	gotCfg2, _ := os.ReadFile(cfgPath)
	if string(gotCfg2) != updatedCfg {
		t.Fatalf("existing AppData config was overwritten: %q", string(gotCfg2))
	}
}

func TestResolveDataPaths_HonorsExplicitFlags(t *testing.T) {
	appDir := filepath.Join(t.TempDir(), "OzonCell")
	customCfg := filepath.Join(t.TempDir(), "custom.json")
	customDB := filepath.Join(t.TempDir(), "custom.db")

	cfgPath, dbPath, _, migrated := resolveDataPathsWithDirs(
		appDir, nil, customCfg, customDB, true, true,
	)

	if cfgPath != customCfg || dbPath != customDB {
		t.Fatalf("explicit flags not honored: cfg=%q db=%q", cfgPath, dbPath)
	}
	if len(migrated) != 0 {
		t.Fatalf("unexpected migration with explicit flags: %v", migrated)
	}
}
