package registry

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleRegistry = `{
  "generated": "2026-06-01",
  "count": 3,
  "agents": [
    {"name": "bruce", "category": "orchestrators", "model": "opus", "phase": "orchestrator"},
    {"name": "godspeed", "category": "session", "model": "haiku", "phase": "review"},
    {"name": "shuri", "category": "docs", "model": "sonnet", "phase": "define"}
  ]
}`

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp: %v", err)
	}
	return p
}

func TestLoadAgentRegistryAndStats(t *testing.T) {
	reg, err := LoadAgentRegistry(writeTemp(t, "registry.json", sampleRegistry))
	if err != nil {
		t.Fatalf("LoadAgentRegistry: %v", err)
	}
	stats := reg.Stats()

	if stats.Total != 3 {
		t.Errorf("Total = %d, want 3", stats.Total)
	}
	if !stats.CountFieldOK {
		t.Errorf("CountFieldOK = false, want true (count field 3 == len 3)")
	}
	for cat, want := range map[string]int{"orchestrators": 1, "session": 1, "docs": 1} {
		if stats.ByCategory[cat] != want {
			t.Errorf("ByCategory[%s] = %d, want %d", cat, stats.ByCategory[cat], want)
		}
	}
	for model, want := range map[string]int{"opus": 1, "haiku": 1, "sonnet": 1} {
		if stats.ByModel[model] != want {
			t.Errorf("ByModel[%s] = %d, want %d", model, stats.ByModel[model], want)
		}
	}
}

func TestStatsCountFieldDrift(t *testing.T) {
	// count field says 99 but there are only 3 agents → drift must be flagged.
	drift := `{"count": 99, "agents": [
		{"name": "a", "category": "x", "model": "opus", "phase": "build"},
		{"name": "b", "category": "x", "model": "opus", "phase": "build"},
		{"name": "c", "category": "x", "model": "opus", "phase": "build"}
	]}`
	reg, err := LoadAgentRegistry(writeTemp(t, "registry.json", drift))
	if err != nil {
		t.Fatalf("LoadAgentRegistry: %v", err)
	}
	stats := reg.Stats()
	if stats.Total != 3 {
		t.Errorf("Total = %d, want 3", stats.Total)
	}
	if stats.CountFieldOK {
		t.Errorf("CountFieldOK = true, want false (count 99 != len 3)")
	}
}

func TestLoadAgentUsageMissingFile(t *testing.T) {
	u, err := LoadAgentUsage(filepath.Join(t.TempDir(), "does-not-exist.jsonl"))
	if err != nil {
		t.Fatalf("LoadAgentUsage on missing file should not error: %v", err)
	}
	if u.Available {
		t.Errorf("Available = true, want false for missing file")
	}
}

func TestLoadAgentUsageAttribution(t *testing.T) {
	journal := `{"tool":"Edit","agent":"task-runner"}
{"tool":"Write","agent":"bruce"}
{"tool":"Edit","agent":"task-runner"}
{"tool":"Bash","agent":"unknown"}
{"tool":"Edit"}

not-json-skip-me
`
	u, err := LoadAgentUsage(writeTemp(t, "accountability.jsonl", journal))
	if err != nil {
		t.Fatalf("LoadAgentUsage: %v", err)
	}
	if !u.Available {
		t.Fatalf("Available = false, want true")
	}
	// 5 valid JSON lines (the blank line and non-JSON line are skipped).
	if u.TotalMutations != 5 {
		t.Errorf("TotalMutations = %d, want 5", u.TotalMutations)
	}
	if u.Attributed != 3 {
		t.Errorf("Attributed = %d, want 3", u.Attributed)
	}
	// "unknown" entry + entry with no agent field both count as unknown.
	if u.Unknown != 2 {
		t.Errorf("Unknown = %d, want 2", u.Unknown)
	}
	if u.ByAgent["task-runner"] != 2 {
		t.Errorf("ByAgent[task-runner] = %d, want 2", u.ByAgent["task-runner"])
	}
	if got := u.AttributionRatio; got < 0.59 || got > 0.61 {
		t.Errorf("AttributionRatio = %.3f, want ~0.60", got)
	}
}
