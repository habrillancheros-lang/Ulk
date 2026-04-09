---
title: "Credits & Acknowledgments"
project: ulk — AI Development Toolkit
updated: 2026-04-09
---

# Credits & Acknowledgments

ulk stands on the shoulders of the open-source community. This page lists external projects, patterns, and content that have been imported, adapted, or that meaningfully inspired parts of the ulk codebase.

## Imported Content

### addyosmani/agent-skills (MIT)

**Upstream**: https://github.com/addyosmani/agent-skills
**Author**: [Addy Osmani](https://github.com/addyosmani)
**License**: MIT
**Imported**: 2026-04-09
**Ticket**: ULK-048

**What we imported (verbatim, with attribution headers)**:

- `agents/_shared/checklists/accessibility-checklist.md` — WCAG 2.1 AA quick reference (keyboard, screen readers, ARIA, anti-patterns)
- `agents/_shared/checklists/performance-checklist.md` — Core Web Vitals targets, TTFB diagnosis, frontend/backend checklists
- `agents/_shared/checklists/security-checklist.md` — Pre-commit checks, auth, authorization, input validation, headers, CORS, OWASP Top 10
- `agents/_shared/checklists/testing-patterns.md` — Arrange-Act-Assert, naming conventions, assertions, mocking, React/API/E2E patterns

**Wiring**: referenced by agents `06-a11y-auditor`, `07-perf-auditor`, `45-sargeras`, `15-frontend/02-frontend-qa`, `12-test/unit`, `12-test/e2e`.

**Evaluation context**: see `docs/analysis/addyosmani-skills-eval-2026-04.md` for the full cartography against the 45+ ulk agents and the decision rationale.

**What we did NOT import**: the 20 skills themselves (`skills/`), the 3 personas (`agents/`), the 7 slash commands (`.claude/commands/`), or the `simplify-ignore` hook. Users can install the full plugin separately via `/plugin marketplace add addyosmani/agent-skills`. Future ULK tickets (ULK-049+) may revisit specific skills for deeper inspiration.

---

### kepano/obsidian-skills (MIT)

**Upstream**: https://github.com/kepano/obsidian-skills
**Author**: [kepano](https://github.com/kepano) (Steph Ango)
**License**: MIT
**Status**: pending integration (ULK-047 backlog)

Planned integration via `install.sh --with-obsidian-skills` (pattern aligned with `--with-community-skills`). Will power `39-obsidian-vault`, `47-obsidian-doc` (lovecraft), and `16-strange` delegation for wiki/frontmatter formatting.

---

### shadcn/ui (MIT)

**Upstream**: https://ui.shadcn.com
**License**: MIT

Referenced by `15-frontend/01-brique.md` (Figma → shadcn/ui conversion) and `15-frontend/07-shadcn-migrator.md`. Installed via `./install.sh --with-community-skills` (see `install.sh` line 406).

---

## Principles

1. **No vendoring by default** — we prefer referencing upstream projects via install-path flags rather than copying source code. Exception: small, tactical files (checklists, patterns, snippets) that evolve slowly and benefit from being inlined for zero-latency reference by agents.
2. **Preserve attribution** — every imported file carries an HTML comment header pointing to upstream source, license, author, import date, and ticket number.
3. **Credit upstream authors** — this page is the central registry. Contributions upstream remain with their original authors.
4. **Licenses compatible with ulk (MIT)** — we only import from MIT, Apache-2.0, BSD, or similar permissive licenses.

## Reporting attribution issues

If you are an upstream author and believe this page under-credits your work, or if you would prefer a specific import to be removed, please open an issue at https://github.com/izo/ulk/issues.
