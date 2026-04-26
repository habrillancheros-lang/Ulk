package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func buildFakeClaudeForUninstall(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	paths := map[string]string{
		"commands/ulk/bruce.md":           "# bruce",
		"commands/ulk/vps/securite.md":    "# vps",
		"agents/ulk-bruce.md":             "# agent",
		"skills/swift-swiftui/SKILL.md":   "# swift",
		"skills/figma-use/SKILL.md":       "# figma",
		"skills/ulk-my/SKILL.md":          "# ulk",
		"skills/user-custom/SKILL.md":     "# user (should survive)",
	}
	for p, c := range paths {
		full := filepath.Join(dir, p)
		os.MkdirAll(filepath.Dir(full), 0755)
		os.WriteFile(full, []byte(c), 0644)
	}
	return dir
}

func TestUninstallModuleRemovesSkills(t *testing.T) {
	claude := buildFakeClaudeForUninstall(t)
	t.Setenv("CLAUDE_DIR", claude)

	if err := uninstallModule("swift-skills", claude); err != nil {
		t.Fatalf("uninstallModule: %v", err)
	}

	if _, err := os.Stat(filepath.Join(claude, "skills", "swift-swiftui")); !os.IsNotExist(err) {
		t.Error("swift skill should be removed")
	}
	// user-custom untouched
	if _, err := os.Stat(filepath.Join(claude, "skills", "user-custom")); err != nil {
		t.Errorf("user-custom should survive: %v", err)
	}
}

func TestUninstallModuleUnknownKey(t *testing.T) {
	if err := uninstallModule("nonexistent-module", t.TempDir()); err == nil {
		t.Error("expected error for unknown module key")
	}
}

func TestUninstallAllRemovesCommandsAndAgents(t *testing.T) {
	claude := buildFakeClaudeForUninstall(t)
	t.Setenv("HOME", t.TempDir()) // avoid touching real ~/.ulk

	if err := uninstallAll(claude); err != nil {
		t.Fatalf("uninstallAll: %v", err)
	}

	if _, err := os.Stat(filepath.Join(claude, "commands", "ulk")); !os.IsNotExist(err) {
		t.Error("commands/ulk should be removed by --all")
	}
	if _, err := os.Stat(filepath.Join(claude, "skills", "swift-swiftui")); !os.IsNotExist(err) {
		t.Error("swift skill should be removed by --all")
	}
	// user-custom should survive
	if _, err := os.Stat(filepath.Join(claude, "skills", "user-custom")); err != nil {
		t.Errorf("user-custom should survive --all: %v", err)
	}
}

func TestUninstallAllIsIdempotent(t *testing.T) {
	claude := buildFakeClaudeForUninstall(t)
	t.Setenv("HOME", t.TempDir())

	if err := uninstallAll(claude); err != nil {
		t.Fatalf("first uninstallAll: %v", err)
	}
	// Second call should not error even if paths are already gone
	if err := uninstallAll(claude); err != nil {
		t.Fatalf("second uninstallAll: %v", err)
	}
}
