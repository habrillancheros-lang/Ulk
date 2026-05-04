package installer

// All is the ordered list of installable modules.
// Order is preserved for TUI display (ulk status, wizard).
var All = []Installable{
	// --- Skills (enabled by default) ---
	&SkillModule{
		base:            base{key: "figma-skills", flag: "--with-figma-skills", label: "Figma skills (7)", description: "figma-use · implement-design · code-connect · generate-library…", enabledByDefault: true, removeGlobs: []string{"skills/figma-*"}},
		communitySubdir: "figma",
		skillPrefix:     "figma-",
	},
	&SkillModule{
		base:            base{key: "swift-skills", flag: "--with-swift-skills", label: "Swift skills (7)", description: "SwiftUI Pro · SwiftData · Concurrency · Testing · iOS A11y…", enabledByDefault: true, removeGlobs: []string{"skills/swift-*"}},
		communitySubdir: "swift",
		skillPrefix:     "swift-",
	},
	&SkillModule{
		base:            base{key: "flutter-skills", flag: "--with-flutter-skills", label: "Flutter skills (2)", description: "Flutter Tester · OWASP Mobile Security", enabledByDefault: true, removeGlobs: []string{"skills/flutter-*"}},
		communitySubdir: "flutter",
		skillPrefix:     "flutter-",
	},
	&SkillModule{
		base:            base{key: "context-audit", flag: "--with-context-audit", label: "context-audit", description: "/context-audit — health score 0-100, détecte token waste", enabledByDefault: true, removeGlobs: []string{"skills/context-audit"}},
		communitySubdir: "context-audit",
		skillPrefix:     "context-audit",
	},
	&SkillModule{
		base:            base{key: "symbols", flag: "--with-symbols", label: "symbols", description: "/symbols list|view|refs — navigation LSP TypeScript/JavaScript, économie -40 à -74%", enabledByDefault: true, removeGlobs: []string{"skills/symbols"}},
		communitySubdir: "symbols",
		skillPrefix:     "symbols",
	},
	&SkillModule{
		base:            base{key: "architecture-diagram", flag: "--with-architecture-diagram", label: "architecture-diagram", description: "/architecture-diagram — diagrammes HTML+SVG self-contained, $0, 100% local", enabledByDefault: true, removeGlobs: []string{"skills/architecture-diagram"}},
		communitySubdir: "architecture-diagram",
		skillPrefix:     "architecture-diagram",
	},

	// --- Infrastructure modules ---
	&NoopModule{
		base: base{key: "vps", flag: "--with-vps", label: "VPS agents", description: "agents serveur : audit, sécurité, déploiement, monitoring", removeGlobs: []string{"commands/ulk/vps"}},
	},
	&ConfigModule{
		base:   base{key: "agent-teams", flag: "--with-teams", label: "Agent Teams", description: "travail parallèle coordonné — injecte CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1", experimental: true},
		envKey: "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS",
		envVal: "1",
	},
	&ConfigModule{
		base:             base{key: "statusline", flag: "--with-statusline", label: "Statusline", description: "ulk statusline (cwd · modèle · ctx% · P0 Kanban · git hash)"},
		scriptSrc:        "statusline.sh",
		scriptDst:        "statusline-command.sh",
		injectStatusLine: true,
	},
	&MCPModule{
		base:      base{key: "figma-mcp", flag: "--with-figma-mcp", label: "Figma MCP", description: "serveur MCP officiel Figma (transport HTTP)"},
		mcpName:   "figma",
		transport: "http",
		mcpURL:    "https://mcp.figma.com/mcp",
	},

	// --- Optional skills ---
	&SkillModule{
		base:            base{key: "addy-skills", flag: "--with-addy-skills", label: "Addy Osmani skills", description: "skills communautaires addyosmani", removeGlobs: []string{"skills/addy-*"}},
		communitySubdir: "addy",
		skillPrefix:     "addy-",
	},
	&SkillModule{
		base:            base{key: "a11y-skills", flag: "--with-a11y-skills", label: "A11y skills", description: "accessibilité Luxembourg RAWeb/RAAM", removeGlobs: []string{"skills/a11y-*", "skills/references", "skills/scripts"}},
		communitySubdir: "a11y",
		skillPrefix:     "a11y-",
		extras:          []string{"references", "scripts"},
	},
	&SkillModule{
		base:            base{key: "obsidian-skills", flag: "--with-obsidian-skills", label: "Obsidian skills", description: "skills Obsidian (kepano)", enabledByDefault: true, removeGlobs: []string{"skills/kepano-*"}},
		communitySubdir: "kepano",
		skillPrefix:     "kepano-",
	},
	&SkillModule{
		base:            base{key: "nothing-design", flag: "--with-nothing-design", label: "Nothing design system", description: "skill Nothing design system (dominikmartn, MIT)", removeGlobs: []string{"skills/nothing-*"}},
		communitySubdir: "nothing",
		skillPrefix:     "nothing-",
	},

	// --- Hook modules ---
	&HookModule{
		base:      base{key: "rtk-hook", flag: "--with-rtk-hook", label: "RTK hook", description: "compression outputs verbose via rtk-compress.sh (base install)", enabledByDefault: true},
		scriptSrc: "rtk-compress.sh",
		configSrc: "rtk.json",
	},
	&HookModule{
		base:      base{key: "memory-loop", flag: "--with-memory-loop", label: "Memory loop", description: "hooks mémoire inter-sessions (godspeed · 2b3 · lovecraft)"},
		configSrc: "memory-loop.json",
	},
	&HookModule{
		base:      base{key: "xavier-hook", flag: "--with-xavier-hook", label: "Xavier hook", description: "vérification contexte SessionStart, 0 tokens Claude"},
		configSrc: "xavier-session-check.json",
	},
	&HookModule{
		base:      base{key: "cli-telemetry", flag: "--with-cli-telemetry", label: "CLI telemetry", description: "hook analytics usage CLI → ./tools/cli-report.sh"},
		scriptSrc: "log-cli-usage.sh",
		configSrc: "cli-telemetry.json",
	},
	&HookModule{
		base:      base{key: "accountability", flag: "--with-accountability", label: "Accountability", description: "audit trail mutations agents (Edit/Write/Bash) → .ulk-reports/accountability.jsonl"},
		scriptSrc: "log-accountability.sh",
		configSrc: "accountability.json",
	},
	&HookModule{
		base:      base{key: "context-mode", flag: "--with-context-mode", label: "Context Mode", description: "stocke outputs >2000 tokens dans SQLite, retourne un pointeur compact (économie -$8 à -$24/mois)"},
		scriptSrc: "context-mode.sh",
		configSrc: "context-mode.json",
	},
	&HookModule{
		base:      base{key: "refusal-scope", flag: "--with-refusal-scope", label: "Refusal scope", description: "hook PreToolUse : refuses: + permissions: frontmatter enforcer"},
		scriptSrc: "refusal-scope.sh",
		configSrc: "refusal-scope.json",
	},
	&HookModule{
		base:      base{key: "sentinel", flag: "--with-sentinel", label: "Sentinel", description: "cascade xavier+ed209 pre-push, killbill+ed209 pre-deploy"},
		scriptSrc: "sentinel.sh",
		configSrc: "sentinel.json",
	},

	// --- Optional skills (continued) ---
	&SkillModule{
		base:            base{key: "cwb-app-icon", flag: "--with-cwb-app-icon", label: "cwb-app-icon", description: "AppIcon natif iOS/macOS via SnapAI (~$0.04, requiert clé OpenAI)", removeGlobs: []string{"skills/cwb-app-icon"}},
		communitySubdir: "cwb-app-icon",
		skillPrefix:     "cwb-app-icon",
	},
	&SkillModule{
		base:            base{key: "hue", flag: "--with-hue-skill", label: "Hue design language", description: "génère un design system complet à partir d'une marque, URL ou codebase", removeGlobs: []string{"skills/hue"}},
		communitySubdir: "hue",
		skillPrefix:     "hue",
	},
	&SkillModule{
		base:            base{key: "caveman", flag: "--with-caveman-skill", label: "caveman-compress", description: "compression CLAUDE.md -46% tokens (MIT)", removeGlobs: []string{"skills/caveman-compress"}},
		communitySubdir: "caveman/caveman-compress",
		skillPrefix:     "caveman-compress",
	},
	&SkillModule{
		base:            base{key: "caveman-output", flag: "--with-caveman-output-skill", label: "caveman output", description: "/caveman mode output télégraphique, -79% tokens rapports agents", removeGlobs: []string{"skills/caveman-output"}},
		communitySubdir: "caveman/caveman-output",
		skillPrefix:     "caveman-output",
	},
	&SkillModule{
		base:            base{key: "logo-generator", flag: "--with-logo-generator-skill", label: "logo-generator", description: "génère logos SVG+PNG via Gemini API (~$0.01-0.05, requiert GEMINI_API_KEY)", removeGlobs: []string{"skills/logo-generator"}},
		communitySubdir: "logo-generator",
		skillPrefix:     "logo-generator",
	},

	// --- External tools ---
	&ExternalModule{
		base:    base{key: "faru", flag: "--with-faru", label: "faru", description: "kanban git-natif agent-first pour specs et kata (npm install -g faru)"},
		dep:     "npm",
		runCmd:  []string{"npm", "install", "-g", "faru"},
		message: "npm requis : brew install node",
	},
	&ExternalModule{
		base:    base{key: "kami", flag: "--with-kami-skill", label: "kami", description: "documents pro (One-Pager, Long Doc, Slides…) via npx skills"},
		dep:     "npx",
		runCmd:  []string{"npx", "skills", "add", "tw96/kami", "-a", "claude-code", "-g", "-y"},
		message: "npx requis : brew install node",
	},
	&ExternalModule{
		base:    base{key: "code-graph", flag: "--with-code-graph", label: "Code Review Graph", description: "MCP code review graph (Python 3.10+, Tree-sitter, SQLite)", experimental: true},
		msgOnly: true,
		message: "pip install code-review-graph && code-review-graph index .",
	},

	// --- CLI bundles (install from cli-registry.json) ---
	&BundleModule{
		base:       base{key: "cloud-clis", flag: "--with-cloud-clis", label: "Cloud CLIs", description: "aws · gcloud · doctl · railway · fly…"},
		categories: []string{"cloud"},
	},
	&BundleModule{
		base:       base{key: "database-clis", flag: "--with-database-clis", label: "Database CLIs", description: "neonctl · supabase · planetscale · redis-cli · psql…"},
		categories: []string{"database"},
	},
	&BundleModule{
		base:       base{key: "security-clis", flag: "--with-security-clis", label: "Security CLIs", description: "trivy · snyk · semgrep · gitleaks · trufflehog…"},
		categories: []string{"security"},
	},
	&BundleModule{
		base:       base{key: "notif-clis", flag: "--with-notif-clis", label: "Notification CLIs", description: "resend · twilio · ntfy · slack-cli…"},
		categories: []string{"notifications"},
	},
	&BundleModule{
		base:       base{key: "container-clis", flag: "--with-container-clis", label: "Container CLIs", description: "docker · kubectl · helm · k9s · lazydocker"},
		categories: []string{"container"},
	},
	&BundleModule{
		base:       base{key: "monitoring-clis", flag: "--with-monitoring-clis", label: "Monitoring CLIs", description: "vegeta · hyperfine · gping · mtr · sentry-cli"},
		categories: []string{"monitoring"},
	},
	&BundleModule{
		base:       base{key: "ai-clis", flag: "--with-ai-clis", label: "AI CLIs", description: "ollama · apfel · aider · llm · claude-code"},
		categories: []string{"ai", "ai-agent", "llm-local"},
	},
	&BundleModule{
		base:       base{key: "doc-clis", flag: "--with-doc-clis", label: "Doc CLIs", description: "mdbook · vale · markdownlint-cli2 · pandoc"},
		categories: []string{"doc", "docs"},
	},
	&BundleModule{
		base:       base{key: "data-clis", flag: "--with-data-clis", label: "Data CLIs", description: "jq · yq · csvkit · duckdb · visidata"},
		categories: []string{"data"},
	},
	&BundleModule{
		base:       base{key: "design-clis", flag: "--with-design-clis", label: "Design CLIs", description: "imagemagick · ffmpeg · svgo · sharp-cli"},
		categories: []string{"design", "media"},
	},
	&BundleModule{
		base:       base{key: "devops-clis", flag: "--with-devops-clis", label: "DevOps CLIs", description: "terraform · ansible · pulumi · act · vercel · fly"},
		categories: []string{"devops", "infra", "deploy"},
	},
	&BundleModule{
		base:       base{key: "mobile-clis", flag: "--with-mobile-clis", label: "Mobile CLIs", description: "xcrun · bundler · fastlane · expo · eas-cli"},
		categories: []string{"mobile"},
	},

	// --- Managed agents (install logic in cmd/install.go) ---
	&NoopModule{
		base: base{key: "managed-agents", flag: "--with-managed-agents", label: "Managed Agents", description: "ant CLI + YAML generator + env templates (Anthropic beta)", experimental: true, removeGlobs: []string{"managed-agents"}},
	},
}

// ByKey returns the module with the given key, or (nil, false) if not found.
func ByKey(key string) (Installable, bool) {
	for _, m := range All {
		if m.Key() == key {
			return m, true
		}
	}
	return nil, false
}

// ByFlag returns the module matching the CLI flag, or (nil, false) if not found.
func ByFlag(flag string) (Installable, bool) {
	for _, m := range All {
		if m.Flag() == flag {
			return m, true
		}
	}
	return nil, false
}

// DefaultModules returns a map of key→enabled initialised to per-module defaults.
func DefaultModules() map[string]bool {
	m := make(map[string]bool, len(All))
	for _, mod := range All {
		m[mod.Key()] = mod.EnabledByDefault()
	}
	return m
}

// UlkSkillPrefixes returns the directory prefixes under ~/.claude/skills/
// that are managed by ulk (used by `ulk check` to list installed skills).
func UlkSkillPrefixes() []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range All {
		for _, g := range m.RemoveGlobs() {
			if len(g) < 7 || g[:7] != "skills/" {
				continue
			}
			prefix := g[7:]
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
