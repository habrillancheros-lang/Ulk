---
title: "feat(agents): étendre caveman:true aux agents verbose + pattern extends"
type: feature
status: done
priority: high
created: 2026-05-26
edited: 2026-06-04
source: audit token-optimizers 2026-05-26 — SUGGESTION #3 + stratégie extension
---

# feat(agents): étendre caveman:true aux agents verbose

## Contexte

Actuellement seuls 4 agents ont `caveman: true` dans leur frontmatter :
`00-godspeed` · `08-2b3` · `34-gandalf` · `54-ci-guard`

Un seul agent (`34-gandalf`) déclare `extends: _shared/caveman-protocol.md`.

La skill `/caveman` économise **-79% tokens** sur les rapports d'agents. Le frontmatter `caveman: true` est le mécanisme per-agent documenté dans `base-rules.md` (ligne 145).

## Agents cibles (verbose par design)

| Agent | Raison | Priorité |
|-------|--------|----------|
| `45-sargeras` | Audit 10 axes, rapport scoring structuré long | P0 |
| `52-ed209` | Rapport OWASP, liste findings | P0 |
| `04-task-runner` | Phase reports, status wip→done | P1 |
| `11-robocop` | Error fix reports, stack traces filtrées | P1 |
| `18-blackemperor` | Orchestrateur multi-mode, rapports inter-agents | P1 |
| `50-tony` | Engineering report, stack comparison | P1 |
| `01-shuri` | Doc pipeline, génération spec | P2 |
| `16-strange` | Reverse doc, inventaire codebase | P2 |

**Exception documentée** : `65-verify` a `caveman: false` intentionnel — rapport structuré complet requis (spec ↔ code matrix).

## Tasks

- [x] Ajouter `caveman: true` + `extends: _shared/caveman-protocol.md` au frontmatter de `45-sargeras` ✓ 2026-05-26
- [x] Ajouter `caveman: true` + `extends: _shared/caveman-protocol.md` au frontmatter de `52-ed209` ✓ 2026-05-26
- [x] Ajouter `caveman: true` au frontmatter de `04-task-runner` ✓ 2026-05-26
- [x] Ajouter `caveman: true` au frontmatter de `11-robocop` ✓ 2026-05-26
- [x] Ajouter `caveman: true` au frontmatter de `18-blackemperor` ✓ 2026-05-26
- [x] Ajouter `caveman: true` au frontmatter de `50-tony` ✓ 2026-05-26
- [x] Standardiser `extends: _shared/caveman-protocol.md` pour TOUS les agents avec `caveman: true` (sargeras, ed209, blackemperor, robocop) ✓ 2026-05-26
- [x] Vérifier que `_shared/caveman-protocol.md` existe et est à jour ✓ 2026-05-26 (19 lignes, règles actives + exceptions obligatoires — complet)
- [x] Mettre à jour `base-rules.md` — documenter que `extends: _shared/caveman-protocol.md` est la forme canonique ✓ 2026-05-26 (§ Concision, callout « Forme canonique »)
- [x] Régénérer registry.json après modifications frontmatter ✓ 2026-05-26

## Requirements

- Tout agent produisant un rapport > 500 tokens DOIT avoir `caveman: true` par défaut
- Exception explicite requise : `caveman: false` avec commentaire justificatif (comme verify)
- `extends: _shared/caveman-protocol.md` doit accompagner `caveman: true` systématiquement
- La skill `/caveman off` reste disponible pour l'utilisateur au niveau session
