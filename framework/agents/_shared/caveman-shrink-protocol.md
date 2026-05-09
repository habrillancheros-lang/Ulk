# Caveman-Shrink Protocol

> Compresse en place les `description` des MCP `tools/list` / `prompts/list` / `resources/list` — cible le poste budget **cache write (44%, $153/mois)**.
> Spec : `docs/09-research/spike-caveman-shrink.md` · Module installer : `--with-caveman-shrink`

## Quand wrapper un MCP

| Situation | Action |
|---|---|
| MCP sans CLI native (Figma) | ✅ Wrap avec caveman-shrink |
| MCP avec CLI native (`gh`, `vercel`, `notion`, `linear`) | ❌ Désinstaller le MCP (priorité CLI > MCP) |
| MCP local développé maison | ⚠️ Wrap optionnel — mesurer d'abord |

Règle TOK-006 : suppression d'un MCP > wrap d'un MCP > rien.

## Activation

```bash
# 1. Installer le proxy npm
./install.sh --with-caveman-shrink

# 2. Wrapper les serveurs MCP enregistrés
./framework/tools/caveman-shrink-wrap.sh apply           # tous
./framework/tools/caveman-shrink-wrap.sh apply --server figma  # un seul
./framework/tools/caveman-shrink-wrap.sh status          # liste
./framework/tools/caveman-shrink-wrap.sh revert          # restaurer

# 3. Redémarrer Claude Code pour relire ~/.claude/mcp.json
```

## Garanties

- **Backup automatique** : `~/.claude/mcp.json.bak` créé avant le premier `apply`. Préservé sur les `apply` suivants.
- **Idempotent** : un serveur déjà wrappé est laissé tel quel.
- **Réversible** : `revert` restaure la config initiale.
- **Préservé byte-for-byte** : noms d'outils, paramètres, schemas, URLs, paths, identifiers. Seules les `description` (prose) sont compressées.

## Coexistence

| Levier | Cible | Stade pipeline |
|---|---|---|
| **caveman-shrink** (ici) | MCP `tools/list` descriptions | avant turn (cache write) |
| **caveman-output** skill | Output agents | dans turn (output) |
| **caveman-compress** skill | CLAUDE.md, specs | hors turn (cache write fichiers) |
| **frontmatter `caveman: true`** | Sortie d'un agent | dans turn (output) |
| **Context Mode hook** | Output Bash/MCP > 8 KB | post-call (output) |
| **RTK proxy** | Output Bash verbose | post-call (output) |

Indépendants — peuvent tous être actifs simultanément.

## Risque connu

Description compressée → ambiguïté pour Claude. Mitigation : sentinel preserve les `name` (identifiants exacts) ; seule la prose est touchée. En cas de comportement bizarre d'un MCP wrappé : `revert` immédiat + reporter.
