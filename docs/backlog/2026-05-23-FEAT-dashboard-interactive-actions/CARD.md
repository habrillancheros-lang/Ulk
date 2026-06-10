---
title: "ulk dashboard — Actions interactives (toggle modules, install CLI, supprimer skill)"
type: feature
status: done
completed: 2026-05-23
priority: critical
assigned: izo
created: 2026-05-23
edited: 2026-06-04
parent: "[[2026-05-23-SPEC-ulk-dashboard-companion-v1]]"
description: Rendre le dashboard actionnable — toggle modules on/off, installer les CLIs manquantes, supprimer des skills — avec confirmation dialogs et logs streaming via tea.ExecProcess.
---

# ulk dashboard — Actions interactives

## Contexte

Le dashboard v0 est lecture seule. L'utilisateur voit ce qui est installé ou manquant, mais doit quitter le dashboard et taper des commandes manuellement pour agir. Friction inutile pour les actions courantes.

---

## Actions à implémenter

### A1 — Toggle module ON (onglet Modules)

**Déclencheur** : touche `Enter` ou `Space` sur un module désactivé (marqué `○`)

**Flow** :

```
Sélectionner module désactivé
→ [Enter/Space] → Confirm dialog :
    "Activer le module 'caveman-output' ?"
    "Commande : ./install.sh --with-caveman-output"
    "[y] Installer  [Esc] Annuler"
→ [y] → tea.ExecProcess("bash", "-c", "./install.sh --with-<module>")
    → Logs streaming dans le terminal
    → Fin → snapshotMsg (refresh auto)
    → Module apparaît en ✓ dans la liste
```

**Point d'attention** : `install.sh` doit être dans le répertoire du repo ulk. Résoudre le chemin via `ULK_REPO` ou par détection (même heuristique que pour registry.json). Si non trouvé : afficher message + hint pour définir `ULK_REPO`.

**Alternative si `install.sh` introuvable** : `ulk install --with-<module>` (même commande, via la CLI Go compilée).

### A2 — Toggle module OFF (onglet Modules)

**Déclencheur** : touche `Enter` ou `Space` sur un module activé (marqué `✓`)

**Complexité** : pas de commande `ulk uninstall-module` aujourd'hui. Deux approches :

| Approche | Pour | Contre |
|----------|------|--------|
| **`ulk clean --module <name>`** si implémenté | Propre, géré par le CLI | À implémenter côté Go |
| **Suppression ciblée des fichiers** | Faisable maintenant | Nécessite de connaître les fichiers du module |

**Recommandation** : implémenter `ulk clean --module <name>` côté CLI Go (scope réduit — liste les fichiers d'un module et les supprime). C'est 50 lignes de Go et ça rend l'action propre. Alternative court-terme : désactiver le toggle OFF pour les modules qui n'ont pas de mécanisme de suppression connu, et afficher un message "Retirer ce module manuellement : …".

**Confirm dialog obligatoire** :

```
"Désactiver le module 'caveman-output' ?"
"Cela supprimera : ~/.claude/skills/caveman-output/"
"⚠ Cette action est irréversible sans réinstallation."
"[y] Désactiver  [Esc] Annuler"
```

### A3 — Install CLI manquante (onglet CLIs)

**Déclencheur** : touche `i` sur une CLI marquée `✗`

**Source** : `cli-registry.json` — champ `install` (à ajouter si absent) :

```json
{
  "cmd": "rtk",
  "install": {
    "macos": "brew install rtk",
    "linux": "curl -fsSL https://raw.githubusercontent.com/rtk-ai/rtk/master/install.sh | sh",
    "windows": "winget install rtk"
  }
}
```

**Flow** :

```
[i] sur CLI manquante
→ Confirm dialog :
    "Installer 'rtk' (Rust Token Killer) ?"
    "Commande : brew install rtk"
    "[y] Installer  [Esc] Annuler"
→ [y] → tea.ExecProcess(commande d'install selon runtime.GOOS)
    → Logs streaming
    → Fin → probe PATH pour vérifier l'install
    → Ligne passe de ✗ à ✓ avec version détectée
```

### A4 — Supprimer skill (onglet Skills)

**Déclencheur** : touche `d` (delete) sur une skill dans la liste

**Flow** :

```
[d] sur skill sélectionnée
→ Confirm dialog :
    "Supprimer la skill 'ux-writing' ?"
    "Cela supprimera : ~/.claude/skills/ux-writing/"
    "⚠ Cette action est irréversible. Réinstaller via : ulk skills update"
    "[y] Supprimer  [Esc] Annuler"
→ [y] → os.RemoveAll(skillPath)  // pas de process externe nécessaire
    → Refresh snapshot
    → Skill disparaît de la liste
```

### A5 — Mise à jour ulk (Overview tab)

**Déclencheur** : touche `u` dans Overview (uniquement si badge `↑` visible)

**Flow** :

```
[u] si ulk update dispo
→ Confirm dialog :
    "Mettre à jour ulk v6.2.1 → v6.3.0 ?"
    "Commande : git pull && ./install.sh"
    "[y] Mettre à jour  [Esc] Annuler"
→ [y] → tea.ExecProcess("bash", "-c", "cd $ULK_REPO && git pull && ./install.sh")
    → Logs streaming (git pull + install)
    → Fin → refresh snapshot complet
```

---

## Implémentation du confirm dialog

```go
// Dans le Model existant
type Model struct {
    // ... existant ...
    confirm *confirmDialog
}

type confirmDialog struct {
    title      string
    body       string    // description de l'action + commande qui sera exécutée
    warning    string    // optionnel, en rouge
    confirmKey string    // "y" par défaut
    onConfirm  tea.Cmd
}

// Dans Update()
case tea.KeyMsg:
    if m.confirm != nil {
        switch msg.String() {
        case "y", "Y", "enter":
            cmd := m.confirm.onConfirm
            m.confirm = nil
            return m, cmd
        case "n", "esc", "ctrl+c":
            m.confirm = nil
        }
        return m, nil  // absorber toutes les autres touches pendant le dialog
    }
    // ... navigation normale ...

// Dans View()
if m.confirm != nil {
    return renderOverlay(m.renderTabs() + "\n" + m.renderContent(), renderConfirmDialog(m.confirm))
}
```

**Rendu overlay** :

```go
func renderConfirmDialog(d *confirmDialog) string {
    width := 60
    content := styleTitle.Render(d.title) + "\n\n" +
               d.body + "\n"
    if d.warning != "" {
        content += "\n" + styleFail.Render("⚠ " + d.warning)
    }
    content += "\n\n" + styleOK.Render("[y] Confirmer") + "  " + styleMuted.Render("[Esc] Annuler")
    
    return lipgloss.NewStyle().
        Border(lipgloss.RoundedBorder()).
        BorderForeground(cMauve).
        Padding(1, 2).
        Width(width).
        Render(content)
}
```

---

## Mise à jour de la help bar

```
tab/←→ navigate · ↑↓/jk scroll · Enter action · d delete · i install · u update · r refresh · q quit
```

Help contextuelle : changer le texte selon l'onglet actif (Modules : "Enter toggle", CLIs : "i install missing", Skills : "d delete").

---

## Bindings clavier résumé

| Touche | Onglet | Action |
|--------|--------|--------|
| `Enter` / `Space` | Modules | Toggle module (on si off, confirmation si on) |
| `i` | CLIs | Installer CLI manquante sélectionnée |
| `d` | Skills, MCPs | Supprimer/retirer l'item sélectionné |
| `u` | Overview, CLIs, Skills | Mettre à jour (si badge `↑` présent) |
| `y` / `Enter` | Confirm dialog | Confirmer l'action |
| `n` / `Esc` | Confirm dialog | Annuler |

---

## Critères de done

- [ ] `confirmDialog` struct + rendu overlay
- [ ] Toggle module ON via `install.sh --with-<module>` avec ExecProcess
- [ ] Toggle module OFF via `ulk clean --module` (ou message "non supporté" si commande absente)
- [ ] Install CLI manquante : lecture `install.macos/linux/windows` depuis cli-registry.json
- [ ] Supprimer skill : `os.RemoveAll` + confirmation
- [ ] Mise à jour ulk : `git pull && install.sh` via ExecProcess
- [ ] Help bar mise à jour (contextuelle par onglet)
- [ ] Refresh snapshot automatique après chaque action réussie
- [ ] Aucune action destructive sans confirm dialog (testé)
- [ ] Tests : confirm dialog (absorb touches), flow toggle, flow delete

## Changelog

- 2026-05-23 · mathieu (61) · création
