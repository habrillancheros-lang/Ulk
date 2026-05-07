#!/usr/bin/env bash
# auto-dream.sh — trigger script for ulk Auto Dream memory consolidation cycle
#
# Spec : framework/agents/_shared/auto-dream-protocol.md
# Hook : .claude/hooks-examples/auto-dream.json (SessionStart)
#
# Subcommands :
#   tick          incrémente compteur sessions ; déclenche un cycle si conditions remplies
#   status        affiche l'état courant (last_run_at, sessions, conditions)
#   force         lance un cycle immédiat (ignore les conditions)
#   reset         remet le compteur à zéro (utile après un dream manuel)
#
# Conditions par défaut (alignées sur la spec Anthropic) :
#   AUTO_DREAM_MIN_HOURS=24    (≥ 24h depuis le dernier cycle)
#   AUTO_DREAM_MIN_SESSIONS=5  (≥ 5 sessions depuis le dernier cycle)
# Les deux conditions doivent être vraies.
#
# Garde-fous :
#   - lock file `.claude/state/auto-dream.lock` (concurrence multi-instances)
#   - exécution background (& disown) — ne bloque jamais la session
#   - sandbox d'écriture enforced côté agent (frontmatter permissions: scoped-write)

set -euo pipefail

# ----- Paths -----
PROJECT_ROOT="$(pwd)"
STATE_DIR="${PROJECT_ROOT}/.claude/state"
STATE_FILE="${STATE_DIR}/auto-dream.json"
LOCK_FILE="${STATE_DIR}/auto-dream.lock"
LOG_FILE="${PROJECT_ROOT}/.ulk-reports/auto-dream-trigger.log"

# ----- Config -----
MIN_HOURS="${AUTO_DREAM_MIN_HOURS:-24}"
MIN_SESSIONS="${AUTO_DREAM_MIN_SESSIONS:-5}"
LOCK_TTL_MIN=30   # forced-release after this many minutes (dead lock cleanup)

mkdir -p "${STATE_DIR}" "${PROJECT_ROOT}/.ulk-reports"

# ----- Helpers -----
now_iso() { date -u +%Y-%m-%dT%H:%M:%SZ; }
now_epoch() { date -u +%s; }

log() {
  printf '%s [auto-dream] %s\n' "$(now_iso)" "$*" >> "${LOG_FILE}" 2>/dev/null || true
}

# Read JSON state file (auto-init if missing). Stdout = full JSON.
read_state() {
  if [ ! -f "${STATE_FILE}" ]; then
    cat <<EOF
{"last_run_at": null, "sessions_since_last_dream": 0, "total_dreams": 0, "first_session_at": "$(now_iso)"}
EOF
    return
  fi
  cat "${STATE_FILE}"
}

# Write state via jq if available, else fallback to a small python helper, else error.
write_state() {
  local json="$1"
  printf '%s\n' "${json}" > "${STATE_FILE}.tmp"
  mv "${STATE_FILE}.tmp" "${STATE_FILE}"
}

json_get() {
  local key="$1" json="$2"
  if command -v jq >/dev/null 2>&1; then
    printf '%s' "${json}" | jq -r ".${key} // empty"
  else
    # Fallback regex parse (best-effort, expects flat JSON we control)
    printf '%s' "${json}" | sed -n "s/.*\"${key}\"[[:space:]]*:[[:space:]]*\"\\([^\"]*\\)\".*/\\1/p; s/.*\"${key}\"[[:space:]]*:[[:space:]]*\\([0-9][0-9]*\\).*/\\1/p" | head -1
  fi
}

iso_to_epoch() {
  local iso="$1"
  [ -z "${iso}" ] || [ "${iso}" = "null" ] && { echo "0"; return; }
  # GNU date (Linux) and BSD date (macOS) handle ISO 8601 with -d / -j -f
  if date --version >/dev/null 2>&1; then
    date -u -d "${iso}" +%s 2>/dev/null || echo 0
  else
    date -u -j -f "%Y-%m-%dT%H:%M:%SZ" "${iso}" +%s 2>/dev/null || echo 0
  fi
}

# ----- Lock management -----
acquire_lock() {
  # Returns 0 on success, 1 if held by another live process.

  # Dead-lock cleanup: if the lock file exists and is older than LOCK_TTL_MIN, remove it.
  if [ -f "${LOCK_FILE}" ]; then
    local lock_epoch lock_age_min
    if date --version >/dev/null 2>&1; then
      lock_epoch=$(stat -c %Y "${LOCK_FILE}" 2>/dev/null || echo 0)
    else
      lock_epoch=$(stat -f %m "${LOCK_FILE}" 2>/dev/null || echo 0)
    fi
    lock_age_min=$(( ($(now_epoch) - lock_epoch) / 60 ))
    if [ "${lock_age_min}" -gt "${LOCK_TTL_MIN}" ]; then
      log "stale lock detected (age ${lock_age_min}min) — releasing"
      rm -f "${LOCK_FILE}"
    fi
  fi

  # flock-based locking (preferred)
  if command -v flock >/dev/null 2>&1; then
    exec 9>"${LOCK_FILE}"
    if ! flock -n 9; then
      return 1
    fi
    printf 'pid=%s\nstarted_at=%s\n' "$$" "$(now_iso)" >&9
    return 0
  fi

  # Atomic mkdir fallback (POSIX-portable)
  if mkdir "${LOCK_FILE}.d" 2>/dev/null; then
    printf 'pid=%s\nstarted_at=%s\n' "$$" "$(now_iso)" > "${LOCK_FILE}"
    return 0
  fi
  return 1
}

release_lock() {
  rm -f "${LOCK_FILE}"
  rmdir "${LOCK_FILE}.d" 2>/dev/null || true
}

# ----- Conditions check -----
conditions_met() {
  local state hours_since sessions last_run last_run_epoch
  state=$(read_state)
  last_run=$(json_get last_run_at "${state}")
  sessions=$(json_get sessions_since_last_dream "${state}")
  sessions=${sessions:-0}

  # Never run yet → conditions met if at least MIN_SESSIONS observed
  if [ -z "${last_run}" ] || [ "${last_run}" = "null" ]; then
    [ "${sessions}" -ge "${MIN_SESSIONS}" ] && return 0
    return 1
  fi

  last_run_epoch=$(iso_to_epoch "${last_run}")
  hours_since=$(( ($(now_epoch) - last_run_epoch) / 3600 ))

  if [ "${hours_since}" -ge "${MIN_HOURS}" ] && [ "${sessions}" -ge "${MIN_SESSIONS}" ]; then
    return 0
  fi
  return 1
}

# ----- Increment session counter -----
increment_sessions() {
  local state sessions first_session new_state
  state=$(read_state)
  sessions=$(json_get sessions_since_last_dream "${state}")
  sessions=${sessions:-0}
  first_session=$(json_get first_session_at "${state}")
  [ -z "${first_session}" ] || [ "${first_session}" = "null" ] && first_session="$(now_iso)"
  local last_run total
  last_run=$(json_get last_run_at "${state}")
  total=$(json_get total_dreams "${state}")
  total=${total:-0}
  new_state=$(cat <<EOF
{"last_run_at": $( [ -z "${last_run}" ] || [ "${last_run}" = "null" ] && echo "null" || echo "\"${last_run}\""), "sessions_since_last_dream": $((sessions + 1)), "total_dreams": ${total}, "first_session_at": "${first_session}"}
EOF
)
  write_state "${new_state}"
}

# ----- Trigger background cycle -----
spawn_dream() {
  # Spawn `claude` headless in background. If `claude` CLI is missing,
  # write a hint file the user can pick up next session.

  if ! command -v claude >/dev/null 2>&1; then
    log "claude CLI not found — writing pending-trigger marker"
    printf '%s\n' "$(now_iso)" > "${STATE_DIR}/auto-dream.pending"
    return 0
  fi

  log "conditions met — spawning background dream cycle"
  (
    nohup claude --headless --no-interactive 'lovecraft memory dream' \
      >> "${LOG_FILE}" 2>&1 &
    disown 2>/dev/null || true
  ) &
}

# ----- Subcommands -----
cmd_tick() {
  # Always increment first.
  increment_sessions

  # Then attempt to acquire lock and check conditions.
  if ! acquire_lock; then
    log "lock held by another instance — skipping"
    exit 0
  fi
  trap release_lock EXIT

  if conditions_met; then
    spawn_dream
  fi
}

cmd_force() {
  if ! acquire_lock; then
    echo "🚨 auto-dream: lock held — another instance is running. Exit." >&2
    exit 1
  fi
  trap release_lock EXIT
  log "manual force trigger"
  spawn_dream
}

cmd_status() {
  local state last_run sessions total first hours_since
  state=$(read_state)
  last_run=$(json_get last_run_at "${state}")
  sessions=$(json_get sessions_since_last_dream "${state}")
  total=$(json_get total_dreams "${state}")
  first=$(json_get first_session_at "${state}")

  echo "ulk Auto Dream — status"
  echo "  state file       : ${STATE_FILE}"
  echo "  first session    : ${first:-<none>}"
  echo "  last dream cycle : ${last_run:-<never>}"
  echo "  sessions since   : ${sessions:-0}"
  echo "  total cycles     : ${total:-0}"
  echo "  thresholds       : ${MIN_HOURS}h / ${MIN_SESSIONS} sessions"

  if [ -n "${last_run}" ] && [ "${last_run}" != "null" ]; then
    hours_since=$(( ($(now_epoch) - $(iso_to_epoch "${last_run}")) / 3600 ))
    echo "  hours since last : ${hours_since}h"
  fi

  if conditions_met; then
    echo "  conditions       : ✅ MET (next session triggers a cycle)"
  else
    echo "  conditions       : ⏸ not yet"
  fi

  if [ -f "${LOCK_FILE}" ]; then
    echo "  lock             : 🔒 held"
  fi
}

cmd_reset() {
  # Reset counter (used by lovecraft mode=dream after a successful cycle)
  local state total first new_state
  state=$(read_state)
  total=$(json_get total_dreams "${state}")
  total=${total:-0}
  first=$(json_get first_session_at "${state}")
  [ -z "${first}" ] || [ "${first}" = "null" ] && first="$(now_iso)"
  new_state=$(cat <<EOF
{"last_run_at": "$(now_iso)", "sessions_since_last_dream": 0, "total_dreams": $((total + 1)), "first_session_at": "${first}"}
EOF
)
  write_state "${new_state}"
  log "state reset — cycle ${total} → $((total + 1)) recorded"
}

# ----- Entry point -----
case "${1:-tick}" in
  tick)   cmd_tick ;;
  force)  cmd_force ;;
  status) cmd_status ;;
  reset)  cmd_reset ;;
  *)
    echo "Usage: $0 [tick|force|status|reset]" >&2
    exit 64
    ;;
esac
