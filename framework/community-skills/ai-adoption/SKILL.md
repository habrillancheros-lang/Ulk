---
name: ai-adoption
description: Measure AI authorship in a git repo from commit signals (trailers, footers, bot identities) and render an executive deck. Local-only, no API calls. Use when the user asks "how much of this codebase is written by AI", wants an AI-adoption report, adoption trend, or human-vs-AI throughput. Methodology ported from StephanSchmidt/loupe (MIT); adds ulk's claude.ai/code trailer and accountability.jsonl ground truth.
disable-model-invocation: true
license: MIT
metadata:
  source: https://github.com/StephanSchmidt/loupe
  source-version: "methodology ported 2026-05-23"
  maintainer: izo
---

# AI Adoption

Answers one question: **how much of this repo is written with AI assistance, and how is that trending?** Runs entirely on the local git history — no SaaS, no API keys, nothing leaves the machine.

When invoked via `/ai-adoption`, follow the protocol below. Everything down to the `---` divider is the protocol Claude executes. After the divider is documentation for humans.

---

## What this is (and is not)

This is the **local, single-repo** counterpart to `loupe` (StephanSchmidt/loupe, MIT). It reproduces loupe's commit-signal detection without any of its remote, multi-platform ingestion. Scope:

- **Reproduces**: AI-authorship detection (trailers, footers, bot identities), weekly aggregation, adoption %, executive deck.
- **Does NOT reproduce**: org-wide ingestion across GitHub/GitLab/Azure/Bitbucket + issue trackers (Jira/Linear). For that, wrap the `loupe` binary instead — reimplementing its connectors is the anti-pattern.

On an ulk-managed repo this is **more accurate than loupe**: loupe must *infer* AI authorship from commits, whereas ulk's `claude.ai/code` trailer and `.ulk-reports/accountability.jsonl` are *ground truth*. Note that upstream loupe does **not** match the bare `claude.ai/code` URL trailer — this skill adds it, so ulk commits are detected correctly.

## Step 1 — Run the engine

```bash
# from the repo root; --since is optional (any git date expression)
"$HOME/.claude/skills/ai-adoption/scripts/ai-adoption.sh" --since "6 months ago"
```

The script prints a single JSON object on stdout: `totals` (commits / ai / human / adoption_pct), `by_source` (claude, copilot, cursor, aider, devin, gemini, jules, opencode), `weekly` (per-ISO-week breakdown), and `accountability` (whether ground-truth data is present). It makes no network calls.

Capture the JSON. If `--since` is omitted it scans the full history (slower on large repos — prefer a window).

## Step 2 — Read the result honestly

- Report `adoption_pct` as **commit-attribution share**, not "percentage of code" and not productivity. Be explicit about that distinction — it's the single most-misused number here.
- All signals here are **high-confidence** (direct evidence). Loupe's medium-confidence "seat-holder propagation" is intentionally **not** implemented — it inflates numbers via inference. If the user wants it, say it's out of scope and why.
- If `accountability.present` is true, treat it as corroborating ground truth and say so. If a commit was AI-attributed in accountability but not via trailers, that's a trailer-hygiene gap worth flagging.
- Squash-merges drop trailers; `--no-merges` is on by default, so squashed AI work may read as human. Flag this caveat when the repo uses squash-merge.

## Step 3 — Render the deck

Delegate rendering to the `visual-explainer` skill (do not reimplement charts):

- **Executive deck** → `/visual-explainer:generate-slides` with the totals + trend.
- **Weekly human-vs-AI throughput** and **adoption % trend** → Chart.js line/bar dashboards (visual-explainer renders these from the `weekly` array).
- **End-of-session recap** → `/visual-explainer:project-recap` already hooks 2b3 (08).

If `visual-explainer` is not installed, emit a concise Markdown summary table instead and tell the user they can install it with `./install.sh --with-visual-explainer-skill` for the deck.

## Step 4 — Hand off

Surface the numbers to the agents that consume product/cost metrics when relevant: **mathieu (61)** (product metrics), **killbill (56)** (cost correlation), **2b3 (08)** (checkpoint recap).

---

## Detection grid (ported from loupe `internal/analyze`, MIT)

High-confidence signals only:

| Signal | Match | Source |
|--------|-------|--------|
| Footer | `Generated with [Claude Code]` (opt. 🤖) | claude |
| Footer | `Generated with [opencode]` | opencode |
| **URL footer (ulk add)** | `claude.ai/code` · `claude.com/claude-code` | claude |
| Trailer | `Co-Authored-By:` + `claude`/`anthropic.com` | claude |
| Trailer | `Co-Authored-By:` + `aider`/`copilot`/`cursor`/`devin-ai`/`gemini-code-assist`/`google-labs-jules`/`opencode` | (that tool) |
| Bot author | `copilot-swe-agent[bot]`, `copilot[bot]` | copilot |
| Bot author | `devin-ai-integration[bot]` | devin |
| Bot author | `gemini-code-assist[bot]` | gemini |
| Bot author | `google-labs-jules[bot]`, `jules[bot]` | jules |

Matching is substring on lowercased author name/email and per-line body scan — portable across macOS (BWK awk) and Linux (gawk). Pure shell + git, zero dependencies, 0 Claude tokens for the scan itself.

## Maintenance

- **Source**: detection grid mirrors `StephanSchmidt/loupe/internal/analyze/signals*.go` (MIT). When loupe adds tools/bots, update `scripts/ai-adoption.sh` `botsrc()` / `coauth()` and the footer checks.
- **ulk-specific**: the `claude.ai/code` URL signal is an ulk addition (upstream loupe does not match it). Keep it in sync with the ulk commit-trailer template.
- Installed via `./install.sh --with-ai-adoption-skill` → `~/.claude/skills/ai-adoption/`.
