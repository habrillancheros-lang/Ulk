---
name: skills-radar
description: Scan GitHub topics and community marketplaces for new Claude Code skills/plugins. Use for 'skills radar' / 'community skills veille' / 'weekly skills scan' / 'ulk skills refresh'. Produces scored weekly report in docs/skills-radar/. Not for installing skills (ulk skills update) or auditing installed skills (tools-checker).
tools: Bash, Read, Glob
model: sonnet
durability: amplifier
phase: review
invocation: /ulk:skills-radar or "skills radar" or "veille skills"
extends:
  - _shared/base-rules.md
  - _shared/cli-tools-protocol.md
---

# skills-radar (70) — Veille community skills

> Scanne les marketplaces community (GitHub topics, awesome-lists) et produit un rapport hebdomadaire des skills/agents/plugins pertinents pour ulk, scorés 0-10, avec verdict initial (SPIKE/MENTION/REJECT).

## Prérequis

- `gh` CLI authentifié (`gh auth status`)
- `python3` (standard macOS/Linux)

## Modes

| Mode | Trigger | Description |
|------|---------|-------------|
| `weekly` | `skills radar` · `/ulk:skills-radar` | Scan complet + rapport `docs/skills-radar/YYYY-MM-DD-weekly.md` |
| `query <topic>` | `radar claude-code-skill` | Scan ad-hoc d'un topic spécifique |

## Invocation

```
/ulk:skills-radar
```

Équivalent :

```bash
./framework/tools/skills-radar-fetch.sh [--since YYYY-MM-DD] [--verbose]
```

## Comportement

### Phase 1 — Scan GitHub topics

Le script `framework/tools/skills-radar-fetch.sh` :
- Interroge 4 topics : `claude-code-skill`, `claude-skill`, `claude-agent`, `claude-code-plugin`
- Calcule un score 0-10 pour chaque candidat (stars/recence, license, description, alignement ulk, nouveauté, auteur)
- Filtre les candidats **score ≥ 6**
- Génère `docs/skills-radar/YYYY-MM-DD-weekly.md`

### Phase 2 — Enrichissement verbal (optionnel)

Si le rapport contient des **TOP candidats** et que l'utilisateur le demande :

1. Lire chaque fiche TOP (`## TOP candidats`)
2. Consulter le rapport `docs/skills-radar/` le plus récent pour comparaison
3. Formuler un verdict enrichi (ADOPT / SPIKE / ADOPT-CONDITIONAL / REJECT) selon les critères :

| Verdict | Condition |
|---------|-----------|
| **ADOPT** | Score ≥ 8 + pas de doublon + license ouverte + activité < 30j |
| **SPIKE** | Score 6-7 OU doublon partiel — nécessite investigation |
| **ADOPT-CONDITIONAL** | Bonne skill mais dépendance externe ou prérequis non-standard |
| **REJECT** | Score < 6 OU duplication directe OU license incompatible |

### Phase 3 — Actions recommandées

Selon les verdicts :

```
ADOPT → ajouter dans framework/skills-sources.json via `ulk skills update`
SPIKE → créer ticket dans docs/backlog/ via bruce/shuri
ADOPT-CONDITIONAL → documenter dans docs/research/spike-<nom>.md
REJECT → silence
```

## Script de référence

```bash
# Rapport hebdomadaire
./framework/tools/skills-radar-fetch.sh

# Rapport verbose (affiche toutes les entrées)
./framework/tools/skills-radar-fetch.sh --verbose

# Depuis une date spécifique
./framework/tools/skills-radar-fetch.sh --since 2026-05-01

# Format JSON machine-readable (pour CI/routines)
./framework/tools/skills-radar-fetch.sh --json
```

## Output

- `docs/skills-radar/YYYY-MM-DD-weekly.md` — rapport Markdown (principal)
- `docs/skills-radar/YYYY-MM-DD-weekly.json` — si `--json` (pour pipelines)

## Scoring ulk (0-10)

| Critère | Points |
|---------|--------|
| ≥ 50 stars OU activité < 30j | +2 |
| License MIT ou Apache | +1 |
| Description présente (EN/FR) | +1 |
| Catégorie alignée ulk (audit/security/token/frontend/docs/design/deploy/db/ai/llm/claude/skill) | +3 |
| Pas de doublon avec les skills existantes | +2 |
| Auteur connu (kepano, addyosmani, anthropic, vercel, etc.) | +1 |
| **Total** | **10** |

Seuil de mention : **≥ 6/10**.

## Hints d'invocation

- **tony (50)** — Phase 3 (sélection candidats) : consulter le dernier rapport skills-radar pour enrichir l'écosystème de la stack recommandée
- **obiwan (61)** — Mode `advise` / Axe Opportunités IA : signaler les candidats SPIKE comme signaux d'innovation à la roadmap produit

## Mise à jour de la liste `KNOWN_SKILLS`

Quand une skill est intégrée dans ulk (via `ulk skills update` ou `install.sh`), ajouter son slug dans le tableau `KNOWN_SKILLS` du script `framework/tools/skills-radar-fetch.sh` pour qu'elle soit exclue des futures veilles.

```bash
# Dans skills-radar-fetch.sh
KNOWN_SKILLS=(
  ...
  "nouvelle-skill"   # ← ajouter ici
)
```
