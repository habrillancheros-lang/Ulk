---
marp: true
theme: default
paginate: true
size: 16:9
header: 'ulk · 86 agents pour Claude Code'
footer: 'math.drouet · 2026-04-25'
title: ulk — framework Claude Code
description: Présentation du framework ulk, 86 agents IA spécialisés
auteur: math.drouet
date: 2026-04-25
export: pptx-pdf
sources:
  - /Users/izo/Dev/Docs/Ulk/CLAUDE.md
  - /Users/izo/Dev/Docs/Ulk/framework/agents/registry.json
---

<!--
Export :
  marp deck-marp.md --pptx
  marp deck-marp.md --pdf
Compatible Slidev également (frontmatter à adapter).
-->

# ulk

## 86 agents IA spécialisés pour Claude Code

math.drouet · 2026-04-25

---

## Plan

1. Le problème
2. Claude Code, brièvement
3. Anatomie d'ulk
4. 10 agents majeurs
5. 3 use cases
6. Démo
7. Démarrer

---

## Le problème

Claude Code, livré seul, est puissant mais générique.

Sur un projet réel, on répète :

- Diagnostics (état repo, stack, tests, CI).
- Audits (sécu, a11y, dette).
- Pipelines de doc (spec → todo → README).
- Vérifications avant commit / release.

→ contexte gaspillé · résultats variables · dépendant de la mémoire humaine.

---

## La proposition d'ulk

**Un agent par tâche.** 86 agents.

Chaque agent est :

- un fichier markdown dans `framework/agents/`
- un protocole d'invocation (`/ulk:nom-agent`)
- une catégorie (orchestrators, audit, docs, …)
- une phase (define, plan, build, verify, review, ship)

Source : `framework/agents/registry.json` — `count: 86`

---

## Claude Code, brièvement (1/2)

Outil CLI Anthropic. Délégation de tâches de codage depuis le terminal.

Briques :

- **contexte** (limité, à protéger)
- **outils** (Read, Write, Edit, Bash, Glob, Grep, Task)
- **sub-agents** (contexte propre, retournent une synthèse)
- **slash-commands** (`/clear`, `/compact`, `/rewind`)

---

## Claude Code, brièvement (2/2)

- **skills** : dossiers `SKILL.md` que Claude lit avant exécution
- **plugins** : bundles installables (skills + commandes + MCP)
- **MCP** : protocole pour connecter à Figma, Linear, Notion, Vercel, etc.

Règle ulk : **CLI > MCP**. CLI dispo → 0 token réseau.

---

## Les 4 règles d'hygiène

| Règle | Quand |
|---|---|
| 1. `/rewind` au lieu de corriger | Claude part en dérive |
| 2. `/clear` quand on change de tâche | Nouvelle tâche = nouvelle session |
| 3. Sub-agents pour explos lourdes | Évite saturation |
| 4. `/compact` proactif à 50-60 % | Avant le compact auto à 80 % |

Source : `.claude/rules/session-practices.md`

---

## Anatomie d'ulk

```
framework/
├─ agents/         86 fichiers .md
├─ packages/       core (TS), status-board
├─ schemas/        JSON Schemas partagés
├─ cheatheet/      générateur doc (zéro dép)
├─ community-skills/  Figma, Swift, Flutter, …
└─ tools/          check-tools.sh, cli-registry.json
install.sh         install / uninstall / check
CLAUDE.md          instructions du repo
```

---

## Catégories d'agents

orchestrators · docs · audit · session · mobile · sync · routines · analyze · deploy · test · frontend · vps

**12 catégories. 86 agents. 7 phases.**

Phases : define · plan · build · verify · review · ship · orchestrator

Grille : `framework/agents/_shared/phase-grid.md`

---

## Top agents — vue d'ensemble

| # | Agent | Rôle |
|---|---|---|
| 25 | Bruce | Orchestrateur principal |
| 00 | Godspeed | Diagnostic projet |
| 50 | Tony | Stack + archi + timing |
| 58 | **Stark** | **Design system (NOUVEAU)** |
| 08 | 2b3 | Checkpoint commit |
| 45 | Sargeras | Audit 10 axes |
| 01 | Shuri | Pipeline doc |
| 11 | Robocop | Fix d'erreurs |
| 47 | Lovecraft | Mémoire Obsidian |
| 57 | Xavier | Vérif. contexte |
| 56 | Killbill | Cost killer |

---

## Bruce (25) — point d'entrée

```
/ulk:bruce
```

1. Détecte l'état du projet
2. Appelle Godspeed pour diagnostic
3. Route vers les agents adaptés (Tony, Shuri, Sargeras, …)

→ Le seul agent à connaître pour démarrer.

---

## Tony (50) — engineer-in-chief

```
/ulk:tony
```

Brief → questionnaire → recommandation :

- stack
- architecture
- timing

Modes : from-scratch · audit stack existante.
Handoff auto vers Shuri (01).

---

## Shuri (01) — pipeline doc

```
/ulk:shuri
```

- `docs/spec.md` (frontmatter + sections)
- `docs/todo.md` (Monoboard Kanban)
- sync vers `CLAUDE.md` et `README.md`

→ doc cohérente sans effort manuel.

---

## Sargeras (45) — audit 10 axes

```
/ulk:sargeras
```

Sécurité · Performance · Archi · Tests · Doc · Code quality · CI/CD · A11y · Coûts · Conformité

Sortie : rapport markdown avec scores 0-100 + violations + priorités.

→ Recommandé en routine cloud hebdo.

---

## 2b3 (08) — checkpoint

```
/ulk:2b3
```

- `git status` propre
- `docs/todo.md` mis à jour
- mémoire capturée (vault)
- message de commit (LLM local apfel/ollama → 0 token Claude)

Avant tout `/clear`.

---

## Killbill (56) — cost killer

```
/ulk:killbill           # dry-run
/ulk:killbill --execute # killswitch réel
```

Audite Vercel + GitHub + Neon.
Chiffre le gaspillage.
Exécute pause/suppression.

→ Audit mensuel recommandé.

---

## Xavier (57) — contexte de travail

```
/ulk:xavier
```

Vérifie : repo · comptes (GitHub, Vercel, npm) · machine · restrictions.

Hook opt-in `--with-xavier-hook` → carte contexte au démarrage de session, **0 token Claude**.

---

## Lovecraft (47) — mémoire entre sessions

```
/ulk:lovecraft memory capture     # MEMORY.md → vault
/ulk:lovecraft memory distribute  # vault → CLAUDE.md
/ulk:lovecraft memory surface     # résumé read-only
```

Auto-intégré : 2b3 capture · Godspeed surface · Gandalf audite santé.

---

## Stark (58) — designer-en-chef · NOUVEAU

```
/ulk:stark
```

Brief / URL / screenshots / codebase → design system complet via la skill **Hue**.

Sortie :

- `design-model.yaml` (palette, typo, espacement, radii)
- `tokens.css`
- 6 composants prévisualisés en HTML statique
- Handoff vers Brique (01 frontend) pour implémentation

→ Démontré dans le use case `Insta → Astro` (vidéo).

---

## Godspeed (00) + Robocop (11)

**Godspeed** — diagnostic rapide, scanne stack/état/dette. Sous-agent de Bruce.

**Robocop** — détective d'erreurs (runtime, build, tests, lint). Cloud routine `check_suite.completed` (failed) → auto-fix CI rouge.

---

## Use case 1 — Insta → Astro blog (1 prompt)

```
/ulk:bruce je veux construire un outil qui transforme un compte
Instagram en blog Astro déployable. Brief, archi, design system
depuis le visuel du compte, code, audit, déploiement. Tu pilotes.
```

Enchaînement automatique :

```
Bruce → Godspeed → Tony → Stark → Shuri → project-decomposer
→ implémentation → 2b3 → Sargeras → Killbill → Xavier → vercel --prod
→ Routine 53 (cloud routines)
```

→ Vidéo de démo : ~24 min.

---

## Use case 2 — Audit projet existant

```
/ulk:bruce       # cartographie
/ulk:strange     # doc reverse depuis le code
/ulk:sargeras    # audit 10 axes
/ulk:ed209       # audit sécu dédié
/ulk:killbill    # audit coûts (dry-run)
/context-audit   # token waste + santé
/ulk:blackemperor # synthèse
/ulk:shuri       # pousse les fixes dans todo.md
```

---

## Use case 3 — Workflow quotidien

**Matin**

```
/ulk:xavier
/ulk:lovecraft memory surface
/ulk:godspeed
```

**Pendant**

- 1 tâche / session
- sub-agents pour explos lourdes
- `/compact` proactif à 50-60 %
- Robocop si erreur

**Soir**

```
/ulk:2b3
/clear
```

---

## Cloud routines

Sessions autonomes sans machine locale (agent Routine 53).

| Trigger | Agent |
|---|---|
| daily 18 h | 2b3 (checkpoint) |
| weekly | Godspeed + Sargeras |
| `check_suite.completed` failed | Robocop / CI Guard |
| daily 8 h | Lovecraft (surface) |
| monthly | ED-209 |

---

## Démarrer

```bash
git clone https://github.com/izo/ulk
cd ulk
./install.sh
```

Variantes :

- `--with-vps` · `--with-teams`
- `--with-figma-mcp`
- `--with-memory-loop`
- `--with-xavier-hook`
- `--dry-run`

---

## Pour qui

- **Dév solo** : remplace le brain-dump quotidien.
- **Équipe** : vocabulaire partagé (`/ulk:bruce`, `/ulk:sargeras`).
- **Tech lead** : audits récurrents · contrôle coût cloud · contrôle contexte.

---

## Ce qu'ulk n'est pas

- Pas un fork de Claude Code.
- Pas un produit fermé.
- Pas une dépendance lourde.

Surcouche markdown + scripts d'install. Tout est dans `~/.claude/` après `./install.sh`.

---

## Ressources

- Repo : `https://izo.github.io/ulk/`
- Doc agents : `framework/agents/registry.json`
- Skill audit contexte : `/context-audit`
- Mastery tips : `framework/agents/_shared/claude-code-mastery.md`

---

## Merci

Questions ?

`math.drouet@gmail.com`
