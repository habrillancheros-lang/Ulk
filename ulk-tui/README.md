# ulk-tui

Dashboard de diagnostic terminal pour ulk, construit avec [Ratatui](https://ratatui.rs/) 🦀

## 🎯 Fonctionnalités

- **Dashboard en temps réel** : Affiche le statut de l'installation ulk
- **Comptage des skills** : Détecte automatiquement tous les agents installés
- **Catégories** : Vue par catégorie (Agents, Frontend, Analyze, Deploy, Test)
- **Activité récente** : Historique des dernières actions
- **Thème Nord** : Interface sombre élégante et moderne
- **Navigation clavier** : Contrôle complet au clavier

## 📦 Installation

### Prérequis

- Rust 1.70+ ([rustup.rs](https://rustup.rs/))
- ulk installé (`./install.sh` depuis le repo principal)

### Build

```bash
# Debug
cargo build

# Release (optimisé)
cargo build --release
```

## 🚀 Utilisation

### Lancer le Dashboard

```bash
# Mode debug
cargo run

# Ou directement le binaire release
./target/release/ulk-tui
```

### Raccourcis Clavier

| Touche | Action |
|--------|--------|
| `↑` / `↓` | Naviguer dans les catégories |
| `r` | Rafraîchir le diagnostic |
| `d` | Afficher/masquer les détails |
| `Enter` | Sélectionner (affiche détails) |
| `q` | Quitter |

## 📊 Interface

```
┌─────────────────────────────────────────────────────────────────┐
│ 🐺 ulk Diagnostic Dashboard  ✓  59 skills detected            │
└─────────────────────────────────────────────────────────────────┘
┌─ Skills by Category ──────────┬─ Recent Activity ───────────────┐
│                               │                                  │
│ Agents     ━━━━━━━━━━  59/59 │ 10:42  ✓ bruce invoked         │
│ Frontend   ━━━━━━━░░░   7/10 │ 10:38  ✓ spec-writer (2.3s)   │
│ Analyze    ━━━━━░░░░░   5/10 │ 10:35  ⚠ robocop: python3 err │
│ Deploy     ━━━━━░░░░░   5/10 │ 10:30  ✓ Installation OK       │
│ Test       ━━░░░░░░░░   2/10 │                                 │
│                               │                                  │
└───────────────────────────────┴──────────────────────────────────┘
┌─────────────────────────────────────────────────────────────────┐
│        [r] Refresh  [d] Details  [↑↓] Navigate  [q] Quit       │
└─────────────────────────────────────────────────────────────────┘
```

## 🎨 Thème

Le TUI utilise le **thème Nord** avec les couleurs suivantes :

- **Nord 0-3** : Arrière-plans (noir à gris foncé)
- **Nord 4** : Texte principal
- **Nord 8** : Accents bleus
- **Nord 11** : Erreurs (rouge)
- **Nord 13** : Warnings (jaune)
- **Nord 14** : Succès (vert)

## 🏗️ Architecture

```
ulk-tui/
├── Cargo.toml           # Dépendances Rust
├── src/
│   ├── main.rs          # Entry point, event loop
│   ├── app.rs           # État de l'application
│   ├── ui.rs            # Rendu Ratatui (Nord theme)
│   └── diagnostic.rs    # Logique de diagnostic ulk
└── README.md
```

### Modules

- **main.rs** : Initialise le terminal, gère la boucle d'événements
- **app.rs** : Structure `App` avec état et méthodes (refresh, navigation)
- **ui.rs** : Rendering avec Ratatui (header, catégories, activité, footer)
- **diagnostic.rs** : Exécute `find` pour compter les skills installés

## 🔧 Dépendances

| Crate | Version | Usage |
|-------|---------|-------|
| `ratatui` | 0.28 | Framework TUI |
| `crossterm` | 0.28 | Terminal backend |
| `clap` | 4.5 | CLI arguments |
| `serde` | 1.0 | Sérialisation |
| `anyhow` | 1.0 | Gestion d'erreurs |

## 📈 Performance

- **Binary size** : ~2-3 MB (release)
- **Render time** : < 1ms
- **Startup time** : < 50ms
- **Memory** : ~5 MB

## 🚧 Roadmap

### Phase 1 (Actuel) ✅
- [x] Dashboard de diagnostic
- [x] Comptage des skills
- [x] Navigation clavier
- [x] Thème Nord

### Phase 2 (Prochainement)
- [ ] Parser la sortie de `diagnostic-skills.sh`
- [ ] Graphiques sparkline pour l'historique
- [ ] Mode watch (auto-refresh toutes les 5s)
- [ ] Export des rapports en Markdown

### Phase 3 (Futur)
- [ ] Lanceur d'agents interactif
- [ ] Gestionnaire de projets
- [ ] Visualisateur d'audits
- [ ] Thèmes configurables

## 🐛 Limitations Connues

- **Activité récente** : Actuellement mockée (pas encore connectée aux logs réels)
- **Détails** : Touche `d` affiche les détails mais contenu non implémenté
- **macOS uniquement** : Testé sur macOS, devrait fonctionner sur Linux (non testé)

## 🤝 Contribution

Pour contribuer au TUI :

1. Créer une branche : `git checkout -b feature/ma-feature`
2. Développer et tester : `cargo test && cargo run`
3. Commit : `git commit -m "feat(tui): ma feature"`
4. Push et PR

## 📝 Licence

Même licence que le projet principal ulk.

## 🔗 Liens

- **Ratatui** : https://ratatui.rs/
- **Nord Theme** : https://www.nordtheme.com/
- **ulk** : https://github.com/izo/ulk

---

**Créé avec** ❤️ et Rust 🦀
