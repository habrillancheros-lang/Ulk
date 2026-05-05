package installer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type BackupInfo struct {
	Path      string    `json:"path"`
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
}

const SchemaVersion = 1

type State struct {
	Version       string            `json:"version"`
	Source        string            `json:"source"`
	InstalledAt   time.Time         `json:"installedAt"`
	UpdatedAt     time.Time         `json:"updatedAt"`
	Modules       map[string]bool   `json:"modules"`
	Checksums     map[string]string `json:"checksums"`
	ClaudeDir     string            `json:"claudeDir"`
	Backup        *BackupInfo       `json:"backup,omitempty"`
	SchemaVersion int               `json:"schemaVersion"`
}


func statePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ulk", "state.json"), nil
}

func Load() (*State, error) {
	path, err := statePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Save écrit state.json atomiquement via un fichier temporaire.
// Doit être appelé en dernier, après succès complet de l'installation.
func Save(s *State) error {
	path, err := statePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func NewState(version, claudeDir string) *State {
	now := time.Now().UTC()
	return &State{
		Version:       version,
		Source:        "github.com/izo/ulk",
		InstalledAt:   now,
		UpdatedAt:     now,
		Modules:       DefaultModules(),
		Checksums:     make(map[string]string),
		ClaudeDir:     claudeDir,
		SchemaVersion: SchemaVersion,
	}
}

func Exists() bool {
	path, err := statePath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}
