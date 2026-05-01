package installer

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func withTempHome(t *testing.T) (string, func()) {
	t.Helper()
	tmp := t.TempDir()
	orig := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	return tmp, func() { os.Setenv("HOME", orig) }
}

func TestNewState(t *testing.T) {
	s := NewState("5.0.0", "/home/user/.claude")
	if s.Version != "5.0.0" {
		t.Errorf("version: got %q, want %q", s.Version, "5.0.0")
	}
	if s.Source != "github.com/izo/ulk" {
		t.Errorf("source: got %q", s.Source)
	}
	if len(s.Modules) != len(All) {
		t.Errorf("modules count: got %d, want %d", len(s.Modules), len(All))
	}
	if s.InstalledAt.IsZero() {
		t.Error("installedAt should not be zero")
	}
}

func TestSaveAndLoad(t *testing.T) {
	_, cleanup := withTempHome(t)
	defer cleanup()

	s := NewState("5.0.0", "/home/user/.claude")
	s.SetEnabled("figma-skills", true)
	s.Checksums["agents/"] = "sha256:abc123"

	if err := Save(s); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Version != s.Version {
		t.Errorf("version mismatch: got %q, want %q", loaded.Version, s.Version)
	}
	if !loaded.IsEnabled("figma-skills") {
		t.Error("figma-skills should be true after save/load")
	}
	if loaded.Checksums["agents/"] != "sha256:abc123" {
		t.Errorf("checksum mismatch: got %q", loaded.Checksums["agents/"])
	}
}

func TestSaveAtomic(t *testing.T) {
	tmpHome, cleanup := withTempHome(t)
	defer cleanup()

	s := NewState("5.0.0", "/home/user/.claude")
	if err := Save(s); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// le fichier .tmp ne doit pas rester après Save
	tmpFile := filepath.Join(tmpHome, ".ulk", "state.json.tmp")
	if _, err := os.Stat(tmpFile); !os.IsNotExist(err) {
		t.Error("tmp file should not exist after successful Save")
	}
}

func TestExists(t *testing.T) {
	_, cleanup := withTempHome(t)
	defer cleanup()

	if Exists() {
		t.Error("Exists() should be false before first Save")
	}
	s := NewState("5.0.0", "/home/user/.claude")
	if err := Save(s); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !Exists() {
		t.Error("Exists() should be true after Save")
	}
}

func TestLoadNotFound(t *testing.T) {
	_, cleanup := withTempHome(t)
	defer cleanup()

	_, err := Load()
	if !os.IsNotExist(err) {
		t.Errorf("Load on missing file: expected IsNotExist, got %v", err)
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	tmpHome, cleanup := withTempHome(t)
	defer cleanup()

	// Write a malformed state file
	dir := filepath.Join(tmpHome, ".ulk")
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, "state.json"), []byte("not json{{{"), 0644)

	_, err := Load()
	if err == nil {
		t.Error("Load with invalid JSON should return an error")
	}
}

func TestSaveFailsWhenUlkDirIsFile(t *testing.T) {
	tmpHome, cleanup := withTempHome(t)
	defer cleanup()
	// Block .ulk directory creation by placing a regular file there
	os.WriteFile(filepath.Join(tmpHome, ".ulk"), []byte("x"), 0644)
	s := NewState("5.0.0", "/tmp/.claude")
	if err := Save(s); err == nil {
		t.Error("Save should fail when .ulk path is a file")
	}
}

func TestEnabledMap(t *testing.T) {
	s := NewState("5.0.0", "/tmp/.claude")
	s.SetEnabled("figma-skills", true)
	s.SetEnabled("vps", false)

	m := s.EnabledMap()
	if !m["figma-skills"] {
		t.Error("EnabledMap: figma-skills should be true")
	}
	if m["vps"] {
		t.Error("EnabledMap: vps should be false")
	}
	if len(m) != len(All) {
		t.Errorf("EnabledMap len: got %d, want %d", len(m), len(All))
	}
}

func TestStateWithBackup(t *testing.T) {
	_, cleanup := withTempHome(t)
	defer cleanup()

	s := NewState("5.0.0", "/home/user/.claude")
	s.Backup = &BackupInfo{
		Path:      "~/.ulk/backups/4.1.0/",
		Version:   "4.1.0",
		CreatedAt: time.Now().UTC(),
	}
	if err := Save(s); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Backup == nil {
		t.Fatal("backup should not be nil after save/load")
	}
	if loaded.Backup.Version != "4.1.0" {
		t.Errorf("backup version: got %q, want %q", loaded.Backup.Version, "4.1.0")
	}
}
