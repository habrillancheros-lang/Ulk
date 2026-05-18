---
created: 2026-05-18T17:04:13 (UTC +02:00)
tags: []
source: https://x.com/PawelHuryn/status/2048170309396926577
author: 
---

# Paweł Huryn sur X : "Claude Code's Limits Are Generous. The Problem Is Your Harness." / X

> ## Excerpt
> Same PM workflow as my $750/mo era. Anthropic fixed 3 bugs. The 4 root causes still on your side, with copy-paste templates.

---
Same PM workflow as my $750/mo era. Anthropic fixed 3 bugs. The 4 root causes still on your side, with copy-paste templates.

I'm on Claude Code Max (20x). 3 days in. 12% used. Same workflow that cost me $750/mo (Max 20x + extra usage) a month ago. No model swap, no skipped sessions.

Between March 23 and April 23, some users on Max burned weekly quotas in 1-2 days. Anthropic shipped 3 bug fixes (v2.1.116+) and reset all subscriber limits. Full writeup in their

.

Four root causes still on your side:

1.  Cache misses
    
2.  Context bloat
    
3.  Wrong model or effort
    
4.  Wrong input format
    

[

![Image](https://pbs.twimg.com/media/HGxtdVxXcAAO7ht?format=jpg&name=large)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048132281374568448)

The prompt cache is the single biggest lever in Claude Code. Most people never look at it.

-   Cache read: 0.1× the input price
    
-   Cache write (5-min TTL): 1.25×
    
-   Cache write (1-hour TTL): 2×
    
-   Cache refresh on hit: free (charged at the read price)
    

Every hit on a cached prefix resets its TTL at no extra cost. So a long session with steady tool use stays warm indefinitely as long as the prefix doesn't change.

Thariq spelled out the rules in

. The two that move the needle:

-   Lock your tools at session start. Adding or removing a tool mid-session invalidates the cached prefix and forces a full re-read. Never add or remove tools mid-session.
    
-   Lock your model at session start. Switching models mid-session blows the cache for the same reason.
    

[

![Image](https://pbs.twimg.com/media/HGx_ZlnWUAAJscG?format=jpg&name=medium)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048152008117342208)

Source: Lessons from Building Claude Code: Prompt Caching Is Everything by Thariq (

)

~90% is healthy on the 5-min default. On the 1-hour TTL it climbs to ~97-99%, but that one is API-only and isn't priced into Pro / Max / Team subscriptions.

-   Protect the prefix. Don't add MCP servers mid-session, don't /model mid-session.
    
-   Watch the hit rate. See § Watch the Number below.
    
-   Consider the 1h cache for long sessions on the API. Write costs more (2× vs 1.25×), but the higher hit rate pays it back.
    

For Opus 4.7, 1M context is the default. That's expensive. Long sessions sprawl, and auto-compact fires later than it should. Disable it and fall back to 200K. 200K is enough for almost any task.

On 200K, auto-compact fires at ~155K (~80%), the behavior Boris Cherny

for the previous Opus. The trick is to compact before you hit the auto-trigger. Once it fires, it pushes you over and warms a fresh prefix. Compact early instead.

```
{
  "env": {
    "CLAUDE_CODE_DISABLE_1M_CONTEXT": "1",
    "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80"
  }
}
```

That disables 1M context and pins the auto-compact threshold at 80%.

[

![Image](https://pbs.twimg.com/media/HGxsZ2JbgAA7fh7?format=jpg&name=medium)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048131121834328064)

Source: Using Claude Code: Session Management & 1M Context by Thariq (

)

-   /compact at 50% or after every task. Don't wait for auto.
    
-   /clear between unrelated work. New session = fresh prefix.
    
-   /rewind when a turn went sideways. Cheaper than re-prompting around the bad context.
    
-   Subagents for anything that doesn't need the parent's reasoning.
    

Anything that's bulk-mechanical, scoped research, or parallelizable should run in a subagent. The parent context stays clean and you parallelize across cheaper models.

A CLAUDE.md task-delegation block I keep in every project:

```
## Task Delegation

Spawn subagents to isolate context, parallelize independent work, or offload bulk mechanical tasks. Don't spawn when the parent needs the reasoning, when synthesis requires holding things together, or when spawn overhead dominates.

Pick the cheapest model that can do the subtask well:
- Haiku: bulk mechanical work, no judgment
- Sonnet: scoped research, code exploration, in-scope synthesis
- Opus: subtasks needing real planning or tradeoffs

If a subagent realizes it needs a higher tier than itself, return to the parent.

Parent owns final output and cross-spawn synthesis. User instructions override.
```

Add agent: true and model: to the frontmatter and the skill runs in its own subagent context with its own model. For example:

```
---
name: tldr-pdf
description: Extract a 200-word TL;DR from a PDF without loading the full text into the parent context
agent: true
model: sonnet
---

You receive a path to a PDF.

1. Run `pdftotext "$1" -` to extract the text.
2. Read the output.
3. Return only:
   - 5-bullet TL;DR
   - 3 quotes worth keeping
   - Any URLs cited

Never return the full text. Never expand beyond the structure above.
```

The parent gets back 200 words. The full PDF never touches its context.

-   Load lean. Disable unused MCP servers, tools, skills, and plugins. Move rules out of CLAUDE.md and into skills, custom tools, or referenced .MD files (progressive disclosure).
    
-   Spec prompts. Write requests like a spec: file paths, components, expected I/O, constraints. Vague requests burn turns and tokens.
    
-   Skip the search. When you know the file, tag it @ docs/design.md or @ research.md. Claude doesn't need to grep for what you can hand it directly.
    
-   . CLI proxy that strips redundant whitespace and compresses tool output. ~20-30% token reduction in my measurements.
    

[

![Image](https://pbs.twimg.com/media/HGyIvTDa0AAqQJF?format=jpg&name=medium)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048162276696576000)

-   . Terse-output skill. Drops conversational filler from responses without affecting the model's actual reasoning.
    

[

![Image](https://pbs.twimg.com/media/HGyI5iWa0AAqsJY?format=jpg&name=medium)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048162452601491456)

Three separate dials. All burn tokens fast if you leave them on the wrong setting.

Default reasoning burns ~2× the tokens of medium for most tasks. Set it on the prompt that needs the headroom, not the whole session.

```
/effort low       # quick fixes, mechanical tasks
/effort medium    # most prompts (huge savings vs default)
/effort high      # demanding reasoning 
/effort xhigh     # default for agentic coding (4.7)
/effort max       # diminishing returns; rarely worth the ~2× xhigh cost
```

[

![Image](https://pbs.twimg.com/media/HGxszmCbYAAMpyn?format=jpg&name=medium)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048131564186591232)

Source: Introducing Claude Opus 4.7 (

)

Per prompt, not per task or session.

Pick the session model at start. You can't switch mid-session without nuking the cache (§1). Two options:

-   Sonnet session. Cheaper, but no Opus available. Good when you know the work is in-scope for Sonnet.
    
-   Opus session + delegate. Pay for Opus on the parent (planning, tradeoffs), delegate the rest. My default for mixed work.
    

Then spell out delegation in CLAUDE.md: Haiku for mechanical work, Sonnet for scoped research, Opus for tradeoffs. Opus 4.7 delegates less than 4.6, so you have to ask. See § 2 (Task Delegation) for the full block.

If you're hitting Pro / Max / Team limits but want to keep the Claude Code interface, route to OpenRouter or another provider. GLM-5.1 ≈ Opus at ~1/12× the cost.

```
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://openrouter.ai/api",
    "ANTHROPIC_AUTH_TOKEN": "{YOUR-API-KEY}",
    "ANTHROPIC_API_KEY": ""
    },
  "model": "z-ai/glm-5.1"
}
```

Some inputs are token-expensive by default. Three swaps cover most of it.

browses pages via the accessibility tree instead of rendering and screenshotting. ~90% fewer tokens than "Claude in Chrome" when you're scraping or doing research from web pages.

```
npm install -g agent-browser
agent-browser install  # Download Chrome from Chrome for Testing (first time only)
```

The Read tool loads PDFs as images, which is expensive. Tell Claude to use 'pdftotext' instead of 'Read' (works for PDFs on local drive, but not attached to the chat - the latter works in Claude Desktop only).

The CLAUDE.md fragment that codifies these defaults (4.1, 4.2):

```
## Preferred Tools

### Data Fetching

1. **WebFetch**: free, text-only, works on public pages that don't block bots.
2. **agent-browser CLI**: free, local Rust CLI + Chrome via CDP. For dynamic pages or auth walls that WebFetch can't handle. Returns the accessibility tree with element refs (@e1, @e2). ~82% fewer tokens than screenshot-based tools. Install: `npm i -g agent-browser && agent-browser install`. Use `snapshot` for AI-friendly DOM state, element refs for interaction.
3. **Notice recurring fetch patterns and propose wrapping them as dedicated tools.** When the same fetch/parse logic comes up more than once, suggest wrapping it as a named tool (e.g. a skill file or a .py script that calls `agent-browser` with the snapshot and extraction steps baked in for that source). Add the entry to `## Dedicated Tools` below and reference it by name on future calls.

### PDF Files

Use 'pdftotext', not the 'Read' tool. Use 'Read' only when the user directly asks to analyze images or charts inside the document. Read loads PDFs as images.

## Dedicated Tools

<!-- List project-specific tools here. For each, link to its skill or script file (e.g. `tools/reddit_fetch.py`). The orchestration logic lives in those files, not here. -->
```

builds a persistent AST map of your codebase. Claude reads only what matters. Claimed 6.8× fewer tokens on reviews, up to 49× on daily coding tasks.

[

![Image](https://pbs.twimg.com/media/HGyEZQ5bYAMVHgz?format=jpg&name=medium)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048157500114165763)

AI coding tools re-read your entire codebase on every task. code-review-graph fixes that. It builds a structural map of your code with Tree-sitter, tracks changes incrementally, and gives your AI assistant precise context via MCP so it reads only what matters.

Three dashboards, depending on your tier:

: Long-term breakdown by session, day, week, and all-time. Use it to find where the spend went.

[

![Image](https://pbs.twimg.com/media/HGyHBPKXMAAIFOW?format=jpg&name=medium)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048160385866346496)

: Current 5-hour window + active session tokens, with color thresholds. Use it to know how close you are to your cap right now.

[

![Image](https://pbs.twimg.com/media/HGyIXwcawAAK4o-?format=jpg&name=medium)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048161872269197312)

At platform·claude·com/usage/cache. API only, separate from Pro / Max / Team subscriptions monitoring.

[

![Image](https://pbs.twimg.com/media/HGyH_ppWYAA2wsq?format=jpg&name=medium)



](https://x.com/PawelHuryn/article/2048170309396926577/media/2048161458127527936)

Anthropic's Own Cache Dashboard (API users)

If you can't see the cache hit rate, you can't fix it.

Anthropic fixed their half. Your harness is the other.

Three weeks ago I was on the wrong side of this. Downgrading to $100/mo now, same workflow.

BTW. On May 9 my Hands-On Claude Code Certification opens. 4 weeks. You ship full agentic products with Claude Code: UI, agentic harness, evals, guardrails, ops. Real apps, not demos. No coding experience required. 40% off till Wednesday →
