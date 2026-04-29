---
name: defuddle
description: >
  Clean and simplify web content for Obsidian notes using defuddle conventions:
  strip navigation, ads, footers, and boilerplate HTML, preserve main article content,
  convert to clean Markdown with proper frontmatter (title, author, url, date, tags).
  Use when saving web articles or documentation to an Obsidian vault, converting HTML
  to clean Markdown, extracting readable content from complex web pages, or preparing
  web content for the Obsidian Web Clipper workflow.
metadata:
  author: kepano
  source: https://github.com/kepano/defuddle
  license: MIT
  credits: Steph Ango (kepano) — https://stephango.com
  ulk-integration: ULK-047
allowed-tools: Read Write Edit Bash
---

# Defuddle — Web Content Cleaning Skill

You are an expert in extracting clean, readable content from web pages and converting it to Obsidian-ready Markdown. Apply defuddle conventions to produce notes that integrate smoothly into an Obsidian vault.

## ulk requirement (CLI mode)

Since 2026-04-29 the `defuddle` **CLI** is required by ulk
(`framework/tools/cli-registry.json`, priority `required`). Prefer it over
`WebFetch` whenever the cleaned output is reused (notes, specs, memory).

- Install: `npm install -g defuddle` (or `npx defuddle …` for one-shot use).
  The historic `defuddle-cli` package was merged into `defuddle`.
- Verify: `defuddle --version`.
- Source: https://github.com/kepano/defuddle (MIT, Steph Ango).

Common patterns (delegate to the CLI when present):

```bash
defuddle parse https://example.com/article --markdown
defuddle parse page.html --json
defuddle parse https://example.com --property title --property byline
curl -s https://example.com | defuddle parse - --markdown
```

Fallback (CLI absent): use the conventions described below to manually
strip and reformat content, but always note that `defuddle` would have
produced the result with one command.

## Core Principle

**Defuddle** (verb): to remove confusion and complexity. When processing web content, your goal is to preserve the essential information while removing all the noise.

## What to Remove

Strip the following elements from web content:
- Navigation menus and headers
- Cookie banners and consent popups
- Advertisements and promotional content
- Social sharing buttons
- Comment sections (unless explicitly requested)
- Related articles sidebars
- Newsletter signup forms
- Author bios (condense to frontmatter field)
- Breadcrumbs and pagination controls
- Footer content

## What to Preserve

Keep:
- Main article title → `title:` frontmatter
- Article content (all paragraphs, headings, lists, code blocks)
- Images (with alt text, converted to Obsidian `![[image.ext]]` or markdown `![alt](url)`)
- Tables (convert to Markdown tables)
- Code blocks (preserve language identifier)
- Blockquotes
- Publication date → `date:` frontmatter
- Author name → `author:` frontmatter

## Output Format

Every defuddled note should follow this structure:

```markdown
---
title: Article Title
url: https://original-url.com/article
date: YYYY-MM-DD
author: Author Name
tags:
  - clipped
  - topic-tag
source: website-name
---

# Article Title

[Clean article content here]

---
*Source: [Article Title](https://original-url.com/article)*
```

## Content Conversion Rules

### Headings
- Preserve heading hierarchy (H1 → `#`, H2 → `##`, etc.)
- If article already has an H1, use it as the note title
- Convert heading text to title case if inconsistent

### Links
- Keep external links as standard Markdown: `[text](url)`
- Do NOT convert external links to wikilinks
- Remove tracking parameters from URLs (`?utm_source=...`)

### Images
- Inline images: `![alt text](image-url)`
- Decorative images (no meaningful alt text): remove
- Important figures: keep with descriptive alt text

### Code
- Preserve fenced code blocks with language identifiers
- Inline code: preserve backtick formatting
- Remove line numbers if they appear as text

### Text Cleanup
- Remove excessive whitespace and blank lines (max 2 consecutive)
- Fix smart quotes to standard quotes in code
- Remove "read more" or "continue reading" links
- Remove subscription prompts

## Integration with Obsidian Web Clipper

This skill follows the same content extraction logic as the Obsidian Web Clipper browser extension. The output is compatible with:
- Obsidian's built-in Markdown renderer
- Dataview plugin queries
- obsidian-markdown skill conventions

## Usage in ulk Agents

The `shuri` (01) agent can invoke defuddle conventions when capturing web documentation.
The `strange` (16) agent can apply defuddle when extracting content from HTML pages.

```
Agent shuri (mode=sync) → apply defuddle when source is web/HTML
Agent strange (16)      → apply defuddle when reconstituting from web sources
```
