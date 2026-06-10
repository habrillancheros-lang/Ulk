---
title: "fix(export): rétablir l'idempotence AGENTS.md / GEMINI.md"
type: fix
status: done
completed: 2026-05-25
priority: critical
created: 2026-05-25
edited: 2026-06-04
source: docs/reports/audit-summary-20260525.md (C2)
---

# fix(export): rétablir l'idempotence AGENTS.md / GEMINI.md

## Problème

`AGENTS.md` (sections manuelles `## Qu'est-ce qu'ulk ?`, arbre de fichiers, CLIs) et `GEMINI.md` sont édités à la main et plus riches que la sortie de `buildAgentsMD` (export.go:122) / `buildGeminiMD` (export.go:271). Relancer `ulk export --target codex|gemini` **écraserait** ces versions enrichies → viole l'invariant d'idempotence (`multi-provider-protocol.md:127`).

## Décision requise (2 options)

- **Option A** — Enrichir les générateurs : porter les sections manuelles (Qu'est-ce qu'ulk, arbre, CLIs) dans `buildAgentsMD`/`buildGeminiMD` pour que la régénération reproduise le contenu riche.
- **Option B** — Sortir AGENTS.md/GEMINI.md du périmètre `ulk export` (maintenus à la main), documenter, et limiter `export` à la copie des sous-agents `.gemini/`/`.vibe/`.

## Tasks

- [ ] Trancher Option A vs B (demander à l'utilisateur)
- [ ] Implémenter le choix
- [ ] Test : `ulk export --target all --dry-run` ne signale aucune perte de contenu sur un repo propre
- [ ] Mettre à jour `multi-provider-protocol.md` + CLAUDE.md si Option B

## Requirements

- `ulk export` doit être idempotent OU son périmètre doit exclure explicitement les fichiers maintenus à la main
