# ulk-tui - Démonstration Visuelle

Voici ce que vous verrez en lançant le dashboard TUI.

---

## Lancement

```bash
cd ulk-tui
./run.sh
```

---

## Interface

### Vue Complète

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ 🐺 ulk Diagnostic Dashboard  ✓  59 skills detected                        │
└─────────────────────────────────────────────────────────────────────────────┘
┌─ Skills by Category ──────────────┬─ Recent Activity ─────────────────────┐
│                                   │                                        │
│ Agents     ━━━━━━━━━━  59/59 [100%] │ 10:42  ✓ bruce invoked successfully   │
│ Frontend   ━━━━━━━░░░   7/10 [ 70%] │ 10:38  ✓ spec-writer completed (2.3s) │
│ Analyze    ━━━━━░░░░░   5/10 [ 50%] │ 10:35  ⚠ robocop: python3 not found   │
│ Deploy     ━━━━━░░░░░   5/10 [ 50%] │ 10:30  ✓ Installation verified        │
│ Test       ━━░░░░░░░░   2/10 [ 20%] │                                        │
│                                   │                                        │
│                                   │                                        │
│                                   │                                        │
│                                   │                                        │
└───────────────────────────────────┴────────────────────────────────────────┘
┌─────────────────────────────────────────────────────────────────────────────┐
│     [r] Refresh  [d] Details  [↑↓] Navigate  [Enter] Select  [q] Quit     │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Palette de Couleurs (Nord Theme)

**Header** :
- 🐺 Logo et titre en bleu clair (NORD8)
- ✓ Statut en vert (NORD14) si Healthy
- Texte en blanc cassé (NORD4)
- Fond noir (NORD0)

**Panel Catégories** :
- Barres de progression : ━━━━━━━━━━ (bleu si sélectionné)
- Sélection active : Fond gris (NORD1) + texte en gras
- Texte normal : Blanc cassé (NORD4)

**Panel Activité** :
- ✓ : Vert (NORD14) - Succès
- ⚠ : Jaune (NORD13) - Warning
- ✗ : Rouge (NORD11) - Erreur
- Timestamps : Gris (NORD3)

**Footer** :
- Raccourcis en bleu clair (NORD8) + gras
- Fond noir (NORD0)

---

## Navigation

### Touches Disponibles

| Touche | Action | Effet |
|--------|--------|-------|
| `↑` | Monter | Sélectionne la catégorie précédente |
| `↓` | Descendre | Sélectionne la catégorie suivante |
| `r` | Refresh | Rescanne l'installation ulk |
| `d` | Details | Toggle le mode détails (TODO) |
| `Enter` | Select | Active le mode détails |
| `q` | Quit | Quitte le TUI proprement |

### Exemple de Navigation

1. **Démarrage** : Cursor sur "Agents"
   ```
   Agents     ━━━━━━━━━━  59/59 [100%]  ← Sélectionné (fond gris, texte gras)
   Frontend   ━━━━━━━░░░   7/10 [ 70%]
   ```

2. **Appui sur ↓** : Cursor sur "Frontend"
   ```
   Agents     ━━━━━━━━━━  59/59 [100%]
   Frontend   ━━━━━━━░░░   7/10 [ 70%]  ← Sélectionné
   ```

3. **Appui sur r** : Écran clignote brièvement
   ```
   Refreshing...
   ```
   Puis retour au dashboard avec données mises à jour

4. **Appui sur q** : Sortie propre
   ```
   Terminal restauré
   ```

---

## Statuts Visuels

### Status Global (Header)

| Compteur | Icône | Couleur | Signification |
|----------|-------|---------|---------------|
| > 50 skills | ✓ | Vert | Healthy |
| 20-50 skills | ⚠ | Jaune | Warning |
| < 20 skills | ✗ | Rouge | Error |

### Status Catégories

Basé sur le pourcentage de remplissage :
- **≥ 70%** : Status Healthy (vert)
- **30-69%** : Status Warning (jaune)
- **< 30%** : Status Error (rouge)

### Barres de Progression

```
━━━━━━━━━━  100%  (10/10 caractères remplis)
━━━━━━━░░░   70%  (7/10 caractères remplis)
━━━━━░░░░░   50%  (5/10 caractères remplis)
━━░░░░░░░░   20%  (2/10 caractères remplis)
```

---

## Scénarios d'Utilisation

### Scénario 1 : Vérification Rapide

```bash
./run.sh
# Voir le statut global
# Appuyer sur q pour quitter
```

**Temps** : 2 secondes

### Scénario 2 : Vérification Détaillée

```bash
./run.sh
# Naviguer avec ↑↓
# Voir chaque catégorie
# Vérifier l'activité récente
# Appuyer sur q
```

**Temps** : 10-30 secondes

### Scénario 3 : Monitoring Continu (TODO: v0.2.0)

```bash
./run.sh
# Le dashboard se refresh automatiquement toutes les 5s
# Surveiller les changements
# Appuyer sur q pour quitter
```

**Temps** : Continu

---

## Détection Automatique

### Au Démarrage

Le TUI scanne automatiquement :
```bash
~/.claude/commands/ulk/agents/*.md     → 59 fichiers
~/.claude/commands/ulk/frontend/*.md   →  7 fichiers
~/.claude/commands/ulk/analyze/*.md    →  5 fichiers
~/.claude/commands/ulk/deploy/*.md     →  5 fichiers
~/.claude/commands/ulk/test/*.md       →  2 fichiers
```

### Après Refresh (r)

Rescanne les mêmes dossiers et met à jour :
- Compteurs
- Barres de progression
- Status global
- Status par catégorie

---

## Cas d'Erreur

### ulk Non Installé

Si `~/.claude/commands/ulk/` n'existe pas :
```
┌─────────────────────────────────────────────────────────────┐
│ 🐺 ulk Diagnostic Dashboard  ✗  0 skills detected         │
└─────────────────────────────────────────────────────────────┘
┌─ Skills by Category ──────────┬─ Recent Activity ─────────┐
│                               │                            │
│ Agents     ░░░░░░░░░░   0/59 │ Error: ulk not installed  │
│ Frontend   ░░░░░░░░░░   0/10 │                            │
│ Analyze    ░░░░░░░░░░   0/10 │                            │
│ Deploy     ░░░░░░░░░░   0/10 │                            │
│ Test       ░░░░░░░░░░   0/10 │                            │
└───────────────────────────────┴────────────────────────────┘

Status: ✗ ERROR - Install ulk first
```

### Installation Partielle

Si seulement 25 agents installés :
```
┌─────────────────────────────────────────────────────────────┐
│ 🐺 ulk Diagnostic Dashboard  ⚠  25 skills detected        │
└─────────────────────────────────────────────────────────────┘

Status: ⚠ WARNING - Incomplete installation
```

---

## Performance

### Temps de Réponse

| Action | Temps |
|--------|-------|
| Démarrage | < 50ms |
| Render frame | < 1ms |
| Refresh (r) | < 100ms |
| Navigation (↑↓) | < 1ms |
| Quit (q) | < 10ms |

### Ressources

| Ressource | Usage |
|-----------|-------|
| CPU | < 1% (idle) |
| Mémoire | ~5 MB |
| Fichiers | 0 (read-only) |

---

## Tips & Tricks

### Raccourcis Rapides

```bash
# Lancement rapide depuis n'importe où
alias ulktui='cd ~/path/to/ulk/ulk-tui && ./run.sh'

# Vérification ultra-rapide
ulktui & sleep 2 && pkill ulk-tui  # Voir pendant 2s puis quitter
```

### Intégration Shell

```bash
# Ajouter au .zshrc ou .bashrc
function ulk-status() {
    cd ~/path/to/ulk/ulk-tui
    ./run.sh
}

# Usage
ulk-status
```

---

## Troubleshooting

### Problème : Caractères mal affichés

**Cause** : Terminal ne supporte pas UTF-8

**Solution** :
```bash
export LANG=en_US.UTF-8
./run.sh
```

### Problème : Couleurs incorrectes

**Cause** : Terminal ne supporte pas 24-bit color

**Solution** : Utiliser un terminal moderne (iTerm2, Alacritty, WezTerm)

### Problème : TUI ne démarre pas

**Erreur** : `Device not configured`

**Solution** : Lancer dans un vrai terminal interactif, pas via script/SSH non-interactive

---

## Comparaison : CLI vs TUI

### CLI (diagnostic-skills.sh)

```
✓ Tests passed: 13/13
Agents: 59
Frontend: 7
...
```

**Avantages** : Scriptable, logs
**Inconvénients** : Statique, pas d'interaction

### TUI (ulk-tui)

```
[Interface interactive colorée]
```

**Avantages** : Interactif, visuel, temps réel
**Inconvénients** : Nécessite terminal

---

## Roadmap Visual

### v0.1.0 (Actuel)

```
┌─ Dashboard ─┬─ Activity ─┐
│ Categories  │ Events     │
└─────────────┴────────────┘
```

### v0.2.0 (Prochainement)

```
┌─ Dashboard ─┬─ Activity ─┐
│ Categories  │ Real Logs  │  ← Logs réels
│ (Watch mode)│            │  ← Auto-refresh
└─────────────┴────────────┘
```

### v0.3.0 (Futur)

```
┌─ Dashboard ─┬─ Activity ─┐
│ Categories  │ Real Logs  │
├─────────────┴────────────┤
│ Agent Launcher           │  ← Nouveau panel
└──────────────────────────┘
```

---

**Essayez maintenant** : `cd ulk-tui && ./run.sh`
