---
name: blueprint-saas
type: blueprint
id: ULK-026
description: |
  Blueprint SaaS — recette complète pour bootstrapper un projet SaaS
  avec Next.js, Vercel et Neon. De la découverte au premier déploiement.
stack:
  - Next.js 15 (App Router)
  - Vercel (hosting + edge)
  - Neon (PostgreSQL serverless)
  - shadcn/ui + Tailwind CSS
agents-used:
  - ulk:bruce
  - ulk:shuri
  - bundle:backend (ulk:vision · ulk:robocop · ulk:sargeras axe perf)
  - bundle:frontend (ulk:brique · ulk:frontend-qa · ulk:visual-auditor)
  - ulk:picsou
  - ulk:deploy:vercel
  - ulk:2b3
---

# Blueprint SaaS (ULK-026)

Ce blueprint orchestre les agents ulk pour bootstrapper un SaaS complet sur la stack Next.js + Vercel + Neon : de la découverte produit jusqu'au premier déploiement en production, en passant par la génération du schéma DB, des routes API, des composants UI et l'estimation des coûts d'hébergement.

## Prérequis

| Outil | Rôle | Vérification |
|-------|------|-------------|
| `gh` | GitHub — créer le repo, issues, PRs | `gh auth status` |
| `vercel` | Déploiement + env vars | `vercel whoami` |
| `neonctl` | Base de données PostgreSQL serverless | `neonctl me` |

```bash
# Installer les CLI manquants
npm i -g vercel
brew install gh neonctl
```

## Workflow

### 1. Discovery + spec
```
/ulk:bruce "nouveau projet SaaS [nom]"
```
Bruce diagnostique l'état du projet, pose les questions produit clés et orchestre la suite.

### 2. Spec + todo
```
/ulk:shuri
```
Génère `docs/spec.md` (cahier des charges) et `docs/todo.md` (Obsidian Kanban plugin priorisé P0–P3).

### 3. Bundle Backend — schéma DB + API
```
bundle backend
```
Vision audite l'architecture, Robocop corrige les erreurs de typage/lint, Sargeras (axe perf) identifie les N+1 et goulots potentiels. Résultat : routes API solides et schéma DB validé.

### 4. Bundle Frontend — composants UI
```
bundle frontend
```
Brique génère les composants shadcn/ui, Frontend-QA audite qualité UX/UI/Tailwind, Visual-auditor valide le rendu via screenshots multi-viewport.

### 5. Estimation des coûts
```
/ulk:picsou
```
Analyse la stack (DB, storage, trafic estimé) et compare Vercel + Neon vs alternatives. Génère `docs/reports/estimation-couts-YYYYMMDD.md`.

### 6. Déploiement
```
/ulk:deploy:vercel
```
Détecte le framework, configure les env vars, déploie en preview puis en production.

### 7. Checkpoint
```
/ulk:2b3
```
Vérifie le diff, met à jour CLAUDE.md et todo.md, commit propre, résumé de session.

## Résultat attendu

- `docs/spec.md` — cahier des charges complet
- `docs/todo.md` — backlog priorisé, prêt pour itérations suivantes
- `docs/reports/estimation-couts-*.md` — coûts Vercel + Neon documentés
- Repo GitHub initialisé, preview Vercel active, branche `main` deployée en production
