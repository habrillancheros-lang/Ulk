# Troubleshooting : Skills ulk Non Détectés

## Vérifications Rapides

### 1. Vérifier l'Installation

```bash
# Les fichiers doivent exister dans ~/.claude/commands/ulk/
ls -la ~/.claude/commands/ulk/agents/ | grep bruce

# Résultat attendu :
# lrwxr-xr-x  ... 25-bruce.md -> ...
# lrwxr-xr-x  ... bruce.md -> ...
```

### 2. Tester les Symlinks

```bash
# Les symlinks doivent pointer vers des fichiers valides
head -3 ~/.claude/commands/ulk/agents/bruce.md

# Résultat attendu : frontmatter YAML
# ---
# name: bruce
# type: custom-command
```

### 3. Forcer le Rechargement des Skills

Claude Code peut avoir besoin de recharger sa liste de skills après installation :

```bash
# Option 1 : Redémarrer Claude Code complètement
# Quitter l'application et la relancer

# Option 2 : Nettoyer le cache (si applicable)
rm -rf ~/.claude/cache/ 2>/dev/null

# Option 3 : Réinstaller
cd /path/to/ulk
./uninstall.sh --force
./install.sh
```

### 4. Vérifier les Permissions

```bash
# Les fichiers doivent être lisibles
ls -l ~/.claude/commands/ulk/agents/bruce.md

# Si les permissions sont incorrectes :
chmod 644 ~/.claude/commands/ulk/agents/*.md
```

## Problèmes Courants

### Symptôme : "Skill not found" lors de l'invocation

**Cause possible** : Le nom du skill est incorrect.

**Solution** :
```bash
# ❌ Incorrect
/ulk:agents:bruce

# ✅ Correct (avec préfixe numérique)
ulk:agents:25-bruce

# ✅ Alternatif (sans slash, via Skill tool)
ulk:agents:bruce
```

**Vérification** :
Dans Claude Code, demander : "liste tous les skills ulk disponibles" ou vérifier manuellement la liste des skills dans l'interface.

### Symptôme : Installation réussie mais skills invisibles

**Cause possible** : Claude Code n'a pas détecté les nouveaux fichiers.

**Solution** :
1. Redémarrer complètement Claude Code
2. Vérifier que `~/.claude/commands/` existe et est accessible
3. Vérifier qu'aucun fichier `.gitignore` ou `.claudeignore` ne bloque le dossier ulk

```bash
# Vérifier qu'il n'y a pas de fichier de blocage
find ~/.claude/commands/ulk -name ".claudeignore" -o -name ".gitignore"
```

### Symptôme : Certains skills fonctionnent, d'autres non

**Cause possible** : Symlinks corrompus ou chemins relatifs incorrects.

**Solution** :
```bash
# Vérifier tous les symlinks
find ~/.claude/commands/ulk -type l -exec ls -l {} \;

# Recréer les symlinks si nécessaire
cd /path/to/ulk
./uninstall.sh --force
./install.sh
```

### Symptôme : "Permission denied" lors de l'invocation

**Cause possible** : Permissions de fichiers incorrectes.

**Solution** :
```bash
# Corriger les permissions récursivement
chmod -R u+r ~/.claude/commands/ulk/
```

## Diagnostic Complet

Exécutez ce script pour obtenir un diagnostic complet :

```bash
#!/bin/bash
# diagnostic-ulk-skills.sh

echo "=== Diagnostic Skills ulk ==="
echo ""

echo "1. Vérification de l'installation"
if [ -d ~/.claude/commands/ulk ]; then
    echo "   ✅ Dossier ulk existe"
else
    echo "   ❌ Dossier ulk n'existe pas"
    echo "   → Lancez ./install.sh"
    exit 1
fi

echo ""
echo "2. Nombre de fichiers agents"
AGENT_COUNT=$(ls -1 ~/.claude/commands/ulk/agents/*.md 2>/dev/null | wc -l | tr -d ' ')
echo "   📊 $AGENT_COUNT fichiers .md trouvés"

if [ "$AGENT_COUNT" -lt 20 ]; then
    echo "   ⚠️  Nombre anormalement bas (attendu: 50+)"
fi

echo ""
echo "3. Vérification des symlinks principaux"
for file in bruce.md 25-bruce.md spec-writer.md robocop.md; do
    if [ -L ~/.claude/commands/ulk/agents/$file ]; then
        TARGET=$(readlink ~/.claude/commands/ulk/agents/$file)
        if [ -f ~/.claude/commands/ulk/agents/$file ]; then
            echo "   ✅ $file → $TARGET (OK)"
        else
            echo "   ❌ $file → $TARGET (BRISÉ)"
        fi
    else
        echo "   ❌ $file : N'existe pas ou n'est pas un symlink"
    fi
done

echo ""
echo "4. Test de lecture"
if head -3 ~/.claude/commands/ulk/agents/bruce.md | grep -q "name: bruce"; then
    echo "   ✅ Fichiers lisibles et valides"
else
    echo "   ❌ Problème de lecture ou format invalide"
fi

echo ""
echo "5. Permissions"
PERMS=$(ls -l ~/.claude/commands/ulk/agents/bruce.md | cut -d' ' -f1)
echo "   📋 Permissions: $PERMS"
if [[ "$PERMS" =~ ^l.*r ]]; then
    echo "   ✅ Lisible"
else
    echo "   ⚠️  Peut-être non lisible"
fi

echo ""
echo "=== Fin du diagnostic ==="
echo ""
echo "Si tous les tests sont ✅ mais les skills ne sont pas détectés :"
echo "1. Redémarrez Claude Code complètement"
echo "2. Attendez 10-15 secondes après le redémarrage"
echo "3. Testez l'invocation : ulk:agents:25-bruce"
```

## Contacter le Support

Si aucune de ces solutions ne fonctionne :

1. **Créer un rapport de diagnostic** :
   ```bash
   # Générer un rapport
   ./diagnostic-ulk-skills.sh > diagnostic-report.txt

   # Ajouter la liste des skills Claude Code
   # (depuis l'interface Claude Code)
   ```

2. **Informations à fournir** :
   - Sortie du script de diagnostic
   - Liste des skills détectés par Claude Code
   - Version de Claude Code utilisée
   - Système d'exploitation (macOS/Linux)
   - Méthode d'installation utilisée (symlink/copy)

3. **Où rapporter** :
   - GitHub Issues : https://github.com/izo/ulk/issues
   - Inclure le label `bug` et `skills-detection`

## Notes Techniques

### Comment Claude Code Détecte les Skills

Claude Code scanne récursivement `~/.claude/commands/` à la recherche de fichiers `.md` avec un frontmatter YAML valide contenant :
```yaml
---
name: skill-name
type: custom-command
description: ...
---
```

Le nom du skill est généré ainsi :
```
Chemin : ~/.claude/commands/namespace/subfolder/agent-name.md
    ↓
Skill : namespace:subfolder:agent-name
```

### Pourquoi Deux Fichiers par Agent ?

Le repo ulk crée intentionnellement deux symlinks :
- `NN-agent-name.md` : Nom complet avec séquence numérique
- `agent-name.md` : Raccourci sans préfixe

Les deux pointent vers le même fichier source dans `agents/`.

**Avantage** : Flexibilité d'invocation
- Utilisateurs expérimentés : "ulk:agents:25-bruce" (prévisible)
- Utilisateurs occasionnels : "bruce" (plus simple)

### Cache et Rechargement

Claude Code peut cacher la liste des skills pour améliorer les performances.
Si vous modifiez/ajoutez des skills :
1. Redémarrez Claude Code
2. Ou attendez quelques minutes que le cache expire

---

**Dernière mise à jour** : 2026-02-16
**Statut** : Documentation complète
