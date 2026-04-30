#!/usr/bin/env bash
# upload-skills.sh — SKILL-MA-001
#
# Upload local ulk skills to the Anthropic Skills API (beta skills-2025-10-02).
# Discovers skills in ~/.claude/skills/ulk-*/, kepano-*/, figma-*/ directories.
# Captures skill_id + version in .ulk/managed-agents/skills.json.
#
# Usage:
#   framework/tools/upload-skills.sh              # Upload all discovered skills
#   framework/tools/upload-skills.sh --dry-run    # Show what would be uploaded
#   framework/tools/upload-skills.sh --skill <n>  # Upload one specific skill
#   framework/tools/upload-skills.sh --list       # List available skills

set -euo pipefail

# ─── Constants ────────────────────────────────────────────────────────────────

API_URL="https://api.anthropic.com/v1/skills"
BETA_HEADER="skills-2025-10-02"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SKILLS_JSON="$REPO_ROOT/.ulk/managed-agents/skills.json"

# Colour helpers (degrade gracefully if not a tty)
if [ -t 1 ]; then
  OK="\033[0;32m✓\033[0m"
  ERR="\033[0;31m✗\033[0m"
  WARN="\033[0;33m~\033[0m"
  DRY="\033[0;36m[dry]\033[0m"
  BOLD="\033[1m"
  NC="\033[0m"
else
  OK="✓"; ERR="✗"; WARN="~"; DRY="[dry]"; BOLD=""; NC=""
fi

# ─── Argument parsing ─────────────────────────────────────────────────────────

DRY_RUN=false
SKILL_FILTER=""
LIST_ONLY=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --dry-run)   DRY_RUN=true; shift ;;
    --skill)     SKILL_FILTER="${2:-}"; shift 2 ;;
    --list)      LIST_ONLY=true; shift ;;
    -h|--help)
      sed -n '2,14p' "$0" | sed 's/^# //'
      exit 0 ;;
    *)
      echo "Unknown option: $1" >&2
      exit 1 ;;
  esac
done

# ─── Prerequisites ────────────────────────────────────────────────────────────

# jq is required for JSON parsing
if ! command -v jq &>/dev/null; then
  echo -e "${ERR} jq is required but not found. Install: brew install jq (macOS) or apt install jq (Linux)." >&2
  exit 1
fi

# ANTHROPIC_API_KEY must be set (skip check for --list and --dry-run)
if [[ "$LIST_ONLY" == false && "$DRY_RUN" == false ]]; then
  if [[ -z "${ANTHROPIC_API_KEY:-}" ]]; then
    echo -e "${ERR} ANTHROPIC_API_KEY is not set. Export it before running this script." >&2
    exit 1
  fi
fi

# ─── Skill discovery ─────────────────────────────────────────────────────────

declare -a SKILL_DIRS=()

for pattern in \
  "$HOME/.claude/skills/ulk-"* \
  "$HOME/.claude/skills/kepano-"* \
  "$HOME/.claude/skills/figma-"*
do
  # glob may not match — skip non-directories
  [[ -d "$pattern" ]] || continue
  SKILL_DIRS+=("$pattern")
done

if [[ ${#SKILL_DIRS[@]} -eq 0 ]]; then
  echo -e "${WARN} No skill directories found in ~/.claude/skills/. Run ./install.sh first." >&2
  exit 0
fi

# ─── List mode ────────────────────────────────────────────────────────────────

if [[ "$LIST_ONLY" == true ]]; then
  echo -e "${BOLD}Available skills:${NC}"
  for skill_dir in "${SKILL_DIRS[@]}"; do
    skill_name="$(basename "$skill_dir")"
    if [[ -f "$skill_dir/SKILL.md" ]]; then
      echo "  $skill_name"
    else
      echo "  $skill_name  ${WARN} (no SKILL.md — will be skipped)"
    fi
  done
  echo ""
  echo "Total: ${#SKILL_DIRS[@]} directories"
  exit 0
fi

# ─── Load existing skills.json ────────────────────────────────────────────────

load_existing_skills() {
  if [[ -f "$SKILLS_JSON" ]]; then
    jq -r '.skills // {}' "$SKILLS_JSON"
  else
    echo '{}'
  fi
}

# ─── Upload a single skill ────────────────────────────────────────────────────

# Returns 0 on success, 1 on error.
# Outputs "skill_id version" on stdout on success.
upload_skill() {
  local skill_name="$1"
  local skill_file="$2"

  # Base64-encode the SKILL.md content
  local encoded
  encoded="$(base64 < "$skill_file")"

  # Build JSON body
  local body
  body="$(jq -n \
    --arg name "$skill_name" \
    --arg content "$encoded" \
    --arg version "1.0.0" \
    '{"name": $name, "content": $content, "version": $version}')"

  # POST to the API
  local response http_code
  response="$(curl -s -w "\n%{http_code}" \
    -X POST "$API_URL" \
    -H "x-api-key: $ANTHROPIC_API_KEY" \
    -H "anthropic-version: 2023-06-01" \
    -H "anthropic-beta: $BETA_HEADER" \
    -H "content-type: application/json" \
    -d "$body")"

  http_code="$(echo "$response" | tail -n1)"
  local body_response
  body_response="$(echo "$response" | sed '$d')"

  if [[ "$http_code" == "200" || "$http_code" == "201" ]]; then
    local skill_id version
    skill_id="$(echo "$body_response" | jq -r '.skill_id // .id // "unknown"')"
    version="$(echo "$body_response" | jq -r '.version // "1.0.0"')"
    echo "$skill_id $version"
    return 0
  else
    echo "HTTP $http_code: $body_response" >&2
    return 1
  fi
}

# ─── Persist skills.json ──────────────────────────────────────────────────────

persist_skills() {
  local skills_object="$1"
  local timestamp
  timestamp="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"

  mkdir -p "$(dirname "$SKILLS_JSON")"

  jq -n \
    --arg ts "$timestamp" \
    --argjson skills "$skills_object" \
    '{"uploaded_at": $ts, "skills": $skills}' \
    > "$SKILLS_JSON"
}

# ─── Main loop ────────────────────────────────────────────────────────────────

echo ""
echo -e "${BOLD}ulk upload-skills${NC}  (beta: $BETA_HEADER)"
[[ "$DRY_RUN" == true ]] && echo -e "  mode: ${DRY} (no API calls)"
[[ -n "$SKILL_FILTER" ]] && echo -e "  filter: $SKILL_FILTER"
echo ""

# Start from existing skills
existing_json="$(load_existing_skills)"
skills_accumulated="$existing_json"

uploaded=0
skipped=0
errors=0

for skill_dir in "${SKILL_DIRS[@]}"; do
  skill_name="$(basename "$skill_dir")"
  skill_file="$skill_dir/SKILL.md"

  # Apply --skill filter
  if [[ -n "$SKILL_FILTER" && "$skill_name" != "$SKILL_FILTER" ]]; then
    continue
  fi

  # Skip if no SKILL.md
  if [[ ! -f "$skill_file" ]]; then
    echo -e "  ${WARN} $skill_name  (no SKILL.md — skipped)"
    ((skipped++)) || true
    continue
  fi

  if [[ "$DRY_RUN" == true ]]; then
    echo -e "  ${DRY} $skill_name  ($skill_file)"
    ((uploaded++)) || true
    continue
  fi

  # Upload
  result="$(upload_skill "$skill_name" "$skill_file" 2>/tmp/upload-skills-err-$$)" || {
    err_msg="$(cat /tmp/upload-skills-err-$$ 2>/dev/null || echo 'unknown error')"
    echo -e "  ${ERR} $skill_name  $err_msg"
    ((errors++)) || true
    rm -f /tmp/upload-skills-err-$$
    continue
  }
  rm -f /tmp/upload-skills-err-$$

  skill_id="$(echo "$result" | cut -d' ' -f1)"
  version="$(echo "$result" | cut -d' ' -f2)"

  echo -e "  ${OK} $skill_name  skill_id=$skill_id  version=$version"

  # Accumulate into skills object
  skills_accumulated="$(echo "$skills_accumulated" | jq \
    --arg name "$skill_name" \
    --arg sid "$skill_id" \
    --arg ver "$version" \
    '. + {($name): {"skill_id": $sid, "version": $ver}}')"

  ((uploaded++)) || true
done

# ─── Summary ──────────────────────────────────────────────────────────────────

echo ""
if [[ "$DRY_RUN" == true ]]; then
  echo -e "[dry-run] Would upload: $uploaded  Skipped: $skipped"
else
  echo "Uploaded: $uploaded  Skipped: $skipped  Errors: $errors"

  # Persist only if something was uploaded
  if [[ $uploaded -gt 0 ]]; then
    persist_skills "$skills_accumulated"
    echo -e "Saved: $SKILLS_JSON"
  fi

  if [[ $errors -gt 0 ]]; then
    echo -e "${WARN} $errors skill(s) failed — check output above." >&2
    exit 1
  fi
fi
