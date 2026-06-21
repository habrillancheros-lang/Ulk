#!/usr/bin/env bash
# task-brief.sh <slug> — écrit un brief de tâche dans le workspace de handoff.
# Lit le contenu depuis stdin (ou un fichier passé en 2e arg). Imprime le chemin du brief.
# Le texte de tâche ne traverse jamais le contrôleur — le sous-agent lit le fichier.
# Voir framework/agents/_shared/subagent-handoff-protocol.md
set -euo pipefail

SLUG="${1:?usage: task-brief.sh <slug> [fichier]}"
SRC="${2:-/dev/stdin}"

WS=$(dirname "$0")/workspace.sh
WS=$(bash "$WS")

BRIEF="$WS/brief-$SLUG.md"
cat "$SRC" > "$BRIEF"

printf '%s\n' "$BRIEF"
