#!/usr/bin/env bash
# ulk statusline — cwd · modèle · ctx% · Kanban P0 · dernier commit
# Installé via : ./install.sh --with-statusline → ~/.claude/statusline-command.sh
# Entrée : JSON Claude Code sur stdin (workspace.current_dir, model, context_window)

input=$(cat)

cwd=$(printf '%s' "$input" | jq -r '.workspace.current_dir // .cwd // "?"')
model=$(printf '%s' "$input" | jq -r '.model.display_name // "?"')
used=$(printf '%s' "$input" | jq -r '.context_window.used_percentage // empty')

home="$HOME"
short_cwd="${cwd/#$home/~}"
short_model=$(printf '%s' "$model" | sed 's/^claude-//' | sed 's/-[0-9]*$//')

# ANSI colors
R=$'\033[0;31m' Y=$'\033[0;33m' G=$'\033[0;32m'
B=$'\033[1;34m' D=$'\033[0;90m' RST=$'\033[0m'

# Context % (green < 50 · orange 50-70 · red ≥ 70)
if [ -n "$used" ]; then
  used_int=$(printf "%.0f" "$used")
  if   [ "$used_int" -lt 50 ]; then ctx_seg="${G}ctx:${used_int}%${RST}"
  elif [ "$used_int" -lt 70 ]; then ctx_seg="${Y}ctx:${used_int}%${RST}"
  else                               ctx_seg="${R}ctx:${used_int}%${RST}"
  fi
else
  ctx_seg="${G}ctx:--${RST}"
fi

# ULK Kanban P0 (si docs/todo.md présent dans le cwd)
ulk_seg=""
if [ -f "$cwd/docs/todo.md" ]; then
  p0=$(awk '
    /^## Done/ { skip=1; next }
    /^## /     { skip=0 }
    !skip && /- \[ \]/ && /\[P0\]/ { count++ }
    END { print count+0 }
  ' "$cwd/docs/todo.md")
  if [ "$p0" -eq 0 ]; then
    ulk_seg="  ${G}ulk:✓${RST}"
  else
    ulk_seg="  ${Y}ulk:P0:${p0}${RST}"
  fi
fi

# Update badge (reads cache written by ulk dashboard / ulk update-check — no network call)
upd_seg=""
if [ -f "$HOME/.ulk-reports/update-cache.json" ] && command -v jq >/dev/null 2>&1; then
  has_ulk=$(jq -r '.ulk.has_update // false' "$HOME/.ulk-reports/update-cache.json" 2>/dev/null)
  if [ "$has_ulk" = "true" ]; then
    upd_seg="  ${Y}↑ulk${RST}"
  fi
fi

# Git last commit hash (7 chars)
git_seg=""
if command -v git >/dev/null 2>&1; then
  hash=$(git -C "$cwd" log --oneline -1 2>/dev/null | cut -c1-7)
  [ -n "$hash" ] && git_seg="  ${D}${hash}${RST}"
fi

printf "%s  %s  %s%s%s%s\n" \
  "${B}${short_cwd}${RST}" \
  "${Y}${short_model}${RST}" \
  "${ctx_seg}" \
  "${ulk_seg}" \
  "${upd_seg}" \
  "${git_seg}"
