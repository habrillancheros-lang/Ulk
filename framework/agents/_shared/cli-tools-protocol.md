# CLI Tools Protocol

## Principe
Préférer les CLI aux MCP. Les CLI sont natifs au terminal, ne consomment pas de contexte,
et les modèles les connaissent par entraînement.

## Découverte
Avant d'utiliser un outil, vérifier sa disponibilité :
- `command -v <tool>` pour vérifier la présence
- `<tool> --help` pour découvrir les sous-commandes
- Ne jamais supposer qu'un outil est installé sans vérifier

## Outils prioritaires (CLI > MCP)
- **Git/GitHub** : `gh` (jamais le MCP GitHub)
- **Déploiement** : `vercel` CLI (jamais le MCP Vercel)
- **Cloudflare** : `wrangler` (KV, D1, R2, Workers, Pages — couvre ~90% du MCP `cloudflare-mcp`)
- **Google Workspace** : `gws` (`recommended` depuis 2026-04-29) — remplace les MCPs Calendar + Gmail + Drive (~10-12K tokens cumulés économisés). Install : `npm i -g @googleworkspace/cli`
- **Base de données** : `neonctl` si Neon, sinon `psql`/`mysql` direct
- **Containers** : `docker`, `kubectl` direct
- **Navigateur (primaire, interactif)** : **`mb` (mini-browser)** (`required`, `enabledByDefault: true` depuis 2026-05-14) — **CLI navigateur primaire** pour toute interaction stateful : login, formulaires, multi-étapes, observe→act loop (`mb snap` → coords → `mb click`), recording (`.webm`/`.mp4`/`.gif`), audit one-shot (palette/typo/contraste/a11y/SEO). Source : runablehq/mini-browser (MIT). Install : `npm install -g @runablehq/mini-browser`, bootstrap Chrome : `mb-start-chrome`. Protocole : `_shared/mini-browser-protocol.md`.
- **Capture web (visuel one-shot, auth, PDF, a11y exhaustif)** : `shot-scraper` (`required` depuis 2026-05-06) — screenshots, PDF, arbre d'accessibilité complet, auth interactif (`shot-scraper auth`). Remplace `mcp__chrome-devtools__*` globalement. Protocole : `_shared/shot-scraper-protocol.md`. Install : `pip3 install shot-scraper && shot-scraper install`.
- **Scraping JS-rendered / multi-URL parallèle / serveur CDP** : `obscura` (`required` depuis 2026-05-07) — workers Rust ~5-10× plus rapides que `shot-scraper multi`, JS eval, serveur CDP compatible Puppeteer/Playwright. Protocole : `_shared/obscura-protocol.md`. Install : binaires releases ou `cargo install --git https://github.com/h4ckf0r0day/obscura`.

**Règle de routage navigateur (depuis 2026-05-14)** : *texte d'une URL* → `curl.md` · *interaction/login/form/multi-étapes/recording/audit one-shot* → **`mb`** · *one-shot visuel/auth/PDF/a11y exhaustif* → `shot-scraper` · *scraping parallèle ≥ 5 URLs ou serveur CDP* → `obscura`.

## Linear — CLI-first (depuis 2026-04-29)

- **CLI** : `framework/tools/linear.sh` + `$LINEAR_API_KEY` + `jq` — prioritaire
- **Fallback MCP** : `mcp__claude_ai_Linear__*` si `LINEAR_API_KEY` absent ou pour les opérations complexes
- Protocole : `_shared/linear-protocol.md`

## Outils MCP maintenus (pas de CLI viable)
- **Figma** : MCP requis (pas de CLI pour lire les nodes/tokens) — namespace canonique : `mcp__plugin_figma_figma__*`

## Notion — CLI-first

- **CLI** : `notion` (`brew install notion-cli` + `notion auth`) — prioritaire
- **Fallback MCP** : si CLI absent ou non authentifié — voir `_shared/notion-protocol.md`

## Gestion documentaire (Obsidian-canonical, depuis 2026-04-29)

Quatre CLIs **`required`** (registre `framework/tools/cli-registry.json`) couvrent toute la chaîne docs/spec/todo/recherche-web. Voir `_shared/obsidian-doc-protocol.md` et `_shared/curl-md-protocol.md` pour le détail.

- **`notesmd-cli`** (Yakitrak, Go) — vault Obsidian sans nécessiter l'app desktop ouverte (utilisable en CI/headless). À utiliser pour toute interaction avec `docs/spec*.md`, `docs/spec.base`, `docs/todo.md`, `docs/_memory/**`. Install : `brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli`. Préféré à la CLI officielle Obsidian (qui exige Obsidian.app actif).
- **`curl.md`** (wevm) — **URL → Markdown pour agents, premier réflexe consultation/extraction web** (depuis 2026-05-07). **Remplace `WebFetch` et `defuddle parse <url>`**. Service public gratuit (rate limit généreux, pas d'API key). Install : `curl -fsSL https://curl.md/install.sh | bash` (ou usage 1-shot : `curl https://curl.md/<URL>`).
- **`defuddle`** (kepano) — **fallback** quand curl.md est down + extraction depuis fichier HTML local. Rôle révisé 2026-05-07. Install : `npm install -g defuddle`.
- **`pandoc`** — conversion universelle de documents. **À invoquer dès qu'un agent lit/produit un format non-Markdown** : `.docx`, `.pdf`, `.rst`, `.org`, `.epub`, `.tex`, `.odt`, HTML riche. **Jamais de parser ad-hoc**. Install : `brew install pandoc` · `apt install pandoc` · `winget install pandoc`.

Règle d'enchaînement type :

```bash
# Brief Word client → spec Obsidian
pandoc -f docx -t markdown brief.docx | notesmd-cli create name="docs/spec/from-brief" content=-

# Article web → note de recherche Obsidian (curl.md = premier réflexe)
curl.md https://example.com/article | notesmd-cli create name="docs/research/source" content=-

# Fichier HTML local → Markdown (cas où curl.md ne s'applique pas)
defuddle parse page.html --markdown | notesmd-cli create name="docs/research/local" content=-
```

## LLM local
- **apfel** (macOS 26+ Apple Silicon) : micro-tâches courtes (<4K tokens). `brew install Arthur-Ficial/tap/apfel`
- **ollama gemma3:1b** (multiplateforme) : diffs longs (128K ctx). `brew install ollama && ollama pull gemma3:1b`
- Protocole unifié : `_shared/local-llm-protocol.md` · Helpers : `framework/tools/llm-local.sh`

## Composition
Utiliser les pipes Unix pour chaîner :
```bash
gh issue list --json number,title | jq '.[] | select(.title | test("bug"))'
vercel ls --json | jq '.[0].url'
```

## MCPs incompressibles (ULK-240)

Ces 5 MCPs n'ont pas de CLI viable couvrant 80%+ du besoin — les conserver :

| MCP | Raison | Namespace |
|-----|--------|-----------|
| **Figma** | Lecture des nodes/tokens/variables Figma impossible sans API | `mcp__plugin_figma_figma__*` |
| **Linear** | MCP fallback quand `LINEAR_API_KEY` absent ou pour opérations complexes | `mcp__claude_ai_Linear__*` |
| **Pencil/Penpot** | Design interactif .pen files — aucun équivalent CLI | `mcp__pencil__*` |
| **Chrome DevTools** | ⚠️ Remplacé par `shot-scraper` CLI depuis 2026-05-06 — n'utiliser que si `shot-scraper` non disponible et pour les cas réseau (network monitoring) non couverts | `mcp__plugin_chrome-devtools-mcp_chrome-devtools__*` |
| **shadcn registry** | Accès au registre de composants shadcn/ui — pas de CLI équivalent | `mcp__clerk__*` |

## Drifts à surveiller

Les MCPs changent et de nouvelles CLIs émergent. Vérifier régulièrement :

```bash
# Auditer les MCPs actifs vs CLIs disponibles
ulk gandalf   # ou : gandalf status
```

Agent **Gandalf (34)** détecte les drifts (MCP utilisé alors qu'une CLI couvre le besoin).
Voir `_shared/context-hygiene-protocol.md` § Outils.

## Règle d'or avant de créer un MCP wrapper

> **Avant de créer ou d'activer un MCP, vérifier qu'aucune CLI ne couvre 80% du besoin.**

```bash
# Chercher dans le registry
jq '.clis[] | select(.command == "<tool>")' framework/tools/cli-registry.json
# Vérifier si installé
command -v <tool>
```

Référence complète des CLIs : `framework/tools/cli-registry.json`

## Règle d'or (invocation)
Si `command -v <tool>` retourne un résultat → utiliser le CLI.
Si non → vérifier si un MCP est configuré via `/mcp`.
Si aucun des deux → informer l'utilisateur de l'outil manquant.
