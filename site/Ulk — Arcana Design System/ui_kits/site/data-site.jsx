/* ulk · Arcana — données de contenu du site (réel, tiré du repo izo/Ulk).
   Charge après data.jsx (utilise window.SPHERES). */

/* Liste plate de tous les agents, avec leur sphère. */
const ALL_AGENTS = window.SPHERES.flatMap((s) =>
  s.agents.map((a) => ({
    ...a,
    slug: a.name.toLowerCase().replace(/[^a-z0-9]+/g, '-'),
    sphere: s.slug,
    sphereName: s.name.replace('Les ', ''),
    sphereNo: s.no,
    subtitle: s.subtitle,
  }))
);

/* Détails enrichis (frontmatter réel des fichiers framework/agents/**). */
const AGENT_EXTRA = {
  bruce: {
    tools: ['Task', 'Read', 'Write', 'Bash', 'Glob', 'Grep', 'AskUserQuestion'],
    invocation: '/ulk:bruce · « bruce » · « ulk »',
    durability: 'amplifier', effort: 'xhigh', phase: 'orchestrator', type: 'custom-command',
    office: "Point d'entrée principal et Product Manager IA. Détecte l'état du projet via Godspeed, décompose la demande en sous-problèmes traçables, puis orchestre les 98 agents au bon moment, dans le bon ordre, avec le bon contexte. Vérifie chaque livrable sur 4 critères avant de continuer — jamais de validation aveugle.",
    handoffs: ['godspeed', 'tony', 'shuri', 'sargeras'],
    quote: "Décompose avant d'agir. Tient toute la complexité du projet en tête.",
  },
  godspeed: {
    tools: ['Read', 'Glob', 'Grep', 'Bash'], invocation: '/ulk:godspeed · « status »',
    durability: 'sensor', effort: 'low', phase: 'define', type: 'diagnostic',
    office: "Diagnostic projet en quelques secondes : stack détectée, état (greenfield → production), CLIs disponibles, fichiers clés, prochaine action recommandée. Mis en cache 30 min, appelé par Bruce au démarrage.",
    handoffs: ['bruce'], quote: "Scanne, classe, recommande. Zéro jugement, juste le rapport.",
  },
  sargeras: {
    tools: ['Read', 'Glob', 'Grep', 'Bash', 'Task'], invocation: '/ulk:sargeras · « audit omniscient »',
    durability: 'auditor', effort: 'xhigh', phase: 'review', type: 'audit',
    office: "Audit stratégique omniscient sur 10 axes (sécurité, perf, archi, tests, dette, a11y, SEO, coût…). Auto-détecte le stack, produit un score et un verdict. Rien ne lui échappe.",
    handoffs: ['robocop', 'ed209'], quote: "10 axes d'audit. Auto-détecte le stack. Rien ne lui échappe.",
  },
  shuri: {
    tools: ['Read', 'Write', 'Bash', 'Glob'], invocation: '/ulk:shuri · « doc »',
    durability: 'builder', effort: 'high', phase: 'plan', type: 'docs',
    office: "Pipeline documentaire : spec narrative → todo Kanban Obsidian → sync CLAUDE.md/README. Modes spec · todo · sync · convert · full. La doc qui se tient à jour toute seule.",
    handoffs: ['2b3', 'task-runner'], quote: "Spec → todo → sync. La doc qui se tient à jour.",
  },
  '2b3': {
    tools: ['Read', 'Write', 'Bash'], invocation: '/ulk:2b3 · « checkpoint »',
    durability: 'routine', effort: 'default', phase: 'ship', type: 'session',
    office: "Checkpoint de fin de session, non-interactif : lint → tests → simplification → docs → commit. Câblé sur les hooks SessionEnd. Ferme la session proprement.",
    handoffs: ['verify'], quote: "Lint → tests → docs → commit. La session se ferme proprement.",
  },
  gandalf: {
    tools: ['Read', 'Bash'], invocation: '/ulk:gandalf · « gandalf »',
    durability: 'sensor', effort: 'low', phase: 'orchestrator', type: 'session',
    office: "Surveille la consommation de contexte et alerte au-delà de 40 %. Zone rouge → recommande /clear. La sentinelle silencieuse de la session.",
    handoffs: ['bruce'], quote: "Tu ne passeras pas les 80 %.",
  },
};

function agentExtra(a) {
  const base = AGENT_EXTRA[a.slug] || {};
  return {
    tools: base.tools || ['Read', 'Write', 'Bash', 'Task'],
    invocation: base.invocation || `/ulk:${a.slug}`,
    durability: base.durability || 'specialist',
    effort: base.effort || (a.model === 'opus' ? 'xhigh' : a.model === 'haiku' ? 'low' : 'high'),
    phase: base.phase || 'build',
    type: base.type || a.subtitle,
    office: base.office || a.desc,
    handoffs: base.handoffs || ['bruce'],
    quote: base.quote || a.desc,
  };
}

/* Pipeline doc (home). */
const PIPELINE = [
  { n: '01', icon: 'oracles', title: 'Diagnostic', agent: 'Godspeed', body: "Scanne le projet : stack, état, prochaine action. 30 secondes." },
  { n: '02', icon: 'scribes', title: 'Spécification', agent: 'Shuri', body: "Génère spec.md narrative + todo.md Kanban depuis un brief." },
  { n: '03', icon: 'forgerons', title: 'Implémentation', agent: 'Task Runner', body: "Exécute les tâches du backlog, une à une, sans faillir." },
  { n: '04', icon: 'juges', title: 'Audit', agent: 'Sargeras', body: "10 axes : sécurité, perf, archi, a11y, SEO. Score + verdict." },
  { n: '05', icon: 'gardiens', title: 'Checkpoint', agent: '2b3', body: "Lint → tests → docs → commit. La session se ferme propre." },
];

/* Quick start (home + install). */
const QUICKSTART = [
  { step: '1', title: 'Installer', code: 'brew install izo/tap/ulk\nulk install' },
  { step: '2', title: 'Invoquer Bruce', code: '/ulk:bruce go' },
  { step: '3', title: 'Vérifier', code: '/ulk:godspeed' },
];

/* Use cases (réels — getting-started workflows). */
const USE_CASES = [
  { icon: 'souverains', title: 'Nouveau projet', cmd: '/ulk:bruce go', body: "Bruce appelle Godspeed, Shuri génère spec + backlog Kanban, Task Runner démarre. Spec structurée + backlog priorisé en une commande." },
  { icon: 'juges', title: 'Auditer un projet existant', cmd: '/ulk:sargeras', body: "Audit 10 axes, audit sécurité (ED-209), audit coût (Killbill). Blackemperor lance les quatre en parallèle avec un rapport consolidé." },
  { icon: 'forgerons', title: 'Web → Mobile natif', cmd: '/ulk:happy', body: "Happy audite le web et conçoit l'API. Steve génère un starter SwiftUI, Fluke un starter Kotlin/Compose — tous deux compilables." },
  { icon: 'economes', title: 'Contrôle des coûts', cmd: '/ulk:killbill', body: "Cost killer + killswitch réel sur Vercel, GitHub, Neon. Coupe la dépense avant qu'elle s'emballe." },
];

/* CLI Go (réel — README § CLI Go v6). */
const CLI_COMMANDS = [
  ['ulk install [--with-*]', 'TUI wizard au premier run — 72 modules typés'],
  ['ulk update [--check]', 'diff SHA256 checksums, rollback auto sur erreur'],
  ['ulk rollback', 'restaure le backup précédent (~/.ulk/backups/)'],
  ['ulk status [--json]', 'modules ✓/○ + version'],
  ['ulk verify', 'chemins + prérequis + LLM locaux'],
  ['ulk check [--impact]', 'CLIs + skills installés'],
  ['ulk doctor [--fix]', 'diagnostic + auto-fix (state, schema, prérequis)'],
  ['ulk clean [--dry-run]', 'supprimer les fichiers orphelins'],
  ['ulk dashboard [--serve]', 'TUI dashboard — CLIs, Skills, Agents, MAJ'],
  ['ulk export --target all', 'exporter le contexte pour Codex / Gemini / Mistral'],
  ['ulk ma <agent> "<prompt>"', 'Managed Agents Anthropic — session cloud SSE'],
  ['ulk completion bash|zsh', 'autocomplétion shell'],
];

/* Skills bundlés (réel — README § Community Skills). */
const SKILLS = [
  { family: 'Figma', count: 7, source: 'Figma Inc.', bundled: true, items: ['figma-use', 'figma-implement-design', 'figma-code-connect', 'figma-generate-library', 'figma-generate-design', 'figma-create-design-system-rules', 'figma-create-new-file'] },
  { family: 'Swift', count: 7, source: 'twostraws + communauté', bundled: true, items: ['SwiftUI Pro', 'SwiftData Pro', 'Concurrency', 'Testing', 'A11y', 'Architecture', 'Security'] },
  { family: 'Flutter', count: 2, source: 'Harishwarrior', bundled: true, items: ['Flutter Tester', 'OWASP Mobile Security'] },
  { family: 'Obsidian / kepano', count: 5, source: 'Steph Ango (kepano), MIT', bundled: true, items: ['obsidian-markdown', 'obsidian-bases', 'obsidian-cli', 'json-canvas', 'defuddle'] },
  { family: 'context-audit', count: 1, source: 'Vesely/skills', bundled: true, items: ['/context-audit — health score 0-100'] },
  { family: 'symbols', count: 1, source: 'ulk, MIT', bundled: true, items: ['/symbols — navigation LSP, -40 à -74% tokens'] },
  { family: 'architecture-diagram', count: 1, source: 'Cocoon-AI, MIT', bundled: true, items: ['diagrammes HTML+SVG self-contained'] },
];

const SKILLS_OPTIN = [
  ['--with-nothing-design', 'Nothing design system (dominikmartn)'],
  ['--with-hue-skill', 'Hue design language generator (MIT)'],
  ['--with-a11y-skills', 'accessibilité RAWeb/RAAM'],
  ['--with-caveman-skill', '/caveman-compress — CLAUDE.md -46%'],
  ['--with-token-efficient-skill', 'drop-in CLAUDE.md -63% tokens'],
  ['--with-claude-seo-skill', 'audit SEO + GEO universel'],
  ['--with-logo-generator-skill', 'logo generator SVG+PNG (Gemini API)'],
  ['--with-visual-explainer-skill', 'sortie terminal → HTML'],
];

/* Multi-LLM (réel — README § Multi-LLM v6). */
const MULTI_LLM = [
  { file: 'AGENTS.md', platform: 'OpenAI Codex CLI + Mistral Vibe', body: '98 agents groupés, 14 KB (limite 32 KiB Codex)' },
  { file: 'GEMINI.md', platform: 'Google Gemini CLI', body: 'Contexte + 6 sous-agents dans .gemini/agents/' },
  { file: '.vibe/agents/', platform: 'Mistral Vibe', body: '6 configs TOML (mistral-medium-3-5 / small-3-1 / nemo)' },
  { file: '.gemini/agents/', platform: 'Gemini CLI', body: '6 agents Markdown (bruce · godspeed · sargeras · 2b3 · task-runner · verify)' },
];

/* Docs (réel — docs/site-docs/*). */
const DOCS = [
  { slug: 'getting-started', title: 'Getting Started', desc: "Installer ulk et lancer votre premier agent en moins de 5 minutes.", icon: 'souverains', read: '5 min' },
  { slug: 'workflows', title: 'Workflows', desc: "Les 3 workflows essentiels : nouveau projet, session quotidienne, audit.", icon: 'forgerons', read: '8 min' },
  { slug: 'customization', title: 'Customization', desc: "Créer vos propres agents : frontmatter, catégories, exemple complet.", icon: 'scribes', read: '10 min' },
  { slug: 'reference', title: 'Reference', desc: "Référence du frontmatter, des flags install.sh et des commandes CLI.", icon: 'juges', read: '12 min' },
  { slug: 'token-economy', title: 'Token Economy', desc: "Réduire la consommation de tokens : context-mode, caveman, RTK.", icon: 'economes', read: '7 min' },
  { slug: 'agents', title: 'Agents', desc: "Le catalogue des 98 agents, leurs phases, modèles et invocations.", icon: 'oracles', read: '15 min' },
];

/* Contenu réel de getting-started (extrait pour /docs/[slug]). */
const DOC_GETTING_STARTED = `## Prerequisites
ulk is a monorepo of specialized AI agents for Claude Code. Each agent is a markdown file with a YAML frontmatter that defines its role, model, tools, and invocation protocol. The agents themselves have no runtime dependencies.

## Installation
\`\`\`bash
git clone https://github.com/izo/ulk
cd ulk
./install.sh
\`\`\`
\`install.sh\` is a wrapper around the \`ulk install\` Go CLI. It compiles the CLI, then installs agents and skills into \`~/.claude/\`. Nothing is written outside that directory.

## First Command
Open any project in Claude Code and type \`/ulk:bruce go\`. Bruce (agent 25) is the primary orchestrator. It detects the project state via Godspeed (agent 00), then routes to the appropriate agents. On an empty project it generates a spec and a Kanban backlog.

## The 3 Essential Workflows
**New project** — \`/ulk:bruce go\` : Godspeed diagnoses, Shuri generates spec + todo, Task Runner begins.
**Daily session** — \`/ulk:godspeed\` then \`/ulk:bruce next\`, close with \`/ulk:2b3\`.
**Audit** — \`/ulk:sargeras\` for the full 10-axis audit, \`/ulk:ed209\` for security, \`/ulk:killbill\` for cost.`;

/* Blog (réel — docs/presentation/blog/*). */
const BLOG = [
  { slug: 'intro-ulk', no: '01', titre: 'ulk : 98 agents IA spécialisés pour Claude Code', date: '2026-04-25', auteur: 'math.drouet', duree: '5 min', tags: ['claude-code', 'ai-agents', 'monorepo'], sphere: 'souverains',
    excerpt: "ulk est un monorepo qui ajoute à Claude Code 98 agents pré-configurés. Chaque agent a un rôle et un protocole d'invocation. Pour démarrer, il suffit de connaître un seul agent : Bruce." },
  { slug: 'claude-code-comprendre', no: '02', titre: 'Claude Code : comprendre la plateforme', date: '2026-04-28', auteur: 'math.drouet', duree: '6 min', tags: ['claude-code', 'cli', 'mcp'], sphere: 'oracles',
    excerpt: "CLI, sub-agents, plugins, skills, MCP : comment fonctionne la plateforme sur laquelle ulk se greffe, et pourquoi cette architecture rend les agents possibles." },
  { slug: 'structure-framework', no: '03', titre: 'La structure interne du monorepo ulk', date: '2026-05-02', auteur: 'math.drouet', duree: '9 min', tags: ['architecture', 'monorepo'], sphere: 'forgerons',
    excerpt: "framework/agents/ organisé par catégorie, _shared/ pour les protocoles, le registry auto-généré, et l'installeur. Anatomie d'un agent markdown." },
  { slug: 'agents-majeurs', no: '04', titre: 'Les agents majeurs en détail', date: '2026-05-08', auteur: 'math.drouet', duree: '14 min', tags: ['agents', 'orchestration'], sphere: 'juges',
    excerpt: "Bruce, Godspeed, Tony, Shuri, Sargeras, Killbill, Xavier : ce que fait chaque agent majeur, quand l'invoquer, et comment ils s'enchaînent." },
  { slug: 'use-cases', no: '05', titre: '3 use cases concrets', date: '2026-05-14', auteur: 'math.drouet', duree: '8 min', tags: ['use-cases', 'productivité'], sphere: 'gardiens',
    excerpt: "From-scratch, audit d'un legacy, pipeline web-vers-mobile : trois scénarios réels de bout en bout avec les commandes exactes." },
  { slug: 'avantages-inconvenients', no: '06', titre: 'Avantages et inconvénients', date: '2026-05-20', auteur: 'math.drouet', duree: '9 min', tags: ['analyse', 'retour-experience'], sphere: 'oracles',
    excerpt: "Un regard honnête : ce qu'ulk fait gagner, ce qu'il coûte en contexte, et les cas où une surcouche d'agents n'est pas la bonne réponse." },
];

const BLOG_INTRO_BODY = `## Le problème
Claude Code, livré seul, est puissant mais générique. Sur un projet réel, on répète les mêmes diagnostics, les mêmes prompts d'audit, les mêmes pipelines de doc, les mêmes vérifications avant un commit. Sans formalisation, ces tâches consomment du contexte et leurs résultats varient d'une session à l'autre.

## La proposition d'ulk
Un agent par tâche, chaque agent étant un fichier markdown dans \`framework/agents/\` avec un frontmatter (name, phase, model, tools), un protocole d'invocation (\`/ulk:nom\` ou langage naturel), une catégorie et une phase.

## Anatomie minimale
Pour démarrer, il suffit de connaître un seul agent : Bruce (numéro 25, orchestrateur).
\`\`\`
/ulk:bruce
\`\`\`
Bruce détecte l'état du projet via Godspeed, puis route vers les agents adaptés (Tony pour l'archi, Shuri pour la doc, Sargeras pour l'audit).

## Ce qu'ulk n'est pas
Pas un fork de Claude Code. C'est une surcouche : des fichiers markdown + scripts d'install qui ajoutent des slash-commands et des agents. Tout est dans \`~/.claude/\` après \`./install.sh\`. Les agents eux-mêmes sont du markdown sans dépendance.`;

/* Crédits (réel — credits.json). */
const CREDITS = {
  illustrations: [
    { sphere: 'Tous', source: 'The Metropolitan Museum of Art (CC0) + BnF Gallica', note: 'Gravures du domaine public, traitées en duotone.' },
  ],
  fonts: [
    ['Jacquard 24', 'Google Fonts · OFL', 'Titres & noms d\'arcanes'],
    ['EB Garamond', 'Google Fonts · OFL', 'Corps & numéraux'],
    ['Inter', 'Google Fonts · OFL', 'UI & labels'],
  ],
  icons: [['Streamline Pixel', 'CC BY 4.0', 'streamlinehq.com']],
  skills: [
    ['Figma', 'Figma Inc.', 'Figma ToS'],
    ['Swift skills', 'Paul Hudson (twostraws)', 'MIT'],
    ['Obsidian skills', 'Steph Ango (kepano)', 'MIT'],
    ['Hue', 'Dominik Martin', 'MIT'],
    ['caveman', 'Julius Brussee', 'MIT'],
    ['context-audit', 'Vesely', 'MIT'],
    ['a11y (RAWeb/RAAM)', 'Luxembourg Accessibility', 'CC-BY-3.0-LU'],
    ['architecture-diagram', 'Cocoon AI', 'MIT'],
  ],
};

Object.assign(window, {
  ALL_AGENTS, AGENT_EXTRA, agentExtra, PIPELINE, QUICKSTART, USE_CASES,
  CLI_COMMANDS, SKILLS, SKILLS_OPTIN, MULTI_LLM, DOCS, DOC_GETTING_STARTED,
  BLOG, BLOG_INTRO_BODY, CREDITS,
});
