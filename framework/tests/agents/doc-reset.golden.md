---
agent: doc-reset
path: agents/session/68-doc-reset.md
description: Régression structurelle de l'agent de remise en état documentaire

expect_name: doc-reset
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mode d'utilisation"
  - "Phase 0 : Détection du mode documentaire"
  - "Phase 1 : Vérification spec / backlog"
  - "Phase 2 : Vérification todo.md (mode obsidian / coexist)"
  - "Phase 3 : Vérification CLAUDE.md"
  - "Phase 4 : Détection des liens morts"
  - "Mode --fix — Corrections automatiques"
  - "Complémentarité"

required_patterns:
  - "faru"
  - "obsidian"
  - "CLAUDE.md"
  - "docs/backlog"
  - "--fix"
  - "DEAD_LINK"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
---

# Justification — doc-reset

## Pourquoi ces invariants

- **4 phases** (spec/backlog, todo, CLAUDE.md, liens morts) : chaque phase adresse
  un type distinct de pourriture documentaire. En supprimer une réduit la couverture
  sans signal visible.
- **Mode --fix** : distinction audit-only vs corrections automatiques — critique pour
  éviter les modifications non sollicitées.
- **Dual mode faru/obsidian** : le projet supporte les deux formats ; perdre l'un
  des deux branchs casse la moitié des projets.
- **Complémentarité** : la section qui distingue doc-reset de strange/shuri évite
  le mauvais routage depuis bruce.
