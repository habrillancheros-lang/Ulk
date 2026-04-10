#!/bin/bash
# ulk - Installation Script
#
# Installation locale (symlink):
#   ./install.sh
#
# Installation locale avec agents VPS:
#   ./install.sh --with-vps
#
# Installation globale (copie):
#   ./install.sh --global
#
# Installation globale avec agents VPS:
#   ./install.sh --global --with-vps
#
# Avec Agent Teams (swarm multi-agents):
#   ./install.sh --with-teams
#
# Avec hooks Memory Loop (vault Obsidian automatique):
#   ./install.sh --with-memory-loop
#
# Installation one-liner depuis GitHub:
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
COMMANDS_SOURCE="$SCRIPT_DIR/commands"
AGENTS_SOURCE="$SCRIPT_DIR/.claude/agents"
CLAUDE_COMMANDS="$HOME/.claude/commands"
CLAUDE_AGENTS="$HOME/.claude/agents"
ULK_DIR="$CLAUDE_COMMANDS/ulk"

# Couleurs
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

# Options
MODE="symlink"
INSTALL_VPS=false
INSTALL_TEAMS=false
INSTALL_COMMUNITY_SKILLS=false
INSTALL_MEMORY_LOOP=false
INSTALL_SIMPLIFY_HOOK=false
INSTALL_ADDY_SKILLS=false
VERIFY_ONLY=false
CHECK_TOOLS_ONLY=false

for arg in "$@"; do
    case "$arg" in
        --global|-g)
            MODE="copy"
            ;;
        --with-vps)
            INSTALL_VPS=true
            ;;
        --with-teams)
            INSTALL_TEAMS=true
            ;;
        --with-community-skills)
            INSTALL_COMMUNITY_SKILLS=true
            ;;
        --with-memory-loop)
            INSTALL_MEMORY_LOOP=true
            ;;
        --with-simplify-hook)
            INSTALL_SIMPLIFY_HOOK=true
            ;;
        --with-addy-skills)
            INSTALL_ADDY_SKILLS=true
            ;;
        --check-tools)
            CHECK_TOOLS_ONLY=true
            ;;
        --verify|-v)
            VERIFY_ONLY=true
            ;;
        --no-color)
            : # already handled before arg parsing
            ;;
        --help|-h)
            cat << 'EOF'
Usage: ./install.sh [OPTIONS]

Options:
  --global, -g       Installation globale (copie) au lieu de symlinks
  --with-vps         Inclure les agents VPS
  --with-teams       Activer Agent Teams (swarm multi-agents)
  --with-community-skills  Installer les skills communautaires recommandés
  --with-memory-loop Copier les hooks-examples/memory-loop.json (boucle vault Obsidian)
  --with-simplify-hook Copier les hooks-examples/simplify-ignore.{json,sh} (protection /simplify)
  --with-addy-skills Installer addyosmani/agent-skills via Claude marketplace
  --check-tools      Exécuter uniquement le diagnostic CLI + Skills
  --verify, -v       Vérifier l'installation existante
  --no-color         Désactiver les couleurs
  --help, -h         Afficher cette aide

Examples:
  ./install.sh                    # Installation locale (symlinks)
  ./install.sh --global           # Installation globale (copie)
  ./install.sh --with-vps         # Avec agents VPS
  ./install.sh --with-teams       # Activer Agent Teams
  ./install.sh --with-community-skills  # Avec skills communautaires
  ./install.sh --with-memory-loop # Copier hooks de mémoire (lovecraft)
  ./install.sh --with-simplify-hook # Copier hook protection /simplify
  ./install.sh --with-addy-skills # Installer addyosmani/agent-skills
  ./install.sh --check-tools      # Diagnostic CLI + Skills
  ./install.sh --verify           # Vérifier installation

EOF
            exit 0
            ;;
    esac
done

# ═══════════════════════════════════════════════════════════════
# TUI Functions
# ═══════════════════════════════════════════════════════════════

print_header() {
    echo ""
    echo -e "${CYAN}"
    cat << 'EOF'
    ┌─────────────────────────────────────────┐
    │                                         │
    │        ╭━━━╮                            │
    │        ┃ 🐺 ┃  u l k                    │
    │        ╰━━━╯                            │
    │                                         │
    │        AI Development Toolkit           │
    │                                         │
    └─────────────────────────────────────────┘
EOF
    echo -e "${NC}"
}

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

spinner() {
    local pid=$1
    local delay=0.1
    local spinstr='⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏'
    while ps -p $pid > /dev/null 2>&1; do
        for (( i=0; i<${#spinstr}; i++ )); do
            printf "\r  ${CYAN}${spinstr:$i:1}${NC} $2"
            sleep $delay
        done
    done
    printf "\r"
}

# ═══════════════════════════════════════════════════════════════
# Main
# ═══════════════════════════════════════════════════════════════

# Mode vérification uniquement
if [ "$VERIFY_ONLY" == "true" ]; then
    print_header
    echo -e "  ${CYAN}Mode: Vérification${NC}"
    echo ""

    if [ ! -x "./diagnostic-skills.sh" ]; then
        print_box "Erreur"
        print_item error "Script diagnostic-skills.sh non trouvé ou non exécutable"
        echo ""
        echo -e "  ${DIM}→${NC} Assurez-vous d'être dans le dossier ulk/"
        echo ""
        exit 1
    fi

    exec ./diagnostic-skills.sh
fi

# Mode diagnostic CLI uniquement
if [ "$CHECK_TOOLS_ONLY" == "true" ]; then
    exec bash "$SCRIPT_DIR/tools/check-tools.sh"
fi

print_header

# Mode info
if [ "$MODE" == "symlink" ]; then
    echo -e "  ${DIM}Mode:${NC} ${GREEN}symlink${NC} ${DIM}(dev)${NC}"
else
    echo -e "  ${DIM}Mode:${NC} ${YELLOW}copy${NC} ${DIM}(global)${NC}"
fi

if [ "$INSTALL_VPS" == "true" ]; then
    echo -e "  ${DIM}VPS:${NC}   ${GREEN}inclus${NC}"
else
    echo -e "  ${DIM}VPS:${NC}   ${DIM}non inclus${NC}"
fi

if [ "$INSTALL_TEAMS" == "true" ]; then
    echo -e "  ${DIM}Teams:${NC} ${GREEN}activé${NC}"
else
    echo -e "  ${DIM}Teams:${NC} ${DIM}non activé${NC} ${DIM}(--with-teams)${NC}"
fi

if [ "$INSTALL_MEMORY_LOOP" == "true" ]; then
    echo -e "  ${DIM}Memory Loop:${NC} ${GREEN}hooks copiés${NC}"
else
    echo -e "  ${DIM}Memory Loop:${NC} ${DIM}non copié${NC} ${DIM}(--with-memory-loop)${NC}"
fi

if [ "$INSTALL_SIMPLIFY_HOOK" == "true" ]; then
    echo -e "  ${DIM}Simplify Hook:${NC} ${GREEN}hooks copiés${NC}"
else
    echo -e "  ${DIM}Simplify Hook:${NC} ${DIM}non copié${NC} ${DIM}(--with-simplify-hook)${NC}"
fi

if [ "$INSTALL_ADDY_SKILLS" == "true" ]; then
    echo -e "  ${DIM}Addy Skills:${NC} ${GREEN}installé${NC}"
else
    echo -e "  ${DIM}Addy Skills:${NC} ${DIM}non installé${NC} ${DIM}(--with-addy-skills)${NC}"
fi

# Vérifier que le dossier commands existe
if [ ! -d "$COMMANDS_SOURCE" ]; then
    print_box "Erreur"
    print_item error "Dossier commands/ non trouvé"
    echo ""
    exit 1
fi

print_box "Installation"

# Créer le dossier .claude/commands s'il n'existe pas
mkdir -p "$CLAUDE_COMMANDS"
print_item ok "Dossier ~/.claude/commands"

# Nettoyer les anciennes installations (woodman, wm, ulk)
cleaned=false
for target in "$CLAUDE_COMMANDS/woodman" "$CLAUDE_COMMANDS/wm" "$ULK_DIR"; do
    if [ -e "$target" ] || [ -L "$target" ]; then
        rm -rf "$target"
        cleaned=true
    fi
done

if [ "$cleaned" == "true" ]; then
    print_item ok "Anciennes installations nettoyées"
fi

install_dir() {
    local target_dir="$1"
    local mode="$2"

    mkdir -p "$target_dir"

    # Installer chaque sous-dossier (sauf vps si non demandé)
    for subdir in "$COMMANDS_SOURCE"/*/; do
        [ ! -d "$subdir" ] && continue
        local dirname=$(basename "$subdir")

        # Skip VPS sauf si --with-vps
        if [ "$dirname" == "vps" ] && [ "$INSTALL_VPS" != "true" ]; then
            continue
        fi

        if [ "$mode" == "symlink" ]; then
            ln -s "$subdir" "$target_dir/$dirname"
        else
            cp -r "$subdir" "$target_dir/$dirname"
        fi
    done

    # Copier les fichiers à la racine de commands/ (README, etc.)
    for file in "$COMMANDS_SOURCE"/*.md; do
        [ ! -f "$file" ] && continue
        if [ "$mode" == "symlink" ]; then
            ln -s "$file" "$target_dir/$(basename "$file")"
        else
            cp "$file" "$target_dir/$(basename "$file")"
        fi
    done

    # Installer les agents directement à la racine (ex: /ulk:2b3 au lieu de /ulk:2b3)
    # On prend uniquement les fichiers sans préfixe numérique (les versions "clean")
    if [ -d "$COMMANDS_SOURCE/agents" ]; then
        for file in "$COMMANDS_SOURCE/agents"/*.md; do
            [ ! -f "$file" ] && continue
            local fname=$(basename "$file")
            # Ignorer les fichiers avec préfixe numérique type "08-2b3.md" et les méta-fichiers
            [[ "$fname" =~ ^[0-9][0-9]- ]] && continue
            [[ "$fname" == "CLAUDE.md" || "$fname" == "Readme.md" ]] && continue
            # Ne pas écraser un fichier déjà installé à la racine
            [ -e "$target_dir/$fname" ] && continue
            if [ "$mode" == "symlink" ]; then
                ln -s "$file" "$target_dir/$fname"
            else
                cp "$file" "$target_dir/$fname"
            fi
        done
    fi
}

if [ "$MODE" == "symlink" ]; then
    install_dir "$ULK_DIR" "symlink"
    print_item ok "Symlinks créés"
else
    install_dir "$ULK_DIR" "copy"
    echo "$(git -C "$SCRIPT_DIR" rev-parse --short HEAD 2>/dev/null || echo 'unknown')" > "$ULK_DIR/.version"
    print_item ok "Fichiers copiés"
fi

# Installer les subagents avec mémoire persistante (~/.claude/agents/)
if [ -d "$AGENTS_SOURCE" ]; then
    mkdir -p "$CLAUDE_AGENTS"
    SUBAGENT_COUNT=0
    for agent_file in "$AGENTS_SOURCE"/*.md; do
        [ ! -f "$agent_file" ] && continue
        local_name=$(basename "$agent_file")
        # Préfixer avec ulk- pour éviter les conflits avec d'autres subagents
        target_name="ulk-${local_name}"
        if [ "$MODE" == "symlink" ]; then
            # Supprimer l'ancien lien/fichier s'il existe
            rm -f "$CLAUDE_AGENTS/$target_name"
            ln -s "$agent_file" "$CLAUDE_AGENTS/$target_name"
        else
            cp "$agent_file" "$CLAUDE_AGENTS/$target_name"
        fi
        SUBAGENT_COUNT=$((SUBAGENT_COUNT + 1))
    done
    if [ "$SUBAGENT_COUNT" -gt 0 ]; then
        print_item ok "Subagents mémoire: $SUBAGENT_COUNT installés (~/.claude/agents/)"
    fi
fi

# Vérification post-installation
INSTALLED_COUNT=$(find -L "$ULK_DIR/agents" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
if [ "$INSTALLED_COUNT" -gt 20 ]; then
    print_item ok "Vérification: $INSTALLED_COUNT fichiers agents détectés"
else
    print_item warn "Vérification: seulement $INSTALLED_COUNT fichiers détectés (vérifiez l'installation)"
fi

# ═══════════════════════════════════════════════════════════════
# Skills Installation
# ═══════════════════════════════════════════════════════════════

SKILLS_SOURCE="$SCRIPT_DIR/skills"
CLAUDE_SKILLS="$HOME/.claude/skills"

if [ -d "$SKILLS_SOURCE" ]; then
    mkdir -p "$CLAUDE_SKILLS"
    SKILL_COUNT=0

    for skill_dir in "$SKILLS_SOURCE"/*/; do
        [ ! -d "$skill_dir" ] && continue
        [ ! -f "$skill_dir/SKILL.md" ] && continue

        local_name=$(basename "$skill_dir")
        # Préfixer avec ulk- pour éviter les conflits
        target_name="ulk-${local_name}"
        target_path="$CLAUDE_SKILLS/$target_name"

        # Supprimer l'ancien si existant
        rm -rf "$target_path"

        if [ "$MODE" == "symlink" ]; then
            ln -s "$skill_dir" "$target_path"
        else
            cp -r "$skill_dir" "$target_path"
        fi

        SKILL_COUNT=$((SKILL_COUNT + 1))
    done

    if [ "$SKILL_COUNT" -gt 0 ]; then
        print_item ok "Skills CLI: $SKILL_COUNT installés (~/.claude/skills/)"
    fi
fi

# Community skills (opt-in)
if [ "$INSTALL_COMMUNITY_SKILLS" == "true" ]; then
    print_box "Skills communautaires"

    if command -v npx &> /dev/null; then
        # Anthropic frontend-design
        print_item info "Installation frontend-design (anthropics/skills)..."
        npx skills add anthropics/skills --skill frontend-design -a claude-code -g -y 2>/dev/null \
            && print_item ok "frontend-design installé" \
            || print_item warn "frontend-design: échec (installer manuellement)"

        # Vercel react-best-practices
        print_item info "Installation react-best-practices (vercel-labs/agent-skills)..."
        npx skills add vercel-labs/agent-skills --skill react-best-practices -a claude-code -g -y 2>/dev/null \
            && print_item ok "react-best-practices installé" \
            || print_item warn "react-best-practices: échec (installer manuellement)"

        # find-skills meta-skill
        print_item info "Installation find-skills (vercel-labs/skills)..."
        npx skills add vercel-labs/skills --skill find-skills -a claude-code -g -y 2>/dev/null \
            && print_item ok "find-skills installé" \
            || print_item warn "find-skills: échec (installer manuellement)"

        # shadcn/ui skill officiel (frontend agents)
        print_item info "Installation shadcn/ui skill..."
        if command -v bunx &> /dev/null; then
            bunx --bun skills add shadcn/ui 2>/dev/null \
                && print_item ok "shadcn/ui installé (via bunx)" \
                || print_item warn "shadcn/ui: échec bunx, tentative npx..."  \
                && npx skills add shadcn/ui 2>/dev/null \
                    && print_item ok "shadcn/ui installé (via npx)" \
                    || print_item warn "shadcn/ui: échec (installer manuellement : bunx --bun skills add shadcn/ui)"
        else
            npx skills add shadcn/ui 2>/dev/null \
                && print_item ok "shadcn/ui installé (via npx)" \
                || print_item warn "shadcn/ui: échec (installer manuellement : bunx --bun skills add shadcn/ui)"
        fi
    else
        print_item warn "npx non disponible — skills communautaires ignorés"
        print_item info "Installer Node.js puis relancer avec --with-community-skills"
    fi
fi

# Addy skills (opt-in) — addyosmani/agent-skills via Claude marketplace
if [ "$INSTALL_ADDY_SKILLS" == "true" ]; then
    print_box "Addy Skills"

    if command -v claude &> /dev/null; then
        print_item info "Installation addyosmani/agent-skills (20 design patterns)..."
        claude plugin marketplace add addyosmani/agent-skills 2>/dev/null \
            && print_item ok "addyosmani/agent-skills installé via Claude marketplace" \
            || print_item warn "addyosmani/agent-skills: échec marketplace"
        print_item info "Note : ulk intègre déjà les checklists et principes clés en local (_shared/)"
        print_item info "Ce plugin ajoute les 20 skills complets en mode natif Claude Code"
    else
        print_item warn "CLI claude non disponible — addy skills ignorés"
        print_item info "Installer Claude CLI (npm i -g @anthropic-ai/claude-code) puis relancer avec --with-addy-skills"
        print_item info "Alternative manuelle : claude plugin marketplace add addyosmani/agent-skills"
    fi
fi

# ═══════════════════════════════════════════════════════════════
# CLI Tools Diagnostic
# ═══════════════════════════════════════════════════════════════

print_box "Diagnostic CLI"

if command -v jq &> /dev/null; then
    # Exécuter le diagnostic complet
    bash "$SCRIPT_DIR/tools/check-tools.sh" --compact
else
    print_item warn "jq non installé — diagnostic CLI ignoré"
    print_item info "Installer jq pour le diagnostic : brew install jq (macOS) / apt install jq (Linux)"
fi

# Memory Loop hooks (opt-in)
if [ "$INSTALL_MEMORY_LOOP" == "true" ]; then
    print_box "Memory Loop"

    HOOKS_SOURCE="$SCRIPT_DIR/.claude/hooks-examples"
    HOOKS_TARGET="$HOME/.claude/hooks-examples"

    if [ -f "$HOOKS_SOURCE/memory-loop.json" ]; then
        mkdir -p "$HOOKS_TARGET"

        if [ "$MODE" == "symlink" ]; then
            rm -f "$HOOKS_TARGET/memory-loop.json" "$HOOKS_TARGET/README.md"
            ln -s "$HOOKS_SOURCE/memory-loop.json" "$HOOKS_TARGET/memory-loop.json"
            [ -f "$HOOKS_SOURCE/README.md" ] && ln -s "$HOOKS_SOURCE/README.md" "$HOOKS_TARGET/README.md"
        else
            cp "$HOOKS_SOURCE/memory-loop.json" "$HOOKS_TARGET/memory-loop.json"
            [ -f "$HOOKS_SOURCE/README.md" ] && cp "$HOOKS_SOURCE/README.md" "$HOOKS_TARGET/README.md"
        fi

        print_item ok "Hook copié : ~/.claude/hooks-examples/memory-loop.json"
        print_item info "Fusionner manuellement le bloc 'hooks' dans ~/.claude/settings.json"
        print_item info "Lire ~/.claude/hooks-examples/README.md pour les instructions"
        print_item info "Référence : agents/_shared/memory-protocol.md"
    else
        print_item warn "memory-loop.json introuvable dans .claude/hooks-examples/"
    fi
fi

# Simplify-ignore hooks (opt-in)
if [ "$INSTALL_SIMPLIFY_HOOK" == "true" ]; then
    print_box "Simplify Hook"

    HOOKS_SOURCE="$SCRIPT_DIR/.claude/hooks-examples"
    HOOKS_TARGET="$HOME/.claude/hooks-examples"

    if [ -f "$HOOKS_SOURCE/simplify-ignore.json" ] && [ -f "$HOOKS_SOURCE/simplify-ignore.sh" ]; then
        mkdir -p "$HOOKS_TARGET"

        if [ "$MODE" == "symlink" ]; then
            rm -f "$HOOKS_TARGET/simplify-ignore.json" "$HOOKS_TARGET/simplify-ignore.sh" "$HOOKS_TARGET/README.md"
            ln -s "$HOOKS_SOURCE/simplify-ignore.json" "$HOOKS_TARGET/simplify-ignore.json"
            ln -s "$HOOKS_SOURCE/simplify-ignore.sh" "$HOOKS_TARGET/simplify-ignore.sh"
            [ -f "$HOOKS_SOURCE/README.md" ] && ln -s "$HOOKS_SOURCE/README.md" "$HOOKS_TARGET/README.md"
        else
            cp "$HOOKS_SOURCE/simplify-ignore.json" "$HOOKS_TARGET/simplify-ignore.json"
            cp "$HOOKS_SOURCE/simplify-ignore.sh" "$HOOKS_TARGET/simplify-ignore.sh"
            chmod +x "$HOOKS_TARGET/simplify-ignore.sh"
            [ -f "$HOOKS_SOURCE/README.md" ] && cp "$HOOKS_SOURCE/README.md" "$HOOKS_TARGET/README.md"
        fi

        # Check dependencies
        if ! command -v jq &> /dev/null; then
            print_item warn "jq non installé — requis par simplify-ignore.sh"
            print_item info "Installer : brew install jq (macOS) / apt install jq (Linux)"
        fi
        if ! command -v shasum &> /dev/null && ! command -v sha1sum &> /dev/null; then
            print_item warn "shasum/sha1sum non trouvé — requis par simplify-ignore.sh"
        fi

        print_item ok "Hook copié : ~/.claude/hooks-examples/simplify-ignore.{json,sh}"
        print_item info "Fusionner manuellement le bloc 'hooks' de simplify-ignore.json dans ~/.claude/settings.json"
        print_item info "Ajouter '.claude/.simplify-ignore-cache/' à votre .gitignore"
        print_item info "Référence : agents/_shared/simplify-principles.md"
    else
        print_item warn "simplify-ignore.{json,sh} introuvables dans .claude/hooks-examples/"
    fi
fi

# Activer Agent Teams si demandé
if [ "$INSTALL_TEAMS" == "true" ]; then
    SETTINGS_FILE="$HOME/.claude/settings.json"

    # Vérifier que Python est disponible
    if ! command -v python3 &> /dev/null; then
        print_item warn "Agent Teams: python3 non trouvé, activation manuelle requise"
    else
        python3 -c "
import json, os
path = os.path.expanduser('$SETTINGS_FILE')
try:
    with open(path) as f:
        data = json.load(f)
except:
    data = {}
if 'env' not in data:
    data['env'] = {}
data['env']['CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS'] = '1'
with open(path, 'w') as f:
    json.dump(data, f, indent=2)
    f.write('\n')
" 2>/dev/null && print_item ok "Agent Teams activé (~/.claude/settings.json)" || print_item warn "Agent Teams: activation manuelle requise"
    fi
fi

# Compter les commandes (suivre les symlinks avec -L)
AGENT_COUNT=$(find -L "$COMMANDS_SOURCE/agents" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
ANALYZE_COUNT=$(find -L "$COMMANDS_SOURCE/analyze" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
DEPLOY_COUNT=$(find -L "$COMMANDS_SOURCE/deploy" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
FRONTEND_COUNT=$(find -L "$COMMANDS_SOURCE/frontend" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
TEST_COUNT=$(find -L "$COMMANDS_SOURCE/test" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
VPS_COUNT=$(find -L "$COMMANDS_SOURCE/vps" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')

print_box "Commandes installées"
echo ""
print_stats "Agents" "$AGENT_COUNT" "$GREEN"
print_stats "Analyze" "$ANALYZE_COUNT" "$GREEN"
print_stats "Deploy" "$DEPLOY_COUNT" "$GREEN"
print_stats "Frontend" "$FRONTEND_COUNT" "$GREEN"
print_stats "Test" "$TEST_COUNT" "$GREEN"
if [ "$INSTALL_VPS" == "true" ]; then
    print_stats "VPS" "$VPS_COUNT" "$GREEN"
else
    print_stats "VPS" "—" "$DIM"
fi
MEMORY_AGENTS=$(find "$CLAUDE_AGENTS" -name "ulk-*.md" 2>/dev/null | wc -l | tr -d ' ')
if [ "$MEMORY_AGENTS" -gt 0 ]; then
    print_stats "Memory" "$MEMORY_AGENTS subagents" "$GREEN"
fi
echo ""

print_box "Usage"
echo ""
echo -e "  ${DIM}Point d'entree${NC}   ${CYAN}ulk:bruce${NC} ${DIM}ou \"bruce\"${NC}"
echo -e "  ${DIM}Doc pipeline${NC}     ${CYAN}ulk:shuri${NC} ${DIM}(spec → todo → sync → convert)${NC}"
echo -e "  ${DIM}Code audit${NC}       ${CYAN}ulk:vision${NC} ${DIM}(audit 8 dimensions + simplification)${NC}"
echo -e "  ${DIM}Docs manager${NC}     ${CYAN}ulk:friday${NC} ${DIM}(context.md + /docs organisation)${NC}"
echo -e "  ${DIM}Notion bridge${NC}    ${CYAN}ulk:bifrost${NC} ${DIM}(import + export QA)${NC}"
echo -e "  ${DIM}Fixer erreurs${NC}    ${CYAN}ulk:robocop${NC}"
echo -e "  ${DIM}Orchestrateur${NC}    ${CYAN}ulk:blackemperor${NC}"
echo -e "  ${DIM}  → audit${NC}        ${DIM}\"audit-complet\"${NC}"
echo -e "  ${DIM}  → legacy${NC}       ${DIM}\"legacy-revival\"${NC}"
echo -e "  ${DIM}  → release${NC}      ${DIM}\"pre-release\"${NC}"
echo -e "  ${DIM}  → ship${NC}         ${DIM}\"ship\"${NC}"
echo -e "  ${DIM}Composants UI${NC}    ${CYAN}ulk:frontend:brique${NC}"
echo -e "  ${DIM}Audit UI${NC}         ${CYAN}ulk:frontend:shadcn-migrator${NC}"
echo -e "  ${DIM}  → audit${NC}        ${DIM}\"audit ui\" (score + rapport)${NC}"
echo -e "  ${DIM}  → migration${NC}    ${DIM}\"plan migration\" (vagues + fiches)${NC}"
echo -e "  ${DIM}  → yolo${NC}         ${DIM}\"audite et corrige\" (fix auto)${NC}"
echo -e "  ${DIM}Checkpoint${NC}       ${CYAN}ulk:2b3${NC} ${DIM}(fin de session + Code Review)${NC}"
echo -e "  ${DIM}Sync Notion${NC}      ${CYAN}ulk:brigitte${NC}"
echo -e "  ${DIM}Apprentissage${NC}    ${CYAN}ulk:sensei${NC}"
echo -e "  ${DIM}Vault Obsidian${NC}   ${CYAN}ulk:obsidian-vault${NC} ${DIM}(docs → vault + kanban)${NC}"
echo -e "  ${DIM}Doc inversée${NC}     ${CYAN}ulk:strange${NC} ${DIM}(code → cahier des charges + doc technique)${NC}"
echo -e "  ${DIM}Design system${NC}    ${CYAN}ulk:agamotto${NC} ${DIM}(Figma/Pencil/Penpot → tokens + composants + guidelines)${NC}"
echo -e "  ${DIM}Amiral${NC}           ${CYAN}ulk:amiral${NC} ${DIM}(audit généralisabilité → branche propre)${NC}"
echo -e "  ${DIM}Optimize CLAUDE${NC}  ${CYAN}ulk:claude-md-optimizer${NC} ${DIM}(audit + optimisation CLAUDE.md)${NC}"
echo -e "  ${DIM}Analyse Nuxt${NC}     ${CYAN}ulk:analyze:nuxt${NC}"
echo ""
echo -e "  ${BOLD}Features Claude Code natives :${NC}"
echo -e "  ${DIM}/batch${NC}           ${GREEN}✓${NC} ${DIM}Exécution autonome (task-runner, robocop, vision)${NC}"
echo -e "  ${DIM}Memory${NC}           ${GREEN}✓${NC} ${DIM}Mémoire persistante (bruce, gandalf, godspeed, task-runner, 2b3)${NC}"
echo -e "  ${DIM}/schedule${NC}        ${GREEN}✓${NC} ${DIM}Audits planifiés (vision, gandalf, 2b3)${NC}"
echo -e "  ${DIM}Code Review${NC}      ${GREEN}✓${NC} ${DIM}Quality gate PR-level (2b3, blackemperor)${NC}"
if [ "$INSTALL_TEAMS" == "true" ]; then
echo -e "  ${DIM}Agent Teams${NC}      ${GREEN}activé${NC} ${DIM}(swarm multi-agents)${NC}"
fi
if [ "$INSTALL_MEMORY_LOOP" == "true" ]; then
echo -e "  ${DIM}Memory Loop${NC}      ${GREEN}hooks copiés${NC} ${DIM}(lovecraft memory: capture/distribute/surface)${NC}"
fi
echo ""

# Footer
echo -e "${DIM}─────────────────────────────────────────────────${NC}"
echo ""
echo -e "  ${GREEN}✓${NC} ${BOLD}Installation réussie${NC}"
echo ""

if [ "$MODE" == "symlink" ]; then
    echo -e "  ${DIM}Mise à jour:${NC} git pull"
else
    echo -e "  ${DIM}Mise à jour:${NC} ulk:update"
fi
echo ""
echo -e "  ${DIM}Vérifier:${NC}    ./diagnostic-skills.sh"
echo -e "  ${DIM}Aide:${NC}        ${CYAN}CLAUDE.md${NC} ${DIM}→ Skill Invocation Reference${NC}"
echo ""
