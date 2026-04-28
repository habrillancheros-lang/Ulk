---
agent: chronicler
path: agents/docs/63-chronicler.md
description: Régression structurelle de chronicler

expect_name: chronicler
expect_type: custom-command
expect_model: sonnet
expect_phase: ship

required_sections:
  - "Mission"
  - "Modes d'invocation"
  - "Phase 1 — Détection de l'environnement"
  - "Phase 2 — Digest (quand mode = digest)"
  - "Phase 3 — Sortie"
  - "Anti-patterns"

required_patterns:
  - "doc-flow-protocol"
  - "context-manifest-protocol"
  - "lovecraft"
  - "docs/_chronicle/"
  - "context_budget:"

forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"
  - "docs/_memory/<"
  - "docs/spec.md\""

min_table_rows: 2
---

# Justification — chronicler

Agent docs/63 — capture documentaire continue + compaction quotidienne en pages wiki Obsidian-compatibles.

Invariants critiques :
- **Frontière lovecraft** : chronicler ne doit JAMAIS écrire dans `docs/_memory/`. La régression "chronicler touche le vault" doit être détectée — d'où le `forbidden_patterns: docs/_memory/<` (les usages mention/référence textuelle restent autorisés, seule l'écriture est interdite et formellement absente du fichier).
- **Référence au protocole partagé** : si la référence à `doc-flow-protocol.md` disparaît, chronicler perd son cadrage.
- **Manifest de contexte** : `context_budget:` doit rester présent (héritage ULK-CM1).
- **Modes documentés** : digest, status, pause/resume, attach. Le golden teste la présence de la section "Modes d'invocation".

Phase = `ship` (archivage) avec multi-phase implicite via le rôle continu (capture pendant build/review, digest en ship).
