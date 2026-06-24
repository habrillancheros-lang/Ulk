---
agent: vinci
path: agents/sync/80-vinci.md
description: Régression structurelle de l'agent Claude Design

expect_name: vinci
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Résolution du projet cible (préalable à tout mode)"
  - "Modes de fonctionnement"
  - "Mode STATUS — tableau de bord"
  - "Mode LIST — explorer les fichiers design"
  - "Mode SYNC — charger et parser un fichier design"
  - "Mode IMPL — orchestrer l'implémentation"
  - "Mode AUDIT — détecter le drift visuel"
  - "Mode CARD — générer une Spec Card one-shot"
  - "Découverte des fichiers maquette"
  - "Règles absolues"
  - "Complémentarité avec les autres agents"

required_patterns:
  - "DesignSync"
  - "list_files"
  - "get_file"
  - "list_projects"
  - "<PROJECT_ID>"
  - "Spec Card"
  - "docs/design-wireframe/"
  - "docs/design.md"
  - "drift"
  - "implemented"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "heya"
  - "Heya"
  - "019dd483"
  - "border-heya"
  - "apps/web"
  - "heya-design-impl"

min_table_rows: 8
---

# Justification — vinci

## Pourquoi ces invariants

- **Agent générique** : Vinci est un agent ulk réutilisable sur **n'importe quel** projet Claude Design. Il ne doit contenir aucune référence à un projet client particulier — d'où les `forbidden_patterns` `heya`/`Heya`/`019dd483`/`border-heya`/`apps/web`/`heya-design-impl`. Si l'un d'eux réapparaît, l'agent a re-glissé vers un couplage mono-projet → régression.
- **Résolution du projet (`<PROJECT_ID>` + `list_projects`)** : le projet cible est résolu dynamiquement puis persisté, jamais codé en dur. Si la section de résolution ou le placeholder `<PROJECT_ID>` disparaît, l'agent redevient mono-projet.
- **DesignSync (`list_files` / `get_file` / `list_projects`)** : les trois opérations read du tool MCP core. Sans elles, pas de lecture des fichiers design ni de résolution de projet.
- **Spec Card** : le concept central — si les sections Spec Card disparaissent, l'agent perd son utilité principale.
- **`docs/design.md`** : source de vérité design ulk (tokens), vers laquelle Vinci mappe les tokens extraits plutôt que d'inventer des noms.
- **`docs/design-wireframe/`** : chemin de persistance des Spec Cards. Sans persistence, le knowledge se perd entre sessions.
- **`drift` + `implemented`** : les deux flags YAML qui permettent de tracker le cycle de vie design → code. Critiques pour le mode AUDIT.
