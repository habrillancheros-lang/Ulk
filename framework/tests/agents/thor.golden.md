---
agent: thor
path: agents/orchestrators/74-thor.md
description: Régression structurelle de l'exécuteur autonome overnight

expect_name: thor
expect_type: custom-command

required_sections:
  - "Pipeline"
  - "Garde-fous"
  - "Personnalité"

required_patterns:
  - "Phase 0"
  - "Phase 1"
  - "Phase 2"
  - "Phase 3"
  - "Phase 4"
  - "Phase 5"
  - "Phase 6"
  - "Phase 7"
  - "PR draft"
  - "max 3"
  - "godspeed"
  - "robocop"
  - "verify"
  - "2b3"
  - "task-runner"
  - "--dream"
  - "loki"

forbidden_patterns:
  - "git push origin main"
  - "git push --force"
  - "auto-merge"
  - "merge directement"

min_table_rows: 3
---

# Justification — thor

## Pourquoi ces invariants

- **Pipeline 0 → 7 strict** : Thor est fire-and-forget. L'ordre est critique —
  planifier avant d'exécuter, self-heal avant verify, verify avant commit.
- **Max 3 rounds self-heal** : sans cap explicite, une boucle robocop peut
  tourner indéfiniment. Ce chiffre doit rester dans l'agent pour être auditable.
- **Garde-fous branche** : le `refuses:` en frontmatter bloque git push main,
  mais la section texte documente l'intention pour les humains qui lisent l'agent.
- **Délégation --dream → loki** : le pont Thor↔Loki doit rester explicite.
  Si quelqu'un supprime cette section, le `--dream` flag devient un no-op silencieux.
- **PR draft obligatoire** : Thor ne crée jamais de PR ready-to-merge.
  Un humain valide toujours avant merge.
