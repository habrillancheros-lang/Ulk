# Migration Guide — ulk CLI

## v4 → v5

### Ce qui change

| Aspect | v4 | v5 |
|--------|----|----|
| Point d'entrée | `install.sh` (bash) | `install.sh` → wrapper `ulk install` (Go) |
| État | absent | `~/.ulk/state.json` (SchemaVersion 1) |
| Rollback | manuel | automatique (`~/.ulk/backups/`) |
| Modules | flags bash | 44 modules typés (7 types) |
| Distribution | script curl | goreleaser · brew · binaires signés |

### Étapes de migration

```bash
# 1. Mettre à jour le repo
git pull

# 2. Compiler et installer
./install.sh

# 3. Vérifier l'installation
ulk verify

# 4. Si doctor signale un schema outdated
ulk migrate
```

### Secret Homebrew (pour les mainteneurs)

Le pipeline de release (`release.yml`) requiert le secret `HOMEBREW_TAP_TOKEN` dans les GitHub Actions secrets du repo `izo/ulk`.

Ce token est un Personal Access Token GitHub avec scope `repo` sur le repo tap (`izo/homebrew-ulk`).

```
Settings → Secrets and variables → Actions → New repository secret
Name    : HOMEBREW_TAP_TOKEN
Value   : ghp_xxxxxxxxxxxxxxxxxxxx
```

Le tap cible : `github.com/izo/homebrew-ulk` (repo public, créer avant le premier tag).

### Nouvelles commandes v5

| Commande | Usage |
|----------|-------|
| `ulk doctor` | Diagnostique l'installation + `--fix` pour auto-corriger |
| `ulk self-update` | Met à jour le binaire ulk depuis GitHub Releases |
| `ulk migrate` | Migration schema `state.json` (idempotent) |
| `ulk ma` | Lance un Managed Agent (Anthropic beta) |
| `ulk completion bash\|zsh\|fish` | Génère le script d'autocomplétion |

### Rollback manuel

Si une installation échoue et que le rollback automatique ne suffit pas :

```bash
# Lister les backups
ls ~/.ulk/backups/

# Restaurer manuellement
cp -r ~/.ulk/backups/<version>/commands/ulk ~/.claude/commands/ulk
cp    ~/.ulk/backups/<version>/agents/ulk-*.md ~/.claude/agents/
```

### Notes iCloud Drive

Si le repo est dans iCloud Drive, les fichiers peuvent se dupliquer avec un suffix `" 2"` (e.g. `doctor 2.go`). Ces fichiers sont exclus par `.gitignore` (`* 2.*`). En cas de perte, restaurer depuis git : `git checkout HEAD -- framework/cli/`.
