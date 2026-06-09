---
title: Rapport d'archivage — Traîne morte du roster (2026-06-09)
type: governance
status: superseded
superseded_by: archivage-justifications-2026-06-09.md
author: bruce (25) — analyse manuelle
date: 2026-06-09
epic: 2026-06-01-milestone-consolidation-maturite
---

# Rapport d'archivage — Roster ulk

> ⚠️ **Document de proposition initiale (24 archivages).** Le plan EXÉCUTÉ diffère
> après revue du mainteneur : **21 archivés net** (minitel, hardcode, brigitte
> réintégrés ; picsou+killbill fusionnés ; rodin greffé sur benjamin). Voir le
> plan final acté dans [[archivage-justifications-2026-06-09]]. Ce document reste
> comme trace de l'analyse Tier A/B/C d'origine.

> **Seul critère ouvert** de l'epic consolidation-maturité v7.
> Ce rapport est une proposition — la décision d'archiver appartient au mainteneur.
> **Règle absolue** : aucun signal ≠ agent inutilisé. Croiser avec les transcripts avant d'archiver.

## État actuel

| Indicateur | Valeur |
|---|---|
| Agents en registry | **98** |
| Fichiers .md agents (hors _shared) | **104** |
| Objectif epic | **≤ ~40 actifs** |
| Écart | 58 à traiter |

## Méthodologie

1. **Durabilité** : classification `amplifier / compensatory / mixed` (durability-2026-06-09.md)
2. **Invocations directes** : analyse des 18 sessions transcripts du projet
3. **Recouvrement fonctionnel** : lecture des descriptions registry.json
4. **Bundles opt-in** : agents installés uniquement via flag `--with-X`

Limite : les invocations via Skill (`/ulk:agent`) ne sont pas capturées par l'analyse tool_use.
Les agents ci-dessous classés "non invoqués" peuvent avoir été utilisés — croiser les transcripts.

---

## Proposition : 3 tiers

### Tier A — Conserver (41 agents · roster actif)

Agents pivot (listés dans CLAUDE.md) + agents à rôle unique confirmé.

| # | Agent | Justification |
|---|-------|---------------|
| 0 | godspeed | Diagnostic haiku — invoqué à chaque session |
| 1 | shuri | Pipeline docs — invoqué régulièrement |
| 4 | task-runner | Exécution tâches kanban — pivot |
| 5 | vision | Audit code étendu — rôle unique |
| 6 | a11y-auditor | WCAG exhaustif — distinct de visual-auditor |
| 8 | 2b3 | Checkpoint session — pivot |
| 11 | robocop | Fix erreurs — pivot |
| 16 | strange | Reverse-doc — rôle unique |
| 17 | agamotto | Figma → design tokens — rôle unique |
| 18 | blackemperor | Multi-mode orchestrateur — pivot |
| 21 | bifrost | Notion sync bidirectionnel — actif heya-heya + ulk |
| 25 | bruce | Orchestrateur principal — pivot |
| 27 | isaac | Swift/SwiftUI — actif heya-heya |
| 34 | gandalf | Context health — pivot (compensatory mais indispensable aujourd'hui) |
| 41 | amiral | Généralisation + greffe modules — rôle unique |
| 45 | sargeras | Audit 10 axes — pivot |
| 47 | lovecraft | Memory vault — pivot |
| 48 | andreide | Android/Flutter — actif |
| 49 | happy | API design — rôle unique |
| 50 | tony | Stack + archi — pivot |
| 52 | ed209 | Sécurité OWASP — pivot |
| 53 | routine | Planification cloud routines — rôle unique |
| 54 | ci-guard | Auto-fix CI — rôle unique |
| 56 | killbill | Audit cloud spend — seul survivor du trio killbill/cutkiller/picsou |
| 57 | xavier | Context check session — mixed, utile aujourd'hui |
| 58 | stark | Designer en chef — pivot |
| 60 | agathe | DA design system — pivot |
| 61 | obiwan | CPO — pivot |
| 62 | frodo | Audit UX générationnel — rôle unique |
| 64 | benjamin | Devil's advocate — distinct de harper |
| 65 | verify | Spec↔code conformance — pivot |
| 66 | harper | Adversarial review — invoqué récemment |
| 68 | doc-reset | Repair documentation — rôle spécifique |
| 69 | feedback-loop | Failure patterns inter-sessions — rôle unique |
| 73 | harvey | Code review jury dual-judge — distinct de harper |
| 74 | thor | Pipeline overnight — pivot |
| 75 | loki | Explorateur overnight — pivot |
| 76 | jean-claude | GitHub Issues triage — rôle unique |
| brique | brique | Composants shadcn/Figma — actif |
| frontend-qa | frontend-qa | Audit frontend complet — actif |
| visual-auditor | visual-auditor | Screenshots + a11y auto — actif |

**Tier A : 41 agents**

---

### Tier B — Bundles opt-in (29 agents · hors roster actif)

Agents légitimes mais contextuels — installés uniquement via flag. Ne comptent pas dans les "actifs" d'une installation standard.

| Bundle | Flag | Agents | Count |
|--------|------|--------|-------|
| VPS | `--with-vps` | orchestrateur-vps, securite-vps, reseau-vps, docker-vps, deploiement-vps, monitoring-vps, backups-vps, incidents-vps, couts-ressources-vps, migration-vps, compliance-vps, documentation-vps, cleanup-vps, environnements-vps, installateur-vps, cicd-vps, audit-vps | 17 |
| Deploy | (via install) | deploy-aws, deploy-cloudflare, deploy-docker, deploy-fly, deploy-netlify, deploy-vercel | 6 |
| Analyze | (via install) | analyze-astro, analyze-next, analyze-nuxt, analyze-spip, analyze-swiftui | 5 |
| Test | (via install) | test-e2e, test-unit | 2 |

**Tier B : 30 agents opt-in** — à déplacer dans `framework/agents/bundles/` si l'archivage se fait.

---

### Tier C — Archiver (27 agents · traîne morte)

Agents à archiver dans `framework/agents/_archived/` (pas de suppression — conservation git).

#### C1 — Compensatoires (sunrise = obsolescence garantie)

| Agent | Raison |
|-------|--------|
| 43 tools-checker | `compensatory` — `ulk check` + hook update-check couvrent le besoin |
| 55 context-audit | `compensatory` — skill `/context-audit` suffit, l'agent est redondant |
| 63 code-graph | `compensatory` — MCP code-review-graph optionnel, pas un agent standalone |

#### C2 — Recouvrement exact avec un agent du Tier A

| Agent | Doublon de | Note |
|-------|-----------|------|
| 7 perf-auditor | sargeras (45) | Axe perf intégré dans audit 10 axes |
| 26 picsou | killbill (56) | Estimation coût hébergement ⊂ killbill |
| 31 ranma | tony (50) | Migration stack ⊂ tony mode=audit |
| 35 project-decomposer | bruce (25) | Sous-agent intégré dans bruce Phase 2 |
| 39 obsidian-vault | faru protocol | Remplacé par faru + notesmd-cli depuis 2026-05-18 |
| 42 claude-md-optimizer | skill Anthropic | `/claude-md-improver` officiel couvre le besoin |
| 46 rodin | benjamin (64) | Sparring partner = doublon devil's advocate |
| 51 cutkiller | killbill (56) | Cloud waste ≈ même périmètre (garder killbill) |
| 67 minitel | agathe (60) + skill | UX microcopy ⊂ agathe + skill `ux-writing` |
| 72 hardcode | ed209 (52) | Axe 1 secrets ⊂ ed209 OWASP |
| 0 frontend-orchestrateur | blackemperor (18) | Route vers brique/visual-auditor — doublon mode=frontend |

#### C3 — Spécialisation trop étroite / usage anecdotique

| Agent | Raison |
|-------|--------|
| 9 friday | `mixed` — "Generate LLM context 15K" — remplacé par context-mode skill |
| 24 brigitte | Traduction changelogs + Resend sync — trop narrow pour le roster core |
| 32 seo-auditor | Narrow specialist — skill `/claude-seo` (opt-in) couvre le besoin |
| 36 marketing-maestro | Narrow — obiwan mode=marketing couvre le besoin |
| 38 sensei | Outil éducatif — usage rare en production |
| 40 astride | RH/org dynamics/RSE — hors scope toolkit dev |
| 41 amiral | **EXCEPTION** : voir note ci-dessous |
| 59 alex | Music-tech (Laravel/Spotify) — single-client specialist |
| 70 skills-radar | Maintenance — `ulk skills update` suffit |
| 71 georges | Vidéo IA (claude-code-video-toolkit) — très niche |

> ⚠️ **Note amiral** : amiral (41) a un rôle unique (généralisation + greffe de modules entre projets). Le garder en Tier A si des projets multi-clients sont actifs. L'archiver si le cas d'usage ne s'est pas présenté depuis 90 jours (vérifier transcripts).

#### C4 — Frontend narrow (bundle non déclaré comme tel)

| Agent | Raison |
|-------|--------|
| 4 backoffice-auditor | Next.js backoffice uniquement — trop narrow |
| 5 svg-analyzer | Analyse SVG React uniquement — rôle absorbable par vision |
| 6 pencil-generator | Génère fichiers .pen pour Pencil app — outil très spécifique |
| 7 shadcn-migrator | Migration shadcn uniquement — narrow |

**Tier C : 27 agents à archiver**

---

## Résultat attendu

| Tiers | Count |
|-------|-------|
| Tier A (actifs) | **41** |
| Tier B (bundles opt-in) | **30** |
| Tier C (archivés) | **27** |
| **Total** | **98** |

Après archivage : **41 actifs** — objectif ≤ ~40 atteint.

---

## Ce que l'archivage implique concrètement

1. **Déplacer** `framework/agents/X.md` → `framework/agents/_archived/X.md`
2. **Retirer** du `registry.json` (ou marquer `status: archived`)
3. **Vérifier** `install.sh` — les agents archivés ne doivent plus être installés par défaut
4. **Garder dans git** — ne pas supprimer. Un agent archivé peut être réactivé.
5. **Mettre à jour** CLAUDE.md (décompte 41) + README

## Vérifications cross-transcripts recommandées avant d'archiver

Pour les agents ci-dessous, vérifier manuellement dans les transcripts avant d'archiver :

- **friday (9)** — chercher `/ulk:friday` ou "context.md 15K" dans les sessions
- **seo-auditor (32)** — chercher "seo" dans les sessions heya-heya ou ulk
- **marketing-maestro (36)** — chercher "marketing" dans sessions heya-heya
- **sensei (38)** — chercher `/ulk:sensei` dans toutes les sessions
- **amiral (41)** — chercher `/ulk:amiral` ou "greffe" dans toutes les sessions
- **routines (53)** — vérifier si des routines sont planifiées (`ulk ma` ou `/schedule`)

---

## Prochaine étape

1. Valider (ou modifier) la liste Tier C ci-dessus
2. Lancer l'archivage : `mkdir framework/agents/_archived && mv framework/agents/<agent>.md framework/agents/_archived/`
3. Régénérer registry : `node framework/cheatheet/generate-registry.cjs`
4. Mettre à jour CLAUDE.md compteur
5. Committer + passer l'epic en `status: done`
