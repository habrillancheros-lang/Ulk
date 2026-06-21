#!/usr/bin/env bash
# workspace.sh — crée/résout le workspace de handoff sous-agent (hors .git/, self-ignoring).
# Imprime le chemin absolu du workspace. Idempotent.
# Voir framework/agents/_shared/subagent-handoff-protocol.md
set -euo pipefail

# Résolution worktree-safe (cf. worktree-protocol.md) : MAIN_REPO = racine du repo principal.
MAIN_REPO=$(cd "$(git rev-parse --git-common-dir 2>/dev/null)/.." && pwd) 2>/dev/null || MAIN_REPO=$(pwd)

WS="$MAIN_REPO/.ulk/handoff"
mkdir -p "$WS"

# Self-ignoring : le workspace n'apparaît jamais dans git status, même si .ulk/ n'est pas gitignoré.
[ -f "$WS/.gitignore" ] || printf '*\n' > "$WS/.gitignore"

printf '%s\n' "$WS"
