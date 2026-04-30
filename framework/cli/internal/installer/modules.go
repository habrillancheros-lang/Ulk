package installer

// Module describes an installable ulk module.
type Module struct {
	Key              string   // state.json key (e.g. "figma-skills")
	Flag             string   // CLI flag (e.g. "--with-figma-mcp")
	Label            string   // display name
	Description      string   // one-line description shown in TUI
	EnabledByDefault bool
	Experimental     bool
	DependsOn        []string // keys of modules that must be enabled first
	// RemoveGlobs lists paths relative to ~/.claude/ to delete on `uninstall --module`.
	// Supports glob patterns (filepath.Glob).
	RemoveGlobs []string
}

// All returns the ordered list of the 14 modules.
// Order is preserved for TUI display (ulk status, wizard).
var All = []Module{
	{
		Key:              "figma-skills",
		Flag:             "--with-figma-skills",
		Label:            "Figma skills (7)",
		Description:      "figma-use · implement-design · code-connect · generate-library…",
		EnabledByDefault: true,
		RemoveGlobs:      []string{"skills/figma-*"},
	},
	{
		Key:              "swift-skills",
		Flag:             "--with-swift-skills",
		Label:            "Swift skills (7)",
		Description:      "SwiftUI Pro · SwiftData · Concurrency · Testing · iOS A11y…",
		EnabledByDefault: true,
		RemoveGlobs:      []string{"skills/swift-*"},
	},
	{
		Key:              "flutter-skills",
		Flag:             "--with-flutter-skills",
		Label:            "Flutter skills (2)",
		Description:      "Flutter Tester · OWASP Mobile Security",
		EnabledByDefault: true,
		RemoveGlobs:      []string{"skills/flutter-*"},
	},
	{
		Key:              "context-audit",
		Flag:             "--with-context-audit",
		Label:            "context-audit",
		Description:      "/context-audit — health score 0-100, détecte token waste",
		EnabledByDefault: true,
		RemoveGlobs:      []string{"skills/context-audit"},
	},
	{
		Key:         "vps",
		Flag:        "--with-vps",
		Label:       "VPS agents",
		Description: "agents serveur : audit, sécurité, déploiement, monitoring",
		RemoveGlobs: []string{"commands/ulk/vps"},
	},
	{
		Key:          "agent-teams",
		Flag:         "--with-teams",
		Label:        "Agent Teams",
		Description:  "travail parallèle coordonné (expérimental)",
		Experimental: true,
		// Agent teams only modifies settings.json — no file paths to remove
	},
	{
		Key:         "addy-skills",
		Flag:        "--with-addy-skills",
		Label:       "Addy Osmani skills",
		Description: "skills communautaires addyosmani",
		RemoveGlobs: []string{"skills/addy-*"},
	},
	{
		Key:         "a11y-skills",
		Flag:        "--with-a11y-skills",
		Label:       "A11y skills",
		Description: "accessibilité Luxembourg RAWeb/RAAM",
		RemoveGlobs: []string{"skills/a11y-*", "skills/references", "skills/scripts"},
	},
	{
		Key:         "obsidian-skills",
		Flag:        "--with-obsidian-skills",
		Label:       "Obsidian skills",
		Description: "skills Obsidian (kepano)",
		RemoveGlobs: []string{"skills/kepano-*"},
	},
	{
		Key:         "nothing-design",
		Flag:        "--with-nothing-design",
		Label:       "Nothing design system",
		Description: "skill Nothing design system (dominikmartn, MIT)",
		RemoveGlobs: []string{"skills/nothing-*"},
	},
	{
		Key:         "memory-loop",
		Flag:        "--with-memory-loop",
		Label:       "Memory loop",
		Description: "hooks mémoire inter-sessions (godspeed · 2b3 · lovecraft)",
		// Hooks are in settings.json — removal requires JSON editing (not a simple rm)
	},
	{
		Key:         "xavier-hook",
		Flag:        "--with-xavier-hook",
		Label:       "Xavier hook",
		Description: "vérification contexte SessionStart, 0 tokens Claude",
	},
	{
		Key:         "cli-telemetry",
		Flag:        "--with-cli-telemetry",
		Label:       "CLI telemetry",
		Description: "hook analytics usage CLI → ./tools/cli-report.sh",
	},
	{
		Key:         "cwb-app-icon",
		Flag:        "--with-cwb-app-icon",
		Label:       "cwb-app-icon",
		Description: "AppIcon natif iOS/macOS via SnapAI (~$0.04, requiert clé OpenAI)",
		RemoveGlobs: []string{"skills/cwb-app-icon"},
	},
	{
		Key:          "managed-agents",
		Flag:         "--with-managed-agents",
		Label:        "Managed Agents",
		Description:  "ant CLI + YAML generator + env templates (Anthropic beta)",
		Experimental: true,
		RemoveGlobs:  []string{"managed-agents"},
	},
}

// UlkSkillPrefixes returns the directory prefixes under ~/.claude/skills/ that
// are managed by ulk (used by `ulk check` to list installed skills).
func UlkSkillPrefixes() []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range All {
		for _, g := range m.RemoveGlobs {
			// Only grab skills/* globs
			if len(g) < 7 || g[:7] != "skills/" {
				continue
			}
			prefix := g[7:]
			// Strip trailing glob wildcard
			if idx := len(prefix) - 1; idx >= 0 && prefix[idx] == '*' {
				prefix = prefix[:idx]
			}
			if prefix != "" && !seen[prefix] {
				seen[prefix] = true
				out = append(out, prefix)
			}
		}
	}
	return out
}

// ByKey returns the module with the given key, or false if not found.
func ByKey(key string) (Module, bool) {
	for _, m := range All {
		if m.Key == key {
			return m, true
		}
	}
	return Module{}, false
}

// ByFlag returns the module matching the CLI flag, or false if not found.
func ByFlag(flag string) (Module, bool) {
	for _, m := range All {
		if m.Flag == flag {
			return m, true
		}
	}
	return Module{}, false
}

// DefaultModules returns a map of key→enabled initialized to defaults.
func DefaultModules() map[string]bool {
	m := make(map[string]bool, len(All))
	for _, mod := range All {
		m[mod.Key] = mod.EnabledByDefault
	}
	return m
}
