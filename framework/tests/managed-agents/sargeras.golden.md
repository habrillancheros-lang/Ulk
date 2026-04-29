# Golden Test — Sargeras Managed Agents Portage

## Invariants frontmatter (45-sargeras.md)

| Champ | Valeur attendue |
|-------|----------------|
| `name` | `sargeras` |
| `model` | `opus` (local CC) |
| `managed-agents.model` | `claude-sonnet-4-6` |
| `managed-agents.environment` | `ulk-audit` |
| `managed-agents.task_budget` | `200000` |
| `managed-agents.output_path` | `/mnt/session/outputs/sargeras-{ts}.md` |
| `isolation` | `worktree` |
| `phase` | `review` |

## Invariants du générateur (generate-managed-agents.cjs)

Exécuter `node framework/cheatheet/generate-managed-agents.cjs --agent sargeras --dry-run`

Résultat attendu :
- Fichier produit : `framework/managed-agents/audit/sargeras.agent.yaml`
- `model:` = `claude-sonnet-4-6`
- `environment:` = `ulk-audit`
- `task_budget.type:` = `tokens`, `task_budget.total:` = `200000`
- `system:` contient `Sargeras` et `10 axes`

## Invariants orchestrateur (orchestrators/sargeras.ts)

- Importe `runAgent` depuis `../_shared/orchestrator-template`
- Charge l'agent ID depuis `.ulk/managed-agents/ids.json` → clé `agents.sargeras`
- Output local : `docs/audits/sargeras-YYYY-MM-DD.md`
- Kickoff prompt contient les 10 axes listés explicitement
- Mention `TASK_BUDGET : 200 000 tokens` dans le prompt
- Pas de custom tools (audit = read-only)

## Invariants rapport de sortie — 10 axes requis

```
- [ ] Axe 1 — Architecture & Structure (score /10)
- [ ] Axe 2 — Qualité du Code (score /10)
- [ ] Axe 3 — Sécurité (score /10)
- [ ] Axe 4 — Performance (score /10)
- [ ] Axe 5 — Design System & UI (score /10 ou N/A)
- [ ] Axe 6 — UX & Flows (score /10 ou N/A)
- [ ] Axe 7 — Cohérence Fonctionnelle (score /10)
- [ ] Axe 8 — Infrastructure & DevOps (score /10)
- [ ] Axe 9 — Documentation (score /10)
- [ ] Axe 10 — Dette Technique (score /10)
- [ ] Score global présent (moyenne pondérée /10)
- [ ] Verdict final (PRODUCTION-READY / NON-READY / CONDITIONNEL)
- [ ] Top 3 actions prioritaires listées
```

## Patterns interdits

- Pas de `mcp__github__` dans les tools (CLI-first)
- Pas de `git push` ou d'écriture hors `/mnt/session/outputs/`
- Pas de `model: opus` dans le YAML généré
- Task budget > 200 000 tokens non autorisé (bêta)
