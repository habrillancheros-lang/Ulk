# strange-rewrite-templates — Templates des 7 documents `docs/rewrite/` (Strange)

> Templates markdown des documents produits par strange (16) en Phase 4 — mode reverse-doc par défaut.
> Lire ce fichier quand strange démarre la Phase 4 : "Génération des documents".

Créer le dossier `docs/rewrite/` et y générer les fichiers suivants.

---

### 4.1 — `docs/rewrite/01-cahier-des-charges-YYYY-MM-DD.md`

**Cahier des charges reconstitué** :

```markdown
---
title: Cahier des charges — [Nom du projet]
type: spec
category: rewrite
date: [ISO-8601]
status: active
author: strange
tags: [reverse-doc, cahier-des-charges]
source: code-analysis
---

# Cahier des charges — [Nom du projet]

> Reconstitué par analyse du code source le [date]

## 1. Contexte et objectifs

[Déduit du code + réponses utilisateur]

## 2. Périmètre fonctionnel

### Fonctionnalités implémentées
[Liste exhaustive déduite du code, routes, tests]

### Fonctionnalités partiellement implémentées
[Code présent mais incomplet, TODO dans le code, tests skippés]

### Fonctionnalités absentes mais prévues
[Déduit des interfaces/types sans implémentation, branches, issues]

## 3. Architecture technique

### Stack
[Tableau complet]

### Schéma d'architecture
[Description textuelle des composants et leurs interactions]

### Modèle de données
[Entités, relations, sources de vérité]

## 4. Contraintes techniques
[Déduites des configs, CI, versions, etc.]

## 5. Contraintes non-fonctionnelles
[Performance, sécurité, accessibilité — déduites du code]

## 6. Environnements
[Dev, staging, prod — déduits des configs]

## 7. Dépendances externes
[APIs, services tiers, intégrations]

## 8. Risques identifiés
[Dettes techniques, SPOF, failles potentielles]
```

### 4.2 — `docs/rewrite/02-doc-technique-YYYY-MM-DD.md`

**Documentation technique** :

```markdown
---
title: Documentation technique — [Nom du projet]
type: guide
category: rewrite
date: [ISO-8601]
status: active
author: strange
tags: [reverse-doc, doc-technique]
source: code-analysis
---

# Documentation technique — [Nom du projet]

> Reconstitué par analyse du code source le [date]

## 1. Architecture

### Vue d'ensemble
[Schéma textuel de l'architecture]

### Structure du projet
[Arborescence commentée des dossiers importants]

### Patterns architecturaux
[MVC, MVVM, Clean Architecture, Hexagonal, etc.]

## 2. Stack technique

| Composant | Technologie | Version | Rôle |
|-----------|-------------|---------|------|
| ... | ... | ... | ... |

## 3. Modules et composants

### [Module 1]
- **Responsabilité** : [...]
- **Fichiers** : [...]
- **Dépendances internes** : [...]
- **API exposée** : [...]

### [Module 2]
[...]

## 4. Flux de données

### [Flux 1 : ex. authentification]
```
[Entrée] → [Étape 1] → [Étape 2] → [Sortie]
```

### [Flux 2 : ex. commande utilisateur]
[...]

## 5. API

### Routes / Endpoints
[Table complète des routes avec méthode, path, description, auth]

### Modèles de données
[Entités avec champs, types, relations]

## 6. Configuration

### Variables d'environnement
[Table des env vars avec description et valeurs par défaut]

### Fichiers de configuration
[Liste et rôle de chaque fichier de config]

## 7. Build et déploiement

### Commandes
[Build, test, lint, deploy]

### CI/CD
[Pipeline décrit]

## 8. Tests

### Couverture
[Par module/composant]

### Types de tests
[Unit, integration, e2e — avec frameworks utilisés]

## 9. Dettes techniques et points d'attention
[TODO dans le code, workarounds, zones fragiles]
```

### 4.3 — `docs/rewrite/03-doc-utilisateur-YYYY-MM-DD.md`

**Documentation utilisateur** :

```markdown
---
title: Guide utilisateur — [Nom du projet]
type: guide
category: rewrite
date: [ISO-8601]
status: active
author: strange
tags: [reverse-doc, doc-utilisateur]
source: code-analysis
---

# Guide utilisateur — [Nom du projet]

> Reconstitué par analyse du code source le [date]

## 1. Présentation

[Ce que fait le projet, pour qui, pourquoi]

## 2. Installation / Prise en main

### Prérequis
[Déduits du code : versions, dépendances système]

### Installation
[Commandes déduites des scripts, package.json, Makefile, etc.]

### Premier lancement
[Étapes pour démarrer]

## 3. Fonctionnalités

### [Feature 1]
- **Quoi** : [description]
- **Comment** : [étapes utilisateur]
- **Cas particuliers** : [edge cases déduits des tests]

### [Feature 2]
[...]

## 4. Configuration utilisateur
[Options configurables, préférences, personnalisation]

## 5. Cas d'usage courants

### [Scénario 1]
1. [Étape 1]
2. [Étape 2]
3. [Résultat attendu]

### [Scénario 2]
[...]

## 6. Dépannage

### Erreurs courantes
[Déduites des messages d'erreur dans le code, des validations, des tests]

| Erreur | Cause | Solution |
|--------|-------|----------|
| ... | ... | ... |

## 7. FAQ
[Questions déduites de la complexité du code et des edge cases]
```

### 4.4 — `docs/rewrite/04-user-stories-YYYY-MM-DD.md`

**User stories reconstitués** :

```markdown
---
title: User Stories — [Nom du projet]
type: spec
category: rewrite
date: [ISO-8601]
status: active
author: strange
tags: [reverse-doc, user-stories]
source: code-analysis
---

# User Stories — [Nom du projet]

> Reconstitués par analyse du code source le [date]

## Légende

- **Implémenté** : code présent et fonctionnel
- **Partiel** : code présent mais incomplet
- **Prévu** : interfaces/types existent mais pas d'implémentation
- **Déduit** : logique métier suggère cette story

## Epic 1 : [Nom déduit du domaine]

### US-001 : [Titre]
**En tant que** [rôle déduit du code d'auth/permissions]
**Je veux** [action déduite de la route/fonctionnalité]
**Afin de** [objectif déduit du contexte]

**Critères d'acceptation** :
- [ ] [Critère déduit des tests]
- [ ] [Critère déduit des validations]
- [ ] [Critère déduit des edge cases]

**Statut** : Implémenté | Partiel | Prévu | Déduit
**Fichiers** : `path/to/file.ts:42`

### US-002 : [Titre]
[...]

## Epic 2 : [Nom]
[...]

## Matrice de couverture

| User Story | Code | Tests | Doc | Statut |
|-----------|------|-------|-----|--------|
| US-001 | ✅ | ✅ | ❌ | Implémenté |
| US-002 | ✅ | ❌ | ❌ | Partiel |
| US-003 | ⚠️ | ❌ | ❌ | Prévu |
```

### 4.5 — `docs/rewrite/05-glossaire-YYYY-MM-DD.md`

**Glossaire du projet** :

```markdown
---
title: Glossaire — [Nom du projet]
type: guide
category: rewrite
date: [ISO-8601]
status: active
author: strange
tags: [reverse-doc, glossaire]
source: code-analysis
---

# Glossaire — [Nom du projet]

> Reconstitué par analyse du code source le [date]

## Termes métier

| Terme | Définition | Contexte dans le code |
|-------|-----------|----------------------|
| [Terme] | [Définition déduite] | `model/User.ts`, `routes/auth.ts` |
| ... | ... | ... |

## Termes techniques

| Terme | Définition | Usage |
|-------|-----------|-------|
| [Terme] | [Définition] | [Où et comment utilisé] |
| ... | ... | ... |

## Abréviations et acronymes

| Abréviation | Signification | Contexte |
|-------------|--------------|----------|
| ... | ... | ... |
```

### 4.6 — `docs/rewrite/06-architecture-YYYY-MM-DD.md`

**Documentation d'architecture (ADR-style)** :

```markdown
---
title: Architecture — [Nom du projet]
type: adr
category: rewrite
date: [ISO-8601]
status: active
author: strange
tags: [reverse-doc, architecture]
source: code-analysis
---

# Architecture — [Nom du projet]

> Reconstitué par analyse du code source le [date]

## 1. Vue d'ensemble

### Diagramme d'architecture (textuel)

```
[Composant A] ──HTTP──▶ [Composant B]
       │                      │
       │                      ▼
       │               [Base de données]
       │
       ▼
[Service externe]
```

### Principes architecturaux détectés
- [Principe 1 : déduit des patterns dans le code]
- [Principe 2]

## 2. Décisions d'architecture (ADR reconstitués)

### ADR-001 : [Choix déduit]
- **Statut** : Implémenté (déduit du code)
- **Contexte** : [Pourquoi ce choix a probablement été fait]
- **Décision** : [Ce qui a été choisi]
- **Conséquences** : [Observées dans le code]
- **Alternatives probables** : [Ce qui aurait pu être choisi]

### ADR-002 : [Choix déduit]
[...]

## 3. Composants et responsabilités

### Diagramme de composants

```
┌─────────────────┐
│   [Composant]   │
│   Responsabilité│
│   Fichiers: ... │
└────────┬────────┘
         │ dépend de
         ▼
┌─────────────────┐
│   [Composant]   │
└─────────────────┘
```

## 4. Flux de données critiques

### [Flux 1]
[Description séquentielle avec fichiers source]

## 5. Points de couplage
[Zones où les composants sont fortement couplés]

## 6. Scalabilité et évolution
[Observations sur la capacité d'évolution de l'architecture]
```

### 4.7 — `docs/rewrite/00-index-YYYY-MM-DD.md`

**Index de la reverse documentation** :

```markdown
---
title: Reverse Documentation — [Nom du projet]
type: meta
category: rewrite
date: [ISO-8601]
status: active
author: strange
tags: [reverse-doc, index]
---

# Reverse Documentation — [Nom du projet]

> Générée le [date] par analyse du code source
> Agent : Strange (ulk 16-strange)

## Documents générés

| # | Document | Description | Lignes |
|---|----------|-------------|--------|
| 01 | [Cahier des charges](01-cahier-des-charges-YYYY-MM-DD.md) | Spécifications fonctionnelles et techniques reconstituées | [N] |
| 02 | [Doc technique](02-doc-technique-YYYY-MM-DD.md) | Architecture, modules, API, flux de données | [N] |
| 03 | [Doc utilisateur](03-doc-utilisateur-YYYY-MM-DD.md) | Guide d'installation, fonctionnalités, dépannage | [N] |
| 04 | [User Stories](04-user-stories-YYYY-MM-DD.md) | Epics et user stories reconstitués avec critères d'acceptation | [N] |
| 05 | [Glossaire](05-glossaire-YYYY-MM-DD.md) | Termes métier, techniques, abréviations | [N] |
| 06 | [Architecture](06-architecture-YYYY-MM-DD.md) | ADR reconstitués, diagrammes, composants | [N] |

## Méthodologie

1. **Code-First** : Analyse complète du code source avant toute lecture de doc
2. **Test-Informed** : Les tests révèlent les comportements attendus
3. **CLAUDE.md-Aware** : Les conventions du projet sont respectées
4. **Doc-Compared** : La doc existante est confrontée à la réalité du code
5. **Gap-Tracked** : Les écarts code/doc sont identifiés et documentés

## Écarts détectés

[Résumé des écarts entre le code et la documentation existante]

## Avertissement

Cette documentation est **reconstituée par analyse du code**. Elle reflète l'état réel du projet au moment de l'analyse. Les intentions originales des développeurs peuvent différer — les écarts sont documentés quand détectés.
```
