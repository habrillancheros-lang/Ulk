package installer

import "testing"

func TestAllModulesWellFormed(t *testing.T) {
	if len(All) == 0 {
		t.Fatal("catalog must not be empty")
	}
	for _, m := range All {
		if m.Key() == "" {
			t.Errorf("module at index has empty key")
		}
		if m.Flag() == "" {
			t.Errorf("module %q has empty flag", m.Key())
		}
	}
}

func TestByKey(t *testing.T) {
	m, ok := ByKey("figma-skills")
	if !ok {
		t.Fatal("figma-skills not found")
	}
	if m.EnabledByDefault() {
		t.Error("figma-skills should not be enabled by default")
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
	if m.Key() != "vps" {
		t.Errorf("expected key vps, got %q", m.Key())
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
	// modules enabled by default (faru added 2026-05-18 — default doc mode; figma moved to opt-in 2026-05-28)
	for _, key := range []string{"swift-skills", "flutter-skills", "context-audit", "obsidian-skills", "symbols", "architecture-diagram", "rtk-hook", "curl-md", "shot-scraper", "faru", "update-check"} {
		if !defaults[key] {
			t.Errorf("%s should be enabled by default", key)
		}
	}
	// modules disabled by default
	for _, key := range []string{"figma-skills", "vps", "agent-teams", "memory-loop", "xavier-hook", "handoff-hook", "auto-skill-review", "hue", "caveman", "caveman-output", "caveman-shrink", "tech-debt-audit", "ai-adoption", "logo-generator", "web-design-guidelines", "ehmo-web-platform", "visual-explainer", "accountability", "context-mode", "refusal-scope", "sentinel", "review-gate", "statusline", "figma-mcp", "kami", "code-graph", "session-defaults", "cloud-clis", "database-clis", "security-clis", "notif-clis", "container-clis", "monitoring-clis", "ai-clis", "doc-clis", "data-clis", "design-clis", "devops-clis", "mobile-clis", "token-efficient", "best-practice", "claude-seo", "claude-health", "understand-anything", "jeffallan-skills", "claude-hud", "claude-subconscious", "codeburn", "claudoscope", "claude-replay"} {
		if defaults[key] {
			t.Errorf("%s should be disabled by default", key)
		}
	}
}

func TestAllKeysUnique(t *testing.T) {
	seen := make(map[string]bool, len(All))
	for _, m := range All {
		if seen[m.Key()] {
			t.Errorf("duplicate key: %q", m.Key())
		}
		seen[m.Key()] = true
	}
}

func TestAllFlagsUnique(t *testing.T) {
	seen := make(map[string]bool, len(All))
	for _, m := range All {
		if seen[m.Flag()] {
			t.Errorf("duplicate flag: %q", m.Flag())
		}
		seen[m.Flag()] = true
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
