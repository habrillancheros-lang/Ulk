package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// fixturesDir pointe vers les fixtures réelles du projet
var fixturesDir = filepath.Join("..", "..", "..", "..", ".claude", "hooks-examples")

func writeJSON(t *testing.T, dir, name string, v any) string {
	t.Helper()
	data, _ := json.Marshal(v)
	p := filepath.Join(dir, name)
	os.WriteFile(p, data, 0644)
	return p
}

func readHooks(t *testing.T, path string) map[string][]HookEntry {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("readHooks: %v", err)
	}
	var m map[string]json.RawMessage
	json.Unmarshal(data, &m)
	return extractHooks(m)
}

// --- cli-telemetry ---

func TestMergeCliTelemetry(t *testing.T) {
	tmp := t.TempDir()
	settings := filepath.Join(tmp, "settings.json")
	src := filepath.Join(fixturesDir, "cli-telemetry.json")

	if err := MergeHooks(src, settings); err != nil {
		t.Fatalf("first merge: %v", err)
	}
	hooks := readHooks(t, settings)
	entries := hooks["PostToolUse"]
	if len(entries) == 0 {
		t.Fatal("expected PostToolUse entries after merge")
	}
	found := false
	for _, e := range entries {
		for _, h := range e.Hooks {
			if h.Command == "bash ~/.claude/hooks/log-cli-usage.sh" {
				found = true
			}
		}
	}
	if !found {
		t.Error("cli-telemetry command not found after merge")
	}
}

func TestMergeCliTelemetryIdempotent(t *testing.T) {
	tmp := t.TempDir()
	settings := filepath.Join(tmp, "settings.json")
	src := filepath.Join(fixturesDir, "cli-telemetry.json")

	MergeHooks(src, settings)
	MergeHooks(src, settings) // second merge must not duplicate

	hooks := readHooks(t, settings)
	count := 0
	for _, e := range hooks["PostToolUse"] {
		for _, h := range e.Hooks {
			if h.Command == "bash ~/.claude/hooks/log-cli-usage.sh" {
				count++
			}
		}
	}
	if count != 1 {
		t.Errorf("expected 1 cli-telemetry hook, got %d", count)
	}
}

// --- memory-loop ---

func TestMergeMemoryLoop(t *testing.T) {
	tmp := t.TempDir()
	settings := filepath.Join(tmp, "settings.json")
	src := filepath.Join(fixturesDir, "memory-loop.json")

	if err := MergeHooks(src, settings); err != nil {
		t.Fatalf("merge: %v", err)
	}
	hooks := readHooks(t, settings)
	if len(hooks["SessionStart"]) == 0 {
		t.Error("expected SessionStart hooks after memory-loop merge")
	}
	if len(hooks["Stop"]) == 0 {
		t.Error("expected Stop hooks after memory-loop merge")
	}
}

func TestMergeMemoryLoopIdempotent(t *testing.T) {
	tmp := t.TempDir()
	settings := filepath.Join(tmp, "settings.json")
	src := filepath.Join(fixturesDir, "memory-loop.json")

	MergeHooks(src, settings)
	before := readHooks(t, settings)
	MergeHooks(src, settings)
	after := readHooks(t, settings)

	for event := range before {
		if len(after[event]) != len(before[event]) {
			t.Errorf("event %s: entries changed after idempotent merge (%d→%d)",
				event, len(before[event]), len(after[event]))
		}
	}
}

// --- xavier ---

func TestMergeXavier(t *testing.T) {
	tmp := t.TempDir()
	settings := filepath.Join(tmp, "settings.json")
	src := filepath.Join(fixturesDir, "xavier-session-check.json")

	if err := MergeHooks(src, settings); err != nil {
		t.Fatalf("merge: %v", err)
	}
	hooks := readHooks(t, settings)
	if len(hooks["SessionStart"]) == 0 {
		t.Error("expected SessionStart hooks after xavier merge")
	}
}

func TestMergeXavierIdempotent(t *testing.T) {
	tmp := t.TempDir()
	settings := filepath.Join(tmp, "settings.json")
	src := filepath.Join(fixturesDir, "xavier-session-check.json")

	MergeHooks(src, settings)
	MergeHooks(src, settings)

	hooks := readHooks(t, settings)
	count := 0
	for _, e := range hooks["SessionStart"] {
		count += len(e.Hooks)
	}
	if count != 1 {
		t.Errorf("expected 1 SessionStart hook after idempotent xavier merge, got %d", count)
	}
}

// --- coexistence des 3 ---

func TestMergeAllThreePreservesEach(t *testing.T) {
	tmp := t.TempDir()
	settings := filepath.Join(tmp, "settings.json")

	for _, name := range []string{"cli-telemetry.json", "memory-loop.json", "xavier-session-check.json"} {
		if err := MergeHooks(filepath.Join(fixturesDir, name), settings); err != nil {
			t.Fatalf("merge %s: %v", name, err)
		}
	}
	hooks := readHooks(t, settings)
	if len(hooks["PostToolUse"]) == 0 {
		t.Error("PostToolUse missing after all merges")
	}
	if len(hooks["SessionStart"]) == 0 {
		t.Error("SessionStart missing after all merges")
	}
	if len(hooks["Stop"]) == 0 {
		t.Error("Stop missing after all merges")
	}
}

func TestMergePreservesExistingFields(t *testing.T) {
	tmp := t.TempDir()
	settings := filepath.Join(tmp, "settings.json")

	// settings.json pré-existant avec un champ non-hooks
	os.WriteFile(settings, []byte(`{"model":"claude-opus-4-5","theme":"dark"}`), 0644)

	MergeHooks(filepath.Join(fixturesDir, "cli-telemetry.json"), settings)

	data, _ := os.ReadFile(settings)
	var m map[string]json.RawMessage
	json.Unmarshal(data, &m)

	if _, ok := m["model"]; !ok {
		t.Error("model field lost after merge")
	}
	if _, ok := m["theme"]; !ok {
		t.Error("theme field lost after merge")
	}
	if _, ok := m["hooks"]; !ok {
		t.Error("hooks field missing after merge")
	}
}
