---
title: "SPIKE-006 — Caveman-Shrink MCP Proxy (cache write)"
date: 2026-05-09
status: PROPOSED
verdict: ADOPT
epic: Token Optimizers
debloque: INTG-013 (module --with-caveman-shrink) · TOK-006 (politique wrapping MCP)
tags: [spike, tokens, caveman, mcp, cache-write]
---

# SPIKE-006 — Caveman-Shrink MCP Proxy

## Objectif

Mesurer (et adopter) un proxy stdio qui s'intercale entre Claude Code et chaque serveur MCP enregistré, et qui réécrit en place les `description` de `tools/list`, `prompts/list`, `resources/list` selon les règles caveman.

Cible : **le poste budget #1 — cache write (44%, $153/mois sur baseline `docs/reports/token-baseline-2026-04.md`)**. SPIKE-004 cible l'output (16%, $56/mois) ; ce spike ouvre l'autre frontière.

---

## Contexte

Chaque serveur MCP charge ses descriptions de tool dans le **system prompt** au début de chaque turn. Sur une session avec 5–10 serveurs MCP (`github`, `linear`, `notion`, `figma`, `vercel`, `cloudflare`…), les descriptions verbeuses pèsent 8–25 KB en cache write *par session*. Caveman-shrink les compresse en place — Claude voit la même API (mêmes noms d'outils, paramètres, schemas) avec une description plus courte.

Source upstream : **JuliusBrussee/caveman** — `mcp-servers/caveman-shrink/` (Node.js, MIT, npm `caveman-shrink`).

Algorithme upstream :
- Sentinel replacement : code blocks, inline code, URLs, paths, identifiers (CamelCase, snake_case, dotted) → préservés byte-for-byte
- Regex cascade : drop articles (a, an, the), filler (just, really, basically, actually, simply, quite, very), hedging (perhaps, maybe, might), pleasantries (please, kindly)
- Synchronous, in-memory, **pas de LLM**, pas de cache disque

Périmètre V1 upstream :
- ✅ `tools/list`, `prompts/list`, `resources/list` (descriptions)
- ❌ tool-call response bodies (à la charge de RTK ou Context Mode hook)
- ❌ request payloads

---

## Mesure

Deux mesures à effectuer après installation et `/restart` :

```bash
# Avant — capturer la baseline
ulk install-deps && /restart && /context

# Après wrapping
./install.sh --with-caveman-shrink
# Manuellement wrapper les MCP existants : voir ~/.claude/mcp.json
/restart && /context
```

Mesures attendues (extrapolation des chiffres upstream, à valider) :

| Serveur MCP | Descriptions (avant) | Descriptions (après) | Gain |
|---|---|---|---|
| `github` (~30 tools) | ~6 KB | ~2.5 KB | -58% |
| `linear` (~25 tools) | ~5 KB | ~2 KB | -60% |
| `notion` (~12 tools) | ~3 KB | ~1.2 KB | -60% |
| `figma` (~15 tools) | ~4 KB | ~1.6 KB | -60% |
| **Total session 5 MCP** | **~18 KB** | **~7.3 KB** | **-60%** |

À 44% du budget en cache write, gagner -60% sur les descriptions MCP représente :
- ~2 KB × ~250 tokens/KB = **~500–600 tokens/turn épargnés en cache write**
- Ramené au budget : **-3 à -7%** sur le total ($10–25/mois sur baseline $353)

> ⚠️ Estimation. Spike-007 (P1) doit re-runner `docs/reports/token-baseline-2026-04.md` après adoption pour mesure réelle.

---

## Architecture proposée pour ulk

### Module installer

```bash
./install.sh --with-caveman-shrink
```

→ ExternalModule type (cf. `--with-curl-md`, `--with-shot-scraper`).

```go
// framework/cli/internal/installer/catalog.go
&ExternalModule{
    base: base{
        key: "caveman-shrink",
        flag: "--with-caveman-shrink",
        label: "caveman-shrink",
        description: "MCP stdio proxy — compresse tools/list descriptions (-60% cache write)",
        category: "tools",
    },
    dep: "npm",
    runCmd: []string{"sh", "-c", "npm install -g caveman-shrink && caveman-shrink --version"},
    message: "npm requis : brew install node. Usage : wrap manuel via framework/tools/caveman-shrink-wrap.sh — voir _shared/caveman-shrink-protocol.md.",
},
```

### Helper `framework/tools/caveman-shrink-wrap.sh`

Wrapper qui réécrit `~/.claude/mcp.json` pour ajouter `caveman-shrink` devant chaque `command` enregistré.

```bash
caveman-shrink-wrap.sh apply                  # wrap toutes les entrées
caveman-shrink-wrap.sh apply --server github  # wrap un seul serveur
caveman-shrink-wrap.sh revert                 # restaurer (backup à .mcp.json.bak)
caveman-shrink-wrap.sh status                 # liste wrapped vs non-wrapped
```

Avant :
```json
{ "github": { "command": "npx", "args": ["-y", "@github/mcp-server"] } }
```

Après :
```json
{ "github": { "command": "npx", "args": ["-y", "caveman-shrink", "npx", "-y", "@github/mcp-server"] } }
```

### Coexistence avec les autres token-optimizers

| Levier ulk | Cible | Statut | Coexistence |
|---|---|---|---|
| **caveman-shrink** (ce spike) | MCP `tools/list` descriptions (cache write) | 🆕 INTG-013 | indépendant |
| **caveman-output** skill | Output agents (rapports phase) | ✅ INTG-006 | indépendant |
| **caveman-compress** skill | Input CLAUDE.md, specs (cache write fichiers) | ✅ INTG-110 | indépendant |
| **frontmatter `caveman: true`** | Sortie d'un agent spécifique | ✅ 3/84 agents | indépendant |
| **Context Mode hook** | Output > 8 KB Bash/MCP | ✅ INTG-001 | post-call, ne croise pas la liste |
| **RTK proxy** | Output Bash verbose | ✅ Required | post-call, ne croise pas la liste |
| **CLI > MCP** | Suppression complète d'un MCP | ✅ Continu | ⚠️ Levier *concurrent* — désactiver le MCP plutôt que le wrapper si la CLI suffit |

**Règle décisionnelle** (TOK-006) :
1. Si une **CLI native existe** (`gh`, `vercel`, `notion`, `linear.sh`) → désinstaller le MCP, pas le wrapper
2. Sinon (Figma — pas de CLI, etc.) → **wrapper avec caveman-shrink**

---

## Risques et garde-fous

| Risque | Mitigation |
|---|---|
| Description compressée ambiguë → Claude appelle le mauvais tool | Sentinel preserve les `name` ; seules les `description` (prose) sont touchées |
| Conflit avec serveurs MCP qui poll régulièrement | Proxy stdio est transparent (passthrough) hors `*/list` |
| Double wrapping (caveman-shrink wrappant caveman-shrink) | `caveman-shrink-wrap.sh` détecte `caveman-shrink` déjà présent dans `args` et skip |
| Update upstream casse le contract MCP | Pin de version dans `package.json` du wrapper (v1.x) ; revert via `caveman-shrink-wrap.sh revert` |
| MCP instable après wrap | Backup `~/.claude/mcp.json.bak` créé avant chaque `apply` |

---

## Verdict : ADOPT

**Justifications** :
1. Cible le poste budget dominant (cache write 44%, ~$153/mois) — aucun outil ulk actuel ne l'attaque directement à part `claude-md-optimizer` (42)
2. Implémentation upstream MIT, ~50 lignes Node.js, déjà publiée sur npm
3. Réversible (revert sur `~/.claude/mcp.json`)
4. Indépendant des autres leviers caveman (output / compress / frontmatter)
5. Coût adoption : 1 module installer + 1 script bash + 1 protocole `_shared/`

**Débloque** :
- INTG-013 — module `--with-caveman-shrink` dans `catalog.go`
- INTG-014 — script `caveman-shrink-wrap.sh`
- INTG-015 — protocole `_shared/caveman-shrink-protocol.md`
- TOK-006 — politique wrapping (CLI > MCP > MCP+shrink)
- SPIKE-007 — re-run baseline après adoption (mesure réelle)

**Hors scope V1** :
- Auto-wrapping au moment de l'install (V2 — requiert `~/.claude/mcp.json` parser robuste, possible regex JSON merge unsafe)
- Compression des response bodies (V2 — délégué à RTK/Context Mode pour l'instant)
- Statusline badge cache-write (V2 — cf. upstream lifetime stats)
