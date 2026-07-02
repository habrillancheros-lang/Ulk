#!/bin/sh
# review-gate.sh — ulk Stop hook: rappelle une passe review/simplify si du code
# a changé sans review récente. Non bloquant, 0 token Claude, pur POSIX sh.
# Installed to ~/.claude/hooks/review-gate.sh by install.sh --with-review-gate
#
# Détection : tout fichier versionné modifié SAUF la doc (*.md, docs/).
#             code, tests et config sont couverts (choix strict).
# Désamorçage :
#   1. .ulk/review-cleared frais (< 30 min) — posé par task-runner 3.1.6 / 2b3 4.5
#   2. trailer `review-overridden` dans le dernier commit
#   3. REVIEW_GATE_BYPASS=1 dans l'environnement
#
# See: framework/agents/_shared/review-gate-protocol.md
# Fail-safe: toute erreur → exit 0 silencieux.

set +e

# Bypass explicite
[ "${REVIEW_GATE_BYPASS:-0}" = "1" ] && exit 0

# Hors dépôt git → rien à surveiller
[ -d .git ] || exit 0

# Changements sur fichiers non-doc (exclut *.md et docs/)
CODE_CHANGES=$(git status --porcelain 2>/dev/null \
  | sed 's/^...//' \
  | sed 's/.* -> //' \
  | grep -vE '(\.md$)|(^docs/)' \
  | grep -cv '^$')
[ "${CODE_CHANGES:-0}" -eq 0 ] && exit 0

# Marqueur de review frais (TTL 30 min)
MARKER=".ulk/review-cleared"
if [ -f "$MARKER" ]; then
  MTIME=$(stat -f %m "$MARKER" 2>/dev/null || stat -c %Y "$MARKER" 2>/dev/null || echo 0)
  NOW=$(date +%s)
  AGE_MIN=$(( (NOW - MTIME) / 60 ))
  [ "$AGE_MIN" -le 30 ] && exit 0
fi

# Override motivé dans le dernier commit
git log -1 --format='%B' 2>/dev/null | grep -qi 'review-overridden' && exit 0

# Rappel non bloquant
printf '💡 Review gate : %s fichier(s) non-doc modifié(s) sans review récente.\n' "$CODE_CHANGES"
printf '   → /code-review (bugs) ou /simplify (qualité) sur le diff avant de committer.\n'
printf '   Revu : touch .ulk/review-cleared · Bypass : REVIEW_GATE_BYPASS=1\n'
exit 0
