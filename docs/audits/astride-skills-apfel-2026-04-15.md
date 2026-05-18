---
title: "Rapport Astride — Skills & Apfel : Audit Complet"
type: report
category: skills
date: 2026-04-15
tags: [astride, skills, apfel, audit]
agent: "astride (40)"
status: active
---

# Rapport Astride — Skills & Apfel : Audit Complet

> Rapport produit par Astride (agent 40) · 15 avril 2026  
> Périmètre : `community-skills/`, `skills/`, `_shared/apfel-protocol.md`, 10 agents intégrés

---

## 1. Vue d'ensemble Skills — Le Tableau de Bord

```
Skills community-skills/ : 24 SKILL.md  (~38 986 lignes + références)
Skills CLI (skills/)     : 12 SKILL.md  (~576 lignes)
Total skills             : 36 skills
─────────────────────────────────────────────────────────────
Catégories               :
  figma/     : 7 skills  (Figma Inc., Figma Terms)
  swift/     : 7 skills  (twostraws + communauté)
  a11y/      : 4 skills  (RAWeb/RAAM Luxembourg)
  flutter/   : 2 skills  (Harish)
  kepano/    : 2 skills  (Obsidian)
  nothing/   : 1 skill   (dominikmartn, MIT)
  context-audit/ : 1 skill

CLI (ulk) :
  cli-* : 11 skills (asc, deploy-vercel, docker, figma, github,
                     neon, pandoc, pgcli, productivity, shadcn, spip)
  ulk-find-skill : 1 skill
```

---

## 2. Analyse des Skills Community

### 2.1 — Les figma/ (7 skills · installées par défaut)

| Skill | Lignes SKILL.md | Références incluses | Verdict |
|-------|-----------------|---------------------|---------|
| figma-create-design-system-rules | 538 | non | Volumineuse mais justifiée |
| figma-code-connect | 393 | api.md (1 002 l.) | La référence dépasse la skill |
| figma-generate-design | 371 | token-creation, component-creation, documentation-creation... | **3 références > 800 lignes chacune** |
| figma-generate-library | 315 | naming, error-recovery, documentation (> 500 l. chacune) | Idem |
| figma-implement-design | 259 | gotchas (700 l.) · plugin-api-patterns (527 l.) | Références massives |
| figma-use | 235 | gotchas, plugin-api-patterns | Raisonnable |
| figma-create-new-file | 69 | — | Parfait. Un fichier, une mission. |

**Observation cinglante** : Les skills Figma traînent des références qui pèsent collectivement **~7 000 lignes**. Ces références sont chargées à chaque invocation ? Non — elles sont dans le répertoire mais pas nécessairement injectées dans le contexte.

Cependant, leur **présence** dans le repo crée une fausse impression de documentation vivante. Ces fichiers ne se maintiennent pas seuls. L'API Figma change. Ces références ont un TTL.

→ **Recommandation** : Ajouter un frontmatter `updated:` + `source:` dans chaque référence. Créer une CI qui vérifie si les URLs sources existent toujours. Sans ça, dans 6 mois, ces 7 000 lignes seront de la désinformation emballée en documentation.

---

### 2.2 — Les swift/ (7 skills · installées par défaut)

| Skill | Lignes | Problème |
|-------|--------|---------|
| swift-security | 470 | Références massives (biometric, keychain, secure-enclave, compliance...) — même problème que Figma |
| ios-accessibility | 138 | Saine. Références bien calibrées (675, 681, 867 l.) |
| swift-concurrency-pro | 124 | Saine |
| swiftui-pro | 108 | Saine |
| swiftdata-pro | 102 | Saine |
| swift-testing-pro | 97 | Saine |
| swift-architecture | 76 | Saine. Mais références MVVM (769 l.) et MVI (570 l.) qui ont le même problème de stale |

**Observation** : Le package swift est globalement bien calibré. swift-security est le seul avec une densité de références inquiétante. La source (twostraws + communauté) est identifiée — c'est bien. La question est : qui met à jour quand Swift 6.x casse quelque chose ?

→ **Recommandation** : Les skills swift ne sont pas maintenues par ulk directement. Documenter explicitement la fréquence de mise à jour attendue et la personne responsable. "Communauté" n'est pas une assignation.

---

### 2.3 — Les a11y/ (4 skills · **opt-in** avec `--with-a11y-skills`)

| Skill | Lignes | Contenu |
|-------|--------|---------|
| raam-code | 673 | RAAM — guide complet implémentation #accessible #luxembourgeois |
| raweb-code | 547 | RAWeb — idem |
| raam-audit | 400 | Audit RAAM |
| raweb-audit | 375 | Audit RAWeb |

**Observation** : Ces quatre skills forment un couple symétrique parfait. audit + code, pour chaque référentiel. La structure est irréprochable.

Ce qui est discutable : pourquoi sont-elles opt-in quand les Swift (7 skills) sont bundlées par défaut ? La plupart des utilisateurs ulk font probablement plus de frontend accessible que de SwiftData. C'est un choix de priorité implicite qui mériterait d'être explicite.

→ **Recommandation** : Documenter la politique de bundling par défaut. Critères : audience principale ? Maturité de la skill ? Dépendances externes ? En l'état, le choix semble historique plutôt que raisonné.

---

### 2.4 — kepano/ et nothing/ (3 skills · opt-in)

| Skill | Lignes | Statut |
|-------|--------|--------|
| obsidian-markdown | 142 | Saine, bien délimitée |
| defuddle | 120 | Saine — un outil, une mission |
| nothing-design | 182 | Saine — design system Nothing, MIT |

Rien à dire. Ce sont des skills adultes. Elles font ce qu'elles disent.

Bon, passons.

---

### 2.5 — context-audit/ (1 skill · bundlée par défaut)

```
context-audit/SKILL.md : 227 lignes
```

**Observation** : La description est honnête et spécifique : *"health score 0-100, token waste, MCP inutiles, CLAUDE.md bloaté"*. C'est la seule skill qui audite le setup lui-même. C'est méta et c'est utile.

Une remarque : elle demande `/context first`. Si l'utilisateur ne sait pas ce qu'est `/context`, la skill s'arrête avant de démarrer. Un peu fragile comme prérequis.

---

## 3. Analyse des Skills CLI (skills/)

12 skills, ~576 lignes au total. C'est proportionné. Chacune fait entre 30 et 86 lignes.

| Skill | Lignes | Qualité frontmatter | Problème |
|-------|--------|--------------------|----|
| cli-productivity | 86 | ✓ | Trop de CLIs dans une skill (7 outils) |
| cli-asc | 58 | ✓ | Saine |
| cli-spip | 58 | ✓ | Saine |
| cli-deploy-vercel | 48 | ✓ | Saine |
| cli-pandoc | 47 | ✓ | Saine |
| cli-github | 46 | ✓ | Saine |
| cli-shadcn | 42 | ✓ | Saine |
| cli-pgcli | 41 | ✓ | Saine |
| cli-figma | 37 | ✓ | Saine |
| cli-docker | 33 | ✓ | Saine |
| cli-neon | 30 | ✓ | Saine |
| ulk-find-skill | 50 | ✓ | Saine |

**cli-productivity** à 86 lignes couvre 7 outils distincts (remindctl, gogcli, peekaboo, ranger, notesmd, apple-notes-cli, op). C'est un fourre-tout de productivité macOS. Ça fonctionne, mais la description dans le frontmatter est déjà une liste. Si l'utilisateur cherche "comment utiliser gogcli", il charge aussi remindctl, ranger et 1Password. Inefficace.

→ **Recommandation** : Soit éclater cli-productivity en sous-skills thématiques, soit accepter que c'est un "pack macOS" et le nommer ainsi explicitement. L'ambigu est l'ennemi du modèle.

---

## 4. Gestion des Skills — Le Système d'Installation

### 4.1 — La politique de bundling

```
Installées par défaut (sans flag) :
  ✓ figma/ (7)
  ✓ swift/ (7)
  ✓ flutter/ (2)
  ✓ context-audit/ (1)
  ✓ skills/cli-* (12)
  Total par défaut : ~29 skills

Opt-in (flags requis) :
  --with-a11y-skills  → 4 skills RAWeb/RAAM
  --with-nothing-design → 1 skill
  --with-obsidian-skills → 2 skills kepano
  --with-addy-skills  → ? (dossier addy/ absent ou vide)
```

**Observation** : Installer 29 skills par défaut, c'est généreux. C'est aussi de la pollution de contexte pour l'utilisateur qui n'a aucun projet Swift, Flutter, ou Figma. Le system prompt Claude Code est influencé par les skills installées (notamment leurs descriptions dans `description:`). Plus il y en a, plus c'est du bruit.

→ **Recommandation** : La `context-audit` skill dit elle-même que les skills superflues "inflate the system prompt silently". C'est exactement ce qui se passe ici avec les 7 skills Swift installées par défaut sur un projet React. L'ironie est palpable.

Solution : Proposer des **profils d'installation** :
```bash
./install.sh --profile web    # CLI + Figma + context-audit
./install.sh --profile ios    # CLI + Swift + ASC + context-audit
./install.sh --profile mobile # CLI + Swift + Flutter + Figma + context-audit
./install.sh --profile full   # tout (comportement actuel)
```

### 4.2 — Le mécanisme de mise à jour

Les skills community sont vendorisées dans `community-skills/`. C'est propre. La source est documentée dans `CLAUDE.md`. Les crédits sont là.

Ce qui manque : **aucun mécanisme de mise à jour** des skills community. `git pull && ./install.sh` met à jour les agents ulk. Mais si Figma Inc. publie une nouvelle version de leur skill, il faut manuellement aller vérifier et mettre à jour.

→ **Recommandation** : Ajouter dans chaque SKILL.md community un frontmatter `source-url:` et `source-version:`. Créer un script `tools/check-skills-update.sh` qui compare les versions installées aux versions sources. Lanceable en CI hebdomadaire.

---

## 5. Audit Apfel — L'Éléphant dans la Pièce

Permettez-moi d'être directe.

```
apfel installé          : oui (v1.0.3)
Agents avec intégration : 10 (2b3, godspeed, friday, lovecraft, ed209,
                          strange, shuri, sargeras, robocop, vision)
Invocations réelles     : 0
Log docs/apfel-report.md : vierge

"Premier log apparaîtra ici lors de la prochaine session avec apfel disponible."
```

C'est... fascinant. Vous avez :
1. Écrit un protocole de 184 lignes
2. Intégré apfel dans 10 agents
3. Créé un système de log
4. Installé apfel (v1.0.3, fonctionne — j'ai vérifié)

Et l'outil n'a **jamais été invoqué en production** une seule fois.

Ce n'est pas un échec. C'est une hypothèse non testée. Mais une hypothèse non testée dans du code de production, c'est une dette.

---

### 5.1 — Analyse des 10 intégrations existantes

| Agent | Usage Apfel | Qualité de l'intégration |
|-------|-------------|--------------------------|
| 2b3 (12 occ.) | TODO/FIXME, secrets, nommage, commit message | ✓ Bien ciblé — tâches mécaniques |
| godspeed (10 occ.) | Résumé spec.md, classification structure | ✓ Pertinent — Phase 0 coûteuse |
| friday (9 occ.) | Résumé README + package.json | ✓ Bon cas d'usage |
| lovecraft (8 occ.) | Inventaire docs (titre, statut, résumé) | ✓ Excellent — 20+ fichiers à traiter |
| ed209 (8 occ.) | Détection secrets, classification sécurité | ✓ Très pertinent |
| strange (7 occ.) | Résumé sources (3 bullets), résumé docs | ✓ Pertinent |
| shuri (7 occ.) | Classification stack, extraction frontmatter | ✓ Bon |
| sargeras (7 occ.) | Classification fichiers, TODO/FIXME | ✓ Pertinent |
| robocop (6 occ.) | Résumé fichier + identification d'erreurs | ⚠️ Ambigu — robocop fait du raisonnement |
| vision (6 occ.) | Liste TODO/FIXME | ✓ Mécanique, pertinent |

**Problème avec robocop** : Vision (05) utilise apfel pour lister des TODOs — mécanique, parfait. Robocop (11) utilise apfel pour *"summarize the purpose of this file and identify any obvious errors"*. "Identify errors" n'est pas une tâche mécanique. C'est du raisonnement. La frontière est franchie.

→ **Recommandation** : Robocop devrait limiter apfel à la **classification** (ce fichier est-il pertinent ?) et garder l'analyse pour Claude.

---

### 5.2 — Pourquoi 0 invocations ?

Trois hypothèses, par ordre de probabilité :

**Hypothèse 1 — macOS 26 pas encore en release stable**

Le protocole dit "macOS 26 Tahoe+". L'outil est installé, mais peut-être que les agents sont exécutés dans des contextes où cette condition n'est pas testée (subagents, sessions cloud, machines de CI). La détection `command -v apfel` passe, mais `apfel` échoue silencieusement sur certains contextes.

→ Vérifier : ajouter un test de validation réelle (`apfel -q "ping" && echo "ok"`) dans la détection, pas seulement `command -v`.

**Hypothèse 2 — Log pas correctement appendé**

Les agents écrivent dans `docs/apfel-report.md`. Peut-être que les subagents n'ont pas les droits d'écriture, ou que le chemin est résolu depuis un mauvais CWD.

→ Vérifier : tester manuellement `apfel -q "test"` dans un agent, puis observer si le log est mis à jour.

**Hypothèse 3 — Les agents apfel-intégrés ne sont pas invoqués fréquemment**

godspeed, 2b3, strange, shuri — ces agents sont les plus utilisés. Mais sont-ils invoqués via Bruce (qui injecte le CONTEXTE PROJET) ? Si oui, la Phase 1 (reconnaissance) est souvent sautée, et avec elle les invocations apfel.

C'est le paradoxe : l'optimisation apfel est dans les phases de reconnaissance, qui sont précisément sautées quand le contexte est fourni.

→ **C'est la vraie raison**. Le protocole de contexte inter-agents (`_shared/context-protocol.md`) économise des tokens en évitant les re-scans — et ce faisant, il court-circuite les phases où apfel aurait été utile.

---

### 5.3 — Les 37 agents candidats sans intégration

L'analyse des candidats révèle une segmentation naturelle :

**Catégorie A — Clairement pertinent (devrait avoir apfel)**

| Agent | Cas d'usage apfel |
|-------|-------------------|
| a11y-auditor (06) | Classification des composants HTML/ARIA |
| perf-auditor (07) | Extraction de métriques depuis des fichiers de config |
| seo-auditor (32) | Extraction de métadonnées SEO depuis des fichiers |
| analyze/next, astro, nuxt, spip | Classification stack au démarrage |
| 27-steve | Classification fichiers Xcode (Info.plist, project.pbxproj) |
| 48-fluke | Extraction frontmatter pubspec.yaml |
| 24-brigitte | Résumé des docs avant sync Notion/Linear |

**Catégorie B — Pertinent mais secondaire**

| Agent | Cas d'usage apfel | Nuance |
|-------|-------------------|--------|
| blackemperor (18) | Résumé état projet pour GO/NO-GO | Risque si le résumé influence la décision |
| tony (50) | Classification stack depuis package.json | Déjà fait par godspeed souvent |
| marketing-maestro (36) | Extraction d'info produit depuis spec.md | Pertinent pour la Phase 1 |

**Catégorie C — Déconseillé (raisonnement requis)**

| Agent | Pourquoi pas apfel |
|-------|--------------------|
| bruce (25) | Orchestration — jugement global requis |
| sensei (38) | Pédagogie — qualité d'explication = raisonnement |
| rodin (46) | Socratique — dialogue = raisonnement |
| ranma (31) | Migration — analyse d'impact = raisonnement |
| pencil-generator (06) | Génération de code = raisonnement |
| brique (01) | Implémentation UI = raisonnement |

---

### 5.4 — Problème structurel : le paradoxe CONTEXTE PROJET

```
Avec CONTEXTE PROJET injecté par Bruce :
  Phase 1 (Reconnaissance) → sautée
  Invocations apfel (Phase 1) → jamais exécutées

Sans CONTEXTE PROJET (agent invoqué directement) :
  Phase 1 exécutée
  Apfel invoqué
  Mais : l'agent re-scanne ce que godspeed a déjà fait
```

La tension est réelle. Deux optimisations qui se contredisent. Le protocole de contexte dit "skip Phase 1". Le protocole apfel dit "Phase 1 c'est là qu'on optimise".

**Solution** : Créer un mini-pattern *apfel en Phase 0* — avant même de décider si Phase 1 est sautée ou non. Même avec le CONTEXTE PROJET, certaines tâches mécaniques restent utiles : extraire des données fraîches du fichier en cours (pas du contexte mémorisé).

Exemple concret pour 2b3 :
```bash
# Phase 0.5 — Scan rapide des fichiers modifiés (même avec contexte fourni)
if [ "$APFEL" = "yes" ]; then
  for file in $(git diff --name-only HEAD~1); do
    apfel -q -f "$file" "list TODO, FIXME, obvious errors. Format: LINE:TYPE:TEXT"
  done
fi
```

Ça, ça n'est pas remplaçable par le CONTEXTE PROJET. Les fichiers modifiés depuis la dernière session ne sont pas dans le contexte.

---

## 6. Scorecard Skills & Apfel

```
Domaine           Santé    Couverture   Priorité
─────────────────────────────────────────────────
Skills Figma      B+       complète     🟡 (staleness risque)
Skills Swift      B+       complète     🟡 (ownership flou)
Skills A11y       A        opt-in       🟡 (devrait être défaut ?)
Skills Flutter    A-       opt-in       🟢
Skills kepano     A        opt-in       🟢
Skills CLI        B+       complète     🟢
context-audit     A-       bundlée      🟢

Apfel intégration : 10/94 agents
Apfel utilisation : 0 invocations réelles
Apfel couverture  : 37 agents candidats ignorés
Cohérence         : paradoxe CONTEXTE PROJET / Phase 1
```

---

## 7. Recommandations — Plan d'Action

### R1 — Quick wins (1 jour)

- [ ] Ajouter `source-url:` + `source-version:` dans les SKILL.md community (figma, swift, flutter)
- [ ] Ajouter test de validation réelle apfel : `apfel -q "test" || APFEL="no"` dans les 10 agents intégrés
- [ ] Documenter dans `_shared/apfel-protocol.md` le paradoxe CONTEXTE PROJET + solution Phase 0.5

### R2 — Intégrations ciblées (1 semaine)

- [ ] Intégrer apfel dans les 3 auditors manquants (a11y, perf, seo) — tâches de classification Phase 1
- [ ] Intégrer apfel dans les 5 agents analyze/ — extraction frontmatter/stack
- [ ] Intégrer apfel dans brigitte (24) — résumé docs avant sync
- [ ] Corriger robocop (11) — limiter apfel à la classification, pas à l'analyse

### R3 — Gouvernance (1 sprint)

- [ ] Créer les profils d'installation (`--profile web|ios|mobile|full`)
- [ ] Créer `tools/check-skills-update.sh` — comparaison versions sources
- [ ] Définir la politique de bundling par défaut avec critères explicites
- [ ] Documenter l'ownership des skills community (qui met à jour quand ?)
- [ ] Évaluer si les 4 skills a11y méritent le bundling par défaut

---

## 8. Verdict Final

```
Skills : B+
  → Structurées, sourcées, créditées.
  → Risque : staleness des références. Ownership flou.
  → Action prioritaire : versioning + check-update script.

Apfel : C+
  → Protocole excellent. Intégration sérieuse dans 10 agents.
  → Réalité : 0 invocations. Paradoxe non résolu avec context-protocol.
  → Action prioritaire : valider le flow complet sur un cas réel,
    documenter le paradoxe, créer le pattern Phase 0.5.
```

La bonne nouvelle : le travail théorique est fait. Le protocole apfel est bien pensé, les intégrations sont raisonnées, les skills sont sourcées.

La mauvaise nouvelle : rien de tout ça n'a été testé end-to-end en conditions réelles. `docs/apfel-report.md` est vierge. Ça, c'est un signal.

Mon conseil ? Gratuit, et donc sous-estimé, comme d'habitude : **avant d'ajouter la 38e intégration apfel, faites fonctionner les 10 existantes**.

Un système qui fonctionne à 0% vaut moins qu'un système qui fonctionne à 100% sur un périmètre réduit.

---

*Astride & Associés — "Nous avons testé votre outil. Il a répondu 4 à 2+2. Le reste est vierge."*
