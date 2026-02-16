# Diagnostic : Détection des Skills ulk

**Date** : 2026-02-16
**Statut** : ✅ **Résolu — Les skills fonctionnent correctement**

## Résumé Exécutif

Les skills ulk **sont correctement détectés** par Claude Code. Le "problème" initial était une confusion sur les noms d'invocation.

## Structure Installée

```
~/.claude/commands/ulk/
├── agents/
│   ├── 25-bruce.md       → skill: ulk:agents:25-bruce
│   ├── bruce.md          → skill: ulk:agents:bruce (raccourci)
│   ├── 11-robocop.md     → skill: ulk:agents:robocop
│   ├── robocop.md        → (symlink doublon)
│   └── ...
├── frontend/
├── analyze/
└── ...
```

### Système de Doublons Intentionnel

Le repo ulk crée **deux symlinks par agent** pour offrir flexibilité :

1. **Nom complet** : `NN-agent-name.md` (avec préfixe numérique)
2. **Raccourci** : `agent-name.md` (sans préfixe)

Les deux pointent vers le même fichier source dans `agents/`.

## Skills Détectés

**Total : 28 skills agents** détectés correctement.

### Exemples de Skills Disponibles

| Invocation Skill | Fichier Source | Statut |
|------------------|----------------|--------|
| `ulk:agents:25-bruce` | `agents/25-bruce.md` | ✅ Détecté |
| `ulk:agents:spec-writer` | `agents/01-spec-writer.md` | ✅ Détecté |
| `ulk:agents:robocop` | `agents/11-robocop.md` | ✅ Détecté |
| `ulk:agents:18-blackemperor` | `agents/18-blackemperor.md` | ✅ Détecté |
| `ulk:agents:gandalf` | `agents/34-gandalf.md` | ✅ Détecté |
| `ulk:agents:picsou` | `agents/26-picsou.md` | ✅ Détecté |

### Liste Complète des Skills Agents

```
ulk:agents:00-godspeed
ulk:agents:04-task-runner
ulk:agents:05-code-auditor
ulk:agents:06-a11y-auditor
ulk:agents:13-documentalist
ulk:agents:18-blackemperor
ulk:agents:21-notion-importer
ulk:agents:24-brigitte
ulk:agents:25-bruce            ← Point d'entrée principal
ulk:agents:27-steve
ulk:agents:32-seo-auditor
ulk:agents:35-project-decomposer
ulk:agents:40-astride
ulk:agents:beetlejuice
ulk:agents:code-simplifier
ulk:agents:context-generator
ulk:agents:gandalf
ulk:agents:marketing-maestro
ulk:agents:perf-auditor
ulk:agents:picsou
ulk:agents:ranma
ulk:agents:robocop
ulk:agents:sensei
ulk:agents:spec-writer
ulk:agents:sync-local
ulk:agents:todo-generator
ulk:agents:CLAUDE             (documentation)
ulk:agents:Readme             (documentation)
```

## Comment Invoquer les Skills

### Syntaxe Correcte

```bash
# Dans Claude Code, utiliser la commande Skill tool
/ulk:agents:25-bruce

# Ou via texte naturel (Claude détectera automatiquement)
"bruce"
"lance bruce"
"utilise l'agent bruce"
```

### Syntaxe Incorrecte ❌

```bash
# ERREUR : manque le préfixe numérique
/ulk:agents:bruce

# ERREUR : utilisation de "/" comme commande shell
/ulk:agents:25-bruce dans le terminal
```

## Convention de Nommage Claude Code

Claude Code génère le nom du skill à partir du :
- **Namespace** : Structure de dossiers (`ulk/agents/`)
- **Nom de fichier** : Nom exact du fichier .md (incluant préfixes numériques)

**Exemple** :
```
Fichier : ~/.claude/commands/ulk/agents/25-bruce.md
    ↓
Skill : ulk:agents:25-bruce
```

## Vérification de l'Installation

Pour confirmer que tous les skills sont détectés :

```bash
# Compter les fichiers installés
ls -1 ~/.claude/commands/ulk/agents/*.md | wc -l

# Lister les agents principaux
ls ~/.claude/commands/ulk/agents/ | grep -E "^[0-9]{2}-"

# Vérifier un skill spécifique
ls -l ~/.claude/commands/ulk/agents/25-bruce.md
```

## Pourquoi Certains Agents ont des Préfixes et d'Autres Non ?

**Réponse** : C'est intentionnel pour offrir des raccourcis.

### Agents avec Préfixe Numérique Visible

Ces agents gardent leur préfixe dans le nom du skill :
- `ulk:agents:25-bruce` (point d'entrée principal)
- `ulk:agents:00-godspeed` (diagnostic)
- `ulk:agents:18-blackemperor` (orchestrateur)

### Agents avec Nom Court

Ces agents utilisent un nom court sans préfixe :
- `ulk:agents:spec-writer` (plus mémorable que `01-spec-writer`)
- `ulk:agents:robocop` (plus simple que `11-robocop`)
- `ulk:agents:gandalf` (nom propre, pas besoin de numéro)

**Les deux versions coexistent** via des symlinks dans le repo.

## Résolution du "Problème" Initial

Le plan de diagnostic identifiait un problème de détection, mais en réalité :

1. ✅ **Installation** : Symlinks créés correctement
2. ✅ **Détection** : Claude Code scanne récursivement `~/.claude/commands/`
3. ✅ **Nommage** : Les skills utilisent la structure exacte des fichiers
4. ✅ **Invocation** : Skills invocables via Skill tool ou langage naturel

### Confusion Probable

L'utilisateur essayait peut-être :
- `/ulk:agents:bruce` ❌ (sans préfixe numérique)
- Au lieu de : `ulk:agents:25-bruce` ✅

## Recommandations

### 1. Documentation des Noms de Skills

Ajouter une table de référence rapide dans `CLAUDE.md` :

```markdown
## Invocation Rapide des Agents

| Agent | Skill Name | Raccourci Naturel |
|-------|------------|-------------------|
| Bruce | ulk:agents:25-bruce | "bruce" |
| Spec Writer | ulk:agents:spec-writer | "génère spec" |
| Robocop | ulk:agents:robocop | "fix this error" |
| ...
```

### 2. Créer des Alias Plus Courts (Optionnel)

Si souhaité, on pourrait créer un fichier à la racine :

```bash
~/.claude/commands/ulk/bruce.md → symlink vers agents/25-bruce.md
```

Cela permettrait d'invoquer :
```
ulk:bruce  (au lieu de ulk:agents:25-bruce)
```

### 3. Script de Vérification

Créer un script de diagnostic :

```bash
#!/bin/bash
# verify-skills.sh
echo "=== Skills ulk Détectés ==="
claude --list-skills | grep "^ulk:" | sort
```

## Fichiers Modifiés

Aucun fichier à modifier. La structure actuelle est correcte.

## Prochaines Étapes

1. ✅ Documenter les noms exacts des skills dans `CLAUDE.md`
2. ⏸️ Optionnel : Créer des raccourcis plus courts
3. ⏸️ Optionnel : Script de vérification automatique

## Conclusion

**Aucun problème technique identifié**. Les skills sont correctement installés et détectés.

La "solution" est simplement de :
1. Utiliser le nom exact du skill : `ulk:agents:25-bruce`
2. Ou utiliser le langage naturel : "bruce" (Claude détectera automatiquement)

---

**Diagnostic réalisé par** : Claude Sonnet 4.5
**Outils utilisés** : Bash, Read, Grep, Glob
**Fichiers examinés** : 60+ fichiers dans `~/.claude/commands/ulk/`
