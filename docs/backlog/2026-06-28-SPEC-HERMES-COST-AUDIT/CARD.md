---
title: "cost-audit — adaptation de picsou (56)"
type: spec
status: todo
issue: 270
assigned: Mathieu Drouet
description: Skill Hermes qui estime les coûts d'hébergement, audite la dépense cloud et compare les providers, avec focus VPS Hostinger.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: low
effort: S
tags: [hermes, ulk, transposition, skill, cost, hosting, hostinger]
---

# cost-audit — adaptation de picsou (56)

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P3
**Source ULK** : `picsou` (56) · **Cible Hermes** : skill `cost-audit` (`skills/devops/cost-audit/SKILL.md`)

`picsou` dans ULK audite la dépense tokens/API et la cohérence coût/valeur des agents. Dans Hermes, le périmètre se déplace vers l'hébergement infra : VPS Hostinger de Mathieu, éventuel Vercel/Netlify, frais API (OpenAI, Anthropic). La skill consolide les données de facturation disponibles, calcule un coût mensuel estimé par service, et suggère des optimisations (redimensionnement VPS, migration provider, tiers gratuits).

## Ce qui se transpose proprement
- Structure d'audit : inventaire services → coût unitaire → total mensuel → recommandations
- Comparaison providers (tableau coût/perf)
- Scoring « valeur délivrée / coût engagé »

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: cost-audit
description: "Audite les coûts d'hébergement et cloud (VPS Hostinger, Vercel, APIs). Tableau mensuel + recommandations d'optimisation."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [cost, hosting, hostinger, vps, cloud, budget]
    related_skills: [github, vps-pipeline]
---
```
- **delegate_task** : non — traitement direct, données en entrée manuel ou via config vault
- **cron** : usage recommandé (rapport mensuel le 1er du mois)
- **Vault** : lecture de `Resources/infra/services.md` (inventaire services + tarifs) + écriture rapport `Resources/reports/cost-audit-YYYY-MM.md`
- **Modèle conseillé** : haiku — calculs simples, structuration tableau

## Étapes
1. Définir le format `Resources/infra/services.md` (nom, provider, plan, coût mensuel, usage)
2. Écrire la skill pour lire ce fichier et calculer le total
3. Intégrer une comparaison statique Hostinger KVM1/KVM2 vs Hetzner CX22 vs OVH VPS
4. Ajouter section recommandations (redimensionnement, migration, suppression services inutilisés)
5. Tester avec les services réels de Mathieu (Hostinger VPS + APIs)

## Critères d'acceptation
- [ ] Rapport mensuel généré avec total et répartition par provider
- [ ] Section « quick wins » avec au moins 1 recommandation concrète
- [ ] S'articule avec `vps-pipeline` si la skill existe (lecture des services déployés)

## Pièges
- Les tarifs Hostinger varient selon les promotions — stocker le tarif réel contractuel, pas le tarif catalogue
- Ne pas inclure les coûts tokens Claude Code dans ce scope (appartient à picsou ULK, pas cost-audit Hermes)
