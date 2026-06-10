---
title: ulk dashboard — TUI Go (Bubble Tea + Lipgloss)
type: feature
status: done
completed: 2026-05-23
priority: high
assigned: izo
created: 2026-05-23
edited: 2026-05-23
source: pivot décision 2026-05-23 (suppression app SwiftUI, Benjamin challenge)
related: framework/cli/tui/, framework/cli/cmd/status.go, framework/cli/cmd/doctor.go
description: Commande `ulk dashboard` — TUI interactif cross-platform (Bubble Tea + Lipgloss) avec 5 onglets clavier (Overview, Skills, MCPs, CLIs, Modules) en remplacement de l'app SwiftUI supprimée.
---

# ulk dashboard — TUI Go

## Contexte

L'app SwiftUI macOS (~8700 lignes) a été supprimée le 2026-05-23 après l'analyse Benjamin :
- Audience CLI-native, 3 plateformes (macOS/Linux/Windows) → Swift inutilisable
- 8747 lignes Swift + infra Apple (signing, notarization, Sparkle) pour un public dev aguerri
- Bubble Tea + Lipgloss **déjà dans les dépendances Go** (`framework/cli/go.mod`)
- Le `tui/` package existant (`wizard.go`, `screens.go`, `progress.go`) sert de base

## Architecture

```
framework/cli/
├── cmd/dashboard.go          ← cobra command "dashboard"
└── tui/
    └── dashboard/
        ├── model.go          ← DashboardModel (TEA: Model + Update + View)
        ├── tabs/
        │   ├── overview.go   ← stats + doctor health
        │   ├── skills.go     ← skills installées
        │   ├── mcps.go       ← MCPs configurés
        │   ├── clis.go       ← CLIs required/recommended/optional
        │   └── modules.go    ← flags --with-* actifs/inactifs
        └── styles.go         ← palette Lipgloss (réutilise tui/output.go colors)
```

## Sources de données

Réutilise les commandes JSON existantes (contrat déjà verrouillé par `json_contract_test.go`) :

| Source | Commande | Type Go |
|--------|----------|---------|
| Overview stats | `ulk status --json` | `StatusReport` |
| Health check | `ulk doctor --json` | `DoctorReport` |
| Skills | `~/.claude/skills/` scan | `[]SkillInfo` |
| MCPs | `claude mcp list` parse | `[]MCPInfo` |
| CLIs | `cli-registry.json` + `which` | `[]CLIStatus` |
| Modules | `ulk status --json` `.modules` | `map[string]bool` |

## UX clavier

```
tab / shift+tab   ← navigation onglets
↑ ↓               ← navigation liste
r                 ← refresh données (relance ulk status --json)
q / ctrl+c        ← quitter
?                 ← aide (overlay)
```

## Onglets

### Overview
- 4 stat cards : Agents · Skills · MCPs · CLIs (ratio required)
- Bloc health : pass/fail/fixed depuis `ulk doctor --json`
- Liste modules actifs

### Skills
- Groupes : bundlées / opt-in / community
- Colonnes : nom · version · statut (installed/missing)

### MCPs
- Depuis `claude mcp list` ou `~/.claude/mcp.json`
- Colonne transport (http/stdio/sse)

### CLIs
- Sections : required / recommended / optional
- ✓ installed · ✗ missing · version détectée

### Modules
- Enabled/Disabled depuis `configFlags` de `ulk status --json`
- Hint : `./install.sh --with-<name>`

## Critères de done

- [ ] `ulk dashboard` se lance, affiche les 5 onglets
- [ ] Navigation clavier fonctionnelle
- [ ] Données réelles depuis `ulk status --json` + `ulk doctor --json`
- [ ] Refresh avec `r`
- [ ] Tests unitaires sur `DashboardModel.Update()`
- [ ] `go build ./...` propre
- [ ] Documenté dans `framework/cli/README.md`

## Changelog

- 2026-05-23 · création carte · pivot depuis app SwiftUI supprimée
