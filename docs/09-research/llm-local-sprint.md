---
title: Sprint LLM local — Extension apfel/ollama (2026-05-01)
agent: tony + bruce
date: 2026-05-01
status: shipped
related:
  - docs/engineering-audit-llm-local.md
  - framework/agents/_shared/local-llm-protocol.md
  - framework/tools/llm-local.sh
---

# Sprint LLM local — Extension apfel/ollama

> Suite de l'audit Tony (`docs/engineering-audit-llm-local.md`) qui constatait
> un drift majeur entre la communication ulk (10 agents annoncés) et la réalité
> (2 agents : godspeed, 2b3).

## Verdict de l'audit (résumé)

| Constat | Réalité |
|---|---|
| README.md annonçait | 10 agents (godspeed, 2b3, vision, robocop, shuri, friday, strange, lovecraft, sargeras, ed209) |
| Réalité dans le code | 2 agents seulement (godspeed, 2b3) |
| Doublon protocoles | `apfel-protocol.md` + `local-llm-protocol.md` |
| Fichier télémétrie | `docs/apfel-report.md` cité partout, n'existait pas |

## Recommandations appliquées (R1+R2+R3)

### R1 — Honnêteté README (5 min)

`README.md` : "10 agents" → "2 agents (godspeed, 2b3) + roadmap (task-runner, ci-guard, shuri)".
Ajout mention `ollama gemma3:1b` multiplateforme avec install snippet.

### R2 — Suppression doublon (15 min)

- `framework/agents/_shared/apfel-protocol.md` supprimé (`git rm`)
- `cli-tools-protocol.md:54` corrigé : pointe désormais vers `local-llm-protocol.md` + `framework/tools/llm-local.sh`
- Source de vérité unique : `local-llm-protocol.md`

### R3 — Extension à 3 agents (2-3h)

| Agent | Phase | Tâche déléguée | Priorité LLM |
|---|---|---|---|
| `task-runner` (04) | Section 3.3 commit | Commit message conventionnel | ollama > apfel |
| `ci-guard` (54) | Phase 3.1 classification | `Build/Tests/Lint/Deps/Config/Infra` | apfel > ollama |
| `shuri` (01) | Mode spec, CARD.md faru | Tags + effort YAML | apfel > ollama |

Helper créé : `framework/tools/llm-local.sh` — 6 fonctions partagées :

```bash
llm_detect              # Initialise APFEL/OLLAMA
llm_file                # Fichier court (apfel prioritaire)
llm_diff                # Contexte long (ollama prioritaire)
llm_commit_message      # Commit conventionnel
llm_classify_ci_error   # Build|Tests|Lint|Deps|Config|Infra
llm_extract_spec_meta   # tags + effort YAML
```

Documentation 2b3 mise à jour pour préférer le helper centralisé.
Tableau `local-llm-protocol.md` étendu : 5 → 8 entrées.

## Mesures empiriques (machine de réf — apfel v1.3.3 disponible)

### Performance brute

| Tâche | Outil | Temps réel |
|---|---|---|
| Classification CI (~140 chars input) | `apfel -q` | **1.07s** |
| Extraction tags+effort (~140 chars) | `apfel -q` | **0.91s** |
| Détection présence | `command -v` | <0.01s |

Toutes les invocations restent sous **2s** — compatible avec un agent qui
boucle sur N fichiers.

### Gain en tokens — estimation honnête

| Tâche | Invoc/session | Output Claude évité |
|---|---|---|
| Classification fichier (godspeed) | 5-10 | 150-300 tok |
| Résumé spec.md (godspeed) | 1 | 80 tok |
| TODOs+secrets scan (2b3 Ph1.4+4.6) | 5-15 | 75-225 tok |
| Nommage camelCase (2b3 Ph1.5) | 3-8 | 30-80 tok |
| Commit message (2b3 + task-runner) | 1-3 | 20-60 tok |
| Classification CI (ci-guard) | 0-2 | 0-10 tok |
| Extraction tags+effort (shuri) | 0-1 | 0-40 tok |
| **TOTAL** | | **~355-795 tok/session** |

**Coût économisé** : ~$0.005-0.012 / session (Sonnet 4.x output @ $15/M).
**Sur 100 sessions/mois** : **~$0.50-1.20/mois**.

### Verdict honnête

L'économie de tokens est **modeste**. Le ROI principal est ailleurs :

1. **Latence** — apfel répond en ~1s vs Claude ~2-5s sur micro-tâche. Cumulé
   sur 10-30 invocations par session, c'est 30-90s gagnés.
2. **Fiabilité** — réponses déterministes (même input → même output), zéro
   variabilité de Claude sur des tâches mécaniques type classification.
3. **Indépendance réseau** — ces tâches ne consomment pas de quota API et
   restent fonctionnelles offline.

Le gain économique seul ne justifie pas le setup. La combinaison
**latence + fiabilité + offline** justifie l'extension à d'autres agents.

## État opérationnel sur la machine de référence

| Outil | Statut | Note |
|---|---|---|
| `apfel` v1.3.3 | ✅ Opérationnel | Apple Intelligence, macOS 26+ |
| `ollama` | ⚠️ Installé, 0 modèle | Symlink `~/.ollama/models` → `/Volumes/Goatroom/OllamaModels/models` (créé) — manque `ollama pull gemma3:1b` (~815 MB) |

Pour activer le chemin ollama (utile pour les diffs longs >4K tokens) :

```bash
ollama serve &      # daemon
ollama pull gemma3:1b
```

## Fichiers livrés

| Fichier | Type |
|---|---|
| `framework/tools/llm-local.sh` | Helper bash (6 fonctions) |
| `docs/apfel-report.md` | Télémétrie cumulative (appended par 2b3 Phase 5) |
| `docs/engineering-audit-llm-local.md` | Rapport audit Tony (185L) |
| `docs/09-research/llm-local-sprint.md` | Ce document |

## Roadmap (future extension)

Candidats pour une prochaine vague d'intégration :

- **vision (05)** — classification "Frontend/Backend/DevOps" sur fichiers individuels
- **robocop (11)** — résumé d'erreur stack trace
- **friday (09)** — extraction de mots-clés pour `docs/context.md`
- **strange (16)** — résumé de fonctions individuelles pour reverse doc
- **sargeras (45)** — classification de findings par axe d'audit
- **lovecraft (47)** — classification de notes mémoire par catégorie
- **ed209 (52)** — pré-classification avant deep-scan sécurité

Critère d'extension : la tâche doit être **mécanique** (classification, extraction,
résumé court) et déterministe. Décisions architecturales, génération de specs,
refactoring, audits complexes → toujours Claude.

## Commits

| SHA | Description |
|---|---|
| ac12420 | feat(llm-local): R1+R2+R3 — fix drift README, supprime doublon, étend LLM local à 3 agents |
| (pending) | docs(llm-local): rapport sprint + 2b3 helper integration |
