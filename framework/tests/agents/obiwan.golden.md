---
agent: obiwan
path: agents/orchestrators/61-obiwan.md
description: Régression structurelle du Chief Product Officer ulk (Obi-Wan)

expect_name: obiwan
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
  - "obiwan-audit-"
  - "18-24 mois"
  - "Chief Product Officer"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 40
---

# Justification — obiwan

## Pourquoi ces invariants

- **4 modes stricts (audit/advise/llm-integration/roadmap)** : le contrat du CPO.
  Chaque mode a une entrée et une sortie distinctes. En perdre un retire
  une posture entière au Chief Product Officer.
- **Références à Tony (50) et Stark (58)** : Obi-Wan se positionne explicitement
  comme complémentaire à l'ingénierie (Tony) et au design (Stark). Ces
  références définissent son territoire. Si elles disparaissent, son scope
  devient flou.
- **`obiwan-audit-` (nom de fichier sortie)** : garantit que le rapport produit
  suit la convention de nommage ulk après le renommage mathieu → obiwan. Un
  glissement silencieux casserait les scripts d'archivage.
- **`Chief Product Officer`** : le titre fusionné (stratège produit + mentor) est
  l'identité de l'agent. Un retour à "Senior Product Strategist" annulerait le
  repositionnement CPO.
- **`18-24 mois`** : l'horizon du mode roadmap est un invariant de conception.
  Un glissement vers "6-12 mois" ou "3 ans" changerait la nature du livrable.
- **Phase 0 obligatoire** : Obi-Wan scanne le contexte avant d'agir. Sans cette
  phase, il ne peut pas détecter le mode ni injecter le contexte projet.
- **`llm-integration` présent** : mode le plus spécialisé (audit + stack LLM open
  source). Sa disparition signalerait une amputation notable.

## Volume tableaux ≥ 40

Obi-Wan contient : table des 4 modes (entrée/sortie), table des métaphores,
8 axes audit, exemples advise, matrice cas d'usage LLM, stack LLM, 3 horizons
roadmap, matrice handoffs, règles absolues. 40 est un plancher prudent.
