---
title: TUI phase 2 — dashboard faru-aware (J7), découpages god files, tests NO_COLOR/resize/HTML
type: task
status: done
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

## Design — « plus jolie et efficace » (examen rendu réel, 2026-06-10)

> Méthode : build du CLI + rendu effectif des surfaces (wizard 3 écrans via test temporaire, `--no-tui`, Done, progress, help). Palette Catppuccin Mocha centralisée dans `tui/output.go` : bonne base, rien à refondre — ce qui suit est du polish ciblé.

### Quick wins (S, mécaniques)

| # | Problème constaté (rendu réel) | Fix |
|---|-------------------------------|-----|
| D1 | **Drill-down 2b : double fil d'Ariane empilé** — `Sections › Infrastructure` ET `Sections › Modules › Confirmation ─ ● ─` s'affichent l'un sous l'autre (`wizard.go` View/header) | Fusionner en une ligne : `Sections › Infrastructure (0/4)    ─ ● ─` |
| D2 | **Troncature mi-mot** dans le panneau pédagogique : « o… », « resten… » | Tronquer au mot entier, ou wrap 2 lignes max |
| D3 | Pluralisation paresseuse « 6 module(s) actif(s) » | Formes singulier/pluriel explicites |
| D4 | Done « 3 pas » : en NO_COLOR la commande colle à la phrase (« votre projet cd mon-projet ») | Séparateur explicite : `01  Placez-vous dans votre projet  →  cd mon-projet` |
| D5 | Progress : barre sans position (`████░░ agents — …`) | Préfixer `2/5` |
| D6 | `--no-tui` : **46 modules à plat**, descriptions débordantes multi-lignes, ✓/○ noyés | Grouper par les 7 sections du wizard (mêmes titres + compteurs `4/13`), description tronquée à 1 ligne sur la largeur terminal |

### Structurels (M)

| # | Problème | Fix |
|---|----------|-----|
| D7 | Panneau « RÉVÉLATION » : libellé criard, et pour une **section** le champ « Sans lui » affiche du remplissage (« 6 module(s) actif(s) sur 6 dans cette section ») | Titre du panneau = nom du module/section ; rubriques `Pourquoi · Débloque · Sans` alignées ; pour les sections, remplacer « Sans lui » par le top-3 des modules contenus avec leur état ●/○ |
| D8 | Drill-down 2b : les lignes n'affichent que la clé (`vps`, `agent-teams`) — il faut déplacer le curseur module par module pour comprendre | Description dim 1 ligne à droite de chaque clé + compteur de section dans le titre + indicateur de scroll (`4–8 / 26`) quand la liste défile |
| D9 | Done : familles « Orchestration / Audits / Outils réels » trompeuses (installer la skill `symbols` → « Orchestration ») — mapping `screens.go:191-202` | Aligner les familles sur les **sections du wizard** (cohérence wizard ↔ done) ou renommer par bénéfice (« Pour coder · Pour garder le contrôle · Sur votre machine ») |
| D10 | Étape 2a : compteur sec « 12 / 74 sélectionnés » | Enrichir par l'impact : `12 modules → ~24 skills · 3 hooks · 2 CLIs` (données déjà dans le catalog) |
| D11 | **Help cobra : 20 commandes à plat**, ordre alphabétique | `cobra.Group` : Installer (install, init, install-deps) · Maintenir (update, self-update, update-check, rollback, clean, migrate) · Inspecter (status, doctor, check, verify, agents, dashboard) · Avancé (export, ma, skills, completion) |
| D12 | **FR/EN incohérent** : wizard FR · help cobra EN · `--no-tui` mixte | Trancher une langue par surface et s'y tenir (recommandé : FR partout — cobra le permet via `SetUsageTemplate` — ou EN partout ; l'aléatoire actuel fait amateur) |

Cohérence avec le reste de la carte : D1-D12 s'exécutent **après** les découpages god files (mêmes fichiers — éviter les conflits), et les snapshots tests sont mis à jour en même temps que chaque fix (ils figent le rendu actuel, défauts inclus).

## Critères d'acceptation

- [x] Sur le repo ulk (faru), le dashboard affiche les cartes du backlog avec leurs statuts (onglet 7 « Backlog » : 91 cartes, 6 ouvertes triées par priorité, validé sur ce repo) ; mode obsidian legacy → message dédié · `internal/backlog` (parser frontmatter sans dépendance) + `DetectDocMode`
- [x] Aucun fichier TUI > 600L (max : dashboard/model.go 587L · wizard.go 530L) ; comportement inchangé. Écart assumé : `cmd/install.go` 690L = wiring cobra pur (cycle d'import tui↔installer interdit le déplacement, logique réelle extraite vers installer/run.go + audit.go)
- [x] `NO_COLOR=1` → zéro séquence ANSI : lipgloss v1.1.0 le respecte nativement, **prouvé** par `TestNoColorDisablesANSI` (avec cas contrôle qui mord) — aucun forçage nécessaire
- [x] Tests resize (40/160, pas de panic, lignes bornées) + HTML intégration (`writeHTMLReport` refactoré testable, snapshot mocké, t.TempDir)
- [x] `go test ./...` vert — 8 packages, 323 tests
- [x] Design : D1-D6 appliqués avec tests dédiés (fil d'Ariane unique, TruncateWords mot-entier, pluriels, séparateur →, position 2/5, --no-tui groupé par sections — vérifié par rendu réel) ; **D7-D12 reportés** : D9 (nommage familles Done) et D12 (langue FR/EN) attendent un arbitrage utilisateur ; D7/D8/D10/D11 structurels M à planifier après ces arbitrages

## Journal d'exécution (2026-06-10, bloc 6 de la séquence autonome)

Implémenté par agent délégué (spec inline), gates contre-vérifiés en session principale (build/vet/test, tailles, rendu --no-tui réel). Hors périmètre non fait : P0/P1 dans la statusline (mention CARD hors spec J7). 3 fichiers gofmt-sales préexistants laissés intacts (clean.go, catalog.go, launcher.go).
