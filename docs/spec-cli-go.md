---
title: "Spécification — ulk CLI (refonte Go)"
type: spec
version: "1.0.0"
date: 2026-04-25
status: active
author: tony → shuri
phase: 1 (CLI Go) + 2 (app macOS, outline)
tags:
  - cli
  - go
  - refonte
  - installateur
  - homebrew
---

# Spécification — ulk CLI (refonte Go)

> Sous-projet de ulk v5.x. Remplace `install.sh` + `framework/install/*.sh` (1688 lignes bash).
> Architecture définie dans `docs/engineering-audit.md`.

---

## 1. Contexte et objectifs

### 1.1 Problème

L'installateur actuel est un script bash de 1688 lignes réparties sur 4 fichiers. Il fonctionne
mais atteint ses limites structurelles :

- **Pas de state tracking** — l'état de l'installation est recalculé en inspectant `~/.claude/`
  à chaque exécution plutôt que stocké
- **Mise à jour tout-ou-rien** — `git pull && ./install.sh` réinstalle l'intégralité, sans
  différencier ce qui a changé
- **Merge JSON fragile** — la fusion des hooks dans `settings.json` est assurée par un heredoc
  Python embarqué dans bash, déjà patché plusieurs fois
- **Pas de rollback automatique** — des backups `.bak.timestamp` sont créés mais non restaurés
  en cas d'échec
- **Pas de désinstallation modulaire** — impossible de désinstaller un seul skill/module
- **Distribution** — requiert `git clone` + bash + Python, frein à l'adoption

### 1.2 Vision

Un binaire unique `ulk` distribué via Homebrew qui :
- connaît l'état de l'installation à tout moment (`~/.ulk/state.json`)
- met à jour sélectivement (seuls les fichiers dont le hash a changé)
- rollback automatiquement en cas d'échec
- offre une TUI bubbletea aussi soignée que gum mais sans dépendance externe

### 1.3 Périmètre

| Inclus — Phase 1 | Exclus — Phase 1 |
|---|---|
| CLI `ulk` (Go, binaire statique) | App macOS (Phase 2) |
| Feature parity complète avec install.sh | Serveur/daemon background |
| State tracking `~/.ulk/state.json` | Gestion multi-machine |
| Rollback automatique | Marketplace de skills tiers |
| Mise à jour incrémentale | UI graphique |
| Désinstallation modulaire | |
| Distribution Homebrew (macOS + Linux) | |
| TUI bubbletea (wizard + progress + status) | |

---

## 2. Utilisateurs et cas d'usage

### 2.1 Persona principal

**Développeur solo ou lead tech** — utilise Claude Code quotidiennement, installe ulk une fois
puis met à jour occasionnellement. Préfère `brew install` à `git clone && ./install.sh`.
N'est pas nécessairement expert bash.

### 2.2 Cas d'usage prioritaires

**UC-01 — Première installation**
```
brew install izo/tap/ulk
ulk install
```
TUI bubbletea : sélecteur de modules avec cases à cocher, confirmation, barre de progression.
Résultat : 79 agents + skills installés dans `~/.claude/`, `~/.ulk/state.json` créé.

**UC-02 — Mise à jour**
```
brew upgrade ulk          # met à jour le binaire
ulk update                # met à jour les agents/skills
```
Diff des checksums → copie uniquement les fichiers modifiés → mise à jour `state.json`.
Si échec en cours : rollback automatique vers la version précédente.

**UC-03 — Ajout d'un module optionnel**
```
ulk install --with-vps
```
Installe uniquement les agents VPS, met à jour `state.json`. Ne retouche pas les autres modules.

**UC-04 — Désinstallation modulaire**
```
ulk uninstall --module=swift-skills
```
Supprime uniquement les skills Swift de `~/.claude/skills/swift-*/`, met à jour `state.json`.

**UC-05 — Diagnostic**
```
ulk status      # affiche modules installés, version, dernière mise à jour
ulk verify      # vérifie l'intégrité de l'installation
ulk check       # diagnostique CLIs disponibles (gh, vercel, neonctl…)
```

**UC-06 — Dry-run**
```
ulk install --dry-run
```
Simule sans rien modifier. Affiche exactement ce qui serait copié/supprimé.

---

## 3. Spécifications fonctionnelles

### 3.1 Commandes CLI

#### `ulk install`

```
ulk install [OPTIONS]

Options :
  --with-vps              Inclure agents VPS
  --with-teams            Activer Agent Teams (expérimental)
  --with-figma-mcp        Configurer serveur MCP Figma
  --with-stitch-mcp       Configurer serveur MCP Stitch
  --with-addy-skills      Skills addyosmani
  --with-a11y-skills      Skills accessibilité (RAWeb/RAAM)
  --with-obsidian-skills  Skills Obsidian (kepano)
  --with-nothing-design   Skill Nothing design system
  --with-memory-loop      Hooks memory loop
  --with-xavier-hook      Hook SessionStart Xavier
  --with-cli-telemetry    Hook CLI usage tracking
  --with-cwb-app-icon     Skill cwb-app-icon
  --dry-run               Simuler sans modifier
  --no-tui                Mode non-interactif (CI/CD friendly)
  --profile [web|ios|mobile|full]  Profil de skills prédéfini
```

Comportement :
1. Si `~/.ulk/state.json` absent → première installation → lancer wizard TUI
2. Si `state.json` présent + aucune option → réinstaller avec les mêmes modules qu'avant
3. Toujours créer un backup avant de modifier `~/.claude/commands/ulk/`
4. Écrire `state.json` en dernier (après succès complet)

#### `ulk update`

```
ulk update [OPTIONS]

Options :
  --check    Vérifier la disponibilité d'une mise à jour sans l'appliquer
  --force    Forcer même si les checksums sont identiques
```

Comportement :
1. Lire `state.json` → checksums actuels
2. Calculer checksums de la source locale (après `brew upgrade ulk` le binaire est déjà à jour)
3. Diff → liste des fichiers modifiés
4. Afficher le diff à l'utilisateur (combien de fichiers, quels modules)
5. Confirmer → copier uniquement les fichiers modifiés
6. Rollback si erreur en cours de copie

#### `ulk uninstall`

```
ulk uninstall [OPTIONS]

Options :
  --module [nom]   Désinstaller un module spécifique
  --all            Désinstaller ulk complètement
```

#### `ulk status`

Affiche (via lipgloss) :
- Version installée vs version disponible
- Liste des modules actifs/inactifs
- Date dernière mise à jour
- Nombre d'agents, skills

#### `ulk verify`

Reproduit le comportement de `./install.sh --verify` :
- Vérifie les chemins clés dans `~/.claude/`
- Vérifie Node.js, Claude CLI
- Vérifie apfel + ollama (optionnel)

#### `ulk check`

Reproduit `./install.sh --check` / `framework/tools/check-tools.sh` :
- Inventaire des CLIs disponibles (gh, vercel, neonctl…)
- Inventaire des skills installées

### 3.2 TUI bubbletea

#### Wizard d'installation (première fois)

```
┌─ ulk — Installation ────────────────────────────────┐
│                                                      │
│  Sélectionnez les modules à installer :              │
│                                                      │
│  [x] Figma skills (7)     figma-use · implement…    │
│  [x] Swift skills (7)     SwiftUI · SwiftData…      │
│  [x] Flutter skills (2)   Flutter Tester · OWASP    │
│  [x] context-audit        /context-audit             │
│  [ ] VPS agents           agents serveur             │
│  [ ] Agent Teams          expérimental               │
│  [ ] CLI telemetry        analytics usage            │
│  [ ] Memory loop          hooks mémoire              │
│  [ ] Xavier hook          vérif contexte             │
│                                                      │
│  [Entrée] Confirmer   [Espace] Sélectionner          │
└──────────────────────────────────────────────────────┘
```

#### Barre de progression

```
  Installing ulk v4.2.0

  ████████████████████░░░░  78%

  → Copying agents/orchestrators/…   (47/79)
```

#### Status dashboard (`ulk status`)

```
  ulk v4.2.0  ·  installed 2026-04-25  ·  up to date

  MODULES
  ✓  figma-skills    7 skills
  ✓  swift-skills    7 skills
  ✓  flutter-skills  2 skills
  ✓  context-audit
  ○  vps             --with-vps
  ○  agent-teams     --with-teams

  AGENTS     79 installés  →  ~/.claude/commands/ulk/
  SUBAGENTS  11 agents mémoire
```

### 3.3 State file — `~/.ulk/state.json`

Schema complet :

```json
{
  "version": "4.2.0",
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
    "cwb-app-icon":   false,
    "addy-skills":    false,
    "a11y-skills":    false,
    "obsidian-skills":false,
    "nothing-design": false
  },
  "checksums": {
    "agents/": "sha256:...",
    "commands/": "sha256:...",
    "skills/figma": "sha256:..."
  },
  "claudeDir": "/Users/xxx/.claude",
  "backup": {
    "path": "~/.ulk/backups/4.1.0/",
    "version": "4.1.0",
    "createdAt": "2026-04-25T14:00:00Z"
  }
}
```

### 3.4 Merge JSON (hooks/settings)

Remplace le heredoc Python embarqué dans `skills.sh`.

Règles de merge (identiques à l'actuel) :
- Déduplication par `(matcher, command)` — ne jamais écrire deux fois le même hook
- Si le matcher existe déjà → fusionner les hooks dans l'entrée existante
- Sinon → ajouter l'entrée
- Préserver toutes les entrées existantes non-ulk

Doit passer les tests unitaires Go (`config/hooks_test.go`) avec les fixtures
des cas déjà patchés (cli-telemetry, memory-loop, xavier).

---

## 4. Spécifications techniques

### 4.1 Langage et dépendances

| Composant | Choix |
|---|---|
| Langage | Go 1.22+ |
| CLI framework | `cobra/v2` |
| TUI | `bubbletea` + `lipgloss` + `bubbles` |
| JSON | `encoding/json` (stdlib) |
| Checksums | `crypto/sha256` (stdlib) |
| HTTP (update check) | `net/http` (stdlib) |
| Build | `goreleaser` |
| Tests | `testing` (stdlib) + `testify` |

Aucune dépendance runtime pour l'utilisateur final. Binaire statique (`CGO_ENABLED=0`).

### 4.2 Structure de projet

```
framework/cli/                  # ou repo séparé ulk-cli
  cmd/
    ulk/
      main.go
      root.go                   # cobra root + flags globaux
      install.go
      update.go
      uninstall.go
      status.go
      verify.go
      check.go
  internal/
    installer/
      installer.go
      modules.go                # définition des 14 modules
      state.go                  # r/w ~/.ulk/state.json
      rollback.go
    config/
      hooks.go                  # merge hooks settings.json
      hooks_test.go
      settings.go               # settings.local.json (Agent Teams…)
    registry/
      registry.go               # parse agents/registry.json
      diff.go                   # checksums diff
    tui/
      wizard.go                 # sélecteur modules bubbletea
      progress.go
      status.go
    update/
      updater.go
  .goreleaser.yml
  go.mod
  go.sum
  Makefile
```

### 4.3 Builds et distribution

Cibles de compilation :

| OS | Arch | Notes |
|---|---|---|
| darwin | arm64 | Apple Silicon (prioritaire) |
| darwin | amd64 | Intel Mac (rétrocompat) |
| linux | amd64 | CI/CD, VPS, WSL |
| linux | arm64 | Raspberry Pi, serveurs ARM |

Pipeline goreleaser → GitHub Actions (`on: push: tags: ["v*"]`) :
1. Compilation 4 cibles
2. Archives `.tar.gz` + checksums SHA256
3. GitHub Release avec changelog auto
4. Mise à jour formule `izo/homebrew-tap`

Formule Homebrew :
```ruby
class Ulk < Formula
  desc "AI-assisted development toolkit — 79 agents for Claude Code"
  homepage "https://izo.github.io/ulk/"
  version "4.2.0"

  on_macos do
    on_arm do
      url "https://github.com/izo/ulk/releases/download/v#{version}/ulk_Darwin_arm64.tar.gz"
    end
    on_intel do
      url "https://github.com/izo/ulk/releases/download/v#{version}/ulk_Darwin_amd64.tar.gz"
    end
  end

  on_linux do
    # …
  end

  def install
    bin.install "ulk"
  end

  test do
    system "#{bin}/ulk", "verify"
  end
end
```

### 4.4 Compatibilité avec l'existant

| Élément | Comportement |
|---|---|
| `~/.claude/` | Structure identique — aucun changement de chemin |
| `install.sh` | Reste fonctionnel pendant la transition (Phase 1-3) |
| `uninstall.sh` | Wrappé par `ulk uninstall --all` |
| `framework/tools/check-tools.sh` | Logique portée dans `ulk check` |
| `agents/registry.json` | Lu par `internal/registry/registry.go` |

`install.sh` devient en Phase 4 :
```bash
#!/usr/bin/env bash
exec ulk install "$@"
```

---

## 5. Tests

### 5.1 Tests unitaires (Go)

| Package | Couverture minimale |
|---|---|
| `internal/config` (merge JSON) | 90% — cas nominaux + edge cases (dedup, matcher existant) |
| `internal/installer/state` | 80% — r/w, corruption, chemin manquant |
| `internal/registry/diff` | 80% — diff checksums |
| `internal/installer/rollback` | 70% — backup + restore |

### 5.2 Tests d'intégration

- `ulk install --dry-run` ne doit rien écrire dans `~/.claude/`
- `ulk install --no-tui` doit être idempotent (second run = no-op si checksums identiques)
- `ulk uninstall --all` + `ulk install` → état identique à une première installation

### 5.3 Tests CI

Matrix GitHub Actions : `[darwin-arm64, linux-amd64]` × `[Go 1.22, Go 1.23]`.
Les tests sur darwin-arm64 ne peuvent pas tourner en GitHub Actions standard
(runners ARM macOS = payants) → utiliser linux pour la plupart + tests manuels macOS.

---

## 6. Plan de migration

Voir `docs/engineering-audit.md` section 5 — Plan de migration progressive.

Invariant : l'`install.sh` reste fonctionnel à chaque étape de la transition.

---

## 7. Phase 2 — App macOS (outline)

> Hors scope Phase 1. Documenté ici pour orienter les décisions d'architecture Phase 1.

**Stack** : Wails v2 (Go + frontend Svelte dans NSApp). Même module `internal/` que le CLI.

**Distribution** : Homebrew Cask dans le même tap `izo/homebrew-tap`.

**Vues** :
- **Dashboard** — état installation (lit `~/.ulk/state.json` en temps réel via fsnotify)
- **Modules** — toggles modules avec description, version, taille
- **Mises à jour** — diff version courante vs dernière release GitHub, changelog, bouton update
- **Paramètres** — hooks actifs, MCP configurés, Agent Teams

**Prérequis** : `ulk` binaire installé — l'app est une interface graphique, pas un remplacement.

**Signing** : Developer ID Application (99€/an Apple Developer Program).
Notarisation automatique via `goreleaser` + `gon`.

---

## 8. Décisions ouvertes

| Question | Options | Recommandation |
|---|---|---|
| Repo séparé ou dans ulk monorepo ? | `framework/cli/` vs `github.com/izo/ulk-cli` | Monorepo d'abord, extraction si le CLI grandit |
| Version CLI synchronisée avec ulk ? | Même numéro vs versioning indépendant | Même numéro (simplifie Homebrew formula) |
| `ulk update` = git pull ou binaire embarque les agents ? | Git pull + copy vs binaire self-contained | Git pull + copy (agents changent souvent, binaire resterait lourd) |
| Spike goreleaser avant de commencer ? | 1 journée de validation pipeline | Recommandé — valider la chaîne end-to-end avant de porter 1688 lignes |
