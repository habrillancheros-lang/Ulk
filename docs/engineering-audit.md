---
agent: tony
date: 2026-04-25
mode: audit
subject: Refonte installateur bash → Go CLI + app macOS
---

# Rapport d'Ingénierie — Refonte Installateur ulk

## 1. État des lieux

| Métrique | Valeur |
|---|---|
| Volume actuel | 1688 lignes (install.sh + 3 modules) |
| Langage | Bash + Python embarqué (JSON merge) |
| UI | gum (charmbracelet) optionnel, fallback printf ANSI |
| Distribution | `git clone && ./install.sh` |
| Binaire | aucun — nécessite bash + Python + git |
| Tests | bats (non installé localement) + node tests parsers |
| Flags CLI | 109 références `OPT_*`, ~15 options distinctes |

### Pain points objectifs

| Problème | Impact |
|---|---|
| Python heredoc pour merge JSON (hooks/settings) | Fragile, déjà patché 3× |
| Pas de state tracking | Impossible de différencier l'installé du disponible |
| Pas de rollback automatique | `.bak.timestamp` créé mais non restauré en cas d'échec |
| Pas de mise à jour incrémentale | Réinstalle tout à chaque `git pull && ./install.sh` |
| Pas de désinstallation sélective | Tout ou rien |
| Distribution : git clone requis | Frein à l'adoption |

---

## 2. Trois options comparées

### Option A — Go + bubbletea + Wails _(recommandée)_

Un seul langage pour le CLI et l'app macOS.
CLI : `cobra` + `bubbletea` + `lipgloss`. App macOS : Wails v2 (Go + frontend web dans NSApp).

### Option B — Go CLI + SwiftUI app

Meilleur UX natif macOS pour la phase 2 (rendu AppKit natif, intégration Spotlight, Widgets…).
L'app SwiftUI lit `~/.ulk/state.json` et appelle `ulk` en subprocess.
Deux langages, deux codebases.

### Option C — Go CLI + systray (sans fenêtre)

Pas d'app fenêtrée — juste une icône menu bar Go (`systray`) qui expose les actions clés.
Effort minimal pour la phase 2, UX limité.

### Tableau comparatif

| Critère | A — Go + Wails | B — Go + SwiftUI | C — Go + systray |
|---|---|---|---|
| Langages | 1 (Go) | 2 (Go + Swift) | 1 (Go) |
| UX app macOS | Bonne (WebKit) | Excellente (native) | Basique (menu bar) |
| Cross-platform app | ✓ (Wails) | ✗ (macOS only) | ✓ |
| Effort phase 2 | M — 3-4 sem | L — 5-7 sem | S — 1-2 sem |
| Distribution Cask | .app bundle | .app bundle | .menubar.app |
| Maintenabilité | Élevée | Moyenne | Très élevée |
| Risque | Faible | Moyen | Très faible |
| Courbe d'apprentissage | Go seul | Go + SwiftUI | Go seul |

**Recommandation : Option A.** Un seul langage (Go) couvre les deux phases. Wails produit
un `.app` bundle natif distribuable en Cask. Si la qualité UX macOS devient critique plus tard,
la couche Wails peut être remplacée par un frontend SwiftUI sans changer le backend Go.

---

## 3. Architecture — CLI Go (Phase 1)

### Structure de projet

```
cmd/ulk/
  main.go                     # cobra root, version, flags globaux

internal/
  installer/
    installer.go              # logique d'install (copie agents/skills/commands)
    modules.go                # définition des modules (remplace OPT_* bash)
    state.go                  # lecture/écriture ~/.ulk/state.json
    rollback.go               # backup pré-install, restore si échec
  config/
    hooks.go                  # merge hooks dans settings.json (encoding/json natif)
    settings.go               # gestion settings.local.json (Agent Teams, env vars)
  registry/
    registry.go               # parsing agents/registry.json
    diff.go                   # diff local hash vs remote → liste de fichiers à MAJ
  tui/
    app.go                    # bubbletea root model
    wizard.go                 # sélecteur de modules (cases à cocher)
    progress.go               # barre de progression install
    status.go                 # dashboard état installation
  update/
    updater.go                # fetch latest tag, appliquer diff sélectif

.goreleaser.yml               # builds multi-arch + homebrew tap auto
go.mod
```

### Dépendances principales

```
github.com/spf13/cobra        v2    — CLI (commandes, flags, help)
github.com/charmbracelet/bubbletea  — TUI framework
github.com/charmbracelet/lipgloss   — styles ANSI
github.com/charmbracelet/bubbles    — composants (spinner, progress, list)
```

Aucune dépendance runtime pour l'utilisateur final — binaire statique.

### Commandes exposées

```bash
ulk install [--with-vps] [--with-teams] [--with-a11y] ... [--dry-run] [--no-tui]
ulk update  [--check]                          # diff + mise à jour sélective
ulk status                                      # état de l'installation
ulk verify                                      # équivalent ./install.sh --verify
ulk uninstall [--module=figma-skills] [--all]   # désinstallation sélective
ulk check                                       # diagnostic CLIs + skills
```

### State file — `~/.ulk/state.json`

Clé de voûte de la nouvelle architecture. Remplace les flags recalculés à chaque run.

```json
{
  "version": "4.1.0",
  "source": "github.com/izo/ulk",
  "installedAt": "2026-04-25T15:00:00Z",
  "updatedAt": "2026-04-25T15:00:00Z",
  "modules": {
    "figma-skills":   true,
    "swift-skills":   true,
    "flutter-skills": true,
    "context-audit":  true,
    "vps":            false,
    "agent-teams":    false,
    "cli-telemetry":  false,
    "memory-loop":    false,
    "xavier-hook":    false,
    "cwb-app-icon":   false
  },
  "checksums": {
    "agents/": "sha256:abc123",
    "commands/": "sha256:def456"
  },
  "backup": {
    "path": "~/.ulk/backups/4.0.9/",
    "version": "4.0.9"
  }
}
```

Ce fichier débloque :
- `ulk update --check` : compare les checksums sans rien modifier
- `ulk update` : ne recopy que les fichiers dont le hash a changé
- Rollback automatique si l'install échoue (restore depuis `backup.path`)
- Phase 2 : l'app macOS lit ce fichier pour afficher l'état en temps réel

### Suppression du Python embarqué

Le merge JSON des hooks est actuellement un heredoc Python de 30 lignes dans `skills.sh`.
En Go :

```go
// config/hooks.go
func MergeHooks(settingsPath string, newHooks map[string]any) error {
    data, _ := os.ReadFile(settingsPath)
    var settings map[string]any
    json.Unmarshal(data, &settings)
    // merge propre avec dedup par matcher + command
    // ...
    out, _ := json.MarshalIndent(settings, "", "  ")
    return os.WriteFile(settingsPath, out, 0644)
}
```

Typage natif, testable en isolation, pas de dépendance Python.

### Distribution Homebrew

```yaml
# .goreleaser.yml (extrait)
builds:
  - env: [CGO_ENABLED=0]
    goos: [darwin, linux]
    goarch: [amd64, arm64]
    ldflags: ["-s -w -X main.version={{.Version}}"]

brews:
  - tap:
      owner: izo
      name: homebrew-tap
    name: ulk
    description: "AI-assisted development toolkit — 80 agents for Claude Code"
    homepage: "https://izo.github.io/ulk/"
    test: |
      system "#{bin}/ulk verify"
    install: |
      bin.install "ulk"
```

À chaque `git tag v4.2.0 && git push --tags` :
1. GitHub Actions déclenche goreleaser
2. Binaires macOS (arm64/amd64) + Linux compilés
3. GitHub Release créée avec les archives
4. `homebrew-tap` mis à jour automatiquement (PR ou push direct)
5. `brew upgrade ulk` fonctionne pour tous les utilisateurs

---

## 4. Architecture — App macOS (Phase 2)

### Stack : Wails v2 + Go

L'app réutilise `internal/*` du CLI directement — pas de duplication de logique.

```
app/desktop/
  main.go              # Wails.Run(app)
  app.go               # méthodes exposées au frontend (Install, Update, Status…)
  frontend/
    src/
      App.svelte
      views/
        Dashboard.svelte     # état installation + modules actifs
        Modules.svelte       # sélecteur modules avec toggle
        Updates.svelte       # diff versions, changelog, bouton update
        Settings.svelte      # hooks, MCP, Agent Teams
  wails.json
```

L'app appelle les mêmes fonctions Go que le CLI :

```go
// app.go — méthodes exposées à Svelte via Wails bindings
func (a *App) GetStatus() (*installer.State, error)    { return installer.ReadState() }
func (a *App) Install(modules []string) error           { return installer.Install(modules) }
func (a *App) Update() (*registry.Diff, error)          { return update.FetchAndApply() }
func (a *App) Uninstall(module string) error            { return installer.Uninstall(module) }
```

### Distribution Homebrew Cask

Dans le même tap `izo/homebrew-tap` :

```ruby
# Casks/ulk-app.rb
cask "ulk-app" do
  version "4.2.0"
  sha256 "..."
  url "https://github.com/izo/ulk/releases/download/v#{version}/UlkApp-#{version}.dmg"
  name "ulk"
  desc "macOS app for managing ulk AI toolkit installations"
  homepage "https://izo.github.io/ulk/"
  app "ulk.app"
  zap trash: "~/.ulk"
end
```

`brew install --cask izo/tap/ulk-app`

---

## 5. Plan de migration progressive

> L'`install.sh` reste fonctionnel pendant toute la migration.
> Zéro downtime pour les utilisateurs existants.

### Phase 1 — Squelette CLI (sem 1-2)
- Initialiser le module Go, cobra, goreleaser
- Implémenter `internal/installer` avec feature parity install basique
- Tests unitaires du merge JSON (remplace Python heredoc)
- `ulk install` fonctionne en parallèle d'`install.sh`

### Phase 2 — Feature parity complète (sem 3-5)
- Tous les modules (`--with-vps`, `--with-teams`, etc.)
- `~/.ulk/state.json` opérationnel
- Rollback automatique
- `ulk update --check` + `ulk update`
- `ulk uninstall --module=X`
- bubbletea TUI (wizard + progress + status)

### Phase 3 — Homebrew (sem 5 + 3 jours)
- goreleaser configuré et testé
- Premier release `v4.2.0` via GitHub Actions
- `brew install izo/tap/ulk` opérationnel
- README mis à jour

### Phase 4 — Dépréciation install.sh (v4.3.0)
- `install.sh` devient un wrapper d'une ligne : `exec ulk install "$@"`
- Garde la rétrocompatibilité 1 version
- Supprimé en v4.4.0

### Phase 5 — App macOS (sem 6-11)
- Wails v2 scaffold
- Vues Dashboard + Modules (lecture state.json)
- Actions Install/Update/Uninstall
- Packaging DMG + Homebrew Cask
- `brew install --cask izo/tap/ulk-app`

---

## 6. Timing estimé (solo)

| Phase | Durée | Livrable |
|---|---|---|
| Phase 1 — Squelette Go | 2 semaines | `ulk install` basique fonctionnel |
| Phase 2 — Feature parity | 3 semaines | Parity complète + state + rollback |
| Phase 3 — Homebrew | 3-4 jours | `brew install izo/tap/ulk` |
| Phase 4 — Dépréciation bash | 0 (continu) | install.sh → wrapper |
| **Total Phase 1 CLI** | **~5-6 semaines** | |
| Phase 5 — App macOS | 5-6 semaines | `brew install --cask izo/tap/ulk-app` |
| **Total complet** | **~11-12 semaines** | |

⚠️ Estimation ±30% — dépend de la vélocité réelle et des imprévus Go (apprentissage bubbletea, goreleaser).

---

## 7. Risques

| Risque | Probabilité | Impact | Mitigation |
|---|---|---|---|
| bubbletea plus complexe qu'attendu | Moyenne | Moyen | `--no-tui` flag dès le début, TUI en dernier |
| goreleaser + tap config délicate | Faible | Moyen | 1 journée de spike avant de s'engager |
| Wails WebKit rendu différent selon macOS | Moyenne | Faible | Tester sur macOS 14 + 15 dès le départ |
| Utilisateurs Linux découvrent une régression | Faible | Élevé | Tests bats sur Linux via GitHub Actions matrix |
| Perte de feature bash obscure | Faible | Moyen | Audit ligne par ligne install.sh avant d'archiver |

---

## 8. Coûts

| Poste | Coût |
|---|---|
| Hébergement binaires | GitHub Releases — gratuit |
| Homebrew tap | GitHub repo — gratuit |
| Signing macOS (Developer ID) | 99€/an (Apple Developer Program) — requis pour Cask signé |
| CI/CD goreleaser | GitHub Actions — gratuit (public repo) |

---

## 9. Prochaine étape recommandée

```
Si go signal :
  1. Init repo Go dans framework/cli/ (ou repo séparé cli-ulk)
  2. Spike goreleaser (1 jour) : valider la chaîne build → release → tap
  3. Implémenter internal/installer/state.go en premier
     (c'est le delta le plus important vs le bash actuel)
  4. Claude Code / task-runner peut implémenter phase 1-3 sur /batch
```

Fichier de référence pour la spec : ce document + `framework/agents/registry.json`
(liste exhaustive des modules à supporter).
