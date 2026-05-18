---
title: Spec — CLI Go ulk v5 — Tour des écrans (UX/TUI)
type: spec
status: done
assigned: shuri
description: Documentation UX complète de toutes les commandes CLI Go ulk v5 — écrans, rendu TUI, fallback CI, glossaire visuel
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-spec-go-cli]]"
priority: low
effort: S
tags: [spec, cli, go, ux, tui, screens]
spec: go-installer-screens
---

# Spec — CLI Go ulk v5 — Tour des écrans

> Captures pas-à-pas de toutes les commandes CLI Go ulk v5.0.0-rc.1.
> Source archivée : `docs/_archive/07-spec-legacy-2026-05-18/installateur-go-ecrans.md` (2026-05-05).

## Sommaire des commandes documentées

| # | Commande | Description |
|---|----------|-------------|
| 1 | `ulk --help` | Aperçu général — 13 commandes disponibles |
| 2 | `ulk install --help` | Tous les flags `--with-*` et comportement |
| 3 | `ulk install` (TUI) | Wizard interactif Bubbletea |
| 4 | `ulk install --dry-run` | Mode simulation — rien n'est écrit |
| 5 | [progress bar] | Barre de progression pendant l'install |
| 6 | `ulk install --audit-only` | Rapport JSON `.ulk-reports/` sans install |
| 7 | `ulk verify` | Vérification post-install |
| 8 | `ulk status` | État courant (texte + JSON) |
| 9 | `ulk doctor` | Diagnostic + auto-fix |
| 10 | `ulk check [--impact]` | CLIs détectées + skills + impact agents |
| 11 | `ulk update [--check]` | Mise à jour sources (SHA256 buckets) |
| 12 | `ulk self-update [--check]` | Mise à jour binaire (SHA256 checksums.txt) |
| 13 | `ulk migrate` | Migration schema state.json |
| 14 | `ulk rollback [--dry-run]` | Retour arrière installation précédente |
| 15 | `ulk uninstall [--module | --all]` | Désinstallation |
| 16 | `ulk completion <shell>` | Autocomplétion bash/zsh/fish/powershell |
| 17 | `ulk ma <agent> <prompt>` | Managed Agents SSE stream |

## Éléments clés du wizard TUI (§3)

```
ulk — Select modules to install

▶ ●  Figma Skills               [curseur rose · vert actif]
      figma-use · implement-design · code-connect…
  ●  Swift Skills
  ●  Flutter Skills
  ○  VPS Agents                 [gris désactivé]
  ○  Agent Teams (exp)          [orange "(exp)"]
  …

↑/↓  navigate   space  toggle   a  toggle all   enter  confirm   q  cancel
```

## Légende symboles TUI

| Symbole | Signification |
|---------|--------------|
| `✓` | OK / activé / passed |
| `✗` | Failed / erreur |
| `○` | Désactivé / non installé |
| `⚡` | Auto-fixed |
| `▶ ` | Curseur TUI |
| `█` / `░` | Barre progression (rempli / vide) |
| `(exp)` | Module expérimental |

## Codes couleur Lipgloss

| Couleur | Usage |
|---------|-------|
| Rose 205 | Titres, headers |
| Rose 212 | Curseurs, étapes courantes |
| Vert 42 | Sélections actives, succès |
| Gris 240 | Désactivés, secondaire |
| Orange 214 | Marqueurs expérimentaux |
| Rouge 196 | Erreurs (verify ✗) |

## Flux complet utilisateur

```
1. brew install izo/tap/ulk    (ou télécharger binaire)
2. ulk --help                  voir les commandes
3. ulk install                 wizard interactif → install
4. ulk verify                  vérifier que tout est OK
5. ulk status                  voir les modules activés

── usage régulier ─────────────────────────
6. ulk update --check          vérifier les màj sources
7. ulk update                  appliquer si dispo
8. ulk doctor                  diagnostic santé

── maintenance binaire ────────────────────
9. ulk self-update --check     check nouvelle version
10. ulk self-update            upgrade binaire (SHA256 verif)

── récupération ───────────────────────────
11. ulk rollback               annuler dernière install
12. ulk migrate                màj schema state.json
13. ulk uninstall --all        tout supprimer
```

## Fallback CI non-interactif

Format CI/CD friendly (équivalent `--no-tui`) :

```
[ 10%] Compiling agents
[ 20%] Creating ~/.claude directories
[ 33%] Copying subagents
[ 47%] Installing skill — figma-skills
[ 73%] Installing hook — rtk-hook
[100%] Done
✓ Installed ulk v5.0.0-rc.1 — 7 modules enabled
```

> Le wizard Bubbletea est skippé automatiquement si non-interactif ou pipe.

## Liens

- Spec narrative : [[2026-05-18-spec-go-cli]]
- Source CLI : `framework/cli/`
- Release : https://github.com/izo/Ulk/releases/tag/v5.0.0-rc.1
