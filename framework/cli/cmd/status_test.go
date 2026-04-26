package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func buildFakeClaudeForStatus(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"commands/ulk/bruce.md":           "# bruce",
		"commands/ulk/godspeed.md":        "# godspeed",
		"commands/ulk/sub/other.md":       "# other",
		"agents/ulk-bruce.md":             "# agent1",
		"agents/ulk-godspeed.md":          "# agent2",
		"skills/figma-use/SKILL.md":       "# figma",
		"skills/swift-swiftui/SKILL.md":   "# swift",
		"skills/ulk-my/SKILL.md":          "# ulk skill",
	}
	for p, c := range files {
		full := filepath.Join(dir, p)
		os.MkdirAll(filepath.Dir(full), 0755)
		os.WriteFile(full, []byte(c), 0644)
	}
	return dir
}

func TestDirExists(t *testing.T) {
	dir := t.TempDir()
	if !dirExists(dir) {
		t.Error("existing dir should return true")
	}
	if dirExists(filepath.Join(dir, "nonexistent")) {
		t.Error("nonexistent dir should return false")
	}
	// A file is not a dir
	f := filepath.Join(dir, "file.txt")
	os.WriteFile(f, []byte("x"), 0644)
	if dirExists(f) {
		t.Error("file should not be considered a dir")
	}
}

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "test.md")
	if fileExists(f) {
		t.Error("nonexistent file should return false")
	}
	os.WriteFile(f, []byte("x"), 0644)
	if !fileExists(f) {
		t.Error("existing file should return true")
	}
	if fileExists(dir) {
		t.Error("directory should not be considered a file")
	}
}

func TestCountFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.md", "b.md", "c.txt", "d.md"} {
		os.WriteFile(filepath.Join(dir, name), []byte("x"), 0644)
	}
	n, err := countFiles(dir, ".md")
	if err != nil {
		t.Fatalf("countFiles: %v", err)
	}
	if n != 3 {
		t.Errorf("want 3 .md files, got %d", n)
	}
}

func TestCountFilesNonExistentDir(t *testing.T) {
	_, err := countFiles("/does/not/exist", ".md")
	if err == nil {
		t.Error("expected error for nonexistent dir")
	}
}

func TestCountGlob(t *testing.T) {
	dir := t.TempDir()
	agents := filepath.Join(dir, "agents")
	os.MkdirAll(agents, 0755)
	for _, name := range []string{"ulk-a.md", "ulk-b.md", "other.md"} {
		os.WriteFile(filepath.Join(agents, name), []byte("x"), 0644)
	}

	n := countGlob(agents, "ulk-*.md")
	if n != 2 {
		t.Errorf("want 2 ulk-* agents, got %d", n)
	}
}

func TestCountSkills(t *testing.T) {
	claudeDir := buildFakeClaudeForStatus(t)
	n := countSkills(claudeDir)
	// figma-use + swift-swiftui = 2 ulk-managed skills; ulk-my counted by ulk prefix
	if n == 0 {
		t.Error("expected at least some skills to be counted")
	}
}

func TestCmdOutput(t *testing.T) {
	out := cmdOutput("echo", "hello")
	if out != "hello" {
		t.Errorf("want 'hello', got %q", out)
	}
}

func TestCmdOutputMissingBinary(t *testing.T) {
	out := cmdOutput("this-binary-does-not-exist-ulk-test")
	if out != "" {
		t.Errorf("want empty string for missing binary, got %q", out)
	}
}

func TestCmdOK(t *testing.T) {
	if !cmdOK("true") {
		t.Error("'true' should succeed")
	}
	if cmdOK("false") {
		t.Error("'false' should fail")
	}
}
