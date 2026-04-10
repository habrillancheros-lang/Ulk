---
title: Requirements Obsidian — ulk
type: meta
category: meta
updated: 2026-04-10
tags: [requirements, obsidian, setup]
---

# Requirements — Documentation Obsidian — ulk

> Généré par ulk lovecraft (47) · Mis à jour : 2026-04-10

---

## Plugins Obsidian (Community)

| Plugin | ID | Statut | Rôle |
|--------|----|--------|------|
| Kanban | `obsidian-kanban` | 🔴 REQUIS | Board Kanban pour docs/todo.md |
| Dataview | `dataview` | 🟡 RECOMMANDÉ | Requêtes et tableaux dynamiques |
| Templater | `templater-obsidian` | 🟡 RECOMMANDÉ | Templates pour nouvelles notes |
| Git | `obsidian-git` | 🟡 RECOMMANDÉ | Sync Git du vault |
| Tasks | `obsidian-tasks` | 🟢 OPTIONNEL | Gestion avancée des tâches |
| QuickAdd | `quickadd` | 🟢 OPTIONNEL | Capture rapide, macros |
| Outliner | `outliner` | 🟢 OPTIONNEL | Édition améliorée des listes |
| Recent Files | `recent-files-obsidian` | 🟢 OPTIONNEL | Navigation historique |

**Installation** : Settings → Community Plugins → Browse → Rechercher l'ID plugin

---

## MCPs (Model Context Protocol)

| MCP | Source | Statut | Rôle |
|-----|--------|--------|------|
| obsidian-local-rest-api | Plugin Obsidian + serveur | 🟡 RECOMMANDÉ | Connexion Claude ↔ Obsidian vault |
| filesystem | Claude Code natif | ✅ INCLUS | Accès fichiers vault |

**Setup obsidian-mcp** :
1. Installer le plugin `Local REST API` dans Obsidian
2. Configurer dans `.claude/settings.json` :
   ```json
   { "mcpServers": { "obsidian": { "url": "http://localhost:27123" } } }
   ```

---

## Skills ulk utilisés

| Skill | Invocation | Rôle |
|-------|-----------|------|
| lovecraft (47) | `obsidian doc` | Orchestrateur documentation (ce pipeline) |
| obsidian-vault (39) | `obsidian vault` | Setup + transformation vault |
| strange (16) | `strange` | Reverse documentation depuis le code |
| shuri (01) | `shuri` | Pipeline spec → todo → sync CLAUDE.md |
| friday (09) | `friday` | Organisation + context snapshot |

---

## CLIs

| Outil | Install | Statut | Rôle |
|-------|---------|--------|------|
| `git` | Natif | 🔴 REQUIS | Versioning vault |
| `pandoc` | `brew install pandoc` | 🟡 RECOMMANDÉ | Export docs → PDF/DOCX |

---

## Configuration recommandée `.claude/settings.json`

```json
{
  "mcpServers": {
    "obsidian": {
      "command": "npx",
      "args": ["-y", "mcp-obsidian"],
      "env": {
        "OBSIDIAN_API_KEY": "[clé-api-local-rest-api]",
        "OBSIDIAN_HOST": "http://localhost:27123"
      }
    }
  }
}
```
