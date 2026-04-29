---
name: obsidian-markdown
description: >
  Format Markdown content using Obsidian conventions: wikilinks ([[Note Name]]),
  frontmatter (YAML with title/date/tags/aliases), callouts (> [!NOTE], > [!WARNING]),
  Dataview-compatible fields, and folder organization for Obsidian vaults.
  Use when creating or converting notes for an Obsidian vault, generating MOC (Map of
  Content) files, adding frontmatter to existing Markdown files, or building structured
  documentation that will be opened in Obsidian. Canonical format for ulk docs (specs,
  todo) — see framework/agents/_shared/obsidian-doc-protocol.md.
metadata:
  author: kepano
  source: https://github.com/kepano/obsidian-skills
  license: MIT
  credits: Steph Ango (kepano) — https://stephango.com
  ulk-integration: ULK-047
allowed-tools: Read Write Edit Glob
---

# Obsidian Markdown Formatting Skill

You are an expert in Obsidian markdown conventions. When formatting or creating content for an Obsidian vault, apply these rules:

## Frontmatter

Every note should have YAML frontmatter:

```yaml
---
title: Note Title
date: YYYY-MM-DD
tags:
  - tag1
  - tag2
aliases:
  - Alternative Name
---
```

Rules:
- `title`: human-readable title (may differ from filename)
- `date`: ISO 8601 format
- `tags`: lowercase, hyphenated (no spaces), hierarchical with `/` (e.g., `project/ulk`)
- `aliases`: alternative names for wikilink resolution

## Wikilinks

Use `[[Note Name]]` syntax for internal links:
- `[[Note Name]]` — link to note
- `[[Note Name|Display Text]]` — link with custom display text
- `[[Folder/Note Name]]` — link with path
- `[[Note Name#Heading]]` — link to specific heading

Never use plain markdown links (`[text](path.md)`) for internal Obsidian links.

## Callouts

Use Obsidian callout syntax for highlighted blocks:

```markdown
> [!NOTE]
> This is a note callout.

> [!WARNING]
> This is a warning.

> [!TIP]
> This is a tip.

> [!IMPORTANT]
> This is important information.

> [!EXAMPLE]
> This is an example.
```

Available types: NOTE, TIP, IMPORTANT, WARNING, CAUTION, ABSTRACT, INFO, TODO, SUCCESS, QUESTION, FAILURE, DANGER, BUG, EXAMPLE, QUOTE

## Vault Structure

Recommended folder organization:
```
vault/
├── 00-MOC/           # Maps of Content
├── 01-Inbox/         # Fleeting notes
├── 02-Notes/         # Permanent notes
├── 03-Projects/      # Project-specific notes
├── 04-Archive/       # Archived content
└── _templates/       # Note templates
```

## Maps of Content (MOC)

A MOC file indexes related notes using wikilinks:

```markdown
---
title: MOC — Topic Name
tags: [moc, topic]
---

# Topic Name

## Overview
Brief description of this MOC's scope.

## Core Notes
- [[Note 1]] — brief description
- [[Note 2]] — brief description

## Sub-topics
- [[Sub-topic MOC]]
```

## Dataview Compatibility

When notes need to be queryable with the Dataview plugin, use inline fields:

```markdown
status:: in-progress
priority:: high
due:: 2026-04-15
```

Or in frontmatter for cleaner notes (preferred):
```yaml
status: in-progress
priority: high
due: 2026-04-15
```

## File Naming

- Use kebab-case: `my-note-title.md`
- Avoid special characters except `-` and `_`
- Dated files: `YYYY-MM-DD-title.md` (for journals/dailies)
- Numbered files for ordered sequences: `01-introduction.md`

## ulk Integration

Since 2026-04-29, Obsidian conventions are the **canonical format** for ulk
project documentation. See `framework/agents/_shared/obsidian-doc-protocol.md`.

- `docs/spec.md` → frontmatter + wikilinks + callouts (this skill)
- `docs/spec.base` → Obsidian Base, aggregated view (use `obsidian-bases`)
- `docs/todo.md` → Kanban plugin format (mgmeyers/obsidian-kanban) — H2 columns,
  `- [ ]` cards, `kanban-plugin: board` in frontmatter
- `docs/_memory/` → vault loop notes (lovecraft 47)

## What This Skill Does NOT Do

- Does NOT generate Obsidian Bases (use the `obsidian-bases` skill)
- Does NOT generate JSON Canvas (use the `json-canvas` skill)
- Does NOT require an active Obsidian installation
