---
title: "AIDD V2 — Passer accountability + sentinel en défauts d'install (opt-out)"
type: fix
status: todo
created: 2026-07-04
edited: 2026-07-04
description: "Gap #1 audit AIDD — l'ownership traçable des mutations IA n'est garanti par aucun mécanisme actif par défaut."
priority: P2
effort: S
tags: [ulk, aidd, security]
---

# AIDD V2 — Passer accountability + sentinel en défauts d'install (opt-out)

## Contexte

Carte fille de l'audit `docs/audits/aidd-alignment-2026-07-04.md` (issue #232), gap #1 (priorité Sécurité).

**V2 Ownership over Delegation 🟠** — les deux mécanismes d'ownership traçable sont opt-in :
- `framework/tools/hooks/log-accountability.sh:3` — installé uniquement via `--with-accountability`
- `framework/tools/hooks/sentinel.sh:3` — installé uniquement via `--with-sentinel`
- skill `/ai-adoption` — `--with-ai-adoption-skill`

Le trailer `Co-Authored-By` est une convention du harness Claude Code, pas un mécanisme ulk.
Résultat : une installation de base ne trace ni les mutations IA ni le gate pre-push/pre-deploy.

## Tâches

- [ ] Passer `--with-accountability` en défaut d'install (audit-trail `.ulk-reports/accountability.jsonl`) + flag opt-out `--without-accountability`
- [ ] Passer sentinel (mode `remind`) en défaut d'install + flag opt-out `--without-sentinel`
- [ ] Mettre à jour `.claude/rules/install-reference.md` + `ulk install --help` + tests install (Go)
- [ ] Vérifier la non-régression sur les installs existantes (idempotence, pas de double hook)

## Definition of Done

- `./install.sh` de base active accountability + sentinel remind ; opt-out documenté et testé
- Audit AIDD V2 repasserait 🟢 (mécanismes actifs par défaut, ≥ 2 preuves)
