---
name: bundle-backend
type: bundle
id: ULK-024
description: |
  Bundle Backend — regroupe les agents qualité et performance code :
  robocop (détection et fix d'erreurs), vision (audit code 8 dimensions), sargeras axe perf (Core Web Vitals, N+1, bundle).
  Utiliser pour auditer la qualité du code, corriger des erreurs, ou optimiser les performances.
agents:
  - ulk:robocop
  - ulk:vision
  - ulk:sargeras   # axe perf (absorbe l'ex-perf-auditor)
invocation: bundle backend or backend bundle
---

# Bundle Backend (ULK-024)

Regroupe les 3 agents de qualité code et performance pour couvrir le cycle complet : audit → correction → optimisation.

## Agents inclus

| Agent | Invocation | Rôle |
|-------|-----------|------|
| **Vision** | `/ulk:vision` | Audit code 8 dimensions (architecture, sécurité, dette, tests…) + simplification via `/simplify` |
| **Robocop** | `/ulk:robocop` | Détecte et corrige tous types d'erreurs : runtime, compilation, tests, linting, types |
| **Sargeras (axe perf)** | `/ulk:sargeras` | Audit performance (axe 4/10) : bundle size, Core Web Vitals, requêtes N+1, cache, memory leaks |

## Workflow typique

```
1. vision          → Audit code complet → rapport scoreé + liste de tâches
2. robocop         → Fix erreurs détectées (ou ciblé via GitHub issue)
3. sargeras (perf) → Métriques performance + plan d'optimisation priorisé
```

Vision et sargeras peuvent tourner en parallèle (c'est ce que fait blackemperor mode=audit).

## Installation

```bash
./install.sh    # Installe tous les agents ulk globalement
```
