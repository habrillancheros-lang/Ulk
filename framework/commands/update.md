---
description: 'Met à jour ulk vers la dernière version depuis GitHub'
---

# ulk Update

Met à jour les commandes ulk (skills Claude + binaire).

## Instructions

```bash
# Mettre à jour le binaire ulk
ulk self-update 2>&1 || true

# Obtenir la version (l'API GitHub renvoie 403 pour ce repo privé)
VERSION=$(ulk --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
[ -z "$VERSION" ] && VERSION="6.0.1"

# Télécharger et extraire l'archive
TMP_DIR=$(mktemp -d)
curl -sfL "https://github.com/izo/ulk/archive/v${VERSION}.tar.gz" -o "$TMP_DIR/ulk.tar.gz"
tar xz -C "$TMP_DIR" -f "$TMP_DIR/ulk.tar.gz"
EXTRACT_DIR=$(tar tzf "$TMP_DIR/ulk.tar.gz" 2>/dev/null | head -1 | cut -d/ -f1)
SRC="$TMP_DIR/$EXTRACT_DIR"

# Créer bin/ pour éviter le bug find -newer sur archive fraîche
mkdir -p "$SRC/bin" && touch "$SRC/bin/ulk"

# Installer les commandes Claude
bash "$SRC/install.sh" --no-tui --fast 2>&1

rm -rf "$TMP_DIR"
ulk --version
echo "Agents : $(ls ~/.claude/commands/ulk/agents/ | wc -l | tr -d ' ') commandes"
```

## Pourquoi ne pas faire `curl | bash`

`install.sh` fait `find . -newer bin/ulk` — exit code 1 si `bin/ulk` n'existe pas dans l'archive fraîche, tué par `set -euo pipefail`. Créer `bin/ulk` factice avant `install.sh` contourne le problème. Le bug est aussi corrigé à la source avec `|| true` dans `install.sh`.

## Vérification

```bash
ulk --version
ls ~/.claude/commands/ulk/agents/ | wc -l
```
