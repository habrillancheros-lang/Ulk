# CLI Tools Protocol

## Principe
Préférer les CLI aux MCP. Les CLI sont natifs au terminal, ne consomment pas de contexte,
et les modèles les connaissent par entraînement.

## Découverte
Avant d'utiliser un outil, vérifier sa disponibilité :
- `command -v <tool>` pour vérifier la présence
- `<tool> --help` pour découvrir les sous-commandes
- Ne jamais supposer qu'un outil est installé sans vérifier

## Outils prioritaires (CLI > MCP)
- **Git/GitHub** : `gh` (jamais le MCP GitHub)
- **Déploiement** : `vercel` CLI (jamais le MCP Vercel)
- **Base de données** : `neonctl` si Neon, sinon `psql`/`mysql` direct
- **Containers** : `docker`, `kubectl` direct

## Outils MCP maintenus (pas de CLI viable)
- **Figma** : MCP requis (pas de CLI pour lire les nodes/tokens)
- **Notion** : MCP préféré (API REST possible mais verbose)
- **Linear** : MCP préféré (API GraphQL possible mais verbose)
- **Bulk filesystem** : MCP optionnel pour lire/écrire N fichiers en 1 appel (réduit les tokens de ~50%). Voir `_shared/bulk-operations-protocol.md`. Config : `claude mcp add filesystem-bulk -- uvx filesystem_operations_mcp`

## LLM local (macOS uniquement)
- **apfel** : CLI Apple Intelligence — deleguer les micro-taches (extraction, classification, resume) a Apple Intelligence au lieu de consommer des tokens Claude. Gratuit, local, ~1-3s. Voir `_shared/apfel-protocol.md`. Install : `brew install Arthur-Ficial/tap/apfel`

## Composition
Utiliser les pipes Unix pour chaîner :
```bash
gh issue list --json number,title | jq '.[] | select(.title | test("bug"))'
vercel ls --json | jq '.[0].url'
```

## Règle d'or
Si `command -v <tool>` retourne un résultat → utiliser le CLI.
Si non → vérifier si un MCP est configuré via `/mcp`.
Si aucun des deux → informer l'utilisateur de l'outil manquant.
