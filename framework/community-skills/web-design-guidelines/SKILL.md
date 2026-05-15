---
name: web-design-guidelines
description: Review UI code for Web Interface Guidelines compliance. Use when asked to "review my UI", "check accessibility", "audit design", "review UX", or "check my site against best practices".
license: MIT
metadata:
  author: vercel
  version: "1.0.0"
  source: https://github.com/vercel-labs/agent-skills/blob/main/skills/web-design-guidelines/SKILL.md
  source-version: "2026-05-15"
  maintainer: izo
  argument-hint: <file-or-pattern>
---

# Web Interface Guidelines

Review files for compliance with the Vercel Web Interface Guidelines (accessibility, focus states, semantics, performance, copy…).

## How It Works

1. Fetch the latest guidelines from the source URL below
2. Read the specified files (or prompt user for files/pattern)
3. Check against all rules in the fetched guidelines
4. Output findings in the terse `file:line` format

## Guidelines Source

Fetch fresh guidelines before each review:

```
https://raw.githubusercontent.com/vercel-labs/web-interface-guidelines/main/command.md
```

**Fetching strategy (ulk policy)** — use `curl.md` first, fall back to `defuddle` then `WebFetch`:

```bash
# Preferred (ulk required CLI):
curl.md https://raw.githubusercontent.com/vercel-labs/web-interface-guidelines/main/command.md

# 1-shot without install:
curl https://curl.md/https://raw.githubusercontent.com/vercel-labs/web-interface-guidelines/main/command.md

# Fallback if curl.md is down:
defuddle parse https://raw.githubusercontent.com/vercel-labs/web-interface-guidelines/main/command.md --markdown

# Last resort:
# WebFetch <url> "Return the raw guidelines"
```

The fetched content contains all the rules and the output format instructions.

## Usage

When a user provides a file or pattern argument:
1. Fetch guidelines from the source URL above (curl.md)
2. Read the specified files
3. Apply all rules from the fetched guidelines
4. Output findings using the format specified in the guidelines

If no files specified, ask the user which files to review.

## Coexistence with ulk agents

This skill is **complementary**, not a replacement:

- **visual-auditor (03)** — visual QA (screenshots, layout regressions) via `mb` / `shot-scraper`
- **frontend-qa (02)** — broader frontend QA (functional, perf, console errors)
- **seo-auditor (32)** — SEO-focused audit
- **agathe (60)** — DA garante du design system (review/conseil)
- **stark (58)** — design-system generation upstream

Use `/web-design-guidelines src/components/**/*.tsx` for a quick code-level pass against the Vercel Web Interface Guidelines. Hand off to the agents above for visual/perf/system-level concerns.
