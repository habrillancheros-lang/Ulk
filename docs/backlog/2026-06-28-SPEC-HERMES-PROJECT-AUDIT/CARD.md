---
title: "Project-Audit — adaptation de sargeras (45)"
type: spec
status: todo
issue: 252
assigned: Mathieu Drouet
description: Skill Hermes qui réalise un audit omniscient 10 axes scoré sur un projet et écrit le rapport dans le vault. Modèle opus, effort M.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: M
tags: [hermes, ulk, transposition, skill, audit, strategy]
---

# Project-Audit — adaptation de sargeras (45)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P1
**Source ULK** : sargeras (45) · **Cible Hermes** : skill `project-audit` (`skills/software-development/project-audit/SKILL.md`)

Sargeras est l'agent omniscient d'ULK : audit 10 axes scorés (architecture, sécurité, performance, qualité code, dettes techniques, documentation, tests, dépendances, DevOps, stratégie), chaque axe noté /10 avec findings actionnables. Chez Hermes, cette skill est la pièce maîtresse de la gouvernance projet : elle s'exécute en début de sprint ou à la demande, et persiste son rapport dans `03_RESSOURCES/<projet>/audit-<date>.md`. C'est la skill la plus coûteuse (opus) et la plus utile pour Mathieu qui jongle Swift, VPS et outillage IA.

## Ce qui se transpose proprement
- Les 10 axes d'audit sont framework-agnostiques : tous se transposent directement
- Le scoring /10 par axe + score global → compatible Obsidian (tableau Markdown)
- Les findings `fichier:ligne` restent valides quel que soit l'hôte (ULK CLI ou Hermes)
- La structure "findings → recommandations → priorité" est réutilisable telle quelle

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: project-audit
description: "Audit omniscient 10 axes scoré (/10) sur un projet. Rapport persisté dans le vault avec findings actionnables et priorités."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [audit, strategy, scoring, architecture, security, quality]
    related_skills: [diagnostic, fix-errors, spec-writer, vps-pipeline]
---
```
- **delegate_task** : oui — peut déléguer des axes spécialisés (ex: axe sécurité → `fix-errors` si vulnérabilité critique, axe VPS → `vps-pipeline`)
- **cron** : envisageable — audit mensuel automatique des projets actifs dans `01_PROJETS/`
- **Vault** : écriture dans `03_RESSOURCES/<projet>/audit-<YYYY-MM-DD>.md` + mise à jour du frontmatter `last_audit:` dans la CARD.md du projet
- **Modèle conseillé** : opus — l'audit 10 axes nécessite un raisonnement stratégique croisé ; ne pas descendre à sonnet pour économiser : la qualité chute fortement

## Étapes
1. Écrire `skills/software-development/project-audit/SKILL.md` avec les 10 axes définis explicitement
2. Définir le template de rapport : tableau score, section par axe (contexte → findings → recommandations)
3. Implémenter la délégation conditionnelle : si score axe ≤ 4, `delegate_task` vers la skill correctrice
4. Brancher l'écriture vault : `03_RESSOURCES/<projet>/audit-<date>.md`
5. Ajouter mise à jour frontmatter `last_audit:` + `score:` dans la CARD.md projet
6. Tester sur un projet réel du vault (ex: `04_DEV/mdr-vault/`)

## Critères d'acceptation
- [ ] Les 10 axes sont tous présents dans chaque rapport (même si certains sont N/A)
- [ ] Chaque finding est `fichier:ligne` ou `composant:section` (pas de généralité vague)
- [ ] Le score global est calculé (moyenne pondérée configurable ou simple)
- [ ] La délégation se déclenche automatiquement si un axe est critique (≤ 4/10)
- [ ] Le rapport est parseable par Obsidian (tableau Markdown valide, pas de syntax exotique)
- [ ] Le frontmatter `last_audit:` est mis à jour dans la CARD.md du projet concerné

## Pièges
- Sargeras ULK s'appuie sur le contexte CLI complet (git log, CI status, dépendances) — Hermes doit passer ces inputs explicitement ou lire les fichiers du vault (`04_DEV/<projet>/`)
- L'audit opus est coûteux : ne pas déclencher sans scope clair (dossier cible obligatoire en paramètre)
- Le cron mensuel risque de générer des doublons si le projet n'a pas bougé — ajouter un guard `diff_since_last_audit` avant de relancer
