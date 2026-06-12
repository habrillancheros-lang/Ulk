---
title: Veille technique
date: 2026-04-29
tags: [veille, research, tools, llm, claude-code]
status: ongoing
---

# Veille technique

> Notes de veille : repos à investiguer, CLIs à tester, issues d'install rencontrées, snapshots contexte.

> [!NOTE]
> Légende : 🟠 = priorité haute · ✅ = installé/intégré · ❌ = échec install · ⏳ = à tester

---

## 1 — Repos à investiguer

### Tooling code / token efficiency

- [ ] 🟠 **[tirth8205/code-review-graph](https://github.com/tirth8205/code-review-graph)** — claim **49× fewer tokens** sur le coding quotidien via knowledge graph (vs flat files)
- [ ] **[blader/humanizer](https://github.com/blader/humanizer)** — humaniser code/texte (à creuser)

### Browser automation

- [ ] 🟠 **[vercel-labs/agent-browser](https://github.com/vercel-labs/agent-browser)** — alternative à Claude in Chrome : utilise l'accessibility tree au lieu de screenshots, pas de mess HTML
  - Pertinent : règle CLAUDE.md globale interdit `claude-in-chrome` et Playwright → vérifier si `agent-browser` est compatible avec la stack `chrome-devtools-mcp` autorisée

### Claude usage monitoring

- [ ] 🟠 **[Gronsten/claude-usage-monitor](https://github.com/Gronsten/claude-usage-monitor)** — fenêtre 5 h temps réel + active session tokens, affiche le cap inline
- [ ] 🟠 **[phuryn/claude-usage](https://github.com/phuryn/claude-usage)** — historique par session / jour / semaine, où est passé le spend
  - Synergie possible : Killbill (56) `api-budget` mode

### Sécurité / découverte de vulnérabilités

- [ ] **[anthropics/defending-code-reference-harness](https://github.com/anthropics/defending-code-reference-harness)** — implémentation de référence Anthropic (Python, non maintenue comme produit) pour la **découverte + remédiation autonome de vulnérabilités** via Claude.
  - **Deux couches** : (a) skills interactives `.claude/skills/` — `/threat-model` · `/vuln-scan` · `/triage` · `/patch` · `/customize` (read/write, sans sandbox) ; (b) pipeline autonome `harness/` 7 étapes *Build → Recon → Find → Verify → Dedupe → Report → Patch*, sandbox **gVisor** (egress limité à l'API Claude), Docker + **ASAN**, repro de crash + PoC.
  - ⚠️ **Pas** de l'anti-prompt-injection (le nom trompe) : « defending » = *find & fix*. Cible de référence = **sécurité mémoire C/C++** (buffer overflow, UAF).
  - **Hors-profil comme outil** : stacks ulk = Go/TS/Node/Markdown, pas C/C++ → ne pas vendorer le harness. **Valeur = référence de patterns** :
    1. faire évoluer **ed209 (52)** d'audit-only OWASP vers un cycle `triage → patch → verify` (le gros manque actuel) — s'inspirer du découpage en skills `/threat-model → /vuln-scan → /triage → /patch` ;
    2. reprendre le pattern d'isolation **gVisor + egress-restricted** pour durcir les **managed agents** / **sentinel** (agents autonomes sandboxés) ;
    3. triage/dedupe cross-run → réutilisable pour tout audit répété (sargeras 45).

---

## 2 — CLIs à tester

### Court terme

- [ ] `bunx --bun skills add shadcn/ui` — vérifier le mécanisme `bun skills`
- [ ] Notion CLI : `brew install notion-cli` (déjà CLI-first dans le protocole ulk)
- [ ] Supabase CLI : `npm i -g supabase`
- [ ] Fly.io (flyctl) : `brew install flyctl`
- [ ] Composer (PHP) : `brew install composer`
- [ ] SPIP-Cli : `git clone https://git.spip.net/spip-contrib-outils/spip-cli`

### Déjà adoptées en base ulk

- [x] ✅ Defuddle (kepano) — `required` depuis 2026-04-29
- [x] ✅ NotesMD CLI (Yakitrak) — `required` depuis 2026-04-29
- [x] ✅ Pandoc — `required` depuis 2026-04-29
- [x] ✅ RTK (rtk-ai) — `required` depuis 2026-04-27

---

## 3 — CLIs optionnelles (à évaluer au cas par cas)

### Cloud / DX

- ⏳ Wrangler (Cloudflare Workers) — `npm i -g wrangler`
- ⏳ Stripe CLI — `brew install stripe/stripe-cli/stripe`
- ⏳ Linear API key — export `LINEAR_API_KEY` (.zshrc / .bashrc)
- ⏳ HTTPie — `pip install httpie`
- ⏳ mkcert (HTTPS local) — `brew install mkcert && mkcert -install`
- ⏳ Coolify CLI — voir [issue install](#coolify)

### Démos / docs

- ⏳ Freeze (Charmbracelet) — `brew install charmbracelet/tap/freeze`
- ⏳ VHS (Charmbracelet) — `brew install vhs`

### WordPress

- ⏳ wp-env — `npm i -g @wordpress/env`
- ⏳ WP-CLI — `brew install wp-cli`

### Google ecosystem

- ⏳ Google Workspace CLI — `npm i -g @googleworkspace/cli`
- ⏳ Gemini CLI — `npm i -g @google/gemini-cli`
- ⏳ gogcli (Google Calendar) — voir [issue install](#gogcli)

### macOS personal automation

- ⏳ remindctl (Reminders) — `brew install steipete/formulae/remindctl`
- ⏳ Peekaboo (screenshot/OCR) — `brew install steipete/formulae/peekaboo`
- ⏳ apple-notes-cli — `git clone https://github.com/angelespejo/apple-notes-cli`
- ⏳ ranger (TUI file manager) — `brew install ranger`

### Mobile / images

- ⏳ bundletool (Android AAB) — `brew install bundletool`
- ⏳ pngquant — `brew install pngquant`

### Installées ✅

- Neon CLI 2.22.0
- Docker 29.4.0
- Kubernetes (kubectl) v1.34.1
- mobicon-cli 3.0.0
- 1Password CLI 2.34.0
- ShellCheck
- Apfel (Apple Intelligence) v1.3.3
- Ollama + gemma3:1b

---

## 4 — Issues d'installation rencontrées

### <a id="gogcli"></a>`steipete/formulae/gogcli` — ❌ repo introuvable

```
fatal: repository 'https://github.com/steipete/homebrew-formulae/' not found
```

→ Le tap `steipete/formulae` n'existe plus à cette URL. Vérifier alternatives ou contacter steipete pour redirection. À noter : `remindctl`, `gogcli`, `peekaboo` semblent tous référencer ce même tap manquant.

### <a id="coolify"></a>`coollabsio/coolify/coolify` — ❌ mauvais nom

```
Warning: No available formula or cask with the name "coollabsio/coolify/coolify".
Did you mean coollabsio/coolify/coolify-cli?
```

→ Le bon nom est `coolify-cli`. Mettre à jour la liste : `brew install coollabsio/coolify/coolify-cli`.

### Ollama — installé, daemon non démarré

```
Error: could not connect to ollama server, run 'ollama serve' to start it
```

→ Démarrer comme service : `brew services start ollama`
→ Ou éphémère : `OLLAMA_FLASH_ATTENTION=1 OLLAMA_KV_CACHE_TYPE=q8_0 ollama serve`

---

## 5 — Snapshot contexte (2026-04-29)

### `/context` — 44.3k / 200k tokens (22 %)

| Catégorie | Tokens | % |
|-----------|-------:|--:|
| System prompt | 7.4k | 3.7 % |
| Custom agents | 4.2k | 2.1 % |
| Memory files | 8.5k | 4.2 % |
| Skills | 20.3k | 10.1 % |
| Messages | 3.9k | 1.9 % |
| **Free space** | **122.7k** | **61.4 %** |
| Autocompact buffer | 33k | 16.5 % |

Memory files : `CLAUDE.md` 4.3k · `install-reference.md` 2.7k · `session-practices.md` 1.4k · global `~/.claude/CLAUDE.md` 75.

### `/context-audit` — Score -17 / 100 (CRITICAL)

> [!warning] Score négatif
> Score plombé par **5 skills > 500 lignes** (-50 pts cumulés) + 6 issues hooks/permissions.

**Skills oversized (-10 chacune)** :

| Skill | Lignes | Note |
|-------|-------:|------|
| `hue` | 831 | Loaded chaque session, utilisée seulement par Stark (58) |
| `a11y-raam-code` | 673 | Spécifique a11y publique FR — non transverse |
| `a11y-raweb-code` | 547 | Idem RAWeb |
| `figma-create-design-system-rules` | 541 | Redondant avec `figma-use` / `figma-implement-design` |
| `kepano-obsidian-bases` | 504 | `.base` files rarement édités |

**Top 5 fixes (gain estimé)** :

1. Trim ou lazy-load les 5 skills oversized → **+50 pts, ~100K tokens / turn**
2. `.claudeignore` racine projet → **+10 pts** (patterns standards : `node_modules/`, `dist/`, `.next/`, `coverage/`, `.git/`, `*.lock`, `*.min.js`, `*.map`, `__pycache__/`, `.env*`)
3. Deny `Read`/`Glob` sur `node_modules/**`, `dist/**`, `.git/**` → **+10 pts**
4. ⚠️ **Contradiction** : désactiver `playwright@claude-plugins-official` (CLAUDE.md global interdit Playwright) → +5 pts
5. Fix hook `rtk-compress.sh` : `timeout: 3` (3 ms !) → `5000` ms → +5 pts

**Autres warnings** :

- Hook `PermissionRequest/session-hook.sh` sans timeout (-5)
- Hooks vibe-island (PreCompact, SessionStart/End, Stop, SubagentStart/Stop) sans timeout (-5)
- Hooks SessionStart/Stop inline memory checks sans timeout (-5)
- Plugins `github` et `vercel` (Claude Code officiels) chargés alors que les CLI `gh` et `vercel` sont disponibles (overhead MCP, -5 chacun)
- MCP cloudflare SSE : ~15-20K tokens/turn (-3) — désactiver hors usage Workers/D1/R2
- MCP swiftlens uvx : ~15-20K tokens/turn (-3) — désactiver hors projets Swift
- Mémoire stale : `~/.claude/agent-memory-local/ulk-godspeed/` (34 jours, -3)

**Bons points (INFO)** :

- `autocompact_percentage_override = 75` (mieux que 80+)
- `BASH_MAX_OUTPUT_LENGTH = 150000`
- CLAUDE.md projet 168 L (< 200) · règles individuelles toutes < 200 L
- Deny rules présentes : `rm -rf`, `git push --force`, `git reset --hard`
- PostToolUse hooks ont des timeouts (10000ms caudex, 5000ms vibe-island)
- 62 skills installées avec `find-skills` discovery (bon pattern)
- Memory bruce (0 j) et tony (6 j) frais

---

## 6 — Actions de suivi proposées

À convertir en cartes kanban si retenu :

- [ ] **ULK-???** — investiguer `code-review-graph` (claim 49× tokens) → benchmark sur 1 session ulk type
- [ ] **ULK-???** — tester `vercel-labs/agent-browser` comme alternative à `chrome-devtools-mcp`
- [ ] **ULK-???** — intégrer `claude-usage-monitor` ou `phuryn/claude-usage` dans Killbill (56) `api-budget`
- [ ] **ULK-???** — créer `.claudeignore` racine + deny rules `node_modules/**`/`dist/**`/`.git/**`
- [ ] **ULK-???** — fix timeouts hooks (`rtk-compress.sh` 3ms → 5000ms, vibe-island, session-hook)
- [ ] **ULK-???** — décider : trim ou lazy-load des 5 skills oversized (`hue`, `a11y-raam-code`, `a11y-raweb-code`, `figma-create-design-system-rules`, `kepano-obsidian-bases`)
- [ ] **ULK-???** — résoudre contradiction Playwright (désactiver le plugin officiel)
- [ ] **ULK-???** — purger mémoire stale godspeed (34 j) ou la rafraîchir
- [ ] **ULK-???** — corriger nom Coolify CLI dans la liste (`coolify-cli` au lieu de `coolify`)
- [ ] **ULK-???** — ed209 (52) v2 : ajouter cycle `triage → patch → verify` inspiré de `defending-code-reference-harness` (aujourd'hui audit-only)
- [ ] **ULK-???** — durcir managed agents / sentinel : pattern sandbox gVisor + egress-restricted (réf. harness Anthropic)
