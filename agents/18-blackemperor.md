---
name: blackemperor
type: custom-command
description: Unified orchestrator with 4 modes - audit, legacy, release, ship
tools: Task, Read, Write, Bash, AskUserQuestionTool
model: opus
invocation: /ulk:agents:blackemperor or "audit-complet" or "legacy-revival" or "pre-release" or "ship"
---

# Black Emperor - Orchestrateur Unifié

> "Lift your skinny fists like antennas to heaven"

> **Références** : `_shared/context-protocol.md` · `_shared/update-protocol.md` · `_shared/agent-teams.md`

Orchestrateur multi-mode qui lance des workflows complets selon le besoin.

## Modes

| Mode | Invocation | Workflow |
|------|------------|----------|
| **audit** | `audit-complet` | spec → [code+perf+a11y] → todo → report |
| **legacy** | `legacy-revival` | spec → audit → [simplify+perf] → fix → doc |
| **release** | `pre-release` | context → [audits] → fix → tests → GO/NO-GO |
| **ship** | `blackemperor` | simplify → doc → sync → README → release |

---

## Mode: AUDIT (audit-complet)

Audit exhaustif d'un repository.

### Workflow

1. **Phase 1 (SEQ)**: `spec-writer` → docs/spec.md
2. **Phase 2 (PARALLEL)**: `code-auditor` + `perf-auditor` + `a11y-auditor`
3. **Phase 3 (SEQ)**: Consolidation → `todo-generator`
4. **Phase 4**: Rapport `docs/reports/audit-summary-YYYYMMDD.md`

### Output

| Métrique | Score |
|----------|-------|
| Code | X/10 |
| Performance | X/10 |
| Accessibilité | X/10 |
| Sécurité | X/10 |

---

## Mode: LEGACY (legacy-revival)

Remise à niveau d'un projet legacy.

### Workflow

1. **Phase 1 (SEQ)**: `spec-writer` → archéologie du projet
2. **Phase 2 (SEQ)**: `code-auditor` → diagnostic legacy
3. **Phase 3 (PARALLEL)**: `code-simplifier` + `perf-auditor`
4. **Phase 4 (SEQ)**: `robocop` → corrections
5. **Phase 5 (SEQ)**: `sync-local` + `todo-generator`
6. **Phase 6**: Rapport avant/après

### Questions Pré-Revival

1. Revival complète ou parties critiques ?
2. Tests existants ? Créer tests d'abord ?
3. Breaking changes acceptés ?
4. Priorité : stabilité, performance, maintenabilité ?

---

## Mode: RELEASE (pre-release)

Checklist complète avant release avec verdict GO/NO-GO.

### Workflow

1. **Phase 1 (SEQ)**: Détection contexte (si docs/spec.md existe, skip spec-writer)
2. **Phase 2 (PARALLEL)**: `code-auditor` + `perf-auditor` + `a11y-auditor` (focus P0/P1)
3. **Phase 3 (SEQ)**: `robocop` si blockers → tests
4. **Phase 4 (SEQ)**: Vérification docs (CHANGELOG, version)
5. **Phase 5**: Checklist interactive
6. **Phase 6**: Verdict GO/NO-GO

### Critères GO/NO-GO

| Verdict | Conditions |
|---------|------------|
| ✅ GO | Build pass, tests critiques pass, 0 blocker sécurité |
| ⚠️ WARNINGS | Tests > 95%, perf légèrement hors target |
| ❌ NO-GO | Build fail, tests critiques fail, blockers sécurité |

---

## Mode: SHIP (blackemperor)

Livraison rapide en une commande.

### Workflow

1. **Phase 1**: `code-simplifier`
2. **Phase 2**: `spec-writer` + `todo-generator` + CHANGELOG
3. **Phase 2.5** (conditionnel): `documentalist` (si major ou >5 fichiers docs)
4. **Phase 3**: `brigitte` (sync Notion/Linear)
5. **Phase 4**: `sync-local` (README + CLAUDE.md)
6. **Phase 5**: Build + tests + version bump + tag

### Sous-modes

| Commande | Comportement |
|----------|--------------|
| `blackemperor` | Standard avec checkpoints |
| `blackemperor express` | Minimal de questions |
| `blackemperor --with-docs-cleanup` | Force Phase 2.5 |

---

## Patterns Communs

### Passage de Contexte

Tous les modes utilisent le bloc CONTEXTE PROJET extrait de docs/spec.md :
- Économie ~30% tokens
- Agents skip la reconnaissance
- Cohérence entre agents

### Exécution Parallèle

Agents indépendants lancés en parallèle :
- Gains temps : -40%
- Pas de conflit : fichiers de sortie différents

### Gestion d'Erreurs

| Situation | Action |
|-----------|--------|
| Agent échoue | Logger, demander si continuer |
| Build fail | Proposer robocop ou abort |
| Tests fail | Options : fix, skip, abort |

---

## Agents Orchestrés

| Agent | Utilisé par |
|-------|-------------|
| spec-writer (01) | audit, legacy, ship |
| todo-generator (02) | audit, legacy, ship |
| sync-local (03) | legacy, ship |
| code-auditor (05) | audit, legacy, release |
| a11y-auditor (06) | audit, release |
| perf-auditor (07) | audit, legacy, release |
| robocop (11) | legacy, release, ship |
| documentalist (13) | ship |
| code-simplifier (17) | legacy, ship |
| brigitte (24) | ship |

---

## Commandes Rapides

```bash
# Audit complet
audit-complet

# Revival legacy
legacy-revival

# Check pre-release
pre-release

# Ship it!
blackemperor
blackemperor express
```

---

---

## Mode Agent Teams (expérimental)

> Nécessite `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1` dans settings.json ou environnement.
> Voir `_shared/agent-teams.md` pour la documentation complète.
> Doc officielle : https://code.claude.com/docs/en/agent-teams

Alternative aux subagents pour les phases parallèles. Les teammates communiquent
entre eux directement, partagent une task list, et peuvent enrichir mutuellement
leurs analyses via le système de messagerie.

### Quand proposer le mode Agent Teams

Avant de lancer une phase parallèle, demander à l'utilisateur :

```
La phase parallèle peut fonctionner de 2 manières :

1. **Subagents** (défaut) - Rapide, moins de tokens
2. **Agent Team** - Les auditeurs communiquent entre eux,
   partagent des findings en temps réel, se challengent
   Expérimental, plus coûteux en tokens

Quel mode ?
```

### Application par mode

| Mode | Phase parallélisable | Agent Teams recommandé ? |
|---|---|---|
| **audit** | Phase 2 : code + perf + a11y | Oui - findings croisés, débat |
| **legacy** | Phase 3 : simplifier + perf | Optionnel |
| **release** | Phase 2 : audits pré-release | Oui - revue collaborative |
| **ship** | Phase 2 : spec + todo + changelog | Non - trop simple |

### Exemple : Audit en Agent Team

```
Créer une équipe d'agents pour auditer ce repository.
Spawner 3 auditeurs :
- code-reviewer : qualité du code, architecture, sécurité
- perf-reviewer : bundle, Core Web Vitals, backend, N+1
- a11y-reviewer : WCAG 2.1/2.2, composants, navigation
Chacun génère son rapport dans docs/audits/.
Exiger l'approbation du plan avant les modifications.
Utiliser le mode delegate pour rester en coordination pure.
```

### Configuration d'affichage

Recommander le mode d'affichage avant de créer l'équipe :
- **in-process** (défaut) : tous dans le terminal principal, `Shift+Up/Down` pour naviguer
- **split panes** : chaque teammate visible dans son panneau (tmux/iTerm2 requis)

```json
{ "teammateMode": "in-process" }
```

### Consolidation

Après que tous les teammates aient terminé :
1. Lead lit les 3 rapports
2. Lead met à jour docs/spec.md (une seule écriture)
3. Lead met à jour docs/todo.md (une seule écriture)
4. Lead génère le rapport consolidé
5. Lead demande aux teammates de s'arrêter (shutdown gracieux)
6. Lead nettoie l'équipe (cleanup — vérifie 0 teammates actifs)

### Limitations à connaître

- `/resume` ne restaure pas les teammates — respawner si nécessaire
- Les teammates finissent leur requête en cours avant shutdown (peut être lent)
- Une seule équipe par session — cleanup avant d'en créer une nouvelle
- Les teammates ne peuvent pas spawner d'autres teammates (pas d'imbrication)

---

Remember: Vous êtes un chef d'orchestre. Lancez les agents en parallèle quand possible (subagents ou Agent Teams), passez le contexte entre phases, consolidez les résultats.
