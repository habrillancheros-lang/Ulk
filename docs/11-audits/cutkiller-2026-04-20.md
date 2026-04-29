---
title: "CUTKILLER — Audit Coûts ulk"
type: audit
category: costs
date: 2026-04-20
tags: [cutkiller, audit, costs]
agent: "cutkiller (51)"
status: active
---

# CUTKILLER — Audit Coûts ulk

> Date : 2026-04-20 | Auditeur : CutKiller (ulk agent 51)
> Plateformes : GitHub Actions (principal) · Vercel (vestige) · Neon (hors scope)
> Plan détecté : GitHub Pro · Vercel Pro (autres projets) · Neon Free (compte hereyouart, hors scope)

---

## Économies potentielles estimées : ~0,14 $/mois (financier) + impact majeur qualité CI

> **Contexte** : Le projet ulk est un dépôt de documentation/agents Markdown. Il est léger —
> pas de base de données, pas de déploiement Vercel actif. L'enjeu ici n'est pas financier
> mais **qualitatif** : un CI rouge en permanence masque de vraies régressions.

| Plateforme | Économie min | Économie max | Effort |
|------------|-------------|-------------|--------|
| GitHub Actions | ~0,05 $/mois | ~0,20 $/mois | XS–M |
| Vercel | 0 (hors scope) | — | XS |
| Neon | 0 (hors scope) | — | — |

> Note : Le plan GitHub Pro inclut 3 000 min Linux/mois. Ulk en consomme ~57 min/30j.
> L'impact financier direct est quasi nul. L'impact réel = signal CI cassé + débogage inutile.

---

## GitHub Actions

### État actuel

| Métrique | Valeur |
|----------|--------|
| Workflows actifs | 1 (`test.yml`) + 3 externes (Copilot, Dependency Graph) |
| Runs sur 30 jours | 68× Test & Build + 29× Deploy Pages + 2× Dependency Graph |
| **Taux d'échec Test & Build** | **85 %** (58 failures / 68 runs) |
| Durée moyenne | 0,6 min/run (failure rapide ~0,3 min, success ~1,5 min) |
| Minutes Linux consommées/30j | ~57 min (sur 3 000 incluses) |
| Coût financier direct | **0 $** (dans le quota inclus) |
| Cache npm | Absent |
| Concurrency groups | Absent |
| Path filters | Absent |
| Timeout | Absent |
| Runners | ubuntu-latest uniquement (optimal) |

### Findings

#### [GH-001] Conflit TypeScript bloque CI depuis des semaines — signal mort
- **Problème** : `typescript@^6.0.0` (site) vs `@astrojs/check@0.9.8` qui exige `typescript@^5.0.0`.
  L'étape "Build @ulk/core" échoue lors du `npm install` en workspace (`ERESOLVE`).
  **58 runs sur 68 ont échoué** pour cette unique raison. Le CI est inutilisable.
- **Root cause connue** : ticket ULK-142 documenté dans les commits (`pin typescript@^5.9.3`).
- **Impact estimé** : 0 $ direct, mais ~23 min Linux gaspillées en 30j + signal CI totalement mort.
  Chaque push déclenche un run inutile. Les vraies régressions passent inaperçues.
- **Recommandation** : Appliquer le fix ULK-142 — épingler `typescript@^5.9.3` dans `site/package.json`
  pour satisfaire `@astrojs/check@0.9.8`. Déjà identifié dans l'historique git.
- **Effort** : XS (fix déjà connu)

#### [GH-002] Pas de cache npm — réinstallation à chaque run
- **Problème** : `npm install` dans 3 packages (`packages/core`, `packages/ulk-sdk`, `packages/status-board`)
  sans aucun `actions/cache`. Sur les runs réussis, le setup représente ~70% du temps total.
- **Impact estimé** : Économie de 30–45 sec/run success, soit ~2 min Linux/mois sur les 10 successes.
  Une fois GH-001 fixé et les runs mostly-success, économie = ~15 min Linux/mois (~0,09 $/mois).
- **Recommandation** :
  ```yaml
  - uses: actions/setup-node@v6
    with:
      node-version: '24'
      cache: 'npm'
  ```
  Ou `actions/cache` explicite sur `~/.npm`.
- **Effort** : XS (2 lignes)

#### [GH-003] Pas de concurrency group — runs redondants sur pushes rapides
- **Problème** : 10 pushes en moins d'une heure aujourd'hui (20:11→20:58) = 10 runs exécutés
  en parallèle ou séquentiellement. Sans `concurrency`, les runs précédents ne sont pas annulés.
- **Impact estimé** : ~3–5 runs redondants/semaine annulables = ~1 min Linux/mois économisable.
- **Recommandation** :
  ```yaml
  concurrency:
    group: ${{ github.workflow }}-${{ github.ref }}
    cancel-in-progress: true
  ```
- **Effort** : XS (3 lignes)

#### [GH-004] Double trigger sans path filters — run sur toute modification
- **Problème** : `push: branches: [main]` + `pull_request` sans filtres `paths:`.
  Une modification de `README.md` ou d'un agent `.md` déclenche le workflow complet
  incluant `npm install` + tests TypeScript.
- **Impact estimé** : ~30% des pushes sont des changements docs-only = ~20 runs/mois évitables
  une fois GH-001 fixé. Économie ~12 min Linux/mois.
- **Recommandation** :
  ```yaml
  on:
    push:
      branches: [main]
      paths:
        - 'packages/**'
        - 'cheatheet/**'
        - 'tools/**'
        - '.github/workflows/**'
    pull_request:
      paths:
        - 'packages/**'
        - 'cheatheet/**'
  ```
- **Effort** : S (10 lignes, besoin de valider les paths pertinents)

#### [GH-005] Pas de timeout — risque de jobs bloqués
- **Problème** : Si `npm install` ou un test se bloque (réseau, boucle infinie), le job
  tourne jusqu'au timeout GitHub par défaut (6h) et consomme 360 min Linux = 2,16 $.
- **Impact estimé** : Risque faible mais non nul. Coût si ça arrive : 2,16 $/incident.
- **Recommandation** :
  ```yaml
  jobs:
    test:
      timeout-minutes: 15
  ```
- **Effort** : XS (1 ligne par job)

---

## Vercel

### État actuel

| Métrique | Valeur |
|----------|--------|
| `vercel.json` présent | Oui |
| Deployments actifs sur ce repo | **Aucun détecté** |
| Site déployé sur | GitHub Pages (`izo.github.io/ulk/`) |
| Autres projets Vercel (compte) | neuropsy, mdr-hyperfocale, wksp (hors scope) |

### Findings

#### [VCL-001] vercel.json présent mais projet déployé sur GitHub Pages
- **Problème** : `vercel.json` est configuré (`buildCommand`, `outputDirectory`) mais le site
  est déployé via GitHub Pages selon `CLAUDE.md` et l'historique des workflows. Ce fichier peut
  créer de la confusion et des deployments involontaires si Vercel est connecté au repo.
- **Impact estimé** : 0 $ si Vercel n'est pas linké au repo. Risque de preview deployments
  accidentels si quelqu'un connecte le repo à un projet Vercel.
- **Recommandation** : Vérifier si le projet Vercel est actif (`vercel ls` dans le repo).
  Si GitHub Pages est la cible définitive, ajouter `.vercelignore` complet ou supprimer `vercel.json`.
- **Effort** : XS

---

## Neon

**Hors scope pour ce projet.** `neonctl` est installé et lié à `hereyouart.com` (autre organisation).
Aucune connexion Neon n'est détectée dans ce dépôt. Audit Neon à faire sur le projet hereyouart.

---

## Top 10 Actions Prioritaires

| # | Plateforme | ID | Action | Impact | Effort |
|---|-----------|-----|--------|--------|--------|
| 1 | GitHub | GH-001 | Fix conflit TypeScript (ULK-142) | CI fonctionnel | XS |
| 2 | GitHub | GH-002 | Ajouter `cache: 'npm'` dans setup-node | -45 sec/run | XS |
| 3 | GitHub | GH-003 | Ajouter `concurrency` group | Annule runs redondants | XS |
| 4 | GitHub | GH-005 | Ajouter `timeout-minutes: 15` | Protection coût max | XS |
| 5 | GitHub | GH-004 | Ajouter path filters | -30% runs inutiles | S |
| 6 | Vercel | VCL-001 | Clarifier statut vercel.json | Évite confusion | XS |

---

## Ce qui est bien configuré

- **Runners Linux uniquement** : ubuntu-latest partout, pas de macOS (×10) ni Windows (×1.7). Optimal.
- **Workflow minimaliste** : un seul fichier `test.yml`, pas de bloat. Facile à maintenir.
- **test-shell séparé** : le job bats est isolé — si les tests node échouent, les tests shell continuent.
- **Pas de LFS** : pas de fichiers binaires lourds trackés en Git.
- **Pas d'artifacts** : pas de rétention inutile de fichiers de build.

---

## Workflow corrigé (prêt à copier-coller)

```yaml
name: Test & Build

on:
  push:
    branches: [main]
    paths:
      - 'packages/**'
      - 'cheatheet/**'
      - 'tools/**'
      - 'tests/**'
      - '.github/workflows/**'
  pull_request:
    paths:
      - 'packages/**'
      - 'cheatheet/**'
      - 'tools/**'
      - 'tests/**'

concurrency:
  group: ${{ github.workflow }}-${{ github.ref }}
  cancel-in-progress: true

jobs:
  test:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - uses: actions/checkout@v6

      - name: Setup Node.js
        uses: actions/setup-node@v6
        with:
          node-version: '24'
          cache: 'npm'

      - name: Build @ulk/core
        working-directory: packages/core
        run: npm install && npm run build

      - name: Test @ulk/core
        working-directory: packages/core
        run: npm test

      - name: Test @ulk/sdk
        working-directory: packages/ulk-sdk
        run: node --test tests/*.test.js

      - name: Test status-board
        working-directory: packages/status-board
        run: node --test tests/*.test.js

      - name: Typecheck @ulk/core
        working-directory: packages/core
        run: npx tsc --noEmit

      - name: Test cheatheet generators (node:test)
        run: node --test tests/cheatheet.test.mjs

      - name: Test tools/check-tools.py
        run: python3 tools/check-tools.py tools/cli-registry.json --no-color

  test-shell:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@v6

      - name: Install bats-core
        run: |
          git clone --depth 1 --branch v1.13.0 https://github.com/bats-core/bats-core.git /tmp/bats
          sudo /tmp/bats/install.sh /usr/local

      - name: Test install.sh (bats)
        run: bats tests/install.bats
```

---

## Verdict

**Fix immédiat (XS, <30 min de travail)** : GH-001 (ULK-142) + GH-002 cache + GH-003 concurrency + GH-005 timeout
→ CI fonctionnel, 0 runs redondants, protection coût.

**Économie financière réelle** : ~0,14 $/mois (dans les 3 000 min incluses, tout est gratuit).

**Économie réelle** : CI vert, signal fiable, ~30% de runs en moins après GH-004.

**Priorité absolue** : fixer ULK-142 — le CI est mort depuis des semaines.
