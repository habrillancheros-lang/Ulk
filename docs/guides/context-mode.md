---
title: Context Mode — interception des outputs verbeux
description: Hook PostToolUse qui stocke les outputs > 2 K tokens dans SQLite et retourne un pointeur compact à Claude.
updated: 2026-05-14
phase: orchestrator
tags: [tokens, optimization, hook, sqlite, output]
status: active
related:
  - "[[CLAUDE.md]]"
  - "[[token-optimization]]"
  - "[[auto-dream]]"
  - "[[managed-agents]]"
---

# Context Mode — interception des outputs verbeux

> Hook `PostToolUse` qui intercepte les sorties de commandes dépassant un seuil, les stocke dans une base SQLite locale, et retourne à Claude un pointeur compact `[context-mode#<id>]`.
> Spike validant : `docs/09-research/spike-context-mode.md` (verdict ADOPT).

## TL;DR

- `gh pr list --json` (~35 K tokens) devient un pointeur `[context-mode#784e352c] 140000 bytes (~35000 tokens) stockés.`
- Économie mesurée : **−$8 à −$24/mois** sur les output tokens (5–9 % de la baseline).
- Skill `/context-mode` pour interroger la DB : `query <id>` · `list` · `stats` · `purge`.

## Pourquoi

Les outputs verbeux de certaines commandes (`gh pr list --json`, `gh issue list --json`, `terraform plan`, logs CI) gonflent inutilement le contexte Claude. Sur la baseline mensuelle ulk (1 849 898 output tokens — `docs/reports/token-baseline-2026-04.md`), 15–30 % des turns Bash sont concernés.

Plutôt que de retourner ces 35 K tokens au modèle (qui n'en consommera peut-être que 200), Context Mode :

1. Stocke le contenu brut dans `~/.claude/state/context-mode.sqlite` ;
2. Retourne un pointeur compact (~30 tokens) ;
3. Laisse Claude récupérer le contenu à la demande via la skill `/context-mode query <id>`.

> [!NOTE]
> Context Mode agit uniquement sur les **output tokens** ($56/mois, 16 % du budget ulk). Il **n'adresse pas** le cache write ($153/mois, 44 %) qui reste le poste dominant. À combiner avec l'optimisation `CLAUDE.md` (claude-md-optimizer 42) et `caveman-shrink` MCP proxy.

## Architecture

```
Bash / mcp__github__*  →  tool_response (volumineux)
                              │
                              ▼
                  hook PostToolUse (~/.claude/hooks/context-mode.sh)
                              │
                  ┌───────────┴───────────┐
                  ▼                       ▼
        size ≤ THRESHOLD          size > THRESHOLD
        (laisse passer)            (intercepte)
                                          │
                                          ▼
                          INSERT INTO entries (id, tool, ts, size, content)
                                          │
                                          ▼
                  retourne additionalContext = "[context-mode#<id>] ..."
                                          │
                                          ▼
                          Claude voit le pointeur, pas le contenu
                                          │
                                          ▼
                  À la demande : /context-mode query <id>
```

**Composants :**

| Composant | Rôle |
|-----------|------|
| `framework/tools/hooks/context-mode.sh` | Hook bash + Python (intercepte, stocke, retourne pointeur) |
| `.claude/hooks-examples/context-mode.json` | Recette à fusionner dans `~/.claude/settings.json` |
| `~/.claude/state/context-mode.sqlite` | DB locale (table `entries` : id, tool, created_at, byte_size, content) |
| `~/.claude/skills/context-mode/` | Skill `/context-mode` pour interroger la DB |

## Activation

```bash
./install.sh --with-context-mode
```

Cette commande :

1. Copie le hook : `framework/tools/hooks/context-mode.sh` → `~/.claude/hooks/context-mode.sh` (+ chmod +x)
2. Copie la recette : `.claude/hooks-examples/context-mode.json`
3. Copie la skill : `framework/community-skills/context-mode/` → `~/.claude/skills/context-mode/`
4. **Ne modifie pas** `~/.claude/settings.json`

**Étape manuelle** : fusionner le bloc `hooks.PostToolUse` du fichier exemple dans `~/.claude/settings.json`.

**Vérifications :**

```bash
command -v python3 && command -v sqlite3      # prérequis
ls ~/.claude/hooks/context-mode.sh
ls ~/.claude/skills/context-mode/SKILL.md
sqlite3 ~/.claude/state/context-mode.sqlite ".schema entries" 2>/dev/null
```

## Configuration

| Variable | Défaut | Effet |
|----------|--------|-------|
| `CONTEXT_MODE_THRESHOLD` | `8000` (octets, ~2 000 tokens) | Outputs sous ce seuil passent sans interception |

Pour ajuster en session : exporter `CONTEXT_MODE_THRESHOLD=16000` avant d'invoquer Claude Code.

**Cibles d'interception mesurées (spike SPIKE-001) :**

| Commande | Taille | Tokens | Intercepté ? |
|----------|--------|--------|--------------|
| `gh pr list --json` (10 PRs, champs riches) | 140 825 B | ~35 200 | ✅ |
| `gh issue list --json` (10 issues) | 14 555 B | ~3 600 | ✅ |
| `git log --stat -5` | 5 553 B | ~1 400 | ❌ (sous seuil) |
| `git log --oneline -20` | 1 447 B | ~360 | ❌ (sous seuil) |

## Usage

**Cas nominal** — l'utilisateur ne voit rien, Claude reçoit le pointeur :

```
gh pr list --limit 10 --json number,title,body
→ [context-mode#a1b2c3d4] 140000 bytes (~35000 tokens) stored. Tool: Bash.
  Query: sqlite3 ~/.claude/state/context-mode.sqlite "SELECT content FROM entries WHERE id='a1b2c3d4';"
```

**Interroger la DB via la skill :**

```bash
/context-mode query a1b2c3d4         # restaure le contenu d'une entrée
/context-mode list --limit 10        # liste les dernières entrées
/context-mode list --tool Bash       # filtre par outil
/context-mode stats                  # nombre d'entrées, taille totale, tokens économisés
/context-mode purge --older-than 7d  # supprime les entrées > 7 j
/context-mode purge --all            # vide la DB
```

**Inspection brute (debug) :**

```bash
sqlite3 ~/.claude/state/context-mode.sqlite "SELECT id, tool, byte_size, datetime(created_at,'unixepoch') FROM entries ORDER BY created_at DESC LIMIT 10;"
```

## Garde-fous et pièges

- **Fail-safe.** Toute erreur du hook (Python absent, SQLite verrouillée, JSON malformé) → `exit 0` silencieux, l'output passe sans modification. Le hook ne bloque jamais une commande.
- **Pas de leak.** La DB reste locale (`~/.claude/state/`), jamais transmise. Aucune télémétrie.
- **Sensibilité aux secrets.** Les outputs peuvent contenir des secrets (logs CI, `gh pr view` avec token affiché). La DB est en clair — protéger `~/.claude/state/` au niveau filesystem.
- **Piège : seuil trop bas.** `CONTEXT_MODE_THRESHOLD=2000` intercepte trop, multiplie les allers-retours `/context-mode query`. Garder le défaut 8 000 sauf cas mesuré.
- **Piège : pointeur non récupérable.** Si l'utilisateur lance `/clear` puis revient, le pointeur n'est plus dans le contexte — il faut connaître l'`<id>` (visible dans la DB). En pratique, peu impactant.
- **Limite : ne réduit pas les inputs.** Context Mode agit en sortie d'outil. Les inputs (lectures de fichiers, prompts) restent inchangés. Pour cela : `/symbols`, sub-agents (règle 3), `/compact` à 50 %.

## Mesures (SPIKE-001)

Baseline avril 2026 : 1 849 898 output tokens / mois → ~$56/mois.

| Scénario | % turns interceptés | Économie output | Économie coût |
|----------|--------------------|-----------------|---------------|
| Conservateur | 15 % | −269 K tokens | −$8,15/mois |
| Médian | 20 % | −359 K tokens | −$10,87/mois |
| Optimiste | 30 % | −538 K tokens | −$16,31/mois |

Avec interception des appels MCP GitHub : multiplicateur 1,5–2× → **−$12 à −$24/mois** estimé.

## Référence

- Spike : `docs/09-research/spike-context-mode.md` (SPIKE-001, verdict ADOPT)
- Hook : `framework/tools/hooks/context-mode.sh`
- Recette hook : `.claude/hooks-examples/context-mode.json`
- Skill : `framework/community-skills/context-mode/SKILL.md`
- Baseline : `docs/reports/token-baseline-2026-04.md`
- DB locale : `~/.claude/state/context-mode.sqlite`
- INTG-001 (hook prod) + INTG-002 (skill) — 2026-04-29
