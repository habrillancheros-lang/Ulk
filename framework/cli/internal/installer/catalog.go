package installer

// All is the ordered list of installable modules.
// Order is preserved for TUI display (ulk status, wizard).
var All = []Installable{
	// --- Skills (enabled by default) ---
	&SkillModule{
		base:            base{key: "figma-skills", flag: "--with-figma-skills", label: "figma-skills", description: "figma-use · implement-design · code-connect · generate-library…", enabledByDefault: true, removeGlobs: []string{"skills/figma-*"}, category: "skills"},
		communitySubdir: "figma",
		skillPrefix:     "figma-",
	},
	&SkillModule{
		base:            base{key: "swift-skills", flag: "--with-swift-skills", label: "swift-skills", description: "SwiftUI Pro · SwiftData · Concurrency · Testing · iOS A11y…", enabledByDefault: true, removeGlobs: []string{"skills/swift-*"}, category: "skills"},
		communitySubdir: "swift",
		skillPrefix:     "swift-",
	},
	&SkillModule{
		base:            base{key: "flutter-skills", flag: "--with-flutter-skills", label: "flutter-skills", description: "Flutter Tester · OWASP Mobile Security", enabledByDefault: true, removeGlobs: []string{"skills/flutter-*"}, category: "skills"},
		communitySubdir: "flutter",
		skillPrefix:     "flutter-",
	},
	&SkillModule{
		base:            base{key: "context-audit", flag: "--with-context-audit", label: "context-audit", description: "/context-audit — health score 0-100, détecte token waste", enabledByDefault: true, removeGlobs: []string{"skills/context-audit"}, category: "skills"},
		communitySubdir: "context-audit",
		skillPrefix:     "context-audit",
	},
	&SkillModule{
		base:            base{key: "symbols", flag: "--with-symbols", label: "symbols", description: "/symbols list|view|refs — navigation LSP TypeScript/JavaScript, économie -40 à -74%", enabledByDefault: true, removeGlobs: []string{"skills/symbols"}, category: "skills"},
		communitySubdir: "symbols",
		skillPrefix:     "symbols",
	},
	&SkillModule{
		base:            base{key: "architecture-diagram", flag: "--with-architecture-diagram", label: "architecture-diagram", description: "/architecture-diagram — diagrammes HTML+SVG self-contained, $0, 100% local", enabledByDefault: true, removeGlobs: []string{"skills/architecture-diagram"}, category: "skills"},
		communitySubdir: "architecture-diagram",
		skillPrefix:     "architecture-diagram",
	},

	// --- Infrastructure modules ---
	&NoopModule{
		base: base{key: "vps", flag: "--with-vps", label: "vps", description: "agents serveur : audit, sécurité, déploiement, monitoring", removeGlobs: []string{"commands/ulk/vps"}, category: "infra"},
	},
	&ConfigModule{
		base:   base{key: "agent-teams", flag: "--with-teams", label: "agent-teams", description: "travail parallèle coordonné — injecte CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1", experimental: true, category: "infra"},
		envKey: "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS",
		envVal: "1",
	},
	&ConfigModule{
		base:             base{key: "statusline", flag: "--with-statusline", label: "statusline", description: "ulk statusline (cwd · modèle · ctx% · P0 Kanban · git hash)", category: "infra"},
		scriptSrc:        "statusline.sh",
		scriptDst:        "statusline-command.sh",
		injectStatusLine: true,
	},
	&MCPModule{
		base:      base{key: "figma-mcp", flag: "--with-figma-mcp", label: "figma-mcp", description: "serveur MCP officiel Figma (transport HTTP)", category: "infra"},
		mcpName:   "figma",
		transport: "http",
		mcpURL:    "https://mcp.figma.com/mcp",
	},

	// --- Optional skills ---
	&SkillModule{
		base:            base{key: "addy-skills", flag: "--with-addy-skills", label: "addy-skills", description: "skills communautaires addyosmani", removeGlobs: []string{"skills/addy-*"}, category: "skills-opt"},
		communitySubdir: "addy",
		skillPrefix:     "addy-",
	},
	&SkillModule{
		base:            base{key: "a11y-skills", flag: "--with-a11y-skills", label: "a11y-skills", description: "accessibilité Luxembourg RAWeb/RAAM", removeGlobs: []string{"skills/a11y-*", "skills/references", "skills/scripts"}, category: "skills-opt"},
		communitySubdir: "a11y",
		skillPrefix:     "a11y-",
		extras:          []string{"references", "scripts"},
	},
	&SkillModule{
		base:            base{key: "obsidian-skills", flag: "--with-obsidian-skills", label: "obsidian-skills", description: "obsidian-markdown · bases · cli · json-canvas · defuddle (kepano)", enabledByDefault: true, removeGlobs: []string{"skills/kepano-*"}, category: "skills"},
		communitySubdir: "kepano",
		skillPrefix:     "kepano-",
	},
	&SkillModule{
		base:            base{key: "nothing-design", flag: "--with-nothing-design", label: "nothing-design", description: "skill Nothing design system (dominikmartn, MIT)", removeGlobs: []string{"skills/nothing-*"}, category: "skills-opt"},
		communitySubdir: "nothing",
		skillPrefix:     "nothing-",
	},

	// --- Hook modules ---
	&HookModule{
		base:      base{key: "rtk-hook", flag: "--with-rtk-hook", label: "rtk-hook", description: "compression outputs verbose via rtk-compress.sh — −60 à −90% tokens", enabledByDefault: true, category: "hooks"},
		scriptSrc: "rtk-compress.sh",
		configSrc: "rtk.json",
	},
	&HookModule{
		base:      base{key: "memory-loop", flag: "--with-memory-loop", label: "memory-loop", description: "hooks mémoire inter-sessions (godspeed · 2b3 · lovecraft)", category: "hooks"},
		configSrc: "memory-loop.json",
	},
	&HookModule{
		base:      base{key: "auto-dream", flag: "--with-auto-dream", label: "auto-dream", description: "cycle de consolidation mémoire REM-style (24h + 5 sessions → merge doublons, normalise horodatages, archive obsolètes, reconstruit MOC) — voir _shared/auto-dream-protocol.md", category: "hooks"},
		scriptSrc: "auto-dream.sh",
		configSrc: "auto-dream.json",
	},
	&HookModule{
		base:      base{key: "xavier-hook", flag: "--with-xavier-hook", label: "xavier-hook", description: "vérification contexte SessionStart, 0 tokens Claude", category: "hooks"},
		configSrc: "xavier-session-check.json",
	},
	&HookModule{
		base:      base{key: "cli-telemetry", flag: "--with-cli-telemetry", label: "cli-telemetry", description: "hook analytics usage CLI → ./tools/cli-report.sh", category: "hooks"},
		scriptSrc: "log-cli-usage.sh",
		configSrc: "cli-telemetry.json",
	},
	&HookModule{
		base:      base{key: "accountability", flag: "--with-accountability", label: "accountability", description: "audit trail mutations (Edit/Write/Bash) + read coverage ratio (Read) → .ulk-reports/{accountability,read-coverage}.jsonl", category: "hooks"},
		scriptSrc: "log-accountability.sh",
		configSrc: "accountability.json",
	},
	&HookModule{
		base:      base{key: "context-mode", flag: "--with-context-mode", label: "context-mode", description: "stocke outputs >2000 tokens dans SQLite, retourne un pointeur compact (économie -$8 à -$24/mois)", category: "hooks"},
		scriptSrc: "context-mode.sh",
		configSrc: "context-mode.json",
	},
	&HookModule{
		base:      base{key: "refusal-scope", flag: "--with-refusal-scope", label: "refusal-scope", description: "hook PreToolUse : refuses: + permissions: frontmatter enforcer", category: "hooks"},
		scriptSrc: "refusal-scope.sh",
		configSrc: "refusal-scope.json",
	},
	&HookModule{
		base:      base{key: "sentinel", flag: "--with-sentinel", label: "sentinel", description: "cascade xavier+ed209 pre-push, killbill+ed209 pre-deploy", category: "hooks"},
		scriptSrc: "sentinel.sh",
		configSrc: "sentinel.json",
	},

	// --- Optional skills (continued) ---
	&SkillModule{
		base:            base{key: "cwb-app-icon", flag: "--with-cwb-app-icon", label: "cwb-app-icon", description: "AppIcon natif iOS/macOS via SnapAI (~$0.04, requiert clé OpenAI)", removeGlobs: []string{"skills/cwb-app-icon"}, category: "skills-opt"},
		communitySubdir: "cwb-app-icon",
		skillPrefix:     "cwb-app-icon",
	},
	&SkillModule{
		base:            base{key: "hue", flag: "--with-hue-skill", label: "hue", description: "génère un design system complet à partir d'une marque, URL ou codebase", removeGlobs: []string{"skills/hue"}, category: "skills-opt"},
		communitySubdir: "hue",
		skillPrefix:     "hue",
	},
	&SkillModule{
		base:            base{key: "caveman", flag: "--with-caveman-skill", label: "caveman-compress", description: "compression CLAUDE.md -46% tokens (MIT)", removeGlobs: []string{"skills/caveman-compress"}, category: "skills-opt"},
		communitySubdir: "caveman/caveman-compress",
		skillPrefix:     "caveman-compress",
	},
	&SkillModule{
		base:            base{key: "caveman-output", flag: "--with-caveman-output-skill", label: "caveman-output", description: "/caveman mode output télégraphique, -79% tokens rapports agents", removeGlobs: []string{"skills/caveman-output"}, category: "skills-opt"},
		communitySubdir: "caveman/caveman-output",
		skillPrefix:     "caveman-output",
	},
	&ExternalModule{
		base:    base{key: "caveman-shrink", flag: "--with-caveman-shrink", label: "caveman-shrink", description: "MCP stdio proxy — compresse tools/list descriptions (-60% cache write, MIT)", category: "tools"},
		dep:     "npm",
		runCmd:  []string{"sh", "-c", "if command -v caveman-shrink >/dev/null 2>&1; then echo \"caveman-shrink déjà présent : $(caveman-shrink --version 2>/dev/null || echo installed)\"; exit 0; fi; npm install -g caveman-shrink"},
		message: "npm requis : brew install node. Wrap manuel des serveurs MCP : ./framework/tools/caveman-shrink-wrap.sh apply — voir docs/09-research/spike-caveman-shrink.md.",
	},
	&SkillModule{
		base:            base{key: "tech-debt-audit", flag: "--with-tech-debt-skill", label: "tech-debt-audit", description: "/tech-debt-audit (ksimback, MIT) — audit de dette technique cité file:line → TECH_DEBT_AUDIT.md", removeGlobs: []string{"skills/tech-debt-audit"}, category: "skills-opt"},
		communitySubdir: "tech-debt-audit",
		skillPrefix:     "tech-debt-audit",
	},
	&SkillModule{
		base:            base{key: "logo-generator", flag: "--with-logo-generator-skill", label: "logo-generator", description: "génère logos SVG+PNG via Gemini API (~$0.01-0.05, requiert GEMINI_API_KEY)", removeGlobs: []string{"skills/logo-generator"}, category: "skills-opt"},
		communitySubdir: "logo-generator",
		skillPrefix:     "logo-generator",
	},
	&SkillModule{
		base:            base{key: "web-design-guidelines", flag: "--with-web-design-skill", label: "web-design-guidelines", description: "/web-design-guidelines (vercel-labs, MIT) — review UI code (a11y, focus, semantics) contre les Vercel Web Interface Guidelines", removeGlobs: []string{"skills/web-design-guidelines"}, category: "skills-opt"},
		communitySubdir: "web-design-guidelines",
		skillPrefix:     "web-design-guidelines",
	},
	&SkillModule{
		base:            base{key: "ux-movement-design", flag: "--with-ux-movement-skill", label: "ux-movement-design", description: "ux-movement-design (rogertinch, MIT) — UX advisor sur le corpus UX Movement (319 articles, Anthony Hobday, 2020–2026) : diagnostic + pattern + tradeoff", removeGlobs: []string{"skills/ux-movement-design"}, category: "skills-opt"},
		communitySubdir: "rogertinch/ux-movement-design",
		skillPrefix:     "ux-movement-design",
	},
	&SkillModule{
		base:            base{key: "laws-of-ux-design", flag: "--with-laws-of-ux-skill", label: "laws-of-ux-design", description: "laws-of-ux-design (rogertinch, MIT) — audit UI contre les 30 Laws of UX (lawsofux.com) : violations + severity + fixes actionnables", removeGlobs: []string{"skills/laws-of-ux-design"}, category: "skills-opt"},
		communitySubdir: "rogertinch/laws-of-ux-design",
		skillPrefix:     "laws-of-ux-design",
	},
	&SkillModule{
		base:            base{key: "lang-game-design", flag: "--with-lang-game-skill", label: "lang-game-design", description: "lang-game-design (rogertinch, MIT) — consultant game design tabletop sur les 28 tenets d'Eric M. Lang (factions, victory conditions, asymétrie)", removeGlobs: []string{"skills/lang-game-design"}, category: "skills-opt"},
		communitySubdir: "rogertinch/lang-game-design",
		skillPrefix:     "lang-game-design",
	},

	// --- External tools ---
	&ExternalModule{
		base:    base{key: "curl-md", flag: "--with-curl-md", label: "curl.md", description: "URL → Markdown pour agents (wevm, MIT) — premier réflexe consultation/extraction web, remplace WebFetch + defuddle (required)", enabledByDefault: true, category: "tools"},
		dep:     "curl",
		runCmd:  []string{"sh", "-c", "if command -v curl.md >/dev/null 2>&1; then echo \"curl.md déjà présent : $(curl.md --version 2>/dev/null || echo installed)\"; exit 0; fi; curl -fsSL https://curl.md/install.sh | bash"},
		message: "curl requis (préinstallé sur macOS/Linux). Alternatives : npm install -g curl.md · bun add -g curl.md. Service gratuit sans API key — voir _shared/curl-md-protocol.md.",
	},
	&ExternalModule{
		base:            base{key: "shot-scraper", flag: "--with-shot-scraper", label: "shot-scraper", description: "captures web headless (screenshots, JS, accessibilité) — remplace mcp__chrome-devtools__* (required)", enabledByDefault: true, category: "tools"},
		dep:             "pip3",
		runCmd:          []string{"sh", "-c", "pip3 install shot-scraper && shot-scraper install; BIN=$(python3 -c \"import sysconfig; print(sysconfig.get_path('scripts','posix_user'))\" 2>/dev/null)/shot-scraper; if [ -f \"$BIN\" ] && ! command -v shot-scraper >/dev/null 2>&1; then mkdir -p \"$HOME/.local/bin\" && ln -sf \"$BIN\" \"$HOME/.local/bin/shot-scraper\"; fi"},
		message:         "pip3 requis : brew install python3 (macOS) · apt install python3-pip (Linux)",
		skipIfInstalled: "shot-scraper",
	},
	&ExternalModule{
		base:            base{key: "mini-browser", flag: "--with-mini-browser", label: "mini-browser", description: "mb CLI navigateur Unix pour agents (runablehq, MIT) — observe/act loop, fill heuristique, recording, audit (required, primaire)", enabledByDefault: true, category: "tools"},
		dep:             "npm",
		runCmd:          []string{"sh", "-c", "if command -v mb >/dev/null 2>&1; then echo \"mb déjà présent\"; exit 0; fi; npm install -g @runablehq/mini-browser && mb --help >/dev/null 2>&1 && echo \"mb installed — lancer 'mb-start-chrome' une fois pour démarrer la session CDP\""},
		message:         "npm requis : brew install node. Après install, lancer 'mb-start-chrome' une fois (lance Chrome avec --remote-debugging-port=9222). Voir _shared/mini-browser-protocol.md.",
		skipIfInstalled: "mb",
	},
	&ExternalModule{
		base:            base{key: "obscura", flag: "--with-obscura", label: "obscura", description: "headless browser Rust — scraping JS, multi-URL parallèle, CDP (required, coexiste avec shot-scraper)", category: "tools"},
		dep:             "curl",
		runCmd:          []string{"sh", "-c", "OS=$(uname -s); ARCH=$(uname -m); case \"$OS-$ARCH\" in Darwin-arm64) ASSET=obscura-aarch64-macos.tar.gz ;; Darwin-x86_64) ASSET=obscura-x86_64-macos.tar.gz ;; Linux-x86_64) ASSET=obscura-x86_64-linux.tar.gz ;; *) echo \"obscura: plateforme non supportée ($OS-$ARCH) — fallback cargo\" >&2; cargo install --git https://github.com/h4ckf0r0day/obscura && exit 0 ;; esac; mkdir -p \"$HOME/.local/bin\"; curl -fsSL -o /tmp/obscura.tar.gz \"https://github.com/h4ckf0r0day/obscura/releases/latest/download/$ASSET\" && tar -xzf /tmp/obscura.tar.gz -C /tmp && mv /tmp/obscura \"$HOME/.local/bin/obscura\" && chmod +x \"$HOME/.local/bin/obscura\" && rm -f /tmp/obscura.tar.gz"},
		message:         "curl requis (préinstallé sur macOS/Linux). Fallback : cargo install --git https://github.com/h4ckf0r0day/obscura (Rust 1.75+).",
		skipIfInstalled: "obscura",
	},
	&ExternalModule{
		base:            base{key: "faru", flag: "--with-faru", label: "faru", description: "kanban git-natif agent-first (fluado/faru, MIT) — mode par défaut ulk depuis 2026-05-18, une spec = un dossier = un CARD.md (opt-out : --without-faru)", enabledByDefault: true, category: "tools"},
		dep:             "npm",
		runCmd:          []string{"sh", "-c", "if command -v faru >/dev/null 2>&1; then echo \"faru déjà présent\"; exit 0; fi; npm install -g github:fluado/faru 2>/dev/null && faru --version 2>/dev/null && echo \"faru installé\" || echo \"faru npm install échoué (non bloquant) — les cartes fonctionnent comme fichiers plats. Réessayer manuellement : npm install -g github:fluado/faru\""},
		message:         "npm requis : brew install node. faru reste utilisable sans CLI (les CARD.md sont de simples fichiers Markdown). Voir _shared/faru-protocol.md.",
		skipIfInstalled: "faru",
	},
	&ExternalModule{
		base:    base{key: "kami", flag: "--with-kami-skill", label: "kami", description: "documents pro (One-Pager, Long Doc, Slides…) via npx skills", category: "skills-opt"},
		dep:     "npx",
		runCmd:  []string{"npx", "skills", "add", "tw93/kami", "-a", "claude-code", "-g", "-y"},
		message: "npx requis : brew install node",
	},
	&ExternalModule{
		base:    base{key: "code-graph", flag: "--with-code-graph", label: "code-graph", description: "Code Review Graph MCP (Python 3.10+, Tree-sitter, SQLite)", experimental: true, category: "tools"},
		msgOnly: true,
		message: "pip install code-review-graph && code-review-graph index .",
	},

	// --- CLI bundles (install from cli-registry.json) ---
	&BundleModule{
		base:       base{key: "cloud-clis", flag: "--with-cloud-clis", label: "cloud-clis", description: "aws · gcloud · doctl · railway · fly…", category: "clis"},
		categories: []string{"cloud"},
	},
	&BundleModule{
		base:       base{key: "database-clis", flag: "--with-database-clis", label: "database-clis", description: "neonctl · supabase · planetscale · redis-cli · psql…", category: "clis"},
		categories: []string{"database"},
	},
	&BundleModule{
		base:       base{key: "security-clis", flag: "--with-security-clis", label: "security-clis", description: "trivy · snyk · semgrep · gitleaks · trufflehog…", category: "clis"},
		categories: []string{"security"},
	},
	&BundleModule{
		base:       base{key: "notif-clis", flag: "--with-notif-clis", label: "notif-clis", description: "resend · twilio · ntfy · slack-cli…", category: "clis"},
		categories: []string{"notifications"},
	},
	&BundleModule{
		base:       base{key: "container-clis", flag: "--with-container-clis", label: "container-clis", description: "docker · kubectl · helm · k9s · lazydocker", category: "clis"},
		categories: []string{"container"},
	},
	&BundleModule{
		base:       base{key: "monitoring-clis", flag: "--with-monitoring-clis", label: "monitoring-clis", description: "vegeta · hyperfine · gping · mtr · sentry-cli", category: "clis"},
		categories: []string{"monitoring"},
	},
	&BundleModule{
		base:       base{key: "ai-clis", flag: "--with-ai-clis", label: "ai-clis", description: "ollama · apfel · aider · llm · claude-code", category: "clis"},
		categories: []string{"ai", "ai-agent", "llm-local"},
	},
	&BundleModule{
		base:       base{key: "doc-clis", flag: "--with-doc-clis", label: "doc-clis", description: "mdbook · vale · markdownlint-cli2 · pandoc", category: "clis"},
		categories: []string{"doc", "docs"},
	},
	&BundleModule{
		base:       base{key: "data-clis", flag: "--with-data-clis", label: "data-clis", description: "jq · yq · csvkit · duckdb · visidata", category: "clis"},
		categories: []string{"data"},
	},
	&BundleModule{
		base:       base{key: "design-clis", flag: "--with-design-clis", label: "design-clis", description: "imagemagick · ffmpeg · svgo · sharp-cli", category: "clis"},
		categories: []string{"design", "media"},
	},
	&BundleModule{
		base:       base{key: "devops-clis", flag: "--with-devops-clis", label: "devops-clis", description: "terraform · ansible · pulumi · act · vercel · fly", category: "clis"},
		categories: []string{"devops", "infra", "deploy"},
	},
	&BundleModule{
		base:       base{key: "mobile-clis", flag: "--with-mobile-clis", label: "mobile-clis", description: "xcrun · bundler · fastlane · expo · eas-cli", category: "clis"},
		categories: []string{"mobile"},
	},

	// --- Managed agents (install logic in cmd/install.go) ---
	&NoopModule{
		base: base{key: "managed-agents", flag: "--with-managed-agents", label: "managed-agents", description: "ant CLI + YAML generator + env templates (Anthropic beta)", experimental: true, removeGlobs: []string{"managed-agents"}, category: "tools"},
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
