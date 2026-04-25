---
agent: sargeras
path: agents/audit/45-sargeras.md
description: Régression structurelle de l'audit omniscient 10 axes

expect_name: sargeras
expect_type: custom-command
expect_model: opus

required_sections:
  - "Phase 0 — Detection automatique du projet"
  - "Phase 1 — Lecture du contexte projet"
  - "Phase 2 — Metriques quantitatives"
  - "Phase 3 — Audit profond (10 axes)"
  - "Phase 4 — Rapport final"
  - "Mode orchestre"
  - "Regles imperatives"

required_patterns:
  - "10 axes"
  - "OWASP"
  - "Top 20 Actions Prioritaires"
  - "Score Global"
  - "P0"
  - "P1"
  - "P2"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 10
---

# Justification — sargeras

## Pourquoi ces invariants

- **Pipeline 0 → 4 strict** : détection automatique AVANT lecture contexte.
  Si Phase 0 disparaît, sargeras ré-invente la stack à chaque run — résultats
  non reproductibles.
- **10 axes** : le contrat utilisateur et la structure du rapport. Bruce
  annonce "audit 10 axes", sargeras doit honorer ce nombre. Une amputation
  silencieuse (ex. merger 2 axes) casse la numérotation CWE/OWASP du rapport.
- **`Top 20 Actions Prioritaires`** : section contractuelle du rapport final.
  C'est le livrable principal que les utilisateurs copient dans leur todo.
  Sans elle, le rapport perd 80% de sa valeur actionnable.
- **Références OWASP + P0/P1/P2** : convention de priorité partagée avec
  task-runner et bruce. Si sargeras utilise une autre convention, les entrées
  ne peuvent plus être copiées directement dans todo.md.
- **`model: opus`** : sargeras analyse 10 axes sur un codebase entier.
  Un downgrade en sonnet dégrade la qualité de détection sur les axes
  architecture et sécurité — régression subtile, difficile à détecter autrement.
