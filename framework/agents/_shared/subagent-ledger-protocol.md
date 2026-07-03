# Subagent Ledger Protocol — piste d'audit des sous-agents

> Apporte à Ulk l'**auditabilité** d'un sous-agent « first-class » (cf. fluado Subagents,
> 2026-06-30) **sans renoncer à l'économie de tokens** : la trace vit dans un **fichier
> local**, jamais dans le contexte du contrôleur (0 token).
> Pendant gouvernance du `subagent-handoff-protocol.md` (qui, lui, gère l'échange brief/diff/rapport).

---

## Le problème

Chez Ulk les sous-agents sont **volontairement éphémères** (Règle 3 d'hygiène de contexte) :
contexte propre, ils renvoient une synthèse ≤ 15 lignes, puis disparaissent. C'est optimal
pour le budget tokens, mais il ne reste **aucune trace** de *qui* a dispatché *quoi*, sur
*quel modèle*, avec *quel résultat*. Impossible de répondre après coup à : « combien de
sous-agents bruce a-t-il lancés cette semaine, et combien ont échoué ? »

fluado résout ça en faisant de chaque sous-agent une entrée DB auditable. Ulk obtient le
même résultat avec un **journal append-only**, dans la lignée de
`accountability.jsonl` (mutations) — même philosophie, périmètre complémentaire.

| Journal | Trace | Écrit par |
|---------|-------|-----------|
| `accountability.jsonl` | mutations Edit/Write/Bash | hook PostToolUse (`--with-accountability`) |
| **`subagents.jsonl`** | **dispatches de sous-agents** | **contrôleur, via `ledger.sh`** |

---

## Principes

1. **Append-only** — une ligne JSONL par dispatch, jamais de réécriture.
2. **Local au projet** — `<repo>/.ulk-reports/subagents.jsonl` (gitignoré, comme `accountability.jsonl`). Worktree-safe : résolution `MAIN_REPO` absolue.
3. **Zéro token contrôleur** — `ledger.sh` est un script local ; il n'invoque pas le LLM. La trace ne traverse pas la conversation.
4. **Complémentaire au handoff** — le handoff déplace le *contenu* (brief/diff/rapport) hors-contexte ; le ledger enregistre le *fait* du dispatch et son issue.
5. **Best-effort, non bloquant** — logger un dispatch n'est jamais un gate. Un échec d'écriture ne casse pas le travail.

---

## Schéma JSONL

```json
{
  "ts": "2026-06-30T16:13:02",
  "kind": "subagent",
  "dispatcher": "bruce",
  "agent": "task-runner",
  "model": "sonnet",
  "slug": "task-3",
  "status": "done",
  "tests": "12 passed / 0 failed",
  "report": ".ulk/handoff/report-task-3.md",
  "commits": ["abc123", "def456"],
  "token_estimate": 4200,
  "session": "abc123def"
}
```

| Champ | Type | Description |
|-------|------|-------------|
| `ts` | string ISO 8601 | Horodatage du dispatch (à la clôture) |
| `kind` | string | Toujours `subagent` (réserve pour des extensions futures) |
| `dispatcher` | string | Contrôleur qui a lancé le sous-agent (défaut `$ULK_CURRENT_AGENT`, sinon `unknown`) |
| `agent` | string | Sous-agent dispatché (**requis**) |
| `model` | string\|null | `haiku` · `sonnet` · `opus` (cf. `model-policy.md` § Dispatch) |
| `slug` | string\|null | Identifiant de tâche (aligné sur le slug de handoff) |
| `status` | string | `done` · `blocked` · `partial` (**requis**) |
| `tests` | string\|null | Résumé des tests (preuve fraîche — cf. `base-rules.md` § Verification Gate) |
| `report` | string\|null | Chemin du rapport détaillé (typiquement `.ulk/handoff/report-<slug>.md`) |
| `commits` | string[] | SHAs produits par le sous-agent |
| `token_estimate` | int\|null | Tokens estimés consommés par le run |
| `session` | string\|null | Session courante (`$ULK_SESSION_ID` si dispo) |

---

## Outillage

| Script | Rôle |
|--------|------|
| `framework/tools/subagent-handoff/ledger.sh` | Append un dispatch. Requis : `--agent`, `--status`. Optionnel : `--model --slug --dispatcher --tests --report --tokens --commits` |
| `framework/tools/subagent-handoff/ledger-report.sh` | Agrège : total, par agent (runs/done/blocked/partial), par modèle, par status, par dispatcher, tokens + `--cost`. Filtres : `--since --agent --status --model`. `--json` machine-readable |

### Écrire (contrôleur, à la clôture du sous-agent)

```bash
framework/tools/subagent-handoff/ledger.sh \
  --agent task-runner --model sonnet --slug task-3 --status done \
  --tests "12 passed / 0 failed" --report "$REPORT" --commits "$SHA1 $SHA2"
```

Le contrôleur lit déjà le résumé ≤ 15 lignes du sous-agent (handoff) : il en extrait
`status`, `tests`, `commits`, `report` et les transmet au ledger en **un appel local**.

### Lire (audit a posteriori)

```bash
framework/tools/subagent-handoff/ledger-report.sh --since 2026-06-01 --cost
framework/tools/subagent-handoff/ledger-report.sh --status blocked        # tous les échecs
framework/tools/subagent-handoff/ledger-report.sh --agent ed209 --json    # pour scripts
```

---

## Câblage

| Consommateur | Usage |
|--------------|-------|
| `subagent-handoff-protocol.md` | À la réception du résumé ≤ 15 lignes, le contrôleur logge le dispatch (renvoi) |
| `dynamic-workflows-protocol.md` | Chaque `agent()` d'un Workflow peut logger son issue → vue d'ensemble d'un run massif |
| `task-runner (04)`, `bruce (25)`, `blackemperor (18)`, `thor (74)`, `loki (75)` | Contrôleurs : loggent leurs dispatches |
| `picsou (56)` | Lit `subagents.jsonl` pour corréler coût ↔ sous-agents |
| `gandalf (34)` / `/context-audit` | Peut surfacer le volume de dispatches dans le health score |

Best-effort : si `ledger.sh` n'est pas appelé, rien ne casse — la trace est simplement absente.
