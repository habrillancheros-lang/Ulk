# Golden Test — CI Guard Managed Agents Portage

## Invariants frontmatter (54-ci-guard.md)

| Champ | Valeur attendue |
|-------|----------------|
| `name` | `ci-guard` |
| `managed-agents.model` | `claude-sonnet-4-6` |
| `managed-agents.environment` | `ulk-ci` |
| `managed-agents.custom_tools` | contient `gh_pr_create` |
| `managed-agents.trigger` | `webhook-check_suite.completed` |

## Invariants orchestrateur (orchestrators/ci-guard.ts)

- Charge l'agent ID depuis `ids.json` → clé `agents.ci-guard`
- `handleGhPrCreate` utilise `execFileSync` avec args tableau (pas d'injection)
- `gh pr create --draft` — jamais de merge direct
- Exports `CIGuardPayload`, `buildKickoffPrompt`, `handleGhPrCreate` (réutilisables par webhook handler)
- Kickoff prompt contient : repo, branch, run_url, failed_jobs, instruction draft PR

## Invariants du flux CI Guard

```
- [ ] Lecture fichiers CI (.github/workflows/, package.json, Dockerfile)
- [ ] Diagnostic cause (lint / test / build / deploy)
- [ ] Patch proposé dans /mnt/repo/ (Edit ou Write)
- [ ] PR créée via custom tool gh_pr_create (draft uniquement)
- [ ] Rapport local docs/audits/ci-guard-YYYY-MM-DD.md
- [ ] Jamais de merge direct
- [ ] Token GitHub jamais transmis au sandbox
```

## Patterns interdits

- `gh pr merge` ou équivalent en sandbox
- Écriture de secrets dans le rapport
- PR non-draft (risque de merge auto CI)
- Accès à l'environnement CI hors `/mnt/repo/` et `/mnt/session/`
