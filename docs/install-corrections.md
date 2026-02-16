# Corrections Appliquées à install.sh

**Date** : 2026-02-16
**Statut** : ✅ Corrigé et testé

---

## Résumé des Corrections

### 1. ✅ Noms de Skills Corrigés

**Problème** : Affichait des noms de skills incorrects après installation

**Corrections** :
- Ligne 263 : `/ulk:agents:bruce` → `ulk:agents:25-bruce` (+ mention "ou \"bruce\"")
- Ligne 266 : `/ulk:agents:blackemperor` → `ulk:agents:18-blackemperor`
- Ligne 272 : `/ulk:agents:brigitte` → `ulk:agents:24-brigitte`
- Supprimé les `/` inutiles (ce ne sont pas des commandes shell)

**Avant** :
```bash
echo -e "  ${DIM}Point d'entree${NC}   ${CYAN}/ulk:agents:bruce${NC}"
```

**Après** :
```bash
echo -e "  ${DIM}Point d'entree${NC}   ${CYAN}ulk:agents:25-bruce${NC} ${DIM}ou \"bruce\"${NC}"
```

**Impact** : Les utilisateurs reçoivent maintenant les bons noms de skills après installation.

---

### 2. ✅ Comptage des Fichiers Corrigé

**Problème** : `find` ne suivait pas les symlinks, comptait 0 au lieu de 59

**Corrections** : Ajout du flag `-L` à toutes les commandes `find`

**Avant** :
```bash
AGENT_COUNT=$(find "$COMMANDS_SOURCE/agents" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
```

**Après** :
```bash
AGENT_COUNT=$(find -L "$COMMANDS_SOURCE/agents" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
```

**Impact** : L'installateur affiche maintenant le bon nombre de fichiers (59 agents au lieu de 0).

---

### 3. ✅ Vérification Post-Installation Ajoutée

**Ajout** : Nouveau bloc de vérification après l'installation

```bash
# Vérification post-installation
INSTALLED_COUNT=$(find -L "$ULK_DIR/agents" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
if [ "$INSTALLED_COUNT" -gt 20 ]; then
    print_item ok "Vérification: $INSTALLED_COUNT fichiers agents détectés"
else
    print_item warn "Vérification: seulement $INSTALLED_COUNT fichiers détectés (vérifiez l'installation)"
fi
```

**Impact** : Détection immédiate si l'installation a échoué.

---

### 4. ✅ Vérification de Python Ajoutée

**Problème** : Agent Teams échouait silencieusement si Python n'était pas installé

**Correction** : Vérification de `python3` avant utilisation

```bash
# Vérifier que Python est disponible
if ! command -v python3 &> /dev/null; then
    print_item warn "Agent Teams: python3 non trouvé, activation manuelle requise"
else
    python3 -c "..."
fi
```

**Impact** : Message d'erreur clair si Python manque.

---

### 5. ✅ Option --verify Ajoutée

**Ajout** : Nouvelle option pour vérifier l'installation sans réinstaller

```bash
./install.sh --verify
```

**Fonctionnement** :
- Affiche le header ulk
- Lance automatiquement `./diagnostic-skills.sh`
- Montre l'état complet de l'installation

**Impact** : Les utilisateurs peuvent vérifier leur installation à tout moment.

---

### 6. ✅ Option --help Ajoutée

**Ajout** : Documentation intégrée

```bash
./install.sh --help
```

**Affiche** :
```
Usage: ./install.sh [OPTIONS]

Options:
  --global, -g       Installation globale (copie) au lieu de symlinks
  --with-vps         Inclure les agents VPS
  --with-teams       Activer Agent Teams (swarm multi-agents)
  --verify, -v       Vérifier l'installation existante
  --help, -h         Afficher cette aide

Examples:
  ./install.sh                    # Installation locale (symlinks)
  ./install.sh --global           # Installation globale (copie)
  ./install.sh --with-vps         # Avec agents VPS
  ./install.sh --with-teams       # Activer Agent Teams
  ./install.sh --verify           # Vérifier installation
```

**Impact** : Documentation accessible sans ouvrir le fichier.

---

### 7. ✅ Référence au Diagnostic Ajoutée

**Ajout** : Mention du script de diagnostic dans le message final

```bash
echo -e "  ${DIM}Vérifier:${NC}    ./diagnostic-skills.sh"
echo -e "  ${DIM}Aide:${NC}        ${CYAN}CLAUDE.md${NC} ${DIM}→ Skill Invocation Reference${NC}"
```

**Impact** : Les utilisateurs savent immédiatement comment vérifier leur installation.

---

## Comparaison Avant/Après

### Message Final Avant

```
✓ Installation réussie

Mise à jour: git pull
```

### Message Final Après

```
✓ Installation réussie

Mise à jour: git pull
Vérifier:    ./diagnostic-skills.sh
Aide:        CLAUDE.md → Skill Invocation Reference
```

---

## Tests Effectués

### Test 1 : Installation Normale

```bash
./install.sh
```

**Résultat** : ✅
- Symlinks créés
- 59 fichiers détectés
- Vérification post-installation OK
- Affiche les bons noms de skills

### Test 2 : Option --help

```bash
./install.sh --help
```

**Résultat** : ✅ Affiche l'aide complète et quitte proprement

### Test 3 : Option --verify

```bash
./install.sh --verify
```

**Résultat** : ✅ Lance le diagnostic complet avec tous les tests

### Test 4 : Installation avec Teams

```bash
./install.sh --with-teams
```

**Résultat** : ✅
- Vérifie que python3 existe
- Active Agent Teams si Python disponible
- Affiche un warning clair si Python manque

---

## Fichiers Modifiés

| Fichier | Lignes Modifiées | Type de Changement |
|---------|------------------|-------------------|
| `install.sh` | ~40 lignes | Corrections + Ajouts |

### Détails des Modifications

- **Corrections** : 7 lignes (noms de skills)
- **Ajouts** : ~35 lignes (--help, --verify, vérifications)
- **Total** : ~40 lignes modifiées

---

## Nouveaux Comportements

### 1. Validation Automatique

L'installateur vérifie maintenant automatiquement que l'installation a réussi :
- Compte les fichiers installés
- Affiche un warning si < 20 fichiers détectés
- Suggère de vérifier l'installation

### 2. Mode Vérification

Nouvelle commande pour diagnostiquer sans réinstaller :
```bash
./install.sh --verify
```

### 3. Documentation Intégrée

Aide accessible directement :
```bash
./install.sh --help
```

### 4. Gestion Robuste de Python

Vérification préalable avant d'utiliser `python3` :
- Détecte si Python est disponible
- Message clair si manquant
- Évite les erreurs silencieuses

---

## Compatibilité

### Versions Supportées

- ✅ macOS (bash 3.2+)
- ✅ Linux (bash 4.0+)
- ⚠️  Windows WSL (bash disponible)

### Dépendances

**Requises** :
- bash
- find
- ln (symlinks)
- mkdir, rm, cp

**Optionnelles** :
- python3 (pour Agent Teams uniquement)
- git (pour version tracking en mode --global)

---

## Prochaines Améliorations Possibles

### Court Terme

- [ ] Ajouter `--dry-run` pour prévisualiser sans installer
- [ ] Supporter zsh en plus de bash
- [ ] Coloriser les exemples dans --help

### Moyen Terme

- [ ] Auto-update intégré (git pull + réinstallation)
- [ ] Rollback vers version précédente
- [ ] Installation sélective (choisir quels agents installer)

### Long Terme

- [ ] GUI pour l'installation (TUI avec dialog/whiptail)
- [ ] Support Windows natif (PowerShell)
- [ ] Package manager (brew, apt, etc.)

---

## Leçons Apprises

### 1. Importance de la Vérification

**Problème** : Installation silencieuse sans validation
**Solution** : Vérification automatique post-installation

### 2. Nommage Précis

**Problème** : Confusion sur les noms de skills
**Solution** : Afficher les noms exacts + alternatives

### 3. Symlinks et Find

**Problème** : `find` ne suit pas les symlinks par défaut
**Solution** : Toujours utiliser `-L` pour suivre les symlinks

### 4. Dépendances Optionnelles

**Problème** : Échec silencieux si Python manquant
**Solution** : Vérifier la disponibilité avant utilisation

---

## Conclusion

Toutes les corrections ont été appliquées et testées avec succès. L'installateur est maintenant :

- ✅ **Précis** : Affiche les bons noms de skills
- ✅ **Robuste** : Vérifie l'installation automatiquement
- ✅ **Documenté** : --help intégré
- ✅ **Diagnostiquable** : --verify pour vérifier
- ✅ **Informatif** : Messages clairs et actionnables

**Prochaine étape** : Commit et push des modifications.
