---
title: Évaluation coreyhaines31/marketingskills (ULK-257)
id: ULK-257
status: done
date: 2026-05-23
tags: [skills, community, marketing, cro, seo, copywriting]
verdict: "ADOPT-CONDITIONAL — 8/41 skills complémentaires à marketing-maestro (36) et mathieu (61). Pas d'install full (trop de redondance avec les agents ulk existants). Ajouter les 8 cibles en registry skills-sources.json."
---

# ULK-257 — coreyhaines31/marketingskills

## Résumé

| Métrique | Valeur |
|----------|--------|
| Verdict | ⚠️ **ADOPT-CONDITIONAL** (8/41 skills en registry) |
| Type | Claude Code plugin (marketplace) + npx skills |
| Licence | MIT |
| Popularité | 30 123 ★ · bien maintenu (v2.0 avec renommages) |
| Auteur | Corey Haines (Conversion Factory, Swipe Files) |
| Source | https://github.com/coreyhaines31/marketingskills |
| Install sélective | `npx skills add coreyhaines31/marketingskills --skill <name>` |

## Inventaire des 41 skills

```
ab-testing · ad-creative · ads · ai-seo · analytics · aso ·
churn-prevention · co-marketing · cold-email · community-marketing ·
competitor-profiling · competitors · content-strategy · copy-editing ·
copywriting · cro · customer-research · directory-submissions · emails ·
free-tools · image · launch · lead-magnets · marketing-ideas ·
marketing-psychology · onboarding · paywalls · popups · pricing ·
product-marketing · programmatic-seo · referrals · revops ·
sales-enablement · schema · seo-audit · signup · site-architecture ·
sms · social · video
```

## Analyse de l'overlap avec les agents ulk existants

| Skill navigator | Agent ulk couvrant | Verdict |
|---|---|---|
| `copywriting` | minitel (67) + marketing-maestro (36) | ❌ Skip |
| `seo-audit` | seo-auditor (32) | ❌ Skip |
| `cro` | marketing-maestro (36) — CRO déjà couvert | ❌ Skip |
| `analytics` | générique, pas d'agent dédié | ⚠️ Faible valeur |
| `social` | marketing-maestro (36) | ❌ Skip |
| `emails` | marketing-maestro (36) + resend CLI | ❌ Skip |
| `ads`, `ad-creative` | hors scope ulk (pas de CLI pub) | ❌ Skip |
| `image`, `video`, `sms` | hors périmètre ulk | ❌ Skip |
| `onboarding` | overlap avec minitel (67) / brique | ❌ Skip |
| `schema` | overlap avec seo-auditor (32) | ❌ Skip |

## Skills à adopter (8 cibles distinctives)

| Skill | Pourquoi pas encore couvert dans ulk |
|---|---|
| **`product-marketing`** | Fondation du corpus — contexte produit/audience/positioning, référencé par toutes les autres skills. Complémentaire à tony (50) et mathieu (61) |
| **`customer-research`** | Analyse qualitative utilisateur — différent de frodo (62) qui fait l'audit générationnel, différent de mathieu qui fait la strat produit |
| **`pricing`** | Décision pricing/packaging — mathieu (61) aborde le business model mais pas la mécanique prix |
| **`churn-prevention`** | Flows de rétention, save offers, recovery — absent d'ulk |
| **`launch`** | Plan de lancement produit/feature — marketing-maestro se concentre sur les pages, pas le GO |
| **`ai-seo`** | Optimisation pour les moteurs IA (être cité par des LLMs) — nouveau, pas couvert par seo-auditor (32) |
| **`competitor-profiling`** | Analyse concurrents depuis URLs — mathieu conseille sur la strat, pas de profiling automatisé |
| **`referrals`** | Programme de referral/affiliation — absent d'ulk |

## Intégration recommandée

### Registry skills-sources.json (install sélective)

Pas de flag `--with-marketingskills` (trop large). Ajouter 8 entrées individuelles dans `framework/skills-sources.json` via `ulk skills update`.

```bash
npx skills add coreyhaines31/marketingskills --skill product-marketing customer-research pricing churn-prevention launch ai-seo competitor-profiling referrals
```

### Hints d'invocation

- **marketing-maestro (36)** : hint sur `customer-research`, `launch`, `churn-prevention`
- **mathieu (61)** : hint sur `product-marketing`, `pricing`, `competitor-profiling`
- **seo-auditor (32)** : hint sur `ai-seo` (complément LLM-visibility)

## Anti-piège

- **Ne pas installer les 41 skills** — surcharge le contexte et crée des doublons avec seo-auditor, minitel, marketing-maestro.
- **`product-marketing` est la fondation** — à installer en premier, les autres skills la lisent comme contexte.
- Les skills supposent un fichier `.agents/skills/product-marketing/product-marketing.md` dans le projet cible — pattern différent des skills ulk (globaux dans `~/.claude/skills/`). À vérifier à l'install.

## Décision

**ADOPT-CONDITIONAL** : 8 skills en registry via `skills-sources.json`. Pas de flag install.sh. Hints ajoutés dans marketing-maestro (36) et mathieu (61).
