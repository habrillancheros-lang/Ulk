package installer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ulkSkillPrefixes lists the skill prefixes owned by ulk.
// Used to determine which skills/ entries to include in a backup.
var ulkSkillPrefixes = []string{
	"ulk-", "figma-", "swift-", "flutter-",
	"addy-", "a11y-", "kepano-", "nothing-",
	"context-audit", "cwb-app-icon",
}

// Rollback manages pre-install snapshots and restoration.
type Rollback struct {
	BackupRoot string // e.g. ~/.ulk/backups
}

// NewRollback creates a Rollback pointing to the standard backup root.
func NewRollback() (*Rollback, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return &Rollback{BackupRoot: filepath.Join(home, ".ulk", "backups")}, nil
}

// Backup snapshots ulk-managed paths from claudeDir into BackupRoot/<version>/.
// Returns a BackupInfo suitable for embedding in state.json.
// If nothing is installed yet, backup is a no-op (returns info with empty path).
func (r *Rollback) Backup(claudeDir, version string) (*BackupInfo, error) {
	dest := filepath.Join(r.BackupRoot, version)
	if err := os.MkdirAll(dest, 0755); err != nil {
		return nil, fmt.Errorf("create backup dir: %w", err)
	}

	copied := 0

	// commands/ulk/
	cmdSrc := filepath.Join(claudeDir, "commands", "ulk")
	if _, err := os.Stat(cmdSrc); err == nil {
		if err := fsCopyDir(cmdSrc, filepath.Join(dest, "commands", "ulk"), false); err != nil {
			return nil, fmt.Errorf("backup commands: %w", err)
		}
		copied++
	}

	// agents/ulk-*.md — best-effort, skip unreadable files (broken symlinks, iCloud placeholders)
	agentsDir := filepath.Join(claudeDir, "agents")
	if entries, err := os.ReadDir(agentsDir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasPrefix(e.Name(), "ulk-") {
				continue
			}
			src := filepath.Join(agentsDir, e.Name())
			if _, err := os.Stat(src); err != nil {
				fmt.Fprintf(os.Stderr, "⚠ skip backup agent %s (%v)\n", e.Name(), err)
				continue
			}
			dst := filepath.Join(dest, "agents", e.Name())
			if err := fsCopyFile(src, dst); err != nil {
				fmt.Fprintf(os.Stderr, "⚠ skip backup agent %s (%v)\n", e.Name(), err)
				continue
			}
			copied++
		}
	}

	// skills/ — ulk-managed prefixes only, best-effort
	skillsDir := filepath.Join(claudeDir, "skills")
	if entries, err := os.ReadDir(skillsDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() || !isUlkSkill(e.Name()) {
				continue
			}
			src := filepath.Join(skillsDir, e.Name())
			dst := filepath.Join(dest, "skills", e.Name())
			if err := fsCopyDir(src, dst, false); err != nil {
				fmt.Fprintf(os.Stderr, "⚠ skip backup skill %s (%v)\n", e.Name(), err)
				continue
			}
			copied++
		}
	}

	if copied == 0 {
		// Nothing installed yet — clean up empty backup dir
		os.Remove(dest)
		return &BackupInfo{}, nil
	}

	info := &BackupInfo{
		Path:      dest,
		Version:   version,
		CreatedAt: time.Now().UTC(),
	}
	return info, nil
}

// Restore copies a backup back to claudeDir, overwriting current state.
// Call this when an installation fails mid-way.
func (r *Rollback) Restore(info *BackupInfo, claudeDir string) error {
	if info == nil || info.Path == "" {
		return nil // nothing to restore
	}
	if _, err := os.Stat(info.Path); os.IsNotExist(err) {
		return fmt.Errorf("backup not found: %s", info.Path)
	}

	// Restore commands/ulk/
	cmdBackup := filepath.Join(info.Path, "commands", "ulk")
	if _, err := os.Stat(cmdBackup); err == nil {
		dst := filepath.Join(claudeDir, "commands", "ulk")
		os.RemoveAll(dst)
		if err := fsCopyDir(cmdBackup, dst, false); err != nil {
			return fmt.Errorf("restore commands: %w", err)
		}
	}

	// Restore agents/ulk-*.md — best-effort
	agentsBackup := filepath.Join(info.Path, "agents")
	if entries, err := os.ReadDir(agentsBackup); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			src := filepath.Join(agentsBackup, e.Name())
			dst := filepath.Join(claudeDir, "agents", e.Name())
			if err := fsCopyFile(src, dst); err != nil {
				fmt.Fprintf(os.Stderr, "⚠ skip restore agent %s (%v)\n", e.Name(), err)
				continue
			}
		}
	}

	// Restore skills/ — best-effort
	skillsBackup := filepath.Join(info.Path, "skills")
	if entries, err := os.ReadDir(skillsBackup); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			src := filepath.Join(skillsBackup, e.Name())
			dst := filepath.Join(claudeDir, "skills", e.Name())
			os.RemoveAll(dst)
			if err := fsCopyDir(src, dst, false); err != nil {
				fmt.Fprintf(os.Stderr, "⚠ skip restore skill %s (%v)\n", e.Name(), err)
				continue
			}
		}
	}

	return nil
}

// Cleanup removes a backup directory after a successful installation.
func (r *Rollback) Cleanup(info *BackupInfo) error {
	if info == nil || info.Path == "" {
		return nil
	}
	return os.RemoveAll(info.Path)
}

func isUlkSkill(name string) bool {
	for _, prefix := range ulkSkillPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}
