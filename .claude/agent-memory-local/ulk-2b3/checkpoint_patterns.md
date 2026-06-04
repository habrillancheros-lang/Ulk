---
name: checkpoint-patterns
description: Statistiques de sessions 2b3 — issues récurrentes, taux de succès simplification
metadata:
  type: project
---

## checkpoint_patterns

- last_checkpoint: 2026-06-04T00:00:00Z
- recurring_issues:
  - hardcode_check_nocheck_syntax: 1 occurrence (session 2026-06-04) — `// nocheck` Go non reconnu, hook cherchait `# nocheck` uniquement. Fixé dans scripts/hooks/hardcode-check.sh commit 37eb117.
- simplification_history:
  - files_simplified: 0
  - rollbacks: 0
  - success_rate: n/a (première session)
- hook_bypass_notes:
  - Le hook hardcode-check scanne les fichiers staged depuis le filesystem (pas le staging area).
  - La table probeCLIs dans model.go contient des URLs d'install légitimes — annoter `// nocheck` quand elles bougent.
