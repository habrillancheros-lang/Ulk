#!/usr/bin/env bash
# ULK-082 — compare installed community skills vs local sources
# Usage: ./tools/check-skills-update.sh [--missing-only]
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMMUNITY_DIR="$SCRIPT_DIR/../community-skills"
INSTALLED_DIR="$HOME/.claude/skills"
MISSING_ONLY="${1:-}"

ok=0; outdated=0; missing=0; unversioned=0

# Famille figma : pas de préfixe (figma-use → figma-use)
# Autres familles : préfixe famille (swift/swiftui-pro → swift-swiftui-pro)
installed_name() {
  local family="$1" skill="$2"
  case "$family" in
    figma) echo "$skill" ;;
    *)     echo "${family}-${skill}" ;;
  esac
}

check_skill() {
  local family="$1" skill_dir="$2"
  local skill_name installed_key skill_file installed_file
  skill_name=$(basename "$skill_dir")
  skill_file="$skill_dir/SKILL.md"
  [[ -f "$skill_file" ]] || return 0

  installed_key=$(installed_name "$family" "$skill_name")
  installed_file="$INSTALLED_DIR/$installed_key/SKILL.md"

  local source_ver installed_ver
  source_ver=$(grep '^source-version:' "$skill_file" 2>/dev/null | awk '{print $2}' || echo "")

  if [[ ! -f "$installed_file" ]]; then
    [[ -z "$MISSING_ONLY" || "$MISSING_ONLY" == "--missing-only" ]] && \
      echo "❌ $family/$skill_name (→ $installed_key) — non installée"
    ((missing++)) || true
    return
  fi

  installed_ver=$(grep '^source-version:' "$installed_file" 2>/dev/null | awk '{print $2}' || echo "")

  if [[ -z "$source_ver" || -z "$installed_ver" ]]; then
    ((unversioned++)) || true
    [[ -z "$MISSING_ONLY" ]] && echo "⚪ $family/$skill_name — non versionnée"
  elif [[ "$source_ver" == "$installed_ver" ]]; then
    ((ok++)) || true
    [[ -z "$MISSING_ONLY" ]] && echo "✅ $family/$skill_name — à jour ($source_ver)"
  else
    echo "⚠️  $family/$skill_name — mise à jour (installé: $installed_ver → source: $source_ver)"
    ((outdated++)) || true
  fi
}

echo "=== check-skills-update — community skills vs installées ==="
echo ""

for family in figma swift flutter a11y nothing kepano; do
  family_dir="$COMMUNITY_DIR/$family"
  [[ -d "$family_dir" ]] || continue
  for skill_dir in "$family_dir"/*/; do
    [[ -d "$skill_dir" ]] || continue
    check_skill "$family" "$skill_dir"
  done
done

# context-audit : SKILL.md à la racine (skill unique)
if [[ -f "$COMMUNITY_DIR/context-audit/SKILL.md" ]]; then
  source_ver=$(grep '^source-version:' "$COMMUNITY_DIR/context-audit/SKILL.md" 2>/dev/null | awk '{print $2}' || echo "")
  installed_f="$INSTALLED_DIR/context-audit/SKILL.md"
  if [[ ! -f "$installed_f" ]]; then
    echo "❌ context-audit — non installée"
    ((missing++)) || true
  else
    installed_ver=$(grep '^source-version:' "$installed_f" 2>/dev/null | awk '{print $2}' || echo "")
    if [[ -z "$source_ver" || -z "$installed_ver" ]]; then
      ((unversioned++)) || true
      [[ -z "$MISSING_ONLY" ]] && echo "⚪ context-audit — non versionnée"
    elif [[ "$source_ver" == "$installed_ver" ]]; then
      ((ok++)) || true
      [[ -z "$MISSING_ONLY" ]] && echo "✅ context-audit — à jour ($source_ver)"
    else
      echo "⚠️  context-audit — mise à jour (installé: $installed_ver → source: $source_ver)"
      ((outdated++)) || true
    fi
  fi
fi

echo ""
echo "─────────────────────────────────────────────────────"
printf "✅ À jour : %d  |  ⚠️  Outdated : %d  |  ⚪ Non versionnée : %d  |  ❌ Manquantes : %d\n" \
  "$ok" "$outdated" "$unversioned" "$missing"

[[ $outdated -gt 0 || $missing -gt 0 ]] && exit 1 || exit 0
