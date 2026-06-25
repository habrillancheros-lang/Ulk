---
name: checkpoint-patterns
description: Statistiques de sessions 2b3 — issues récurrentes, taux de succès simplification
metadata:
  type: project
---

## checkpoint_patterns

- last_checkpoint: 2026-06-24T00:00:00Z
- recurring_issues:
  - hardcode_check_nocheck_syntax: 2 occurrences
    - session 2026-06-04 : `// nocheck` Go non reconnu, hook cherchait `# nocheck` uniquement. Fixé dans scripts/hooks/hardcode-check.sh commit 37eb117.
    - session 2026-06-24 : URLs légitimes dans generate-credits.cjs (`REPO_URL`, template GitHub) bloquées par hardcode-check. Annotation `// nocheck` ajoutée en ligne. Pattern récurrent — les constantes d'URL de dépôts tiers dans les générateurs de crédits déclenchent systématiquement le hook.
- simplification_history:
  - files_simplified: 0
  - rollbacks: 0
  - success_rate: n/a
- hook_bypass_notes:
  - Le hook hardcode-check scanne les fichiers staged depuis le filesystem (pas le staging area).
  - La table probeCLIs dans model.go contient des URLs d'install légitimes — annoter `// nocheck` quand elles bougent.
  - generate-credits.cjs : REPO_URL + template URL GitHub pour crédits = légitimes, annoter `// nocheck` à chaque refactoring de ce fichier.
- session_notes_2026_06_24:
  - Deux commits atomiques : chore(site) décommissionnement 90 fichiers + feat(codex) 11 agents TOML.
  - `site/.DS_Store` reste untracked non stagé — ignoré (.gitignore couvre les .DS_Store globalement).
  - registry.json + registry.md modifiés non stagés (unstaged worktree) — hors périmètre de cette session.
- last_checkpoint: 2026-06-25T00:00:00Z
- session_notes_2026_06_25:
  - Commit 3c663966 : bootstrap site vitrine Arcana (34 fichiers, 1464 insertions).
  - Scope = 100% untracked (aucun fichier tracked modifié) — DOC_MODE faru auto-détecté.
  - Bug copy corrigé : index.astro "un office, une compétence, un office" → "un pouvoir".
  - CARD.md spec-site-arcana : todo → wip (plugin hyperfocale non patché, prérequis bloquant).
  - Note structurelle : numérotation agents dans [sphere].astro (flatMap order) vs generate-content.mjs (registry.id order) — désynchronisation potentielle à corriger avant go-live.
  - set:html dans Icon.astro : dict statique, pas d'injection utilisateur — sécurisé.
  - console.log dans generate-content.mjs:92 — script CLI, non bloquant.
- last_checkpoint: 2026-06-25T16:10:00Z
- session_notes_2026_06_25b:
  - Commit dc8e13ff : conformité DS Arcana Accueil.dc.html (20 fichiers, 686 ins / 129 del).
  - Scope = 5 composants Astro modifiés + purge 9×-duotone.webp + ajout 4×-thumb.webp.
  - Audit Vinci complet : 3 critical / 8 high / 5 medium drifts — tous corrigés.
  - Hardcode-check hook passé proprement (0 données hardcodées).
  - Bruce Band restructuré en <a> wrapping — pattern correct pour lien interactif full-bleed avec border-radius.
