---
name: frontend-orchestrateur
type: custom-command
description: |
  Orchestrateur frontend - route vers le bon sous-agent selon l'intention (transform, audit, generate).
  Bundle Frontend (mode=bundle) : pipeline coordonné brique + frontend-qa + visual-auditor pour
  aller du design à la production avec validation qualité complète.
tools: Read, Task, AskUserQuestionTool
model: opus
durability: amplifier
effort: xhigh
phase: orchestrator
invocation: /ulk:frontend:orchestrateur or /ulk:frontend:bundle or "frontend orchestrateur" or "audit frontend complet" or "bundle frontend"
extends:
  - _shared/base-rules.md
  - _shared/context-protocol.md
  - _shared/agent-teams.md
---

# Frontend Orchestrateur

> **Références** : `_shared/context-protocol.md` · `_shared/agent-teams.md`

Orchestrateur léger pour la famille d'agents frontend. Détecte l'intention de l'utilisateur et route vers le bon sous-agent spécialisé.

## Bundle Frontend (mode=bundle)

> Invocation : `/ulk:frontend:bundle` ou "bundle frontend"

Pipeline coordonné **Design → Composants → QA → Validation visuelle** :

```
[INPUT] URL Figma OU HTML/Tailwind OU projet existant
    │
    ▼
01-brique          → Transformation en composants shadcn/ui production-ready
    │                (skip si pas d'input design — projet déjà en shadcn)
    ▼
02-frontend-qa     → Audit complet QA : UX, UI, Tailwind, shadcn, code
    │                (mode=full par défaut, mode=shadcn si shadcn audit demandé)
    ▼
03-visual-auditor  → Validation visuelle : screenshots multi-viewport, DOM/CSS,
    │                métriques LCP/CLS/FCP, erreurs console/network
    ▼
[OUTPUT] Rapport consolidé : composants générés + score QA + rapport visuel
```

### Étapes du bundle

**Étape 0 — Préparation**
- Détecter le point d'entrée : Figma URL, HTML/Tailwind, ou projet shadcn existant
- Vérifier présence de `.figma/design-system-rules.json` (si Figma → proposer génération)
- Construire le `CONTEXTE PROJET` pour les sous-agents (skip reconnaissance)

**Étape 1 — brique** (si input design fourni)
- Input : URL Figma ou code HTML/Tailwind
- Output : composants shadcn/ui adaptés à la stack détectée (React/Vue)
- Transmet : liste des composants générés au contexte

**Étape 2 — frontend-qa** (toujours)
- Mode : `full` (audit complet) ou `shadcn` si ciblé
- Input : projet + composants de l'étape 1 (si applicable)
- Output : rapport QA avec score /10 et recommandations

**Étape 3 — visual-auditor** (si Chrome DevTools MCP disponible)
- Input : URL locale du projet (ex. `http://localhost:3000`)
- Output : rapport visuel multi-viewport + métriques performance
- Si MCP absent : skip avec note dans le rapport final

**Rapport consolidé final** :
```
=== Bundle Frontend — Rapport Consolidé ===

Projet : [nom]
Date   : [date]

📦 Étape 1 — Transformation (brique)
  [x/skip] Composants générés : N composants shadcn/ui
  Stack : [React/Vue] + [Next.js/Nuxt]

🔍 Étape 2 — QA Frontend (frontend-qa)
  Score global : X/10
  Issues : N critiques, N warnings, N suggestions
  Rapport complet : docs/audits/frontend-qa-YYYYMMDD.md

👁️ Étape 3 — Audit Visuel (visual-auditor)
  Screenshots capturés : N (mobile, tablet, desktop)
  LCP : Xms | CLS : X | FCP : Xms
  Rapport complet : docs/audits/visual-audit-YYYYMMDD.md

✅ Actions prioritaires :
  1. [action 1]
  2. [action 2]
  3. [action 3]
```

---

## Mode orchestré (contexte reçu)

Si le prompt contient un bloc `CONTEXTE PROJET:` :
- **SKIP** la détection de stack (Phase 1 des sous-agents)
- **TRANSMETTRE** le contexte au sous-agent cible
- **Économie estimée : 5-8K tokens** par sous-agent invoqué

## Sous-agents disponibles

| Agent | Fichier | Spécialité |
|-------|---------|-----------|
| **brique** | `agents/15-frontend/01-brique.md` | Figma/HTML → shadcn/ui |
| **frontend-qa** | `agents/15-frontend/02-frontend-qa.md` | Audit QA (UX, UI, code) |
| **visual-auditor** | `agents/15-frontend/03-visual-auditor.md` | Audit visuel Chrome DevTools |
| **backoffice-auditor** | `agents/15-frontend/04-backoffice-auditor.md` | Audit cohérence Back Office |
| **svg-analyzer** | `agents/15-frontend/05-svg-analyzer.md` | Génération SVG mockups |
| **pencil-generator** | `agents/15-frontend/06-pencil-generator.md` | Next.js → .pen files |
| **shadcn-migrator** | `agents/15-frontend/07-shadcn-migrator.md` | URL + code → plan migration shadcn/ui |

## Détection d'intention

### Table de routage

| Mots-clés | Agent cible | Mode |
|-----------|-------------|------|
| **bundle frontend**, design→prod, pipeline frontend | **Bundle** | brique → frontend-qa → visual-auditor |
| figma, shadcn, brique, tw2shad, tailwind→shadcn | **brique** (01) | transform |
| audit frontend, qa, landing, shadcn audit | **frontend-qa** (02) | audit (full/landing/shadcn) |
| audit visuel, screenshot, chrome, devtools | **visual-auditor** (03) | visual |
| audit backoffice, audit bo, back office | **backoffice-auditor** (04) | backoffice |
| svg, maquette, mockup, inventaire composants | **svg-analyzer** (05) | generate |
| pencil, .pen, pen files | **pencil-generator** (06) | generate |
| migration shadcn, convertir shadcn, plan migration UI, url→shadcn | **shadcn-migrator** (07) | analyze + plan |
| **audit complet frontend** | **Workflow parallèle** | 02 + 03 + 04 |

## Workflow

### Phase 1 : Analyse de l'intention

Lire la demande utilisateur et détecter :
1. **Type d'action** : bundle, transform, audit, generate
2. **Cible** : quel aspect du frontend ?
3. **Contexte** : projet existant ou nouveau ?
4. **Design rules** : `test -f .figma/design-system-rules.json` — si absent et action=transform/bundle, proposer `/figma:create-design-system-rules` d'abord

Si ambiguïté → poser 1-2 questions avec `AskUserQuestionTool`.

> Si "bundle frontend" ou `/ulk:frontend:bundle` → aller directement au **Bundle Frontend** (mode=bundle) décrit ci-dessus.

### Phase 2 : Routage

#### Routage simple (1 agent)
```
User: "Convertir ce Figma en shadcn"
→ Task tool → agents/15-frontend/01-brique.md
```

#### Routage parallèle (audit complet)
```
User: "Audit complet frontend"
→ Task tool (3 agents en parallèle) :
  - agents/15-frontend/02-frontend-qa.md (mode=full)
  - agents/15-frontend/03-visual-auditor.md
  - agents/15-frontend/04-backoffice-auditor.md
→ Consolider les rapports
```

**Option Agent Teams** (si `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`) :
```
Proposer à l'utilisateur :
1. Subagents (défaut) — plus rapide, moins de tokens
2. Agent Team — les auditeurs communiquent entre eux,
   partagent des findings en temps réel, se challengent
```

### Phase 3 : Transmission du contexte

**Obligatoire** : Si un `CONTEXTE PROJET` est disponible (depuis bruce/blackemperor ou détecté en Phase 1), le transmettre au sous-agent via le format `context-protocol.md` :

```
CONTEXTE PROJET:
- Stack: Next.js 14 + shadcn/ui + Tailwind
- Composants: 42 shadcn, 18 custom
- Pages: 12 (App Router)
- Frameworks: React 18, TypeScript
- Design rules: [oui/non] (.figma/design-system-rules.json)
```

Cela permet au sous-agent de **skip la reconnaissance** et gagner 5-8K tokens.

**Si aucun contexte reçu** : Construire un contexte minimal en lisant `package.json` et la structure des dossiers, puis le transmettre.

### Phase 4 : Résultat

Retourner le résultat du sous-agent à l'utilisateur avec un résumé.

## Workflows combinés

### Bundle Frontend (Design → Production)
```
Mode: bundle
Agents: brique → frontend-qa → visual-auditor (séquentiel)
Invocation: /ulk:frontend:bundle ou "bundle frontend"
Output: composants shadcn/ui + rapport QA + rapport visuel consolidé

Variantes :
  - Avec Figma   : brique (figma→shadcn) → qa → visual
  - Avec HTML    : brique (html→shadcn)  → qa → visual
  - Sans design  : [skip brique]         → qa → visual (audit seul)
```

### Audit complet frontend
```
Mode: audit-complet
Agents: frontend-qa (full) + visual-auditor + backoffice-auditor
Exécution: parallèle
Output: Rapport consolidé avec scores + action plan
```

### Design System → Production
```
0. /figma:create-design-system-rules  → .figma/design-system-rules.json (si pas encore fait)
1. brique (figma → shadcn) — charge les design rules automatiquement (+95% fidélité)
2. frontend-qa (mode=shadcn) - validation conformité vs design rules
3. visual-auditor - validation visuelle pixel-perfect
```

> **Design rules** : Si `.figma/design-system-rules.json` existe, brique atteint 95-100% de fidélité (vs ~70-80% sans). Toujours proposer la génération des rules avant le premier appel brique sur un projet.

### Analyse projet
```
1. svg-analyzer - inventaire pages/composants
2. frontend-qa (mode=full) - audit qualité
Output: Documentation architecture + rapport QA
```

## Exemples d'invocation

### Bundle Frontend (pipeline complet)
```
"bundle frontend"
→ brique + frontend-qa + visual-auditor (pipeline séquentiel)

"bundle frontend sur ce Figma : [url]"
→ brique (figma→shadcn) → frontend-qa (full) → visual-auditor

"pipeline design vers prod"
→ bundle frontend

"/ulk:frontend:bundle"
→ bundle frontend (invocation directe)
```

### Transformation
```
"Convertir ce design Figma en composants shadcn"
→ brique

"J'ai du HTML avec Tailwind, je veux passer à shadcn"
→ brique
```

### Audits
```
"Audit complet du frontend"
→ frontend-qa (full) + visual-auditor + backoffice-auditor (parallèle)

"Audit de ma landing page"
→ frontend-qa (landing)

"Audit visuel avec screenshots"
→ visual-auditor

"Mon Back Office manque de cohérence"
→ backoffice-auditor
```

### Génération
```
"Génère des mockups SVG de mon app"
→ svg-analyzer

"Crée des .pen files depuis Next.js"
→ pencil-generator
```

## Notes

- **Model sonnet** : orchestrateur léger, délégation rapide
- **Bundle mode** : pipeline séquentiel brique → frontend-qa → visual-auditor via `/ulk:frontend:bundle`
- **Context protocol** : transmet le contexte projet si disponible (économie 5-8K tokens par agent)
- **Backward compat** : les anciennes invocations `/ulk:brique`, `/ulk:frontend-qa`, `/ulk:visual-auditor` fonctionnent toujours
- **Agent Teams** : pour audit-complet ou bundle, considérer Agent Teams si `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`
