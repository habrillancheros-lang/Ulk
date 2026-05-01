package installer

import "testing"

func TestAllHas44Modules(t *testing.T) {
	if len(All) != 44 {
		t.Errorf("expected 44 modules, got %d", len(All))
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

func TestDefaultModuleStates(t *testing.T) {
	states := DefaultModuleStates()
	if len(states) != len(All) {
		t.Errorf("DefaultModuleStates len: got %d, want %d", len(states), len(All))
	}
	// enabled by default
	for _, key := range []string{"figma-skills", "swift-skills", "flutter-skills", "context-audit",
		"obsidian-skills", "symbols", "architecture-diagram"} {
		if !states[key].Enabled {
			t.Errorf("%s should be enabled by default in ModuleState", key)
		}
	}
	// disabled by default
	for _, key := range []string{"vps", "agent-teams", "memory-loop", "accountability", "cloud-clis"} {
		if states[key].Enabled {
			t.Errorf("%s should be disabled by default in ModuleState", key)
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

func TestCLIBundlesHaveEntries(t *testing.T) {
	for _, m := range All {
		if m.IsCLIBundle() && len(m.CLIBundle) == 0 {
			t.Errorf("module %q is a CLI bundle but has no entries", m.Key)
		}
		if !m.IsCLIBundle() && len(m.CLIBundle) > 0 {
			t.Errorf("module %q has CLIBundle entries but IsCLIBundle() returns false", m.Key)
		}
	}
}

func TestUlkSkillPrefixes(t *testing.T) {
	prefixes := UlkSkillPrefixes()
	if len(prefixes) == 0 {
		t.Fatal("expected at least one skill prefix")
	}
	// All prefixes must be non-empty strings ending without a wildcard
	for _, p := range prefixes {
		if p == "" {
			t.Error("empty prefix returned")
		}
		if p[len(p)-1] == '*' {
			t.Errorf("prefix %q should not end with *", p)
		}
	}
	// Known prefixes that must be present
	must := map[string]bool{"figma-": false, "swift-": false, "flutter-": false}
	for _, p := range prefixes {
		if _, ok := must[p]; ok {
			must[p] = true
		}
	}
	for p, found := range must {
		if !found {
			t.Errorf("expected prefix %q in UlkSkillPrefixes", p)
		}
	}
	// No duplicates
	seen := make(map[string]bool, len(prefixes))
	for _, p := range prefixes {
		if seen[p] {
			t.Errorf("duplicate prefix %q", p)
		}
		seen[p] = true
	}
}
