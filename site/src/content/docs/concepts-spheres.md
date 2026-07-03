---
title: Les 9 sphères
description: La carte du Panthéon — comment les 78 agents sont répartis par vocation.
section: Concepts
order: 1
---

# Les 9 sphères

Les <!-- ulk:count:roster -->78<!-- /ulk:count --> agents ne forment pas une liste plate : ils sont répartis en
**9 sphères**, chacune une vocation. La sphère répond à la question
« à quel moment du cycle de vie cet agent intervient-il ? ».

| Sphère | Vocation | Exemples |
|--------|----------|----------|
| **Souverains** | Orchestration | bruce, blackemperor, thor, loki |
| **Oracles** | Stratégie produit & archi | obiwan, tony, frodo, benjamin |
| **Forgerons** | Build & implémentation | task-runner, robocop, brique, happy |
| **Juges** | Audit & sécurité | sargeras, ed209, vision, verify |
| **Scribes** | Documentation | shuri, strange, agamotto |
| **Gardiens** | Contexte & hygiène | gandalf, xavier |
| **Messagers** | Sync & déploiement | brigitte, bifrost, ci-guard |
| **Intendants** | Serveurs & VPS | orchestrateur-vps, deploiement-vps |
| **Économes** | Coûts | picsou |

## Sphère ≠ catégorie du registry

Le mapping sphère→agent du site est une **adaptation intentionnelle** des
catégories techniques de `registry.json`. Le registry classe par nature
technique ; les sphères classent par **moment d'usage** — plus parlant pour
qui découvre le Panthéon. La source de vérité du roster reste toujours
`framework/agents/registry.json`.

## Naviguer par sphère

Chaque sphère a sa page dédiée, et chaque agent sa fiche deep-linkable.

- Vue d'ensemble → [le Panthéon](/pantheon/)
- Comprendre l'enchaînement → [Le workflow](/docs/workflow/)
