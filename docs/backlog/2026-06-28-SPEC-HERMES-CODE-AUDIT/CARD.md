---
title: "Code Audit — adaptation de vision (05)"
type: spec
status: todo
issue: 267
assigned: Mathieu Drouet
description: Audit code étendu couvrant architecture, qualité, sécurité de surface et performance. Inclut un mode simplify pour les refactorisations ciblées. Port de vision (05) en skill Hermes.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: M
tags: [hermes, ulk, transposition, skill, audit, code, quality]
---

# Code Audit — adaptation de vision (05)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : vision (05) · **Cible Hermes** : skill `code-audit` (`skills/software-development/code-audit/SKILL.md`)

vision (05) est l'auditeur code étendu d'ULK : il analyse architecture, qualité, sécurité de surface et performance en une passe, avec un mode simplify pour cibler les refactorisations à fort levier. Dans Hermes, la skill lit le code via `github`, émet un rapport priorisé (Sécurité > Performance > Qualité > Style) et peut déléguer les correctifs via delegate_task. Elle est en aval de verify-conformance : on n'audite que ce qui est confirmé conforme à la spec.

## Ce qui se transpose proprement
- Rapport priorisé 4 axes (Sécurité > Performance > Qualité > Style) : directement portable
- Mode simplify : focus sur les refactorisations à fort levier, délégable via delegate_task
- Scope configurable : fichier(s), dossier, PR diff
- Format file:line pour chaque finding

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: code-audit
description: "Audit code étendu (architecture, qualité, sécurité de surface, performance). Mode simplify pour refactorisations ciblées. En aval de verify-conformance."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [audit, code, quality, architecture, performance, simplify]
    related_skills: [github, verify-conformance, security-audit]
---
```
- **delegate_task** : oui — mode simplify délègue l'édition des fichiers à une sous-tâche après validation du rapport
- **cron** : non — invocation explicite (post-merge ou à la demande)
- **Vault** : écriture optionnelle — log des audits dans `mdr-vault/logs/code-audit/` si l'utilisateur active le mode persistant
- **Modèle conseillé** : sonnet — rapport multi-axes sur du code réel, haiku insuffisant

## Étapes
1. Définir les paramètres d'entrée : repo + scope (fichiers / dossier / PR diff via `github`)
2. Implémenter la lecture du code cible via skill `github`
3. Écrire la logique d'analyse 4 axes avec priorisation (Sécurité > Performance > Qualité > Style)
4. Émettre le rapport structuré (finding · axe · sévérité · file:line · recommandation)
5. Implémenter le mode simplify : filtrer les findings haute priorité, préparer les éditions
6. Brancher delegate_task pour appliquer les simplifications (avec confirmation utilisateur optionnelle)
7. Tester sur un PR diff réel d'un repo `mdr-vault`-adjacent

## Critères d'acceptation
- [ ] Les 4 axes sont couverts et chaque finding est catégorisé avec sévérité
- [ ] Chaque finding inclut file:line et une recommandation actionnable
- [ ] Mode simplify disponible et délégable via delegate_task
- [ ] La skill refuse de s'exécuter si verify-conformance retourne CRITICAL (intégration gate)
- [ ] Rapport en < 30 lignes pour un scope ≤ 500 LOC

## Pièges
- vision (05) en ULK peut spawner des sous-agents — dans Hermes, rester sur une passe unique (sonnet) + delegate_task pour les correctifs ; éviter la récursion
- Ne pas confondre avec security-audit : code-audit couvre la sécurité de surface uniquement (secrets visibles, injections évidentes) ; la sécurité profonde OWASP reste dans security-audit
- Le scope "dossier entier" peut être coûteux : paginer via `github` et avertir l'utilisateur si > 50 fichiers

---
