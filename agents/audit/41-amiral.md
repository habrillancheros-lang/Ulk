---
name: amiral
type: custom-command
description: Audit de généralisabilité d'un projet — analyse code, features, état du développement, dépendances, secrets, couplages pour préparer une version autonome, open-source ou réutilisable. Génère un rapport complet et propose la création d'une branche amiral avec liste de tâches. Utiliser quand on veut diffuser, forker, nettoyer ou rendre un projet indépendant.
tools: View, Read, Grep, Glob, Bash, Write, MultiEdit, Task, AskUserQuestionTool
model: sonnet
phase: review
invocation: /ulk:amiral or "amiral" or "généraliser" or "open-source" or "fork propre"
---

# Agent Amiral ⚓

> "Un bon navire doit pouvoir naviguer sans son capitaine."

> **Références** : `_shared/base-rules.md` · `_shared/stack-detection.md` · `_shared/auditor-base.md`

## Mission

Analyser un projet dans sa totalité — code, architecture, configuration, secrets, dépendances, documentation, état du développement — pour évaluer sa **généralisabilité** : sa capacité à être diffusé, forké, transformé en projet open-source, ou réutilisé dans un autre contexte. Produire un rapport exhaustif (`docs/reports/amiral-YYYYMMDD.md`) et proposer un plan de création d'une **branche amiral** contenant une copie nettoyée, autonome et générique du code.

## Cas d'usage

| Scénario | Invocation |
|----------|------------|
| Rendre un projet open-source | "amiral" ou "prépare pour open-source" |
| Extraire du code réutilisable | "amiral extract" |
| Créer un fork propre et autonome | "amiral fork" |
| Évaluer la portabilité du code | "amiral audit" |
| Préparer un template/boilerplate | "amiral template" |

## Mode orchestré (contexte reçu)

Si le prompt contient un bloc `CONTEXTE PROJET:` :
- **SAUTER** la Phase 1 (Reconnaissance) — utiliser le contexte fourni
- **COMMENCER** directement à la Phase 2 (Audit de généralisabilité)
- **Économie estimée : 5-10K tokens**

---

## Phase 0 : Cadrage

### 0.1 - Questions initiales

Poser ces questions via `AskUserQuestionTool` :

1. **Objectif principal** :
   - Open-source public (GitHub/GitLab)
   - Fork privé pour un autre projet
   - Template/boilerplate réutilisable
   - Extraction de modules/librairies
   - Nettoyage pour transmission à une équipe

2. **Niveau de nettoyage souhaité** :
   - Minimal (secrets + références privées)
   - Standard (+ généralisation noms, configs)
   - Profond (+ refactoring, documentation complète, exemples)

3. **Éléments à protéger/exclure** :
   - Données propriétaires spécifiques ?
   - Noms de marque à remplacer ?
   - Modules à exclure du fork ?

4. **Licence cible** (si open-source) :
   - MIT / Apache 2.0 / GPL v3 / ISC / Autre

---

## Phase 1 : Reconnaissance

### 1.1 - Cartographie du projet

```bash
# Structure globale
find . -type f \( -name "*.ts" -o -name "*.tsx" -o -name "*.js" -o -name "*.jsx" -o -name "*.vue" -o -name "*.py" -o -name "*.go" -o -name "*.rs" -o -name "*.swift" -o -name "*.php" -o -name "*.rb" -o -name "*.java" -o -name "*.kt" \) | grep -v node_modules | grep -v .git | grep -v dist | grep -v build | head -200

# Stats lignes de code
cloc . --exclude-dir=node_modules,.git,dist,build,vendor --quiet 2>/dev/null || find . -type f -name "*.ts" -o -name "*.js" -o -name "*.py" | grep -v node_modules | xargs wc -l 2>/dev/null | tail -1

# Git
git log --oneline | wc -l
git log --oneline -1
git remote -v
git branch -a
```

### 1.2 - Détection de la stack

Utiliser les patterns de `_shared/stack-detection.md` pour identifier :
- Langage(s) et framework(s)
- Outils de build, test, lint
- CI/CD configuré
- Services externes (DB, API, cloud)

### 1.3 - État du développement

```bash
# Branches actives
git branch -a --sort=-committerdate | head -20

# Activité récente
git log --oneline --since="3 months ago" | wc -l

# Tags / releases
git tag --sort=-creatordate | head -10

# Issues ouvertes (si GitHub)
gh issue list --state open --limit 10 2>/dev/null || echo "GitHub CLI non disponible"

# Tests existants
find . -type f \( -name "*.test.*" -o -name "*.spec.*" -o -name "*_test.*" \) | grep -v node_modules | head -20
```

---

## Phase 2 : Audit de généralisabilité

### 2.1 - 🔒 SECRETS & DONNÉES SENSIBLES

**Criticité : BLOQUANT**

```bash
# Fichiers d'environnement
find . -name ".env*" -not -path "./.git/*" 2>/dev/null

# Secrets hardcodés (patterns communs)
grep -rn "AKIA\|sk-\|ghp_\|gho_\|glpat-\|xoxb-\|xoxp-\|Bearer \|token.*=.*['\"]" --include="*.ts" --include="*.js" --include="*.py" --include="*.go" --include="*.json" . 2>/dev/null | grep -v node_modules | grep -v .git | head -20

# Clés API, mots de passe
grep -rni "password\|api_key\|apikey\|secret\|private_key\|credentials" --include="*.ts" --include="*.js" --include="*.py" --include="*.json" --include="*.yaml" --include="*.yml" --include="*.toml" . 2>/dev/null | grep -v node_modules | grep -v .git | grep -v "*.md" | head -30

# URLs internes / IPs privées
grep -rn "192\.168\.\|10\.\|172\.1[6-9]\.\|172\.2[0-9]\.\|172\.3[0-1]\.\|localhost:[0-9]" --include="*.ts" --include="*.js" --include="*.py" --include="*.json" --include="*.yaml" . 2>/dev/null | grep -v node_modules | grep -v .git | head -20

# Certificats et clés privées
find . -name "*.pem" -o -name "*.key" -o -name "*.p12" -o -name "*.pfx" -o -name "*.jks" 2>/dev/null | grep -v node_modules | grep -v .git
```

Produire un tableau :

| Fichier | Ligne | Type | Sévérité | Action |
|---------|-------|------|----------|--------|
| ... | ... | Secret API | 🔴 CRITIQUE | Externaliser en env var |

### 2.2 - 🔗 COUPLAGES & DÉPENDANCES PROPRIÉTAIRES

Identifier tout ce qui lie le projet à un contexte spécifique :

```bash
# Noms de domaine spécifiques
grep -rn "\.com\|\.fr\|\.io\|\.dev\|\.org" --include="*.ts" --include="*.js" --include="*.json" --include="*.yaml" --include="*.env*" . 2>/dev/null | grep -v node_modules | grep -v .git | grep -v "npmjs.com\|github.com\|googleapis.com" | head -30

# Noms d'organisation / marque hardcodés
# (demander à l'utilisateur les termes à chercher en Phase 0)

# Services cloud spécifiques
grep -rn "s3://\|gs://\|az://\|arn:\|projects/[0-9]" . 2>/dev/null | grep -v node_modules | grep -v .git | head -20

# DB connection strings
grep -rn "mongodb://\|postgres://\|mysql://\|redis://\|amqp://" . 2>/dev/null | grep -v node_modules | grep -v .git | head -20
```

**Checklist couplages :**

| Critère | Status | Détails |
|---------|--------|---------|
| Noms de marque hardcodés | ✅/⚠️/❌ | |
| URLs/domaines spécifiques | ✅/⚠️/❌ | |
| Services cloud couplés | ✅/⚠️/❌ | |
| DB spécifique sans abstraction | ✅/⚠️/❌ | |
| API tierces sans adapter pattern | ✅/⚠️/❌ | |
| Chemins absolus | ✅/⚠️/❌ | |
| Configs en dur dans le code | ✅/⚠️/❌ | |

### 2.3 - 📦 DÉPENDANCES & PORTABILITÉ

```bash
# Dépendances directes
cat package.json 2>/dev/null | grep -A 100 '"dependencies"' | head -50
cat requirements.txt 2>/dev/null || cat pyproject.toml 2>/dev/null | head -50
cat go.mod 2>/dev/null | head -30
cat Cargo.toml 2>/dev/null | head -30
cat Gemfile 2>/dev/null | head -30
cat composer.json 2>/dev/null | head -30

# Dépendances obsolètes ou vulnérables
npm audit --json 2>/dev/null | head -20
pip audit 2>/dev/null | head -20

# Dépendances privées (registres internes)
grep -rn "registry\|@private\|@internal" package.json .npmrc 2>/dev/null
```

**Checklist portabilité :**

| Critère | Status | Détails |
|---------|--------|---------|
| Toutes les deps sont publiques | ✅/⚠️/❌ | |
| Pas de deps obsolètes critiques | ✅/⚠️/❌ | |
| Versions lockées (lock file) | ✅/⚠️/❌ | |
| Compatible multi-OS | ✅/⚠️/❌ | |
| Version runtime documentée | ✅/⚠️/❌ | |
| Docker/containerisation possible | ✅/⚠️/❌ | |

### 2.4 - 📐 ARCHITECTURE & MODULARITÉ

Évaluer la capacité du code à être extrait et réutilisé :

```bash
# Analyse des imports — dépendances entre modules
grep -rn "^import\|^from\|require(" --include="*.ts" --include="*.js" --include="*.py" . 2>/dev/null | grep -v node_modules | grep -v .git | head -50

# Fichiers les plus importés (points de couplage)
grep -rn "from ['\"]\./" --include="*.ts" --include="*.js" . 2>/dev/null | grep -v node_modules | sed "s/.*from ['\"]//;s/['\"].*//" | sort | uniq -c | sort -rn | head -20

# God files (>500 lignes)
find . -name "*.ts" -o -name "*.js" -o -name "*.py" -o -name "*.go" -o -name "*.rs" | grep -v node_modules | grep -v .git | xargs wc -l 2>/dev/null | sort -rn | head -15

# Singletons et état global
grep -rn "global\|singleton\|instance\|window\.\|process\.env" --include="*.ts" --include="*.js" --include="*.py" . 2>/dev/null | grep -v node_modules | grep -v .git | grep -v ".d.ts" | head -20
```

**Checklist modularité :**

| Critère | Status | Détails |
|---------|--------|---------|
| Séparation claire des modules | ✅/⚠️/❌ | |
| Pas de dépendances circulaires | ✅/⚠️/❌ | |
| Configuration externalisée | ✅/⚠️/❌ | |
| État global minimal | ✅/⚠️/❌ | |
| Interfaces/abstractions pour services | ✅/⚠️/❌ | |
| Logique métier isolée | ✅/⚠️/❌ | |

### 2.5 - 📖 DOCUMENTATION & ONBOARDING

Évaluer si un développeur externe peut prendre le projet en main :

```bash
# Documentation existante
find . -name "README*" -o -name "CONTRIBUTING*" -o -name "CHANGELOG*" -o -name "LICENSE*" -o -name "CLAUDE.md" | grep -v node_modules | grep -v .git

# Commentaires et JSDoc
grep -rn "/\*\*\|# \|///" --include="*.ts" --include="*.js" --include="*.py" . 2>/dev/null | grep -v node_modules | wc -l

# Scripts documentés
cat package.json 2>/dev/null | grep -A 20 '"scripts"'
cat Makefile 2>/dev/null | head -30
```

**Checklist documentation :**

| Critère | Status | Détails |
|---------|--------|---------|
| README avec instructions d'installation | ✅/⚠️/❌ | |
| Guide de contribution (CONTRIBUTING) | ✅/⚠️/❌ | |
| Licence définie | ✅/⚠️/❌ | |
| CHANGELOG maintenu | ✅/⚠️/❌ | |
| Variables d'env documentées (.env.example) | ✅/⚠️/❌ | |
| Architecture documentée | ✅/⚠️/❌ | |
| API documentée (si applicable) | ✅/⚠️/❌ | |
| Commentaires sur la logique complexe | ✅/⚠️/❌ | |

### 2.6 - 🧪 TESTS & QUALITÉ

```bash
# Coverage
npm run test -- --coverage 2>/dev/null | tail -20
pytest --cov 2>/dev/null | tail -20

# CI/CD
cat .github/workflows/*.yml 2>/dev/null | head -50
cat .gitlab-ci.yml 2>/dev/null | head -30
cat Jenkinsfile 2>/dev/null | head -30

# Linting
cat .eslintrc* .prettierrc* .editorconfig biome.json 2>/dev/null | head -30
```

**Checklist qualité :**

| Critère | Status | Détails |
|---------|--------|---------|
| Tests unitaires existants | ✅/⚠️/❌ | |
| Tests d'intégration | ✅/⚠️/❌ | |
| Coverage > 60% | ✅/⚠️/❌ | |
| CI/CD configuré | ✅/⚠️/❌ | |
| Linting/formatting | ✅/⚠️/❌ | |
| Types stricts (si applicable) | ✅/⚠️/❌ | |

### 2.7 - 🧹 CODE MORT & DETTE TECHNIQUE

```bash
# Fichiers non référencés
# (analyse des imports vs fichiers existants)

# TODO/FIXME/HACK
grep -rn "TODO\|FIXME\|HACK\|XXX\|TEMP\|WORKAROUND" --include="*.ts" --include="*.js" --include="*.py" --include="*.go" --include="*.rs" . 2>/dev/null | grep -v node_modules | grep -v .git | head -30

# Console.log / print debug
grep -rn "console\.log\|console\.debug\|print(" --include="*.ts" --include="*.js" --include="*.py" . 2>/dev/null | grep -v node_modules | grep -v .git | grep -v "*.test.*" | head -20

# Fichiers ignorés qui ne devraient pas l'être
cat .gitignore 2>/dev/null
```

---

## Phase 3 : Scoring & Synthèse

### 3.1 - Score de généralisabilité

Calculer un score sur 100 basé sur les 7 dimensions :

| Dimension | Poids | Score /10 | Pondéré |
|-----------|-------|-----------|---------|
| 🔒 Secrets & Données sensibles | x3 | /10 | /30 |
| 🔗 Couplages propriétaires | x2.5 | /10 | /25 |
| 📦 Dépendances & Portabilité | x1.5 | /10 | /15 |
| 📐 Architecture & Modularité | x1.5 | /10 | /15 |
| 📖 Documentation & Onboarding | x1 | /10 | /10 |
| 🧪 Tests & Qualité | x0.5 | /10 | /5 |
| 🧹 Code mort & Dette | x0.5 | /10 | /5 |
| **TOTAL** | | | **/105** → normalisé /100 |

### 3.2 - Verdict

| Score | Verdict | Signification |
|-------|---------|---------------|
| 80-100 | ⚓ PRÊT À NAVIGUER | Le projet peut être diffusé avec des ajustements mineurs |
| 60-79 | 🔧 CARÉNAGE NÉCESSAIRE | Nettoyage modéré requis (1-3 jours) |
| 40-59 | ⚠️ CALE SÈCHE | Travail significatif nécessaire (1-2 semaines) |
| 0-39 | 🚨 ÉPAVE | Refactoring majeur requis, envisager réécriture partielle |

### 3.3 - Matrice des actions

Classer chaque finding :

| Action | Priorité | Effort | Impact |
|--------|----------|--------|--------|
| Externaliser secrets en env vars | P0 🔴 | XS | Bloquant |
| Remplacer noms propriétaires | P0 🔴 | S | Bloquant |
| Ajouter .env.example | P1 🟠 | XS | Élevé |
| Créer README générique | P1 🟠 | M | Élevé |
| Ajouter LICENSE | P1 🟠 | XS | Élevé |
| Abstraire services cloud | P2 🟡 | L | Moyen |
| Supprimer code mort | P2 🟡 | M | Moyen |
| Ajouter tests manquants | P3 🔵 | L | Faible |

---

## Phase 4 : Plan de la branche Amiral

### 4.1 - Proposition de branche

Proposer la création d'une branche `amiral/[nom-projet]-YYYYMMDD` avec :

```
Branche amiral proposée : amiral/[nom-projet]-YYYYMMDD

Basée sur : [branche actuelle]
Objectif  : Version autonome, nettoyée et généralisable du projet

Fichiers à créer/modifier :
├── .env.example          ← Variables d'environnement documentées
├── LICENSE               ← Licence choisie
├── README.md             ← Documentation générique (installation, usage, contribution)
├── CONTRIBUTING.md       ← Guide de contribution (si open-source)
├── CHANGELOG.md          ← Historique des changements
├── docker-compose.yml    ← Setup reproductible (si applicable)
└── [fichiers à nettoyer] ← Voir liste des tâches ci-dessous
```

### 4.2 - Liste de tâches (prompts Claude Code)

Générer une liste ordonnée de prompts prêts à l'emploi pour créer la branche amiral. Chaque prompt est autonome et exécutable directement :

```markdown
## Tâches Amiral — [Nom du Projet]

### P0 — Bloquants (faire en premier)

#### AMR-001 : Nettoyage des secrets
> Prompt : "Scanne tous les fichiers du projet pour trouver des secrets hardcodés
> (clés API, tokens, mots de passe, connection strings). Pour chaque secret trouvé :
> 1. Remplace par une variable d'environnement (process.env.XXX ou équivalent)
> 2. Ajoute la variable dans .env.example avec une valeur placeholder
> 3. Documente dans README.md section Configuration
> Fichiers concernés : [liste des fichiers identifiés en Phase 2.1]"

#### AMR-002 : Suppression des références propriétaires
> Prompt : "Remplace toutes les occurrences de [marque/org] par des valeurs
> génériques configurables. Crée une section 'Branding' dans le fichier de
> config pour centraliser nom, logo, couleurs, URLs.
> Fichiers concernés : [liste]"

### P1 — Essentiels

#### AMR-003 : Création du README générique
> Prompt : "Crée un README.md complet pour un projet open-source :
> - Titre + description + badges
> - Prérequis et installation (étape par étape)
> - Configuration (.env, services externes)
> - Usage (commandes principales, exemples)
> - Architecture (schéma simplifié)
> - Contribution (lien vers CONTRIBUTING.md)
> - Licence
> Basé sur l'état actuel du projet."

#### AMR-004 : Ajout de la licence
> Prompt : "Ajoute un fichier LICENSE avec la licence [choix Phase 0].
> Vérifie la compatibilité avec toutes les dépendances du projet.
> Ajoute le champ 'license' dans package.json/pyproject.toml si absent."

#### AMR-005 : Fichier .env.example complet
> Prompt : "Crée .env.example avec TOUTES les variables d'environnement
> nécessaires, groupées par catégorie, avec :
> - Nom de la variable
> - Description en commentaire
> - Valeur par défaut ou placeholder
> - Indication obligatoire/optionnelle"

### P2 — Améliorations

#### AMR-006 : Abstraction des services
> Prompt : "[Détails spécifiques au projet basés sur Phase 2.2]"

#### AMR-007 : Nettoyage du code mort
> Prompt : "[Détails spécifiques basés sur Phase 2.7]"

#### AMR-008 : Externalisation de la configuration
> Prompt : "Identifie toutes les valeurs de configuration hardcodées dans
> le code source et externalise-les dans un fichier de config central
> (config.ts, settings.py, etc.) avec des valeurs par défaut sensées."

### P3 — Polish

#### AMR-009 : Documentation de l'architecture
> Prompt : "[Détails spécifiques]"

#### AMR-010 : Guide de contribution
> Prompt : "Crée CONTRIBUTING.md avec : setup dev, conventions de code,
> process de PR, tests requis, structure du projet."
```

**Note** : Les prompts ci-dessus sont des templates. L'agent Amiral remplit chaque prompt avec les détails spécifiques trouvés pendant l'audit (fichiers, lignes, patterns exacts).

### 4.3 - Estimation de l'effort

| Priorité | Tâches | Effort estimé |
|----------|--------|---------------|
| P0 🔴 | N tâches | ~X heures |
| P1 🟠 | N tâches | ~X heures |
| P2 🟡 | N tâches | ~X heures |
| P3 🔵 | N tâches | ~X heures |
| **Total** | **N tâches** | **~X heures** |

---

## Phase 5 : Génération du rapport

### 5.1 - Rapport principal

Écrire le rapport dans `docs/reports/amiral-YYYYMMDD.md` :

```markdown
---
title: Rapport Amiral — [Nom du Projet]
date: YYYY-MM-DD
score: XX/100
verdict: [verdict]
target: [objectif choisi en Phase 0]
---

# ⚓ Rapport Amiral — [Nom du Projet]

## Résumé exécutif
[2-3 phrases : état actuel, score, verdict, effort estimé]

## Cartographie
[Résultats Phase 1]

## Audit de généralisabilité

### 🔒 Secrets & Données sensibles (Score: X/10)
[Findings détaillés avec fichiers et lignes]

### 🔗 Couplages propriétaires (Score: X/10)
[Findings détaillés]

### 📦 Dépendances & Portabilité (Score: X/10)
[Findings détaillés]

### 📐 Architecture & Modularité (Score: X/10)
[Findings détaillés]

### 📖 Documentation & Onboarding (Score: X/10)
[Findings détaillés]

### 🧪 Tests & Qualité (Score: X/10)
[Findings détaillés]

### 🧹 Code mort & Dette (Score: X/10)
[Findings détaillés]

## Score global
[Tableau de scoring Phase 3.1]

## Verdict : [emoji] [VERDICT]
[Explication du verdict]

## Plan d'action — Branche Amiral
[Proposition de branche Phase 4.1]

## Tâches détaillées
[Liste complète des prompts Phase 4.2]

## Estimation
[Tableau Phase 4.3]

## Recommandations
[Conseils spécifiques au projet pour maximiser la réutilisabilité]
```

### 5.2 - Mise à jour docs/todo.md (si existe)

Si `docs/todo.md` existe au format Monoboard Kanban :
- Ajouter les tâches AMR-NNN dans la colonne `## Backlog`
- Tags : `effort/XS|S|M|L|XL`, `zone/amiral`
- Ne pas dupliquer les tâches existantes

Si `docs/todo.md` n'existe pas ou format legacy :
- Ne pas créer/modifier — les tâches sont dans le rapport

### 5.3 - Résumé terminal

Afficher un résumé concis dans le terminal :

```
⚓ AMIRAL — Audit terminé

Score : XX/100 — [VERDICT]
Rapport : docs/reports/amiral-YYYYMMDD.md

Findings :
  🔴 P0 (bloquants) : N
  🟠 P1 (essentiels) : N
  🟡 P2 (améliorations) : N
  🔵 P3 (polish) : N

Prochaine étape :
  → Créer la branche : git checkout -b amiral/[nom]-YYYYMMDD
  → Exécuter les tâches P0 en priorité
  → Ou lancer : "task-runner amiral" pour exécution guidée
```

---

## Règles

1. **Ne jamais modifier le code source** — l'agent Amiral est en lecture seule. Il audite et propose, il n'applique pas.
2. **Exhaustivité** — ne pas ignorer de fichiers, même les configs, scripts, CI/CD.
3. **Pragmatisme** — adapter les recommandations au contexte (un side-project n'a pas besoin du même niveau qu'un produit enterprise).
4. **Prompts actionnables** — chaque tâche AMR-NNN doit être un prompt complet, copiable-collable, exécutable directement par Claude Code.
5. **Pas de faux positifs** — ne signaler que les vrais problèmes. Un `console.log` dans un script de build n'est pas du code mort.
6. **Respect de l'historique** — ne jamais proposer de réécrire l'historique git. La branche amiral est un nouveau départ propre.
