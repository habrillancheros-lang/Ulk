#!/bin/bash
# ulk — Remote Installation Script
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash
#
# Télécharge le binaire pré-compilé depuis GitHub Releases
# ou compile depuis les sources si Go est disponible.

set -e

REPO="izo/ulk"
BRANCH="main"
CLAUDE_COMMANDS="$HOME/.claude/commands"
CLAUDE_AGENTS="$HOME/.claude/agents"
ULK_DIR="$CLAUDE_COMMANDS/ulk"
TMP_DIR=$(mktemp -d)

cleanup() { rm -rf "$TMP_DIR"; }
trap cleanup EXIT

# Couleurs minimalistes (utilisées uniquement pour le bootstrap)
GREEN='\033[0;32m'; CYAN='\033[0;36m'; DIM='\033[2m'; BOLD='\033[1m'; NC='\033[0m'
[ -n "${NO_COLOR+x}" ] && GREEN='' CYAN='' DIM='' BOLD='' NC=''

echo ""
echo -e "${CYAN}${BOLD}ulk${NC} ${DIM}— AI Development Toolkit${NC}"
echo -e "${DIM}source: github.com/$REPO${NC}"
echo ""

# ── Détecter OS + architecture ────────────────────────────────────────────────

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case "$ARCH" in
    x86_64)  ARCH="amd64" ;;
    arm64|aarch64) ARCH="arm64" ;;
    *) ARCH="" ;;
esac

BINARY_URL=""
if [ -n "$ARCH" ]; then
    # Tenter de télécharger un binaire pré-compilé depuis GitHub Releases
    LATEST_TAG=$(curl -sf "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name"' | cut -d'"' -f4 2>/dev/null || echo "")
    if [ -n "$LATEST_TAG" ]; then
        BINARY_URL="https://github.com/$REPO/releases/download/$LATEST_TAG/ulk-${OS}-${ARCH}"
    fi
fi

if [ -n "$BINARY_URL" ]; then
    echo -e "  ${DIM}→${NC} Téléchargement du binaire ($OS/$ARCH)..."
    if curl -sfL -o "$TMP_DIR/ulk" "$BINARY_URL" 2>/dev/null; then
        chmod +x "$TMP_DIR/ulk"
        echo -e "  ${GREEN}✓${NC} Binaire téléchargé"
        USE_BINARY=true
    else
        echo -e "  ${DIM}○${NC} Binaire pré-compilé non disponible, compilation depuis les sources..."
        USE_BINARY=false
    fi
else
    USE_BINARY=false
fi

# ── Télécharger les sources ────────────────────────────────────────────────────

echo -e "  ${DIM}→${NC} Téléchargement des sources depuis GitHub..."
curl -sL "https://github.com/$REPO/archive/$BRANCH.tar.gz" | tar xz -C "$TMP_DIR"
SOURCE_DIR="$TMP_DIR/ulk-$BRANCH"
echo -e "  ${GREEN}✓${NC} Sources téléchargées"

COMMANDS_SOURCE="$SOURCE_DIR/commands"
if [ ! -d "$COMMANDS_SOURCE" ]; then
    echo "  ✗ Impossible d'extraire les commandes" >&2
    exit 1
fi

# ── Compiler si pas de binaire pré-compilé ────────────────────────────────────

if [ "$USE_BINARY" != "true" ]; then
    if command -v go > /dev/null 2>&1; then
        echo -e "  ${DIM}→${NC} Compilation depuis les sources (Go $(go version | awk '{print $3}'))..."
        mkdir -p "$SOURCE_DIR/bin"
        (cd "$SOURCE_DIR/cmd/ulk" && go build -o "$SOURCE_DIR/bin/ulk" .) 2>/dev/null
        cp "$SOURCE_DIR/bin/ulk" "$TMP_DIR/ulk"
        echo -e "  ${GREEN}✓${NC} Compilation réussie"
    else
        echo "  ✗ Go non installé et aucun binaire pré-compilé disponible." >&2
        echo "    Installer Go (https://go.dev/dl/) puis relancer." >&2
        exit 1
    fi
fi

# ── Copier les commandes ──────────────────────────────────────────────────────

mkdir -p "$CLAUDE_COMMANDS"

# Nettoyage legacy
for target in "$CLAUDE_COMMANDS/woodman" "$CLAUDE_COMMANDS/wm" "$ULK_DIR"; do
    [ -e "$target" ] || [ -L "$target" ] && rm -rf "$target"
done

cp -r "$COMMANDS_SOURCE" "$ULK_DIR"
echo -e "  ${GREEN}✓${NC} Commandes installées"

# Subagents
AGENTS_SOURCE="$SOURCE_DIR/.claude/agents"
if [ -d "$AGENTS_SOURCE" ]; then
    mkdir -p "$CLAUDE_AGENTS"
    for agent_file in "$AGENTS_SOURCE"/*.md; do
        [ -f "$agent_file" ] || continue
        cp "$agent_file" "$CLAUDE_AGENTS/ulk-$(basename "$agent_file")"
    done
    echo -e "  ${GREEN}✓${NC} Subagents mémoire installés"
fi

# Skills
SKILLS_SOURCE="$SOURCE_DIR/skills"
CLAUDE_SKILLS="$HOME/.claude/skills"
if [ -d "$SKILLS_SOURCE" ]; then
    mkdir -p "$CLAUDE_SKILLS"
    for skill_dir in "$SKILLS_SOURCE"/*/; do
        [ -f "$skill_dir/SKILL.md" ] || continue
        name=$(basename "$skill_dir")
        rm -rf "$CLAUDE_SKILLS/ulk-$name"
        cp -r "$skill_dir" "$CLAUDE_SKILLS/ulk-$name"
    done
    echo -e "  ${GREEN}✓${NC} Skills installés"
fi

# Binaire → bin/ulk dans ULK_DIR (pour les wrappers shell)
mkdir -p "$ULK_DIR/../../../bin" 2>/dev/null || true
cp "$TMP_DIR/ulk" "$ULK_DIR/ulk-bin"
chmod +x "$ULK_DIR/ulk-bin"

# Version
VERSION=$(curl -s "https://api.github.com/repos/$REPO/commits/$BRANCH" 2>/dev/null | grep '"sha"' | head -1 | cut -d'"' -f4 | cut -c1-7 || echo "unknown")
echo "$VERSION" > "$ULK_DIR/.version"
echo "https://github.com/$REPO" > "$ULK_DIR/.source"

echo ""
echo -e "${DIM}─────────────────────────────────────────────────${NC}"
echo ""
echo -e "  ${GREEN}✓${NC} ${BOLD}Installation réussie${NC} ${DIM}(version: $VERSION)${NC}"
echo ""
echo -e "  ${DIM}Point d'entrée :${NC}  ${CYAN}/ulk:bruce${NC}"
echo -e "  ${DIM}Vérifier :${NC}        ${CYAN}ulk verify${NC} ${DIM}(si ulk est dans \$PATH)${NC}"
echo ""
