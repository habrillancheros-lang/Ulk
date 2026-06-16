---
name: bundle-frontend
type: bundle
id: ULK-023
description: |
  Bundle Frontend — regroupe les agents de développement et QA frontend :
  brique (Figma → shadcn/ui), khadgar (audit complet), visual-auditor (screenshots Chrome).
  Utiliser pour construire des composants, auditer la qualité frontend, ou vérifier le rendu visuel.
agents:
  - ulk:brique
  - ulk:khadgar
  - ulk:visual-auditor
invocation: bundle frontend or frontend bundle
---

# Bundle Frontend (ULK-023)

Regroupe les 3 agents frontend spécialisés pour couvrir le cycle complet : design → composant → audit → validation visuelle.

## Agents inclus

| Agent | Invocation | Rôle |
|-------|-----------|------|
| **Brique** | `/ulk:brique` | Transforme un lien Figma ou du HTML/Tailwind en composants shadcn/ui (React/Vue) |
| **Khadgar** | `/ulk:khadgar` | Audit qualité en 3 modes : full, landing page, shadcn deep audit |
| **Visual Auditor** | `/ulk:visual-auditor` | Audit visuel via Chrome DevTools : screenshots multi-viewport, DOM/CSS, Core Web Vitals |

## Workflow typique

```
1. brique          → Figma URL → composant shadcn/ui production-ready
2. khadgar     → Audit complet UX/UI/Tailwind/shadcn + rapport scoreé
3. visual-auditor  → Screenshots comparatifs + métriques LCP/CLS/FCP
```

Brique et khadgar peuvent tourner en parallèle si le composant existe déjà.

## Installation

```bash
./install.sh    # Installe tous les agents ulk globalement
```
