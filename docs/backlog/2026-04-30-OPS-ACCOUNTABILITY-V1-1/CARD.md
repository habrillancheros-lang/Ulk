---
title: Accountability v1.1 — Corrélation coût + agents
type: ops
priority: medium
status: done
assigned: Mathieu Drouet
created: 2026-04-30
edited: 2026-05-23
completed: 2026-05-23
description: Améliorer l'audit trail accountability avec corrélation agent/coût et rapport Killbill
---

# Accountability v1.1 — Corrélation coût + agents

## Contexte

ULK-246 : l'audit trail (`accountability.jsonl`) enregistre les mutations Edit/Write/Bash mais sans lier les entrées à l'agent courant ni estimer le coût token. Killbill (56) a besoin de cette corrélation pour produire ses rapports cost-per-agent.

## Améliorations ciblées

1. **Champ `agent`** : identifier l'agent ulk actif dans chaque entrée JSONL
2. **Champ `token_estimate`** : estimer le coût de l'opération (taille fichier × tarif modèle)
3. **Rapport Killbill** : `accountability-report.sh --by-agent` avec coût cumulé
4. **Seuil d'alerte** : configurable dans `faru.config.json` ou `.ulk/accountability.json`

## Critères d'acceptation

- [x] Schéma JSONL v1.1 documenté dans `framework/accountability/protocol.md`
- [x] Hook PostToolUse mis à jour pour inclure `agent` + `token_estimate`
- [x] `accountability-report.sh --by-agent --cost` fonctionnel
- [-] Killbill (56) utilise le nouveau champ `agent` pour ses corrélations (reporté v1.2 — Killbill non modifié)
- [x] Rétrocompatibilité : entrées v1.0 sans `agent` tolérées (valeur `unknown`)
