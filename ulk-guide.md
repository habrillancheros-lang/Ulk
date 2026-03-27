# ulk — Comment ça marche

## En une phrase

ulk est une collection de 93 agents IA spécialisés pour Claude Code, organisés en couches. Un orchestrateur principal (Bruce) détecte l'état du projet et délègue le travail aux bons agents, automatiquement.

---

## Le principe fondamental

```
Vous tapez une commande simple
        ↓
Bruce analyse le projet (via Godspeed)
        ↓
Bruce choisit le bon agent
        ↓
L'agent fait le travail
        ↓
Le résultat est documenté et commité
```

Vous n'avez pas besoin de connaître les 93 agents. Bruce s'en charge.

---

## Les 4 couches du système

### Couche 1 — L'orchestrateur

**Bruce** est le seul point d'entrée. Il comprend 9 commandes :

| Vous dites | Ce qui se passe |
|------------|----------------|
| `go` | Bruce détecte l'action la plus logique et la lance |
| `status` | Diagnostic complet du projet |
| `next` | Prend et exécute la prochaine tâche |
| `fix` | Cherche et corrige les erreurs |
| `audit` | Audit qualité du code |
| `audit all` | 4 audits en parallèle (code, perf, accessibilité, SEO) |
| `review` | Revue de complétude avant livraison |
| `ship` | Vérifications pré-release |
| `sync` | Synchronise avec Notion/Linear |

Bruce a une **mémoire persistante**. D'une session à l'autre, il se souvient du projet, de la stack, de la dernière tâche, et de vos préférences.

### Couche 2 — Le diagnostic

Avant toute action, Bruce consulte deux agents :

**Godspeed** scanne le projet en quelques secondes : framework utilisé, état du code, erreurs connues, tâches en cours. Il met le résultat en cache pendant 30 minutes — si rien n'a changé, pas de re-scan.

**Gandalf** surveille la consommation de contexte. Au-delà de 40%, il alerte Bruce pour qu'il sauvegarde l'état et libère la mémoire. C'est un garde-fou contre la dégradation des réponses en conversation longue.

### Couche 3 — Les agents de travail

Ce sont les agents qui produisent réellement quelque chose :

**Documentation** : Shuri génère les specs et le todo, Friday gère les snapshots de contexte, Strange reconstitue la documentation à partir du code existant.

**Exécution** : Task Runner prend les tâches une par une depuis le todo.md, les exécute, et mesure sa vélocité pour affiner ses estimations futures.

**Qualité** : Vision audite le code sur 8 dimensions, Robocop détecte et corrige les erreurs, les auditeurs spécialisés couvrent la performance, l'accessibilité et le SEO.

**Fin de session** : 2b3 fait un checkpoint — lint, tests, simplification, commit. Il détecte aussi les problèmes récurrents : si le même souci revient 3 sessions de suite, il le signale comme problème structurel plutôt que de le corriger à nouveau.

### Couche 4 — Les spécialistes

Des agents activés selon le contexte du projet :

- **Frontend** (8 agents) : orchestrateur, Brique (Figma → composants shadcn/ui), QA visuel, audit backoffice
- **Stack analyzers** (5) : analyse spécifique Next.js, Nuxt, Astro, SPIP, SwiftUI
- **Deploy** (5) : Vercel, Netlify, Cloudflare, Docker, AWS
- **Tests** (2) : unitaires (Jest/Vitest) et end-to-end (Playwright/Cypress)
- **VPS** (16+) : orchestration serveur, sécurité, réseau, CI/CD, monitoring
- **Autres** : migration (Ranma), estimation coûts (Picsou), design system inversé (Agamotto), sync Notion (Bifrost/Brigitte)

---

## Comment les agents communiquent

Le problème principal avec les LLM, c'est la taille du contexte. Plus la conversation est longue, plus les réponses se dégradent. ulk résout ça de trois façons :

**1. Le bloc CONTEXTE PROJET**

Quand Bruce appelle un agent, il lui passe un résumé structuré du projet (stack, état, issues critiques). L'agent n'a pas besoin de tout re-scanner. Économie : 3 000 à 10 000 tokens par appel.

**2. La mémoire persistante**

7 agents gardent un état entre les sessions :

| Agent | Ce qu'il retient |
|-------|-----------------|
| Bruce | Projet en cours, stack, préférences |
| Godspeed | Dernier diagnostic (expire au prochain commit) |
| Gandalf | Zone de contexte, alertes récurrentes |
| Task Runner | Vélocité par catégorie de tâche |
| 2b3 | Problèmes récurrents, taux de succès |
| Steve | Décisions API mobile |
| Strange | État de la documentation inversée |

**3. La règle CLI > MCP**

Les outils en ligne de commande (gh, vercel, neonctl) consomment 0 token de contexte. Les serveurs MCP en consomment beaucoup. ulk utilise donc les CLI en priorité, et ne recourt aux MCP que quand il n'y a pas d'alternative (Figma, Notion, Linear).

---

## Les fichiers qui comptent

```
ulk/
├── CLAUDE.md              ← Configuration du projet, lu par tous les agents
├── install.sh             ← Installe tout : commandes + subagents + skills
├── agents/                ← Les 93 définitions d'agents
│   ├── 25-bruce.md        ← Orchestrateur principal
│   ├── _shared/           ← 7 protocoles communs (règles, scoring, contexte)
│   ├── 10-analyze/        ← Analyseurs par framework
│   ├── 11-deploy/         ← Agents de déploiement
│   ├── 15-frontend/       ← Agents frontend
│   └── agents-vps/        ← Agents VPS/infrastructure
├── skills/                ← 12 wrappers CLI (remplacent les MCP)
├── schemas/               ← 11 schémas JSON (échange de données typé)
├── docs/                  ← Documentation générée (spec.md, todo.md)
├── .claude/agents/        ← 7 subagents avec mémoire persistante
└── .claude/rules/         ← Règles chargées selon le dossier de travail
```

---

## Cas d'usage concrets

### Cas 1 — Je démarre un nouveau projet

```
> bruce go
```

Bruce lance Godspeed qui scanne le projet. Résultat : c'est un projet Next.js avec Tailwind, pas de spec, pas de todo.

Bruce appelle Shuri en mode `full`. Shuri génère :
- `docs/spec.md` — spécification du projet
- `docs/todo.md` — liste de tâches au format Kanban

Friday prend un snapshot du contexte. Brigitte peut synchroniser le todo vers Notion ou Linear si configuré.

**Résultat** : en une commande, le projet a une spec, un backlog structuré, et une documentation de contexte.

### Cas 2 — Je développe, tâche par tâche

```
> bruce next
```

Task Runner lit `docs/todo.md`, prend la prochaine tâche prioritaire, et l'exécute. Une fois terminée :
- Il met à jour le todo
- Il mesure le temps passé pour ajuster ses estimations futures
- 2b3 fait un checkpoint : lint, tests, commit

```
> bruce next
```

Tâche suivante. La boucle continue.

### Cas 3 — Je prépare une release

```
> bruce audit all
```

Blackemperor lance 4 audits en parallèle via `/batch` :
- Vision → qualité du code (8 dimensions)
- Perf Auditor → Core Web Vitals, bundles, requêtes DB
- A11y Auditor → accessibilité WCAG 2.1/2.2
- SEO Auditor → SEO technique et contenu

Les résultats sont consolidés en un rapport unique avec un score et une décision GO/NO-GO.

```
> bruce ship
```

Blackemperor passe en mode `ship` : vérifications finales, changelog, tag de version.

### Cas 4 — Il y a des erreurs en production

```
> bruce fix
```

Robocop analyse les erreurs (runtime, compilation, tests, linting), les classe par priorité, et propose des corrections. Il corrige directement quand c'est sans risque.

### Cas 5 — Je veux documenter un projet existant sans specs

```
> strange
```

Strange parcourt le code source et reconstitue 6 types de documents : cahier des charges, documentation technique, guide utilisateur, user stories, glossaire, architecture. Tout est écrit dans `docs/rewrite/`.

### Cas 6 — Je convertis un design Figma en composants

```
> brique
```

Brique lit les tokens du design system Figma (via MCP), les mappe vers shadcn/ui, et génère des composants React ou Vue prêts à l'emploi, avec les bonnes classes Tailwind.

---

## Installation

```bash
git clone https://github.com/izo/ulk.git
cd ulk
./install.sh                          # Installation de base
./install.sh --with-vps               # + agents VPS
./install.sh --with-vps --with-teams  # + Agent Teams (expérimental)
./install.sh --check-tools            # Vérifier les CLI disponibles
```

L'installeur crée :
- les commandes dans `~/.claude/commands/ulk/`
- les 7 subagents dans `~/.claude/agents/`
- les 12 skills CLI dans `~/.claude/skills/`

Pour désinstaller : `./uninstall.sh`

---

## Résumé visuel

```
┌─────────────────────────────────────────────────────┐
│                    VOUS                             │
│              "bruce go"                             │
└──────────────────────┬──────────────────────────────┘
                       │
                       ▼
┌──────────────────────────────────────────────────────┐
│              BRUCE (orchestrateur)                    │
│         Mémoire persistante · 9 commandes            │
└───────┬──────────┬──────────┬───────────┬────────────┘
        │          │          │           │
        ▼          ▼          ▼           ▼
   ┌─────────┐ ┌────────┐ ┌────────┐ ┌──────────┐
   │Godspeed │ │ Shuri  │ │  Task  │ │Blackemp. │
   │Diagnos- │ │Spec →  │ │Runner  │ │ Audits   │
   │tic +    │ │Todo →  │ │Exécute │ │parallèles│
   │cache    │ │Sync    │ │+ vélo- │ │ /batch   │
   │         │ │        │ │cité    │ │          │
   └─────────┘ └────────┘ └────────┘ └────┬─────┘
                                          │
                          ┌───────┬───────┼───────┐
                          ▼       ▼       ▼       ▼
                      ┌──────┐┌─────┐┌──────┐┌─────┐
                      │Vision││Perf ││ A11y ││ SEO │
                      │Code  ││CWV  ││WCAG  ││Tech │
                      │8 dim.││     ││2.1   ││     │
                      └──────┘└─────┘└──────┘└─────┘

        ┌──────────────────────────────────────┐
        │          SPÉCIALISTES                │
        │                                      │
        │  Frontend (8)  │  Deploy (5)         │
        │  Analyzers (5) │  Tests (2)          │
        │  VPS (16+)     │  Migration, Coûts,  │
        │                │  Design System...    │
        └──────────────────────────────────────┘

        ┌──────────────────────────────────────┐
        │          PERSISTANCE                 │
        │                                      │
        │  Mémoire (7 agents)                  │
        │  docs/spec.md · docs/todo.md         │
        │  schemas/ (11 JSON)                  │
        │  CLI > MCP (0 tokens)                │
        └──────────────────────────────────────┘
```
