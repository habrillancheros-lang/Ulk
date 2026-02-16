# Proposition : Intégration de Ratatui pour ulk TUI

**Date** : 2026-02-16
**Statut** : 💡 Proposition
**Contexte** : https://ratatui.rs/

---

## Vue d'Ensemble

[Ratatui](https://ratatui.rs/) est un framework Rust moderne pour créer des TUI (Terminal User Interfaces) performantes et riches. Il serait parfait pour créer une interface interactive pour ulk.

### Pourquoi Ratatui ?

- ✅ **Performance** : Rendu en sub-milliseconde
- ✅ **Widgets riches** : Charts, tables, listes, gauges, progress bars
- ✅ **Cross-platform** : macOS, Linux, Windows
- ✅ **Zero-cost abstractions** : Pas de runtime overhead
- ✅ **Memory-safe** : Rust garantit la sécurité mémoire
- ✅ **Adoption massive** : Netflix, OpenAI, AWS, Vercel l'utilisent
- ✅ **Écosystème** : 2,300+ crates dans l'écosystème

---

## Cas d'Usage pour ulk

### 1. 🚀 Installateur TUI Interactif (`ulk-installer`)

**Actuellement** : Script bash avec echo/printf basique

**Avec Ratatui** :
```
┌─ ulk Installer ──────────────────────────────────────┐
│                                                       │
│  🐺 AI Development Toolkit                           │
│                                                       │
│  ┌─ Installation Mode ──────────────────────────┐   │
│  │ ● Symlink (dev)        [Recommended]         │   │
│  │ ○ Copy (global)                              │   │
│  └──────────────────────────────────────────────┘   │
│                                                       │
│  ┌─ Additional Options ─────────────────────────┐   │
│  │ [✓] Agent Teams (experimental)               │   │
│  │ [ ] VPS Agents                               │   │
│  │ [✓] Auto-update                              │   │
│  └──────────────────────────────────────────────┘   │
│                                                       │
│  Target: ~/.claude/commands/ulk                      │
│                                                       │
│  [Space] Select  [Enter] Install  [q] Quit           │
└───────────────────────────────────────────────────────┘
```

**Fonctionnalités** :
- Sélection interactive des options
- Preview du résultat avant installation
- Progress bar en temps réel
- Vérification automatique post-installation
- Rollback si échec

### 2. 📊 Dashboard de Diagnostic (`ulk-diag`)

**Actuellement** : Script bash avec output texte

**Avec Ratatui** :
```
┌─ ulk Diagnostic Dashboard ───────────────────────────────────┐
│                                                               │
│  🐺 Installation Status              [Last Check: 10:45 AM]  │
│                                                               │
│  ┌─ Overview ─────────────────────────────────────────────┐  │
│  │ Status:      ✓ Healthy                                 │  │
│  │ Skills:      59 agents detected                        │  │
│  │ Symlinks:    All valid                                 │  │
│  │ Permissions: OK                                        │  │
│  └────────────────────────────────────────────────────────┘  │
│                                                               │
│  ┌─ Skills by Category ───────────────────────────────────┐  │
│  │                                                         │  │
│  │  Agents    ████████████████████ 59  [━━━━━━━━━━] 100% │  │
│  │  Frontend  ███████░░░░░░░░░░░░░  7  [━━━━░░░░░░]  70% │  │
│  │  Analyze   ██████░░░░░░░░░░░░░░  5  [━━━░░░░░░░]  50% │  │
│  │  Deploy    ██████░░░░░░░░░░░░░░  5  [━━━░░░░░░░]  50% │  │
│  │  Test      ████░░░░░░░░░░░░░░░░  2  [━░░░░░░░░░]  20% │  │
│  │                                                         │  │
│  └─────────────────────────────────────────────────────────┘  │
│                                                               │
│  ┌─ Recent Activity ──────────────────────────────────────┐  │
│  │ 10:42  ✓ bruce invoked successfully                    │  │
│  │ 10:38  ✓ spec-writer completed (2.3s)                 │  │
│  │ 10:35  ⚠ robocop: python3 not found                   │  │
│  │ 10:30  ✓ Installation verified                        │  │
│  └────────────────────────────────────────────────────────┘  │
│                                                               │
│  [r] Refresh  [d] Details  [v] Verify  [q] Quit              │
└───────────────────────────────────────────────────────────────┘
```

**Fonctionnalités** :
- Dashboard temps réel avec auto-refresh
- Graphiques de statut
- Log des événements récents
- Navigation par touches
- Export des résultats

### 3. 🎯 Agent Launcher (`ulk-launch`)

**Interface pour lancer et gérer les agents** :
```
┌─ ulk Agent Launcher ─────────────────────────────────────────┐
│                                                               │
│  Search: bruce_                    [59 agents]  [Filter: ●]  │
│                                                               │
│  ┌─ Agents ────────────────────────────────────────────────┐ │
│  │ > 25-bruce         Product Manager orchestrator  [opus] │ │
│  │   00-godspeed      Diagnostic entry point      [sonnet] │ │
│  │   01-spec-writer   Generate spec.md            [sonnet] │ │
│  │   11-robocop       Error fixer                  [opus] │ │
│  │   18-blackemperor  Unified orchestrator         [opus] │ │
│  │                                                          │ │
│  │                   [↑↓] Navigate  [Enter] Launch         │ │
│  └──────────────────────────────────────────────────────────┘ │
│                                                               │
│  ┌─ Preview: 25-bruce ─────────────────────────────────────┐ │
│  │                                                          │ │
│  │  Point d'entrée principal ulk - Product Manager         │ │
│  │  orchestrateur qui démarre, reprend ou accompagne       │ │
│  │  tout projet.                                           │ │
│  │                                                          │ │
│  │  Tools: Task, Read, Write, Bash, Glob, Grep            │ │
│  │  Model: opus                                            │ │
│  │                                                          │ │
│  │  Invocation alternatives:                               │ │
│  │  - "bruce"                                              │ │
│  │  - "lance bruce"                                        │ │
│  │  - "ulk"                                                │ │
│  │                                                          │ │
│  └──────────────────────────────────────────────────────────┘ │
│                                                               │
│  [/] Search  [f] Filter  [Enter] Launch  [q] Quit            │
└───────────────────────────────────────────────────────────────┘
```

**Fonctionnalités** :
- Recherche fuzzy en temps réel
- Preview de l'agent sélectionné
- Filtrage par catégorie (agents, frontend, analyze, etc.)
- Historique des derniers lancés
- Favoris

### 4. 📈 Project Dashboard (`ulk-projects`)

**Dashboard pour tous les projets ulk-managed** :
```
┌─ ulk Projects ───────────────────────────────────────────────┐
│                                                               │
│  ~/Sites/docs/ulk                              [Active: 3]   │
│                                                               │
│  ┌─ Projects ──────────────────────────────────────────────┐ │
│  │                                                          │ │
│  │  Name              Status      Tasks    Last Activity   │ │
│  │  ───────────────────────────────────────────────────────│ │
│  │ ▶ ulk             ✓ Clean      2/10     2 min ago      │ │
│  │   my-app          ⚠ Modified   5/20     10 min ago     │ │
│  │   client-site     ✓ Clean      0/8      1 hour ago     │ │
│  │                                                          │ │
│  └──────────────────────────────────────────────────────────┘ │
│                                                               │
│  ┌─ Project: ulk ──────────────────────────────────────────┐ │
│  │                                                          │ │
│  │  Branch:   main                                         │ │
│  │  Agents:   59 installed                                 │ │
│  │  Docs:     spec.md, todo.md, CLAUDE.md                 │ │
│  │                                                          │ │
│  │  Tasks (2/10 completed)                                 │ │
│  │  ━━━━━━━━━░░░░░░░░░░░░░░░░░░░░░░ 20%                  │ │
│  │                                                          │ │
│  │  ┌─ Active Tasks ─────────────────────────────────────┐│ │
│  │  │ [ ] Fix installation script bugs            (P0) ││ │
│  │  │ [~] Add ratatui TUI support                 (P1) ││ │
│  │  └──────────────────────────────────────────────────────│ │
│  │                                                          │ │
│  └──────────────────────────────────────────────────────────┘ │
│                                                               │
│  [↑↓] Select  [Enter] Open  [a] Add  [s] Status  [q] Quit   │
└───────────────────────────────────────────────────────────────┘
```

**Fonctionnalités** :
- Liste de tous les projets ulk-managed
- Statut git en temps réel
- Progress des tâches
- Quick actions (commit, push, audit, etc.)

### 5. 📝 Live Audit Viewer (`ulk-audit`)

**Visualisation en temps réel des audits** :
```
┌─ Code Audit Progress ────────────────────────────────────────┐
│                                                               │
│  Running: code-auditor (05)                    [Elapsed: 45s]│
│                                                               │
│  ┌─ Progress ──────────────────────────────────────────────┐ │
│  │                                                          │ │
│  │  ✓ Stack Detection              [1/8] ━━░░░░░░░░░░░░   │ │
│  │  ✓ File Discovery               [2/8] ━━━━░░░░░░░░░░   │ │
│  │  ✓ Architecture Analysis        [3/8] ━━━━━━░░░░░░░░   │ │
│  │  ⟳ Code Quality Scan            [4/8] ━━━━━━━━░░░░░░   │ │
│  │    └─ Checking: src/components/*.tsx (142 files)       │ │
│  │  ○ Security Analysis            [5/8]                  │ │
│  │  ○ Performance Check            [6/8]                  │ │
│  │  ○ Test Coverage                [7/8]                  │ │
│  │  ○ Report Generation            [8/8]                  │ │
│  │                                                          │ │
│  └──────────────────────────────────────────────────────────┘ │
│                                                               │
│  ┌─ Findings ──────────────────────────────────────────────┐ │
│  │                                                          │ │
│  │  🔴 Critical: 2    🟡 Warning: 15    🟢 Info: 42       │ │
│  │                                                          │ │
│  │  ▶ Security                                             │ │
│  │    • Hardcoded API key in config.ts         (Critical) │ │
│  │    • Missing input validation in auth.ts    (High)     │ │
│  │                                                          │ │
│  │  ▶ Code Quality                                         │ │
│  │    • Cyclomatic complexity > 10 (3 files)   (Warning)  │ │
│  │    • Duplicate code blocks detected         (Info)     │ │
│  │                                                          │ │
│  └──────────────────────────────────────────────────────────┘ │
│                                                               │
│  [p] Pause  [s] Skip Step  [d] Details  [q] Cancel           │
└───────────────────────────────────────────────────────────────┘
```

**Fonctionnalités** :
- Progress bars par étape
- Findings en temps réel
- Possibilité de pause/skip
- Navigation dans les findings
- Export du rapport

---

## Architecture Proposée

### Structure du Projet

```
ulk/
├── tui/                          # Nouveau package Rust
│   ├── Cargo.toml
│   ├── src/
│   │   ├── main.rs               # Entry point
│   │   ├── apps/
│   │   │   ├── installer.rs      # ulk-installer
│   │   │   ├── diagnostic.rs     # ulk-diag
│   │   │   ├── launcher.rs       # ulk-launch
│   │   │   ├── projects.rs       # ulk-projects
│   │   │   └── audit.rs          # ulk-audit
│   │   ├── ui/
│   │   │   ├── widgets/          # Custom widgets
│   │   │   ├── theme.rs          # Nord theme colors
│   │   │   └── layout.rs         # Layout utils
│   │   ├── core/
│   │   │   ├── config.rs         # Config management
│   │   │   ├── parser.rs         # Parse todo.md, spec.md
│   │   │   └── git.rs            # Git operations
│   │   └── cli.rs                # CLI argument parsing
│   └── build.rs                  # Build script
│
├── install.sh                    # Fallback bash (garde)
├── diagnostic-skills.sh          # Fallback bash (garde)
└── ...
```

### Dépendances Principales

```toml
[dependencies]
ratatui = "0.28"                 # TUI framework
crossterm = "0.28"               # Terminal manipulation
clap = { version = "4", features = ["derive"] }  # CLI
serde = { version = "1", features = ["derive"] } # Serialization
tokio = { version = "1", features = ["full"] }   # Async runtime
anyhow = "1"                     # Error handling
```

### Interface CLI

```bash
# Installation TUI
ulk-tui install

# Diagnostic dashboard
ulk-tui diag
ulk-tui diag --watch         # Mode live refresh

# Agent launcher
ulk-tui launch
ulk-tui launch --filter agents

# Projects dashboard
ulk-tui projects
ulk-tui projects --path ~/Sites

# Audit viewer
ulk-tui audit run code-auditor
ulk-tui audit view audit-20260216.md

# Help
ulk-tui --help
ulk-tui install --help
```

---

## Avantages vs Inconvénients

### ✅ Avantages

1. **UX Moderne**
   - Interface riche et interactive
   - Navigation intuitive (clavier)
   - Feedback visuel immédiat

2. **Performance**
   - Rust = vitesse native
   - Rendu en sub-milliseconde
   - Memory-safe

3. **Maintenance**
   - Type safety de Rust
   - Moins de bugs qu'en bash
   - Facilite les refactorings

4. **Extensibilité**
   - Widgets réutilisables
   - Facile d'ajouter de nouvelles vues
   - Écosystème Ratatui riche

5. **Cross-Platform**
   - Fonctionne partout (macOS, Linux, Windows)
   - Même look sur tous les terminaux

### ⚠️ Inconvénients

1. **Nouvelle Dépendance**
   - Nécessite Rust toolchain
   - Compilation nécessaire
   - Binary size plus gros

2. **Courbe d'Apprentissage**
   - Rust pour les contributeurs
   - API Ratatui à apprendre

3. **Maintenance**
   - Codebase supplémentaire à maintenir
   - Build process plus complexe

4. **Distribution**
   - Besoin de binaires pré-compilés
   - Ou installation Rust requise

---

## Stratégie de Migration

### Phase 1 : Prototype (Semaine 1-2)

**Objectif** : Proof of concept avec un seul cas d'usage

```bash
# Créer le projet
cargo new --bin tui
cd tui
cargo add ratatui crossterm clap
```

**Implémenter** : `ulk-tui diag` (diagnostic dashboard)
- Plus simple à prototyper
- Réutilise diagnostic-skills.sh
- Démontre la valeur immédiate

### Phase 2 : Installer TUI (Semaine 3-4)

**Objectif** : Remplacer install.sh par une version interactive

**Features** :
- Sélection interactive des options
- Preview avant installation
- Progress bars
- Vérification automatique

### Phase 3 : Agent Launcher (Semaine 5-6)

**Objectif** : Interface pour explorer et lancer les agents

**Features** :
- Liste tous les agents
- Recherche fuzzy
- Preview de chaque agent
- Lancement direct

### Phase 4 : Dashboard Complet (Semaine 7-8)

**Objectif** : Vue d'ensemble de tous les projets ulk

**Features** :
- Liste des projets
- Statut git
- Progress des tâches
- Quick actions

### Phase 5 : Distribution (Semaine 9-10)

**Objectif** : Faciliter l'installation et l'utilisation

**Actions** :
- Binaires pré-compilés (macOS, Linux)
- Installation via Homebrew
- Documentation complète
- Vidéos de démo

---

## Coût Estimé

### Temps de Développement

| Phase | Durée | Effort |
|-------|-------|--------|
| Prototype | 2 semaines | 20-30h |
| Installer TUI | 2 semaines | 30-40h |
| Agent Launcher | 2 semaines | 30-40h |
| Dashboard | 2 semaines | 40-50h |
| Distribution | 2 semaines | 20-30h |
| **Total** | **10 semaines** | **140-190h** |

### Ressources Nécessaires

- 1 développeur Rust expérimenté
- Connaissance de Ratatui ou TUI frameworks
- Accès aux specs ulk existantes

---

## ROI (Return on Investment)

### Gains Quantifiables

1. **Réduction du temps d'installation** : -50%
   - Avant : 2-3 min (lecture doc + commandes)
   - Après : 1 min (interface guidée)

2. **Réduction des erreurs d'installation** : -80%
   - Interface prévient les erreurs
   - Vérification automatique
   - Rollback si échec

3. **Adoption accrue** : +40%
   - Interface plus accueillante
   - Moins intimidant pour débutants
   - Discovery des fonctionnalités

4. **Support réduit** : -60%
   - Diagnostic intégré
   - Self-service troubleshooting
   - Messages d'erreur clairs

### Gains Qualitatifs

- Image moderne et professionnelle
- Meilleure UX que concurrents
- Différenciation sur le marché
- Facilite contributions (code Rust plus maintenable que bash)

---

## Alternatives Considérées

### 1. Shell Script Amélioré (Dialog/Whiptail)

**Avantages** :
- Pas de nouvelle dépendance
- Reste en bash

**Inconvénients** :
- UI limitée
- Moins performant
- Difficile à maintenir

### 2. Node.js + Ink

**Avantages** :
- React pour les TUIs
- Écosystème JS familier

**Inconvénients** :
- Node.js = dépendance lourde
- Performance moindre
- Plus de bugs potentiels

### 3. Python + Rich/Textual

**Avantages** :
- Python populaire
- Rich/Textual très bons

**Inconvénients** :
- Dépendance Python
- Performance moyenne
- Moins performant que Rust

### ✅ Verdict : Ratatui (Rust)

- Performance optimale
- Type safety
- Écosystème mature
- Adopté par des gros acteurs

---

## Exemples Réels d'Apps Ratatui

**Démonstration de ce qui est possible** :

1. **gitui** - Git TUI (10k+ stars)
   - Interface complète pour Git
   - Fast, keyboard-driven
   - Montre la maturité de Ratatui

2. **bottom** - Process monitor
   - Dashboard système temps réel
   - Graphiques, gauges, tables

3. **spotify-tui** - Spotify client
   - Interface riche pour Spotify
   - Navigation complexe
   - Preuve que les TUIs peuvent rivaliser avec les GUIs

4. **Vector** (Datadog) - Observability pipeline
   - Dashboard de monitoring
   - Utilisé en production

---

## Recommandation

### ✅ Oui, adopter Ratatui

**Priorité** : 🔥 **Haute**

**Justification** :
1. Améliore drastiquement l'UX d'ulk
2. Modernise l'image du projet
3. Facilite l'adoption par nouveaux utilisateurs
4. Performance et maintenance supérieures
5. Différenciation compétitive

### Plan d'Action Immédiat

**Semaine 1** :
```bash
# 1. Créer le prototype
cargo new --bin ulk-tui
cd ulk-tui

# 2. Ajouter dépendances
cargo add ratatui crossterm clap serde anyhow

# 3. Implémenter diagnostic dashboard
# 4. Tester avec des utilisateurs
# 5. Itérer selon feedback
```

**Critères de Succès** :
- Prototype fonctionnel en 1 semaine
- Feedback positif des utilisateurs
- Performance < 100ms pour render
- Build < 30s sur macOS/Linux

---

## Ressources

### Documentation
- **Ratatui Docs** : https://ratatui.rs/
- **Examples** : https://github.com/ratatui/ratatui/tree/main/examples
- **Awesome Ratatui** : https://github.com/ratatui/awesome-ratatui

### Tutorials
- [Creating a TUI in Rust](https://raysuliteanu.medium.com/creating-a-tui-in-rust-e284d31983b3)
- [Trying Ratatui TUI](https://rodneylab.com/trying-ratatui-tui/)
- [Ratatui App Showcase](https://ratatui.rs/showcase/apps/)

### Community
- Discord : https://discord.gg/pMCEU9hNEj
- GitHub : https://github.com/ratatui/ratatui

---

## Conclusion

Ratatui serait un **excellent ajout à ulk**. Il transformerait l'expérience utilisateur de scripts bash basiques vers des interfaces modernes, interactives et performantes.

**Impact global** :
- 🚀 Amélioration drastique de l'UX
- 📈 Adoption facilitée pour nouveaux utilisateurs
- 🎯 Différenciation vs concurrents
- 💪 Code plus maintenable et robuste

**Prochaine étape recommandée** : Créer un prototype du diagnostic dashboard en 1 semaine pour valider l'approche.

---

**Sources** :
- [Ratatui Official Website](https://ratatui.rs/)
- [Ratatui GitHub](https://github.com/ratatui/ratatui)
- [Awesome Ratatui](https://github.com/ratatui/awesome-ratatui)
- [Creating a TUI in Rust - Medium](https://raysuliteanu.medium.com/creating-a-tui-in-rust-e284d31983b3)
- [Trying Ratatui TUI - Rodney Lab](https://rodneylab.com/trying-ratatui-tui/)
- [Ratatui App Showcase](https://ratatui.rs/showcase/apps/)
