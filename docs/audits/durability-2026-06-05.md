---
title: Durability audit — ulk roster (baseline run)
type: audit
date: 2026-06-05
kata: 2026-06-05-kata-agent-durability-audit
rubric: "framework/agents/_shared/model-policy.md § Durabilité — amplificateur vs compensateur"
source: "Olivier Wulveryck — See, Act, Correct (2026-06-04)"
agents_audited: 98
---

# Durability audit — ulk roster (first run)

This is the **first** durability audit of the ulk agent roster (98 agents, `framework/agents/registry.json`). It classifies each agent on the **amplifier ↔ compensatory** axis from *See, Act, Correct* (Wulveryck, 2026-06-04), wired into `_shared/model-policy.md`.

**Canonical question** asked of every agent: *"Will this agent be MORE or LESS useful when the model is 2× smarter?"*

- **amplifier** — leverages a capability the model does *better* as it improves (planning, orchestration, architectural judgment, arbitration, structured verification, creative/spec generation, design/security reasoning). Gains value over time. → `KEEP`.
- **compensatory** — works *around* a current model limitation (token budget, forgetting, slowness, expense, missing runtime introspection). Loses value as the model improves; transitional debt. Requires a `sunset_when`. → `WATCH` or `SUNSET-CANDIDATE`.
- **mixed** — durable core + compensatory shell.

Being the baseline, there is no prior run to diff against; every entry is `NEW`.

## Summary counts

| Durability | Count | Share |
|------------|-------|-------|
| amplifier | 90 | 92% |
| mixed | 4 | 4% |
| compensatory | 4 | 4% |
| **Total** | **98** | 100% |

| Verdict | Count |
|---------|-------|
| KEEP | 90 |
| WATCH | 6 |
| SUNSET-CANDIDATE | 2 |

Verdict mapping: all amplifiers → `KEEP`; all `mixed` → `WATCH`; compensatory ones whose `sunset_when` is *plausibly near* (already partly true / one model gen away) → `SUNSET-CANDIDATE`; compensatory ones still genuinely useful on Sonnet/Haiku runs today → `WATCH`.

## Full roster (compensatory → mixed → amplifier)

| # | agent | category | model | durability | verdict | sunset_when | rationale |
|---|-------|----------|-------|------------|---------|-------------|-----------|
| 34 | gandalf | session | haiku | compensatory | SUNSET-CANDIDATE | Context ≥ 2M + native context-budget mgmt removes 50%/80% watchdog | Watchdog for context rot — pure compensation for finite windows + drift. |
| 63 | code-graph | audit | sonnet | compensatory | SUNSET-CANDIDATE | Context ≥ 2M + native repo retrieval removes the 8× token-reduction rationale | Exists explicitly to cut tokens 8× navigating a monorepo AST. |
| 55 | context-audit | session | sonnet | compensatory | WATCH | Cheaper tokens + native setup introspection make a token-waste auditor redundant | Hunts MCP/CLAUDE.md token waste; useful now on cost-sensitive runs. |
| 43 | tools-checker | audit | haiku | compensatory | WATCH | Runtime exposes installed CLI/skill state natively (capability manifest) | Probes which CLIs/skills are installed — environment scaffolding, no judgment. |
| 00 | godspeed | session | haiku | mixed | WATCH | Caching/pre-digest half dies when context is cheap; state-classification judgment survives | Diagnostic cache + NEW/IN_PROGRESS/… classifier; half scaffolding, half judgment. |
| 42 | claude-md-optimizer | audit | sonnet | mixed | WATCH | Split/size-reduction mode dies with cheap context; quality-audit half survives | `split` mode is pure context-cost compensation; audit/optimize is durable. |
| 09 | friday | docs | sonnet | mixed | WATCH | context.md 15K packing dies when context cheap; /docs organization judgment survives | LLM-context packer (compensatory) + doc organizer (durable). |
| 57 | xavier | session | sonnet | mixed | WATCH | Identity-confusion guardrail fades as models track project identity; safety gate stays | Wrong-account/project guard; the destructive-action confirm stays valuable. |
| 18 | blackemperor | orchestrators | opus | amplifier | KEEP | — | 5-mode orchestration — value grows with planning/arbitration quality. |
| 25 | bruce | orchestrators | opus | amplifier | KEEP | — | Primary orchestrator; routing+arbitration improve with model. |
| 75 | loki | orchestrators | opus | amplifier | KEEP | — | Overnight codebase ideation/backlog — creative judgment scales up. |
| 47 | lovecraft | orchestrators | opus | amplifier | KEEP | — | Memory-vault curation/consolidation — synthesis quality scales. |
| 61 | obiwan | orchestrators | opus | amplifier | KEEP | — | CPO strategy/roadmap/arbitrage — judgment-heavy. |
| 35 | project-decomposer | orchestrators | sonnet | amplifier | KEEP | — | Decomposes briefs into self-sufficient prompts — planning. |
| 74 | thor | orchestrators | opus | amplifier | KEEP | — | Autonomous overnight plan→implement→self-heal — agentic, scales. |
| 50 | tony | orchestrators | opus | amplifier | KEEP | — | Stack/architecture recommendation — architectural judgment. |
| 17 | agamotto | docs | opus | amplifier | KEEP | — | Reverse design-system extraction — structured inference. |
| 71 | georges | docs | sonnet | amplifier | KEEP | — | AI-native video production pipeline — creative generation. |
| 36 | marketing-maestro | docs | sonnet | amplifier | KEEP | — | CRO/copy/landing orchestration — creative judgment. |
| 39 | obsidian-vault | docs | sonnet | amplifier | KEEP | — | Doc-to-vault structuring — organization judgment, format-stable. |
| 01 | shuri | docs | sonnet | amplifier | KEEP | — | Spec/todo/CLAUDE.md generation — spec authorship. |
| 16 | strange | docs | opus | amplifier | KEEP | — | Reverse-doc / prompt reverse-engineering — deep inference. |
| 06 | a11y-auditor | audit | sonnet | amplifier | KEEP | — | WCAG audit — structured verification against a standard. |
| 60 | agathe | audit | opus | amplifier | KEEP | — | Design-system guardian — design judgment. |
| 59 | alex | audit | sonnet | amplifier | KEEP | — | Music-tech domain audit — domain reasoning. |
| 41 | amiral | audit | sonnet | amplifier | KEEP | — | Generalizability audit + module grafting — architectural reasoning. |
| 40 | astride | audit | sonnet | amplifier | KEEP | — | Organizational/human-factors audit — systemic judgment. |
| 51 | cutkiller | audit | sonnet | amplifier | KEEP | — | Cloud-spend audit — analysis + recommendation. |
| 52 | ed209 | audit | opus | amplifier | KEEP | — | OWASP security audit — security reasoning (cited amplifier). |
| 69 | feedback-loop | audit | sonnet | amplifier | KEEP | — | Cross-session failure-pattern detection + agent patches — meta-reasoning. |
| 62 | frodo | audit | opus | amplifier | KEEP | — | 5-cohort generational UX audit — judgment across audiences. |
| 72 | hardcode | audit | sonnet | amplifier | KEEP | — | Hardcoded-data scan+fix — detection + remediation. |
| 66 | harper | audit | opus | amplifier | KEEP | — | Adversarial multi-agent red-team — verification, scales strongly. |
| 73 | harvey | audit | opus | amplifier | KEEP | — | Two-judge jury review — structured verification (cited amplifier). |
| 56 | killbill | audit | opus | amplifier | KEEP | — | Cost killer + killswitch — analysis + guarded action. |
| 67 | minitel | audit | sonnet | amplifier | KEEP | — | UX microcopy write/audit — creative writing judgment. |
| 07 | perf-auditor | audit | sonnet | amplifier | KEEP | — | Perf audit (bundle/CWV/N+1) — diagnostic reasoning. |
| 26 | picsou | audit | sonnet | amplifier | KEEP | — | Hosting-cost estimation/comparison — analysis. |
| 45 | sargeras | audit | opus | amplifier | KEEP | — | 10-axis omniscient audit — broad structured verification. |
| 32 | seo-auditor | audit | sonnet | amplifier | KEEP | — | SEO/GEO audit — structured verification. |
| 70 | skills-radar | audit | sonnet | amplifier | KEEP | — | Skills/plugins veille + scoring — curation judgment. |
| 05 | vision | audit | sonnet | amplifier | KEEP | — | Code audit + simplification — quality judgment. |
| 08 | 2b3 | session | sonnet | amplifier | KEEP | — | Checkpoint (typecheck/lint/test/secrets/commit) — structured verification. |
| 68 | doc-reset | session | sonnet | amplifier | KEEP | — | Doc-integrity repair (dead links, required sections) — structured verification. |
| 63 | jean-claude | session | sonnet | amplifier | KEEP | — | Issue/ticket triage + response — reasoning + drafting. |
| 11 | robocop | session | opus | amplifier | KEEP | — | Error/CI fixing — agentic debugging, scales with model. |
| 46 | rodin | session | opus | amplifier | KEEP | — | Socratic sparring — reasoning quality scales. |
| 38 | sensei | session | sonnet | amplifier | KEEP | — | Learning mode / code explanation — teaching quality scales. |
| 04 | task-runner | session | sonnet | amplifier | KEEP | — | Implements backlog tasks — agentic execution. |
| 65 | verify | session | sonnet | amplifier | KEEP | — | Spec↔code conformance matrix — structured verification (cited amplifier). |
| 48 | fluke | mobile | opus | amplifier | KEEP | — | Android/Flutter starter-kit generation — code generation. |
| 49 | happy | mobile | opus | amplifier | KEEP | — | REST/GraphQL API design — architectural generation. |
| 27 | steve | mobile | opus | amplifier | KEEP | — | Apple/Swift starter-kit generation — code generation. |
| 21 | bifrost | sync | sonnet | amplifier | KEEP | — | Bidirectional Notion sync — translation/structuring judgment. |
| 24 | brigitte | sync | sonnet | amplifier | KEEP | — | Changelog translation + Notion/Linear sync — audience translation. |
| — | analyze-astro | analyze | sonnet | amplifier | KEEP | — | Astro project analysis — inventory + reasoning. |
| — | analyze-next | analyze | sonnet | amplifier | KEEP | — | Next.js analysis — inventory + migration reasoning. |
| — | analyze-nuxt | analyze | sonnet | amplifier | KEEP | — | Nuxt analysis — inventory + migration reasoning. |
| — | analyze-spip | analyze | sonnet | amplifier | KEEP | — | SPIP analysis — inventory + best-practice reasoning. |
| — | analyze-swiftui | analyze | sonnet | amplifier | KEEP | — | SwiftUI analysis — inventory + perf reasoning. |
| 64 | benjamin | analyze | opus | amplifier | KEEP | — | Devil's advocate + DD lens — adversarial reasoning. |
| — | deploy-aws | deploy | sonnet | amplifier | KEEP | — | AWS deploy automation — config generation + reasoning. |
| — | deploy-cloudflare | deploy | sonnet | amplifier | KEEP | — | Cloudflare deploy automation. |
| — | deploy-docker | deploy | sonnet | amplifier | KEEP | — | Dockerfile/compose generation + deploy. |
| — | deploy-fly | deploy | sonnet | amplifier | KEEP | — | Fly.io deploy automation. |
| — | deploy-netlify | deploy | sonnet | amplifier | KEEP | — | Netlify deploy automation. |
| — | deploy-vercel | deploy | sonnet | amplifier | KEEP | — | Vercel deploy automation. |
| 54 | ci-guard | routines | sonnet | amplifier | KEEP | — | CI auto-fix (correlate→diagnose→PR) — agentic debugging. |
| 53 | routine | routines | sonnet | amplifier | KEEP | — | Agent→cloud-routine conversion — config generation. |
| — | test-e2e | test | sonnet | amplifier | KEEP | — | Playwright/Cypress E2E generation — test authorship. |
| — | test-unit | test | sonnet | amplifier | KEEP | — | Unit-test generation — test authorship. |
| 04 | backoffice-auditor | frontend | sonnet | amplifier | KEEP | — | Back-office UI/UX consistency audit — design judgment. |
| 01 | brique | frontend | sonnet | amplifier | KEEP | — | Figma/HTML → shadcn components — code generation. |
| 02 | frontend-qa | frontend | sonnet | amplifier | KEEP | — | Frontend/UX/landing audit — quality judgment. |
| 06 | pencil-generator | frontend | sonnet | amplifier | KEEP | — | .pen file generation from Next.js — generation. |
| 31 | ranma | frontend | sonnet | amplifier | KEEP | — | Stack-migration planning — architectural planning. |
| 07 | shadcn-migrator | frontend | sonnet | amplifier | KEEP | — | shadcn audit + migration plan — judgment. |
| 58 | stark | frontend | opus | amplifier | KEEP | — | Design-system generation from brief — creative generation. |
| 05 | svg-analyzer | frontend | sonnet | amplifier | KEEP | — | React analysis + SVG generation. |
| 03 | visual-auditor | frontend | sonnet | amplifier | KEEP | — | Visual audit (screenshots/a11y/CWV) — verification. |
| 01 | audit-vps | vps | sonnet | amplifier | KEEP | — | VPS state analysis — diagnostic reasoning. |
| 08 | backups-vps | vps | sonnet | amplifier | KEEP | — | Backup setup/verification — reasoning + automation. |
| 06 | cicd-vps | vps | sonnet | amplifier | KEEP | — | CI/CD config on VPS. |
| 14 | cleanup-vps | vps | sonnet | amplifier | KEEP | — | Server cleanup/optimization — reasoning. |
| 13 | compliance-vps | vps | sonnet | amplifier | KEEP | — | GDPR/compliance verification — structured verification. |
| 09 | couts-ressources-vps | vps | sonnet | amplifier | KEEP | — | Resource monitoring/optimization. |
| 05 | deploiement-vps | vps | sonnet | amplifier | KEEP | — | App deploy/rollback on VPS. |
| 04 | docker-vps | vps | sonnet | amplifier | KEEP | — | Container infra on VPS. |
| 12 | documentation-vps | vps | sonnet | amplifier | KEEP | — | Runbook/architecture docs — authorship. |
| 15 | environnements-vps | vps | sonnet | amplifier | KEEP | — | Env isolation/config management. |
| 10 | incidents-vps | vps | sonnet | amplifier | KEEP | — | Incident diagnosis — reasoning. |
| 16 | installateur-vps | vps | sonnet | amplifier | KEEP | — | Service install automation. |
| 11 | migration-vps | vps | sonnet | amplifier | KEEP | — | Infra migration planning. |
| 07 | monitoring-vps | vps | sonnet | amplifier | KEEP | — | Supervision setup. |
| 00 | orchestrateur-vps | vps | sonnet | amplifier | KEEP | — | VPS agent orchestration — routing. |
| 03 | reseau-vps | vps | sonnet | amplifier | KEEP | — | Network/DNS/TLS layer. |
| 02 | securite-vps | vps | sonnet | amplifier | KEEP | — | VPS hardening — security reasoning. |
| 00 | frontend-orchestrateur | frontend | opus | amplifier | KEEP | — | Frontend sub-agent routing + bundle pipeline — orchestration. |

## SUNSET-CANDIDATE shortlist

Only two agents are compensatory *and* near their invalidation horizon. Both should be re-evaluated at the next model bump.

1. **gandalf (34)** — *context watchdog*. Its entire job (warn at 50%, block at 80%, enforce 5 hygiene rules) exists because finite context windows + drift make long sessions degrade. **Sunset when:** context windows reach ≥ 2M tokens with native context-budget management, so the model no longer drifts as context fills and a manual watchdog adds nothing. *Caveat:* still useful today on 200K-locked Opus and on cheaper Sonnet/Haiku sessions — sunset is plausible, not imminent.
2. **code-graph (63)** — *AST token-reducer*. Its stated value is literally "reduces tokens 8× for targeted audits" by pre-indexing a monorepo. **Sunset when:** context windows ≥ 2M + native repo-wide retrieval let the model navigate large monorepos directly, removing the token-reduction rationale. *Caveat:* gated behind `--with-code-graph` (opt-in) and called by sargeras/ed209 — real savings persist until context is both large *and* cheap.

## WATCH list (compensatory-still-useful + mixed)

- **context-audit (55)** — token-waste auditor; dies when tokens are cheap and the runtime self-reports setup weight. Useful now.
- **tools-checker (43)** — installed-CLI/skill prober; dies when the runtime exposes a native capability manifest. Pure environment scaffolding, but model-IQ-independent.
- **godspeed (00)** *(mixed)* — caching/pre-digest shell is compensatory; the NEW/IN_PROGRESS state-classification judgment is durable.
- **claude-md-optimizer (42)** *(mixed)* — `split` mode compensates for context cost; `audit`/`optimize` quality work is durable.
- **friday (09)** *(mixed)* — `context.md` 15K packing is compensatory; `/docs` organization is durable.
- **xavier (57)** *(mixed)* — identity-confusion guard fades with smarter models; the wrong-account destructive-action confirm gate stays valuable.

## Notes — roster durability profile

The roster is overwhelmingly durable: **92% amplifiers**, and the entire transitional-debt surface is **8 agents (8%)**, of which only **2** are plausibly near sunset. This is a healthy profile — ulk's value concentration is in orchestration, audit/verification, generation and design judgment, all of which *gain* from a smarter model.

The compensatory cluster is tightly themed: **context-and-cost scaffolding** (gandalf, context-audit, code-graph, godspeed, claude-md-optimizer, friday) plus **environment/identity guardrails** (tools-checker, xavier). Every one of these is invalidated by the *same* underlying shift — **large + cheap context windows with native runtime introspection** — rather than by raw reasoning gains. That makes the next sunset event easy to predict: a context-window/pricing jump (not a benchmark jump) is what should trigger the second run of this kata and retire gandalf and code-graph first.

One deliberate non-call worth recording: orchestrators (bruce, blackemperor, thor) cost a lot of tokens and *look* like overhead, but they are amplifiers — their value is routing/arbitration/planning, which improves with model quality; token cost alone does not make an agent compensatory. Likewise the guardrails that gate **destructive actions** (killbill killswitch, xavier's confirm) stay valuable no matter how smart the model gets, because they protect against confident-but-wrong execution, not against limited capability.
