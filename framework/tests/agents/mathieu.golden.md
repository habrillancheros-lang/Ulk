---
agent: mathieu
path: agents/orchestrators/61-mathieu.md
description: Régression structurelle du Senior Product Strategist ulk

expect_name: mathieu
expect_type: custom-command
expect_model: opus

required_sections:
  - "Personnalité"
  - "Mission — 4 modes"
  - "Phase 0 — Reconnaissance"
  - "Mode `audit` — Rapport produit complet"
  - "Mode `advise` — Sparring partner stratégique"
  - "Mode `llm-integration` — Audit & intégration LLM dans produit existant"
  - "Mode `roadmap` — Plan stratégique 18-24 mois"
  - "Handoffs"
  - "Règles absolues"

required_patterns:
  - "4 modes"
  - "audit"
  - "advise"
  - "llm-integration"
  - "roadmap"
  - "Tony"
  - "Stark"
  - "mathieu-audit-"
  - "18-24 mois"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 40
---

# Justification — mathieu

## Pourquoi ces invariants

- **4 modes stricts (audit/advise/llm-integration/roadmap)** : le contrat Mathieu.
  Chaque mode a une entrée et une sortie distinctes. En perdre un retire
  une posture entière au strategist.
- **Références à Tony (50) et Stark (58)** : Mathieu se positionne explicitement
  comme complémentaire à l'ingénierie (Tony) et au design (Stark). Ces
  références définissent son territoire. Si elles disparaissent, son scope
  devient flou.
- **`mathieu-audit-` (nom de fichier sortie)** : garantit que le rapport produit
  suit la convention de nommage ulk. Un renommage silencieux casserait les
  scripts d'archivage.
- **`18-24 mois`** : l'horizon du mode roadmap est un invariant de conception.
  Un glissement vers "6-12 mois" ou "3 ans" changerait la nature du livrable.
- **Phase 0 obligatoire** : Mathieu scanne le contexte avant d'agir. Sans cette
  phase, il ne peut pas détecter le mode ni injecter le contexte projet.
- **`llm-integration` présent** : mode le plus spécialisé de Mathieu (audit + stack
  LLM open source). Sa disparition signalerait une amputation notable.

## Volume tableaux ≥ 40

Mathieu contient : table des 4 modes (entrée/sortie), 8 axes audit, matrice
handoffs, règles absolues, stack LLM par usage. 40 est un plancher prudent.
