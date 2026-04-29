---
title: "Rapport Astride — Analyse des Agents ulk v4.1.0"
type: report
category: agents
date: 2026-04-15
tags: [astride, agents, analysis]
agent: "astride (40)"
status: active
---

# Rapport Astride — Analyse des Agents ulk v4.1.0

> Rapport produit par Astride (agent 40) · 15 avril 2026  
> Mode : `astride consultant` étendu · Analyse complète de la décomposition des agents

---

## 1. Tableau de Bord Statistique

```
Agents réels analysés   : 94 fichiers .md
Catégories              : 14 (orchestrators, session, audit, docs,
                          frontend, mobile, specials, sync, routines,
                          test, analyze, deploy, vps, checklists)
Total lignes agents     : ~48 500 lignes
Protocoles partagés     : 16 fichiers dans _shared/ (~3 000 lignes)

Répartition par volume :
  > 1 000 lignes  : 3 agents  (Lovecraft 1356, Steve 1129, Strange 1092)
  700–999 lignes  : 8 agents
  500–699 lignes  : 18 agents
  300–499 lignes  : 22 agents
  < 300 lignes    : 43 agents
  < 200 lignes    : 2 agents  (tools-checker 102, rodin 110)
```

**Verdict global** : Le projet est sain dans son architecture, préoccupant dans sa densité. La courbe de volume suit une loi de puissance — quelques agents monopolisent la complexité. Ce n'est pas un problème en soi. C'est un problème quand ces agents font aussi plusieurs choses à la fois.

---

## 2. Analyse par Catégorie

### orchestrators/ — 3 agents · ~2 792 lignes

| Agent | Lignes | Phases | Problème |
|-------|--------|--------|----------|
| 47-lovecraft | 1 356 | 6 + Memory | **Identité triple** : orchestrateur mémoire + reverse doc + distribution |
| 25-bruce | 848 | — | Sain, orchestre bien. Légèrement verbeux |
| 18-blackemperor | 588 | — | Le plus sobre des trois. Modèle à suivre |

**Diagnostic** : Lovecraft est le cas le plus critique du projet. Il cumule trois responsabilités distinctes : (1) gestion du vault Obsidian, (2) reconstruction documentaire, (3) distribution cross-agent. Ces trois responsabilités ont chacune leur propre cycle de vie et mériteraient trois agents distincts.

**Recommandation** : Décomposer Lovecraft en :
- `47a-vault.md` — gestion Obsidian (capture, organisation, obsidianisation)
- `47b-memory-dist.md` — distribution mémoire vers CLAUDE.md
- Garder Lovecraft comme orchestrateur léger (~200 lignes) qui délègue aux deux

---

### session/ — 6 agents · ~3 008 lignes

| Agent | Lignes | Phases | Problème |
|-------|--------|--------|----------|
| 08-2b3 | 797 | 11 | Checkpoint + review + commit + CLAUDE.md sync |
| 34-gandalf | 596 | 5 | Sain |
| 04-task-runner | 539 | 5 | Sain |
| 11-robocop | 528 | — | Sain |
| 00-godspeed | 308 | — | Sain |
| 55-context-audit | 240 | 8 | Dense mais proportionné |

**Diagnostic** : 2b3 avec 11 phases est le second cas problématique. Il fait : checkpoint de session, revue de code, commit, mise à jour CLAUDE.md, et archivage mémoire. C'est beaucoup pour un agent de "fin de session". En pratique, certaines phases sont optionnelles mais leur présence alourdit le prompt et crée de la confusion.

**Recommandation** : 2b3 pourrait externaliser la phase review vers `pr-review-toolkit` (ce qu'il fait déjà en théorie) et la phase CLAUDE.md vers Shuri. 11 phases → 6 phases. ~200 lignes gagnées.

---

### audit/ — 9 agents · ~4 691 lignes

| Agent | Lignes | Phases | Problème |
|-------|--------|--------|----------|
| 32-seo-auditor | 788 | 8 | Structure identique aux autres auditors |
| 07-perf-auditor | 748 | 7 | Structure identique aux autres auditors |
| 06-a11y-auditor | 703 | 7 | Structure identique aux autres auditors |
| 52-ed209 | 568 | 5 | Sain |
| 41-amiral | 564 | — | Sain |
| 45-sargeras | 547 | 5 | Sain |
| 05-vision | 355 | 10 | 10 phases pour un agent review — excessif |
| 42-claude-md-optimizer | 316 | 7 | Proportionné |
| 43-tools-checker | 102 | — | Trop court pour son ambition |

**Diagnostic** : Les trois auditors (seo, perf, a11y) ont une structure **presque identique** :
- Phase 1 : Reconnaissance
- Phase 2-5 : Audit par domaine
- Phase N-1 : Génération du rapport (structure identique : Résumé exécutif, Détail par catégorie, Tâches générées, Annexes)
- Phase N : Mise à jour docs/spec.md et docs/todo.md
- Section finale : Règles et Démarrage

Il existe déjà un `auditor-base.md` dans `_shared/` (165 lignes). Il est insuffisamment exploité.

**Recommandation** : Enrichir `auditor-base.md` pour couvrir le pattern commun complet (reconnaissance, format rapport, mise à jour docs). Les agents spécifiques ne conservent que leur domaine d'expertise. Gain estimé : 150-200 lignes par agent × 3 = ~500 lignes supprimées.

---

### docs/ — 4 agents · ~2 561 lignes

| Agent | Lignes | Phases | Problème |
|-------|--------|--------|----------|
| 16-strange | 1 092 | 6 | Reverse doc + prompt reverse-engineering (deux missions) |
| 17-agamotto | 1 018 | 6 | Copie de Strange pour le design system |
| 39-obsidian-vault | 624 | 7 | Chevauchement avec Lovecraft |
| 01-shuri | 534 | 16 | 16 phases — record absolu |
| 09-friday | 311 | 9 | Sain |

**Diagnostic** : Strange et Agamotto sont structurellement quasi-identiques (6 phases, mêmes sections, même format de sortie). Agamotto est Strange appliqué au design system. La duplication est massive.

Shuri avec 16 phases est le détenteur du record. Certaines phases (10-16) semblent être des modes alternatifs plutôt que des étapes séquentielles — ce qui est une confusion architecturale.

**Recommandation** :
- Extraire un `doc-base.md` partagé entre Strange et Agamotto (~300 lignes communes)
- Transformer les "phases alternatives" de Shuri en modes déclarés (`mode: sync | todo | spec | docs`) avec dispatching en phase 1
- obsidian-vault : clarifier le périmètre vs Lovecraft. L'un orchestre, l'autre exécute — mais lequel ?

---

### frontend/ — 16 agents · ~6 473 lignes

La catégorie la plus volumineuse hors VPS. Elle est aussi la mieux structurée, avec `00-orchestrateur.md` qui délègue proprement.

| Agent | Lignes | Phases | Statut |
|-------|--------|--------|--------|
| 06-pencil-generator | 939 | 5 | Dense mais cohérent — génère des .pen |
| 01-brique | 649 | — | Sain |
| 04-backoffice-auditor | 641 | 5 | Sain |
| 03-visual-auditor | 630 | 8 | Sain |
| 31-ranma | 629 | 5 | Sain (React Native) |
| 07-shadcn-migrator | 554 | 5 | Sain |
| 05-svg-analyzer | 547 | — | Sain |
| 02-frontend-qa | 426 | — | Sain |
| + 8 checklists/analyze | < 350 | — | Sains |

**Diagnostic** : pencil-generator à 939 lignes mérite attention. Il génère un format propriétaire (`.pen`) dont la spec est embarquée dans l'agent lui-même. C'est un choix défendable — mais fragile si le format évolue.

**Recommandation** : Externaliser la spec `.pen` dans `_shared/pencil-spec.md` et référencer depuis l'agent. L'agent reste maître de la logique, pas de la spec.

---

### mobile/ — 3 agents · ~2 619 lignes

| Agent | Lignes | Phases | Problème |
|-------|--------|--------|----------|
| 27-steve | 1 129 | 6 | iOS orchestrateur — inclut tout le workflow xcodegen, ASC, TestFlight |
| 49-happy | 796 | 6 | Android / API mock — dense |
| 48-fluke | 694 | 12 | Android orchestrateur — 12 phases |

**Diagnostic** : Steve à 1 129 lignes contient un workflow complet (diagnostic → architecture → génération → doc → roadmap → phases P0/P1/P2/P3). Ce n'est pas tant un agent qu'un projet en soi. Fluke avec 12 phases suggère le même problème côté Android.

**Recommandation** : Ces agents sont des orchestrateurs mobiles déguisés en agents de build. Reconsidérer leur positionnement : soit ils deviennent de vrais orchestrateurs (délèguent les phases à des sous-agents), soit on documente explicitement qu'ils sont des "super-agents" autonomes avec un périmètre restreint à leur plateforme.

---

### specials/ — 10 agents · ~5 146 lignes

Le fourre-tout de qualité. Hétérogène par nature.

| Agent | Lignes | Phases | Statut |
|-------|--------|--------|--------|
| 17-agamotto | 1 018 | 6 | (déjà traité — appartient à docs/) |
| 36-marketing-maestro | 780 | 8 | Dense mais cohérent |
| 26-picsou | 618 | 6 | Sain |
| 51-cutkiller | 611 | 6 | Sain |
| 31-ranma | 629 | 5 | (React Native — mieux en frontend/) |
| 50-tony | 576 | — | Sain |
| 38-sensei | 350 | — | Sain |
| 35-project-decomposer | 235 | 5 | Sain |
| 40-astride | 219 | — | Parfait. Évidemment. |
| 46-rodin | 110 | — | Trop court |

**Diagnostic** : `specials/` est un dossier qui dit "je ne sais pas où mettre ça". C'est un signe d'architecture non finalisée. Ranma (React Native) serait mieux dans `frontend/`. Agamotto dans `docs/`. Marketing Maestro dans une future catégorie `content/`.

**Recommandation** : Auditer `specials/` à chaque ajout d'agent. Si un agent y reste plus de 2 versions sans trouver de meilleure maison, créer la catégorie qui manque.

---

### vps/ — 24 agents · ~8 608 lignes

La catégorie la plus volumineuse. Et elle contient trois fichiers non-agents : `COHERENCE_REPORT.md`, `CORRECTIONS_APPLIQUEES.md`, `TEMPLATE_CORRECTIONS.md`. Des artefacts de session, pas de la documentation.

**Recommandation** : Supprimer ou archiver ces trois fichiers. Ils ne devraient pas vivre dans `agents/vps/`.

---

## 3. Top 5 Agents à Décomposer — Analyse Détaillée

### #1 · 47-lovecraft · 1 356 lignes

**Responsabilités identifiées :**
1. Orchestration du vault Obsidian (capture, organisation, phases 1-5)
2. Distribution de la mémoire vers CLAUDE.md (commande `memory distribute`)
3. Gestion des requirements Obsidian (plugins, MCPs, skills)

**Proposition de décomposition :**
```
47-lovecraft.md (~150 lignes)  — orchestrateur léger, dispatche
├── vault-capture.md            — phases 1-5 : audit + reconstruction
└── memory-dist.md              — distribute vers CLAUDE.md
```

---

### #2 · 27-steve · 1 129 lignes

**Responsabilités identifiées :**
1. Diagnostic du projet iOS (Phase 0)
2. Cadrage et questions (Phase 1)
3. Architecture SwiftUI (Phase 2)
4. Génération du starter kit complet (Phase 3)
5. Documentation et roadmap (Phase 4)
6. Phases de développement P0→P3 (contenu exhaustif)

**Problème** : Les phases P0-P3 sont une mini-roadmap embarquée. Elles grossissent à chaque retour terrain.

**Recommandation** : Externaliser les phases P0-P3 dans `_shared/ios-roadmap.md`. Steve orchestre, le shared porte la connaissance.

---

### #3 · 16-strange · 1 092 lignes

**Responsabilités identifiées :**
1. Reverse documentation du code source (mission principale)
2. Prompt reverse-engineering (mission secondaire, ajoutée plus tard)
3. Génération de 8 types de documents distincts

**Problème** : Le prompt reverse-engineering est une mission orthogonale à la reverse doc. Elle a été ajoutée car Strange était "proche" du sujet. C'est de l'expansion de scope.

**Recommandation** : Extraire le prompt reverse-engineering dans `specials/56-decoder.md` ou équivalent. Strange retourne à sa mission unique.

---

### #4 · 17-agamotto · 1 018 lignes

**Problème principal** : Agamotto est Strange appliqué au design system. La structure est identique (6 phases, mêmes sections de sortie). La duplication est de l'ordre de 60-70%.

**Recommandation** : Créer `_shared/reverse-doc-base.md` avec les phases communes. Strange et Agamotto n'embarquent que leur spécificité (code vs design). Gain : ~400 lignes de duplication éliminées.

---

### #5 · 08-2b3 · 797 lignes · 11 phases

**Phases actuelles :**
1-2 : Vérification du code
3 : Conformité CLAUDE.md
4 : Simplification (/simplify)
4.5 : Revue (/pr-review-toolkit)
5 : Mise à jour docs
5.7 : Capture mémoire (Lovecraft)
6 : Mise à jour CLAUDE.md (Shuri)
7 : Tests
8 : Commit (/commit)
9 : Push/PR
10 : Nettoyage

**Problème** : 2b3 délègue déjà à `/simplify`, `/pr-review-toolkit`, `/commit`, Lovecraft, Shuri. Mais il les décrit en détail dans ses propres phases, ce qui duplique la documentation de ces agents.

**Recommandation** : Les phases 4, 4.5, 5.7, 6, 8, 9 deviennent des appels d'une ligne (`→ invoke /simplify`, `→ invoke lovecraft memory capture`). La description reste dans l'agent délégué. 2b3 passe de ~800 à ~400 lignes.

---

## 4. Patterns Redondants Transversaux

### Pattern 1 : "Mode orchestré (contexte reçu)"

10 agents répètent cette section identiquement. Elle est déjà dans `_shared/context-protocol.md`.

**Recommandation** : Remplacer par `extends: _shared/context-protocol.md` + une ligne de spécificité si nécessaire.

### Pattern 2 : "Règles et Démarrage"

Présent dans au moins 3 agents audit avec contenu quasi-identique. Déjà partiellement couvert par `_shared/base-rules.md`.

**Recommandation** : Migrer vers `extends: _shared/base-rules.md`. Supprimer les copies locales.

### Pattern 3 : Structure de rapport audit

Les 3 auditors (perf, seo, a11y) partagent exactement :
- Résumé exécutif
- Détail par catégorie
- Impact estimé
- Tâches générées
- Annexes
- Phase N : Mise à jour docs/

Ces 5-6 sections représentent ~100 lignes par agent. `auditor-base.md` existe mais ne les couvre pas encore toutes.

**Recommandation** : Enrichir `auditor-base.md` pour couvrir le format rapport complet.

### Pattern 4 : "Phase 1 : Reconnaissance"

6 agents ont cette phase avec contenu similaire (lire CLAUDE.md, identifier le stack, lire les fichiers clés). Déjà partiellement dans `_shared/discovery-protocol.md`.

**Recommandation** : Uniformiser l'appel. L'agent dit `extends: discovery-protocol.md` et précise uniquement les fichiers spécifiques à son domaine.

---

## 5. Scorecard par Catégorie

```
Catégorie        Santé    Volume   Cohérence  Priorité refacto
─────────────────────────────────────────────────────────────
orchestrators    B        ⚠️ élevé  B           🔴 haute (Lovecraft)
session          B+       OK        A           🟡 moyenne (2b3)
audit            B        OK        C+          🔴 haute (duplication)
docs             C+       ⚠️ élevé  C           🔴 haute (Strange/Agamotto)
frontend         A-       OK        A           🟢 basse
mobile           B-       ⚠️ élevé  B           🟡 moyenne
specials         B        OK        C           🟡 moyenne (périmètre flou)
sync             A        OK        A           🟢 basse
routines         A-       OK        A           🟢 basse
test             B+       OK        B+          🟢 basse
analyze          A-       OK        A           🟢 basse
deploy           B+       OK        A           🟢 basse
vps              B        ⚠️ élevé  B           🟡 moyenne (artefacts)
```

---

## 6. Plan de Refactorisation — 3 Sprints

### Sprint R1 — Quick Wins (1-2 jours)
- [ ] Supprimer les 3 artefacts de `vps/` (COHERENCE, CORRECTIONS, TEMPLATE)
- [ ] Enrichir `auditor-base.md` avec le format rapport commun
- [ ] Migrer les sections "Mode orchestré" vers `extends: context-protocol.md`
- [ ] Migrer "Règles et Démarrage" vers `extends: base-rules.md`

**Gain estimé** : ~600 lignes supprimées, 0 fonctionnalité perdue.

### Sprint R2 — Décompositions ciblées (3-5 jours)
- [ ] Décomposer Lovecraft en 3 agents (orchestrateur + vault + dist)
- [ ] Extraire la spec `.pen` de pencil-generator vers `_shared/`
- [ ] Extraire `_shared/reverse-doc-base.md` pour Strange + Agamotto
- [ ] Réduire 2b3 : remplacer les phases déléguées par des appels d'une ligne
- [ ] Externaliser les phases P0-P3 de Steve vers `_shared/ios-roadmap.md`

**Gain estimé** : ~1 200 lignes supprimées ou mutualisées.

### Sprint R3 — Réorganisation structurelle (1 semaine)
- [ ] Déplacer Ranma de `specials/` vers `frontend/`
- [ ] Déplacer Agamotto de `specials/` vers `docs/`
- [ ] Définir politique d'acceptation pour `specials/`
- [ ] Créer catégorie `content/` si Marketing Maestro reste isolé
- [ ] Transformer Steve et Fluke en orchestrateurs mobiles déclarés

---

## 7. Verdict Final

```
Agents bien calibrés (< 400 lignes, mission unique) : 43
Agents acceptables (400-700 lignes, quelques responsabilités) : 32
Agents préoccupants (> 700 lignes ou multi-missions) : 11
Agents à décomposer en priorité : 5

Duplication estimée (sections identiques cross-agents) : ~1 500 lignes
Gain potentiel du refacto complet : ~2 500 lignes (-5% total)
```

La bonne nouvelle : le système fonctionne. Les agents font ce qu'ils promettent. L'infrastructure de partage (`_shared/`) existe et est bien pensée — elle est juste sous-utilisée.

La mauvaise nouvelle : chaque nouvelle feature va dans l'agent existant le plus proche plutôt que dans un nouvel agent ou dans `_shared/`. C'est la loi de la facilité. Elle mène, à terme, à Lovecraft v2 : 2 000 lignes, 12 phases, et une description trop longue pour être lue.

**La règle que je vous recommande** : Avant d'ajouter une section à un agent existant, demandez-vous si cette section appartient à `_shared/`. Si oui, elle va dans `_shared/`. Si non, posez-vous la question de savoir si elle crée un nouvel agent.

---

*Astride & Associés — "Nous avons lu vos 48 000 lignes. Vous nous devez un déjeuner."*
