---
titre: "3 use cases concrets avec ulk"
slug: use-cases
type: blog
ordre: 5
date: 2026-04-25
auteur: math.drouet
tags: [ulk, use-cases, claude-code, demo]
duree_lecture: 12 min
sources:
  - /Users/izo/Dev/Docs/Ulk/CLAUDE.md
  - /Users/izo/Dev/Docs/Ulk/framework/agents/registry.json
  - /Users/izo/Dev/Docs/Ulk/.claude/rules/session-practices.md
---

# 3 use cases concrets avec ulk

Trois scénarios. Pour chacun : la situation de départ, la commande clé, la délégation entre agents, le livrable obtenu.

---

## Use case #1 — Nouveau projet from-scratch → prod

### Situation

Un brief dans la tête, ou en une page. Pas de repo. Objectif : sortir une v0 en prod (Vercel) en moins d'une semaine.

### Étapes

#### 1. Cadrage avec Tony (50)

```
/ulk:tony
```

Tony lance un questionnaire :

- Quel est le brief (1-2 paragraphes) ?
- Web, mobile, API, CLI ?
- Volume d'utilisateurs prévu ?
- Contraintes (budget, deadline, équipe) ?

Sortie : recommandation stack (ex. Next.js + Postgres Neon + Vercel + Clerk auth), archi (monorepo Turborepo), timing (5 phases × 1 jour). Handoff automatique vers Shuri.

#### 2. Spec + todo via Shuri (01)

Shuri reprend le résultat de Tony et produit :

- `docs/spec.md` (frontmatter + sections : objectif, scope, non-scope, archi, contraintes).
- `docs/todo.md` (Monoboard Kanban : Backlog · Now · Doing · Done).
- Sync vers `CLAUDE.md` et `README.md`.

#### 3. Décomposition via project-decomposer (35)

```
/ulk:project-decomposer
```

Génère **un seul fichier markdown** contenant la suite de prompts Claude Code à exécuter, étape par étape. Chaque prompt est auto-suffisant (fonctionne même sans contexte).

#### 4. Implémentation via Task Runner (04) ou directement

Pour chaque tâche du todo, exécuter le prompt correspondant. À la fin de chaque étape :

```
/ulk:2b3
```

→ commit propre, todo à jour, mémoire capturée.

#### 5. Audit avant prod via Sargeras (45)

```
/ulk:sargeras
```

Rapport 10 axes. Bloque la prod si un score < 70 sur sécurité ou tests.

#### 6. Vérification de contexte via Xavier (57)

Avant le déploiement :

```
/ulk:xavier
```

Confirme : bon repo, bon compte Vercel, bon compte GitHub, bonne db Neon (pas la prod d'un autre projet).

#### 7. Déploiement

CLI Vercel direct (`vercel deploy --prod`) ou via plugin officiel.

#### 8. Mémoire entre sessions

```
/ulk:lovecraft memory capture
```

Capture les décisions du projet pour les futures sessions.

### Délivrables obtenus

- `docs/spec.md`, `docs/todo.md`, `CLAUDE.md`, `README.md` — doc cohérente.
- Repo git avec historique de commits propres (un par étape).
- Site déployé en prod.
- Rapport Sargeras initial pour traçabilité.

---

## Use case #2 — Audit projet existant

### Situation

Un repo récupéré (legacy, repris d'un autre dev, ou simplement plus visité depuis 6 mois). Objectif : savoir où on en est, ce qui pose problème, combien ça coûte.

### Étapes

#### 1. Cartographie via Bruce (25)

```
/ulk:bruce
```

Bruce appelle Godspeed (00), qui scanne le repo et produit un rapport : stack, état (greenfield / en cours / abandonné / prod), fichiers clés présents/absents, dette apparente.

#### 2. Doc reverse via Strange (16)

Si la doc manque ou est obsolète :

```
/ulk:strange
```

Reconstitue `docs/spec.md` à partir du code. Mode `mode=prompt` : reverse-engineering des prompts ayant produit un output IA donné.

Pour la doc Obsidian-first :

```
/ulk:lovecraft harmonize
```

Détecte l'état de la doc, migre, complète intelligemment.

#### 3. Audit complet via Sargeras (45)

```
/ulk:sargeras
```

Rapport 10 axes. Liste les violations triées par sévérité.

#### 4. Audit sécurité dédié via ED-209 (52)

```
/ulk:ed209
```

Focus : secrets exposés, dépendances vulnérables, surface d'attaque, headers HTTP, CORS, auth.

#### 5. Audit coûts via Killbill (56)

```
/ulk:killbill
```

Audit Vercel + GitHub + Neon. Mode dry-run par défaut. Plan d'économies chiffré.

#### 6. Audit contexte/tokens via Context Audit (55)

```
/context-audit
```

Score de santé contexte 0-100. Détecte : MCP inutiles, `CLAUDE.md` bloaté, skills surdimensionnées, settings manquants.

#### 7. Synthèse via Blackemperor (18) mode audit

```
/ulk:blackemperor
```

Mode `audit` : agrège les sorties Sargeras + ED-209 + Killbill + Context Audit en un rapport unique avec priorités.

#### 8. Plan d'action via Shuri (01)

Shuri reprend les recommandations et les pousse dans `docs/todo.md` avec catégorie « audit-2026-04 ».

### Délivrables obtenus

- Rapport global d'état du projet.
- Liste priorisée de fixes (sécurité d'abord, coûts ensuite, dette tech).
- Plan d'économies cloud chiffré.
- `docs/todo.md` à jour.

---

## Use case #3 — Workflow quotidien

### Situation

Projet en cours, on travaille dessus tous les jours. Objectif : maximiser la productivité sans saturer le contexte.

### Routine matinale

#### 1. Démarrage : Xavier (57)

```
/ulk:xavier
```

Vérifie : bon repo, bon compte, dernier état git, dernière session. (Avec hook `--with-xavier-hook`, c'est automatique au démarrage.)

#### 2. Surface mémoire : Lovecraft (47)

```
/ulk:lovecraft memory surface
```

Affiche un résumé read-only des décisions des sessions précédentes. Auto-intégré dans la phase 1.5 de Godspeed.

#### 3. Pulse projet : Godspeed (00)

```
/ulk:godspeed
```

Diagnostic de l'état actuel du repo. Quels tests sont rouges, quel est le dernier commit, où en est-on dans le todo.

### Routine de développement

#### 4. Tâche unique par session

Une seule tâche du `todo.md`. Pas de chaînage non lié (Règle 2 : `/clear` entre tâches).

#### 5. Exploration via sub-agent (Règle 3)

Pour comprendre un module, ne pas explorer en main :

```
"Lance un sub-agent qui me résume comment fonctionne le module auth"
```

Le sub-agent retourne juste la synthèse. Contexte principal préservé.

#### 6. `/compact` proactif à 50-60 % (Règle 4)

Quand la session approche 50 % :

```
/compact Préserve : décision archi (option B), fichiers en cours
(src/auth.ts), bug courant (#A042). Oublie les pistes abandonnées.
```

#### 7. Erreur ? Robocop (11)

```
/ulk:robocop
```

Sur build cassé ou test rouge.

### Routine de fin de session

#### 8. Checkpoint via 2b3 (08)

```
/ulk:2b3
```

→ commit, todo à jour, mémoire capturée, état git propre.

#### 9. `/clear` (Règle 2)

Après 2b3, `/clear` pour la prochaine tâche.

### Cloud routines (sans machine locale)

Sessions autonomes programmées via l'agent Routine (53). Triggers recommandés (cf. `CLAUDE.md` section "Cloud Routines") :

- 2b3 daily 18 h — auto-checkpoint fin de journée.
- Godspeed weekly — bilan hebdo.
- Robocop / CI Guard `check_suite.completed` (failed) — auto-fix CI rouge.
- Sargeras weekly Monday — audit hebdo.
- Lovecraft daily 8 h — surface mémoire avant la journée.
- ED-209 monthly — audit sécu mensuel.

### Délivrables obtenus (par jour)

- Tâches du todo livrées.
- Commits propres.
- Mémoire à jour.
- Pas de dérive de contexte (les 4 règles tiennent).

---

## Récapitulatif : qui appeler quand

| Situation | Agent |
|---|---|
| Je ne sais pas par où commencer | Bruce (25) |
| Brief vague → archi + stack | Tony (50) |
| Doc à créer / synchroniser | Shuri (01) |
| Doc à reconstituer depuis le code | Strange (16) ou Lovecraft (47) |
| Audit complet | Sargeras (45) |
| Audit sécu | ED-209 (52) |
| Audit coûts cloud | Killbill (56) |
| Audit contexte/tokens | Context Audit (55) |
| Build cassé / test rouge | Robocop (11) |
| Fin de session / commit | 2b3 (08) |
| Vérification de contexte | Xavier (57) |
| Mémoire entre sessions | Lovecraft (47) |

## Suite

Vidéo : démo complète d'un use case from-scratch, scène par scène. Voir `video/script-demo-complete.md`.
