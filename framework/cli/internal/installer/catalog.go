package installer

// All is the ordered list of installable modules.
// Order is preserved for TUI display (ulk status, wizard).
var All = []Installable{
	// --- Skills (enabled by default) ---
	&SkillModule{
		base: base{key: "figma-skills", flag: "--with-figma-skills", label: "figma-skills", description: "figma-use · implement-design · code-connect · generate-library…", enabledByDefault: false, removeGlobs: []string{"skills/figma-*"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Sept skills officielles Figma pour traduire un design en code et synchroniser fichiers et composants.",
				Unlocks: "Agents brique et agamotto : design Figma → composants React/Vue.",
				Without: "Brique part d'un design brut sans pont structuré ; agamotto ne peut pas reverse un fichier Figma.",
			}},
		communitySubdir: "figma",
		skillPrefix:     "figma-",
	},
	&SkillModule{
		base: base{key: "swift-skills", flag: "--with-swift-skills", label: "swift-skills", description: "SwiftUI Pro · SwiftData · Concurrency · Testing · iOS A11y…", enabledByDefault: true, removeGlobs: []string{"skills/swift-*"}, category: "skills",
			pedagogy: Pedagogy{
				Why:     "Sept skills d'expertise Swift : SwiftUI, SwiftData, concurrence, tests, accessibilité, architecture, sécurité.",
				Unlocks: "Agent isaac : architecture et starter kit Apple natif (iOS, macOS, watchOS).",
				Without: "Isaac génère du code Swift sans guidage sur les API modernes ni les bonnes pratiques.",
			}},
		communitySubdir: "swift",
		skillPrefix:     "swift-",
	},
	&SkillModule{
		base: base{key: "flutter-skills", flag: "--with-flutter-skills", label: "flutter-skills", description: "10 skills officielles flutter/skills (BSD-3) + Tester + OWASP Mobile Security", enabledByDefault: true, removeGlobs: []string{"skills/flutter-*"}, category: "skills",
			pedagogy: Pedagogy{
				Why:     "12 skills Flutter : 10 officielles (archi, tests, responsive, routing, i18n, JSON, HTTP) + audit OWASP Mobile.",
				Unlocks: "Agent andreide : architecture et starter kit Android natif Flutter/Kotlin.",
				Without: "Andreide génère du code Flutter sans guidage sur l'architecture, les tests ni l'audit sécurité mobile.",
			}},

		communitySubdir: "flutter",
		skillPrefix:     "flutter-",
	},
	&SkillModule{
		base: base{key: "context-audit", flag: "--with-context-audit", label: "context-audit", description: "/context-audit — health score 0-100, détecte token waste", enabledByDefault: true, removeGlobs: []string{"skills/context-audit"}, category: "skills",
			pedagogy: Pedagogy{
				Why:     "Audite le setup Claude Code et note la santé du contexte sur 100 : MCP inutiles, CLAUDE.md bloaté, skills lourdes.",
				Unlocks: "Skill /context-audit, base factuelle de l'agent context-audit (55).",
				Without: "Le gaspillage de tokens reste invisible : sessions courtes et règles ignorées sans diagnostic.",
			}},
		communitySubdir: "context-audit",
		skillPrefix:     "context-audit",
	},
	&SkillModule{
		base: base{key: "symbols", flag: "--with-symbols", label: "symbols", description: "/symbols list|view|refs — navigation LSP TypeScript/JavaScript, économie -40 à -74%", enabledByDefault: true, removeGlobs: []string{"skills/symbols"}, category: "skills",
			pedagogy: Pedagogy{
				Why:     "Navigation LSP TypeScript/JavaScript : extrait un symbole précis au lieu de lire le fichier entier.",
				Unlocks: "Skill /symbols (list, view, refs) pour tout agent qui lit du code TS/JS.",
				Without: "Chaque exploration de code lit le fichier complet : -40 à -74% de tokens perdus sur les gros fichiers.",
			}},
		communitySubdir: "symbols",
		skillPrefix:     "symbols",
	},
	&SkillModule{
		base: base{key: "architecture-diagram", flag: "--with-architecture-diagram", label: "architecture-diagram", description: "/architecture-diagram — diagrammes HTML+SVG self-contained, $0, 100% local", enabledByDefault: true, removeGlobs: []string{"skills/architecture-diagram"}, category: "skills",
			pedagogy: Pedagogy{
				Why:     "Génère des diagrammes d'architecture HTML+SVG autonomes, en local, sans API ni coût.",
				Unlocks: "Skill /architecture-diagram, invoquée par shuri (01) et strange (16).",
				Without: "Pas de visualisation d'architecture : shuri et strange documentent sans schéma.",
			}},
		communitySubdir: "architecture-diagram",
		skillPrefix:     "architecture-diagram",
	},

	// --- Infrastructure modules ---
	&NoopModule{
		base: base{key: "vps", flag: "--with-vps", label: "vps", description: "agents serveur : audit, sécurité, déploiement, monitoring", removeGlobs: []string{"commands/ulk/vps"}, category: "infra",
			pedagogy: Pedagogy{
				Why:     "Installe les 18 agents VPS : audit serveur, sécurité, déploiement, monitoring, backups, incidents.",
				Unlocks: "Commandes /ulk:vps:* (orchestrateur-vps, securite-vps, deploiement-vps, etc.).",
				Without: "Aucun agent pour gérer un serveur : audit, durcissement et déploiement restent manuels.",
			}},
	},
	&ConfigModule{
		base: base{key: "agent-teams", flag: "--with-teams", label: "agent-teams", description: "travail parallèle coordonné — injecte CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1", experimental: true, category: "infra",
			pedagogy: Pedagogy{
				Why:     "Active le travail parallèle coordonné entre plusieurs agents (fonctionnalité expérimentale Claude Code).",
				Unlocks: "Variable CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1 — exécution multi-agents simultanée.",
				Without: "Les agents s'exécutent en série : pas de parallélisme coordonné sur les tâches indépendantes.",
			}},
		envKey: "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS",
		envVal: "1",
	},
	&ConfigModule{
		base: base{key: "statusline", flag: "--with-statusline", label: "statusline", description: "ulk statusline (cwd · modèle · ctx% · P0 Kanban · git hash)", category: "infra",
			pedagogy: Pedagogy{
				Why:     "Barre de statut Claude Code : dossier courant, modèle, % de contexte, tâches P0 du Kanban, hash git.",
				Unlocks: "Surveillance permanente du % de contexte — pilier de la règle d'hygiène des 50%.",
				Without: "Le % de contexte reste invisible : dérive et context rot sans signal d'alerte.",
			}},
		scriptSrc:        "statusline.sh",
		scriptDst:        "statusline-command.sh",
		injectStatusLine: true,
	},
	&ConfigModule{
		base: base{key: "update-check", flag: "--with-update-check", label: "update-check", description: "vérification quotidienne propose-only des mises à jour (CLIs · skills · binaire ulk) — pilotée par Bruce (25) Phase 0.6 ; voir _shared/update-check-protocol.md", enabledByDefault: true, category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Script gated 1×/jour qui détecte les mises à jour disponibles (binaire ulk, skills, CLIs manquantes) en pur shell.",
				Unlocks: "Bruce (25) Phase 0.6 : propose les mises à jour quotidiennes, sans les appliquer.",
				Without: "Les mises à jour de ulk, des skills et des CLIs passent inaperçues jusqu'à un `git pull && ./install.sh` manuel.",
			}},
		scriptSrc: "hooks/update-check.sh",
		scriptDst: "hooks/update-check.sh",
	},
	&MCPModule{
		base: base{key: "figma-mcp", flag: "--with-figma-mcp", label: "figma-mcp", description: "serveur MCP officiel Figma (transport HTTP)", category: "infra",
			pedagogy: Pedagogy{
				Why:     "Configure le serveur MCP officiel Figma (transport HTTP) pour lire les fichiers de design.",
				Unlocks: "Extraction de design tokens et get_design_context pour brique et agamotto.",
				Without: "Pas de CLI Figma viable : brique et agamotto perdent l'accès direct aux fichiers de design.",
			}},
		mcpName:   "figma",
		transport: "http",
		mcpURL:    "https://mcp.figma.com/mcp",
	},
	&MCPModule{
		base: base{key: "spi-mcp", flag: "--with-spi-mcp", label: "spi-mcp", description: "MCP Swift Package Index (elchika) — recherche packages Swift depuis Isaac", category: "infra",
			pedagogy: Pedagogy{
				Why:     "Swift Package Index recense 11 000+ packages Swift avec compatibilité plateforme, score maintenance et README.",
				Unlocks: "Isaac valide tout package SPM via search_packages, get_package_info, get_readme.",
				Without: "Isaac valide les packages via curl.md/WebFetch uniquement — moins fiable sur la compatibilité Swift 6.",
			}},
		mcpName:    "swift-package-index",
		mcpCmd:     "npx",
		mcpCmdArgs: []string{"@elchika-inc/swift-package-readme-mcp-server"},
	},

	// --- Optional skills ---
	&SkillModule{
		base: base{key: "addy-skills", flag: "--with-addy-skills", label: "addy-skills", description: "skills communautaires addyosmani", removeGlobs: []string{"skills/addy-*"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Skills communautaires d'Addy Osmani, centrées sur la performance et les bonnes pratiques web.",
				Unlocks: "Conseils web performance disponibles pour les agents frontend.",
				Without: "Pas d'accès au corpus de bonnes pratiques web d'Addy Osmani.",
			}},
		communitySubdir: "addy",
		skillPrefix:     "addy-",
	},
	&SkillModule{
		base: base{key: "a11y-skills", flag: "--with-a11y-skills", label: "a11y-skills", description: "accessibilité Luxembourg RAWeb/RAAM", removeGlobs: []string{"skills/a11y-*", "skills/references", "skills/scripts"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Skills d'accessibilité Luxembourg : audit et code conformes RAWeb (web) et RAAM (mobile), cible AA.",
				Unlocks: "Agent a11y-auditor : audit WCAG 2.1/2.2 et conformité légale luxembourgeoise.",
				Without: "Audit accessibilité sans procédures de test ni référentiel RAWeb/RAAM structuré.",
			}},
		communitySubdir: "a11y",
		skillPrefix:     "a11y-",
		extras:          []string{"references", "scripts"},
	},
	&SkillModule{
		base: base{key: "obsidian-skills", flag: "--with-obsidian-skills", label: "obsidian-skills", description: "obsidian-markdown · bases · cli · json-canvas · defuddle (kepano)", enabledByDefault: true, removeGlobs: []string{"skills/kepano-*"}, category: "skills",
			pedagogy: Pedagogy{
				Why:     "Cinq skills kepano : frontmatter, wikilinks, callouts, fichiers .base et .canvas — format canonique de la doc ulk.",
				Unlocks: "Agents shuri (01), friday (09), lovecraft (47) : specs et todo au format Obsidian.",
				Without: "La doc projet perd son format canonique : pas de wikilinks, de Bases ni de Kanban Obsidian.",
			}},
		communitySubdir: "kepano",
		skillPrefix:     "kepano-",
	},
	&SkillModule{
		base: base{key: "nothing-design", flag: "--with-nothing-design", label: "nothing-design", description: "skill Nothing design system (dominikmartn, MIT)", removeGlobs: []string{"skills/nothing-*"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Skill du design system Nothing : esthétique monochrome, grille à points, typographie technique.",
				Unlocks: "Style Nothing à la demande explicite pour stark (58) et agathe (60).",
				Without: "Pas de design language Nothing prêt à l'emploi pour les agents design.",
			}},
		communitySubdir: "nothing",
		skillPrefix:     "nothing-",
	},

	// --- Hook modules ---
	&HookModule{
		base: base{key: "rtk-hook", flag: "--with-rtk-hook", label: "rtk-hook", description: "compression outputs verbose via rtk-compress.sh — −60 à −90% tokens", enabledByDefault: true, category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Hook qui compresse la sortie des commandes verbeuses via rtk : -60 à -90% de tokens.",
				Unlocks: "Compression transparente des outputs Bash pour tous les agents.",
				Without: "Les sorties de git, npm test et logs CI consomment du contexte plein tarif.",
			}},
		scriptSrc: "rtk-compress.sh",
		configSrc: "rtk.json",
	},
	&HookModule{
		base: base{key: "memory-loop", flag: "--with-memory-loop", label: "memory-loop", description: "hooks mémoire inter-sessions (godspeed · 2b3 · lovecraft)", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Hooks de mémoire inter-sessions : capture, distribution et remontée du vault de connaissances.",
				Unlocks: "Boucle mémoire de lovecraft (47), invoquée par godspeed (00) et 2b3 (08).",
				Without: "La mémoire ne circule pas entre sessions : chaque session repart sans acquis du passé.",
			}},
		configSrc: "memory-loop.json",
	},
	&HookModule{
		base: base{key: "auto-dream", flag: "--with-auto-dream", label: "auto-dream", description: "cycle de consolidation mémoire REM-style (24h + 5 sessions → merge doublons, normalise horodatages, archive obsolètes, reconstruit MOC) — voir _shared/auto-dream-protocol.md", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Cycle de consolidation mémoire REM-style : fusionne les doublons, archive l'obsolète, reconstruit le MOC.",
				Unlocks: "lovecraft memory dream en arrière-plan après 24h et 5 sessions.",
				Without: "Le vault accumule doublons et contradictions : Claude lit du contenu périmé.",
			}},
		scriptSrc: "auto-dream.sh",
		configSrc: "auto-dream.json",
	},
	&HookModule{
		base: base{key: "xavier-hook", flag: "--with-xavier-hook", label: "xavier-hook", description: "vérification contexte SessionStart, 0 tokens Claude", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Hook SessionStart qui vérifie le contexte de travail (projet, comptes, machine) sans coût de tokens.",
				Unlocks: "Carte de contexte de l'agent xavier (57) injectée au démarrage.",
				Without: "Risque de travailler sur le mauvais projet ou avec le mauvais compte sans s'en rendre compte.",
			}},
		configSrc: "xavier-session-check.json",
	},
	&HookModule{
		base: base{key: "handoff-hook", flag: "--with-handoff-hook", label: "handoff-hook", description: "snapshot session→session (Stop: rappel /ulk:handoff · SessionStart: affiche HANDOFF.md si < 7j)", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Réduit le re-onboarding de 5-15K tokens : HANDOFF.md lu en démarrage remplace la relecture de la dernière conversation.",
				Unlocks: "Skill /ulk:handoff (default/--quick/--read) + hooks Stop/SessionStart bash 0 token.",
				Without: "Re-onboarding partiel coûteux sur chaque session reprise après une pause.",
			}},
		scriptSrc: "handoff.sh",
		configSrc: "handoff.json",
	},
	&HookModule{
		base: base{key: "agent-bootstrap", flag: "--with-agent-bootstrap", label: "agent-bootstrap", description: "forcing-function SessionStart (opt-in) : mini-carte pivots + règle 'vérifie un agent pertinent avant de répondre' + Red Flags, 0 tokens Claude", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Pousse à vérifier l'agent pertinent avant de répondre (ulk est sinon 100 % invocation manuelle).",
				Unlocks: "Mini-carte BORNÉE des pivots + Red Flags au démarrage. Pur shell, 0 token.",
				Without: "L'agent pertinent n'est utilisé que si l'utilisateur tape son nom — le bon outil est souvent oublié.",
			}},
		scriptSrc: "agent-bootstrap.sh",
		configSrc: "agent-bootstrap.json",
	},
	&NoopModule{
		base: base{key: "auto-skill-review", flag: "--with-auto-skill-review", label: "auto-skill-review", description: "génération auto de skills depuis docs/_memory/ (mode review — patterns → ~/.claude/skills/_pending/)", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Capitalise les patterns récurrents de docs/_memory/ en skills réutilisables (TF-IDF + haiku, seuil 0.75).",
				Unlocks: "Phase D4.5 Auto Dream : lovecraft skill list|show|demote|promote|accept|freeze.",
				Without: "Vault _memory/ grossit sans capitaliser : chaque session relit les mêmes patterns au lieu de les invoquer.",
			}},
	},
	&HookModule{
		base: base{key: "cli-telemetry", flag: "--with-cli-telemetry", label: "cli-telemetry", description: "hook analytics usage CLI → ./tools/cli-report.sh", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Hook qui journalise l'usage des CLI pour mesurer quels outils sont réellement utilisés.",
				Unlocks: "Rapport d'usage via ./framework/tools/cli-report.sh.",
				Without: "Aucune donnée sur les CLI utiles ou inutiles : décisions d'outillage à l'aveugle.",
			}},
		scriptSrc: "log-cli-usage.sh",
		configSrc: "cli-telemetry.json",
	},
	&HookModule{
		base: base{key: "accountability", flag: "--with-accountability", label: "accountability", description: "audit trail mutations (Edit/Write/Bash) + read coverage ratio (Read) → .ulk-reports/{accountability,read-coverage}.jsonl", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Audit trail des mutations agents (Edit, Write, Bash) et du ratio de doc lue, dans .ulk-reports.",
				Unlocks: "Base factuelle pour picsou (56), gandalf (34), sargeras (45) et ed209 (52).",
				Without: "Pas de trace des écritures agents : audit et corrélation de coûts impossibles.",
			}},
		scriptSrc: "log-accountability.sh",
		configSrc: "accountability.json",
	},
	&HookModule{
		base: base{key: "context-mode", flag: "--with-context-mode", label: "context-mode", description: "stocke outputs >2000 tokens dans SQLite, retourne un pointeur compact (économie -$8 à -$24/mois)", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Stocke les outputs de plus de 2000 tokens dans SQLite et renvoie un pointeur compact à la place.",
				Unlocks: "Skill /context-mode (query, list, stats, purge) — économie -$8 à -$24/mois.",
				Without: "Les gros outputs Bash et MCP saturent le contexte au prix fort.",
			}},
		scriptSrc: "context-mode.sh",
		configSrc: "context-mode.json",
	},
	&HookModule{
		base: base{key: "refusal-scope", flag: "--with-refusal-scope", label: "refusal-scope", description: "hook PreToolUse : refuses: + permissions: frontmatter enforcer", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Hook PreToolUse qui fait respecter les champs refuses: et permissions: déclarés dans le frontmatter des agents.",
				Unlocks: "Sandbox d'écriture stricte pour les agents à périmètre limité (ex. auto-dream).",
				Without: "Un agent peut sortir de son périmètre déclaré et écrire là où il ne devrait pas.",
			}},
		scriptSrc: "refusal-scope.sh",
		configSrc: "refusal-scope.json",
	},
	&HookModule{
		base: base{key: "sentinel", flag: "--with-sentinel", label: "sentinel", description: "cascade xavier+ed209 pre-push, picsou+ed209 pre-deploy", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Hook qui enchaîne des audits avant les actions risquées : xavier+ed209 au push, picsou+ed209 au déploiement.",
				Unlocks: "Garde-fou automatique avant push et déploiement, journalisé dans .ulk-reports.",
				Without: "Push et déploiement partent sans contrôle de sécurité ni de coût en amont.",
			}},
		scriptSrc: "sentinel.sh",
		configSrc: "sentinel.json",
	},
	&HookModule{
		base: base{key: "review-gate", flag: "--with-review-gate", label: "review-gate", description: "filet Stop : rappelle /code-review + /simplify si code changé sans review récente", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Rappelle /code-review + /simplify à l'arrêt de session si un fichier non-doc a changé sans review récente.",
				Unlocks: "Enforcement hors-agent (0 token) qui comble l'édition ad-hoc hors workflow.",
				Without: "Une édition ad-hoc hors des workflows task-runner/2b3 peut committer sans revue.",
			}},
		scriptSrc: "review-gate.sh",
		configSrc: "review-gate.json",
	},
	&HookModule{
		base: base{key: "worktree-guard", flag: "--with-worktree-guard", label: "worktree-guard", description: "détecte les sessions Claude concurrentes sur un même working tree → recommande un worktree (#228)", category: "hooks",
			pedagogy: Pedagogy{
				Why:     "Deux sessions Claude sur le même working tree se marchent dessus : checkout concurrent, add croisé, hooks écrasés.",
				Unlocks: "Avertissement SessionStart : recommande `ulk wt new` si une autre session est active.",
				Without: "Les collisions entre sessions ne sont détectées qu'après coup, au diff ou au commit cassé.",
			}},
		scriptSrc: "worktree-guard.sh",
		configSrc: "worktree-guard.json",
	},

	// --- Optional skills (continued) ---
	&SkillModule{
		base: base{key: "cwb-app-icon", flag: "--with-cwb-app-icon", label: "cwb-app-icon", description: "AppIcon natif iOS/macOS via SnapAI (~$0.04, requiert clé OpenAI)", removeGlobs: []string{"skills/cwb-app-icon"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Génère une icône d'app native (iOS, macOS, watchOS) par IA via SnapAI, dont le format Liquid Glass iOS 26.",
				Unlocks: "Skill /cwb-app-icon pour les projets Swift natifs (isaac, 27).",
				Without: "Création manuelle de l'AppIcon.appiconset, taille par taille.",
			}},
		communitySubdir: "cwb-app-icon",
		skillPrefix:     "cwb-app-icon",
	},
	&SkillModule{
		base: base{key: "hue", flag: "--with-hue-skill", label: "hue", description: "génère un design system complet à partir d'une marque, URL ou codebase", removeGlobs: []string{"skills/hue"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Génère un design language complet (tokens, composants, previews) depuis une marque, une URL ou une codebase.",
				Unlocks: "Skill /hue, moteur de génération de l'agent stark (58).",
				Without: "Stark ne peut pas générer de design system : pas de pipeline marque → tokens.",
			}},
		communitySubdir: "hue",
		skillPrefix:     "hue",
	},
	&SkillModule{
		base: base{key: "caveman", flag: "--with-caveman-skill", label: "caveman-compress", description: "compression CLAUDE.md -46% tokens (MIT)", removeGlobs: []string{"skills/caveman-compress"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Compresse les fichiers de mémoire (CLAUDE.md, specs) en prose dense : -46% de tokens d'entrée.",
				Unlocks: "Skill /caveman-compress pour alléger un CLAUDE.md bloaté (plus de 4000 tokens).",
				Without: "Un CLAUDE.md volumineux consomme du contexte à chaque session sans gain.",
			}},
		communitySubdir: "caveman/caveman-compress",
		skillPrefix:     "caveman-compress",
	},
	&SkillModule{
		base: base{key: "caveman-output", flag: "--with-caveman-output-skill", label: "caveman-output", description: "/caveman mode output télégraphique, -79% tokens rapports agents", removeGlobs: []string{"skills/caveman-output"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Mode de sortie télégraphique : rapports de phase compacts, -79% de tokens de sortie sur les agents.",
				Unlocks: "Skill /caveman pour les rapports de 2b3 (08) et ci-guard (54).",
				Without: "Les rapports d'agents restent verbeux : -18 à -24% de tokens de session perdus.",
			}},
		communitySubdir: "caveman/caveman-output",
		skillPrefix:     "caveman-output",
	},
	&SkillModule{
		base: base{key: "session-defaults", flag: "--with-session-defaults", label: "session-defaults", description: "/session-defaults — écrit CLAUDE_CODE_DISABLE_1M_CONTEXT=1 + CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80 dans settings.json", removeGlobs: []string{"skills/session-defaults"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Désactive le contexte 1M Opus 4.7 (force 200K) et fixe le compact à 80% : cache plus stable, sessions moins coûteuses.",
				Unlocks: "Skill /session-defaults idempotente pour configurer les env vars token-economy en un run.",
				Without: "Opus 4.7 utilise 1M de contexte par défaut : cache prefix plus large, compact auto tardif, sessions plus chères.",
			}},
		communitySubdir: "session-defaults",
		skillPrefix:     "session-defaults",
	},
	&ExternalModule{
		base: base{key: "caveman-shrink", flag: "--with-caveman-shrink", label: "caveman-shrink", description: "MCP stdio proxy — compresse tools/list descriptions (-60% cache write, MIT)", category: "tools",
			pedagogy: Pedagogy{
				Why:     "Proxy MCP stdio qui compresse les descriptions de tools/list : -60% sur le poste cache write.",
				Unlocks: "Wrapping des serveurs MCP sans CLI native (Figma, etc.).",
				Without: "Les descriptions MCP verbeuses gonflent le coût de cache write (-3 à -7% de budget perdu).",
			}},
		dep:     "npm",
		runCmd:  []string{"sh", "-c", "if command -v caveman-shrink >/dev/null 2>&1; then echo \"caveman-shrink déjà présent : $(caveman-shrink --version 2>/dev/null || echo installed)\"; exit 0; fi; npm install -g caveman-shrink"},
		message: "npm requis : brew install node. Wrap manuel des serveurs MCP : ./framework/tools/caveman-shrink-wrap.sh apply — voir docs/research/spike-caveman-shrink.md.",
	},
	&RulesModule{
		base: base{key: "engineering-rules", flag: "--with-engineering-rules", label: "engineering-rules", description: "5 livres fondamentaux en règles MUST/SHOULD (Clean Code, Clean Arch, DDD Distilled, Pragmatic Programmer, Release It!) — path-scoped framework/agents/**+packages/**", removeGlobs: []string{"rules/books"}, category: "rules",
			pedagogy: Pedagogy{
				Why:     "5 livres fondamentaux (ciembor, MIT) en règles MUST/SHOULD — variante mini, path-scoped agents+packages.",
				Unlocks: "Rules ~/.claude/rules/books/ — chargées auto sur framework/agents/**.",
				Without: "Pas de référentiel qualité structuré — Clean Code/DDD non enforced.",
			}},
		srcSubdir: "books",
		dstSubdir: "books",
	},
	&SkillModule{
		base: base{key: "tech-debt-audit", flag: "--with-tech-debt-skill", label: "tech-debt-audit", description: "/tech-debt-audit (ksimback, MIT) — audit de dette technique cité file:line → TECH_DEBT_AUDIT.md", removeGlobs: []string{"skills/tech-debt-audit"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Audit de dette technique sur 9 dimensions, chaque finding cité en file:line, vers TECH_DEBT_AUDIT.md.",
				Unlocks: "Skill /tech-debt-audit, complémentaire à sargeras (45) et ed209 (52).",
				Without: "La dette technique n'est ni cartographiée ni suivie dans le temps.",
			}},
		communitySubdir: "tech-debt-audit",
		skillPrefix:     "tech-debt-audit",
	},
	&SkillModule{
		base: base{key: "ai-adoption", flag: "--with-ai-adoption-skill", label: "ai-adoption", description: "/ai-adoption (ulk, MIT; methodo loupe) - mesure l'authorship IA depuis les signaux de commit, deck via visual-explainer", removeGlobs: []string{"skills/ai-adoption"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Mesure la part de code ecrit avec IA depuis les signaux de commit (trailers, footers, bots), en local.",
				Unlocks: "Skill /ai-adoption ; deck via visual-explainer, metriques obiwan (61)/picsou (56).",
				Without: "Pas de mesure d'adoption IA : la part humain/IA et sa tendance restent invisibles.",
			}},
		communitySubdir: "ai-adoption",
		skillPrefix:     "ai-adoption",
	},
	&SkillModule{
		base: base{key: "logo-generator", flag: "--with-logo-generator-skill", label: "logo-generator", description: "génère logos SVG+PNG via Gemini API (~$0.01-0.05, requiert GEMINI_API_KEY)", removeGlobs: []string{"skills/logo-generator"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Génère des logos SVG et PNG via l'API Gemini, avec showcase multi-fonds (requiert GEMINI_API_KEY).",
				Unlocks: "Skill /logo-generator, invoquée par l'agent stark (58).",
				Without: "Pas de génération de logo : la création d'identité visuelle reste manuelle.",
			}},
		communitySubdir: "logo-generator",
		skillPrefix:     "logo-generator",
	},
	&SkillModule{
		base: base{key: "web-design-guidelines", flag: "--with-web-design-skill", label: "web-design-guidelines", description: "/web-design-guidelines (vercel-labs, MIT) — review UI code (a11y, focus, semantics) contre les Vercel Web Interface Guidelines", removeGlobs: []string{"skills/web-design-guidelines"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Relit le code UI contre les Vercel Web Interface Guidelines : accessibilité, focus, sémantique, copy.",
				Unlocks: "Skill /web-design-guidelines, complément code-level de visual-auditor (03) et agathe (60).",
				Without: "Le code UI n'est pas relu contre un référentiel a11y et sémantique avant le visuel.",
			}},
		communitySubdir: "web-design-guidelines",
		skillPrefix:     "web-design-guidelines",
	},
	&SkillModule{
		base: base{key: "ux-movement-design", flag: "--with-ux-movement-skill", label: "ux-movement-design", description: "ux-movement-design (rogertinch, MIT) — UX advisor sur le corpus UX Movement (319 articles, Anthony Hobday, 2020–2026) : diagnostic + pattern + tradeoff", removeGlobs: []string{"skills/ux-movement-design"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Conseiller UX adossé au corpus UX Movement (319 articles) : diagnostic, mécanisme, pattern, tradeoff.",
				Unlocks: "Corpus UX pour agathe (60), stark (58), khadgar (02) et brique.",
				Without: "Les agents design conseillent sans corpus UX de référence structuré.",
			}},
		communitySubdir: "rogertinch/ux-movement-design",
		skillPrefix:     "ux-movement-design",
	},
	&SkillModule{
		base: base{key: "laws-of-ux-design", flag: "--with-laws-of-ux-skill", label: "laws-of-ux-design", description: "laws-of-ux-design (rogertinch, MIT) — audit UI contre les 30 Laws of UX (lawsofux.com) : violations + severity + fixes actionnables", removeGlobs: []string{"skills/laws-of-ux-design"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Audite une UI contre les 30 Laws of UX : violations, sévérité, correctifs actionnables.",
				Unlocks: "Référentiel UX pour visual-auditor (03), frodo (62) et agathe (60).",
				Without: "Pas de grille des Laws of UX pour structurer un audit d'interface.",
			}},
		communitySubdir: "rogertinch/laws-of-ux-design",
		skillPrefix:     "laws-of-ux-design",
	},
	&SkillModule{
		base: base{key: "lang-game-design", flag: "--with-lang-game-skill", label: "lang-game-design", description: "lang-game-design (rogertinch, MIT) — consultant game design tabletop sur les 28 tenets d'Eric M. Lang (factions, victory conditions, asymétrie)", removeGlobs: []string{"skills/lang-game-design"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Consultant game design tabletop sur les 28 tenets d'Eric M. Lang : factions, conditions de victoire, asymétrie.",
				Unlocks: "Skill de game design disponible si un projet ulk dérive vers le jeu de plateau.",
				Without: "Pas de corpus de game design tabletop si un projet en a besoin.",
			}},
		communitySubdir: "rogertinch/lang-game-design",
		skillPrefix:     "lang-game-design",
	},
	&SkillModule{
		base: base{key: "token-efficient", flag: "--with-token-efficient-skill", label: "token-efficient", description: "Universal CLAUDE.md drop-in (drona23, MIT) — cuts Claude output tokens by ~63%, no code changes", removeGlobs: []string{"skills/token-efficient"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Drop-in CLAUDE.md de drona23 : impose un contrat de sortie strict (-63% tokens) sans modifier le code.",
				Unlocks: "Skill /token-efficient comme référence à merger dans le CLAUDE.md projet ou user-global.",
				Without: "Sessions verbeuses : préambules, recaps, hedging non maîtrisés alourdissent chaque réponse.",
			}},
		communitySubdir: "token-efficient",
		skillPrefix:     "token-efficient",
	},
	&SkillModule{
		base: base{key: "best-practice", flag: "--with-best-practice-skill", label: "best-practice", description: "Claude Code best-practice reference (shanraisshan) — prompts, decomposition, context, hooks, plugins, MCP", removeGlobs: []string{"skills/best-practice"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Recueil de bonnes pratiques Claude Code en production : prompts, découpage, contexte, hooks, plugins, MCP.",
				Unlocks: "Référence à citer pendant l'onboarding et la conception de workflows agentiques.",
				Without: "Les bons réflexes Claude Code se perdent entre deux missions, l'onboarding part de zéro.",
			}},
		communitySubdir: "best-practice",
		skillPrefix:     "best-practice",
	},
	&SkillModule{
		base: base{key: "claude-seo", flag: "--with-claude-seo-skill", label: "claude-seo", description: "/claude-seo (AgriciDaniel, MIT) — universal SEO + GEO audit (technical, on-page, AI engines, GSC/GA4)", removeGlobs: []string{"skills/claude-seo"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Audit SEO + GEO universel : technique, contenu, optimisation moteurs IA, suivi GSC/GA4.",
				Unlocks: "Skill /claude-seo, complément ad-hoc à l'agent seo-auditor (32) pour les audits one-shot.",
				Without: "Pas d'outil SEO/GEO en main pour les passes rapides : seo-auditor reste seul, plus lourd à invoquer.",
			}},
		communitySubdir: "claude-seo",
		skillPrefix:     "claude-seo",
	},
	&SkillModule{
		base: base{key: "claude-health", flag: "--with-claude-health-skill", label: "claude-health", description: "/health (tw93, MIT) — six-layer Claude Code config audit (permissions, hooks, MCP, skills, agents, settings)", removeGlobs: []string{"skills/claude-health"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Audite la config Claude Code en six couches : permissions, hooks, MCP, skills, agents, settings.",
				Unlocks: "Skill /health, complément config-level à gandalf (34) et /context-audit (runtime).",
				Without: "Les bugs de câblage (hook silencieux, MCP 401, skill jamais matchée) restent invisibles avant production.",
			}},
		communitySubdir: "claude-health",
		skillPrefix:     "claude-health",
	},
	&SkillModule{
		base: base{key: "understand-anything", flag: "--with-understand-anything-skill", label: "understand-anything", description: "/understand-anything (Lum1104, MIT) — turn any codebase into an interactive knowledge graph (multi-client)", removeGlobs: []string{"skills/understand-anything"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Graphe de connaissances interactif d'une codebase : modules, types, hot paths, cold corners.",
				Unlocks: "Skill /understand-anything pour onboarding ; complément à code-review-graph (review).",
				Without: "L'onboarding sur un repo inconnu repose sur la lecture séquentielle, plus longue et plus chère.",
			}},
		communitySubdir: "understand-anything",
		skillPrefix:     "understand-anything",
	},
	&SkillModule{
		base: base{key: "jeffallan-skills", flag: "--with-jeffallan-skills", label: "jeffallan-skills", description: "Catalog reference for Jeffallan/claude-skills (66 full-stack skills, MIT) — cherry-pick only, do NOT install all", removeGlobs: []string{"skills/jeffallan-skills"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Référence catalogue du bundle Jeffallan (66 skills full-stack) — sert à piocher 2-3 skills ciblées par projet.",
				Unlocks: "Découverte structurée des skills upstream avec routage vers agents ulk équivalents.",
				Without: "Risque d'auto-installer 66 skills d'un coup → bloat skill index + collisions avec les 87 agents ulk.",
			}},
		communitySubdir: "jeffallan-skills",
		skillPrefix:     "jeffallan-skills",
	},
	&SkillModule{
		base: base{key: "visual-explainer", flag: "--with-visual-explainer-skill", label: "visual-explainer", description: "visual-explainer (nicobailon, MIT) — transforme la sortie terminale en pages HTML self-contained (diagrammes Mermaid + slides + diff/plan reviews + tables + recaps)", removeGlobs: []string{"skills/visual-explainer"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Rend en HTML stylé ce qui finirait en ASCII illisible : diagrammes, plans, diff reviews, slides, tables.",
				Unlocks: "Commandes /visual-explainer:* pour shuri (01), strange (16), obiwan (61), 2b3 (08).",
				Without: "Les diagrammes et tables > 3 colonnes restent en ASCII : illisibles dès qu'on dépasse la trame.",
			}},
		communitySubdir: "visual-explainer",
		skillPrefix:     "visual-explainer",
	},
	&SkillModule{
		base: base{key: "ehmo-web-platform", flag: "--with-ehmo-web-skill", label: "web-platform-guidelines", description: "web-platform-guidelines (ehmo, MIT) — référentiel design web + WCAG 2.2 (70+ règles, 11 catégories) ; renommée de web-design-guidelines pour éviter la collision avec la skill vercel-labs", removeGlobs: []string{"skills/web-platform-guidelines"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Référentiel design web framework-agnostique (WCAG 2.2, MDN, web.dev) : a11y, responsive, sémantique, perf, dark mode.",
				Unlocks: "Skill web-platform-guidelines pour agathe (60), stark (58), brique, khadgar (02).",
				Without: "Pas de référentiel design web côté ehmo ; seule la review de code vercel-labs (/web-design-guidelines) reste disponible.",
			}},
		communitySubdir: "ehmo-web-platform/web-platform-guidelines",
		skillPrefix:     "web-platform-guidelines",
	},

	// --- External tools ---
	&ExternalModule{
		base: base{key: "curl-md", flag: "--with-curl-md", label: "curl.md", description: "URL → Markdown pour agents (wevm, MIT) — premier réflexe consultation/extraction web, remplace WebFetch + defuddle (required)", enabledByDefault: true, category: "tools",
			pedagogy: Pedagogy{
				Why:     "Convertit une URL en Markdown propre, optimisé pour les agents : premier réflexe de consultation web.",
				Unlocks: "Remplace WebFetch pour tout agent qui lit, cite ou indexe une page web.",
				Without: "La lecture web passe par WebFetch, de qualité moindre et plus coûteux en tokens.",
			}},
		dep: "npm",
		// Install via npm (intégrité du registre) plutôt que `curl … | bash` sans checksum (CWE-494).
		runCmd:  []string{"sh", "-c", "if command -v curl.md >/dev/null 2>&1; then echo \"curl.md déjà présent : $(curl.md --version 2>/dev/null || echo installed)\"; exit 0; fi; npm install -g curl.md"},
		message: "npm requis (installé avec Node). Alternative : bun add -g curl.md. Service gratuit sans API key — voir _shared/curl-md-protocol.md.",
	},
	&ExternalModule{
		base: base{key: "shot-scraper", flag: "--with-shot-scraper", label: "shot-scraper", description: "captures web headless (screenshots, JS, accessibilité) — remplace mcp__chrome-devtools__* (required)", enabledByDefault: true, category: "tools",
			pedagogy: Pedagogy{
				Why:     "Captures web headless one-shot : screenshots, PDF, arbre d'accessibilité, authentification interactive.",
				Unlocks: "Audit visuel et a11y pour visual-auditor (03), khadgar (02), seo-auditor (32).",
				Without: "Pas de capture web : audit visuel et accessibilité sans preuve rendue.",
			}},
		dep:             "pip3",
		runCmd:          []string{"sh", "-c", "pip3 install shot-scraper && shot-scraper install; BIN=$(python3 -c \"import sysconfig; print(sysconfig.get_path('scripts','posix_user'))\" 2>/dev/null)/shot-scraper; if [ -f \"$BIN\" ] && ! command -v shot-scraper >/dev/null 2>&1; then mkdir -p \"$HOME/.local/bin\" && ln -sf \"$BIN\" \"$HOME/.local/bin/shot-scraper\"; fi"},
		message:         "pip3 requis : brew install python3 (macOS) · apt install python3-pip (Linux)",
		skipIfInstalled: "shot-scraper",
	},
	&ExternalModule{
		base: base{key: "mini-browser", flag: "--with-mini-browser", label: "mini-browser", description: "mb CLI navigateur Unix pour agents (runablehq, MIT) — observe/act loop, fill heuristique, recording, audit (required, primaire)", enabledByDefault: true, category: "tools",
			pedagogy: Pedagogy{
				Why:     "CLI navigateur Unix pour les interactions stateful : login, formulaires, parcours multi-étapes, recording.",
				Unlocks: "Navigateur primaire de visual-auditor (03), khadgar (02), seo-auditor (32), brique.",
				Without: "Aucun outil pour tester un parcours stateful : login et formulaires hors de portée des agents.",
			}},
		dep:             "npm",
		runCmd:          []string{"sh", "-c", "if command -v mb >/dev/null 2>&1; then echo \"mb déjà présent\"; exit 0; fi; npm install -g @runablehq/mini-browser && mb --help >/dev/null 2>&1 && echo \"mb installed — lancer 'mb-start-chrome' une fois pour démarrer la session CDP\""},
		message:         "npm requis : brew install node. Après install, lancer 'mb-start-chrome' une fois (lance Chrome avec --remote-debugging-port=9222). Voir _shared/mini-browser-protocol.md.",
		skipIfInstalled: "mb",
	},
	&ExternalModule{
		base: base{key: "obscura", flag: "--with-obscura", label: "obscura", description: "headless browser Rust — scraping JS, multi-URL parallèle, CDP (required, coexiste avec shot-scraper)", category: "tools",
			pedagogy: Pedagogy{
				Why:     "Navigateur headless en Rust, léger : scraping de pages JS-rendered, eval JS, multi-URL parallèle, serveur CDP.",
				Unlocks: "Scraping de données rapide pour visual-auditor (03), khadgar (02), seo-auditor (32).",
				Without: "Le scraping multi-URL et JS-rendered passe par des outils plus lourds et plus lents.",
			}},
		dep:             "curl",
		runCmd:          []string{"sh", "-c", "OS=$(uname -s); ARCH=$(uname -m); case \"$OS-$ARCH\" in Darwin-arm64) ASSET=obscura-aarch64-macos.tar.gz ;; Darwin-x86_64) ASSET=obscura-x86_64-macos.tar.gz ;; Linux-x86_64) ASSET=obscura-x86_64-linux.tar.gz ;; *) echo \"obscura: plateforme non supportée ($OS-$ARCH) — fallback cargo\" >&2; cargo install --git https://github.com/h4ckf0r0day/obscura && exit 0 ;; esac; mkdir -p \"$HOME/.local/bin\"; curl -fsSL -o /tmp/obscura.tar.gz \"https://github.com/h4ckf0r0day/obscura/releases/latest/download/$ASSET\" && tar -xzf /tmp/obscura.tar.gz -C /tmp && mv /tmp/obscura \"$HOME/.local/bin/obscura\" && chmod +x \"$HOME/.local/bin/obscura\" && rm -f /tmp/obscura.tar.gz"},
		message:         "curl requis (préinstallé sur macOS/Linux). Fallback : cargo install --git https://github.com/h4ckf0r0day/obscura (Rust 1.75+).",
		skipIfInstalled: "obscura",
	},
	&ExternalModule{
		base: base{key: "faru", flag: "--with-faru", label: "faru", description: "kanban git-natif agent-first (fluado/faru, MIT) — mode par défaut ulk depuis 2026-05-18, une spec = un dossier = un CARD.md (opt-out : --without-faru)", enabledByDefault: true, category: "tools",
			pedagogy: Pedagogy{
				Why:     "Kanban git-natif agent-first : une spec = un dossier = un CARD.md, mode documentaire par défaut d'ulk.",
				Unlocks: "Backlog et dispatch vers agents pour bruce (25), shuri (01), task-runner (04).",
				Without: "Les cartes restent de simples fichiers plats, sans board ni dispatch agent.",
			}},
		dep:             "npm",
		runCmd:          []string{"sh", "-c", "if command -v faru >/dev/null 2>&1; then echo \"faru déjà présent\"; exit 0; fi; npm install -g github:fluado/faru 2>/dev/null && faru --version 2>/dev/null && echo \"faru installé\" || echo \"faru npm install échoué (non bloquant) — les cartes fonctionnent comme fichiers plats. Réessayer manuellement : npm install -g github:fluado/faru\""},
		message:         "npm requis : brew install node. faru reste utilisable sans CLI (les CARD.md sont de simples fichiers Markdown). Voir _shared/faru-protocol.md.",
		skipIfInstalled: "faru",
	},
	&ExternalModule{
		base: base{key: "kami", flag: "--with-kami-skill", label: "kami", description: "documents pro (One-Pager, Long Doc, Slides…) via npx skills", category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Met en page des documents pro : one-pager, white paper, lettre, portfolio, CV, slides, landing page.",
				Unlocks: "Skill kami pour les livrables de shuri (01), obiwan (61) et tony (50).",
				Without: "Pas de générateur de documents mis en page : livrables produits à la main.",
			}},
		dep:     "npx",
		runCmd:  []string{"npx", "skills", "add", "tw93/kami", "-a", "claude-code", "-g", "-y"},
		message: "npx requis : brew install node",
	},
	&ExternalModule{
		base: base{key: "code-graph", flag: "--with-code-graph", label: "code-graph", description: "Code Review Graph MCP (Python 3.10+, Tree-sitter, SQLite)", experimental: true, category: "tools",
			pedagogy: Pedagogy{
				Why:     "Indexe la codebase en graphe AST (Tree-sitter, SQLite) pour naviguer le code sans lire les fichiers entiers.",
				Unlocks: "Audits ciblés pour code-graph (agent), sargeras (45) et ed209 (52) — gain -8x en moyenne.",
				Without: "Les audits lisent les fichiers complets : jusqu'à 8x plus de tokens sur un monorepo.",
			}},
		msgOnly: true,
		message: "pip install code-review-graph && code-review-graph index .",
	},
	&ExternalModule{
		base: base{key: "claude-hud", flag: "--with-claude-hud", label: "claude-hud", description: "Claude Code HUD plugin (jarrodwatts, MIT) — real-time context/tools/agents/todos progress display", category: "tools",
			pedagogy: Pedagogy{
				Why:     "HUD temps réel d'une session Claude Code : contexte, outils actifs, agents en cours, progression todo.",
				Unlocks: "Visibilité du remplissage de contexte → meilleur réflexe /compact /clear (Règle 4).",
				Without: "Le contexte se remplit silencieusement jusqu'à la dérive — détection tardive.",
			}},
		msgOnly: true,
		message: "Voir https://github.com/jarrodwatts/claude-hud — installation via plugin marketplace Claude Code. Complémentaire au statusline ulk (--with-statusline).",
	},
	&ExternalModule{
		base: base{key: "claude-subconscious", flag: "--with-claude-subconscious", label: "claude-subconscious", description: "Persistent cross-session memory plugin (letta-ai) — experimental subconscious for Claude Code", category: "tools",
			pedagogy: Pedagogy{
				Why:     "Mémoire persistante inter-sessions style 'subconscient' : conserve les décisions archi sans re-explication.",
				Unlocks: "Plugin claude-subconscious, complément à la memory loop ulk (lovecraft 47).",
				Without: "Chaque session redémarre du contexte zéro côté mémoire augmentée externe.",
			}},
		msgOnly: true,
		message: "Voir https://github.com/letta-ai/claude-subconscious — expérimental. Coexiste avec la memory loop ulk (--with-memory-loop) qui couvre déjà la persistance via docs/_memory/ + CLAUDE.md vault block.",
	},
	&ExternalModule{
		base: base{key: "codeburn", flag: "--with-codeburn", label: "codeburn", description: "TUI dashboard for AI coding token cost (AgentSeal, MIT) — Claude Code, Codex, Cursor cost observability", category: "tools",
			pedagogy: Pedagogy{
				Why:     "Dashboard TUI multi-client (Claude Code, Codex, Cursor) pour suivre où partent les tokens : tâche, projet, modèle.",
				Unlocks: "Visibilité 'fin de mois' du coût IA, complément à picsou (56) côté killswitch.",
				Without: "Les tokens consommés restent un trou noir : aucun rapport global multi-client.",
			}},
		msgOnly: true,
		message: "Voir https://github.com/AgentSeal/codeburn — installation typiquement via release binary ou go install. picsou (56) couvre déjà le killswitch et la corrélation coût/agent côté ulk.",
	},
	&ExternalModule{
		base: base{key: "claudoscope", flag: "--with-claudoscope", label: "claudoscope", description: "Native macOS dashboard for Claude Code sessions (cordwainersmith) — analytics, conversation history, project insights", category: "tools",
			pedagogy: Pedagogy{
				Why:     "App macOS native : dashboard temps réel des sessions Claude Code, historique des conversations, stats par projet.",
				Unlocks: "Vue d'ensemble inter-sessions, complément à claude-hud et au statusline ulk.",
				Without: "Le jonglage multi-projets en Claude Code reste invisible : pas de vue agrégée hors CLI.",
			}},
		msgOnly: true,
		message: "Voir https://github.com/cordwainersmith/Claudoscope — app macOS native (DMG ou brew). Sans équivalent sur Linux. Pour Linux : claude-hud (in-session) + statusline ulk (--with-statusline).",
	},
	&ExternalModule{
		base: base{key: "claude-replay", flag: "--with-claude-replay", label: "claude-replay", description: "Video-like HTML replay for Claude Code session transcripts (es617) — embeddable, self-contained", category: "tools",
			pedagogy: Pedagogy{
				Why:     "Convertit les transcripts de sessions Claude Code en lecteurs HTML autonomes (rejouer comme une vidéo).",
				Unlocks: "Partage et review rétrospective d'une session marathon pour la team ou un client.",
				Without: "Les transcripts restent dans .claude/state et ne peuvent être partagés que comme dumps bruts.",
			}},
		msgOnly: true,
		message: "Voir https://github.com/es617/claude-replay — typiquement npm install -g claude-replay puis claude-replay <session-id> > replay.html.",
	},
	&ExternalModule{
		base: base{key: "desktop-recorder", flag: "--with-desktop-recorder-skill", label: "desktop-recorder (macOS screencasts)", description: "screencasts macOS déterministes via deskagent (MobAI-App, MIT) — skill desktop-recorder + CLI natif ScreenCaptureKit/AXPress/OCR, pipeline explore→screenplay→record→export", category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Screencasts déterministes d'apps macOS/web via ScreenCaptureKit + AXPress + OCR. Screenplay.json versionnable.",
				Unlocks: "Screencasts macOS natifs — démos, walkthroughs, tutoriels. Scénariste hors Apple Silicon.",
				Without: "Pas de screencast macOS natif déterministe. Georges (71) produit des vidéos IA via le claude-code-video-toolkit.",
			}},
		dep:             "npx",
		runCmd:          []string{"sh", "-c", "npx skills add https://github.com/MobAI-App/desktop-recorder-skill --skill desktop-recorder -a claude-code -g -y; if [ \"$(uname -s)\" = \"Darwin\" ] && command -v brew >/dev/null 2>&1; then brew tap mobai-app/tap 2>/dev/null || true; brew install mobai-app/tap/deskagent 2>/dev/null && deskagent doctor 2>/dev/null || echo 'deskagent doctor : accordez les permissions Screen Recording + Accessibility dans Préférences Système, puis relancez deskagent doctor'; else echo 'deskagent : macOS 14+ Apple Silicon uniquement. Skill desktop-recorder installée — georges disponible en mode scénariste (screenplay.json sans enregistrement).'; fi"},
		message:         "npx requis : brew install node. deskagent : macOS 14+ Apple Silicon — brew tap mobai-app/tap && brew install mobai-app/tap/deskagent && deskagent doctor. Voir https://github.com/MobAI-App/desktop-recorder-skill.",
		skipIfInstalled: "deskagent",
	},

	// --- Dev workflow skills (from inbox Melvynx, absorbed + improved) ---
	&SkillModule{
		base: base{key: "oneshot", flag: "--with-oneshot-skill", label: "oneshot", description: "/oneshot (izo, MIT) — Explore→Code→Test→Ship ultra-rapide, absorbe commit+ultrathink", removeGlobs: []string{"skills/oneshot"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Workflow 4 phases sans bruit : Explore minimaliste, Code direct, Test ciblé, Ship optionnel (commit conventionnel).",
				Unlocks: "Skill /oneshot — idéale pour les features isolées et les bugfixes ponctuels.",
				Without: "Pas de scaffold de workflow court : les features simples suivent le même cycle lourd que les chantiers complexes.",
			}},
		communitySubdir: "oneshot",
		skillPrefix:     "oneshot",
	},
	&SkillModule{
		base: base{key: "prompt-creator", flag: "--with-prompt-creator-skill", label: "prompt-creator", description: "/prompt-creator (izo, MIT) — prompt engineering expert Claude/GPT avec interview de découverte Phase 0 (from grill-me)", removeGlobs: []string{"skills/prompt-creator"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Phase 0 discovery interview avant d'écrire : but, modèle, cas limites, format — plus de prompts sans contexte.",
				Unlocks: "Skill /prompt-creator — system prompts, few-shot, stress tests (Anthropic + OpenAI).",
				Without: "Les prompts sont écrits sans phase de découverte : résultats incohérents, itérations coûteuses.",
			}},
		communitySubdir: "prompt-creator",
		skillPrefix:     "prompt-creator",
	},
	&SkillModule{
		base: base{key: "merge", flag: "--with-merge-skill", label: "merge", description: "/merge (izo, MIT) — fusion intelligente de branches + Mode FIX pour les commentaires de review PR (absorbe fix-pr-comments)", removeGlobs: []string{"skills/merge"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "MERGE : résolution conflits contextuelle. FIX : fetch + implémentation commentaires PR non résolus.",
				Unlocks: "Skill /merge pour la gestion des PR : résolution conflits + réponse review en un workflow.",
				Without: "Pas de skill unifiée pour les conflits et les commentaires de review : deux flux séparés, risque d'oubli.",
			}},
		communitySubdir: "merge",
		skillPrefix:     "merge",
	},
	&SkillModule{
		base: base{key: "skill-manager", flag: "--with-skill-manager-skill", label: "skill-manager", description: "/skill-manager (izo, MIT) — authoring SKILL.md multi-platform + gestion AGENTS.md et .agents/rules/ (absorbe rules-manager)", removeGlobs: []string{"skills/skill-manager"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Outil unique pour créer des skills (CC/Codex/Cursor) et gérer les règles projet (AGENTS.md + .agents/rules/*.md).",
				Unlocks: "Skill /skill-manager — subcommands init, add <name>, optimize.",
				Without: "L'authoring de skills et de règles projet se fait sans guideline — conventions incohérentes, champs manquants.",
			}},
		communitySubdir: "skill-manager",
		skillPrefix:     "skill-manager",
	},
	&SkillModule{
		base: base{key: "environments-manager", flag: "--with-environments-manager-skill", label: "environments-manager", description: "/environments-manager (izo, MIT) — setup per-worktree pour Claude Code, Cursor, Codex ; scripts worktree-up/down/dev idempotents", removeGlobs: []string{"skills/environments-manager"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Configure un worktree frais en un run : env files, deps, DB isolée, scripts communs — identique sur tous les IDEs.",
				Unlocks: "Skill /environments-manager avec références Codex Local Environments + Worktrees.",
				Without: "Chaque développeur configure manuellement son worktree — setup non reproducible, risque de pollution de DB.",
			}},
		communitySubdir: "environments-manager",
		skillPrefix:     "environments-manager",
	},
	&SkillModule{
		base: base{key: "agents-managers", flag: "--with-agents-managers-skill", label: "agents-managers", description: "/agents-managers (izo, MIT) — guide expert création agents Claude Code avec conventions ulk (frontmatter, golden tests, politique modèle)", removeGlobs: []string{"skills/agents-managers"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Couvre la création d'agents (system prompts, outils, modèle), l'exécution background et les conventions ulk.",
				Unlocks: "Skill /agents-managers : durability, sunset_when, refuses, golden tests, numbering 80-99.",
				Without: "Les agents ulk sont créés sans guide : champs manquants, pas de golden test, mauvaise sélection de modèle.",
			}},
		communitySubdir: "agents-managers",
		skillPrefix:     "agents-managers",
	},
	&SkillModule{
		base: base{key: "nextjs-skills", flag: "--with-nextjs-skills", label: "nextjs-skills (bundle 4)", description: "bundle Next.js (izo, MIT) — 4 skills : nextjs-setup-project, nextjs-add-prisma-db, nextjs-setup-better-auth, create-vitejs-app", removeGlobs: []string{"skills/nextjs-setup-project", "skills/nextjs-add-prisma-db", "skills/nextjs-setup-better-auth", "skills/create-vitejs-app"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Bundle 4 skills couvrant le cycle complet Next.js 15 : scaffold → DB Prisma → auth Better Auth → app Vite.js.",
				Unlocks: "4 skills nextjs : setup-project, add-prisma-db, setup-better-auth, create-vitejs-app.",
				Without: "Le bootstrap d'une app Next.js se fait manuellement : TanStack Query, shadcn, Prisma, Better Auth, OTP non câblés.",
			}},
		communitySubdir: "nextjs",
		skillPrefix:     "",
	},

	&SkillModule{
		base: base{key: "playwright-qa", flag: "--with-playwright-qa-skill", label: "playwright-qa", description: "/playwright-qa (Shubham Sharma, MIT) — audit QA live : headed browser, vidéo+chapters, console, rapport HTML (distinct de l'agent e2e CI)", removeGlobs: []string{"skills/playwright-qa"}, category: "skills-opt",
			pedagogy: Pedagogy{
				Why:     "Audit QA live enregistré (vidéo+chapters) avec rapport HTML — pas des tests CI : session humain-lisible.",
				Unlocks: "Skill /playwright-qa ; complément de e2e (CI) et shot-scraper (captures one-shot).",
				Without: "Pas de workflow QA live enregistré : les audits se font manuellement, sans rapport auto.",
			}},
		communitySubdir: "playwright-qa",
		skillPrefix:     "playwright-qa",
	},

	// --- CLI bundles (install from cli-registry.json) ---
	&BundleModule{
		base: base{key: "cloud-clis", flag: "--with-cloud-clis", label: "cloud-clis", description: "aws · gcloud · doctl · railway · fly…", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI cloud : aws, gcloud, doctl, railway, fly pour piloter l'hébergement.",
				Unlocks: "Provisionnement et déploiement cloud pour les agents deploy et picsou (estimation coûts).",
				Without: "Les opérations cloud passent par les consoles web ou des MCP plus coûteux.",
			}},
		categories: []string{"cloud"},
	},
	&BundleModule{
		base: base{key: "database-clis", flag: "--with-database-clis", label: "database-clis", description: "neonctl · supabase · planetscale · redis-cli · psql…", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI base de données : neonctl, supabase, planetscale, redis-cli, psql.",
				Unlocks: "Branches Neon, requêtes SQL et migrations sans MCP base de données.",
				Without: "Les opérations base de données passent par un MCP, plus lourd en tokens.",
			}},
		categories: []string{"database"},
	},
	&BundleModule{
		base: base{key: "security-clis", flag: "--with-security-clis", label: "security-clis", description: "trivy · snyk · semgrep · gitleaks · trufflehog…", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI sécurité : trivy, snyk, semgrep, gitleaks, trufflehog pour scanner code et dépendances.",
				Unlocks: "Scans de vulnérabilités et de secrets pour l'agent ed209 (52).",
				Without: "ED-209 audite sans scanners outillés : détection de secrets et de CVE à la main.",
			}},
		categories: []string{"security"},
	},
	&BundleModule{
		base: base{key: "notif-clis", flag: "--with-notif-clis", label: "notif-clis", description: "resend · twilio · ntfy · slack-cli…", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI de notification : resend (email), twilio (SMS), ntfy, slack-cli.",
				Unlocks: "Envoi d'emails, SMS et notifications depuis les agents et les routines.",
				Without: "Aucun canal de notification outillé : envois manuels ou via API brute.",
			}},
		categories: []string{"notifications"},
	},
	&BundleModule{
		base: base{key: "container-clis", flag: "--with-container-clis", label: "container-clis", description: "docker · kubectl · helm · k9s · lazydocker", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI conteneurs : docker, kubectl, helm, k9s, lazydocker.",
				Unlocks: "Gestion de conteneurs et de stacks Kubernetes pour les agents deploy et VPS.",
				Without: "Pas d'outillage conteneurs : build, déploiement et debug Docker à la main.",
			}},
		categories: []string{"container"},
	},
	&BundleModule{
		base: base{key: "monitoring-clis", flag: "--with-monitoring-clis", label: "monitoring-clis", description: "vegeta · hyperfine · gping · mtr · sentry-cli", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI monitoring : vegeta (charge), hyperfine (bench), gping, mtr, sentry-cli.",
				Unlocks: "Tests de charge et de performance pour perf-auditor et les agents VPS.",
				Without: "Pas d'outils de charge ni de bench : l'audit de performance reste théorique.",
			}},
		categories: []string{"monitoring"},
	},
	&BundleModule{
		base: base{key: "ai-clis", flag: "--with-ai-clis", label: "ai-clis", description: "ollama · apfel · aider · llm · claude-code", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI IA : ollama et apfel (LLM local), aider, llm, claude-code.",
				Unlocks: "Micro-tâches LLM locales gratuites : classification, commit, extraction de tags.",
				Without: "Toute micro-tâche LLM consomme des tokens payants au lieu d'un modèle local.",
			}},
		categories: []string{"ai", "ai-agent", "llm-local"},
	},
	&BundleModule{
		base: base{key: "doc-clis", flag: "--with-doc-clis", label: "doc-clis", description: "mdbook · vale · markdownlint-cli2 · pandoc", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI documentation : mdbook, vale (style), markdownlint-cli2, pandoc (conversions).",
				Unlocks: "Lint, conversion et build de documentation pour shuri (01) et friday (09).",
				Without: "La doc n'est ni lintée ni convertie automatiquement entre formats.",
			}},
		categories: []string{"doc", "docs"},
	},
	&BundleModule{
		base: base{key: "data-clis", flag: "--with-data-clis", label: "data-clis", description: "jq · yq · csvkit · duckdb · visidata", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI data : jq (JSON), yq (YAML), csvkit, duckdb, visidata.",
				Unlocks: "Manipulation et requêtage de fichiers JSON, YAML, CSV par les agents.",
				Without: "Le traitement de données structurées passe par du code ad-hoc.",
			}},
		categories: []string{"data"},
	},
	&BundleModule{
		base: base{key: "design-clis", flag: "--with-design-clis", label: "design-clis", description: "imagemagick · ffmpeg · svgo · sharp-cli", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI design et média : imagemagick, ffmpeg, svgo (optimisation SVG), sharp-cli.",
				Unlocks: "Traitement d'images, de vidéos et d'assets pour les agents design.",
				Without: "Pas d'outillage média : conversion et optimisation d'assets à la main.",
			}},
		categories: []string{"design", "media"},
	},
	&BundleModule{
		base: base{key: "devops-clis", flag: "--with-devops-clis", label: "devops-clis", description: "terraform · ansible · pulumi · act · vercel · fly", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI devops : terraform, ansible, pulumi, act (CI locale), vercel, fly.",
				Unlocks: "Infrastructure as code et déploiement pour les agents deploy et VPS.",
				Without: "L'infrastructure se gère via les consoles web, sans reproductibilité as-code.",
			}},
		categories: []string{"devops", "infra", "deploy"},
	},
	&BundleModule{
		base: base{key: "mobile-clis", flag: "--with-mobile-clis", label: "mobile-clis", description: "xcrun · bundler · fastlane · expo · eas-cli", category: "clis",
			pedagogy: Pedagogy{
				Why:     "Bundle de CLI mobile : xcrun, bundler, fastlane, expo, eas-cli.",
				Unlocks: "Build, signature et publication d'apps mobiles pour isaac (27) et andreide (48).",
				Without: "Les builds et publications mobiles se font sans automatisation outillée.",
			}},
		categories: []string{"mobile"},
	},

	// --- Managed agents (install logic in cmd/install.go) ---
	&NoopModule{
		base: base{key: "managed-agents", flag: "--with-managed-agents", label: "managed-agents", description: "ant CLI + YAML generator + env templates (Anthropic beta)", experimental: true, removeGlobs: []string{"managed-agents"}, category: "tools",
			pedagogy: Pedagogy{
				Why:     "Sessions Claude Code cloud sans machine locale : ant CLI, générateur YAML, templates d'environnement.",
				Unlocks: "Commande ulk ma <agent> pour ed209, sargeras, 2b3, ci-guard en cloud.",
				Without: "Tous les agents nécessitent une machine locale active pour s'exécuter.",
			}},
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
