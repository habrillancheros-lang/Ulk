package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type HookCmd struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	Timeout int    `json:"timeout,omitempty"`
}

type HookEntry struct {
	Matcher string    `json:"matcher"`
	Hooks   []HookCmd `json:"hooks"`
}

// hookSource is the top-level structure of a hooks fixture file.
type hookSource struct {
	Hooks map[string][]HookEntry `json:"hooks"`
}

// MergeHooks merges hooks from srcPath into settingsPath.
// Dedup key: (matcher, command) — never writes the same hook twice.
// All other fields in settings.json are preserved unchanged.
// settingsPath is written atomically via a temp file.
func MergeHooks(srcPath, settingsPath string) error {
	srcData, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	var src hookSource
	if err := json.Unmarshal(srcData, &src); err != nil {
		return err
	}

	settings, err := loadSettings(settingsPath)
	if err != nil {
		return err
	}

	existing := extractHooks(settings)
	mergeInto(existing, src.Hooks)

	hooksJSON, err := json.Marshal(existing)
	if err != nil {
		return err
	}
	settings["hooks"] = json.RawMessage(hooksJSON)

	return saveSettings(settingsPath, settings)
}

func loadSettings(path string) (map[string]json.RawMessage, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return map[string]json.RawMessage{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func extractHooks(settings map[string]json.RawMessage) map[string][]HookEntry {
	raw, ok := settings["hooks"]
	if !ok {
		return map[string][]HookEntry{}
	}
	var hooks map[string][]HookEntry
	if err := json.Unmarshal(raw, &hooks); err != nil {
		return map[string][]HookEntry{}
	}
	return hooks
}

func mergeInto(existing map[string][]HookEntry, incoming map[string][]HookEntry) {
	for event, entries := range incoming {
		for _, entry := range entries {
			mergeEntry(existing, event, entry)
		}
	}
}

func mergeEntry(existing map[string][]HookEntry, event string, src HookEntry) {
	// Build dedup set: (matcher, command) pairs already present for this event
	type key struct{ matcher, command string }
	seen := make(map[key]bool)
	for _, e := range existing[event] {
		for _, h := range e.Hooks {
			seen[key{e.Matcher, h.Command}] = true
		}
	}

	// Collect new hooks not yet present
	var newCmds []HookCmd
	for _, h := range src.Hooks {
		if !seen[key{src.Matcher, h.Command}] {
			newCmds = append(newCmds, h)
		}
	}
	if len(newCmds) == 0 {
		return
	}

	// Append to existing entry with same matcher, or create a new entry
	for i, e := range existing[event] {
		if e.Matcher == src.Matcher {
			existing[event][i].Hooks = append(existing[event][i].Hooks, newCmds...)
			return
		}
	}
	existing[event] = append(existing[event], HookEntry{
		Matcher: src.Matcher,
		Hooks:   newCmds,
	})
}

// InjectStatusLine sets settings["statusLine"] to a Claude Code command object
// pointing to the given script path. Idempotent: overwrites any previous value.
func InjectStatusLine(settingsPath, scriptPath string) error {
	settings, err := loadSettings(settingsPath)
	if err != nil {
		return err
	}
	type statusLineObj struct {
		Type    string `json:"type"`
		Command string `json:"command"`
	}
	data, err := json.Marshal(statusLineObj{Type: "command", Command: "bash " + scriptPath})
	if err != nil {
		return err
	}
	settings["statusLine"] = json.RawMessage(data)
	return saveSettings(settingsPath, settings)
}

// SetEnvVar injects key=value into settings["env"] in the given settings file
// (typically settings.local.json). Creates the file and the "env" key if absent.
func SetEnvVar(settingsPath, key, value string) error {
	settings, err := loadSettings(settingsPath)
	if err != nil {
		return err
	}
	env := make(map[string]string)
	if raw, ok := settings["env"]; ok {
		_ = json.Unmarshal(raw, &env)
	}
	env[key] = value
	data, err := json.Marshal(env)
	if err != nil {
		return err
	}
	settings["env"] = json.RawMessage(data)
	return saveSettings(settingsPath, settings)
}

func saveSettings(path string, settings map[string]json.RawMessage) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
