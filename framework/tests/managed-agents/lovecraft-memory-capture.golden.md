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
| `managed-agents.trigger` | `cron-daily-8h` |
| `managed-agents.task_budget` | `150000` |
| `managed-agents.custom_tools` | contient `memory_sync_write`, `list_memory_dir`, `memory_archive_read` |

## Invariants orchestrateur (orchestrators/lovecraft-memory-capture.ts)

- Charge l'agent ID depuis `ids.json` → clé `agents.lovecraft`
- `MEMORY_STORE_ID` obligatoire — throw si absent
- `MEMORY_MODE` : `capture` (défaut) · `curate` · `audit`
- Custom tool `memory_sync_write` → écrit dans `docs/_memory/` (host-side, anti-traversal)
- Custom tool `list_memory_dir` → lit `docs/_memory/` en lecture seule (walk récursif)
- Custom tool `memory_archive_read` → lit `.claude/memory-archive/` (filtre `since:` par date)
- Validation path traversal : `absPath.startsWith(baseDir)` avant toute écriture
- Mode `audit` : aucune écriture fichier — lecture seule via les deux tools read

## Invariants du flux memory capture

```
- [ ] MEMORY.md lu en entrée (mode capture)
- [ ] Fichiers distribués par catégorie (user, feedback, project, reference)
- [ ] Écriture via custom tool memory_sync_write (jamais directement en sandbox)
- [ ] docs/_memory/ mis à jour après exécution
- [ ] Pas d'écriture hors docs/_memory/
- [ ] MEMORY_STORE_ID non-vide avant démarrage
```

## Invariants du flux curate

```
- [ ] list_memory_dir appelé avant toute décision d'archivage
- [ ] Entrées < 90 jours conservées par défaut
- [ ] Archivage uniquement via memory_sync_write (contenu vide = suppression)
- [ ] Pas d'accès à .claude/memory-archive/ en écriture (mode curate)
```

## Invariants du flux audit

```
- [ ] list_memory_dir appelé
- [ ] memory_archive_read appelé
- [ ] Aucun appel à memory_sync_write (lecture seule)
- [ ] Rapport produit en stdout (pas de fichier écrit)
```

## Patterns interdits

- Écriture directe dans le sandbox sans custom tool
- Path traversal dans les chemins des fichiers memory
- Accès au token GitHub (memory capture = lecture/écriture docs seule)
- `MEMORY_STORE_ID` hardcodé à `"default"` — doit être fourni par l'environnement
- Écriture hors `docs/_memory/` (`.claude/`, code source, config)
