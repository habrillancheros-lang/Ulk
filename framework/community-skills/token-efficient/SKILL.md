---
name: token-efficient
description: Universal CLAUDE.md drop-in that cuts Claude's output tokens by ~63% without code changes. Loads conventions that prevent verbose explanations and redundant recaps. Use when starting a fresh project, or when a project's CLAUDE.md is missing token-economy rules.
license: MIT
metadata:
  author: drona23
  version: "1.0.0"
  source: https://github.com/drona23/claude-token-efficient
  source-version: "2026-05-15"
  maintainer: izo
---

# Universal CLAUDE.md (token-efficient)

Drop-in CLAUDE.md conventions that reduce Claude's output tokens by ~63% in a fresh project. Pure prompt engineering — no code, no hooks, no skills required.

## When to use

- **New project** without an existing CLAUDE.md → start from the upstream template.
- **Existing project** whose CLAUDE.md is verbose, lacks output rules, or has no concision section → merge the relevant blocks.
- **Token-economy audit** as part of `gandalf` (34) or `/context-audit`.

## How it works

Imposes a strict output contract at session start:

1. **No preambles** ("Voici donc, comme demandé…") — go straight to the result.
2. **No mid-stream recaps** — the next message is enough context.
3. **No final summaries** after a commit/diff — the diff is the deliverable.
4. **Direct assertions** instead of hedging ("Il semblerait que…").
5. **Terse status lines** for phase updates (✅ / ❌ + 1 line).

The CLAUDE.md template is enforced project-wide because it's the first prompt block Claude reads on every session.

## Coexistence with ulk

ulk's CLAUDE.md already includes a *Concision — Heuristiques Token Efficient* section with similar rules (`framework/agents/_shared/base-rules.md` § Concision). The drona23 template is **broader and more aggressive** — it sets a global output contract beyond just agents.

Combined stack:

- **drona23/claude-token-efficient** — global output rules at project root
- **`/caveman`** (ulk) — per-session telegraphic mode (−79% on agent reports)
- **`rtk proxy`** (ulk) — command output compression (−60 to −90%)
- **`caveman-shrink`** (ulk) — MCP tools/list descriptions compression (−60%)

## Installation

Upstream provides the drop-in CLAUDE.md as `CLAUDE.md` (root) or `~/.claude/CLAUDE.md` (user-global). Fetch the latest version:

```bash
curl.md https://raw.githubusercontent.com/drona23/claude-token-efficient/main/CLAUDE.md > /tmp/token-efficient-CLAUDE.md
# Review & merge into your project's CLAUDE.md (do NOT overwrite ulk's CLAUDE.md blindly)
```

Or for a user-global install (applies to all projects):

```bash
mkdir -p ~/.claude
curl.md https://raw.githubusercontent.com/drona23/claude-token-efficient/main/CLAUDE.md > ~/.claude/CLAUDE.md.token-efficient
# Manual merge with existing ~/.claude/CLAUDE.md
```

## When NOT to use

- Project already has a tight CLAUDE.md (ulk-managed projects are mostly fine — see `framework/agents/_shared/base-rules.md`).
- Tasks that require verbose explanations for non-technical stakeholders.
- Educational/teaching contexts where verbosity is the point.
