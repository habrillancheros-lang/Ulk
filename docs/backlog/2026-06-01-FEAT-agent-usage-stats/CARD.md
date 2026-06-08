---
title: ulk agents stats — mesurer l'usage réel des agents
type: feature
status: done
assigned: task-runner
description: Croiser le registry avec accountability.jsonl pour produire un rapport d'usage réel par agent (invocations / 30j) et identifier la traîne morte candidate à l'archivage. Réconcilie aussi le comptage divergent (95 / 76 / 171).
created: 2026-06-01
edited: 2026-06-08
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
  - "[[2026-06-01-FEAT-agent-id-automation]]"
priority: high
effort: M
tags: [ulk, cli, agents, metrics, consolidation, accountability]
---

# ulk agents stats — mesurer l'usage réel des agents

**CONSOLIDATION-1** · [P0] · 🔴 critical

Premier chantier de l'epic [[2026-06-01-milestone-consolidation-maturite]].
On ne peut pas décider quoi archiver sans donnée. Ce chantier produit la donnée.

## Pourquoi

Le repo contient **171 fichiers `.md` d'agents**, alors que `CLAUDE.md` annonce
« 95 agents » et le registry « prochain #76 ». Trois chiffres divergents = on a
perdu la trace de ce qui est réellement vivant. Un harness à 40 agents vivants
bat un harness à 171 dont la majorité dort : moins de surface, moins de tokens
chargés (`tools/list`, registry), navigation plus claire.

La donnée d'usage existe déjà : le hook `--with-accountability` écrit
`.ulk-reports/accountability.jsonl` (audit trail des mutations) et
`/ai-adoption` exploite les signaux git. Il manque juste l'agrégation par agent.

## Quoi faire

### 1. Réconcilier le comptage

- Définir **une source de vérité unique** pour le nombre d'agents
  (`framework/agents/registry.json`).
- Auditer l'écart 171 fichiers vs 95 annoncés : variantes multi-provider
  (`AGENTS.md`/`GEMINI.md`/`.gemini/agents/`) ? doublons ? agents legacy non
  retirés ? Documenter la ventilation.
- Corriger `CLAUDE.md` et tout endroit citant un compte d'agents pour pointer
  vers le chiffre canonique.

### 2. Commande `ulk agents stats`

Nouvelle sous-commande Go (`framework/cli/cmd/`), pur local, 0 token :

```
ulk agents stats [--since 30d] [--json] [--dead]
```

- Croise le registry (liste des agents déclarés) avec les invocations réelles
  inférées de `.ulk-reports/accountability.jsonl` (+ fallback : signaux git,
  mentions dans l'historique des sessions si disponibles).
- Sortie : par agent → `invocations (N) · dernière utilisation · statut`.
- `--dead` : ne liste que les agents jamais invoqués sur la fenêtre → candidats
  à l'archivage.
- `--json` : consommable par 2b3 (checkpoint) et obiwan (métriques produit).

### 3. Procédure d'archivage

- Définir où vont les agents archivés (`docs/_archive/agents-legacy-<date>/` ou
  flag `archived: true` dans le registry).
- Documenter la procédure dans `.claude/rules/agents-authoring.md`.

## Critères d'acceptation

- [x] Comptage d'agents réconcilié : `CLAUDE.md`, registry et nombre de fichiers
      racontent la même histoire (98 partout, `registry count field: ✓`)
- [x] `ulk agents stats` implémenté avec tests Go (`framework/cli/cmd/`) — 20 tests pass
- [x] `ulk agents stats --dead` produit une liste exploitable de candidats (64/98 sur 30d)
- [x] `--json` validé (sortie structurée testée, pas de schéma JSON formel nécessaire)
- [x] Procédure d'archivage documentée dans `.claude/rules/agents-authoring.md`
- [x] Rapport baseline committé : `.ulk-reports/agents-snapshot-20260608.json`

## Notes

⚠️ Ne **rien archiver** dans ce chantier — il produit seulement la donnée et la
procédure. La décision d'archivage se prend au niveau de l'epic, à la lumière du
rapport. Mesurer avant de couper.
