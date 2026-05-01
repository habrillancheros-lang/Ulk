package installer

// CLIEntry describes a single binary in a CLI bundle module.
type CLIEntry struct {
	Binary      string // e.g. "docker"
	BrewFormula string // e.g. "docker"
	AptPackage  string // e.g. "docker.io"
	Description string
}

// Module describes an installable ulk module.
type Module struct {
	Key              string
	Flag             string
	Label            string
	Description      string
	EnabledByDefault bool
	Experimental     bool
	DependsOn        []string
	RemoveGlobs      []string
	// CLIBundle, when non-nil, marks this module as a CLI bundle:
	// no files are copied; instead the installer reports which CLIs are present.
	CLIBundle []CLIEntry
}

// IsCLIBundle reports whether this module is a CLI bundle (detect+suggest, no file copy).
func (m Module) IsCLIBundle() bool { return len(m.CLIBundle) > 0 }

// All is the ordered list of installable modules (order preserved for TUI display).
var All = []Module{
	// ── Default skills ──────────────────────────────────────────────────────────
	{
		Key: "figma-skills", Flag: "--with-figma-skills",
		Label: "Figma skills (7)", Description: "figma-use · implement-design · code-connect · generate-library…",
		EnabledByDefault: true, RemoveGlobs: []string{"skills/figma-*"},
	},
	{
		Key: "swift-skills", Flag: "--with-swift-skills",
		Label: "Swift skills (7)", Description: "SwiftUI Pro · SwiftData · Concurrency · Testing · iOS A11y…",
		EnabledByDefault: true, RemoveGlobs: []string{"skills/swift-*"},
	},
	{
		Key: "flutter-skills", Flag: "--with-flutter-skills",
		Label: "Flutter skills (2)", Description: "Flutter Tester · OWASP Mobile Security",
		EnabledByDefault: true, RemoveGlobs: []string{"skills/flutter-*"},
	},
	{
		Key: "context-audit", Flag: "--with-context-audit",
		Label: "context-audit", Description: "/context-audit — health score 0-100, détecte token waste",
		EnabledByDefault: true, RemoveGlobs: []string{"skills/context-audit"},
	},
	{
		Key: "obsidian-skills", Flag: "--with-obsidian-skills",
		Label: "Obsidian skills (5)", Description: "markdown · bases · cli · json-canvas · defuddle (kepano, MIT)",
		EnabledByDefault: true, RemoveGlobs: []string{"skills/kepano-*"},
	},
	{
		Key: "symbols", Flag: "--with-symbols",
		Label: "Symbols (LSP)", Description: "/symbols list|view|refs — navigation LSP TS/JS, −40 à −74% tokens",
		EnabledByDefault: true, RemoveGlobs: []string{"skills/symbols"},
	},
	{
		Key: "architecture-diagram", Flag: "--with-architecture-diagram",
		Label: "Architecture diagram", Description: "/architecture-diagram — HTML+SVG self-contained, $0, 100% local",
		EnabledByDefault: true, RemoveGlobs: []string{"skills/architecture-diagram"},
	},
	// ── Default hooks ───────────────────────────────────────────────────────────
	{
		Key: "rtk-hook", Flag: "--with-rtk-hook",
		Label: "RTK hook", Description: "PreToolUse suggère rtk proxy pour commandes verbose (−60 à −90% tokens)",
		EnabledByDefault: true,
	},
	// ── Optional agents ─────────────────────────────────────────────────────────
	{
		Key: "vps", Flag: "--with-vps",
		Label: "VPS agents", Description: "agents serveur : audit, sécurité, déploiement, monitoring",
		RemoveGlobs: []string{"commands/ulk/vps"},
	},
	{
		Key: "agent-teams", Flag: "--with-teams",
		Label: "Agent Teams", Description: "travail parallèle coordonné (expérimental)",
		Experimental: true,
	},
	{
		Key: "managed-agents", Flag: "--with-managed-agents",
		Label: "Managed Agents", Description: "ant CLI + YAML generator + env templates (Anthropic beta)",
		Experimental: true, RemoveGlobs: []string{"managed-agents"},
	},
	// ── Optional skills ─────────────────────────────────────────────────────────
	{
		Key: "addy-skills", Flag: "--with-addy-skills",
		Label: "Addy Osmani skills", Description: "skills communautaires addyosmani",
		RemoveGlobs: []string{"skills/addy-*"},
	},
	{
		Key: "a11y-skills", Flag: "--with-a11y-skills",
		Label: "A11y skills", Description: "accessibilité Luxembourg RAWeb/RAAM",
		RemoveGlobs: []string{"skills/a11y-*", "skills/references", "skills/scripts"},
	},
	{
		Key: "nothing-design", Flag: "--with-nothing-design",
		Label: "Nothing design system", Description: "skill Nothing design system (dominikmartn, MIT)",
		RemoveGlobs: []string{"skills/nothing-*"},
	},
	{
		Key: "cwb-app-icon", Flag: "--with-cwb-app-icon",
		Label: "cwb-app-icon", Description: "AppIcon natif iOS/macOS via SnapAI (~$0.04, requiert clé OpenAI)",
		RemoveGlobs: []string{"skills/cwb-app-icon"},
	},
	{
		Key: "hue-skill", Flag: "--with-hue-skill",
		Label: "Hue skill", Description: "/hue — g��nère design language complet depuis une marque ou URL",
		RemoveGlobs: []string{"skills/hue"},
	},
	{
		Key: "logo-generator-skill", Flag: "--with-logo-generator-skill",
		Label: "Logo generator", Description: "/logo-generator — SVG+PNG via Gemini API (~$0.01-0.05, requiert GEMINI_API_KEY)",
		RemoveGlobs: []string{"skills/logo-generator"},
	},
	{
		Key: "kami-skill", Flag: "--with-kami-skill",
		Label: "Kami skill", Description: "documents pro : One-Pager, Long Doc, Letter, Portfolio, Resume, Slides",
		RemoveGlobs: []string{"skills/kami"},
	},
	{
		Key: "caveman-skill", Flag: "--with-caveman-skill",
		Label: "Caveman compress", Description: "compression CLAUDE.md −46% tokens (MIT)",
		RemoveGlobs: []string{"skills/caveman-compress"},
	},
	{
		Key: "caveman-output-skill", Flag: "--with-caveman-output-skill",
		Label: "Caveman output", Description: "/caveman — mode output télégraphique, −79% tokens rapports",
		RemoveGlobs: []string{"skills/caveman-output"},
	},
	// ── Hooks (opt-in) ──────────────────────────────────────────────────────────
	{
		Key: "memory-loop", Flag: "--with-memory-loop",
		Label: "Memory loop", Description: "hooks mémoire inter-sessions (godspeed · 2b3 · lovecraft)",
	},
	{
		Key: "xavier-hook", Flag: "--with-xavier-hook",
		Label: "Xavier hook", Description: "vérification contexte SessionStart, 0 tokens Claude",
	},
	{
		Key: "cli-telemetry", Flag: "--with-cli-telemetry",
		Label: "CLI telemetry", Description: "hook analytics usage CLI → ./tools/cli-report.sh",
	},
	{
		Key: "accountability", Flag: "--with-accountability",
		Label: "Accountability", Description: "audit trail mutations Edit/Write/Bash → .ulk-reports/accountability.jsonl",
	},
	{
		Key: "context-mode", Flag: "--with-context-mode",
		Label: "Context Mode", Description: "PostToolUse intercepts >2K-token outputs → SQLite, économie −$8 �� −$24/mois",
	},
	{
		Key: "refusal-scope", Flag: "--with-refusal-scope",
		Label: "Refusal scope", Description: "UserPromptSubmit parse frontmatter refuses: + blocklist",
	},
	{
		Key: "sentinel", Flag: "--with-sentinel",
		Label: "Sentinel", Description: "cascade pre-push (xavier+ed209) + pre-deploy (killbill+ed209)",
	},
	{
		Key: "statusline", Flag: "--with-statusline",
		Label: "Statusline", Description: "statusline ulk : cwd · modèle · ctx% · P0 Kanban · git hash",
		RemoveGlobs: []string{"statusline-command.sh"},
	},
	// ── MCP ─────────────────────────────────────────────────────────────────────
	{
		Key: "figma-mcp", Flag: "--with-figma-mcp",
		Label: "Figma MCP", Description: "serveur MCP Figma officiel (mcp.figma.com) — configurer automatiquement",
	},
	{
		Key: "stitch-mcp", Flag: "--with-stitch-mcp",
		Label: "Stitch MCP", Description: "config MCP Google Stitch design AI",
	},
	// ── Tools ───────────────────────────────────────────────────────────────────
	{
		Key: "faru", Flag: "--with-faru",
		Label: "Faru", Description: "kanban git-natif agent-first : docs/backlog/, faru CLI, dojo scheduler",
	},
	{
		Key: "code-graph", Flag: "--with-code-graph",
		Label: "Code Graph", Description: "Code Review Graph MCP (ADOPT-CONDITIONAL, Python 3.10+, Tree-sitter)",
		Experimental: true,
	},
	// ── CLI bundles ─────────────────────────────────────────────────────────────
	{
		Key: "cloud-clis", Flag: "--with-cloud-clis",
		Label: "Cloud CLIs", Description: "aws · gcloud · doctl · render · railway · netlify · rclone",
		CLIBundle: []CLIEntry{
			{Binary: "aws", BrewFormula: "awscli", Description: "AWS CLI"},
			{Binary: "gcloud", BrewFormula: "google-cloud-sdk", Description: "Google Cloud CLI"},
			{Binary: "doctl", BrewFormula: "doctl", Description: "DigitalOcean CLI"},
			{Binary: "render", BrewFormula: "render", Description: "Render CLI"},
			{Binary: "railway", BrewFormula: "railway", Description: "Railway CLI"},
			{Binary: "netlify", BrewFormula: "netlify-cli", Description: "Netlify CLI"},
			{Binary: "rclone", BrewFormula: "rclone", Description: "Rclone"},
		},
	},
	{
		Key: "database-clis", Flag: "--with-database-clis",
		Label: "Database CLIs", Description: "mycli · litecli · usql · mongosh · prisma · redis-cli",
		CLIBundle: []CLIEntry{
			{Binary: "mycli", BrewFormula: "mycli", Description: "MySQL CLI"},
			{Binary: "litecli", BrewFormula: "litecli", Description: "SQLite CLI"},
			{Binary: "usql", BrewFormula: "usql", Description: "Universal SQL CLI"},
			{Binary: "mongosh", BrewFormula: "mongosh", Description: "MongoDB Shell"},
			{Binary: "prisma", Description: "Prisma ORM CLI (npm)"},
			{Binary: "redis-cli", BrewFormula: "redis", Description: "Redis CLI"},
		},
	},
	{
		Key: "security-clis", Flag: "--with-security-clis",
		Label: "Security CLIs", Description: "sops · age · bw · doppler",
		CLIBundle: []CLIEntry{
			{Binary: "sops", BrewFormula: "sops", Description: "SOPS secrets"},
			{Binary: "age", BrewFormula: "age", Description: "Age encryption"},
			{Binary: "bw", BrewFormula: "bitwarden-cli", Description: "Bitwarden CLI"},
			{Binary: "doppler", BrewFormula: "dopplerhq/cli/doppler", Description: "Doppler secrets"},
		},
	},
	{
		Key: "notif-clis", Flag: "--with-notif-clis",
		Label: "Notification CLIs", Description: "himalaya · ntfy · slack-cli · terminal-notifier · gcalcli · twilio · pingme",
		CLIBundle: []CLIEntry{
			{Binary: "himalaya", BrewFormula: "himalaya", Description: "Email CLI"},
			{Binary: "ntfy", BrewFormula: "ntfy", Description: "ntfy notifications"},
			{Binary: "slack-cli", BrewFormula: "slack-cli", Description: "Slack CLI"},
			{Binary: "terminal-notifier", BrewFormula: "terminal-notifier", Description: "macOS notifs"},
			{Binary: "gcalcli", BrewFormula: "gcalcli", Description: "Google Calendar CLI"},
			{Binary: "twilio", Description: "Twilio CLI (npm)"},
			{Binary: "pingme", BrewFormula: "pingme", Description: "PingMe multi-provider"},
		},
	},
	{
		Key: "container-clis", Flag: "--with-container-clis",
		Label: "Container CLIs", Description: "docker · kubectl · helm · k9s · lazydocker",
		CLIBundle: []CLIEntry{
			{Binary: "docker", BrewFormula: "docker", AptPackage: "docker.io", Description: "Docker"},
			{Binary: "kubectl", BrewFormula: "kubectl", AptPackage: "kubectl", Description: "Kubernetes CLI"},
			{Binary: "helm", BrewFormula: "helm", Description: "Helm"},
			{Binary: "k9s", BrewFormula: "k9s", Description: "k9s"},
			{Binary: "lazydocker", BrewFormula: "lazydocker", Description: "Lazydocker"},
		},
	},
	{
		Key: "monitoring-clis", Flag: "--with-monitoring-clis",
		Label: "Monitoring CLIs", Description: "vegeta · hyperfine · gping · mtr",
		CLIBundle: []CLIEntry{
			{Binary: "vegeta", BrewFormula: "vegeta", Description: "Vegeta load testing"},
			{Binary: "hyperfine", BrewFormula: "hyperfine", Description: "Hyperfine benchmarking"},
			{Binary: "gping", BrewFormula: "gping", Description: "gping"},
			{Binary: "mtr", BrewFormula: "mtr", AptPackage: "mtr", Description: "mtr network tool"},
		},
	},
	{
		Key: "ai-clis", Flag: "--with-ai-clis",
		Label: "AI CLIs", Description: "ollama · apfel · aider · llm",
		CLIBundle: []CLIEntry{
			{Binary: "ollama", BrewFormula: "ollama", Description: "Ollama LLM"},
			{Binary: "apfel", BrewFormula: "Arthur-Ficial/tap/apfel", Description: "Apple Intelligence CLI"},
			{Binary: "aider", Description: "Aider AI pair programmer (pip)"},
			{Binary: "llm", BrewFormula: "llm", Description: "LLM CLI (simonw)"},
		},
	},
	{
		Key: "doc-clis", Flag: "--with-doc-clis",
		Label: "Doc CLIs", Description: "mdbook · vale · markdownlint-cli2",
		CLIBundle: []CLIEntry{
			{Binary: "mdbook", BrewFormula: "mdbook", Description: "mdBook"},
			{Binary: "vale", BrewFormula: "vale", Description: "Vale prose linter"},
			{Binary: "markdownlint-cli2", Description: "Markdownlint (npm)"},
		},
	},
	{
		Key: "data-clis", Flag: "--with-data-clis",
		Label: "Data CLIs", Description: "jq · yq · csvkit · duckdb · visidata",
		CLIBundle: []CLIEntry{
			{Binary: "jq", BrewFormula: "jq", AptPackage: "jq", Description: "jq"},
			{Binary: "yq", BrewFormula: "yq", Description: "yq YAML processor"},
			{Binary: "csvkit", Description: "csvkit (pip)"},
			{Binary: "duckdb", BrewFormula: "duckdb", Description: "DuckDB"},
			{Binary: "vd", BrewFormula: "visidata", Description: "Visidata"},
		},
	},
	{
		Key: "design-clis", Flag: "--with-design-clis",
		Label: "Design CLIs", Description: "imagemagick · ffmpeg · svgo · sharp-cli",
		CLIBundle: []CLIEntry{
			{Binary: "convert", BrewFormula: "imagemagick", AptPackage: "imagemagick", Description: "ImageMagick"},
			{Binary: "ffmpeg", BrewFormula: "ffmpeg", AptPackage: "ffmpeg", Description: "FFmpeg"},
			{Binary: "svgo", Description: "SVGO (npm)"},
			{Binary: "sharp", Description: "sharp-cli (npm)"},
		},
	},
	{
		Key: "devops-clis", Flag: "--with-devops-clis",
		Label: "DevOps CLIs", Description: "terraform · ansible · pulumi · act",
		CLIBundle: []CLIEntry{
			{Binary: "terraform", BrewFormula: "terraform", Description: "Terraform"},
			{Binary: "ansible", BrewFormula: "ansible", AptPackage: "ansible", Description: "Ansible"},
			{Binary: "pulumi", BrewFormula: "pulumi", Description: "Pulumi"},
			{Binary: "act", BrewFormula: "act", Description: "Act (local GitHub Actions)"},
		},
	},
	{
		Key: "mobile-clis", Flag: "--with-mobile-clis",
		Label: "Mobile CLIs", Description: "xcrun · bundler · fastlane · expo · eas-cli",
		CLIBundle: []CLIEntry{
			{Binary: "xcrun", Description: "xcrun (Xcode, macOS only)"},
			{Binary: "bundle", BrewFormula: "ruby", Description: "Bundler (Ruby)"},
			{Binary: "fastlane", BrewFormula: "fastlane", Description: "Fastlane"},
			{Binary: "expo", Description: "Expo CLI (npm)"},
			{Binary: "eas", Description: "EAS CLI (npm)"},
		},
	},
}

// UlkSkillPrefixes returns the directory prefixes under ~/.claude/skills/ managed by ulk.
func UlkSkillPrefixes() []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range All {
		for _, g := range m.RemoveGlobs {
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

// DefaultModuleStates returns a map of key→ModuleState initialized to defaults.
func DefaultModuleStates() map[string]ModuleState {
	m := make(map[string]ModuleState, len(All))
	for _, mod := range All {
		m[mod.Key] = ModuleState{Enabled: mod.EnabledByDefault}
	}
	return m
}

// DefaultModules returns a key→bool map (deprecated: use DefaultModuleStates).
func DefaultModules() map[string]bool {
	m := make(map[string]bool, len(All))
	for _, mod := range All {
		m[mod.Key] = mod.EnabledByDefault
	}
	return m
}
