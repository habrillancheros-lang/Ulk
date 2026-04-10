#!/bin/bash
# diagnostic-skills.sh
# Script de diagnostic pour vérifier la détection des skills ulk par Claude Code

# Couleurs
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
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
for arg in "$@"; do
    case "$arg" in
        --no-color)
            : # already handled above
            ;;
        --help|-h)
            cat << 'EOF'
Usage: ./diagnostic-skills.sh [OPTIONS]

Options:
  --no-color   Désactiver les couleurs
  --help, -h   Afficher cette aide

Examples:
  ./diagnostic-skills.sh        # Vérification complète de l'installation
  ./diagnostic-skills.sh --help # Cette aide

EOF
            exit 0
            ;;
    esac
done

# Header
echo ""
echo -e "${BLUE}╔══════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║                                              ║${NC}"
echo -e "${BLUE}║${NC}  ${BOLD}Diagnostic Skills ulk${NC}                     ${BLUE}║${NC}"
echo -e "${BLUE}║${NC}  ${DIM}Vérification de l'installation${NC}             ${BLUE}║${NC}"
echo -e "${BLUE}║                                              ║${NC}"
echo -e "${BLUE}╚══════════════════════════════════════════════╝${NC}"
echo ""

TOTAL_CHECKS=0
PASSED_CHECKS=0
FAILED_CHECKS=0
WARNINGS=0

check_pass() {
    echo -e "   ${GREEN}✓${NC} $1"
    ((TOTAL_CHECKS++))
    ((PASSED_CHECKS++))
}

check_fail() {
    echo -e "   ${RED}✗${NC} $1" >&2
    ((TOTAL_CHECKS++))
    ((FAILED_CHECKS++))
}

check_warn() {
    echo -e "   ${YELLOW}⚠${NC} $1"
    ((WARNINGS++))
}

check_info() {
    echo -e "   ${BLUE}ℹ${NC} $1"
}

section() {
    echo ""
    echo -e "${BOLD}$1${NC}"
    echo -e "${DIM}$(printf '─%.0s' $(seq 1 ${#1}))${NC}"
}

# ═════════════════════════════════════════════════════════════
# Check 1: Installation Directory
# ═════════════════════════════════════════════════════════════

section "1. Vérification de l'installation"

if [ -d ~/.claude/commands/ulk ]; then
    check_pass "Dossier ~/.claude/commands/ulk existe"
else
    check_fail "Dossier ~/.claude/commands/ulk n'existe pas"
    echo ""
    echo -e "${YELLOW}→ Solution${NC} : Lancez ./install.sh depuis le repo ulk"
    exit 1
fi

if [ -e ~/.claude/commands/ulk/agents ]; then
    if [ -L ~/.claude/commands/ulk/agents ]; then
        check_pass "Sous-dossier agents/ existe (symlink)"
    else
        check_pass "Sous-dossier agents/ existe"
    fi
else
    check_fail "Sous-dossier agents/ manquant"
    echo ""
    echo -e "${YELLOW}→ Solution${NC} : Réinstallez avec ./install.sh"
    exit 1
fi

# ═════════════════════════════════════════════════════════════
# Check 2: File Count
# ═════════════════════════════════════════════════════════════

section "2. Nombre de fichiers agents"

AGENT_COUNT=$(find -L ~/.claude/commands/ulk/agents -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
check_info "Fichiers .md trouvés : ${BOLD}$AGENT_COUNT${NC}"

if [ "$AGENT_COUNT" -lt 20 ]; then
    check_warn "Nombre anormalement bas (attendu: 50+)"
elif [ "$AGENT_COUNT" -ge 50 ]; then
    check_pass "Nombre de fichiers correct ($AGENT_COUNT ≥ 50)"
else
    check_info "Nombre acceptable mais potentiellement incomplet"
fi

# ═════════════════════════════════════════════════════════════
# Check 3: Critical Symlinks
# ═════════════════════════════════════════════════════════════

section "3. Vérification des symlinks critiques"

CRITICAL_FILES=("bruce.md" "25-bruce.md" "shuri.md" "01-shuri.md" "robocop.md" "11-robocop.md")

for file in "${CRITICAL_FILES[@]}"; do
    FILE_PATH=~/.claude/commands/ulk/agents/$file

    if [ -L "$FILE_PATH" ]; then
        TARGET=$(readlink "$FILE_PATH")
        if [ -f "$FILE_PATH" ]; then
            check_pass "$file → ${DIM}$TARGET${NC}"
        else
            check_fail "$file → symlink brisé (cible inexistante)"
        fi
    else
        if [ -f "$FILE_PATH" ]; then
            check_warn "$file existe mais n'est pas un symlink"
        else
            check_fail "$file n'existe pas"
        fi
    fi
done

# ═════════════════════════════════════════════════════════════
# Check 4: File Readability
# ═════════════════════════════════════════════════════════════

section "4. Test de lecture des fichiers"

if head -3 ~/.claude/commands/ulk/agents/bruce.md 2>/dev/null | grep -q "name: bruce"; then
    check_pass "Fichier bruce.md lisible et valide"
else
    check_fail "Problème de lecture ou format YAML invalide"
    echo ""
    check_info "Contenu du fichier :"
    head -5 ~/.claude/commands/ulk/agents/bruce.md 2>/dev/null || echo "   ${RED}Impossible de lire le fichier${NC}"
fi

# Test frontmatter YAML
if head -8 ~/.claude/commands/ulk/agents/25-bruce.md 2>/dev/null | grep -q "type: custom-command"; then
    check_pass "Frontmatter YAML correct (type: custom-command)"
else
    check_warn "Type 'custom-command' non trouvé dans le frontmatter"
fi

# ═════════════════════════════════════════════════════════════
# Check 5: Permissions
# ═════════════════════════════════════════════════════════════

section "5. Permissions des fichiers"

PERMS=$(ls -l ~/.claude/commands/ulk/agents/bruce.md 2>/dev/null | cut -d' ' -f1)
check_info "Permissions : ${BOLD}$PERMS${NC}"

if [[ "$PERMS" =~ ^l.+r ]]; then
    check_pass "Fichiers lisibles (permission 'r' présente)"
else
    check_warn "Permissions potentiellement insuffisantes"
    echo ""
    check_info "Correction : chmod -R u+r ~/.claude/commands/ulk/"
fi

# ═════════════════════════════════════════════════════════════
# Check 6: Source Repository
# ═════════════════════════════════════════════════════════════

section "6. Vérification du repo source"

# Trouver le repo source via les symlinks
if [ -L ~/.claude/commands/ulk/agents/bruce.md ]; then
    TARGET=$(readlink ~/.claude/commands/ulk/agents/bruce.md)
    # Remonter jusqu'au repo
    REPO_PATH=$(dirname "$(dirname "$(dirname "$TARGET")")")

    if [ -d "$REPO_PATH/.git" ]; then
        check_pass "Repo source trouvé : ${DIM}$REPO_PATH${NC}"

        # Version du repo
        if [ -f "$REPO_PATH/.git/refs/heads/main" ]; then
            COMMIT=$(cat "$REPO_PATH/.git/refs/heads/main" | cut -c1-7)
            check_info "Commit actuel : ${BOLD}$COMMIT${NC}"
        fi
    else
        check_warn "Repo source non détecté (normal en mode --global)"
    fi
fi

# ═════════════════════════════════════════════════════════════
# Check 7: Subagents with Memory
# ═════════════════════════════════════════════════════════════

section "7. Subagents avec mémoire persistante"

EXPECTED_SUBAGENTS=("ulk-bruce.md" "ulk-godspeed.md" "ulk-gandalf.md" "ulk-task-runner.md" "ulk-2b3.md")

if [ -d ~/.claude/agents ]; then
    check_pass "Dossier ~/.claude/agents existe"

    for sa in "${EXPECTED_SUBAGENTS[@]}"; do
        SA_PATH=~/.claude/agents/$sa
        if [ -L "$SA_PATH" ]; then
            TARGET=$(readlink "$SA_PATH")
            if [ -f "$SA_PATH" ]; then
                check_pass "$sa → ${DIM}$TARGET${NC}"
            else
                check_fail "$sa → symlink brisé"
            fi
        elif [ -f "$SA_PATH" ]; then
            check_pass "$sa ${DIM}(copie)${NC}"
        else
            check_fail "$sa manquant"
        fi
    done

    # Check memory directories
    MEMORY_DIR=~/.claude/agent-memory-local
    if [ -d "$MEMORY_DIR" ]; then
        MEMORY_COUNT=$(find "$MEMORY_DIR" -name "MEMORY.md" 2>/dev/null | wc -l | tr -d ' ')
        check_info "Fichiers mémoire actifs : ${BOLD}$MEMORY_COUNT${NC}"
    else
        check_info "Pas encore de mémoire persistante ${DIM}(se crée à l'usage)${NC}"
    fi
else
    check_fail "Dossier ~/.claude/agents n'existe pas"
    echo ""
    echo -e "${YELLOW}→ Solution${NC} : Relancez ./install.sh pour installer les subagents"
fi

# ═════════════════════════════════════════════════════════════
# Check 8: Claude Settings
# ═════════════════════════════════════════════════════════════

section "8. Configuration Claude Code"

if [ -f ~/.claude/settings.json ]; then
    check_pass "Fichier settings.json existe"

    # Vérifier Agent Teams
    if grep -q "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS" ~/.claude/settings.json 2>/dev/null; then
        check_info "Agent Teams : ${GREEN}activé${NC}"
    else
        check_info "Agent Teams : ${DIM}désactivé${NC}"
    fi
else
    check_warn "Fichier settings.json non trouvé (optionnel)"
fi

# ═════════════════════════════════════════════════════════════
# Check 9: CLI Skills
# ═════════════════════════════════════════════════════════════

section "9. Skills CLI"

CLAUDE_SKILLS=~/.claude/skills

if [ -d "$CLAUDE_SKILLS" ]; then
    check_pass "Dossier ~/.claude/skills existe"

    ULK_SKILL_COUNT=0
    for skill_dir in "$CLAUDE_SKILLS"/ulk-*/; do
        [ -d "$skill_dir" ] && [ -f "$skill_dir/SKILL.md" ] && ULK_SKILL_COUNT=$((ULK_SKILL_COUNT + 1))
    done

    if [ "$ULK_SKILL_COUNT" -ge 10 ]; then
        check_pass "Skills ulk custom : $ULK_SKILL_COUNT installés"
    elif [ "$ULK_SKILL_COUNT" -gt 0 ]; then
        check_warn "Skills ulk custom : $ULK_SKILL_COUNT installés (attendu: 12+)"
    else
        check_fail "Aucun skill ulk installé"
        echo ""
        echo -e "${YELLOW}→ Solution${NC} : Relancez ./install.sh pour installer les skills"
    fi

    COMMUNITY_COUNT=0
    for skill_dir in "$CLAUDE_SKILLS"/*/; do
        [ -d "$skill_dir" ] || continue
        [ -f "$skill_dir/SKILL.md" ] || continue
        case "$(basename "$skill_dir")" in
            ulk-*) ;;
            *) COMMUNITY_COUNT=$((COMMUNITY_COUNT + 1)) ;;
        esac
    done
    check_info "Skills communautaires : ${BOLD}$COMMUNITY_COUNT${NC}"
else
    check_warn "Dossier ~/.claude/skills non trouvé (optionnel)"
    echo ""
    echo -e "${YELLOW}→ Solution${NC} : Relancez ./install.sh pour installer les skills"
fi

# ═════════════════════════════════════════════════════════════
# Summary
# ═════════════════════════════════════════════════════════════

echo ""
echo -e "${BOLD}═══════════════════════════════════════════════${NC}"
echo ""

if [ $FAILED_CHECKS -eq 0 ]; then
    echo -e "   ${GREEN}✓ Tous les tests ont réussi !${NC}"
    echo ""
    echo -e "   ${DIM}Si les skills ne sont toujours pas détectés :${NC}"
    echo -e "   ${BLUE}1.${NC} Redémarrez Claude Code complètement"
    echo -e "   ${BLUE}2.${NC} Attendez 10-15 secondes après le redémarrage"
    echo -e "   ${BLUE}3.${NC} Testez l'invocation avec le nom exact :"
    echo -e "      ${BOLD}ulk:agents:25-bruce${NC}"
    echo ""
else
    echo -e "   ${RED}✗ $FAILED_CHECKS test(s) ont échoué${NC}"
    echo ""
    echo -e "   ${YELLOW}→ Actions recommandées${NC} :"
    echo -e "   ${BLUE}1.${NC} Relancez l'installation : ${DIM}./install.sh${NC}"
    echo -e "   ${BLUE}2.${NC} Vérifiez les erreurs ci-dessus"
    echo -e "   ${BLUE}3.${NC} Consultez : ${DIM}docs/skills-troubleshooting.md${NC}"
    echo ""
fi

if [ $WARNINGS -gt 0 ]; then
    echo -e "   ${YELLOW}⚠${NC}  $WARNINGS avertissement(s) détecté(s)"
    echo ""
fi

# Stats
echo -e "${DIM}Résumé : $PASSED_CHECKS/$TOTAL_CHECKS tests réussis"
if [ $WARNINGS -gt 0 ]; then
    echo -e "         $WARNINGS avertissement(s)${NC}"
else
    echo -e "${NC}"
fi

echo ""

# Exit code
if [ $FAILED_CHECKS -eq 0 ]; then
    exit 0
else
    exit 1
fi
