---
title: Token Optimization — Guide ulk
type: guide
tags: [tokens, optimization, guide, INTG-015]
created: 2026-04-29
updated: 2026-04-29
status: active
baseline: "$352,90/mois · 258M tokens (avril 2026) — docs/reports/token-baseline-2026-04.md"
---

# Token Optimization — Guide ulk

> Leviers actifs sur le projet ulk. Baseline : **~$353/mois** (avril 2026).
> Pour chaque levier : verdict, gain mesuré, invocation.

---

## 1. Hygiène de contexte (4 règles — socle obligatoire)

> Référence : `framework/agents/_shared/context-hygiene-protocol.md`
> Sans ces règles, aucun outil de compression ne compense le context rot.

| # | Règle | Trigger | Gain estimé |
|---|-------|---------|-------------|
| 1 | **`/rewind`** au lieu de corriger | Claude dérive ou propose la mauvaise approche | Évite 1–5K tokens de tentatives correctives |
| 2 | **`/clear`** au changement de tâche | Nouvelle tâche sans rapport avec la précédente | Repart à zéro — contexte propre |
| 3 | **Sub-agents** pour explorations lourdes | Lecture multi-fichiers, grep codebase | Contexte principal intact — synthèse seule retournée |
| 4 | **`/compact` proactif à 50–60%** | `context > 50%` (voir statusline ou `/context`) | Évite la dérive des 80% — préserve les décisions clés |

**Checklist avant `/compact`** : nommer ce qui doit être préservé (décisions, fichiers en cours, bug courant) et ce qui peut être oublié (pistes abandonnées).

---

## 2. Heuristiques de concision (tous les agents)

> Référence : `CLAUDE.md` § Concision · `framework/agents/_shared/base-rules.md` § Concision
> Source : Anthropic output efficiency guidelines + mesures ulk (SPIKE-004).

| Anti-pattern | Impact | Remplacement |
|-------------|--------|-------------|
| Préambule ("Je vais maintenant faire X...") | +20–80 tok/phase | Faire X directement |
| Résumé transitoire ("J'ai fait X, je vais Y...") | +30–100 tok | Résultat de X, continuer |
| Récap final après commit/diff | +50–200 tok | [Rien — le diff suffit] |
| Répéter le problème avant de résoudre | +40–120 tok | Résoudre directement |
| Hedging ("Il semblerait que...") | +10–30 tok | Assertion directe |
| "Comme mentionné précédemment..." | +10–20 tok | Référence par ID/titre |

**Règle** : status de phase → 1 ligne ou tableau · confirmation → ✅/❌ + raison courte.

**Exception** : décision architecturale · erreur bloquante · sécurité → verbosité intégrale.

---

## 3. RTK — Compression outputs commandes (base — toujours actif)

> Verdict : ✅ **ADOPT** (base ulk depuis 2026-04-27)
> Gain : **−60 à −90%** sur les outputs de commandes verbose.

```bash
# Usage : rtk proxy <cmd>
rtk proxy git log --stat -20
rtk proxy gh pr list --json
rtk proxy npm test
rtk proxy terraform plan

# Stats cumulées
rtk gain
rtk gain --history
```

**Whitelist hook** : le hook `rtk-compress.sh` (PostToolUse) suggère `rtk proxy` pour les commandes dépassant le seuil. Actif en base — aucune option requise.

**Install** : `brew install rtk` · `curl -fsSL https://raw.githubusercontent.com/rtk-ai/rtk/refs/heads/master/install.sh | sh`

---

## 4. Context Mode — Stockage outputs verbeux (opt-in)

> Verdict : ✅ **ADOPT** — SPIKE-001
> Gain : **−$8 à −$24/mois** (~5–14% baseline) sur les output tokens.
> Spike : `docs/research/spike-context-mode.md`

**Principe** : hook PostToolUse intercepte les outputs > 8 KB (`Bash`, `mcp__github__*`) et les stocke dans SQLite. Le contexte reçoit un pointeur compact au lieu du contenu brut.

```
gh pr list --json (140 KB)
    ↓ hook
[context-mode#784e352c] 140000 bytes (~35000 tokens) stockés.
Pour accéder : /context-mode query 784e352c
```

**Activation** :

```bash
./install.sh --with-context-mode
```

**Skill `/context-mode`** :

```
/context-mode query <id>    # Récupérer un résultat stocké
/context-mode list          # Voir les N derniers
/context-mode stats         # Taux d'interception, tokens économisés
/context-mode purge --older-than 7d
```

---

## 5. /symbols — Navigation LSP (opt-in)

> Verdict : ✅ **ADOPT-CONDITIONAL** — SPIKE-003
> Gain : **−43% à −74%** sur les fichiers TypeScript/JavaScript > 150 lignes.
> Spike : `docs/research/spike-token-savior.md`

**Principe** : au lieu de lire un fichier entier pour trouver une fonction, interroger le language server. Retourne signatures, types, et références sans charger le fichier complet.

```
/symbols list <fichier>           # Liste tous les symboles
/symbols view <fichier> <symbole> # Corps du symbole uniquement
/symbols refs <fichier> <symbole> # Références dans le codebase
```

**Règle de fallback** : si `documentSymbol` retourne 0 symboles (fichier barrel/re-export) → `Read` directement.

**Activation** :

```bash
npm install -g typescript-language-server typescript
# La skill est bundlée dans ~/.claude/skills/symbols/ par défaut
```

**Agents concernés** : vision (05), sargeras (45), robocop (11) — hints injectés (INTG-011).

---

## 6. /caveman — Mode output télégraphique (opt-in)

> Verdict : ✅ **ADOPT-CONDITIONAL** — SPIKE-004
> Gain : **−79%** tokens sur rapports de phase · **−18 à −24%** session complète.
> Spike : `docs/research/spike-caveman.md`

**Principe** : injecte un system prompt qui force le mode terse sur tous les rapports Claude.

```
/caveman        # Activer pour la session
/caveman off    # Désactiver
```

**Intégration per-agent** (frontmatter) :

```yaml
---
name: my-agent
caveman: true   # CAVEMAN_PROMPT préfixé dans le content final
---
```

**Règle** : clean → caveman partout. Phase bloquante (❌ typecheck) ou 🚨 sécurité → revenir au mode normal pour cette phase uniquement.

**Activation** :

```bash
./install.sh --with-caveman-output-skill
```

---

## 7. Récapitulatif — Verdicts et gains

| Levier | Verdict | Gain mesuré | Effort install | Prérequis |
|--------|---------|-------------|---------------|-----------|
| **Règles contexte** | ✅ obligatoire | Fondamental | 0 | — |
| **Heuristiques concision** | ✅ obligatoire | −20 à −200 tok/turn | 0 | — |
| **RTK** | ✅ base | −60 à −90% cmds | `brew install rtk` | — |
| **Context Mode** | ✅ opt-in | −$8 à −$24/mois | `--with-context-mode` | sqlite3, python3 |
| **/symbols** | ✅ opt-in | −43 à −74% (TS/JS > 150L) | bundlé + `npm i -g ts-server` | Node.js |
| **/caveman** | ✅ opt-in | −79% rapports | `--with-caveman-output-skill` | — |
| MCP cache | ⚠️ DEFER | $0.34–$10/mois | L | CLI-first déjà actif |

---

## 8. Pile optimale recommandée

```bash
# Installation de base (RTK déjà inclus)
./install.sh --with-context-mode --with-caveman-output-skill

# Prérequis /symbols
npm install -g typescript-language-server typescript

# En session — activer caveman
/caveman

# Surveiller le contexte
gandalf status    # zone verte/orange/rouge
/compact          # à 50-60%, avec instruction de préservation
```

**Gain combiné estimé** : −$40 à −$80/mois sur la baseline ulk (~11–23%).

---

## Références

| Ressource | Contenu |
|-----------|---------|
| `docs/reports/token-baseline-2026-04.md` | Baseline mesurée (INTG-017) |
| `docs/research/spike-context-mode.md` | Mesures détaillées Context Mode |
| `docs/research/spike-token-savior.md` | Mesures LSP /symbols |
| `docs/research/spike-caveman.md` | Mesures caveman output |
| `docs/research/spike-mcp-cache.md` | MCP cache (DEFER) |
| `framework/agents/_shared/context-hygiene-protocol.md` | 4 règles détaillées |
| `framework/agents/_shared/base-rules.md` § Concision | Heuristiques agents |
| `framework/tools/cli-registry.json` | Registry CLIs (RTK, rtk, etc.) |
