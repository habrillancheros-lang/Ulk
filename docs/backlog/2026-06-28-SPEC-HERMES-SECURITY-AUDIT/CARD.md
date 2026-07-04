---
title: "Security Audit — adaptation de ed209 (52)"
type: spec
status: todo
issue: 265
assigned: Mathieu Drouet
description: Audit sécurité applicatif OWASP complet (secrets, injection, auth, IDOR, dépendances vulnérables). Port d'ed209 (52) en skill Hermes. Modèle opus, invocation explicite uniquement.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: medium
effort: M
tags: [hermes, ulk, transposition, skill, security, owasp, secrets]
---

# Security Audit — adaptation de ed209 (52)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P2
**Source ULK** : ed209 (52) · **Cible Hermes** : skill `security-audit` (`skills/software-development/security-audit/SKILL.md`)

ed209 est l'auditeur sécurité OWASP d'ULK : il couvre les 10 risques OWASP Top 10 plus les secrets exposés, les mauvaises configurations d'auth et les dépendances vulnérables. C'est l'agent le plus coûteux d'ULK (opus, xhigh), réservé aux audits avant release ou sur demande explicite. Dans Hermes, il devient une skill dédiée, invoquée uniquement en aval de verify-conformance, sur un scope délibérément restreint. La politique "pas de fix automatique sans validation" est conservée.

## Ce qui se transpose proprement
- Couverture OWASP Top 10 : directement portable comme checklist
- Détection secrets (regex patterns, entropie) : implémentable sans tool externe
- Rapport priorisé CRITICAL / HIGH / MEDIUM / LOW avec CWE/CVE si applicable
- Politique no-autofix : findings uniquement, correctifs sur approbation explicite
- Scope restreint par défaut (PR diff ou fichiers désignés, pas "tout le repo")

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: security-audit
description: "Audit sécurité OWASP applicatif (secrets, injection, auth, IDOR, dépendances). Findings uniquement, pas d'autofix. Opus, invocation explicite."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [security, owasp, secrets, injection, auth, audit]
    related_skills: [github, verify-conformance, code-audit]
---
```
- **delegate_task** : non — politique no-autofix ; les correctifs sont soumis à validation manuelle
- **cron** : non — trop coûteux pour un polling automatique ; invocation explicite uniquement
- **Vault** : écriture — log des audits dans `mdr-vault/logs/security-audit/` avec horodatage et SHA du commit audité (traçabilité)
- **Modèle conseillé** : opus — raisonnement sécurité profond, détection de patterns subtils (injection indirecte, IDOR logique)

## Étapes
1. Définir le scope d'entrée : repo + fichiers ou PR diff (via `github`) + niveau de profondeur (quick / full)
2. Implémenter la checklist OWASP Top 10 adaptée au code applicatif (pas infra)
3. Implémenter la détection de secrets (regex entropy-based + patterns courants : API keys, tokens, passwords)
4. Implémenter la vérification des dépendances (lecture lockfile + advisories GitHub Security si disponible via `github`)
5. Émettre le rapport structuré (finding · CWE/CVE · sévérité · file:line · recommandation)
6. Logger dans vault avec SHA du commit (idempotent sur même SHA)
7. Tester sur un repo avec des vulnérabilités connues (ex. repo de test dédié)

## Critères d'acceptation
- [ ] Au moins 8 des 10 catégories OWASP Top 10 sont couvertes
- [ ] Détection de secrets en clair (au moins 5 patterns courants)
- [ ] Chaque finding inclut CWE/CVE si applicable et file:line
- [ ] Pas de correctif automatique appliqué sans validation explicite
- [ ] Log vault horodaté avec SHA du commit audité
- [ ] La skill refuse de s'exécuter si verify-conformance retourne CRITICAL

## Pièges
- ed209 en ULK utilise opus + xhigh sur un scope large — dans Hermes, forcer un scope restreint par défaut et avertir si l'utilisateur tente un audit "tout le repo" (coût élevé)
- La détection de dépendances vulnérables via API GitHub Security Advisory est soumise à permissions (`security_events` scope) : vérifier que le token `github` d'Hermes a ce scope, sinon fallback sur lecture lockfile seule
- Ne pas produire de faux négatifs rassurants : mieux vaut un WARNING ambigu qu'un silence sur une injection potentielle

---
