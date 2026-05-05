---
agent: benjamin
path: agents/analyze/64-benjamin.md
description: Régression structurelle de l'agent devil's advocate

expect_name: benjamin
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Mission"
  - "Trois Angles Caractéristiques"
  - "Mode 1 — challenge"
  - "Mode 2 — dd"
  - "Règles Absolues"
  - "Handoff Matrix"

required_patterns:
  - "devil's advocate"
  - "Tony (50)"
  - "challenge"
  - "dd"
  - "time-to-market"
  - "due diligence"
  - "Riiot Labs"
  - "Benjamin"
  - "Angle 1"
  - "Angle 2"
  - "Angle 3"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 3
---

# Justification — benjamin

## Pourquoi ces invariants

- **Trois angles** : c'est le cœur du persona Benjamin. Si un des angles
  disparaît (time-to-market, hardware, DD), le devil's advocate perd sa
  cohérence et devient générique.
- **Deux modes (challenge / dd)** : modes distincts avec outputs différents.
  Les mélanger ou en supprimer un prive Tony d'un type de verdict utile.
- **Référence à Tony (50)** : Benjamin est conçu pour être invoqué par Tony.
  Sans cette référence, le câblage se perd.
- **Règles absolues** : notamment "JAMAIS critiquer sans alternative concrète"
  — c'est ce qui distingue Benjamin d'un agent bloquant.
- **Profil réel (Riiot Labs)** : ancre la persona dans un vécu founder réel,
  pas une caricature de devil's advocate.
