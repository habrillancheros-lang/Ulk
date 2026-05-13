---
paths:
  - "framework/community-skills/**/*.md"
---

# Skill Authoring Rules

Référence spec : [agentskills.io/specification](https://agentskills.io/specification)

## Frontmatter — champs requis

```yaml
---
name: my-skill          # Obligatoire. Doit correspondre EXACTEMENT au nom du répertoire parent.
description: >          # Obligatoire. Non-vide. Max 1024 chars.
  Ce que fait la skill, quand l'invoquer.
---
```

**Règle `name`** : 1–64 caractères, minuscules alphanumériques + tirets uniquement, pas de tiret en début/fin ni consécutif (`--`). Doit être identique au nom du répertoire parent — les parsers conformes rejettent les écarts.

## Frontmatter — champs officiels optionnels

```yaml
license: MIT                           # Identifiant SPDX de la licence
allowed-tools: Read Write Edit Bash    # Liste ESPACE-séparé (pas de tableaux YAML [])
metadata:                              # Map libre pour toutes les métadonnées additionnelles
  author: Prénom Nom
  version: "1.0.0"
  source: https://github.com/org/repo
  source-version: tag-ou-sha
  maintainer: izo
  compatibility: "Requires X..."
```

## Extensions ulk (hors spec, conservées au niveau racine)

Ces champs ont une valeur fonctionnelle pour Claude Code et ne doivent PAS être déplacés dans `metadata` :

| Champ | Usage |
|-------|-------|
| `context: fork` | Skill exécutée dans un contexte isolé (Claude Code) |
| `disable-model-invocation: true\|false` | Contrôle l'invocation du modèle (skills Figma) |

## Anti-patterns à éviter

```yaml
# ❌ name ne correspond pas au répertoire
# répertoire: swift-architecture/
name: swift-architecture-skill

# ❌ allowed-tools en tableau YAML
allowed-tools: [Read, Write, Edit]

# ❌ champs non-standard à la racine (mettre dans metadata)
source-url: https://...
source-version: 1.0
maintainer: izo
version: 1.0.0
compatibility: "Requires..."
author: Nom

# ❌ metadata: vide (null YAML — erreur de parsing possible)
metadata:
```

```yaml
# ✅ Correct
# répertoire: swift-architecture/
name: swift-architecture
description: Swift architecture patterns for MVVM, TCA, Clean Architecture.
license: MIT
metadata:
  author: Paul Hudson
  version: "1.0"
  source: https://github.com/twostraws/wwdc
  source-version: swift-6.1
  maintainer: izo
```

## Checklist avant commit

- [ ] `name` identique au nom du répertoire parent
- [ ] `description` non-vide (max 1024 chars)
- [ ] `allowed-tools` en liste espace-séparé si présent
- [ ] Métadonnées dans `metadata:` (pas à la racine)
- [ ] `metadata:` absent ou avec du contenu (jamais vide)
