---
title: "Verify Conformance — adaptation de verify (65)"
type: spec
status: todo
issue: 238
assigned: Mathieu Drouet
description: Vérifie la conformité spec↔code selon les axes completeness × correctness × coherence, avec 3 niveaux de sévérité. Gate avant tout audit coûteux (security-audit, code-audit).
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: M
tags: [hermes, ulk, transposition, skill, verify, conformance, spec]
---

# Verify Conformance — adaptation de verify (65)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : verify (65) · **Cible Hermes** : skill `verify-conformance` (`skills/software-development/verify-conformance/SKILL.md`)

verify (65) en ULK est un gate de qualité : il compare spec et code selon une matrice 3×3 (completeness × correctness × coherence) et bloque les audits coûteux si un CRITICAL est détecté. Dans Hermes, la spec est un CARD.md Faru ou un fichier de référence dans le vault ; le code est dans le repo GitHub accessible via `github`. La transposition est directe : lire la spec depuis le vault, lire le code via `github`, émettre la matrice de conformité avec sévérités (CRITICAL / WARNING / SUGGESTION).

## Ce qui se transpose proprement
- Matrice 3 axes × 3 sévérités : directement portable
- Gate "bloque si CRITICAL" : devient une condition dans le pipeline Hermes (si verify-conformance retourne CRITICAL, ne pas lancer code-audit ni security-audit)
- Lecture spec depuis vault PARA : naturel dans Hermes
- Rapport structuré file:line

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: verify-conformance
description: "Compare spec (vault PARA) et code (GitHub) selon completeness × correctness × coherence. Bloque les audits aval si CRITICAL détecté."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [verify, conformance, spec, quality, gate]
    related_skills: [github, code-audit, security-audit]
---
```
- **delegate_task** : oui — peut déléguer la lecture du code à une sous-tâche si le repo est large (pagination API)
- **cron** : non — invocation explicite avant audits ou après merge PR
- **Vault** : lecture — spec depuis `mdr-vault/Projects/<projet>/CARD.md` ou fichier de référence désigné
- **Modèle conseillé** : sonnet — analyse croisée spec/code nécessite raisonnement, pas besoin d'opus

## Étapes
1. Définir le format d'entrée : chemin spec (vault) + repo GitHub cible (owner/repo + path ou SHA)
2. Implémenter la lecture spec vault + extraction des exigences clés (headings, critères d'acceptation)
3. Implémenter la lecture code via skill `github` (fichiers pertinents selon la spec)
4. Écrire la logique de scoring 3×3 (completeness : toutes les exigences couvertes ? correctness : comportement conforme ? coherence : pas de contradiction ?)
5. Émettre le rapport sévérités + gate CRITICAL (retourne exit code non-nul si CRITICAL)
6. Intégrer comme pré-condition dans les pipelines code-audit et security-audit
7. Tester sur une spec CARD.md réelle vs code repo

## Critères d'acceptation
- [ ] Les 3 axes completeness / correctness / coherence sont évalués et documentés
- [ ] Les 3 sévérités CRITICAL / WARNING / SUGGESTION sont émises avec fichier:ligne
- [ ] Un CRITICAL bloque effectivement le lancement de code-audit ou security-audit
- [ ] Fonctionne avec une spec CARD.md Faru standard comme entrée
- [ ] Rapport lisible en < 20 lignes pour un scope normal

## Pièges
- Ne pas tenter de lire tout le code du repo : cibler les fichiers liés aux exigences de la spec (demander à l'utilisateur ou inférer depuis les Étapes de la CARD)
- La spec CARD.md Faru n'est pas un cahier des charges exhaustif — adapter les seuils de completeness en conséquence (les critères d'acceptation sont la source de vérité)
- Éviter les faux CRITICAL sur des points non couverts dans la spec (completeness partielle = WARNING, pas CRITICAL par défaut)

---
