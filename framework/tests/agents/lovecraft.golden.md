---
agent: lovecraft
path: agents/orchestrators/47-lovecraft.md
description: Régression structurelle de lovecraft

expect_name: lovecraft
expect_type: custom-command
expect_model: opus

required_sections:
  - "Mission"
  - "Mode orchestré (contexte reçu)"
  - "Phase 1 : Audit de l'Existant"
  - "Phase 2 : Reconstruction Documentaire"
  - "Phase 3 : Organisation et Nettoyage"
  - "Phase 4 : Obsidianisation"

required_patterns: []

# Auto-généré — forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 25
---

# Justification — lovecraft

Auto-généré par `framework/tests/generate-golden-files.cjs`.

Vérifie les invariants structurels de base : présence des sections H2 critiques,
modèle déclaré, et volume minimum de tableaux.

Raffiner manuellement si cet agent est fréquemment modifié ou s'il a des
contrats comportementaux critiques (voir les 10 golden files manuels pour référence).
