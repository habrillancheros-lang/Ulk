package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ── InjectStatusLine ────────────────────────────────────────────────────────

func TestInjectStatusLineCreatesNew(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	script := "/path/to/statusline.sh"

	if err := InjectStatusLine(settings, script); err != nil {
		t.Fatalf("inject: %v", err)
	}

	raw, err := os.ReadFile(settings)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var got map[string]any
	_ = json.Unmarshal(raw, &got)

	sl, ok := got["statusLine"].(map[string]any)
	if !ok {
		t.Fatalf("expected statusLine object, got: %v", got)
	}
	// Implementation prefixes with "bash " — assert containment, not equality.
	cmd, _ := sl["command"].(string)
	if !strings.Contains(cmd, script) {
		t.Errorf("command must contain script path, got %q", cmd)
	}
}

func TestInjectStatusLineUpdatesExisting(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	_ = os.WriteFile(settings, []byte(`{"theme":"dark","statusLine":{"command":"/old/path","type":"command"}}`), 0644)

	if err := InjectStatusLine(settings, "/new/path"); err != nil {
		t.Fatalf("inject: %v", err)
	}

	raw, _ := os.ReadFile(settings)
	if !strings.Contains(string(raw), "/new/path") {
		t.Errorf("new path not written, got: %s", raw)
	}
	if !strings.Contains(string(raw), `"theme"`) {
		t.Errorf("existing keys lost, got: %s", raw)
	}
}

// ── SetEnvVar ───────────────────────────────────────────────────────────────

func TestSetEnvVarCreatesNew(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.local.json")
	if err := SetEnvVar(settings, "FOO", "bar"); err != nil {
		t.Fatalf("set: %v", err)
	}
	raw, _ := os.ReadFile(settings)
	var got map[string]any
	_ = json.Unmarshal(raw, &got)
	envBlock, _ := got["env"].(map[string]any)
	if envBlock["FOO"] != "bar" {
		t.Errorf("FOO not set, got: %v", got)
	}
}

func TestSetEnvVarMergesIntoExisting(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.local.json")
	_ = os.WriteFile(settings, []byte(`{"env":{"OLD":"keep"}}`), 0644)
	if err := SetEnvVar(settings, "NEW", "hello"); err != nil {
		t.Fatalf("set: %v", err)
	}
	raw, _ := os.ReadFile(settings)
	if !strings.Contains(string(raw), `"OLD"`) {
		t.Errorf("OLD env var lost, got: %s", raw)
	}
	if !strings.Contains(string(raw), `"NEW"`) {
		t.Errorf("NEW env var missing, got: %s", raw)
	}
}

func TestSetEnvVarOverwrites(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.local.json")
	_ = os.WriteFile(settings, []byte(`{"env":{"K":"v1"}}`), 0644)
	if err := SetEnvVar(settings, "K", "v2"); err != nil {
		t.Fatalf("set: %v", err)
	}
	raw, _ := os.ReadFile(settings)
	if !strings.Contains(string(raw), `"v2"`) {
		t.Errorf("override failed, got: %s", raw)
	}
	if strings.Contains(string(raw), `"v1"`) {
		t.Errorf("old value not replaced, got: %s", raw)
	}
}
