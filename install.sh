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

set -euo pipefail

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
OPT_STITCH_MCP=false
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
    --with-stitch-mcp)      OPT_STITCH_MCP=true ;;
    --dry-run)          OPT_DRY=true ;;
    --uninstall)        MODE=uninstall ;;
    --check)            MODE=check ;;
    --verify)           MODE=verify ;;
    --install-deps)
      MODE=install-deps
      if [ $# -gt 1 ] && [ "${2#-}" = "$2" ] && [ -d "$2" ]; then
        DEPS_DIR="$2"; shift
      else
        DEPS_DIR="$PWD"
      fi
      ;;
    --status)           MODE=status ;;
    --impact)           OPT_IMPACT=true ;;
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
  if _gum_ok; then
    local _l1 _l2 _l3 _l4 _l5 _l6 _logo _info
    _l1="$(gum style --bold --foreground "#FF5F87" "██╗   ██╗██╗     ██╗  ██╗")"
    _l2="$(gum style --bold --foreground "#E05FAF" "██║   ██║██║     ██║ ██╔╝")"
    _l3="$(gum style --bold --foreground "#AF5FFF" "██║   ██║██║     █████╔╝ ")"
    _l4="$(gum style --bold --foreground "#875FFF" "██║   ██║██║     ██╔═██╗ ")"
    _l5="$(gum style --bold --foreground "#5F87FF" "╚██████╔╝███████╗██║  ██╗")"
    _l6="$(gum style --bold --foreground "#5FAFFF" " ╚═════╝ ╚══════╝╚═╝  ╚═╝")"
    _logo="$(gum join --vertical "$_l1" "$_l2" "$_l3" "$_l4" "$_l5" "$_l6")"
    _info="$(gum style --padding "0 3" \
      "$(gum style --bold --foreground "#FFFDF5" "AI Development Toolkit")" \
      "" \
      "$(gum style --foreground "#AF5FFF" "v${VERSION}  ·  github.com/${REPO}")" \
      "$(gum style --foreground "#626880" "45+ agents  ·  skills  ·  orchestration")")"
    gum join --horizontal --align center "$_logo" "   " "$_info"
  else
    printf "  ${C}${B}██╗   ██╗██╗     ██╗  ██╗${NC}\n"
    printf "  ${C}${B}██║   ██║██║     ██║ ██╔╝${NC}\n"
    printf "  ${C}${B}██║   ██║██║     █████╔╝ ${NC}\n"
    printf "  ${C}${B}██║   ██║██║     ██╔═██╗ ${NC}\n"
    printf "  ${C}${B}╚██████╔╝███████╗██║  ██╗${NC}\n"
    printf "  ${C}${B} ╚═════╝ ╚══════╝╚═╝  ╚═╝${NC}\n"
    printf "\n  ${B}AI Development Toolkit${NC}  ${D}v%s  ·  github.com/%s${NC}\n" "$VERSION" "$REPO"
  fi
  echo
}

# Log a warning (visible but non-fatal)
warn() { printf "  ${WARN}  %s${NC}\n" "$*" >&2; }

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
  printf "    context-audit (1) /context-audit — health score 0-100 · MCP · CLAUDE.md · settings\n"
  echo
  printf "  ${B}Interactive wizard:${NC}\n"
  printf "    ${D}./install.sh${NC}  (no args, requires gum)  — scan env + select modules + confirm\n"
  printf "    Install gum: ${D}brew install gum${NC}  or  ${D}go install github.com/charmbracelet/gum@latest${NC}\n"
  echo
  printf "  ${B}Install options:${NC}\n"
  printf "    ${C}--with-vps${NC}              Include VPS agents\n"
  printf "    ${C}--with-teams${NC}            Enable Agent Teams (experimental)\n"
  printf "    ${C}--with-figma-mcp${NC}        Configure Figma MCP server (claude mcp add)\n"
  printf "    ${C}--with-stitch-mcp${NC}       Configure Stitch MCP server (cle API requise)\n"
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
  printf "    ${C}--install-deps${NC}          Install missing recommended CLIs (brew/npm)\n"
  printf "    ${C}--verify${NC}                Verify current installation\n"
  printf "    ${C}--no-color${NC}              Disable colors\n"
  printf "    ${C}-h, --help${NC}              Show this help\n"
  echo
  printf "  ${B}Examples:${NC}\n"
  printf "    ${D}./install.sh${NC}                          # Wizard interactif (si gum installé)\n"
  printf "    ${D}./install.sh --no-interactive${NC}         # Install direct sans wizard\n"
  printf "    ${D}./install.sh --with-teams --with-vps${NC}  # With VPS + Agent Teams\n"
  printf "    ${D}./install.sh --check${NC}                  # Diagnose tools\n"
  printf "    ${D}./install.sh --install-deps${NC}           # Install CLIs recommandés manquants\n"
  printf "    ${D}./install.sh --install-deps --dry-run${NC} # Aperçu sans modifier\n"
  printf "    ${D}./install.sh --check --impact${NC}         # Impact des CLIs manquants sur les agents\n"
  printf "    ${D}./install.sh --verify${NC}                 # Verify install\n"
  printf "    ${D}./install.sh --uninstall${NC}              # Remove\n"
  echo
  printf "  Update: ${D}git pull && ./install.sh${NC}\n"
  echo
}

# ── Interactive Wizard (requires gum) ─────────────────────────────────────────

_gum_ok() {
  command -v gum >/dev/null 2>&1 && { [ -t 1 ] || test -r /dev/tty; }
}

_has_explicit_opts() {
  [ "$OPT_VPS" = true ] || [ "$OPT_TEAMS" = true ] || [ "$OPT_ADDY" = true ] ||
  [ "$OPT_A11Y" = true ] || [ "$OPT_MEMORY" = true ] || [ "$OPT_OBSIDIAN" = true ] ||
  [ "$OPT_FIGMA_MCP" = true ] || [ "$OPT_NOTHING" = true ] || [ "$OPT_STITCH_MCP" = true ]
}

_should_wizard() {
  [ "$MODE" = "install" ] && \
  [ "$OPT_NO_INTERACTIVE" = false ] && \
  ! _has_explicit_opts && \
  [ -t 1 ] && \
  _gum_ok
}

_wizard_steps() {
  local current="$1" b1 b2 b3 label
  b1="$(gum style --foreground "#3D3D5C" "██████████")"
  b2="$(gum style --foreground "#3D3D5C" "██████████")"
  b3="$(gum style --foreground "#3D3D5C" "██████████")"
  [ "$current" -ge 1 ] && b1="$(gum style --foreground "#FF5F87" "██████████")"
  [ "$current" -ge 2 ] && b2="$(gum style --foreground "#AF5FFF" "██████████")"
  [ "$current" -ge 3 ] && b3="$(gum style --foreground "#5FAFFF" "██████████")"
  case "$current" in
    1) label="$(gum style --bold --foreground "#FF5F87" "   1 / 3  —  Environnement")" ;;
    2) label="$(gum style --bold --foreground "#AF5FFF" "   2 / 3  —  Modules")" ;;
    3) label="$(gum style --bold --foreground "#5FAFFF" "   3 / 3  —  Confirmation")" ;;
  esac
  gum join --horizontal "$b1" "$b2" "$b3" "$label"
  echo
}

cmd_wizard() {

  # ── Header / Logo ──────────────────────────────────────────────────────────
  echo
  local _wolf _logo _info
  _wolf="$(gum style --foreground "#FF5F87" --bold \
    "   /\ /\  " \
    "  ( ö ö ) " \
    "  =( Y )= " \
    "   )'--'( " \
    "  (  ulk )" \
    "   \_____/ ")"
  local _l1 _l2 _l3 _l4 _l5 _l6
  _l1="$(gum style --bold --foreground "#FF5F87" "██╗   ██╗██╗     ██╗  ██╗")"
  _l2="$(gum style --bold --foreground "#E05FAF" "██║   ██║██║     ██║ ██╔╝")"
  _l3="$(gum style --bold --foreground "#AF5FFF" "██║   ██║██║     █████╔╝ ")"
  _l4="$(gum style --bold --foreground "#875FFF" "██║   ██║██║     ██╔═██╗ ")"
  _l5="$(gum style --bold --foreground "#5F87FF" "╚██████╔╝███████╗██║  ██╗")"
  _l6="$(gum style --bold --foreground "#5FAFFF" " ╚═════╝ ╚══════╝╚═╝  ╚═╝")"
  _logo="$(gum join --vertical "$_l1" "$_l2" "$_l3" "$_l4" "$_l5" "$_l6")"
  _info="$(gum style --padding "1 3" \
    "$(gum style --bold --foreground "#FFFDF5" "AI Development Toolkit")" \
    "" \
    "$(gum style --foreground "#AF5FFF" "v${VERSION}  ·  github.com/${REPO}")" \
    "$(gum style --foreground "#626880" "45+ agents  ·  skills  ·  orchestration")" \
    "" \
    "$(gum style --italic --foreground "#626880" "Charmant, non ?")")"
  gum join --horizontal --align center "$_wolf" "   " "$_logo" "$_info"
  echo

  # ── Step 1 : Environment ─────────────────────────────────────────────────────
  _wizard_steps 1

  local node_v claude_v gh_v py_v figma_configured ulk_v
  local _env_cache
  _env_cache="$(mktemp)"

  gum spin --spinner pulse --title "$(gum style --foreground "#AF5FFF" "✦") Scan de l'environnement…" -- sh -c "
    printf 'node_v=%s\n' \"\$(node --version 2>/dev/null || true)\" > '$_env_cache'
    printf 'claude_v=%s\n' \"\$(claude --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)\" >> '$_env_cache'
    printf 'gh_v=%s\n' \"\$(gh --version 2>/dev/null | awk 'NR==1 {print \$3}' || true)\" >> '$_env_cache'
    printf 'py_v=%s\n' \"\$(python3 --version 2>/dev/null | awk '{print \$2}' || true)\" >> '$_env_cache'
    printf 'figma_configured=%s\n' \"\$(command -v claude >/dev/null 2>&1 && claude mcp list 2>/dev/null | grep -q figma && echo true || echo false)\" >> '$_env_cache'
  " || true

  # Read cached results (single execution, no double-run)
  node_v="$(sed -n 's/^node_v=//p' "$_env_cache")"
  claude_v="$(sed -n 's/^claude_v=//p' "$_env_cache")"
  gh_v="$(sed -n 's/^gh_v=//p' "$_env_cache")"
  py_v="$(sed -n 's/^py_v=//p' "$_env_cache")"
  figma_configured="$(sed -n 's/^figma_configured=//p' "$_env_cache")"
  [ -z "$figma_configured" ] && figma_configured=false
  rm -f "$_env_cache"
  ulk_v="$(cat "$ULK_DIR/.version" 2>/dev/null || true)"

  # Build environment table
  local _n_s _c_s _gh_s _py_s _fig_s _fig_v _ulk_s _ulk_v_line
  [ -n "$node_v" ]             && _n_s="✓"  || _n_s="✗"
  [ -n "$claude_v" ]           && _c_s="✓"  || _c_s="✗"
  [ -n "$gh_v" ]               && _gh_s="✓" || _gh_s="○"
  [ -n "$py_v" ]               && _py_s="✓" || _py_s="○"
  [ "$figma_configured" = true ] && { _fig_s="✓"; _fig_v="configuré"; } \
                                 || { _fig_s="○"; _fig_v="—  (→ option étape 2)"; }
  [ -n "$ulk_v" ]              && { _ulk_s="↑"; _ulk_v_line="v${ulk_v} → v${VERSION}"; } \
                                 || { _ulk_s="+"; _ulk_v_line="v${VERSION}  (première install)"; }

  local tbl
  tbl=" |Outil|Version|Usage"
  tbl="$tbl"$'\n'"${_n_s}|Node.js|${node_v:----}|compilation des agents  [requis]"
  tbl="$tbl"$'\n'"${_c_s}|Claude CLI|${claude_v:----}|point d'entrée ulk  [requis]"
  tbl="$tbl"$'\n'"${_gh_s}|gh CLI|${gh_v:----}|commandes GitHub (PR, issues)"
  tbl="$tbl"$'\n'"${_py_s}|Python 3|${py_v:----}|diagnostic --check"
  tbl="$tbl"$'\n'"${_fig_s}|Figma MCP|${_fig_v}|design → code"
  tbl="$tbl"$'\n'"${_ulk_s}|ulk|${_ulk_v_line}|"

  echo "$tbl" | gum table -p -s "|" \
    --border rounded \
    --border.foreground 8 \
    --header.foreground 6
  echo

  # ── Step 2 : Module selection ─────────────────────────────────────────────────
  _wizard_steps 2
  printf "  ${D}Inclus par défaut : Figma (7) · Swift (7) · Flutter (2) · context-audit${NC}\n\n"

  local figma_label="Figma MCP         Configurer le serveur MCP Figma"
  [ "$figma_configured" = true ] && figma_label="${figma_label} (déjà configuré)"

  local CHOICES
  CHOICES="$(gum choose --no-limit \
    --header "  ↑↓ naviguer   espace sélectionner   entrée confirmer" \
    --cursor.foreground 212 \
    --selected.foreground 212 \
    --height 10 \
    "VPS agents        Serveurs distants · déploiement · SSH" \
    "Agent Teams       Orchestration multi-agents (expérimental)" \
    "$figma_label" \
    "Stitch MCP        Design system AI Google (clé API requise)" \
    "Memory loop       Hooks mémoire cross-session (Obsidian-compatible)" \
    "Nothing design    Système de design minimaliste · dominikmartn" \
    "Addy skills       Web performance · Core Web Vitals · addyosmani" \
    "A11y skills       Accessibilité RAWeb/RAAM (Luxembourg)" \
    "Obsidian skills   Markdown + defuddle · kepano")" || {
    printf "\n  ${WARN}  Annulé.\n\n"
    exit 0
  }

  echo "$CHOICES" | grep -q "^VPS"            && OPT_VPS=true
  echo "$CHOICES" | grep -q "^Agent"          && OPT_TEAMS=true
  echo "$CHOICES" | grep -q "^Figma"          && OPT_FIGMA_MCP=true
  echo "$CHOICES" | grep -q "^Stitch"         && OPT_STITCH_MCP=true
  echo "$CHOICES" | grep -q "^Memory"         && OPT_MEMORY=true
  echo "$CHOICES" | grep -q "^Nothing design" && OPT_NOTHING=true
  echo "$CHOICES" | grep -q "^Addy"           && OPT_ADDY=true
  echo "$CHOICES" | grep -q "^A11y"           && OPT_A11Y=true
  echo "$CHOICES" | grep -q "^Obsidian"       && OPT_OBSIDIAN=true

  echo

  # ── Résumé avant install ──────────────────────────────────────────────────────
  _wizard_steps 3
  local skills_v="Figma(7) · Swift(7) · Flutter(2) · context-audit"
  [ "$OPT_ADDY" = true ]     && skills_v="${skills_v} · Addy"
  [ "$OPT_A11Y" = true ]     && skills_v="${skills_v} · A11y"
  [ "$OPT_OBSIDIAN" = true ] && skills_v="${skills_v} · Obsidian"
  [ "$OPT_NOTHING" = true ]  && skills_v="${skills_v} · Nothing"

  local opts_v="aucun"
  [ "$OPT_VPS" = true ]       && { [ "$opts_v" = "aucun" ] && opts_v="VPS"      || opts_v="${opts_v} · VPS"; }
  [ "$OPT_TEAMS" = true ]     && { [ "$opts_v" = "aucun" ] && opts_v="Teams"    || opts_v="${opts_v} · Teams"; }
  [ "$OPT_FIGMA_MCP" = true ]  && { [ "$opts_v" = "aucun" ] && opts_v="FigmaMCP"  || opts_v="${opts_v} · FigmaMCP"; }
  [ "$OPT_STITCH_MCP" = true ] && { [ "$opts_v" = "aucun" ] && opts_v="StitchMCP" || opts_v="${opts_v} · StitchMCP"; }
  [ "$OPT_MEMORY" = true ]    && { [ "$opts_v" = "aucun" ] && opts_v="Memory"   || opts_v="${opts_v} · Memory"; }

  local summary_tbl
  summary_tbl="Composant|Contenu"
  summary_tbl="$summary_tbl"$'\n'"Agents|45+ commandes · 8 subagents"
  summary_tbl="$summary_tbl"$'\n'"Skills|${skills_v}"
  summary_tbl="$summary_tbl"$'\n'"Modules optionnels|${opts_v}"

  echo "$summary_tbl" | gum table -p -s "|" \
    --border rounded \
    --border.foreground 8 \
    --header.foreground 6
  echo

  # ── Confirm ───────────────────────────────────────────────────────────────────
  if ! gum confirm "  Lancer l'installation ?" --default=yes; then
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

# ── Install step reporter ──────────────────────────────────────────────────────
_step_ok() {
  local label="$1" detail="${2:-}"
  if _gum_ok; then
    gum style \
      "  $(gum style --bold --foreground "#A9DC76" "✓")  $(gum style --bold --foreground "#FFFDF5" "$(printf "%-20s" "$label")")  $(gum style --foreground "#626880" "$detail")"
  else
    printf "  ${OK}  %-20s ${D}%s${NC}\n" "$label" "$detail"
  fi
}

_step_warn() {
  local label="$1" detail="${2:-}"
  if _gum_ok; then
    gum style \
      "  $(gum style --foreground "#FFB86C" "○")  $(gum style --foreground "#626880" "$(printf "%-20s" "$label")")  $(gum style --faint "$detail")"
  else
    printf "  ${WARN}  %-20s ${D}%s${NC}\n" "$label" "$detail"
  fi
}

# Print a styled section header
_section() {
  if _gum_ok; then
    echo
    gum style \
      --background "#313244" --foreground "#CDD6F4" \
      --bold --padding "0 2" --margin "0 2" \
      "  $*  "
    echo
  else
    printf "\n  ${B}%s${NC}\n\n" "$*"
  fi
}

# ── Install ────────────────────────────────────────────────────────────────────

cmd_install() {
  if [ "$OPT_WIZARD_DONE" = false ]; then
    header
    if [ -t 1 ] && ! command -v gum >/dev/null 2>&1; then
      printf "  ${D}Tip: brew install gum  pour l'expérience complète${NC}\n\n"
    fi
  else
    gum style \
      --bold --foreground 6 --margin "0 2" \
      "  3 / 3  —  Installation"
    echo
  fi

  if _gum_ok; then
    gum style --foreground 8 --margin "0 2" \
      "$(gum style --faint "→")  $(gum style --bold --foreground 6 "$ULK_DIR")"
    echo
  else
    printf "  ${ARR} Installing to ${D}%s/${NC}\n\n" "$ULK_DIR"
  fi

  local src="$SCRIPT_DIR/commands"

  # Regenerate commands/ from agents/ source of truth
  if command -v node >/dev/null 2>&1 && [ -f "$SCRIPT_DIR/cheatheet/generate-commands.cjs" ]; then
    if [ "$OPT_DRY" = true ]; then
      printf "  ${D}[dry-run] node cheatheet/generate-commands.cjs${NC}\n" >&2
    elif _gum_ok; then
      gum spin --spinner pulse --title "$(gum style --foreground "#FF5F87" "✦") Compilation des agents…" -- \
        node "$SCRIPT_DIR/cheatheet/generate-commands.cjs" || warn "Agent compilation failed (non-fatal)"
    else
      node "$SCRIPT_DIR/cheatheet/generate-commands.cjs" > /dev/null || warn "Agent compilation failed (non-fatal)"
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
  if _gum_ok; then
    echo
    gum style --bold --foreground 6 --margin "0 2" "  Composants"
    echo
  fi

  local n_cmds
  n_cmds=$(find "$src" -name "*.md" | wc -l | tr -d ' ')
  _step_ok "Agents" "${n_cmds} commandes"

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
  _step_ok "Subagents" "${n_agents} memory agents"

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
  _step_ok "Skills ulk" "${n_skills} skills"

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
    _step_ok "Addy skills" "${n_addy} skills"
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
    _step_ok "A11y skills" "${n_a11y} skills (RAWeb + RAAM)"
  fi

  # Context audit skill (Vesely/skills)
  # Source: community-skills/context-audit/ — health score + token-waste analysis for Claude Code setups
  _install_context_audit_skill

  # Figma MCP skills (officiel Figma)
  # Source: community-skills/figma/ — vendored from github.com/figma/mcp-server-guide (Figma Terms)
  _install_figma_skills

  # Optional: configure Figma MCP server
  if [ "$OPT_FIGMA_MCP" = true ]; then
    _configure_figma_mcp
  fi

  # Optional: configure Stitch MCP server (Google design AI)
  if [ "$OPT_STITCH_MCP" = true ]; then
    _configure_stitch_mcp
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
    _step_ok "Obsidian skills" "${n_obsidian} skills (obsidian-markdown + defuddle)"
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
  [ $legacy_n -gt 0 ] && _step_ok "Cleanup" "${legacy_n} legacy dirs removed"

  # ── Options summary ────────────────────────────────────────────────────────────
  echo
  if _gum_ok; then
    local tbl="  |Module|Info"
    tbl="$tbl"$'\n'"✓|Figma skills|7 skills — figma-use · implement · code-connect…"
    tbl="$tbl"$'\n'"✓|Swift skills|SwiftUI · SwiftData · Concurrency · Testing · A11y…"
    tbl="$tbl"$'\n'"✓|Flutter skills|Flutter Tester · OWASP Security"
    tbl="$tbl"$'\n'"✓|context-audit|/context-audit — health score 0-100"
    tbl="$tbl"$'\n'"$([ "$OPT_FIGMA_MCP" = true ]  && echo "✓|Figma MCP|configuré"   || echo "○|Figma MCP|--with-figma-mcp")"
    tbl="$tbl"$'\n'"$([ "$OPT_STITCH_MCP" = true ] && echo "✓|Stitch MCP|configuré"  || echo "○|Stitch MCP|--with-stitch-mcp")"
    tbl="$tbl"$'\n'"$([ "$OPT_VPS" = true ] && echo "✓|VPS agents|inclus" || echo "○|VPS agents|--with-vps")"
    tbl="$tbl"$'\n'"$([ "$OPT_TEAMS" = true ] && echo "✓|Agent Teams|activé" || echo "○|Agent Teams|--with-teams")"
    tbl="$tbl"$'\n'"$([ "$OPT_A11Y" = true ] && echo "✓|A11y skills|RAWeb + RAAM" || echo "○|A11y skills|--with-a11y-skills")"
    tbl="$tbl"$'\n'"$([ "$OPT_NOTHING" = true ] && echo "✓|Nothing design|inclus" || echo "○|Nothing design|--with-nothing-design")"
    tbl="$tbl"$'\n'"$([ "$OPT_OBSIDIAN" = true ] && echo "✓|Obsidian skills|obsidian-markdown + defuddle" || echo "○|Obsidian skills|--with-obsidian-skills")"
    tbl="$tbl"$'\n'"$([ "$OPT_MEMORY" = true ] && echo "✓|Memory loop|hooks installés" || echo "○|Memory loop|--with-memory-loop")"
    echo "$tbl" | gum table -p -s "|" \
      --border rounded \
      --border.foreground 8 \
      --header.foreground 6
  else
    printf "  ${D}Options:${NC}\n"
    printf "  ${OK}  Figma skills    7 skills — figma-use · implement · code-connect…\n"
    printf "  ${OK}  Swift skills    SwiftUI · SwiftData · Testing · A11y…\n"
    printf "  ${OK}  Flutter skills  Testing · OWASP Security\n"
    printf "  ${OK}  context-audit   /context-audit — health score 0-100\n"
    [ "$OPT_FIGMA_MCP" = true ] \
      && printf "  ${OK}  Figma MCP       configuré\n" \
      || printf "  ${WARN}  Figma MCP       ${D}--with-figma-mcp${NC}\n"
    [ "$OPT_STITCH_MCP" = true ] \
      && printf "  ${OK}  Stitch MCP      configuré\n" \
      || printf "  ${WARN}  Stitch MCP      ${D}--with-stitch-mcp${NC}\n"
    [ "$OPT_VPS" = true ]   && printf "  ${OK}  VPS agents      inclus\n"     || printf "  ${WARN}  VPS agents      ${D}--with-vps${NC}\n"
    [ "$OPT_TEAMS" = true ] && printf "  ${OK}  Agent Teams     activé\n"     || printf "  ${WARN}  Agent Teams     ${D}--with-teams${NC}\n"
    [ "$OPT_A11Y" = true ]  && printf "  ${OK}  A11y skills     RAWeb + RAAM\n" || printf "  ${WARN}  A11y skills     ${D}--with-a11y-skills${NC}\n"
    [ "$OPT_NOTHING" = true ] && printf "  ${OK}  Nothing design  inclus\n"   || printf "  ${WARN}  Nothing design  ${D}--with-nothing-design${NC}\n"
    [ "$OPT_OBSIDIAN" = true ] && printf "  ${OK}  Obsidian skills inclus\n"  || printf "  ${WARN}  Obsidian skills ${D}--with-obsidian-skills${NC}\n"
    [ "$OPT_MEMORY" = true ] && printf "  ${OK}  Memory loop     installé\n"  || printf "  ${WARN}  Memory loop     ${D}--with-memory-loop${NC}\n"
  fi

  if [ "$OPT_DRY" = true ]; then
    echo
    printf "  ${Y}${B}Dry-run — nothing was changed.${NC}\n"
    echo
    return
  fi

  # ── Success box ───────────────────────────────────────────────────────────────
  local n_total_skills
  n_total_skills=$(ls -d "$SKILLS_DIR"/*/ 2>/dev/null | wc -l | tr -d ' ')
  echo
  if _gum_ok; then
    local _mods=""
    [ "$OPT_FIGMA_MCP" = true ] && _mods="${_mods}$(gum style --foreground "#AF5FFF" "  ✦  Figma MCP")\n"
    [ "$OPT_TEAMS" = true ]     && _mods="${_mods}$(gum style --foreground "#AF5FFF" "  ✦  Agent Teams")\n"
    [ "$OPT_VPS" = true ]       && _mods="${_mods}$(gum style --foreground "#AF5FFF" "  ✦  VPS agents")\n"
    [ "$OPT_MEMORY" = true ]    && _mods="${_mods}$(gum style --foreground "#AF5FFF" "  ✦  Memory loop")\n"
    [ "$OPT_A11Y" = true ]      && _mods="${_mods}$(gum style --foreground "#AF5FFF" "  ✦  A11y skills")\n"
    [ "$OPT_NOTHING" = true ]   && _mods="${_mods}$(gum style --foreground "#AF5FFF" "  ✦  Nothing design")\n"
    [ "$OPT_OBSIDIAN" = true ]  && _mods="${_mods}$(gum style --foreground "#AF5FFF" "  ✦  Obsidian skills")\n"
    [ -z "$_mods" ] && _mods="$(gum style --faint --foreground "#626880" "  installation de base")\n"

    gum style \
      --border double \
      --border.foreground "#FF5F87" \
      --padding "1 5" \
      --margin "1 2" \
      --align center \
      "$(gum style --bold --foreground "#FF5F87" "✨  Vous êtes prêt  ✨")" \
      "$(gum style --foreground "#626880" "v${VERSION}  ·  $(date +%Y-%m-%d)")" \
      "" \
      "$(gum style --foreground "#FFFDF5" "$(printf "%-10s" "Agents")  $(gum style --foreground "#5FAFFF" "${n_cmds} commandes")  ·  $(gum style --foreground "#5FAFFF" "${n_agents} subagents")")" \
      "$(gum style --foreground "#FFFDF5" "$(printf "%-10s" "Skills")  $(gum style --foreground "#5FAFFF" "${n_total_skills} installées")")" \
      "" \
      "$(printf "%b" "$_mods")" \
      "" \
      "$(gum style --bold --foreground "#AF5FFF" "/ulk:bruce")$(gum style --foreground "#626880" "  —  commencez ici")" \
      "$(gum style --faint --foreground "#626880" "./install.sh --status  ·  git pull && ./install.sh")"
  else
    echo
    printf "  ${G}${B}✓  Vous êtes prêt${NC}  ${D}v%s${NC}\n\n" "$VERSION"
    printf "  Agents  : %s commandes · %s subagents\n" "$n_cmds" "$n_agents"
    printf "  Skills  : %s installées\n\n" "$n_total_skills"
    printf "  ${C}/ulk:bruce${NC}  —  commencez ici\n"
  fi
  echo

  # ── Post-install CLI hint ─────────────────────────────────────────────────────
  local registry="$SCRIPT_DIR/tools/cli-registry.json"
  local check_script="$SCRIPT_DIR/tools/check-tools.py"
  if [ -f "$registry" ] && command -v python3 >/dev/null 2>&1 && [ -f "$check_script" ]; then
    python3 "$check_script" "$registry" --missing-recommended ${NO_COLOR+--no-color} || true
    echo
  fi
}

_install_context_audit_skill() {
  local src="$SCRIPT_DIR/community-skills/context-audit"
  if [ ! -f "${src}/SKILL.md" ]; then
    printf "  ${WARN}  %-14s ${D}community-skills/context-audit/SKILL.md not found${NC}\n" "context-audit"
    return
  fi
  run rm -rf "$SKILLS_DIR/context-audit"
  run cp -r "$src" "$SKILLS_DIR/context-audit"
  _step_ok "context-audit" "/context-audit — token waste + health score"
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
  _step_ok "Figma skills" "${n} skills  figma-use · implement · code-connect · generate-library…"
}

_configure_stitch_mcp() {
  if ! command -v claude >/dev/null 2>&1; then
    _step_warn "Stitch MCP" "claude CLI absent — configurez manuellement"
    return
  fi
  if claude mcp list 2>/dev/null | grep -q "stitch"; then
    _step_ok "Stitch MCP" "déjà configuré"
    return
  fi
  local stitch_key=""
  if _gum_ok; then
    stitch_key="$(gum input --placeholder "Clé API Stitch (Settings → API Keys)" --prompt "  Stitch API Key › " 2>/dev/null || true)"
  else
    printf "  Stitch API Key (Settings → API Keys) : "
    read -r stitch_key
  fi
  if [ -z "$stitch_key" ]; then
    _step_warn "Stitch MCP" "clé API non fournie — configurez manuellement : claude mcp add stitch --transport http https://stitch.googleapis.com/mcp --header \"X-Goog-Api-Key: VOTRE_CLE\" -s user"
    return
  fi
  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] claude mcp add stitch --transport http https://stitch.googleapis.com/mcp --header X-Goog-Api-Key:*** -s user${NC}\n" >&2
  else
    claude mcp add stitch --transport http https://stitch.googleapis.com/mcp \
      --header "X-Goog-Api-Key: ${stitch_key}" -s user 2>/dev/null \
      && _step_ok "Stitch MCP" "configuré" \
      || _step_warn "Stitch MCP" "échec — claude mcp add stitch --transport http https://stitch.googleapis.com/mcp --header \"X-Goog-Api-Key: VOTRE_CLE\" -s user"
  fi
}

_configure_figma_mcp() {
  if ! command -v claude >/dev/null 2>&1; then
    _step_warn "Figma MCP" "claude CLI absent — configurez manuellement"
    return
  fi
  if claude mcp list 2>/dev/null | grep -q "figma"; then
    _step_ok "Figma MCP" "déjà configuré"
    return
  fi
  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] claude mcp add --transport http figma https://mcp.figma.com/mcp${NC}\n" >&2
  else
    claude mcp add --transport http figma https://mcp.figma.com/mcp 2>/dev/null \
      && _step_ok "Figma MCP" "configuré" \
      || _step_warn "Figma MCP" "échec — claude mcp add --transport http figma https://mcp.figma.com/mcp"
  fi
}

_install_swift_skills() {
  local n=0
  local swift_src="$SCRIPT_DIR/community-skills/swift"
  if [ ! -d "$swift_src" ]; then _step_warn "Swift skills" "community-skills/swift/ not found"; return; fi
  for skill_dir in "$swift_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name; name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/swift-$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/swift-$name"
    n=$((n + 1))
  done
  _step_ok "Swift skills" "${n} skills  SwiftUI · SwiftData · Concurrency · Testing · A11y…"
}

_install_flutter_skills() {
  local n=0
  local flutter_src="$SCRIPT_DIR/community-skills/flutter"
  if [ ! -d "$flutter_src" ]; then _step_warn "Flutter skills" "community-skills/flutter/ not found"; return; fi
  for skill_dir in "$flutter_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name; name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/flutter-$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/flutter-$name"
    n=$((n + 1))
  done
  _step_ok "Flutter skills" "${n} skills  Flutter Tester · OWASP Security"
}

_install_nothing_skills() {
  local n=0
  local nothing_src="$SCRIPT_DIR/community-skills/nothing"
  if [ ! -d "$nothing_src" ]; then _step_warn "Nothing design" "community-skills/nothing/ not found"; return
  fi
  for skill_dir in "$nothing_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name
    name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/nothing-$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/nothing-$name"
    n=$((n + 1))
  done
  _step_ok "Nothing design" "${n} skills"
}

_enable_teams() {
  local settings="$CLAUDE_DIR/settings.local.json"
  local key="CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS"
  if [ -f "$settings" ] && grep -q "$key" "$settings" 2>/dev/null; then
    _step_ok "Agent Teams" "déjà actif"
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
    _step_ok "Agent Teams" "activé"
  else
    _step_warn "Agent Teams" "python3 requis"
  fi
}

_enable_memory_loop() {
  local src="$SCRIPT_DIR/.claude/hooks-examples/memory-loop.json"
  local settings="$CLAUDE_DIR/settings.json"
  if [ ! -f "$src" ]; then
    _step_warn "Memory loop" "hooks-examples/memory-loop.json introuvable"
    return
  fi
  if command -v python3 >/dev/null 2>&1; then
    if [ "$OPT_DRY" = true ]; then
      printf "  ${D}[dry-run] merge memory-loop hooks into settings.json${NC}\n" >&2
    else
      python3 - "$src" "$settings" <<'PY'
import json, sys, os

hooks_path, settings_path = sys.argv[1], sys.argv[2]
hooks_data = json.load(open(hooks_path))
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}

existing_hooks = settings.get("hooks", {})
for event, handlers in hooks_data.items():
    if event not in existing_hooks:
        existing_hooks[event] = []
    # Avoid duplicates by checking matcher + command
    existing_matchers = {(h.get("matcher", ""), h.get("command", "")) for h in existing_hooks[event]}
    for h in handlers:
        key = (h.get("matcher", ""), h.get("command", ""))
        if key not in existing_matchers:
            existing_hooks[event].append(h)

settings["hooks"] = existing_hooks
json.dump(settings, open(settings_path, "w"), indent=2)
PY
      _step_ok "Memory loop" "hooks fusionnés dans settings.json"
    fi
  else
    run mkdir -p "$CLAUDE_DIR/hooks"
    run cp "$src" "$CLAUDE_DIR/hooks/memory-loop.json"
    _step_warn "Memory loop" "python3 absent — merge manuel requis dans ~/.claude/hooks/"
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

  # Context audit skill (no prefix — installed as context-audit/)
  if [ -d "$SKILLS_DIR/context-audit" ]; then
    run rm -rf "$SKILLS_DIR/context-audit"
    printf "  ${OK}  Removed  ${D}context-audit skill${NC}\n"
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

# ── Check ──────────────────────────────────────────────────────────────────────

cmd_check() {
  header
  printf "  ${C}${B}CLI Tools & Skills${NC}\n\n"

  local registry="$SCRIPT_DIR/tools/cli-registry.json"
  local check_script="$SCRIPT_DIR/tools/check-tools.py"

  if [ -f "$registry" ] && command -v python3 >/dev/null 2>&1 && [ -f "$check_script" ]; then
    # Mode --impact : rapport d'impact sur les agents
    if [ "${OPT_IMPACT:-false}" = true ]; then
      python3 "$check_script" --impact "$registry" ${NO_COLOR+--no-color}
      return
    fi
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

# ── Install Dependencies ───────────────────────────────────────────────────────

cmd_install_deps() {
  header
  local target_dir="${DEPS_DIR:-$PWD}"
  printf "  ${C}${B}Smart detection — CLIs recommandés pour ce projet${NC}\n"
  printf "  ${D}%s${NC}\n\n" "$target_dir"

  local registry="$SCRIPT_DIR/tools/cli-registry.json"
  local check_script="$SCRIPT_DIR/tools/check-tools.py"

  if [ ! -f "$registry" ]; then
    printf "  ${ERR}  registry introuvable : %s\n" "$registry" >&2; exit 1
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    printf "  ${ERR}  python3 requis pour --install-deps\n" >&2; exit 1
  fi

  # ── Phase 1 : Analyse des fichiers projet ─────────────────────────────────────
  python3 "$check_script" --analyze-deps "$target_dir" "$registry"

  # ── Phase 2 : Installer les CLIs manquants ? ──────────────────────────────────
  local missing_json
  missing_json="$(python3 "$check_script" --analyze-deps "$target_dir" "$registry" --json 2>/dev/null)"

  # Filter to missing only
  local missing_count
  missing_count="$(echo "$missing_json" | python3 -c "
import sys, json
data = json.load(sys.stdin)
print(len([t for t in data if not t['available']]))
" 2>/dev/null || echo "0")"

  if [ "$missing_count" = "0" ]; then
    printf "  ${G}${B}Tous les CLIs détectés sont déjà installés.${NC}\n\n"
    return
  fi

  # Ask confirmation (unless dry-run)
  local do_install=false
  if [ "$OPT_DRY" = true ]; then
    do_install=false
  elif _gum_ok; then
    gum confirm "  Installer les ${missing_count} CLI(s) manquants ?" --default=yes \
      && do_install=true || do_install=false
  else
    printf "  Installer les %s CLI(s) manquants ? [O/n] " "$missing_count"
    local ans; read -r ans
    [ "${ans:-O}" != "n" ] && [ "${ans:-O}" != "N" ] && do_install=true
  fi

  if [ "$do_install" = false ] && [ "$OPT_DRY" = false ]; then
    printf "\n  ${D}Annulé. Installez manuellement les CLIs listés ci-dessus.${NC}\n\n"
    return
  fi

  echo
  printf "  ${D}────────────────────────────────────────────────${NC}\n\n"

  # Detect OS
  local os_type="linux"
  [[ "$OSTYPE" == darwin* ]] && os_type="macos"

  local installed=0 skipped=0

  while IFS= read -r line; do
    local t_id t_name t_check t_inst_global t_inst_macos t_inst_note
    t_id="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('id',''))")"
    t_name="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('name',d.get('id','')))")"
    t_check="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('check',''))")"
    t_inst_global="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('install',{}).get('global',''))")"
    t_inst_macos="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('install',{}).get('macos',''))")"
    t_inst_note="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('install',{}).get('note',''))")"

    # Skip already available (sh -c : subshell isolation, fail-closed on commandes vides)
    [ -n "$t_check" ] && sh -c "$t_check" >/dev/null 2>&1 && continue

    # Pick install command
    local install_cmd=""
    [ "$os_type" = "macos" ] && install_cmd="$t_inst_macos"
    [ -z "$install_cmd" ] && install_cmd="$t_inst_global"

    if [ -z "$install_cmd" ]; then
      printf "  ${WARN}  %-28s ${D}install manuelle${NC}\n" "$t_name"
      [ -n "$t_inst_note" ] && printf "  ${D}       %s${NC}\n" "$t_inst_note"
      skipped=$((skipped + 1))
      continue
    fi

    if [ "$OPT_DRY" = true ]; then
      printf "  ${D}[dry-run]${NC}  %-24s  ${D}%s${NC}\n" "$t_name" "$install_cmd"
    else
      printf "  ${ARR}  %-28s ${D}%s${NC}\n" "$t_name" "$install_cmd"
      if sh -c "$install_cmd" >/dev/null 2>&1; then
        printf "  ${OK}  %-28s ${D}installé${NC}\n" "$t_name"
        installed=$((installed + 1))
      else
        printf "  ${ERR}  %-28s ${D}échec — lancez manuellement : %s${NC}\n" "$t_name" "$install_cmd"
      fi
    fi
  done < <(echo "$missing_json" | python3 -c "
import sys, json
data = json.load(sys.stdin)
for t in data:
    if not t['available']:
        print(json.dumps(t))
")

  echo
  printf "  ${D}────────────────────────────────────────────────${NC}\n\n"
  if [ "$OPT_DRY" = true ]; then
    printf "  ${Y}${B}Dry-run — rien n'a été modifié.${NC}\n"
  else
    printf "  ${G}${B}%s outil(s) installé(s)${NC}" "$installed"
    [ "$skipped" -gt 0 ] && printf "   ${Y}%s install(s) manuelle(s) requise(s)${NC}" "$skipped"
    echo
    printf "\n  ${D}→ ./install.sh --check  pour vérifier${NC}\n"
  fi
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
    && _check "Skills (ulk)" true "$n_skills skills" \
    || _check "Skills (ulk)" false "none found"

  # Community skills — count all families
  local n_community=0
  for d in "$SKILLS_DIR"/figma-*/ "$SKILLS_DIR"/swift-*/ "$SKILLS_DIR"/flutter-*/ "$SKILLS_DIR"/addy-*/ "$SKILLS_DIR"/a11y-*/ "$SKILLS_DIR"/kepano-*/ "$SKILLS_DIR"/nothing-*/; do
    [ -d "$d" ] && n_community=$((n_community + 1))
  done
  [ -d "$SKILLS_DIR/context-audit" ] && n_community=$((n_community + 1))
  [ "$n_community" -gt 0 ] \
    && _check "Skills (community)" true "$n_community skills" \
    || _check "Skills (community)" false "none found"

  installed_ver="unknown"
  [ -f "$ULK_DIR/.version" ] && installed_ver="$(cat "$ULK_DIR/.version")"
  [ "$installed_ver" != "unknown" ] \
    && _check "Version" true "v$installed_ver" \
    || _check "Version" false

  # Prerequisites
  command -v node >/dev/null 2>&1 \
    && _check "Node.js" true "$(node --version 2>/dev/null)" \
    || _check "Node.js" false "required for agent compilation"

  command -v claude >/dev/null 2>&1 \
    && _check "Claude CLI" true "$(claude --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)" \
    || _check "Claude CLI" false "required for ulk"

  echo
  if _gum_ok; then
    if [ $fail -eq 0 ]; then
      gum style \
        --border double \
        --border.foreground "#A9DC76" \
        --padding "1 5" \
        --margin "1 2" \
        --align center \
        "$(gum style --bold --foreground "#A9DC76" "✓  Tout est en ordre")" \
        "$(gum style --foreground "#626880" "${pass} vérifications passées")"
    else
      gum style \
        --border double \
        --border.foreground "#FF5F87" \
        --padding "1 5" \
        --margin "1 2" \
        --align center \
        "$(gum style --bold --foreground "#FF5F87" "✗  ${fail} problème(s) détecté(s)")" \
        "$(gum style --foreground "#626880" "${pass} passés  ·  ./install.sh pour corriger")"
    fi
  else
    printf "  ${D}────────────────────────────────────────────────${NC}\n"
    echo
    [ $fail -eq 0 ] \
      && printf "  ${G}${B}✓  Installation OK${NC}  ${D}(%s checks)${NC}\n" "$pass" \
      || { printf "  ${R}${B}✗  %s check(s) failed${NC}  ${D}(%s passed)${NC}\n" "$fail" "$pass"
           printf "  ${D}  Run ./install.sh to fix.${NC}\n"; }
  fi
  echo

  [ $fail -eq 0 ]
}

# ── Status ─────────────────────────────────────────────────────────────────────

cmd_status() {
  header

  # ── Gather data ───────────────────────────────────────────────────────────────
  local n_cmds=0 n_agents=0 n_skills_ulk=0 n_community=0 installed_ver="—"
  [ -d "$ULK_DIR" ] && n_cmds=$(find "$ULK_DIR" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
  n_agents=$(ls "$AGENTS_DIR"/ulk-*.md 2>/dev/null | wc -l | tr -d ' ')
  n_skills_ulk=$(ls -d "$SKILLS_DIR"/ulk-*/ 2>/dev/null | wc -l | tr -d ' ')
  for d in "$SKILLS_DIR"/figma-*/ "$SKILLS_DIR"/swift-*/ "$SKILLS_DIR"/flutter-*/ \
            "$SKILLS_DIR"/addy-*/ "$SKILLS_DIR"/a11y-*/ "$SKILLS_DIR"/kepano-*/ \
            "$SKILLS_DIR"/nothing-*/; do
    [ -d "$d" ] && n_community=$((n_community + 1))
  done
  [ -d "$SKILLS_DIR/context-audit" ] && n_community=$((n_community + 1))
  [ -f "$ULK_DIR/.version" ] && installed_ver="$(cat "$ULK_DIR/.version")"

  local n_total_skills=$((n_skills_ulk + n_community))

  # ── Installation table ────────────────────────────────────────────────────────
  if _gum_ok; then
    local tbl
    tbl="Composant|État|Détail"
    [ "$n_cmds" -gt 0 ] \
      && tbl="$tbl"$'\n'"✓|Agents|${n_cmds} commandes  ·  ${n_agents} subagents" \
      || tbl="$tbl"$'\n'"✗|Agents|non installé  →  ./install.sh"
    [ "$n_total_skills" -gt 0 ] \
      && tbl="$tbl"$'\n'"✓|Skills|${n_skills_ulk} ulk  ·  ${n_community} community" \
      || tbl="$tbl"$'\n'"✗|Skills|non installé  →  ./install.sh"
    [ "$installed_ver" != "—" ] \
      && tbl="$tbl"$'\n'"✓|Version|v${installed_ver}" \
      || tbl="$tbl"$'\n'"○|Version|inconnue"
    echo "$tbl" | gum table -p -s "|" \
      --border rounded \
      --border.foreground 8 \
      --header.foreground 6
  else
    printf "  ${B}Installation${NC}\n\n"
    printf "  ${OK}  %-12s  ${D}%s commandes · %s subagents${NC}\n" "Agents" "$n_cmds" "$n_agents"
    printf "  ${OK}  %-12s  ${D}%s ulk · %s community${NC}\n" "Skills" "$n_skills_ulk" "$n_community"
    printf "  ${OK}  %-12s  ${D}v%s${NC}\n" "Version" "$installed_ver"
  fi

  echo

  # ── CLIs recommandés manquants ────────────────────────────────────────────────
  local registry="$SCRIPT_DIR/tools/cli-registry.json"
  local check_script="$SCRIPT_DIR/tools/check-tools.py"
  if [ -f "$registry" ] && command -v python3 >/dev/null 2>&1 && [ -f "$check_script" ]; then
    printf "  ${C}${B}CLIs${NC}\n\n"
    python3 "$check_script" "$registry" --missing-recommended ${NO_COLOR+--no-color} || true
  fi
  echo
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
  uninstall)     cmd_uninstall ;;
  check)         cmd_check ;;
  verify)        cmd_verify ;;
  install-deps)  cmd_install_deps ;;
  status)        cmd_status ;;
  help)          cmd_help ;;
esac
