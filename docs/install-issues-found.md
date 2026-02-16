# Problèmes Identifiés dans install.sh

## 1. Nom Incorrect de Bruce (Critique ⚠️)

**Ligne 263** : Affiche un nom de skill incorrect

```bash
echo -e "  ${DIM}Point d'entree${NC}   ${CYAN}/ulk:agents:bruce${NC}"
```

**Problème** : Le skill s'appelle `ulk:agents:25-bruce`, pas `ulk:agents:bruce`

**Impact** : Induit l'utilisateur en erreur après l'installation

## 2. Comptage Incorrect des Fichiers

**Lignes 240-245** : Ne compte pas correctement si agents/ est un symlink

```bash
AGENT_COUNT=$(find "$COMMANDS_SOURCE/agents" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
```

**Problème** : `find` sans `-L` ne suit pas les symlinks

**Impact** : Affiche 0 fichiers alors qu'il y en a 59

## 3. Messages d'Usage Incomplets

**Lignes 262-278** : Ne mentionne pas les invocations alternatives

**Manque** :
- Invocation en langage naturel ("bruce")
- Référence au diagnostic script
- Lien vers la documentation détaillée

## 4. Pas de Vérification Post-Installation

**Manque** : Aucune vérification que l'installation a réussi

**Recommandation** : Compter les fichiers installés dans `~/.claude/commands/ulk/`

## 5. Agent Teams: Python Hard-Coded

**Lignes 222-236** : Utilise `python3` sans vérifier s'il existe

**Problème** : Échoue silencieusement si Python n'est pas installé

**Impact** : L'option `--with-teams` peut ne pas fonctionner

## 6. Pas d'Option --verify

**Manque** : Pas d'option pour vérifier l'installation sans réinstaller

**Recommandation** : Ajouter `./install.sh --verify` qui lance le diagnostic
