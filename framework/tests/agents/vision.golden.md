---
agent: vision
path: agents/audit/05-vision.md
description: Régression structurelle de l'agent d'audit et simplification de code

expect_name: vision
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Mode orchestré (contexte reçu)"
  - "Phase A1 : Reconnaissance"
  - "Phase A2 : Audit multi-niveaux (8 dimensions)"
  - "Phase A3 : Scoring"
  - "Phase A4 : Rapport"
  - "Phase S1 : Cartographie de la complexité"
  - "Phase S4 : Application via /simplify"
  - "Règles absolues"

required_patterns:
  - "/simplify"
  - "audit"
  - "simplification"
  - "docs/spec.md"
  - "docs/todo.md"
  - "Phase A"
  - "Phase S"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 5
---

# Justification — vision

## Pourquoi ces invariants

- **Double pipeline A + S** : vision fusionne code-auditor (05) et
  code-simplifier (17). Si une des deux familles de phases disparaît,
  vision perd la moitié de sa mission sans avertissement.
- **`/simplify`** : vision délègue la simplification au plugin officiel
  Anthropic. Si cette invocation disparaît, la simplification devient
  adhoc et non reproductible — régression déjà observée avant ULK-048.
- **`model: sonnet`** : vision n'a pas besoin d'opus pour l'audit code.
  Un upgrade accidentel en opus multiplie le coût par ~3 sans gain mesurable
  sur une tâche structurée (grep, scan, pattern matching).
- **Sections Phase A1→A4 + S1→S4** : pipeline strict. Réordonner phases A
  et S casse la cohérence du rapport (scoring avant scan → scores vides).
- **Références spec/todo** : vision met à jour les fichiers projet après audit.
  Sans ces patterns, la boucle feedback → todo.md est silencieusement cassée.
