#!/usr/bin/env bash
# llm-local.sh — helpers partagés apfel + ollama gemma3:1b
# Protocole : framework/agents/_shared/local-llm-protocol.md
# Usage : source framework/tools/llm-local.sh

# ── Détection (appeler une seule fois par agent) ─────────────────────────────
llm_detect() {
  APFEL=$(apfel -q "ok" >/dev/null 2>&1 && echo "yes" || echo "no")
  OLLAMA=$(ollama list 2>/dev/null | grep -q "gemma3:1b" && echo "yes" || echo "no")
  export APFEL OLLAMA
}

# ── Fichier court (<200 lignes) — apfel prioritaire ──────────────────────────
# Usage: llm_file "$file" "prompt" → stdout
llm_file() {
  local file="$1" prompt="$2"
  if [ "$APFEL" = "yes" ] && [ "$(wc -l < "$file" 2>/dev/null || echo 999)" -lt 200 ]; then
    apfel -q -f "$file" "$prompt" 2>/dev/null
  elif [ "$OLLAMA" = "yes" ]; then
    head -200 "$file" | ollama run gemma3:1b "$prompt" 2>/dev/null
  fi
  # vide → fallback Claude
}

# ── Contexte long (diff, stdin) — ollama prioritaire ─────────────────────────
# Usage: llm_diff "prompt" → stdout
llm_diff() {
  local prompt="$1"
  if [ "$OLLAMA" = "yes" ]; then
    git diff HEAD | ollama run gemma3:1b "$prompt" 2>/dev/null
  elif [ "$APFEL" = "yes" ]; then
    apfel -q "$prompt: $(git diff --stat HEAD)" 2>/dev/null
  fi
  # vide → fallback Claude
}

# ── Commit message via LLM local ─────────────────────────────────────────────
# Usage: llm_commit_message → stdout (message conventionnel)
llm_commit_message() {
  if [ "$OLLAMA" = "yes" ]; then
    git diff HEAD | ollama run gemma3:1b \
      "write a conventional commit message (type(scope): description) for this diff. One line only, no quotes." \
      2>/dev/null
  elif [ "$APFEL" = "yes" ]; then
    apfel -q "conventional commit message (type(scope): description) for: $(git diff --stat HEAD). One line only." \
      2>/dev/null
  fi
  # vide → fallback Claude ou /commit plugin
}

# ── Classification erreur CI ──────────────────────────────────────────────────
# Usage: llm_classify_ci_error "$log_snippet" → Build|Tests|Lint|Deps|Config|Infra
llm_classify_ci_error() {
  local log="$1"
  if [ "$APFEL" = "yes" ] && [ "${#log}" -lt 4000 ]; then
    echo "$log" | apfel -q \
      "Classify this CI error as exactly one of: Build, Tests, Lint, Deps, Config, Infra. Reply with the word only." \
      2>/dev/null
  elif [ "$OLLAMA" = "yes" ]; then
    echo "$log" | ollama run gemma3:1b \
      "Classify this CI error as exactly one of: Build, Tests, Lint, Deps, Config, Infra. Reply with the word only." \
      2>/dev/null
  fi
  # vide → classification manuelle par patterns
}

# ── Extraction tags + effort depuis texte ────────────────────────────────────
# Usage: llm_extract_spec_meta "$text" → "tags: [a, b] effort: M"
llm_extract_spec_meta() {
  local text="$1"
  local prompt="From this spec description, extract:
1. tags: 2-4 lowercase kebab-case keywords (YAML list)
2. effort: one of XS S M L XL XXL
Reply in this exact format:
tags: [tag1, tag2]
effort: M"
  if [ "$APFEL" = "yes" ] && [ "${#text}" -lt 4000 ]; then
    echo "$text" | apfel -q "$prompt" 2>/dev/null
  elif [ "$OLLAMA" = "yes" ]; then
    echo "$text" | ollama run gemma3:1b "$prompt" 2>/dev/null
  fi
  # vide → valeurs par défaut dans l'agent
}
