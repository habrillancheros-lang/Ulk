package installer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// SchemaVersion is the current state.json schema version.
const SchemaVersion = 2

// ModuleState holds the persistent state for a single module (schemaVersion 2+).
type ModuleState struct {
	Enabled bool   `json:"enabled"`
	Version string `json:"version,omitempty"`
}

type BackupInfo struct {
	Path      string    `json:"path"`
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
}

// HistoryEntry records a single install/update/uninstall action.
type HistoryEntry struct {
	Action    string    `json:"action"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
	Duration  string    `json:"duration,omitempty"`
}

// State is the persisted state in ~/.ulk/state.json.
// SchemaVersion 2 uses Modules map[string]ModuleState.
// SchemaVersion 1 (legacy) used Modules map[string]bool — migrated via `ulk migrate`.
type State struct {
	SchemaVersion int                    `json:"schemaVersion"`
	Version       string                 `json:"version"`
	Source        string                 `json:"source"`
	InstalledAt   time.Time              `json:"installedAt"`
	UpdatedAt     time.Time              `json:"updatedAt"`
	Modules       map[string]ModuleState `json:"modules"`
	Checksums     map[string]string      `json:"checksums"`
	ClaudeDir     string                 `json:"claudeDir"`
	BinaryHash    string                 `json:"binaryHash,omitempty"`
	History       []HistoryEntry         `json:"history,omitempty"`
	Backup        *BackupInfo            `json:"backup,omitempty"`
}

// EnabledMap returns a key→bool map for runtime checks and backward compat.
func (s *State) EnabledMap() map[string]bool {
	m := make(map[string]bool, len(s.Modules))
	for k, v := range s.Modules {
		m[k] = v.Enabled
	}
	return m
}

// IsEnabled reports whether the named module is enabled.
func (s *State) IsEnabled(key string) bool {
	return s.Modules[key].Enabled
}

// SetEnabled enables or disables a module, preserving its Version.
func (s *State) SetEnabled(key string, enabled bool) {
	ms := s.Modules[key]
	ms.Enabled = enabled
	s.Modules[key] = ms
}

func statePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ulk", "state.json"), nil
}

// stateV1 is used only during migration to unmarshal legacy schemaVersion 1 files.
type stateV1 struct {
	Version     string            `json:"version"`
	Source      string            `json:"source"`
	InstalledAt time.Time         `json:"installedAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
	Modules     map[string]bool   `json:"modules"`
	Checksums   map[string]string `json:"checksums"`
	ClaudeDir   string            `json:"claudeDir"`
	Backup      *BackupInfo       `json:"backup,omitempty"`
}

// Load reads state.json. If SchemaVersion is 0/1 (legacy), it auto-converts
// the Modules field to ModuleState. For a permanent migration, run `ulk migrate`.
func Load() (*State, error) {
	path, err := statePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var probe struct {
		SchemaVersion int `json:"schemaVersion"`
	}
	_ = json.Unmarshal(data, &probe)

	if probe.SchemaVersion < 2 {
		var v1 stateV1
		if err := json.Unmarshal(data, &v1); err != nil {
			return nil, err
		}
		s := &State{
			SchemaVersion: 1,
			Version:       v1.Version,
			Source:        v1.Source,
			InstalledAt:   v1.InstalledAt,
			UpdatedAt:     v1.UpdatedAt,
			Checksums:     v1.Checksums,
			ClaudeDir:     v1.ClaudeDir,
			Backup:        v1.Backup,
			Modules:       make(map[string]ModuleState, len(v1.Modules)),
		}
		for k, enabled := range v1.Modules {
			s.Modules[k] = ModuleState{Enabled: enabled}
		}
		return s, nil
	}

	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Save writes state.json atomically via a temp file.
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

// NewState creates a fresh State with all defaults set.
func NewState(version, claudeDir string) *State {
	now := time.Now().UTC()
	return &State{
		SchemaVersion: SchemaVersion,
		Version:       version,
		Source:        "github.com/izo/ulk",
		InstalledAt:   now,
		UpdatedAt:     now,
		Modules:       DefaultModuleStates(),
		Checksums:     make(map[string]string),
		ClaudeDir:     claudeDir,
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
