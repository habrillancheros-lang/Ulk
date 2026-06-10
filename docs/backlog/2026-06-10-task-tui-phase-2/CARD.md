---
title: TUI phase 2 — dashboard faru-aware (J7), découpages god files, tests NO_COLOR/resize/HTML
type: task
status: todo
priority: high
assigned: Mathieu Drouet
created: 2026-06-10
edited: 2026-06-10
source: "docs/audits/backlog-release-tui-2026-06-10.md § 3 + sargeras-2026-06-10 actions #3, #4"
related: 2026-05-18-milestone-tui-didactique, framework/cli/tui/dashboard/model.go, framework/agents/_shared/faru-protocol.md
description: Suite du milestone tui-didactique (J1-J6 livrés et conformes). Le dashboard lit uniquement registry.json statique et ignore le mode faru - sur le repo ulk lui-même, aucune carte du backlog n'apparaît. J7 le rend conscient de l'état projet ; plus découpage des god files et tests de robustesse manquants.
---

# TUI phase 2

> Baseline saine : `go test ./...` vert (7 packages, 120+ tests), J1-J6 conformes au code, TTY-guard et export HTML fonctionnels. Cette carte traite les trous, pas une refonte.

## J7 — Dashboard faru-aware (le 🔴)

`tui/dashboard/model.go:1116-1182` (`loadAgents()`) ne lit que `registry.json`. Solution :
1. **Détection doc-mode** : lire le frontmatter de `CLAUDE.md` projet (`doc-mode: faru|coexist|obsidian`) — même logique que bruce/godspeed (réutiliser/porter la détection de `faru-protocol.md`).
2. **Parser `docs/backlog/*/CARD.md`** (frontmatter YAML : title, type, status, priority) — parseur léger dans `internal/registry` ou nouveau `internal/backlog`, sans dépendance lourde.
3. **Onglet « Backlog »** dans le dashboard TUI + section dans l'export HTML : compteurs par statut (todo/wip/done/blocked/defer), liste des ouvertes triée priorité, P0/P1 surfacés dans la statusline existante.
4. Mode obsidian legacy : conserver la lecture `docs/todo.md` kanban en fallback (coexistence faru-protocol).

## Découpages (sargeras #3, #4 + audit)

- `tui/dashboard/model.go` **1208L** → un fichier par sous-vue/onglet (overview, modules, clis, mcps, skills, agents, backlog).
- `cmd/install.go` **864L** → extraire la logique non-cobra vers `internal/installer`.
- `tui/wizard.go` 862L → split `tui/detail.go` (drill-down) — optionnel J5 jamais fait.
- `tui/output.go` 712L → extraire le thème (styles Catppuccin) dans `tui/theme.go`.
Contrainte : découpage mécanique sans changement de comportement — les snapshots tests existants font foi (les mettre à jour uniquement si chemins d'import changent).

## Tests de robustesse manquants

- **NO_COLOR** : respecter `NO_COLOR=1` (lipgloss `ColorProfile`/renderer) + test.
- **Resize** : un test au-delà du width=100 figé (40 et 160 colonnes, pas de panic, truncation propre).
- **Export HTML réel** : test d'intégration `dashboard --html` vers /tmp (pas seulement le template) avec `collectSnapshot` mocké ou binaire compilé.

## Critères d'acceptation

- [ ] Sur le repo ulk (faru), le dashboard affiche les cartes du backlog avec leurs statuts ; mode obsidian legacy toujours fonctionnel
- [ ] Aucun fichier TUI > 600L après découpage ; comportement inchangé (snapshots verts)
- [ ] `NO_COLOR=1` produit une sortie sans séquences ANSI + test
- [ ] Tests resize (40/160 cols) et HTML intégration présents
- [ ] `go test ./...` vert
