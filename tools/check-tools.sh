#!/bin/bash
# ulk - CLI Tools & Skills Diagnostic
#
# Usage:
#   ./tools/check-tools.sh           # Full diagnostic
#   ./tools/check-tools.sh --compact # Compact output (for install.sh)

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REGISTRY="$SCRIPT_DIR/cli-registry.json"

# Couleurs (same as install.sh)
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
RED='\033[0;31m'
CYAN='\033[0;36m'
DIM='\033[2m'
BOLD='\033[1m'
NC='\033[0m'

# Respect NO_COLOR (https://no-color.org), TERM=dumb, non-TTY, --no-color
_no_color=false
[ ! -t 1 ] && _no_color=true
[ -n "${NO_COLOR+x}" ] && _no_color=true
[ "${TERM:-}" = "dumb" ] && _no_color=true
for _arg in "$@"; do [ "$_arg" = "--no-color" ] && _no_color=true && break; done
if [ "$_no_color" = "true" ]; then
    GREEN='' YELLOW='' BLUE='' RED='' CYAN='' DIM='' BOLD='' NC=''
fi
unset _no_color _arg

COMPACT=false
for arg in "$@"; do
    case "$arg" in
        --compact) COMPACT=true ;;
        --no-color)
            : # already handled above
            ;;
        --help|-h)
            cat << 'EOF'
Usage: ./tools/check-tools.sh [OPTIONS]

Options:
  --compact    Sortie compacte (utilisé par install.sh)
  --no-color   Désactiver les couleurs
  --help, -h   Afficher cette aide

Examples:
  ./tools/check-tools.sh           # Diagnostic complet CLI + Skills
  ./tools/check-tools.sh --compact # Sortie compacte

EOF
            exit 0
            ;;
    esac
done

# ═══════════════════════════════════════════════════════════════
# TUI Functions (consistent with install.sh)
# ═══════════════════════════════════════════════════════════════

print_box() {
    local title="$1"
    local width=45
    local padding=$(( (width - ${#title} - 2) / 2 ))

    echo ""
    echo -e "${DIM}┌$(printf '─%.0s' $(seq 1 $width))┐${NC}"
    echo -e "${DIM}│${NC}$(printf ' %.0s' $(seq 1 $padding))${BOLD}$title${NC}$(printf ' %.0s' $(seq 1 $((width - padding - ${#title}))))${DIM}│${NC}"
    echo -e "${DIM}└$(printf '─%.0s' $(seq 1 $width))┘${NC}"
}

print_item() {
    local status="$1"
    local text="$2"
    case "$status" in
        ok)      echo -e "  ${GREEN}✓${NC} $text" ;;
        warn)    echo -e "  ${YELLOW}○${NC} $text" ;;
        error)   echo -e "  ${RED}✗${NC} $text" >&2 ;;
        info)    echo -e "  ${BLUE}→${NC} $text" ;;
        pending) echo -e "  ${DIM}◦${NC} ${DIM}$text${NC}" ;;
    esac
}

print_stats() {
    local label="$1"
    local value="$2"
    local color="${3:-$NC}"
    printf "  ${DIM}│${NC} %-12s ${color}%s${NC}\n" "$label" "$value"
}

# ═══════════════════════════════════════════════════════════════
# Dependency Check
# ═══════════════════════════════════════════════════════════════

if ! command -v jq &> /dev/null; then
    echo ""
    print_item error "jq est requis pour le diagnostic CLI"
    print_item info "Installer : brew install jq (macOS) / apt install jq (Linux)"
    echo ""
    exit 1
fi

if [ ! -f "$REGISTRY" ]; then
    print_item error "Registre CLI non trouvé : $REGISTRY"
    exit 1
fi

# ═══════════════════════════════════════════════════════════════
# CLI Tools Diagnostic
# ═══════════════════════════════════════════════════════════════

print_box "Diagnostic CLI"

TOTAL=0
AVAILABLE=0
RECOMMENDED_MISSING=0
MCP_REPLACEABLE=0

# Table header
if [ "$COMPACT" != "true" ]; then
    echo ""
    printf "  ${DIM}%-16s %-10s %-12s %-20s %s${NC}\n" "Tool" "Status" "Version" "Replaces MCP" "Action"
    echo -e "  ${DIM}$(printf '─%.0s' $(seq 1 74))${NC}"
fi

# Process each tool from registry
TOOL_COUNT=$(jq '.tools | length' "$REGISTRY")

for i in $(seq 0 $(( TOOL_COUNT - 1 ))); do
    TOOL_ID=$(jq -r ".tools[$i].id" "$REGISTRY")
    TOOL_NAME=$(jq -r ".tools[$i].name" "$REGISTRY")
    TOOL_CMD=$(jq -r ".tools[$i].command // empty" "$REGISTRY")
    TOOL_CHECK=$(jq -r ".tools[$i].check // empty" "$REGISTRY")
    TOOL_PRIORITY=$(jq -r ".tools[$i].priority" "$REGISTRY")
    TOOL_REPLACES=$(jq -r ".tools[$i].replaces_mcp // empty" "$REGISTRY")
    TOOL_FALLBACK=$(jq -r ".tools[$i].fallback // empty" "$REGISTRY")

    TOTAL=$((TOTAL + 1))

    # Skip mcp-only tools
    if [ "$TOOL_PRIORITY" == "mcp-only" ]; then
        if [ "$COMPACT" != "true" ]; then
            printf "  %-16s ${DIM}%-10s${NC} %-12s %-20s %s\n" "$TOOL_ID" "mcp-only" "—" "${TOOL_REPLACES:-—}" "MCP requis"
        fi
        continue
    fi

    # Check tool availability
    VERSION="—"
    STATUS="absent"

    if [ -n "$TOOL_CHECK" ]; then
        if eval "$TOOL_CHECK" &> /dev/null 2>&1; then
            STATUS="ok"
            AVAILABLE=$((AVAILABLE + 1))
            # Try to get version
            if [ -n "$TOOL_CMD" ] && [ "$TOOL_CMD" != "curl" ]; then
                VERSION=$(eval "$TOOL_CMD --version" 2>/dev/null | head -1 | grep -oE '[0-9]+\.[0-9]+(\.[0-9]+)?' | head -1 || echo "✓")
                [ -z "$VERSION" ] && VERSION="✓"
            else
                VERSION="✓"
            fi
        fi
    fi

    # Determine display status and action
    if [ "$STATUS" == "ok" ]; then
        STATUS_DISPLAY="${GREEN}✓${NC}"
        ACTION="—"
    elif [ "$TOOL_PRIORITY" == "recommended" ]; then
        STATUS_DISPLAY="${RED}✗${NC}"
        RECOMMENDED_MISSING=$((RECOMMENDED_MISSING + 1))
        if [ "$TOOL_FALLBACK" == "mcp" ]; then
            ACTION="MCP recommandé"
        else
            ACTION="Installer"
        fi
    else
        STATUS_DISPLAY="${YELLOW}○${NC}"
        if [ "$TOOL_FALLBACK" == "mcp" ]; then
            ACTION="MCP recommandé"
        else
            ACTION="Optionnel"
        fi
    fi

    # Count MCP replaceable
    if [ -n "$TOOL_REPLACES" ] && [ "$STATUS" == "ok" ]; then
        MCP_REPLACEABLE=$((MCP_REPLACEABLE + 1))
    fi

    if [ "$COMPACT" == "true" ]; then
        # Compact: only show status icon and name
        if [ "$STATUS" == "ok" ]; then
            print_item ok "$TOOL_ID"
        elif [ "$TOOL_PRIORITY" == "recommended" ]; then
            print_item error "$TOOL_ID (recommandé)"
        else
            print_item warn "$TOOL_ID (optionnel)"
        fi
    else
        printf "  %-16s ${STATUS_DISPLAY} %-8s %-12s %-20s %s\n" "$TOOL_ID" "" "$VERSION" "${TOOL_REPLACES:-—}" "$ACTION"
    fi
done

# Summary
echo ""
print_stats "disponibles" "$AVAILABLE/$TOTAL" "$GREEN"
if [ "$RECOMMENDED_MISSING" -gt 0 ]; then
    print_stats "recommandés" "$RECOMMENDED_MISSING manquants" "$RED"
fi
if [ "$MCP_REPLACEABLE" -gt 0 ]; then
    print_stats "MCP→CLI" "$MCP_REPLACEABLE remplaçables" "$CYAN"
fi

# ═══════════════════════════════════════════════════════════════
# Skills Diagnostic
# ═══════════════════════════════════════════════════════════════

print_box "Skills"

CLAUDE_SKILLS="$HOME/.claude/skills"
ULK_SKILLS_COUNT=0
COMMUNITY_SKILLS_COUNT=0

if [ -d "$CLAUDE_SKILLS" ]; then
    # Skills ulk custom
    for skill_dir in "$CLAUDE_SKILLS"/ulk-*/; do
        [ -d "$skill_dir" ] && [ -f "$skill_dir/SKILL.md" ] && ULK_SKILLS_COUNT=$((ULK_SKILLS_COUNT + 1))
    done

    # Skills communautaires (tout ce qui n'est pas ulk-*)
    for skill_dir in "$CLAUDE_SKILLS"/*/; do
        [ -d "$skill_dir" ] || continue
        [ -f "$skill_dir/SKILL.md" ] || continue
        case "$(basename "$skill_dir")" in
            ulk-*) ;; # skip ulk skills, already counted
            *) COMMUNITY_SKILLS_COUNT=$((COMMUNITY_SKILLS_COUNT + 1)) ;;
        esac
    done
fi

print_stats "ulk skills" "$ULK_SKILLS_COUNT" "$GREEN"
print_stats "community" "$COMMUNITY_SKILLS_COUNT" "$GREEN"

# Vérifier les skills recommandés
for skill_name in "frontend-design" "react-best-practices" "find-skills"; do
    if [ -d "$CLAUDE_SKILLS/$skill_name" ] && [ -f "$CLAUDE_SKILLS/$skill_name/SKILL.md" ]; then
        print_item ok "$skill_name"
    else
        print_item warn "$skill_name (recommandé, non installé)"
    fi
done

echo ""
print_item info "Installer les skills recommandés : ./install.sh --with-community-skills"
print_item info "Chercher des skills : npx skills add <repo> --list"
echo ""
