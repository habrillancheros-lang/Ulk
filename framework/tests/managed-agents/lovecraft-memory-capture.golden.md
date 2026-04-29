# Golden Test — Lovecraft Memory Capture Managed Agents Portage

## Invariants frontmatter (47-lovecraft.md)

| Champ | Valeur attendue |
|-------|----------------|
| `name` | `lovecraft` |
| `managed-agents.model` | `claude-sonnet-4-6` |
| `managed-agents.environment` | `ulk-dev` |
| `managed-agents.memory_store` | `true` |
| `managed-agents.output_path` | `/mnt/memory/{store}/` |
| `managed-agents.sync_target` | `docs/_memory/` |

## Invariants orchestrateur (orchestrators/lovecraft-memory-capture.ts)

- Charge l'agent ID depuis `ids.json` → clé `agents.lovecraft`
- Lit `MEMORY.md` à la racine du repo
- Custom tool `memory_sync_write` → écrit dans `docs/_memory/` (host-side)
- Validation path traversal : `absPath.startsWith(baseDir)` avant toute écriture
- Kickoff prompt contient : `MEMORY.md courant`, `memory_sync_write`, `/mnt/memory/`

## Invariants du flux memory capture

```
- [ ] MEMORY.md lu en entrée
- [ ] Fichiers distribués par catégorie (user, feedback, project, reference)
- [ ] Écriture via custom tool memory_sync_write (jamais directement en sandbox)
- [ ] docs/_memory/ mis à jour après exécution
- [ ] Pas d'écriture hors docs/_memory/
```

## Patterns interdits

- Écriture directe dans le sandbox sans custom tool
- Path traversal dans les chemins des fichiers memory
- Accès au token GitHub (memory capture = lecture/écriture docs seule)
