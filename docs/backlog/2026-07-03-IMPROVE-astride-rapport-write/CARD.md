---
title: Astride — rapport docs/reports/ impossible à produire (pas de Write)
type: improve
status: todo
assigned: Mathieu Drouet
created: 2026-07-03
edited: 2026-07-03
description: Réconcilier la convention d'output docs/reports/astride-*.md avec l'agent 40, qui n'a ni outil Write ni section format de rapport
---

# Astride — rapport `docs/reports/` impossible à produire

## Contexte

`framework/agents/CLAUDE.md` (§ File Outputs) déclare `docs/reports/{astride,amiral,pre-release,claude-md-audit,audit-summary}-*.md` comme sortie standard. Or `framework/agents/audit/40-astride.md` :

- n'a pas l'outil `Write` (frontmatter : `tools: Read, Glob, Grep, Task, AskUserQuestionTool`)
- ne mentionne jamais l'écriture d'un rapport — son « Format de sortie » (§ Mission 1) est un format de réponse conversationnelle

La convention est donc inhonorable en l'état : soit l'agent doit pouvoir écrire, soit la convention doit être corrigée.

## Décision à prendre

Deux options, à trancher avant implémentation :

- **Option A (recommandée)** : donner `Write` à Astride, restreint via `permissions: scoped-write` + `permissions_scope: ["docs/reports/**"]` (ULK-242) pour préserver l'esprit read-only de l'agent. Ajouter une section « Format de rapport » (`docs/reports/astride-<slug>-<date>.md`) alignée sur la structure de réponse en 4 temps (observation / recadrage / question / conseil).
- **Option B** : retirer `astride` de la ligne `docs/reports/` dans `framework/agents/CLAUDE.md` — Astride reste purement conversationnelle.

## Critères d'acceptation

- [ ] La convention `docs/reports/astride-*.md` et le fichier agent sont cohérents (option A ou B actée)
- [ ] Si option A : `Write` ajouté au frontmatter + `permissions: scoped-write` + `permissions_scope: ["docs/reports/**"]`
- [ ] Si option A : section « Format de rapport » ajoutée (nommage, structure, quand écrire vs répondre inline)
- [ ] `node framework/cheatheet/generate-registry.cjs` relancé (tools agrégés dans registry.json)
- [ ] `node --test framework/tests/agents-golden.test.mjs` passe

## Références

- `framework/agents/audit/40-astride.md`
- `framework/agents/CLAUDE.md` § File Outputs + § Convention `docs/audits/` vs `docs/reports/`
- `.claude/rules/agents-authoring.md` § champs optionnels (`permissions`, `permissions_scope`)
