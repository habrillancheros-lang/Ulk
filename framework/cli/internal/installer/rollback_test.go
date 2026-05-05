package installer

import (
	"os"
	"path/filepath"
	"testing"
)

func buildFakeClaude(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	paths := map[string]string{
		"commands/ulk/bruce.md":            "# bruce",
		"commands/ulk/agents/godspeed.md":  "# godspeed",
		"agents/ulk-bruce.md":              "# memory bruce",
		"skills/ulk-my-skill/SKILL.md":     "# my skill",
		"skills/figma-figma-use/SKILL.md":  "# figma-use",
		"skills/user-custom/SKILL.md":      "# user custom (not ulk)",
	}
	for p, content := range paths {
		full := filepath.Join(dir, p)
		os.MkdirAll(filepath.Dir(full), 0755)
		os.WriteFile(full, []byte(content), 0644)
	}
	return dir
}

func newTestRollback(t *testing.T) *Rollback {
	t.Helper()
	return &Rollback{BackupRoot: filepath.Join(t.TempDir(), "backups")}
}

func TestNewRollback(t *testing.T) {
	tmpHome, cleanup := withTempHome(t)
	defer cleanup()

	rb, err := NewRollback()
	if err != nil {
		t.Fatalf("NewRollback: %v", err)
	}
	if rb.BackupRoot == "" {
		t.Error("BackupRoot should not be empty")
	}
	expected := filepath.Join(tmpHome, ".ulk", "backups")
	if rb.BackupRoot != expected {
		t.Errorf("BackupRoot: got %q, want %q", rb.BackupRoot, expected)
	}
}

func TestBackupCreatesSnapshot(t *testing.T) {
	claude := buildFakeClaude(t)
	rb := newTestRollback(t)

	info, err := rb.Backup(claude, "4.1.0")
	if err != nil {
		t.Fatalf("Backup: %v", err)
	}
	if info.Path == "" {
		t.Fatal("expected non-empty backup path")
	}
	if info.Version != "4.1.0" {
		t.Errorf("version: got %q, want %q", info.Version, "4.1.0")
	}

	// commands backed up
	if _, err := os.Stat(filepath.Join(info.Path, "commands", "ulk", "bruce.md")); err != nil {
		t.Errorf("bruce.md not in backup: %v", err)
	}
	// agent backed up
	if _, err := os.Stat(filepath.Join(info.Path, "agents", "ulk-bruce.md")); err != nil {
		t.Errorf("ulk-bruce.md not in backup: %v", err)
	}
	// ulk skill backed up
	if _, err := os.Stat(filepath.Join(info.Path, "skills", "ulk-my-skill", "SKILL.md")); err != nil {
		t.Errorf("ulk-my-skill not in backup: %v", err)
	}
	// figma skill backed up
	if _, err := os.Stat(filepath.Join(info.Path, "skills", "figma-figma-use", "SKILL.md")); err != nil {
		t.Errorf("figma-figma-use not in backup: %v", err)
	}
	// user custom skill NOT backed up
	if _, err := os.Stat(filepath.Join(info.Path, "skills", "user-custom")); !os.IsNotExist(err) {
		t.Error("user-custom skill should NOT be in backup")
	}
}

func TestBackupSkipsBrokenSymlink(t *testing.T) {
	claude := buildFakeClaude(t)
	// Add a broken symlink in agents/ — simulates iCloud-evicted file or stale entry
	broken := filepath.Join(claude, "agents", "ulk-ghost.md")
	if err := os.Symlink("/nonexistent/target.md", broken); err != nil {
		t.Skipf("symlink not supported on this fs: %v", err)
	}
	rb := newTestRollback(t)

	info, err := rb.Backup(claude, "4.1.0")
	if err != nil {
		t.Fatalf("Backup should not fail on broken symlink, got: %v", err)
	}
	// Other files still backed up
	if _, err := os.Stat(filepath.Join(info.Path, "agents", "ulk-bruce.md")); err != nil {
		t.Errorf("ulk-bruce.md should still be in backup: %v", err)
	}
	// Broken symlink skipped
	if _, err := os.Stat(filepath.Join(info.Path, "agents", "ulk-ghost.md")); !os.IsNotExist(err) {
		t.Error("broken symlink should NOT be in backup")
	}
}

func TestBackupEmptyWhenNothingInstalled(t *testing.T) {
	claude := t.TempDir()
	rb := newTestRollback(t)

	info, err := rb.Backup(claude, "4.1.0")
	if err != nil {
		t.Fatalf("Backup: %v", err)
	}
	if info.Path != "" {
		t.Errorf("expected empty path for fresh install, got %q", info.Path)
	}
}

func TestRestoreRecoversFiles(t *testing.T) {
	claude := buildFakeClaude(t)
	rb := newTestRollback(t)

	info, err := rb.Backup(claude, "4.1.0")
	if err != nil {
		t.Fatalf("Backup: %v", err)
	}

	// Simulate failed install: wipe ulk-managed files
	os.RemoveAll(filepath.Join(claude, "commands", "ulk"))
	os.Remove(filepath.Join(claude, "agents", "ulk-bruce.md"))
	os.RemoveAll(filepath.Join(claude, "skills", "ulk-my-skill"))

	if err := rb.Restore(info, claude); err != nil {
		t.Fatalf("Restore: %v", err)
	}

	if _, err := os.Stat(filepath.Join(claude, "commands", "ulk", "bruce.md")); err != nil {
		t.Errorf("bruce.md not restored: %v", err)
	}
	if _, err := os.Stat(filepath.Join(claude, "agents", "ulk-bruce.md")); err != nil {
		t.Errorf("ulk-bruce.md not restored: %v", err)
	}
	if _, err := os.Stat(filepath.Join(claude, "skills", "ulk-my-skill", "SKILL.md")); err != nil {
		t.Errorf("ulk-my-skill not restored: %v", err)
	}
}

func TestRestoreNilInfoIsNoOp(t *testing.T) {
	rb := newTestRollback(t)
	if err := rb.Restore(nil, t.TempDir()); err != nil {
		t.Errorf("Restore(nil) should be no-op, got: %v", err)
	}
}

func TestCleanupRemovesBackup(t *testing.T) {
	claude := buildFakeClaude(t)
	rb := newTestRollback(t)

	info, _ := rb.Backup(claude, "4.1.0")
	if err := rb.Cleanup(info); err != nil {
		t.Fatalf("Cleanup: %v", err)
	}
	if _, err := os.Stat(info.Path); !os.IsNotExist(err) {
		t.Error("backup dir should be removed after Cleanup")
	}
}

func TestCleanupNilInfoIsNoOp(t *testing.T) {
	rb := newTestRollback(t)
	if err := rb.Cleanup(nil); err != nil {
		t.Errorf("Cleanup(nil) should be no-op, got: %v", err)
	}
}

func TestIsUlkSkill(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"ulk-my-skill", true},
		{"figma-figma-use", true},
		{"swift-swiftui-pro", true},
		{"context-audit", true},
		{"cwb-app-icon", true},
		{"user-custom", false},
		{"my-plugin", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isUlkSkill(c.name); got != c.want {
			t.Errorf("isUlkSkill(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}
