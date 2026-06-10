package installer

// run.go — install-run orchestration helpers shared by cmd/install.go and the
// other cobra commands: source/claude dir resolution and persistence. Moved
// out of cmd/ so the cobra layer keeps only flag wiring.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResolveClaudeDir returns the Claude config dir (CLAUDE_DIR or ~/.claude).
func ResolveClaudeDir() (string, error) {
	if v := os.Getenv("CLAUDE_DIR"); v != "" {
		return v, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude"), nil
}

// ResolveSourceDir finds the ulk repo root containing framework/.
// Priority: explicit flag > ULK_SOURCE env > binary-adjacent > persisted (~/.ulk/source-path) > cwd.
func ResolveSourceDir(explicit string) (string, error) {
	if explicit != "" {
		return ValidateSourceDir(explicit)
	}
	if v := os.Getenv("ULK_SOURCE"); v != "" {
		return ValidateSourceDir(v)
	}
	// Walk up from executable location
	if exe, err := os.Executable(); err == nil {
		for dir := filepath.Dir(exe); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
			if IsSourceDir(dir) {
				return dir, nil
			}
		}
	}
	// Persisted path from previous install
	if dir := loadPersistedSourceDir(); dir != "" && IsSourceDir(dir) {
		return dir, nil
	}
	// Fallback: cwd (dev usage)
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return ValidateSourceDir(cwd)
}

func sourcePathFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".ulk", "source-path")
}

func loadPersistedSourceDir() string {
	p := sourcePathFile()
	if p == "" {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// PersistSourceDir records the repo path so future invocations from any cwd
// can find it (~/.ulk/source-path).
func PersistSourceDir(dir string) error {
	p := sourcePathFile()
	if p == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(dir+"\n"), 0644)
}

// ValidateSourceDir checks dir looks like an ulk repo root.
func ValidateSourceDir(dir string) (string, error) {
	if !IsSourceDir(dir) {
		return "", fmt.Errorf("%q does not contain framework/commands", dir)
	}
	return dir, nil
}

// IsSourceDir reports whether dir contains framework/commands.
func IsSourceDir(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "framework", "commands"))
	return err == nil
}
