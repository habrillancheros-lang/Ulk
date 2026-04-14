#!/bin/bash
# ulk — Install / Uninstall / Check / Verify
#
# Usage: ./install.sh [OPTIONS]
#
# Options:
#   --with-vps          Include VPS agents
#   --with-teams        Enable Agent Teams (experimental)
#   --with-addy-skills  Install addyosmani community skills
#   --with-a11y-skills  Install Luxembourg accessibility skills (RAWeb/RAAM)
#   --with-nothing-design Install Nothing design system skill
#   --with-memory-loop  Install memory loop hooks
#   --dry-run           Simulate without making changes
#   --uninstall         Remove ulk installation
#   --check             Diagnose CLI tools and skills
#   --verify            Verify current installation
#   --no-color          Disable colors
#   -h, --help          Show this help

set -e

# ── Version ────────────────────────────────────────────────────────────────────

REPO="izo/ulk"

# ── Colors ─────────────────────────────────────────────────────────────────────

setup_colors() {
  if [ -n "${NO_COLOR+x}" ] || [ "${TERM:-}" = "dumb" ] || [ ! -t 1 ]; then
    G=""; Y=""; R=""; C=""; D=""; B=""; NC=""
  else
    G='\033[0;32m'; Y='\033[0;33m'; R='\033[0;31m'
    C='\033[0;36m'; D='\033[2m';    B='\033[1m'; NC='\033[0m'
  fi
  OK="${G}✓${NC}"; WARN="${Y}○${NC}"; ERR="${R}✗${NC}"; ARR="${D}→${NC}"
}

setup_colors

# ── Paths ──────────────────────────────────────────────────────────────────────

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Read version from package.json (single source of truth)
VERSION="$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$SCRIPT_DIR/package.json")"
[ -z "$VERSION" ] && VERSION="0.0.0"

CLAUDE_DIR="$HOME/.claude"
COMMANDS_DIR="$CLAUDE_DIR/commands"
AGENTS_DIR="$CLAUDE_DIR/agents"
SKILLS_DIR="$CLAUDE_DIR/skills"
ULK_DIR="$COMMANDS_DIR/ulk"

# ── Flags ──────────────────────────────────────────────────────────────────────

OPT_VPS=false
OPT_TEAMS=false
OPT_ADDY=false
OPT_A11Y=false
OPT_MEMORY=false
OPT_NOTHING=false
OPT_OBSIDIAN=false
OPT_FIGMA_MCP=false
OPT_DRY=false
OPT_NO_INTERACTIVE=false
OPT_WIZARD_DONE=false
MODE=install

while [ $# -gt 0 ]; do
  case "$1" in
    --with-vps)             OPT_VPS=true ;;
    --with-teams)           OPT_TEAMS=true ;;
    --with-addy-skills)     OPT_ADDY=true ;;
    --with-a11y-skills)     OPT_A11Y=true ;;
    --with-memory-loop)     OPT_MEMORY=true ;;
    --with-nothing-design)  OPT_NOTHING=true ;;
    --with-obsidian-skills) OPT_OBSIDIAN=true ;;
    --with-figma-mcp)       OPT_FIGMA_MCP=true ;;
    --dry-run)          OPT_DRY=true ;;
    --uninstall)        MODE=uninstall ;;
    --check)            MODE=check ;;
    --verify)           MODE=verify ;;
    --no-color)          export NO_COLOR=1; setup_colors ;;
    --no-interactive)    OPT_NO_INTERACTIVE=true ;;
    -h|--help)           MODE=help ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
  shift
done

# ── Helpers ────────────────────────────────────────────────────────────────────

# Print the ulk header
header() {
  echo
  printf "  ${C}${B}ulk${NC}  ${D}—  AI Development Toolkit${NC}\n"
  printf "  ${D}github.com/%s · v%s${NC}\n" "$REPO" "$VERSION"
  echo
}

# Wrap a command for dry-run mode
run() {
  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] %s${NC}\n" "$*" >&2
  else
    "$@"
  fi
}

# ── Help ───────────────────────────────────────────────────────────────────────

cmd_help() {
  header
  printf "  ${B}Usage:${NC} ./install.sh [OPTIONS]\n\n"
  printf "  ${B}Bundled by default:${NC}\n"
  printf "    Figma skills (7)  figma-use · figma-implement-design · figma-code-connect\n"
  printf "                      figma-generate-library · figma-generate-design\n"
  printf "                      figma-create-design-system-rules · figma-create-new-file\n"
  printf "    Swift skills (7)  SwiftUI Pro · SwiftData · Concurrency · Testing · A11y · Architecture · Security\n"
  printf "    Flutter skills (2) Flutter Tester · OWASP Mobile Security\n"
  echo
  printf "  ${B}Interactive wizard:${NC}\n"
  printf "    ${D}./install.sh${NC}  (no args, requires gum)  — scan env + select modules + confirm\n"
  printf "    Install gum: ${D}brew install gum${NC}  or  ${D}go install github.com/charmbracelet/gum@latest${NC}\n"
  echo
  printf "  ${B}Install options:${NC}\n"
  printf "    ${C}--with-vps${NC}              Include VPS agents\n"
  printf "    ${C}--with-teams${NC}            Enable Agent Teams (experimental)\n"
  printf "    ${C}--with-figma-mcp${NC}        Configure Figma MCP server (claude mcp add)\n"
  printf "    ${C}--with-addy-skills${NC}       Install addyosmani community skills\n"
  printf "    ${C}--with-a11y-skills${NC}       Install accessibility skills (RAWeb/RAAM)\n"
  printf "    ${C}--with-nothing-design${NC}    Install Nothing design system skill\n"
  printf "    ${C}--with-obsidian-skills${NC}   Install kepano Obsidian skills\n"
  printf "    ${C}--with-memory-loop${NC}       Install memory loop hooks\n"
  printf "    ${C}--no-interactive${NC}         Force non-interactive mode (skip wizard)\n"
  printf "    ${C}--dry-run${NC}               Simulate without making changes\n"
  echo
  printf "  ${B}Official plugins (recommend installing via marketplace):${NC}\n"
  printf "    feature-dev · code-simplifier · commit-commands · pr-review-toolkit\n"
  printf "    frontend-design · claude-md-management · claude-code-setup\n"
  echo
  printf "  ${B}Commands:${NC}\n"
  printf "    ${C}--uninstall${NC}             Remove ulk installation\n"
  printf "    ${C}--check${NC}                 Diagnose CLI tools and skills\n"
  printf "    ${C}--verify${NC}                Verify current installation\n"
  printf "    ${C}--no-color${NC}              Disable colors\n"
  printf "    ${C}-h, --help${NC}              Show this help\n"
  echo
  printf "  ${B}Examples:${NC}\n"
  printf "    ${D}./install.sh${NC}                          # Wizard interactif (si gum installé)\n"
  printf "    ${D}./install.sh --no-interactive${NC}         # Install direct sans wizard\n"
  printf "    ${D}./install.sh --with-teams --with-vps${NC}  # With VPS + Agent Teams\n"
  printf "    ${D}./install.sh --check${NC}                  # Diagnose tools\n"
  printf "    ${D}./install.sh --verify${NC}                 # Verify install\n"
  printf "    ${D}./install.sh --uninstall${NC}              # Remove\n"
  echo
  printf "  Update: ${D}git pull && ./install.sh${NC}\n"
  echo
}

# ── Interactive Wizard (requires gum) ─────────────────────────────────────────

_gum_ok() {
  command -v gum >/dev/null 2>&1 && [ -t 1 ]
}

_should_wizard() {
  [ "$MODE" = "install" ] && \
  [ "$OPT_NO_INTERACTIVE" = false ] && \
  [ "$OPT_VPS" = false ] && \
  [ "$OPT_TEAMS" = false ] && \
  [ "$OPT_ADDY" = false ] && \
  [ "$OPT_A11Y" = false ] && \
  [ "$OPT_MEMORY" = false ] && \
  [ "$OPT_OBSIDIAN" = false ] && \
  [ "$OPT_FIGMA_MCP" = false ] && \
  [ -t 0 ] && [ -t 1 ] && \
  _gum_ok
}

cmd_wizard() {

  # ── Header ──────────────────────────────────────────────────────────────────
  echo
  gum style \
    --border rounded \
    --border-foreground 6 \
    --padding "0 3" \
    --bold \
    "ulk  —  AI Development Toolkit" \
    "v${VERSION}  ·  github.com/${REPO}"
  echo

  # ── Step 1 : Environment ─────────────────────────────────────────────────────
  gum style --bold --foreground 6 "  1 / 3  —  Environment"
  echo

  local node_v claude_v gh_v py_v figma_configured ulk_v
  node_v="$(node --version 2>/dev/null || true)"
  claude_v="$(claude --version 2>/dev/null | awk 'NR==1 {print $NF}' || true)"
  gh_v="$(gh --version 2>/dev/null | awk 'NR==1 {print $3}' || true)"
  py_v="$(python3 --version 2>/dev/null | awk '{print $2}' || true)"
  figma_configured=false
  command -v claude >/dev/null 2>&1 && \
    claude mcp list 2>/dev/null | grep -q "figma" && \
    figma_configured=true
  ulk_v="$(cat "$ULK_DIR/.version" 2>/dev/null || true)"

  _ev() {
    local lbl="$1" val="$2" opt="${3:-}"
    if [ -n "$val" ]; then
      printf "  ${OK}  %-14s ${D}%s${NC}\n" "$lbl" "$val"
    elif [ "$opt" = "opt" ]; then
      printf "  ${D}     %-14s not installed${NC}\n" "$lbl"
    else
      printf "  ${WARN}  %-14s ${D}not found${NC}\n" "$lbl"
    fi
  }

  _ev "Node.js"    "$node_v"
  _ev "Claude CLI" "$claude_v"
  _ev "gh CLI"     "$gh_v"  opt
  _ev "Python 3"   "$py_v"  opt
  if [ "$figma_configured" = true ]; then
    printf "  ${OK}  %-14s ${D}configured${NC}\n" "Figma MCP"
  else
    printf "  ${WARN}  %-14s ${D}not configured${NC}\n" "Figma MCP"
  fi
  if [ -n "$ulk_v" ]; then
    printf "  ${OK}  %-14s ${D}v%s → upgrade to v%s${NC}\n" "ulk" "$ulk_v" "$VERSION"
  else
    printf "  ${D}     %-14s first install${NC}\n" "ulk"
  fi
  echo

  # ── Step 2 : Module selection ─────────────────────────────────────────────────
  gum style --bold --foreground 6 "  2 / 3  —  Modules optionnels"
  printf "  ${D}Inclus par défaut : Figma (7) · Swift (7) · Flutter (2)${NC}\n"
  printf "  ${D}Espace pour sélectionner · Entrée pour confirmer${NC}\n\n"

  local figma_label="Figma MCP         Configurer le serveur MCP Figma"
  [ "$figma_configured" = true ] && figma_label="${figma_label} (déjà configuré)"

  local CHOICES
  CHOICES="$(gum choose --no-limit \
    --cursor.foreground 212 \
    --selected.foreground 212 \
    --height 9 \
    "VPS agents        Serveurs distants · déploiement · SSH" \
    "Agent Teams       Orchestration multi-agents (expérimental)" \
    "$figma_label" \
    "Memory loop       Hooks mémoire cross-session (Obsidian-compatible)" \
    "Addy skills       Web performance · Core Web Vitals · addyosmani" \
    "A11y skills       Accessibilité RAWeb/RAAM (Luxembourg)" \
    "Obsidian skills   Markdown + defuddle · kepano" 2>/dev/null)" || {
    printf "\n  ${WARN}  Annulé.\n\n"
    exit 0
  }

  echo "$CHOICES" | grep -q "^VPS"      && OPT_VPS=true
  echo "$CHOICES" | grep -q "^Agent"    && OPT_TEAMS=true
  echo "$CHOICES" | grep -q "^Figma"    && OPT_FIGMA_MCP=true
  echo "$CHOICES" | grep -q "^Memory"   && OPT_MEMORY=true
  echo "$CHOICES" | grep -q "^Addy"     && OPT_ADDY=true
  echo "$CHOICES" | grep -q "^A11y"     && OPT_A11Y=true
  echo "$CHOICES" | grep -q "^Obsidian" && OPT_OBSIDIAN=true

  echo

  # ── Résumé avant install ──────────────────────────────────────────────────────
  local skills_line="Skills    Figma(7) · Swift(7) · Flutter(2)"
  [ "$OPT_ADDY" = true ]     && skills_line="${skills_line} · Addy"
  [ "$OPT_A11Y" = true ]     && skills_line="${skills_line} · A11y"
  [ "$OPT_OBSIDIAN" = true ] && skills_line="${skills_line} · Obsidian"

  local opts_line=""
  [ "$OPT_VPS" = true ]       && opts_line="${opts_line} VPS"
  [ "$OPT_TEAMS" = true ]     && opts_line="${opts_line} Teams"
  [ "$OPT_FIGMA_MCP" = true ] && opts_line="${opts_line} FigmaMCP"
  [ "$OPT_MEMORY" = true ]    && opts_line="${opts_line} Memory"

  local summary="Agents    45+ commandes · 8 subagents
${skills_line}"
  [ -n "$opts_line" ] && summary="${summary}
Options  ${opts_line}"

  gum style \
    --border rounded \
    --border-foreground 8 \
    --padding "0 2" \
    --margin "0 1" \
    "$summary"
  echo

  # ── Confirm ───────────────────────────────────────────────────────────────────
  if ! gum confirm "  Lancer l'installation ?" --default=yes 2>/dev/null; then
    printf "\n  ${WARN}  Annulé.\n\n"
    exit 0
  fi

  echo
  printf "  ${D}────────────────────────────────────────────────${NC}\n"
  echo

  # ── Lancer l'install ──────────────────────────────────────────────────────────
  OPT_WIZARD_DONE=true
  cmd_install
}

# ── Install ────────────────────────────────────────────────────────────────────

cmd_install() {
  if [ "$OPT_WIZARD_DONE" = false ]; then
    # Non-interactive path: show classic header
    header
    # Hint about wizard if in a TTY but gum not installed
    if [ -t 1 ] && ! command -v gum >/dev/null 2>&1; then
      printf "  ${D}Tip: brew install gum  puis ./install.sh  pour le wizard interactif${NC}\n\n"
    fi
  else
    gum style --bold --foreground 6 "  3 / 3  —  Installation"
    echo
  fi
  printf "  ${ARR} Installing to ${D}%s/${NC}\n\n" "$ULK_DIR"

  local src="$SCRIPT_DIR/commands"

  # Regenerate commands/ from agents/ source of truth
  if command -v node >/dev/null 2>&1 && [ -f "$SCRIPT_DIR/cheatheet/generate-commands.cjs" ]; then
    if [ "$OPT_DRY" = true ]; then
      printf "  ${D}[dry-run] node cheatheet/generate-commands.cjs${NC}\n" >&2
    elif [ "$OPT_WIZARD_DONE" = true ] && _gum_ok; then
      gum spin --spinner dot --title "Compilation des agents…" -- \
        node "$SCRIPT_DIR/cheatheet/generate-commands.cjs" 2>/dev/null || true
    else
      node "$SCRIPT_DIR/cheatheet/generate-commands.cjs" > /dev/null 2>&1 || true
    fi
  fi

  if [ ! -d "$src" ]; then
    printf "  ${ERR}  commands/ not found in %s\n" "$SCRIPT_DIR" >&2
    printf "  ${D}  Run from the ulk repository root.${NC}\n" >&2
    exit 1
  fi

  # Create target dirs
  run mkdir -p "$COMMANDS_DIR" "$AGENTS_DIR" "$SKILLS_DIR"

  # Remove legacy dirs
  local legacy_n=0
  for legacy in "$COMMANDS_DIR/woodman" "$COMMANDS_DIR/wm" "$COMMANDS_DIR/ulk-old"; do
    if [ -e "$legacy" ] || [ -L "$legacy" ]; then
      run rm -rf "$legacy"
      legacy_n=$((legacy_n + 1))
    fi
  done

  # Commands
  run rm -rf "$ULK_DIR"
  run cp -r "$src" "$ULK_DIR"
  [ "$OPT_VPS" = false ] && [ -d "$ULK_DIR/vps" ] && run rm -rf "$ULK_DIR/vps"
  local n_cmds
  n_cmds=$(find "$src" -name "*.md" | wc -l | tr -d ' ')
  printf "  ${OK}  %-14s ${D}%s agents${NC}\n" "Commands" "$n_cmds"

  # Subagents
  local n_agents=0
  if [ -d "$SCRIPT_DIR/.claude/agents" ]; then
    for f in "$SCRIPT_DIR/.claude/agents"/*.md; do
      [ -f "$f" ] || continue
      local dest="$AGENTS_DIR/ulk-$(basename "$f")"
      { [ -e "$dest" ] || [ -L "$dest" ]; } && run rm -f "$dest"
      run cp "$f" "$dest"
      n_agents=$((n_agents + 1))
    done
  fi
  printf "  ${OK}  %-14s ${D}%s memory agents${NC}\n" "Subagents" "$n_agents"

  # Skills
  local n_skills=0
  if [ -d "$SCRIPT_DIR/skills" ]; then
    for skill_dir in "$SCRIPT_DIR/skills"/*/; do
      [ -f "${skill_dir}SKILL.md" ] || continue
      local name
      name="$(basename "$skill_dir")"
      run rm -rf "$SKILLS_DIR/ulk-$name"
      run cp -r "$skill_dir" "$SKILLS_DIR/ulk-$name"
      n_skills=$((n_skills + 1))
    done
  fi
  printf "  ${OK}  %-14s ${D}%s skills${NC}\n" "Skills" "$n_skills"

  # Addyosmani community skills
  if [ "$OPT_ADDY" = true ]; then
    local n_addy=0
    local addy_src="$SCRIPT_DIR/community-skills/addy"
    if [ -d "$addy_src" ]; then
      for skill_dir in "$addy_src"/*/; do
        [ -f "${skill_dir}SKILL.md" ] || continue
        local name
        name="$(basename "$skill_dir")"
        run rm -rf "$SKILLS_DIR/addy-$name"
        run cp -r "$skill_dir" "$SKILLS_DIR/addy-$name"
        n_addy=$((n_addy + 1))
      done
    fi
    printf "  ${OK}  %-14s ${D}%s skills${NC}\n" "Addy skills" "$n_addy"
  fi

  # Luxembourg accessibility skills (RAWeb / RAAM)
  # Source: geoffreycrofte/luxembourg-accessibility-skillset
  if [ "$OPT_A11Y" = true ]; then
    local n_a11y=0
    local a11y_src="$SCRIPT_DIR/community-skills/a11y"
    if [ -d "$a11y_src" ]; then
      # Install skill folders (prefixed a11y-)
      for skill_dir in "$a11y_src"/*/; do
        [ -f "${skill_dir}SKILL.md" ] || continue
        local name
        name="$(basename "$skill_dir")"
        run rm -rf "$SKILLS_DIR/a11y-$name"
        run cp -r "$skill_dir" "$SKILLS_DIR/a11y-$name"
        n_a11y=$((n_a11y + 1))
      done
      # Shared references + scripts (must be siblings for CLAUDE_SKILL_DIR/../ paths)
      if [ -d "$a11y_src/references" ]; then
        run rm -rf "$SKILLS_DIR/references"
        run cp -r "$a11y_src/references" "$SKILLS_DIR/references"
      fi
      if [ -d "$a11y_src/scripts" ]; then
        run rm -rf "$SKILLS_DIR/scripts"
        run cp -r "$a11y_src/scripts" "$SKILLS_DIR/scripts"
        run chmod +x "$SKILLS_DIR/scripts"/*.sh
      fi
    fi
    printf "  ${OK}  %-14s ${D}%s skills (RAWeb + RAAM)${NC}\n" "A11y skills" "$n_a11y"
  fi

  # Figma MCP skills (officiel Figma)
  # Source: community-skills/figma/ — vendored from github.com/figma/mcp-server-guide (Figma Terms)
  _install_figma_skills

  # Optional: configure Figma MCP server
  if [ "$OPT_FIGMA_MCP" = true ]; then
    _configure_figma_mcp
  fi

  # Swift/Apple developer skills (twostraws + dadederk + efremidze + ivan-magda)
  # Source: community-skills/swift/ — vendored from respective GitHub repos (MIT/Apache)
  _install_swift_skills

  # Flutter/Dart developer skills (Harishwarrior)
  # Source: community-skills/flutter/ — vendored from github.com/Harishwarrior/flutter-claude-skills (MIT)
  _install_flutter_skills

  # Kepano/Obsidian skills (obsidian-markdown + defuddle)
  # Source: community-skills/kepano/ — MIT licence, crédits Steph Ango (kepano)
  if [ "$OPT_OBSIDIAN" = true ]; then
    local n_obsidian=0
    local kepano_src="$SCRIPT_DIR/community-skills/kepano"
    if [ -d "$kepano_src" ]; then
      for skill_dir in "$kepano_src"/*/; do
        [ -f "${skill_dir}SKILL.md" ] || continue
        local name
        name="$(basename "$skill_dir")"
        run rm -rf "$SKILLS_DIR/kepano-$name"
        run cp -r "$skill_dir" "$SKILLS_DIR/kepano-$name"
        n_obsidian=$((n_obsidian + 1))
      done
    fi
    printf "  ${OK}  %-14s ${D}%s skills (obsidian-markdown + defuddle)${NC}\n" "Obsidian skills" "$n_obsidian"
  fi

  # Nothing design skill (dominikmartn)
  # Source: community-skills/nothing/ — vendored from github.com/dominikmartn/nothing-design-skill (MIT)
  if [ "$OPT_NOTHING" = true ]; then
    _install_nothing_skills
  fi

  # Agent Teams
  if [ "$OPT_TEAMS" = true ]; then
    _enable_teams
  fi

  # Memory loop hooks
  if [ "$OPT_MEMORY" = true ]; then
    _enable_memory_loop
  fi

  # Write version + source
  run sh -c "printf '%s' '$VERSION' > '$ULK_DIR/.version'"
  run sh -c "printf 'https://github.com/%s' '$REPO' > '$ULK_DIR/.source'"

  # Legacy cleanup note
  [ $legacy_n -gt 0 ] && printf "  ${OK}  %-14s ${D}%s legacy dirs removed${NC}\n" "Cleanup" "$legacy_n"

  # Options summary
  echo
  printf "  ${D}Options:${NC}\n"
  printf "  ${OK}  Figma skills   included (7 skills — figma-use · implement · code-connect…)\n"
  printf "  ${OK}  Swift skills   included (SwiftUI · SwiftData · Testing · A11y…)\n"
  printf "  ${OK}  Flutter skills included (Testing · OWASP Security)\n"
  if [ "$OPT_FIGMA_MCP" = true ]; then
    printf "  ${OK}  Figma MCP      configured (https://mcp.figma.com/mcp)\n"
  else
    printf "  ${WARN}  Figma MCP      ${D}not configured  (--with-figma-mcp to auto-configure)${NC}\n"
  fi
  if [ "$OPT_TEAMS" = true ]; then
    printf "  ${OK}  Agent Teams    activated\n"
  else
    printf "  ${WARN}  Agent Teams    ${D}not activated  (--with-teams)${NC}\n"
  fi
  if [ "$OPT_VPS" = true ]; then
    printf "  ${OK}  VPS agents     included\n"
  else
    printf "  ${WARN}  VPS agents     ${D}skipped  (--with-vps)${NC}\n"
  fi
  if [ "$OPT_A11Y" = true ]; then
    printf "  ${OK}  A11y skills    included (RAWeb + RAAM)\n"
  else
    printf "  ${WARN}  A11y skills    ${D}skipped  (--with-a11y-skills)${NC}\n"
  fi
  if [ "$OPT_NOTHING" = true ]; then
    printf "  ${OK}  Nothing design  included (nothing-design)\n"
  else
    printf "  ${WARN}  Nothing design  ${D}skipped  (--with-nothing-design)${NC}\n"
  fi
  if [ "$OPT_OBSIDIAN" = true ]; then
    printf "  ${OK}  Obsidian skills included (obsidian-markdown + defuddle)\n"
  else
    printf "  ${WARN}  Obsidian skills ${D}skipped  (--with-obsidian-skills)${NC}\n"
  fi
  if [ "$OPT_MEMORY" = true ]; then
    printf "  ${OK}  Memory loop    hooks installed\n"
  else
    printf "  ${WARN}  Memory loop    ${D}not activated  (--with-memory-loop)${NC}\n"
  fi

  if [ "$OPT_DRY" = true ]; then
    echo
    printf "  ${Y}${B}Dry-run — nothing was changed.${NC}\n"
  fi

  echo
  printf "  ${D}────────────────────────────────────────────────${NC}\n"
  echo
  printf "  ${G}${B}Installation complete${NC}  ${D}v%s${NC}\n" "$VERSION"
  echo
  printf "  Entry point  ${C}/ulk:bruce${NC}\n"
  printf "  Update       ${D}git pull && ./install.sh${NC}\n"
  printf "  Verify       ${D}./install.sh --verify${NC}\n"
  printf "  Uninstall    ${D}./install.sh --uninstall${NC}\n"
  echo
}

_install_figma_skills() {
  local n=0
  local figma_src="$SCRIPT_DIR/community-skills/figma"
  if [ ! -d "$figma_src" ]; then
    printf "  ${WARN}  %-14s ${D}community-skills/figma/ not found${NC}\n" "Figma skills"
    return
  fi
  for skill_dir in "$figma_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name
    name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/$name"
    n=$((n + 1))
  done
  printf "  ${OK}  %-14s ${D}%s skills (figma-use · implement · code-connect · generate-library · generate-design · ds-rules · new-file)${NC}\n" "Figma skills" "$n"
}

_configure_figma_mcp() {
  if ! command -v claude >/dev/null 2>&1; then
    printf "  ${WARN}  %-14s ${D}claude CLI not found — configure manually:${NC}\n" "Figma MCP"
    printf "  ${D}    claude mcp add --transport http figma https://mcp.figma.com/mcp${NC}\n"
    return
  fi
  # Check if already configured
  if claude mcp list 2>/dev/null | grep -q "figma"; then
    printf "  ${OK}  %-14s ${D}already configured${NC}\n" "Figma MCP"
    return
  fi
  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] claude mcp add --transport http figma https://mcp.figma.com/mcp${NC}\n" >&2
  else
    claude mcp add --transport http figma https://mcp.figma.com/mcp 2>/dev/null && \
      printf "  ${OK}  %-14s ${D}configured (https://mcp.figma.com/mcp)${NC}\n" "Figma MCP" || \
      printf "  ${WARN}  %-14s ${D}failed — run manually: claude mcp add --transport http figma https://mcp.figma.com/mcp${NC}\n" "Figma MCP"
  fi
}

_install_swift_skills() {
  local n=0
  local swift_src="$SCRIPT_DIR/community-skills/swift"
  if [ ! -d "$swift_src" ]; then
    printf "  ${WARN}  %-14s ${D}community-skills/swift/ not found${NC}\n" "Swift skills"
    return
  fi
  for skill_dir in "$swift_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name
    name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/swift-$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/swift-$name"
    n=$((n + 1))
  done
  printf "  ${OK}  %-14s ${D}%s skills (SwiftUI · SwiftData · Concurrency · Testing · A11y · Architecture · Security)${NC}\n" "Swift skills" "$n"
}

_install_flutter_skills() {
  local n=0
  local flutter_src="$SCRIPT_DIR/community-skills/flutter"
  if [ ! -d "$flutter_src" ]; then
    printf "  ${WARN}  %-14s ${D}community-skills/flutter/ not found${NC}\n" "Flutter skills"
    return
  fi
  for skill_dir in "$flutter_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name
    name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/flutter-$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/flutter-$name"
    n=$((n + 1))
  done
  printf "  ${OK}  %-14s ${D}%s skills (Testing · OWASP Security)${NC}\n" "Flutter skills" "$n"
}

_install_nothing_skills() {
  local n=0
  local nothing_src="$SCRIPT_DIR/community-skills/nothing"
  if [ ! -d "$nothing_src" ]; then
    printf "  ${WARN}  %-14s ${D}community-skills/nothing/ not found${NC}\n" "Nothing design"
    return
  fi
  for skill_dir in "$nothing_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name
    name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/nothing-$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/nothing-$name"
    n=$((n + 1))
  done
  printf "  ${OK}  %-14s ${D}%s skills (nothing-design)${NC}\n" "Nothing design" "$n"
}

_enable_teams() {
  local settings="$CLAUDE_DIR/settings.local.json"
  local key="CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS"
  if [ -f "$settings" ] && grep -q "$key" "$settings" 2>/dev/null; then
    printf "  ${OK}  %-14s ${D}already active${NC}\n" "Agent Teams"
    return
  fi
  if command -v python3 >/dev/null 2>&1; then
    run python3 - "$settings" "$key" <<'PY'
import json, sys, os
path, key = sys.argv[1], sys.argv[2]
data = json.load(open(path)) if os.path.exists(path) else {}
data.setdefault("env", {})[key] = "1"
json.dump(data, open(path, "w"), indent=2)
PY
    printf "  ${OK}  %-14s ${D}activated${NC}\n" "Agent Teams"
  else
    printf "  ${WARN}  %-14s ${D}python3 required to edit settings.local.json${NC}\n" "Agent Teams"
  fi
}

_enable_memory_loop() {
  local src="$SCRIPT_DIR/.claude/hooks-examples/memory-loop.json"
  local dst="$CLAUDE_DIR/hooks/memory-loop.json"
  if [ -f "$src" ]; then
    run mkdir -p "$CLAUDE_DIR/hooks"
    run cp "$src" "$dst"
    printf "  ${OK}  %-14s ${D}hooks installed (merge into settings.json manually)${NC}\n" "Memory loop"
  else
    printf "  ${WARN}  %-14s ${D}hooks-examples/memory-loop.json not found${NC}\n" "Memory loop"
  fi
}

# ── Uninstall ──────────────────────────────────────────────────────────────────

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

  [ $removed -eq 0 ] && printf "  ${WARN}  Nothing found — ulk not installed.\n"

  [ "$OPT_DRY" = true ] && printf "\n  ${Y}${B}Dry-run — nothing was changed.${NC}\n"
  echo
}

# ── Check ──────────────────────────────────────────────────────────────────────

cmd_check() {
  header
  printf "  ${C}${B}CLI Tools & Skills${NC}\n\n"

  local registry="$SCRIPT_DIR/tools/cli-registry.json"

  local check_script="$SCRIPT_DIR/tools/check-tools.py"
  if [ -f "$registry" ] && command -v python3 >/dev/null 2>&1 && [ -f "$check_script" ]; then
    python3 "$check_script" "$registry" ${NO_COLOR+--no-color}
  else
    # Minimal fallback without python3 or registry
    printf "  ${B}Key tools:${NC}\n"
    local ok=0 total=0
    for cmd in gh node python3 vercel docker go; do
      total=$((total + 1))
      if command -v "$cmd" >/dev/null 2>&1; then
        printf "  ${OK}  %s\n" "$cmd"
        ok=$((ok + 1))
      else
        printf "  ${WARN}  %s  ${D}not found${NC}\n" "$cmd"
      fi
    done
    echo
    printf "  %s/%s tools found\n" "$ok" "$total"
    [ ! -f "$registry" ] && printf "  ${D}(tools/cli-registry.json not found for full check)${NC}\n"
  fi

  # Skills
  echo
  printf "  ${C}${B}Installed skills:${NC}\n\n"
  local n=0
  for d in "$SKILLS_DIR"/ulk-*/ "$SKILLS_DIR"/addy-*/ "$SKILLS_DIR"/a11y-*/ "$SKILLS_DIR"/figma-*/ "$SKILLS_DIR"/kepano-*/ "$SKILLS_DIR"/nothing-*/ "$SKILLS_DIR"/swift-*/ "$SKILLS_DIR"/flutter-*/; do
    [ -d "$d" ] || continue
    printf "  ${OK}  %s\n" "$(basename "$d")"
    n=$((n + 1))
  done
  [ $n -eq 0 ] && printf "  ${WARN}  No ulk skills  ${D}(./install.sh to install)${NC}\n"
  echo
}

# ── Verify ─────────────────────────────────────────────────────────────────────

cmd_verify() {
  header
  printf "  ${C}${B}Verifying installation${NC}\n\n"

  local pass=0 fail=0

  _check() {
    local label="$1" ok="$2" detail="${3:-}"
    if [ "$ok" = true ]; then
      printf "  ${OK}  %-24s ${D}%s${NC}\n" "$label" "$detail"
      pass=$((pass + 1))
    else
      printf "  ${ERR}  %-24s ${D}%s${NC}\n" "$label" "${detail:-not found}"
      fail=$((fail + 1))
    fi
  }

  local n_agents n_skills installed_ver

  [ -d "$ULK_DIR" ] \
    && _check "Commands dir" true "$ULK_DIR" \
    || _check "Commands dir" false "$ULK_DIR"

  [ -f "$ULK_DIR/agents/bruce.md" ] \
    && _check "bruce.md" true \
    || _check "bruce.md" false

  [ -f "$ULK_DIR/agents/00-godspeed.md" ] \
    && _check "godspeed.md" true \
    || _check "godspeed.md" false

  n_agents=$(ls "$AGENTS_DIR"/ulk-*.md 2>/dev/null | wc -l | tr -d ' ')
  [ "$n_agents" -gt 0 ] \
    && _check "Subagents" true "$n_agents memory agents" \
    || _check "Subagents" false "none found"

  n_skills=$(ls -d "$SKILLS_DIR"/ulk-*/ 2>/dev/null | wc -l | tr -d ' ')
  [ "$n_skills" -gt 0 ] \
    && _check "Skills" true "$n_skills skills" \
    || _check "Skills" false "none found"

  installed_ver="unknown"
  [ -f "$ULK_DIR/.version" ] && installed_ver="$(cat "$ULK_DIR/.version")"
  [ "$installed_ver" != "unknown" ] \
    && _check "Version" true "v$installed_ver" \
    || _check "Version" false

  echo
  printf "  ${D}────────────────────────────────────────────────${NC}\n"
  echo
  if [ $fail -eq 0 ]; then
    printf "  ${G}${B}✓  Installation OK${NC}  ${D}(%s checks)${NC}\n" "$pass"
  else
    printf "  ${R}${B}✗  %s check(s) failed${NC}  ${D}(%s passed)${NC}\n" "$fail" "$pass"
    printf "  ${D}  Run ./install.sh to fix.${NC}\n"
  fi
  echo

  [ $fail -eq 0 ]
}

# ── Dispatch ───────────────────────────────────────────────────────────────────

case "$MODE" in
  install)
    if _should_wizard; then
      cmd_wizard
    else
      cmd_install
    fi
    ;;
  uninstall) cmd_uninstall ;;
  check)     cmd_check ;;
  verify)    cmd_verify ;;
  help)      cmd_help ;;
esac
