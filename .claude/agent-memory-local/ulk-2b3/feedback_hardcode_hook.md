---
name: hardcode-hook-nocheck-syntax
description: Le hook hardcode-check ne reconnaissait pas // nocheck (Go/JS) — seulement # nocheck
metadata:
  type: feedback
---

Le hook `scripts/hooks/hardcode-check.sh` utilisait la regex `#\s*(nocheck|hardcode-ok)` qui ne matche pas les commentaires Go (`// nocheck`). Toute URL dans un fichier Go stagé bloquait le commit même avec le pragma.

**Why:** Bug d'implémentation — le hook a été écrit pour Shell/Python/YAML (commentaires `#`) sans prévoir Go/JS/TS.

**How to apply:** Si le hook bloque sur un `// nocheck` dans un fichier Go ou JS, vérifier la regex du hook. Depuis commit 37eb117, le pattern est `(#|//)\s*(nocheck|hardcode-ok)` — les deux styles sont reconnus.

Fichiers concernés typiquement : `framework/cli/tui/dashboard/model.go` (table `probeCLIs` — URLs d'install légitimes).
