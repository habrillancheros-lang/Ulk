# Agent Workflow Patterns

> Reference: invocation patterns for all ulk agents by use case.
> For agent list: `agents/registry.md`. For authoring: `.claude/rules/agents-authoring.md`.

## Entry Point

```
"Where should I start?" → godspeed (00)
"What should I do?"     → bruce (25)
```

## Setup New Project

```
"I have an idea"            → bruce (25) → tony (50) → shuri mode=spec (01)
"Recommend a stack"         → tony (50) mode=from-scratch
"Engineering audit"         → tony (50) mode=audit
"Generate a spec"           → shuri mode=spec (01)
"Generate todo from spec"   → shuri mode=todo (01)
"Sync local documentation"  → shuri mode=sync (01)
"Generate context snapshot" → friday mode=context (09)
```

## Development Session

```
"What's the next task?" → task-runner (04)
"Continue"              → task-runner (04)
"Fix this error"        → robocop (11)
"Fix GitHub issue #42"  → robocop (11)
```

## Orchestrators (Combined Workflows)

```
"Audit complet"     → blackemperor mode=audit (18)
"Legacy revival"    → blackemperor mode=legacy (18)
"Pre-release check" → blackemperor mode=release (18)
"Ship it"           → blackemperor mode=ship (18)
"J'ai une idée"     → bruce (25)
```

## Overnight (Autonomous / Fire-and-Forget)

```
"Thor" / "lancer le marteau" / "fais ça cette nuit"
  → thor (74) — brief ou CARD.md
      ↓
   godspeed(00) → plan adversarial → task-runner(04) → robocop(11) loop
      ↓
   verify(65) → 2b3(08) PR draft → rapport async

"Loki" / "mode dream" / "trouve quoi faire"
  → loki (75)
      ↓
   godspeed(00) + sargeras(45) + ed209(52) [parallèle]
      ↓
   scoring impact×effort×risque → shuri(01) → N CARD.md dans docs/backlog/
```

**Workflow naturel Thor + Loki :**
```
Soir  → loki    → docs/backlog/YYYY-MM-DD-loki-<slug>/CARD.md × N
Matin → choisir → /ulk:thor <CARD.md>
Soir  → thor    → PR draft le lendemain matin
```

**Distinction Thor vs blackemperor :**

| | Thor (74) | blackemperor (18) |
|--|-----------|-------------------|
| Input | brief / CARD.md | état projet |
| Output | PR draft ciblée | livraison complète |
| Scope | une feature précise | release multi-étapes |
| Mode | fire-and-forget | interactif |

## Documentation

```
"Documente ce projet"         → strange (16)
"Reverse prompt"              → strange mode=prompt (16)
"Harmonize the docs"          → lovecraft harmonize (47)
"Capture session learnings"   → lovecraft memory capture (47)
"Distribute vault to CLAUDE"  → lovecraft memory distribute (47)
"Update local docs"           → shuri mode=sync (01)
"Organiser /docs"             → friday mode=organize (09)
```

## Quality Audits

```
"Audit code"         → vision mode=audit (05)
"Audit accessibility"→ a11y-auditor (06)
"Audit performance"  → perf-auditor (07)
"Audit SEO"          → seo-auditor (32)
"Audit omniscient"   → sargeras (45)
"Audit sécurité"     → ed209 (52)
"Coûts hébergement"  → picsou (26)
```

## Mobile

```
"API mobile"        → happy (49) → docs/api/
                         ↓              ↓
                     isaac (27)     andreide (48)
                  (iOS/SwiftUI)  (Android/Flutter)
```

## Sync & Ship

```
"Sync with Notion/Linear"  → brigitte (24)
"Import from Notion"        → bifrost mode=import (21)
"Export to Notion"          → bifrost mode=export (21)
"Checkpoint"                → 2b3 (08)
```

## Separation of Responsibilities

| Agent | Scope |
|-------|-------|
| `shuri mode=sync` | Local docs only (CLAUDE.md, README.md) — never touches Notion/Linear |
| `brigitte` | External sync bidirectional (Notion, Linear) — never touches local files |
| `bifrost` | One-time import/export Notion ↔ Markdown — never touches spec.md/todo.md |

## Memory Loop (opt-in via `--with-memory-loop`)

- `SessionStart` → godspeed surfaces the vault
- `Stop` → 2b3 captures MEMORY.md into the vault
- `PostToolUse` (errors) → grep `docs/_memory/07-mistakes/`

Spec: `agents/_shared/memory-protocol.md`
