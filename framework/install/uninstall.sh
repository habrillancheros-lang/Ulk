# install/uninstall.sh — Uninstall command
# Sourced by install.sh — requires: CLAUDE_DIR, ULK_DIR, COMMANDS_DIR, AGENTS_DIR, SKILLS_DIR, OPT_DRY, run(), header()
# shellcheck shell=bash

cmd_uninstall() {
  header
  printf "  ${ARR} Removing ulk from ${D}%s${NC}\n\n" "$CLAUDE_DIR"

  local removed=0

  # Commands dir
  for target in "$ULK_DIR" "$COMMANDS_DIR/woodman" "$COMMANDS_DIR/wm"; do
    if [ -e "$target" ] || [ -L "$target" ]; then
      run rm -rf "$target"
      printf "  ${OK}  Removed  ${D}%s${NC}\n" "$target"
      removed=$((removed + 1))
    fi
  done

  # Subagents
  local n_agents=0
  for f in "$AGENTS_DIR"/ulk-*.md; do
    [ -f "$f" ] || continue
    run rm -f "$f"
    n_agents=$((n_agents + 1))
  done
  if [ $n_agents -gt 0 ]; then
    printf "  ${OK}  Removed  ${D}%s subagents from %s${NC}\n" "$n_agents" "$AGENTS_DIR"
    removed=$((removed + 1))
  fi

  # Skills
  local n_skills=0
  for d in "$SKILLS_DIR"/ulk-*/; do
    [ -d "$d" ] || continue
    run rm -rf "$d"
    n_skills=$((n_skills + 1))
  done
  if [ $n_skills -gt 0 ]; then
    printf "  ${OK}  Removed  ${D}%s skills from %s${NC}\n" "$n_skills" "$SKILLS_DIR"
    removed=$((removed + 1))
  fi

  # Swift skills (community)
  local n_swift=0
  for d in "$SKILLS_DIR"/swift-*/; do
    [ -d "$d" ] || continue
    run rm -rf "$d"
    n_swift=$((n_swift + 1))
  done
  if [ $n_swift -gt 0 ]; then
    printf "  ${OK}  Removed  ${D}%s Swift skills${NC}\n" "$n_swift"
    removed=$((removed + 1))
  fi

  # Flutter skills (community)
  local n_flutter=0
  for d in "$SKILLS_DIR"/flutter-*/; do
    [ -d "$d" ] || continue
    run rm -rf "$d"
    n_flutter=$((n_flutter + 1))
  done
  if [ $n_flutter -gt 0 ]; then
    printf "  ${OK}  Removed  ${D}%s Flutter skills${NC}\n" "$n_flutter"
    removed=$((removed + 1))
  fi

  # Figma skills (community, official Figma)
  local n_figma=0
  for d in "$SKILLS_DIR"/figma-*/; do
    [ -d "$d" ] || continue
    run rm -rf "$d"
    n_figma=$((n_figma + 1))
  done
  if [ $n_figma -gt 0 ]; then
    printf "  ${OK}  Removed  ${D}%s Figma skills${NC}\n" "$n_figma"
    removed=$((removed + 1))
  fi

  # Addy Osmani skills (community, optional)
  local n_addy=0
  for d in "$SKILLS_DIR"/addy-*/; do
    [ -d "$d" ] || continue
    run rm -rf "$d"
    n_addy=$((n_addy + 1))
  done
  if [ $n_addy -gt 0 ]; then
    printf "  ${OK}  Removed  ${D}%s Addy skills${NC}\n" "$n_addy"
    removed=$((removed + 1))
  fi

  # Nothing design skills (community, optional)
  local n_nothing=0
  for d in "$SKILLS_DIR"/nothing-*/; do
    [ -d "$d" ] || continue
    run rm -rf "$d"
    n_nothing=$((n_nothing + 1))
  done
  if [ $n_nothing -gt 0 ]; then
    printf "  ${OK}  Removed  ${D}%s Nothing design skills${NC}\n" "$n_nothing"
    removed=$((removed + 1))
  fi

  # Kepano/Obsidian skills (community, optional)
  local n_kepano=0
  for d in "$SKILLS_DIR"/kepano-*/; do
    [ -d "$d" ] || continue
    run rm -rf "$d"
    n_kepano=$((n_kepano + 1))
  done
  if [ $n_kepano -gt 0 ]; then
    printf "  ${OK}  Removed  ${D}%s Obsidian skills${NC}\n" "$n_kepano"
    removed=$((removed + 1))
  fi

  # A11y skills (community)
  local n_a11y=0
  for d in "$SKILLS_DIR"/a11y-*/; do
    [ -d "$d" ] || continue
    run rm -rf "$d"
    n_a11y=$((n_a11y + 1))
  done
  # Shared references/scripts installed by a11y skillset
  if [ -d "$SKILLS_DIR/references/raweb" ] || [ -d "$SKILLS_DIR/references/raam" ]; then
    run rm -rf "$SKILLS_DIR/references"
    n_a11y=$((n_a11y + 1))
  fi
  if [ -f "$SKILLS_DIR/scripts/raweb-lookup.sh" ] || [ -f "$SKILLS_DIR/scripts/raam-lookup.sh" ]; then
    run rm -rf "$SKILLS_DIR/scripts"
    n_a11y=$((n_a11y + 1))
  fi
  if [ $n_a11y -gt 0 ]; then
    printf "  ${OK}  Removed  ${D}a11y skills + references${NC}\n"
    removed=$((removed + 1))
  fi

  # Context audit skill (no prefix — installed as context-audit/)
  if [ -d "$SKILLS_DIR/context-audit" ]; then
    run rm -rf "$SKILLS_DIR/context-audit"
    printf "  ${OK}  Removed  ${D}context-audit skill${NC}\n"
    removed=$((removed + 1))
  fi

  # Hue meta design-system skill (no prefix — installed as hue/)
  if [ -d "$SKILLS_DIR/hue" ]; then
    run rm -rf "$SKILLS_DIR/hue"
    printf "  ${OK}  Removed  ${D}hue skill${NC}\n"
    removed=$((removed + 1))
  fi

  # Memory loop hooks
  if [ -f "$CLAUDE_DIR/hooks/memory-loop.json" ]; then
    run rm -f "$CLAUDE_DIR/hooks/memory-loop.json"
    printf "  ${OK}  Removed  ${D}memory-loop hooks${NC}\n"
    removed=$((removed + 1))
  fi

  # Agent Teams env flag in settings.local.json
  local settings="$CLAUDE_DIR/settings.local.json"
  if [ -f "$settings" ] && grep -q "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS" "$settings" 2>/dev/null; then
    if command -v python3 >/dev/null 2>&1; then
      run python3 - "$settings" <<'PY'
import json, sys, os
path = sys.argv[1]
data = json.load(open(path))
if "env" in data and "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS" in data["env"]:
    del data["env"]["CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS"]
    if not data["env"]:
        del data["env"]
    json.dump(data, open(path, "w"), indent=2)
PY
      printf "  ${OK}  Removed  ${D}Agent Teams flag from settings.local.json${NC}\n"
      removed=$((removed + 1))
    else
      printf "  ${WARN}  %-14s ${D}python3 required to clean settings.local.json${NC}\n" "Agent Teams"
    fi
  fi

  [ $removed -eq 0 ] && printf "  ${WARN}  Nothing found — ulk not installed.\n"

  [ "$OPT_DRY" = true ] && printf "\n  ${Y}${B}Dry-run — nothing was changed.${NC}\n"
  echo
}
