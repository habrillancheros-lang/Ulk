# amiral-audit-axes — 8 axes d'audit de généralisabilité (Amiral)

> Phase 2 complète de l'agent amiral (41). Lire ce fichier au début de la Phase 2 : "Audit de généralisabilité".
> Chaque axe contient les commandes bash d'inspection + une checklist de verdict.

---

### 2.1 - 🔒 SECRETS & DONNÉES SENSIBLES

**Criticité : BLOQUANT**

> **Complément** : Pour un audit sécurité exhaustif (taint analysis, OWASP, CWE), déléguer à `ed209 (52)` en parallèle de cette phase.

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

### 2.8 - 🧠 PROMPT DU PROJET

> Activé si l'utilisateur répond "oui" à la question 5 de Phase 0, ou si le mode est `amiral prompt`.

**Objectif** : produire `docs/reports/project-prompt-YYYYMMDD.md` — le prompt maître qu'un développeur inconnu utilisera pour reprendre ce projet avec un LLM dans une session fraîche.

#### 2.8.1 - Détection de prompts/instructions existants

```bash
# Fichiers d'instruction LLM existants
find . \( -name "CLAUDE.md" -o -name "SYSTEM_PROMPT*" -o -name "*.prompt.md" \
  -o -name ".cursorrules" -o -name ".aider*" -o -name "copilot-instructions.md" \) \
  | grep -v node_modules | grep -v .git

# Agents / instructions personnalisées
find . \( -path "*/agents/*.md" -o -path "*/.claude/agents/*.md" \) \
  | grep -v node_modules | head -20

# Sections AI/LLM dans README
grep -n "AI\|LLM\|prompt\|Claude\|GPT\|Cursor\|Copilot" README.md 2>/dev/null | head -20
```

**Si des fichiers d'instruction LLM existent** → lancer `strange mode=prompt` en sous-agent pour reverse-engineer le prompt implicite :

```
Task tool → subagent_type: "general-purpose"
Prompt: "Read agents/docs/16-strange.md then follow its instructions.
Mode: prompt
CONTEXTE PROJET: [bloc contexte]
Analyse ces fichiers d'instruction : [liste des fichiers trouvés]
Reconstitue le(s) prompt(s) implicites avec scores de confiance.
Output: docs/rewrite/prompt-reverse-YYYY-MM-DD.md"
```

**Dans tous les cas** → générer le PROJECT_PROMPT.md (section 2.8.2) qui synthétise.

#### 2.8.2 - Génération du PROJECT_PROMPT.md

À partir de tout ce qui a été collecté (stack, architecture, spec, README, prompts reverse-engineerés si disponibles), générer `docs/reports/project-prompt-YYYYMMDD.md` :

```markdown
---
title: Project Prompt — [Nom du Projet]
date: YYYY-MM-DD
type: master-prompt
stack: [stack principale]
---

# Project Prompt — [Nom du Projet]

> Copiez-collez ce fichier au début d'une nouvelle session LLM pour reprendre le projet sans friction.

## Contexte
[2-3 phrases : ce que fait le projet, le problème résolu, les utilisateurs cibles]

## Stack
[Stack détectée : langages, frameworks, DB, services cloud, outils de build]

## Architecture
```
[Structure des dossiers principaux + rôle de chaque couche, ex:]
src/
├── components/   → UI React réutilisables
├── pages/        → Routes Next.js (App Router)
├── lib/          → Logique métier, helpers
└── server/       → API routes, actions serveur
```

## Variables d'environnement requises
```bash
# [Catégorie]
VAR_NAME=           # Description, obligatoire/optionnelle
```

## Commandes essentielles
```bash
# Installation
# Développement
# Build
# Tests
# Lint / Format
```

## Conventions & règles de travail
- [Règle clé 1 — ex: "Ne jamais modifier X directement, passer par Y"]
- [Règle clé 2 — ex: "Les migrations DB sont irréversibles, toujours vérifier"]
- [Règle clé 3 — ex: "Les composants UI sont dans src/components, jamais inline"]

## Points d'attention (gotchas)
- [Subtilité 1 — comportement non-évident, dépendance cachée, workaround]
- [Subtilité 2]

## Fichiers clés à lire en premier
- `[fichier]` — [pourquoi c'est important]
- `[fichier]` — [pourquoi c'est important]

## Prompt de démarrage suggéré
```
Tu travailles sur [nom du projet] — [description en 1 phrase].
Stack : [stack résumée].
Commence par lire [fichier clé] et [fichier clé] pour comprendre le contexte.
Dis-moi ensuite ce que je veux faire.
```
```

**Règles de génération :**
- Le fichier doit être autonome et lisible hors-contexte
- Pas de jargon interne non expliqué
- Les commandes bash doivent être copiables et fonctionnelles
- Max 150 lignes — densité > exhaustivité
