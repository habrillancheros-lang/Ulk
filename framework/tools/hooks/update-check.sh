#!/usr/bin/env bash
# update-check.sh — daily ulk update check (CLIs · skills · ulk binary)
#
# Spec  : framework/agents/_shared/update-check-protocol.md
# Caller: Bruce (25) Phase 0.6 — runs once at startup, the script self-gates to 1×/day.
#
# Subcommands :
#   tick     (default) print cached summary if already checked today, else run checks
#   status            print last check date + cached summary
#   force             run the checks now, ignoring the daily gate
#   reset             clear the daily stamp (next tick re-runs)
#
# Design rules :
#   - PROPOSE ONLY. This script never applies an update. It reports what is
#     available and prints the exact `ulk …` command to apply each one.
#   - Gated to once per calendar day via .claude/state/ulk-update-check.json.
#   - Pure shell, 0 Claude tokens. Degrades gracefully if `ulk` is absent or
#     the machine is offline (each check is wrapped and best-effort).

set -uo pipefail

PROJECT_ROOT="$(pwd)"
STATE_DIR="${PROJECT_ROOT}/.claude/state"
STATE_FILE="${STATE_DIR}/ulk-update-check.json"
SUMMARY_FILE="${STATE_DIR}/ulk-update-check.summary"

# Network calls get a hard ceiling so a daily check never stalls a session.
NET_TIMEOUT="${ULK_UPDATE_CHECK_TIMEOUT:-12}"

# CLIs declared `required` in framework/tools/cli-registry.json. Probed by
# presence only — per-tool version bumps belong to brew/npm/cargo, ulk reports
# what is missing and delegates the install to `ulk install-deps`.
REQUIRED_CLIS=(gh rtk curl.md mb shot-scraper obscura notesmd-cli pandoc)

mkdir -p "${STATE_DIR}" 2>/dev/null || true

today() { date -u +%Y-%m-%d; }

last_check_date() {
  [ -f "${STATE_FILE}" ] || { echo ""; return; }
  sed -n 's/.*"last_check_date"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "${STATE_FILE}" | head -1
}

stamp_today() {
  printf '{"last_check_date": "%s"}\n' "$(today)" > "${STATE_FILE}.tmp" && mv "${STATE_FILE}.tmp" "${STATE_FILE}"
}

# Run a command with a timeout when `timeout` is available, else plain.
run_to() {
  if command -v timeout >/dev/null 2>&1; then
    timeout "${NET_TIMEOUT}" "$@"
  else
    "$@"
  fi
}

run_checks() {
  local has_updates=0
  local lines=()

  if ! command -v ulk >/dev/null 2>&1; then
    printf '🔄 ulk — `ulk` introuvable sur le PATH, vérification ignorée.\n'
    return 0
  fi

  # 1. ulk binary (GitHub Releases) -------------------------------------------
  local self_out
  self_out="$(run_to ulk self-update --check 2>/dev/null || true)"
  if printf '%s' "${self_out}" | grep -q "Already at"; then
    lines+=("  ulk (binaire)   : ✅ à jour")
  elif printf '%s' "${self_out}" | grep -q "Latest version"; then
    local latest
    latest="$(printf '%s' "${self_out}" | sed -n 's/.*Latest version[^:]*:[[:space:]]*\(.*\)/\1/p' | head -1)"
    lines+=("  ulk (binaire)   : ⬆️  ${latest:-nouvelle version} disponible   → ulk self-update")
    has_updates=1
  else
    lines+=("  ulk (binaire)   : ⏭  non vérifiable (hors-ligne ?)")
  fi

  # 2. Agents + bundled skills (checksum diff vs installed) -------------------
  local upd_out
  upd_out="$(run_to ulk update --check 2>/dev/null || true)"
  if printf '%s' "${upd_out}" | grep -q "Déjà à jour"; then
    lines+=("  agents/skills   : ✅ à jour")
  elif printf '%s' "${upd_out}" | grep -qi "mise à jour\|bucket\|changé\|modifi"; then
    lines+=("  agents/skills   : ⬆️  mise à jour disponible   → ulk update")
    has_updates=1
  else
    lines+=("  agents/skills   : ⏭  non vérifiable")
  fi

  # 3. External skills (registry, npx skills add) -----------------------------
  local skl_out
  skl_out="$(run_to ulk skills update --dry-run 2>/dev/null || true)"
  if printf '%s' "${skl_out}" | grep -q "skills add"; then
    lines+=("  skills externes : ⬆️  mise à jour disponible   → ulk skills update")
    has_updates=1
  elif [ -n "${skl_out}" ]; then
    lines+=("  skills externes : ✅ à jour")
  else
    lines+=("  skills externes : ⏭  non vérifiable")
  fi

  # 4. Required CLIs (presence probe) -----------------------------------------
  local missing=()
  local c
  for c in "${REQUIRED_CLIS[@]}"; do
    command -v "${c}" >/dev/null 2>&1 || missing+=("${c}")
  done
  if [ "${#missing[@]}" -eq 0 ]; then
    lines+=("  CLIs requises   : ✅ toutes présentes")
  else
    lines+=("  CLIs requises   : ⚠️  ${#missing[@]} manquante(s) (${missing[*]})   → ulk install-deps --recommended")
    has_updates=1
  fi

  # Render -------------------------------------------------------------------
  if [ "${has_updates}" -eq 1 ]; then
    printf '🔄 ulk — mises à jour disponibles (%s)\n\n' "$(today)"
    printf '%s\n' "${lines[@]}"
    printf '\nRien n'\''est appliqué automatiquement — lance les commandes ci-dessus pour mettre à jour.\n'
  else
    printf '🔄 ulk — tout est à jour (vérifié %s)\n' "$(today)"
  fi
}

cmd_tick() {
  if [ "$(last_check_date)" = "$(today)" ]; then
    [ -f "${SUMMARY_FILE}" ] && cat "${SUMMARY_FILE}"
    return 0
  fi
  local summary
  summary="$(run_checks)"
  printf '%s\n' "${summary}" | tee "${SUMMARY_FILE}"
  stamp_today
}

cmd_force() {
  local summary
  summary="$(run_checks)"
  printf '%s\n' "${summary}" | tee "${SUMMARY_FILE}"
  stamp_today
}

cmd_status() {
  echo "ulk update-check — status"
  echo "  state file   : ${STATE_FILE}"
  echo "  last check   : $(last_check_date 2>/dev/null || echo '<never>')"
  echo "  today        : $(today)"
  echo ""
  if [ -f "${SUMMARY_FILE}" ]; then
    cat "${SUMMARY_FILE}"
  else
    echo "(aucun résumé en cache — lance: $0 force)"
  fi
}

cmd_reset() {
  rm -f "${STATE_FILE}" "${SUMMARY_FILE}"
  echo "ulk update-check — stamp effacé, le prochain tick relancera la vérification."
}

case "${1:-tick}" in
  tick)   cmd_tick ;;
  force)  cmd_force ;;
  status) cmd_status ;;
  reset)  cmd_reset ;;
  *) echo "Usage: $0 [tick|force|status|reset]" >&2; exit 64 ;;
esac
