# ulk

AI Development Toolkit pour Claude Code.

[![Live Demo](https://img.shields.io/badge/demo-live-blue)](https://izo.github.io/ulk/)
[![GitHub](https://img.shields.io/github/stars/izo/ulk?style=social)](https://github.com/izo/ulk)
[![Version](https://img.shields.io/badge/version-4.0.0-purple)](https://github.com/izo/ulk/releases)

## Pourquoi "ulk" ?

**Bruce**, de son vrai nom **Ulk**, est un Vallhund suédois — une race de chien viking millénaire, trapue et intrépide, surnommée "le chien des Vikings".

Comme son ancêtre qui accompagnait les drakkars à travers les mers nordiques, Ulk accompagne les développeurs à travers les océans de code. Petit mais costaud, il ne recule devant aucun défi.

> Le nom "ulk" signifie "loup" en vieux norrois.

## Installation

```bash
curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash
```

Ou depuis le dépôt cloné :

```bash
./install.sh                          # Installation de base (compile bin/ulk si Go présent)
./install.sh --with-vps               # + agents VPS
./install.sh --with-teams             # + Agent Teams
```

Mise à jour : `git pull && ./install.sh` — Désinstallation : `./uninstall.sh`

### CLI Go (v4+)

```bash
bin/ulk install   # Installeur TUI (Charmbracelet)
bin/ulk check     # Diagnostic CLI + Skills
bin/ulk verify    # Vérification installation
bin/ulk uninstall # Désinstallation interactive
```

Binaires pré-compilés disponibles sur [GitHub Releases](https://github.com/izo/ulk/releases).

## Par où commencer

| Commande | Ce que ça fait |
|----------|---------------|
| `/ulk:bruce` | Point d'entrée principal — détecte l'état du projet et orchestre tout |
| `/ulk:godspeed` | Diagnostic rapide : stack, état, prochaine action suggérée |
| `/ulk:shuri` | Pipeline doc : spec → todo Kanban → sync |
| `/ulk:sargeras` | Audit omniscient 10 axes avec score et verdict |
| `/ulk:2b3` | Checkpoint fin de session : lint → docs → commit |

## Documentation

- **[Guide](docs/guide.md)** — Démarrage, workflows, FAQ
- **[Référence des agents](docs/reference.md)** — Les 71+ agents par catégorie
- **[ADR](docs/adr.md)** — Décisions d'architecture et leurs raisons
- **[Glossaire](docs/glossaire.md)** — Terminologie ulk
- **[Spec projet](docs/spec.md)** — État et roadmap du projet
