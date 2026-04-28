---
agent: doc-mason
path: agents/docs/64-doc-mason.md
description: Régression structurelle de doc-mason

expect_name: doc-mason
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Trois modes"
  - "Phase 1 — Détection de l'environnement"
  - "Phase 2 — Audit"
  - "Phase 3 — Fix (mode `fix` uniquement)"
  - "Phase 4 — Deep (mode `deep` uniquement)"
  - "Phase 5 — Routage depuis Bruce / Godspeed 1.6"
  - "Anti-patterns"

required_patterns:
  - "doc-flow-protocol"
  - "context-manifest-protocol"
  - "auditor-base"
  - "docs/_attic/"
  - "AskUserQuestionTool"

forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"
  - "rm -rf"

min_table_rows: 2
---

# Justification — doc-mason

Agent docs/64 — remet en forme et en état la documentation projet. Trois modes (audit / fix / deep). Routé par Bruce après Godspeed phase 1.6 pour rattraper la doc des commits hors-ulk.

Invariants critiques :
- **Pas de suppression** : `forbidden_patterns: rm -rf` empêche l'apparition future de commandes destructives. Toute archive passe par `docs/_attic/`.
- **Confirmation deep mode** : la présence de `AskUserQuestionTool` dans le contenu garantit que le mode `deep` reste interactif (pas de fusion silencieuse).
- **Frontière respectée** : doc-mason ne touche pas `_memory/`, `_chronicle/`, `spec.md`, `todo.md`. La doc de l'agent l'explicite — la régression sera repérée par les anti-patterns documentés.
- **Manifest de contexte** : la référence à `context-manifest-protocol` dans le body doit rester présente (héritage ULK-CM1). Le champ `context_budget:` lui-même reste en frontmatter — non vérifié ici, mais documenté par le protocole partagé.
- **Hérite de auditor-base** : le mode `audit` produit un rapport scoré 0-100, conformément au protocole partagé.

Phase = `review, build` (multi-phase : audit → fix). Au-delà de 2 phases on bascule en `orchestrator`, ce qui n'est pas le cas ici car doc-mason a un scope précis.
