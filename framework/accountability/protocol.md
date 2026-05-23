# Accountability Protocol

> Audit trail unifié des actions agents — fondation de la couche de gouvernance Ulk.
> Référence : promesse "Building the governance layer that keeps it accountable" (CLAUDE.md).

## Pourquoi

Avant cette couche, chaque agent loggait à sa façon (ou pas du tout). Killbill, Gandalf, Sargeras et ED-209 produisaient des rapports en silos sans pouvoir corréler les actions des agents au cours du temps.

L'**accountability journal** centralise toutes les mutations (Edit, Write, Bash, MultiEdit, NotebookEdit) dans un fichier JSONL versionné par projet, lisible par tous les agents d'audit.

## Principes

1. **Mutations only** — on ne logge pas Read/Grep/Glob (trop bruyant, pas "accountable" au sens gouvernance).
2. **Local au projet** — le journal vit dans `<projet>/.ulk-reports/accountability.jsonl`, pas dans `~/.claude/`. Chaque projet a sa propre piste d'audit.
3. **Append-only** — jamais de réécriture. Vieillissement via rotation (proposé : `accountability-YYYY-MM.jsonl` au-delà de 10k entrées).
4. **Zéro dépendance Claude tokens** — le hook tourne en local, n'invoque pas le LLM.
5. **Opt-in** — activé via `./install.sh --with-accountability`, jamais imposé.

## Format JSONL

Chaque ligne est un objet JSON :

```json
{
  "ts": "2026-04-27T14:23:51.123456",
  "tool": "Edit",
  "target": "framework/agents/orchestrators/bruce.md",
  "cwd": "/home/user/Ulk",
  "session": "abc123def",
  "agent": "task-runner",
  "token_estimate": 35,
  "details": {
    "bytes_changed": 142,
    "command_head": null
  }
}
```

### Champs

| Champ | Type | Description |
|-------|------|-------------|
| `ts` | string (ISO 8601) | Timestamp de l'invocation outil |
| `tool` | string | `Edit` · `Write` · `MultiEdit` · `NotebookEdit` · `Bash` |
| `target` | string\|null | Chemin du fichier modifié (ou commande tronquée pour Bash) |
| `cwd` | string | Working directory au moment de l'appel |
| `session` | string\|null | Identifiant de session (transcript_path stem si dispo) |
| `agent` | string | Agent auteur de la mutation — voir *Attribution v1.1* ci-dessous (**nouveau v1.1**) |
| `token_estimate` | int\|null | Estimation tokens consommés : `bytes_changed / 4` (1 token ≈ 4 chars) (**nouveau v1.1**) |
| `details.bytes_changed` | int\|null | Taille approx. du diff (Edit/Write) |
| `details.command_head` | string\|null | 80 premiers chars de la commande (Bash) |

### Outils tracés (par défaut)

| Outil | `target` | `details` notable |
|-------|----------|-------------------|
| `Edit` | `tool_input.file_path` | `bytes_changed` ≈ len(new_string) |
| `Write` | `tool_input.file_path` | `bytes_changed` = len(content) |
| `MultiEdit` | `tool_input.file_path` | `bytes_changed` = somme |
| `NotebookEdit` | `tool_input.notebook_path` | `bytes_changed` ≈ len(new_source) |
| `Bash` | premier mot de la commande | `command_head` |

### Outils ignorés (du journal mutations)

`Grep`, `Glob`, `WebFetch`, `WebSearch`, `Task`, `TodoWrite`, `ExitPlanMode`, tous les `mcp__*`. Lecture seule ou métadonnées — pas de mutation.

> Le tool `Read` est journalisé séparément dans `read-coverage.jsonl` (voir section *Read Coverage* ci-dessous). Il n'apparaît jamais dans `accountability.jsonl` — le principe "mutations only" du journal de gouvernance reste intact.

## Lecture

```bash
./framework/tools/accountability-report.sh                          # synthèse globale
./framework/tools/accountability-report.sh --since 2026-04-01       # depuis une date
./framework/tools/accountability-report.sh --tool Edit              # filtrer par outil
./framework/tools/accountability-report.sh --file CLAUDE.md         # filtrer par cible
./framework/tools/accountability-report.sh --json                   # sortie machine-readable
./framework/tools/accountability-report.sh --read-coverage          # rapport ratio doc loadable / doc lue
./framework/tools/accountability-report.sh --by-agent               # grouper par agent (v1.1)
./framework/tools/accountability-report.sh --by-agent --cost        # + coût estimé par agent (v1.1)
```

## Read Coverage (depuis 2026-05-16)

> Inspiré de `nav-stats` (alekspetrov/navigator) — voir spike `docs/research/spike-navigator-skills.md` (ULK-280).

Journal **séparé** `<projet>/.ulk-reports/read-coverage.jsonl` qui trace **uniquement** les invocations du tool `Read` pour mesurer le ratio "doc loadable / doc effectivement lue".

### Pourquoi un journal séparé

Le principe (1) du protocole — *mutations only* — reste intact. La lecture de fichiers est trop bruyante (10-100× plus fréquente qu'une mutation) pour partager le journal de gouvernance. Mais c'est exactement ce volume qui rend la métrique de couverture utile pour Gandalf et `/context-audit`.

### Format JSONL

```json
{
  "ts": "2026-05-16T18:42:01.123456",
  "tool": "Read",
  "target": "framework/agents/orchestrators/25-bruce.md",
  "cwd": "/home/user/Ulk",
  "session": "abc123",
  "details": {
    "size_bytes": 12450,
    "offset": null,
    "limit": null
  }
}
```

`offset` et `limit` reflètent les arguments du tool. `null` signifie un Read complet (par défaut 2000 lignes depuis le début).

### Métrique

Pour chaque entrée, le reporter calcule un **bytes_loaded_est** :

- Read complet (`offset = limit = null`) → `loaded = size_bytes`
- Read partiel → `loaded = min(limit × AVG_LINE_BYTES, size_bytes - offset × AVG_LINE_BYTES)` avec `AVG_LINE_BYTES = 70`

Le **coverage_ratio** par fichier = `sum(bytes_loaded_est) / size_bytes` (peut dépasser 100% en cas de relectures).

### Interprétation

| Signal | Lecture | Action |
|---|---|---|
| Ratio > 200% sur un fichier | Relectures multiples → cache contexte gaspillé | Mémoriser via `_memory/` ou pin via `loads_files` |
| Ratio < 20% sur un fichier > 200 lignes | Lecture exhaustive d'un gros fichier pour une info ponctuelle | Candidat à `/symbols list\|view\|refs` (LSP) |
| Global ratio > 70% | Lecture quasi-exhaustive de tout fichier ouvert | Session probablement saine côté Read |
| Global ratio < 30% | Lectures très ciblées | Bonne hygiène ou indice de fragmentation contexte |

### Consommateurs

- **Gandalf (34)** — drift / token waste signaux complémentaires aux 4 règles d'hygiène
- **`/context-audit`** — score 0-100 enrichi par le global coverage ratio
- **Killbill (56)** — détecter les fichiers gros + relus souvent comme candidats à compression / `/symbols`

### Limites

- `AVG_LINE_BYTES = 70` est une heuristique. Précision ±30% pour un mix code/prose typique.
- Pas de prise en compte du cache de lecture Claude Code (réutilisation après un précédent Read). Le ratio mesure les invocations `Read`, pas les bytes effectivement re-tokenisés.
- Les Reads d'images / PDF passent par le même tool mais leur "taille loadable" en tokens diffère fortement — le ratio reste indicatif.

## Consommateurs

Les agents suivants peuvent lire `accountability.jsonl` pour leurs audits :

- **Killbill (56)** — corréler les commandes coûteuses (Bash → vercel/neonctl) avec une fenêtre temporelle
- **Gandalf (34)** — détecter les patterns de drift contexte (trop de Edit sur le même fichier)
- **Sargeras (45)** — base factuelle pour l'audit 10 axes
- **ED-209 (52)** — détecter les écritures suspectes (modifs de hooks, `.env`, secrets)
- **2b3 (08)** — résumé de session au checkpoint
- **mdr (61)** — métriques produit (temps passé par feature)

## Attribution Agent (v1.1 — 2026-05-23)

L'attribution de chaque mutation à son agent auteur est résolue sans hook `PostAgentInvoke` (protocole initial trop coûteux à implémenter sur 90 agents). La stratégie retenue est une **double-fallback légère** directement dans `log-accountability.sh` :

1. **Variable d'environnement `ULK_CURRENT_AGENT`** — priorité maximale. L'orchestrateur (Bruce, task-runner…) la positionne avant de spawner un sous-agent : `ULK_CURRENT_AGENT=task-runner <commande>`. Le hook lit cette variable à chaque PostToolUse.

2. **Fichier état `.ulk-reports/current-agent.txt`** — fallback inter-processus. Quand l'env var n'est pas propagée (sous-processus, `Task` tool), l'orchestrateur écrit le nom de l'agent dans ce fichier avant délégation. Le hook le lit s'il existe.

3. **Valeur `"unknown"`** — fallback final, rétro-compatible avec les entrées antérieures à v1.1.

```bash
# Exemple : orchester positionne l'agent avant délégation
echo "task-runner" > .ulk-reports/current-agent.txt
# ... Task tool invoque task-runner ...
# Toutes les mutations Edit/Write/Bash de task-runner héritent agent="task-runner"
```

### token_estimate

Chaque entrée v1.1 inclut un `token_estimate` = `bytes_changed / 4` (approximation Anthropic tokenizer, 1 token ≈ 4 chars pour du code/prose mixte). Permet au rapport `--by-agent --cost` d'estimer le coût cache write par agent au taux `$1.25/MTok`.

### Requêtes utiles

```bash
# Mutations par agent
./framework/tools/accountability-report.sh --by-agent --cost

# Qui a modifié un fichier donné ?
./framework/tools/accountability-report.sh --file CLAUDE.md --json | jq '.by_agent'
```

## Limites connues

- **Attribution `unknown` sur les entrées pré-v1.1** : normal et attendu. Les entrées créées avant 2026-05-23 ne portent pas le champ `agent`.
- **Attribution heuristique** : si l'orchestrateur oublie de positionner `ULK_CURRENT_AGENT` ou d'écrire `current-agent.txt`, les mutations tombent en `unknown`. Aucun orchestrateur ne fait encore cette propagation automatiquement — c'est la prochaine étape (Roadmap v1.2).
- **Pas de signature** : les entrées ne sont pas signées cryptographiquement. Suffit pour de l'audit interne, pas pour de la conformité externe.
- **Rotation manuelle** : à >10k entrées, archiver à la main (`mv accountability.jsonl accountability-YYYY-MM.jsonl`).

## Roadmap

- v1.2 : propagation automatique `ULK_CURRENT_AGENT` dans Bruce (25) et task-runner (04) lors des `Task` tool invocations
- v1.3 : rotation automatique du journal
- v2 : exports vers Linear / Notion via lovecraft (47)
