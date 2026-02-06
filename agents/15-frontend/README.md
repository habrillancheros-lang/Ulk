# Frontend Agents

Cette famille d'agents regroupe tous les outils liés au frontend, design, et interfaces utilisateur. Chaque agent est spécialisé dans un aspect spécifique du développement frontend.

## Agents disponibles

| Agent | Fichier | Spécialité | Invocation |
|-------|---------|-----------|-----------|
| **Orchestrateur** | `00-orchestrateur.md` | Route vers le bon agent frontend | `/ulk:frontend:orchestrateur` |
| **Brique** | `01-brique.md` | Figma/HTML → shadcn/ui | `/ulk:frontend:brique` |
| **Frontend QA** | `02-frontend-qa.md` | Audit QA (UX, UI, code) | `/ulk:frontend:frontend-qa` |
| **Visual Auditor** | `03-visual-auditor.md` | Audit visuel via Chrome DevTools | `/ulk:frontend:visual-auditor` |
| **Backoffice Auditor** | `04-backoffice-auditor.md` | Audit cohérence Back Office | `/ulk:frontend:backoffice-auditor` |
| **SVG Analyzer** | `05-svg-analyzer.md` | Génération de SVG mockups | `/ulk:frontend:svg-analyzer` |
| **Pencil Generator** | `06-pencil-generator.md` | Next.js → .pen files | `/ulk:frontend:pencil-generator` |

## Quand utiliser ces agents

### Transformation & Génération
- **Figma → Code** : `brique` (01) transforme des designs Figma en composants shadcn/ui
- **HTML/Tailwind → shadcn** : `brique` (01) convertit du HTML/Tailwind existant
- **Génération SVG** : `svg-analyzer` (05) génère des mockups SVG depuis React/Next.js
- **Génération Pencil** : `pencil-generator` (06) crée des .pen files depuis Next.js

### Audits
- **Audit complet frontend** : `frontend-qa` (02) en mode `full`
- **Audit landing page** : `frontend-qa` (02) en mode `landing`
- **Audit shadcn/ui** : `frontend-qa` (02) en mode `shadcn`
- **Audit visuel** : `visual-auditor` (03) avec screenshots et analyse DOM/CSS
- **Audit Back Office** : `backoffice-auditor` (04) pour cohérence UX/UI des BO

## Workflows combinés

### Audit complet frontend (parallèle)
```
orchestrateur mode=audit-complet
  → Lance en parallèle : frontend-qa + visual-auditor + backoffice-auditor
  → Génère rapport consolidé
```

### Design System → Code
```
brique (figma → shadcn)
  → frontend-qa mode=shadcn (audit conformité)
  → visual-auditor (validation visuelle)
```

### Analyse → Mockup
```
svg-analyzer (inventaire pages/composants)
  → Génération SVG mockups
  → Documentation architecture frontend
```

## Checklists

Le dossier `checklists/` contient des checklists de référence utilisées par `frontend-qa` :

- **ux-checklist.md** : Navigation, flows, accessibilité, interactions
- **ui-checklist.md** : Cohérence visuelle, typo, couleurs, spacing
- **tailwind-checklist.md** : Config, patterns, responsive, performance
- **shadcn-checklist.md** : Setup, usage, theming, a11y
- **code-checklist.md** : Architecture, composants, state, naming

## Invocation

### Via orchestrateur (recommandé)
```
"Audit complet frontend" → orchestrateur détecte et route
"Figma vers shadcn" → orchestrateur → brique
"Audit visuel du site" → orchestrateur → visual-auditor
```

### Direct
```
/ulk:frontend:brique
/ulk:frontend:frontend-qa
/ulk:frontend:visual-auditor
```

### Backward compatibility
Les anciennes invocations fonctionnent toujours :
```
/ulk:agents:brique → pointe vers 15-frontend/01-brique.md
/ulk:agents:frontend-qa → pointe vers 15-frontend/02-frontend-qa.md
```

## Intégration avec autres agents

### Avec blackemperor (18)
```
blackemperor mode=audit
  → Inclut frontend-qa dans les audits parallèles
```

### Avec bruce (25)
```
bruce → diagnostic projet
  → Suggère agents frontend si détecte Next.js/Nuxt + shadcn
```

### Avec steve (27)
```
steve → audit web projet
  → Utilise frontend-qa pour inventaire composants
  → Map vers composants SwiftUI
```

## Notes

- Tous les agents partagent une expertise **shadcn/ui**
- Tous supportent **React** et **Vue**
- La plupart utilisent le model **opus** (sauf frontend-qa, pencil-generator → sonnet)
- Les agents acceptent le `CONTEXTE PROJET` des orchestrateurs pour éviter la reconnaissance
