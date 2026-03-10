# Analyse des nouvelles fonctionnalités Claude Code — Impact sur les agents Ulk

> Date: 2026-03-10
> Source: Transcript vidéo "6 nouveautés Clo Code"
> Objectif: Identifier les opportunités d'intégration dans les agents Ulk

---

## Fonctionnalités analysées

| # | Feature | Pertinence Ulk | Priorité |
|---|---------|----------------|----------|
| 1 | Voice Mode | Moyenne | P2 |
| 2 | Semux (terminal) | Faible | — |
| 3 | AskUserQuestion amélioré | Déjà intégré | — |
| 4 | `/simplify` + `/batch` | **Haute** | **P0** |
| 5 | Automemory | **Haute** | **P0** |
| 6 | Schedule Tasks | Haute | P1 |
| 7 | Code Review (beta) | **Haute** | **P0** |

---

## 1. Voice Mode

**Ce que c'est** : Commandes vocales dans Claude Code. Fonctionne mieux en anglais, perfectible en français.

**Impact agents** : Faible à moyen. Gandalf mentionne déjà la dictée vocale macOS (`fn+fn`) comme tip de productivité.

**Recommandation** :
- Mettre à jour **Gandalf** (34) pour mentionner le Voice Mode natif en complément de la dictée OS
- Mettre à jour **Bruce** (25) pour accepter les commandes vocales rapides ("status", "next", "fix")
- Pas de changement structurel nécessaire — les agents reçoivent du texte quel que soit le mode d'input

**Agents impactés** : `34-gandalf.md`, `25-bruce.md` (documentation seulement)

---

## 2. Semux (Terminal)

**Ce que c'est** : Terminal multiplexé basé sur Ghostty, avec tables verticales/horizontales.

**Impact agents** : Nul pour les agents eux-mêmes. Pertinent uniquement pour l'UX développeur.

**Recommandation** :
- Mentionner dans la section "Parallel Work with Git Worktrees" du CLAUDE.md comme alternative à tmux pour Agent Teams
- Aucun changement d'agent nécessaire

---

## 3. AskUserQuestion amélioré

**Ce que c'est** : Génération d'interfaces utilisateur via requêtes simplifiées.

**Impact agents** : Déjà largement intégré. Tous les agents interactifs utilisent `AskUserQuestionTool`.

**Recommandation** : Aucune action requise — nous sommes déjà alignés.

---

## 4. `/simplify` et `/batch` — PRIORITÉ P0

### `/simplify`

**Ce que c'est** : Commande native qui lance 3 agents en parallèle (code reuse, quality, efficiency) sur le code modifié.

**État actuel** : Le code-simplifier (17) et 2b3 (08) référencent déjà `/simplify`. Bien intégré.

**Recommandation** : Aucune action sur `/simplify` — déjà en place.

### `/batch`

**Ce que c'est** : Exécution planifiée de plusieurs agents en séquence ou parallèle, de manière autonome.

**État actuel** : Plusieurs agents référencent `/ralph-loop` (3rd-party, obsolète) ou `/loop` (natif mais limité). Aucun ne référence `/batch`.

**Actions concrètes** :

| Agent | Changement |
|-------|-----------|
| **17-code-simplifier.md** | Remplacer références `/ralph-loop` par `/batch` pour boucle de simplification |
| **04-task-runner.md** | Remplacer le loop mode `/ralph-loop` / `/loop` par `/batch` pour exécution autonome de tâches |
| **25-bruce.md** | Phase 5 (audits parallèles) : documenter `/batch` comme alternative aux subagents Task |
| **18-blackemperor.md** | Modes audit/release : paralléliser via `/batch` |

**Attention** : Le transcript note que `/batch` peut générer un excès de PRs. Ajouter une règle dans les agents : **"En mode batch, regrouper les commits, ne pas créer de PR par tâche."**

---

## 5. Automemory — PRIORITÉ P0

**Ce que c'est** : Claude se souvient des informations entre sessions. Persiste préférences, instructions, contexte utilisateur.

**Impact agents** : Majeur. Résout un problème fondamental de tous les agents stateless.

**Actions concrètes** :

| Agent | Intégration Automemory |
|-------|----------------------|
| **34-gandalf.md** | Persister le context % et les alertes entre sessions. Plus besoin de self-report via AskUserQuestion |
| **25-bruce.md** | Cacher le résultat Godspeed diagnostic. Au resume, lire la mémoire avant de re-scanner |
| **04-task-runner.md** | Persister la vélocité (tâches/session), les blocages récurrents, le temps par tâche |
| **00-godspeed.md** | Stocker le dernier diagnostic pour éviter un full-scan à chaque session |
| **08-2b3.md** | Se souvenir des patterns de code récurrents (mêmes erreurs lint, mêmes console.log) |

**Règle transverse à ajouter** :
```
Automemory : les agents doivent utiliser /memory pour persister :
- L'état du projet (diagnostic Godspeed)
- Les préférences utilisateur détectées (stack, conventions, style)
- Les métriques de session (vélocité, context %, durée)
- Les patterns récurrents (erreurs fréquentes, fichiers chauds)
```

---

## 6. Schedule Tasks — PRIORITÉ P1

**Ce que c'est** : Tâches planifiées avec rappels automatiques (cron-like pour Claude Code).

**Impact agents** : Transforme les agents one-shot en agents proactifs.

**Actions concrètes** :

| Agent | Scheduling |
|-------|-----------|
| **05-code-auditor.md** | Audit hebdomadaire automatique → rapport trending |
| **34-gandalf.md** | Health check automatique toutes les 10 interactions ou à 30% context |
| **17-code-simplifier.md** | Audit complexité mensuel |
| **04-task-runner.md** | Batch quotidien de tâches pendant les heures creuses |
| **08-2b3.md** | Checkpoint automatique à la fermeture de session |

**Nouvelle section CLAUDE.md** :
```
### Scheduled Tasks
Les agents Ulk supportent la planification via `/schedule` :
- `schedule audit weekly` → code-auditor chaque lundi
- `schedule gandalf every 30%` → health check au seuil
- `schedule 2b3 on-session-end` → checkpoint automatique
```

---

## 7. Code Review (Beta) — PRIORITÉ P0

**Ce que c'est** : Revue de code native dans Claude Code. Détecte bugs, améliore la qualité des PRs. Mode beta.

**Impact agents** : Complémentaire à code-auditor (full codebase) et blackemperor mode=review (complétude vs spec).

**Actions concrètes** :

| Agent | Intégration Code Review |
|-------|------------------------|
| **08-2b3.md** | Ajouter une Phase 4.5 : Code Review avant commit (quality gate) |
| **25-bruce.md** | Phase 5 : inclure Code Review natif en parallèle des audits |
| **18-blackemperor.md** | mode=review : combiner la matrice complétude avec le Code Review natif |
| **05-code-auditor.md** | Documenter la complémentarité : audit = codebase entière, Code Review = PR/diff |
| **04-task-runner.md** | Ajouter Code Review optionnel avant chaque commit de tâche |

**Distinction importante** :
```
Code Review natif ≠ code-auditor ≠ blackemperor mode=review

- Code Review natif : PR-level, bugs & quality, automatisable
- code-auditor : Full codebase, 8 dimensions, scoring /10
- blackemperor review : Complétude vs spec/prompt, matrice de couverture
```

---

## Matrice d'impact par agent

| Agent | `/batch` | Memory | Schedule | Code Review | Voice |
|-------|:--------:|:------:|:--------:|:-----------:|:-----:|
| **00-godspeed** | — | **OUI** | — | — | — |
| **04-task-runner** | **OUI** | **OUI** | OUI | OUI | — |
| **05-code-auditor** | OUI | OUI | **OUI** | **OUI** | — |
| **08-2b3** | — | OUI | OUI | **OUI** | — |
| **17-code-simplifier** | **OUI** | — | OUI | — | — |
| **18-blackemperor** | **OUI** | — | — | **OUI** | — |
| **25-bruce** | OUI | **OUI** | OUI | OUI | OUI |
| **34-gandalf** | — | **OUI** | **OUI** | — | OUI |

**Légende** : **OUI** = haute priorité, OUI = utile, — = non pertinent

---

## Plan d'action recommandé

### Phase 1 — Quick wins (immédiat)
1. Remplacer toutes les références `/ralph-loop` par `/batch` dans les agents
2. Documenter la distinction Code Review natif vs code-auditor vs blackemperor review
3. Ajouter la section Automemory dans CLAUDE.md

### Phase 2 — Intégration (court terme)
4. Ajouter Phase 4.5 Code Review dans 2b3
5. Intégrer `/memory` dans Gandalf pour persister les métriques de session
6. Ajouter Code Review dans Bruce Phase 5

### Phase 3 — Automation (moyen terme)
7. Implémenter les templates `/schedule` pour les audits récurrents
8. Intégrer Automemory dans Godspeed (cache diagnostic)
9. Remplacer le loop mode de task-runner par `/batch`

### Non retenu
- **Semux** : trop spécifique au terminal, pas d'impact agent
- **Voice Mode** : documentation seulement, pas de changement structurel
- **AskUserQuestion** : déjà intégré
