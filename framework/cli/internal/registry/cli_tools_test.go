package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func writeRegistry(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "cli-registry.json")
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadCLIRegistryParsesValidFile(t *testing.T) {
	path := writeRegistry(t, `{
  "version": "1.0",
  "tools": [
    {"id": "rtk", "name": "RTK", "command": "rtk", "priority": "required",
     "category": "core",
     "install": {"macos": "brew install rtk", "linux": "curl ... | sh"}}
  ]
}`)
	r, err := LoadCLIRegistry(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Version != "1.0" {
		t.Errorf("version: got %q", r.Version)
	}
	if len(r.Tools) != 1 || r.Tools[0].Name != "RTK" {
		t.Fatalf("tools not parsed: %+v", r.Tools)
	}
	if r.Tools[0].Install.MacOS != "brew install rtk" {
		t.Errorf("install.macos lost: %q", r.Tools[0].Install.MacOS)
	}
}

func TestLoadCLIRegistryMissingFile(t *testing.T) {
	_, err := LoadCLIRegistry("/nonexistent/cli-registry.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadCLIRegistryMalformedJSON(t *testing.T) {
	path := writeRegistry(t, `{not valid json`)
	_, err := LoadCLIRegistry(path)
	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}
}

func TestByCategoriesFiltersAndDedups(t *testing.T) {
	r := &CLIRegistry{Tools: []CLITool{
		{Command: "docker", Category: "container"},
		{Command: "kubectl", Category: "container"},
		{Command: "node", Category: "runtime"},
		{Command: "docker", Category: "devops"},   // duplicate command
	}}

	got := r.ByCategories("container")
	if len(got) != 2 {
		t.Fatalf("expected 2 container tools, got %d", len(got))
	}

	got = r.ByCategories("container", "devops")
	if len(got) != 2 {
		t.Errorf("dedup by command failed (expected 2 unique), got %d (%v)", len(got), got)
	}

	got = r.ByCategories("nonexistent")
	if len(got) != 0 {
		t.Errorf("unknown category must return empty, got %v", got)
	}
}
