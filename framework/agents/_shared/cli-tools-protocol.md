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
- **Cloudflare** : `wrangler` (KV, D1, R2, Workers, Pages — couvre ~90% du MCP `cloudflare-mcp`)
- **Google Workspace** : `gws` (`recommended` depuis 2026-04-29) — remplace les MCPs Calendar + Gmail + Drive (~10-12K tokens cumulés économisés). Install : `npm i -g @googleworkspace/cli`
- **Base de données** : `neonctl` si Neon, sinon `psql`/`mysql` direct
- **Containers** : `docker`, `kubectl` direct

## Linear — CLI-first (depuis 2026-04-29)

- **CLI** : `framework/tools/linear.sh` + `$LINEAR_API_KEY` + `jq` — prioritaire
- **Fallback MCP** : `mcp__claude_ai_Linear__*` si `LINEAR_API_KEY` absent ou pour les opérations complexes
- Protocole : `_shared/linear-protocol.md`

## Outils MCP maintenus (pas de CLI viable)
- **Figma** : MCP requis (pas de CLI pour lire les nodes/tokens) — namespace canonique : `mcp__plugin_figma_figma__*`

## Notion — CLI-first

- **CLI** : `notion` (`brew install notion-cli` + `notion auth`) — prioritaire
- **Fallback MCP** : si CLI absent ou non authentifié — voir `_shared/notion-protocol.md`

## Gestion documentaire (Obsidian-canonical, depuis 2026-04-29)

Trois CLIs **`required`** (registre `framework/tools/cli-registry.json`) couvrent toute la chaîne docs/spec/todo/recherche-web. Voir `_shared/obsidian-doc-protocol.md` pour le détail.

- **`notesmd-cli`** (Yakitrak, Go) — vault Obsidian sans nécessiter l'app desktop ouverte (utilisable en CI/headless). À utiliser pour toute interaction avec `docs/spec*.md`, `docs/spec.base`, `docs/todo.md`, `docs/_memory/**`. Install : `brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli`. Préféré à la CLI officielle Obsidian (qui exige Obsidian.app actif).
- **`defuddle`** (kepano) — extraction HTML → Markdown propre. **À privilégier sur `WebFetch`** dès que la sortie est réutilisée (note, spec, citation). Install : `npm install -g defuddle`.
- **`pandoc`** — conversion universelle de documents. **À invoquer dès qu'un agent lit/produit un format non-Markdown** : `.docx`, `.pdf`, `.rst`, `.org`, `.epub`, `.tex`, `.odt`, HTML riche. **Jamais de parser ad-hoc**. Install : `brew install pandoc` · `apt install pandoc` · `winget install pandoc`.

Règle d'enchaînement type :

```bash
# Brief Word client → spec Obsidian
pandoc -f docx -t markdown brief.docx | notesmd-cli create name="docs/spec/from-brief" content=-

# Article web → note de recherche Obsidian
defuddle parse https://example.com/article --markdown | notesmd-cli create name="docs/research/source" content=-
```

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
