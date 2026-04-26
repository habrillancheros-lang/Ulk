package installer

import "testing"

func TestAllHas14Modules(t *testing.T) {
	if len(All) != 14 {
		t.Errorf("expected 14 modules, got %d", len(All))
	}
}

func TestByKey(t *testing.T) {
	m, ok := ByKey("figma-skills")
	if !ok {
		t.Fatal("figma-skills not found")
	}
	if !m.EnabledByDefault {
		t.Error("figma-skills should be enabled by default")
	}
	if _, ok := ByKey("nonexistent"); ok {
		t.Error("nonexistent key should return false")
	}
}

func TestByFlag(t *testing.T) {
	m, ok := ByFlag("--with-vps")
	if !ok {
		t.Fatal("--with-vps not found")
	}
	if m.Key != "vps" {
		t.Errorf("expected key vps, got %q", m.Key)
	}
	if _, ok := ByFlag("--unknown"); ok {
		t.Error("unknown flag should return false")
	}
}

func TestDefaultModules(t *testing.T) {
	defaults := DefaultModules()
	if len(defaults) != len(All) {
		t.Errorf("DefaultModules len: got %d, want %d", len(defaults), len(All))
	}
	// modules enabled by default
	for _, key := range []string{"figma-skills", "swift-skills", "flutter-skills", "context-audit"} {
		if !defaults[key] {
			t.Errorf("%s should be enabled by default", key)
		}
	}
	// modules disabled by default
	for _, key := range []string{"vps", "agent-teams", "memory-loop", "xavier-hook"} {
		if defaults[key] {
			t.Errorf("%s should be disabled by default", key)
		}
	}
}

func TestAllKeysUnique(t *testing.T) {
	seen := make(map[string]bool, len(All))
	for _, m := range All {
		if seen[m.Key] {
			t.Errorf("duplicate key: %q", m.Key)
		}
		seen[m.Key] = true
	}
}

func TestAllFlagsUnique(t *testing.T) {
	seen := make(map[string]bool, len(All))
	for _, m := range All {
		if seen[m.Flag] {
			t.Errorf("duplicate flag: %q", m.Flag)
		}
		seen[m.Flag] = true
	}
}
