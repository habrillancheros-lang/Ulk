---
agent: bruce
path: agents/orchestrators/25-bruce.md
description: Régression structurelle de l'orchestrateur principal ulk

expect_name: bruce
expect_type: custom-command
expect_model: opus

required_sections:
  - "Personnalité"
  - "Mission"
  - "Phase 0 : Diagnostic Automatique (Godspeed) + Context Check"
  - "Mode Start (Projet Nouveau)"
  - "Mode Resume (Projet Existant)"
  - "Mode Revival (Projet Legacy)"
  - "Mode Ship (Prêt Release)"
  - "Invocation des sous-agents"
  - "Compréhension d'intention (langage naturel)"
  - "Commandes Rapides"
  - "Banner Mode"
  - "Règles Absolues"

required_patterns:
  - "Godspeed"
  - "Task tool"
  - 'subagent_type: "general-purpose"'
  - "CONTEXTE PROJET"
  - "agents/00-godspeed.md"
  - "agents/01-shuri.md"
  - "agents/04-task-runner.md"
  - "agents/08-2b3.md"
  - "shuri mode=spec"
  - "shuri mode=todo"
  - "Banner Mode"
  - "Raisonnement analytique"
  - "BANNER MODE"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "47 agents"
  - "62 agents"
  - "84 agents"
  - "85 agents"

min_table_rows: 60
---

# Justification — bruce

## Pourquoi ces invariants

- **Phase 0 obligatoire** : Bruce DOIT toujours lancer Godspeed avant tout. Si
  cette phase disparaît, le routing en aval s'effondre.
- **Raisonnement analytique** : section post-diagnostic qui documente les 4 vérifications
  internes (cohérence, blocage P0, dette cachée, action unique). Si elle disparaît,
  Bruce revient à un routing naïf sans logique de validation.
- **4 modes (Start/Resume/Revival/Ship)** : chaque mode correspond à un état
  Godspeed. En supprimer un fait planter une catégorie complète de projets.
- **Banner Mode** : section critique ajoutée en ULK-258. Si elle disparaît, Bruce
  perd sa capacité à gérer les situations critiques et bloquées.
- **Table d'intentions et commandes rapides** : c'est le contrat utilisateur.
  Sans ces tableaux, Bruce ne peut plus router le langage naturel.
- **`subagent_type: "general-purpose"`** : le pattern d'invocation. S'il
  change (ex. quelqu'un essaie d'utiliser un type custom), tous les Task
  tool calls cassent.
- **Références aux 4 agents core** (godspeed, shuri, task-runner, 2b3) :
  Bruce dépend de ces agents. Si une référence se perd suite à un refactor
  de chemin (orchestrators/ ↔ session/), les Task calls échouent.
- **`forbidden_patterns` sur `47 agents` / `62 agents` / `84 agents`** : drift
  de comptage hardcodé déjà observé en production (ULK-116). On bloque la régression.

## Volume tableaux ≥ 60

Bruce a deux tableaux majeurs : table d'intentions (~25 entrées) + commandes
rapides (~30 entrées) + plusieurs petits tableaux (rôles, modes). 60 est un
plancher prudent qui détecte une amputation grossière.
