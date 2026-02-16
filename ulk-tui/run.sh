#!/usr/bin/env bash
# Lancement rapide du dashboard ulk-tui

set -e

# Couleurs
CYAN='\033[0;36m'
GREEN='\033[0;32m'
NC='\033[0m'

echo -e "${CYAN}🐺 ulk-tui Dashboard${NC}"
echo ""

# Vérifier que ulk est installé
if [ ! -d "$HOME/.claude/commands/ulk" ]; then
    echo "⚠️  ulk n'est pas installé"
    echo "   Lancez ./install.sh depuis le repo principal"
    exit 1
fi

# Build si nécessaire
if [ ! -f "target/release/ulk-tui" ]; then
    echo "📦 Build du projet..."
    cargo build --release
    echo ""
fi

echo -e "${GREEN}✓${NC} Lancement du dashboard..."
echo ""

# Lancer le TUI
./target/release/ulk-tui
