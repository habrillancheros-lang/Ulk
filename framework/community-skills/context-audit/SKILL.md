---
name: context-audit
description: Audit your Claude Code setup for token waste and context bloat. Checks MCP servers, CLAUDE.md rules, skills, settings, and file permissions. Returns a health score (0-100) with specific fixes. Run /context first, then invoke this skill.
context: fork
---

# Context Audit

Audit your Claude Code setup for token waste and context bloat. You'll get a scored health report with prioritized fixes.

**Why this matters**: Each MCP server burns ~15–20K tokens per turn. A 500-line CLAUDE.md floods every prompt with noise. Redundant skills inflate the system prompt silently. Together, these cause Claude to ignore rules, degrade mid-session, and exhaust usage limits early.

---

## Step 1 — Gather /context data

**Do NOT proceed to Step 2 until the user has run `/context` and shared the output.**

Ask the user:

> Run `/context` in your terminal and paste the full output here. The context breakdown is required to determine what to audit and in what order.

The `/context` output will show token counts broken down by:
- System prompt
- Tools (MCP servers)
- Files in context
- Conversation history

If the user cannot run `/context`, proceed with a filesystem-only audit and note that scores may be incomplete.

---

## Step 2 — Systematic audit

Work through each area below. Read the actual files — do not assume.

### 2A — MCP Servers

Read `~/.claude/settings.json` and any project-level `.claude/settings.json`.

For each MCP server found:
- Note name and transport type
- Check if a zero-cost CLI alternative exists (e.g., `gh` replaces GitHub MCP, `neonctl` replaces Neon MCP)
- Flag servers that have been connected but unused in recent sessions (check if tools appear in `/context` tool list)

**Token cost**: ~15,000–20,000 tokens per server per turn, regardless of usage.

**Filters**:
- CLI exists for same function → flag as REPLACEABLE
- Server loaded but no tools called → flag as IDLE
- Duplicate capability with another server → flag as REDUNDANT

### 2B — CLAUDE.md files

Find all CLAUDE.md files:
```
~/.claude/CLAUDE.md          (global)
<project>/CLAUDE.md          (project)
<project>/.claude/rules/*.md (path-specific rules)
```

For each file, count lines and apply these five filters to every rule:

1. **Default behavior** — Claude already does this without being told (e.g., "write clean code", "be concise"). Remove it.
2. **Contradiction** — Rule A says X, Rule B says not-X. Flag both.
3. **Redundancy** — Same instruction in multiple files or sections. Keep one, remove rest.
4. **Bandaid fix** — A rule patching a symptom of a deeper problem (e.g., "always re-read the file before editing" → the real fix is better tooling). Flag it.
5. **Vague** — "Write good tests", "follow best practices". No actionable content. Remove or rewrite.

Files over 200 lines should be refactored: move reference material to separate files and use `@import` pointers.

### 2C — Skills

List installed skills:
```bash
ls ~/.claude/skills/
```

For each skill directory, read the SKILL.md and check:
- Line count (>200 lines = WARNING, >500 lines = CRITICAL)
- Apply the same five filters as CLAUDE.md (defaults, contradictions, redundancy, bandaids, vague)
- Check for restated goals ("This skill helps you...") — pure overhead
- Check for hedging language ("You may want to consider...") — remove

### 2D — Settings

Read `~/.claude/settings.json`. Check for:

| Setting | Recommended | Issue if missing |
|---------|-------------|-----------------|
| `autocompact_percentage_override` | 75 | Compaction triggers too late (default 80+) — context degrades before cleanup |
| `BASH_MAX_OUTPUT_LENGTH` (env) | 150000 | Default 30–50K truncates useful output, causing retry loops |

Also check:
- `hooks` entries: any hook on a frequent event (PreToolUse, PostToolUse) without a `timeout`? Flag it — a hung hook blocks the entire session.
- `permissions.deny`: missing entries for build artifacts (`Bash(rm -rf *)`, large glob patterns)? Flag it.

### 2E bis — Hygiène de contexte (4 règles ulk)

> Référence : `agents/_shared/context-hygiene-protocol.md`

Vérifier dans la session courante (via `/context` output et historique) :

| Règle | Détection | Si violée |
|-------|-----------|-----------|
| **1. `/rewind` au lieu de corriger** | Plusieurs allers-retours "non, plutôt..." dans l'historique récent | Flag : "Tentatives correctives accumulées — `/rewind` aurait été préférable" |
| **2. `/clear` au changement de tâche** | Sujets distincts mélangés dans la session (debug + feature, frontend + backend) | Flag : "Multi-tasking détecté — `/clear` recommandé entre les tâches" |
| **3. Sub-agents pour explorations lourdes** | Lecture massive de fichiers / grep multi-fichiers dans le contexte principal | Flag : "Exploration lourde sans délégation — sub-agent recommandé" |
| **4. `/compact` proactif à 50-60%** | Contexte > 50% sans `/compact` lancé | Flag : "Contexte X% sans compact proactif — `/compact` avec instruction de préservation" |

Déductions additionnelles :

| Issue | Deduction |
|-------|-----------|
| Multi-tasking détecté (Règle 2) | −5 |
| Tentatives correctives empilées (Règle 1) | −3 |
| Exploration lourde non déléguée (Règle 3) | −5 |
| Contexte > 50% sans /compact (Règle 4) | −10 |
| Contexte > 80% (zone critique) | −15 |

### 2E — Housekeeping

```bash
# Memory files
ls ~/.claude/agent-memory-local/ 2>/dev/null
ls .claude/agents/ 2>/dev/null

# Ignore patterns
cat .claudeignore 2>/dev/null || echo "MISSING"

# File permissions
grep -r "deny" ~/.claude/settings.json .claude/settings.json 2>/dev/null
```

Flags:
- Memory files older than 30 days with no recent writes → stale, safe to delete
- No `.claudeignore` → all project files visible, bloating `/add` and file context
- Missing deny rules for `node_modules/`, `dist/`, `.git/`, large asset dirs

### 2F — Ghost tokens

> Tokens that consume budget without delivering signal. Often invisible — rendered Markdown hides whitespace, zero-width chars, empty sections, and HTML comments while they still cost tokens.

Scope: files routinely loaded into Claude's context — `CLAUDE.md` (global + project), `.claude/rules/*.md`, `.claude/agents/*.md`, `~/.claude/skills/*/SKILL.md`, and any file recently `/add`-ed in the session.

#### 2F.1 — Excessive whitespace

For each candidate file:

```bash
# Blank line ratio (>30% blank → flag)
awk 'BEGIN{e=0;t=0}/^[[:space:]]*$/{e++}{t++}END{if(t>0)printf "%.0f\n", e/t*100}' "$f"

# Trailing whitespace lines
grep -cE '[[:space:]]+$' "$f"

# Runs of 3+ consecutive blank lines (count occurrences)
awk 'BEGIN{c=0;n=0}/^[[:space:]]*$/{c++}!/^[[:space:]]*$/{if(c>=3)n++;c=0}END{print n}' "$f"
```

| Finding | Threshold | Severity |
|---------|-----------|----------|
| Blank line ratio | > 30% | WARNING |
| Trailing whitespace | > 20 lines | INFO |
| Runs of 3+ blank lines | > 5 occurrences | WARNING |

#### 2F.2 — Accidental binaries / large assets

Files that ended up in a context-loaded path but should not be (binaries, generated assets):

```bash
# Binaries / large files in .claude/, docs/, project root
find ~/.claude .claude docs -type f \
  \( -size +100k -o -name '*.png' -o -name '*.jpg' -o -name '*.pdf' \
     -o -name '*.zip' -o -name '*.mp4' -o -name '*.lock' \) \
  2>/dev/null | head -20

# Files claiming to be text but with non-UTF-8 content
file --mime-type ~/.claude/skills/*/SKILL.md .claude/rules/*.md 2>/dev/null \
  | grep -v 'text/' | grep -v ': inode/'
```

| Finding | Severity |
|---------|----------|
| Binary > 100 KB inside `.claude/` or `docs/` not gitignored | CRITICAL |
| Asset file referenced via `@import` in CLAUDE.md | CRITICAL |
| Generated file (`.lock`, `.min.*`, `.map`) reachable from CLAUDE.md `@import` | WARNING |

#### 2F.3 — Invisible blocks

Content that costs tokens but contributes nothing visible:

```bash
# Zero-width / BOM characters in context files
grep -lP '[\x{200B}\x{200C}\x{200D}\x{FEFF}\x{2060}]' \
  ~/.claude/CLAUDE.md ./CLAUDE.md .claude/rules/*.md 2>/dev/null

# Lines > 500 chars (likely minified/inlined data — bad for both readability and token reuse)
awk 'length>500{print FILENAME":"NR":"length}' \
  ~/.claude/CLAUDE.md ./CLAUDE.md .claude/rules/*.md 2>/dev/null

# HTML comments (rendered invisible but tokenized)
grep -cE '<!--' ~/.claude/CLAUDE.md ./CLAUDE.md 2>/dev/null

# Empty section skeletons (heading immediately followed by another heading)
awk '/^#+ /{if(prev)print FILENAME":"NR-1":"prev; prev=$0} !/^#+ /&&NF{prev=""}' \
  ./CLAUDE.md .claude/rules/*.md 2>/dev/null

# Code fences containing only whitespace
awk '/^```/{f=!f;if(f){s=NR;n=0}else if(n==0)print FILENAME":"s; next}f&&NF{n++}' \
  ./CLAUDE.md .claude/rules/*.md 2>/dev/null
```

| Finding | Severity |
|---------|----------|
| Zero-width / BOM character in any context file | WARNING |
| Line > 500 chars in CLAUDE.md / rules / skills | WARNING |
| HTML comment block > 5 lines (commented-out content) | INFO |
| Empty section skeleton (heading with no body) | INFO |
| Empty code fence (` ```lang ` with only whitespace) | INFO |

#### 2F.4 — Estimate ghost token cost

Rough heuristic to express findings as tokens:

```
ghost_tokens ≈ (whitespace_excess_chars + invisible_chars + binary_bytes_referenced) / 4
```

Report ghost tokens both as raw count and as % of `/context` total. Flag any single file whose ghost tokens exceed **10% of its own size** as a refactor candidate.

---

## Step 3 — Score

Start at **100 points**. Apply deductions:

| Issue | Deduction |
|-------|-----------|
| Each MCP server connected | −3 |
| Each MCP server with a CLI alternative | −5 (additional) |
| Each MCP server that is IDLE | −5 (additional) |
| CLAUDE.md >200 lines | −10 |
| CLAUDE.md >400 lines | −15 (replaces above) |
| Each contradictory rule pair | −5 |
| Each bandaid rule | −3 |
| Skills >500 lines | −10 each |
| Missing `autocompact_percentage_override` | −10 |
| `autocompact_percentage_override` >80 | −5 |
| Missing `BASH_MAX_OUTPUT_LENGTH` override | −10 |
| Hook on frequent event without timeout | −5 each |
| Stale memory files (>30 days) | −3 each |
| No `.claudeignore` in project | −10 |
| Missing `permissions.deny` for build artifacts | −10 |
| Ghost tokens — file with >30% blank lines | −3 each |
| Ghost tokens — file with >5 runs of 3+ blank lines | −2 each |
| Ghost tokens — zero-width / BOM character in context file | −5 each file |
| Ghost tokens — line >500 chars in CLAUDE.md/rules/skills | −2 each occurrence |
| Ghost tokens — binary/asset >100 KB reachable from CLAUDE.md | −10 each |
| Ghost tokens — file with ghost tokens >10% of its size | −5 each |

**Health labels**:
| Score | Label |
|-------|-------|
| 90–100 | ✅ CLEAN |
| 70–89 | ⚠️ NEEDS WORK |
| 50–69 | 🔴 BLOATED |
| 0–49 | 💀 CRITICAL |

---

## Step 4 — Report

Output a structured report:

```
CONTEXT AUDIT — <date>
══════════════════════════════════════════

CONTEXT BREAKDOWN (from /context)
  System prompt:    X,XXX tokens
  Tools / MCP:      X,XXX tokens   (N servers)
  Files in context: X,XXX tokens
  Conversation:     X,XXX tokens
  ─────────────────────────────
  TOTAL:            XX,XXX / XXX,XXX tokens (XX%)

GHOST TOKENS
  Whitespace excess:   ~X,XXX tokens   (N files)
  Invisible blocks:    ~XXX tokens     (zero-width: N · long lines: N · empty sections: N)
  Binary references:   ~X,XXX tokens   (N files)
  ─────────────────────────────
  Ghost total:         ~X,XXX tokens   (X% of context)

HEALTH SCORE: XX/100 — [LABEL]

ISSUES
──────
CRITICAL
  [list]

WARNING
  [list]

INFO
  [list]

TOP 3 FIXES (highest score recovery)
──────────────────────────────────────
1. [Fix] → saves ~X pts, ~X,XXX tokens/turn
2. [Fix] → saves ~X pts, ~X,XXX tokens/turn
3. [Fix] → saves ~X pts, ~X,XXX tokens/turn
```

---

## Step 5 — Auto-fix

After presenting the report, offer:

> Would you like me to apply safe fixes automatically?

**Safe (auto-apply with confirmation)**:
- Add `autocompact_percentage_override: 75` to `settings.json`
- Add `BASH_MAX_OUTPUT_LENGTH=150000` to env settings
- Add hook timeouts to `settings.json`
- Create `.claudeignore` with standard patterns
- Strip trailing whitespace from CLAUDE.md / rules / skills
- Collapse runs of 3+ blank lines down to a single blank line
- Remove zero-width / BOM characters from context files
- Add binary patterns (`*.png`, `*.pdf`, `*.zip`) to `.claudeignore`

**Show diff, user confirms before applying**:
- Removing rules from CLAUDE.md
- Removing MCP server entries from settings
- Deleting stale memory files
- Removing HTML comment blocks > 5 lines from CLAUDE.md
- Removing empty section skeletons (heading with no body)
- Removing empty code fences

For CLAUDE.md edits, show the specific lines to remove and explain why each one triggers a filter, before making any changes.

---

## Reference — Standard .claudeignore

```
node_modules/
dist/
build/
.next/
.nuxt/
coverage/
*.min.js
*.min.css
*.map
*.lock
.git/
__pycache__/
*.pyc
.env*
*.log

# Binary assets (ghost token sources)
*.png
*.jpg
*.jpeg
*.gif
*.webp
*.pdf
*.zip
*.tar
*.tar.gz
*.mp4
*.mov
*.woff
*.woff2
*.ttf
*.otf
```
