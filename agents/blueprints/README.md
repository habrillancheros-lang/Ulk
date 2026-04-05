# Agent Blueprints

Les blueprints sont des recettes de workflow complètes qui orchestrent plusieurs agents ulk pour bootstrapper un type de projet de A à Z.

Contrairement aux bundles (groupes d'agents thématiques), un blueprint couvre un cycle de vie entier : découverte → spec → développement → déploiement.

## Blueprints disponibles

| Blueprint | ID | Stack | Description |
|-----------|----|-------|-------------|
| [SaaS](./saas.md) | ULK-026 | Next.js + Vercel + Neon | Bootstrap complet d'un SaaS : spec, DB, UI, coûts, deploy |

## Utilisation

Chaque blueprint documente :
- Les **prérequis CLI** nécessaires
- Le **workflow step-by-step** avec les invocations exactes
- Le **résultat attendu** (fichiers générés, état du repo)

Invoquer chaque agent via son invocation standard (`/ulk:nom` ou `bundle nom`).

## Installation

```bash
./install.sh    # Installe tous les agents ulk globalement
```
