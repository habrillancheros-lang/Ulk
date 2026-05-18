---
title: "SPIKE-MA-002 — POC lovecraft memory capture (Managed Agents)"
date: 2026-05-05
agent: task-runner
tags: [managed-agents, spike, lovecraft, poc, memory-capture, pattern-9]
status: validated-with-blockers
depends_on: [SPIKE-MA-001, SPIKE-MA-003]
---

# SPIKE-MA-002 — POC lovecraft memory capture (Managed Agents)

**Date**: 2026-05-05
**Status**: [?] Infrastructure validée / Blocages externes (identiques à SPIKE-MA-001)
**Dépend de**: SPIKE-MA-001 (infrastructure MA), SPIKE-MA-003 (Pattern 9 custom tools)

---

## Résumé

L'agent lovecraft (47) est **pleinement préparé** pour un portage Managed Agents. Le frontmatter contient un bloc `managed-agents:` complet avec les champs spécifiques au mode `memory-capture`. Le YAML `lovecraft.agent.yaml` existe déjà dans `framework/managed-agents/orchestrators/` (généré). L'orchestrateur TypeScript dédié `lovecraft-memory-capture.ts` implémente le custom tool `memory_sync_write` avec anti-traversal (Pattern 9, SPIKE-MA-003). Deux blocages externes persistent : `ANTHROPIC_API_KEY` absente, provisioning beta MA non fait.

---

## 1. Agent lovecraft — frontmatter & MA block

Fichier source : `framework/agents/orchestrators/47-lovecraft.md`

**Frontmatter complet :**

```yaml
name: lovecraft
type: custom-command
description: |
  Super agent documentation Obsidian — orchestre l'analyse, la reconstruction et la
  maintenance de toute la documentation centrée sur Obsidian comme hub.
tools: Read, Glob, Grep, Bash, Write, MultiEdit, Task, AskUserQuestionTool
model: opus
phase: orchestrator
invocation: /ulk:lovecraft or "lovecraft" or "doc hub" or "vault complet" or "documentation obsidian" or "lovecraft memory" or "lovecraft harmonize"
extends:
  - _shared/base-rules.md
  - _shared/update-protocol.md
  - _shared/context-protocol.md
  - _shared/obsidian-doc-protocol.md
  - _shared/cli-tools-protocol.md
managed-agents:
  model: claude-sonnet-4-6
  environment: ulk-dev
  mode: memory-capture
  memory_store: true
  output_path: /mnt/memory/{store}/
  sync_target: docs/_memory/
```

**Évaluation du bloc `managed-agents:` :**

| Champ | Valeur | Statut |
|-------|--------|--------|
| `model` | `claude-sonnet-4-6` | OK — override opus local correct |
| `environment` | `ulk-dev` | OK — correspond à l'env docs/write |
| `mode` | `memory-capture` | OK — mode lovecraft-specific |
| `memory_store` | `true` | OK |
| `output_path` | `/mnt/memory/{store}/` | OK |
| `sync_target` | `docs/_memory/` | OK |
| `custom_tools` | **ABSENT** | GAP — `memory_sync_write` non déclaré |
| `trigger` | **ABSENT** | GAP — cron daily 8h non déclaré |
| `task_budget` | **ABSENT** | OPTIONNEL — recommandé pour orchestrateurs |

---

## 2. YAML généré

Fichier existant : `framework/managed-agents/orchestrators/lovecraft.agent.yaml`

Le YAML existe déjà et est conforme au générateur. Il contient :
- `name: lovecraft`
- `model: claude-sonnet-4-6` — correct (pas d'anti-pattern 4.1)
- `environment: ulk-dev`
- `system:` — body complet de l'agent (600+ lignes)
- `tools: [computer, bash]`
- `metadata_phase: orchestrator`
- `metadata_invocation: ...`

**Gaps identifiés dans le YAML généré :**

1. `custom_tools:` absent — le générateur ne produit pas ce champ car il n'est pas dans le frontmatter source
2. `trigger:` absent — idem
3. `task_budget:` absent — optionnel mais recommandé pour un orchestrateur (sessions longues memory capture)
4. Le champ `memory_store`, `mode`, `output_path`, `sync_target` du frontmatter sont ignorés par le générateur (non mappés dans le template YAML)

**Vérification dry-run :**
```
node framework/cheatheet/generate-managed-agents.cjs --agent lovecraft --dry-run
→ [dry] orchestrators/lovecraft.agent.yaml
→ Generated: 1 · Skipped (no frontmatter): 102
```

---

## 3. Analyse filesystem — custom tools requis

### Chemins lus/écrits par lovecraft memory capture

| Opération | Chemin | Accès |
|-----------|--------|-------|
| Lecture source | `MEMORY.md` (racine projet) | Read |
| Écriture vault | `docs/_memory/<cat>/<slug>.md` | Write |
| Archive redact | `.claude/memory-archive/MEMORY-*.md` | Read/Write |
| Redact backup | `.claude/memory-archive/redacted/<nom>.md` | Write |
| Log sync | `.ulk-reports/memory-sync-<ts>.json` | Write |
| Log redact | `.ulk-reports/redact-log.jsonl` | Append |
| Memory workspace | `GET/PUT https://api.anthropic.com/v1/workspaces/current/memory` | HTTP |

### Custom tools requis (Pattern 9)

Pour que lovecraft memory capture fonctionne en MA, l'orchestrateur host-side doit exposer ces tools :

| Tool | Rôle | Implémenté dans `lovecraft-memory-capture.ts` |
|------|------|----------------------------------------------|
| `memory_sync_write` | Écriture `docs/_memory/**/*.md` host-side avec anti-traversal | OUI |
| `read_memory_md` | Lecture `MEMORY.md` racine | NON — géré inline via `buildKickoffPrompt()` |
| `list_memory_dir` | Lecture `docs/_memory/` pour modes curate/audit/sync | NON |
| `memory_archive_write` | Écriture `.claude/memory-archive/` pour redact | NON |
| `append_report_log` | Append `.ulk-reports/*.jsonl` | NON |

### Ce qui est déjà implémenté

L'orchestrateur `lovecraft-memory-capture.ts` gère le mode `memory capture` uniquement :
- Lit `MEMORY.md` directement avant le kickoff via `readMemoryMd()`
- Injecte le contenu dans le `kickoffPrompt`
- Expose `memory_sync_write` pour écriture vers `docs/_memory/` avec anti-traversal
- Anti-traversal : `absPath.startsWith(baseDir)` — Pattern 9 validé

### Modes non couverts par l'orchestrateur actuel

| Mode | Tools manquants |
|------|----------------|
| `memory curate` | `list_memory_dir`, `memory_archive_write` |
| `memory audit` | `list_memory_dir` (lecture `.claude/memory-archive/`) |
| `memory redact` | `list_memory_dir`, `memory_archive_write` |
| `memory sync` | HTTP direct via API — pas de custom tool nécessaire (en sandbox) |
| `memory pull` | HTTP direct via API + `memory_sync_write` (déjà présent) |

---

## 4. Gap analysis

### Gaps frontmatter (47-lovecraft.md)

| Gap | Impact | Fix |
|-----|--------|-----|
| `custom_tools: [memory_sync_write]` absent du bloc `managed-agents:` | Le générateur ne sait pas qu'un custom tool est requis | Ajouter dans frontmatter + mise à jour générateur |
| `trigger: cron-daily-8h` absent | Pas de trigger automatique défini | Ajouter dans frontmatter |
| `task_budget: 150000` absent | Pas de plafond token pour sessions longues | Ajouter (recommandé) |

### Gaps YAML généré (lovecraft.agent.yaml)

| Gap | Impact | Fix |
|-----|--------|-----|
| `custom_tools:` absent | L'API Anthropic ne sait pas quels custom tools l'agent peut appeler | Ajouter manuellement ou via mise à jour du générateur |
| Champs `mode`, `memory_store`, `sync_target` ignorés | Contexte MA incomplet | Mapper ces champs dans le générateur (`metadata_*` prefix ou section dédiée) |

### Gaps orchestrateur (lovecraft-memory-capture.ts)

| Gap | Impact | Fix |
|-----|--------|-----|
| Couvre uniquement `memory capture` | Modes curate/audit/redact non supportés | Créer des orchestrateurs dédiés ou étendre `lovecraft-memory-capture.ts` avec un dispatch par mode |
| `MEMORY_STORE_ID` hardcodé à `"default"` si absent | Store workspace non résolu correctement | Lire depuis `ids.json` ou variable d'env obligatoire |

---

## 5. Structure custom_tools: proposée

### Ajout dans le frontmatter source (47-lovecraft.md)

```yaml
managed-agents:
  model: claude-sonnet-4-6
  environment: ulk-dev
  mode: memory-capture
  memory_store: true
  output_path: /mnt/memory/{store}/
  sync_target: docs/_memory/
  trigger: cron-daily-8h
  task_budget: 150000
  custom_tools:
    - name: memory_sync_write
      description: Écriture atomique de fichiers Markdown dans docs/_memory/ (host-side, anti-traversal)
      input_schema:
        type: object
        properties:
          files:
            type: array
            items:
              type: object
              properties:
                path:
                  type: string
                  description: Chemin relatif dans docs/_memory/ (ex: "03-lessons/mon-lesson.md")
                content:
                  type: string
                  description: Contenu Markdown complet du fichier
              required: [path, content]
        required: [files]
    - name: list_memory_dir
      description: Liste les fichiers .md dans docs/_memory/ (lecture seule, host-side)
      input_schema:
        type: object
        properties:
          category:
            type: string
            description: Sous-catégorie optionnelle (ex: "03-lessons")
    - name: memory_archive_read
      description: Lecture des archives .claude/memory-archive/ (host-side)
      input_schema:
        type: object
        properties:
          since:
            type: string
            description: Date ISO (YYYY-MM-DD) filtrage depuis
```

### Ajout dans lovecraft.agent.yaml (section à insérer manuellement)

```yaml
custom_tools:
  - name: memory_sync_write
    description: Écriture atomique de fichiers Markdown dans docs/_memory/ (host-side, anti-traversal)
    input_schema:
      type: object
      properties:
        files:
          type: array
          items:
            type: object
            properties:
              path: {type: string}
              content: {type: string}
            required: [path, content]
      required: [files]
  - name: list_memory_dir
    description: Liste les fichiers .md dans docs/_memory/ (lecture seule)
    input_schema:
      type: object
      properties:
        category: {type: string}
  - name: memory_archive_read
    description: Lecture des archives .claude/memory-archive/
    input_schema:
      type: object
      properties:
        since: {type: string}
trigger: cron-daily-8h
task_budget: 150000
```

---

## 6. Blocages

1. **ANTHROPIC_API_KEY** — absente localement (`echo $ANTHROPIC_API_KEY` = vide). Aucun appel API possible.
2. **Provisioning beta MA** — `.ulk/managed-agents/ids.json` ne contient pas d'ID réel pour lovecraft. Requiert `./install.sh --with-managed-agents` avec une clé valide + accès beta Anthropic.
3. **`MEMORY_STORE_ID`** — variable non définie. Sans elle, le store workspace est résolu à `"default"`, ce qui peut être incorrect en beta.

Ces blocages sont identiques à SPIKE-MA-001 — ils sont **externes au code ulk** et ne peuvent pas être levés localement.

---

## 7. Prochaines étapes

Une fois les blocages levés (accès beta MA + clé API) :

1. **Ajouter les champs manquants** dans le frontmatter de `47-lovecraft.md` :
   - `custom_tools: [memory_sync_write, list_memory_dir, memory_archive_read]`
   - `trigger: cron-daily-8h`
   - `task_budget: 150000`

2. **Régénérer le YAML** : `node framework/cheatheet/generate-managed-agents.cjs --agent lovecraft`

3. **Mettre à jour le générateur** pour mapper les champs `mode`, `memory_store`, `sync_target`, `custom_tools` → section YAML dédiée.

4. **Étendre `lovecraft-memory-capture.ts`** :
   - Implémenter `list_memory_dir` et `memory_archive_read`
   - Ajouter dispatch `mode` parameter (capture / curate / audit)
   - Rendre `MEMORY_STORE_ID` obligatoire (throw si absent)

5. **Golden test** : créer `framework/tests/managed-agents/lovecraft.golden.md` sur le modèle de `ed209.golden.md`.

6. **Test live** : `ANTHROPIC_API_KEY=sk-... MEMORY_STORE_ID=ms_xxx node -r ts-node/register framework/managed-agents/orchestrators/lovecraft-memory-capture.ts`

---

## Annexe — Mapping des fichiers clés

| Fichier | Rôle | Statut |
|---------|------|--------|
| `framework/agents/orchestrators/47-lovecraft.md` | Agent source + frontmatter MA | OK (3 gaps mineurs) |
| `framework/managed-agents/orchestrators/lovecraft.agent.yaml` | YAML généré | OK (4 gaps) |
| `framework/managed-agents/orchestrators/lovecraft-memory-capture.ts` | Orchestrateur TypeScript | OK pour `memory capture`, incomplet pour autres modes |
| `framework/tests/managed-agents/lovecraft.golden.md` | Golden test | ABSENT — à créer |
