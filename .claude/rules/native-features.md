---
paths:
  - "framework/agents/04-task-runner.md"
  - "framework/agents/08-2b3.md"
  - "framework/agents/05-vision.md"
  - "framework/agents/18-blackemperor.md"
  - "framework/agents/25-bruce.md"
  - "agents/34-gandalf.md"
---

# Claude Code Native Features Integration

## `/batch` — Autonomous Multi-Task Execution
Executes multiple agents sequentially. Used by: task-runner, vision, bruce, blackemperor.
Rule: Always group commits — never create one PR per task/file.

## Auto Memory — Inter-Session Persistence
9 agents use persistent memory via `.claude/agents/` with `memory: local` (liste canonique : `.claude/rules/agents-authoring.md` § *Agents avec mémoire persistante*) :
- **bruce** — Project state, stack, last/next task, user preferences
- **godspeed** — Diagnostic cache (expires on new commit)
- **gandalf** — Context %, alerts, zone, recommendations
- **task-runner** — Velocity metrics, category adjustments, recurring blockers
- **2b3** — Recurring issues (lint, console.logs), simplification success rate
- **isaac** — API decisions, target Apple platforms, signing setup, phases
- **alex** — Music-tech preferences, trusted sources, advised-project history
- **tony** — User stack preferences, avoided tech, experience level, project history
- **agathe** — Design taste, design system state, project history

Memory stored in `~/.claude/agent-memory-local/<agent>/` (agent-scoped, not project-scoped).

> ⚠️ Distinct de la mémoire auto **native** Claude Code (`autoMemoryEnabled`, feature flag serveur, store opaque hors git). La mémoire ulk est **explicite, scoped et versionnée** — voir la carte `docs/backlog/2026-06-25-NOTE-auto-memory-vs-ulk/CARD.md`.

## `/schedule` — Scheduled Tasks
```bash
/schedule "Run vision" --cron "0 9 * * 1"            # Weekly audit
/schedule "Run 2b3 checkpoint" --cron "0 18 * * *"   # Daily checkpoint
/schedule "Run gandalf status" --trigger "context_threshold:30%"
```

## Code Review (Native) — 3 Complementary Levels
| Tool | Scope | Focus |
|------|-------|-------|
| Code Review natif | PR / diff | Bugs, regressions, security |
| vision (05) | Full codebase | Architecture, debt, tests |
| blackemperor review | Code vs spec | Completeness matrix |

## `/simplify` — Built-in Simplification
Depuis Claude Code 2.1.154, `/simplify` exécute une **review cleanup-only** (reuse · simplification · efficiency · altitude) et **applique** les correctifs (équivalent `/code-review --fix` sans la passe bug-hunting). Pour la chasse aux bugs, utiliser `/code-review` (sévérité réglable). Intégré dans vision et 2b3.

## Dynamic Workflows — Orchestration native à grande échelle (research preview)
Depuis Claude Code 2.1.154 (Opus 4.8). Claude écrit dynamiquement des scripts d'orchestration qui lancent **des dizaines à des centaines de sous-agents en parallèle** dans une même session (en arrière-plan), **vérifie ses sorties** avant de rapporter, puis converge. Cas d'usage phare : migrations à l'échelle du codebase (centaines de milliers de lignes) du kickoff au merge, avec la suite de tests existante comme barre de validation. Voir ses runs : `/workflows`.

**Disponibilité** : plans **Enterprise / Team / Max** uniquement (research preview). Pas d'activation côté ulk — c'est une capacité native du harness.

**Positionnement vs orchestrateurs ulk** :
| | Dynamic Workflows (natif) | bruce (25) / blackemperor (18) |
|---|---|---|
| Parallélisme | dizaines–centaines de sous-agents anonymes | routage vers agents ulk spécialisés (domaine, mémoire) |
| Force | travail mécanique massif (migration, refactor large) | jugement, séquencement, connaissance projet |
| Verrou | plan payant + preview | disponible partout |

Règle ulk : *Dynamic Workflows pour la masse mécanique homogène ; bruce/blackemperor pour l'arbitrage et le routage spécialisé.* Les deux se composent — un orchestrateur ulk peut déléguer une phase de migration brute à un dynamic workflow. À surveiller (backlog, pas d'intégration tant que la feature reste en preview + gated par plan).

## Artifacts — pages web live/partageables (natif, 2026-06-18)
Une session publie son travail comme **artifact** : page web *live, versionnée, partageable dans l'org* construite depuis le contexte complet de la session (outil `Artifact`). Republication = nouvelle version au même lien (historique + restauration). Cas d'usage : walkthrough de PR, dashboard, page d'incident/postmortem, findings sécurité liés à `file:line`, carte d'archi, récap « ce qui a mergé ».

**Disponibilité** : beta, orgs **Claude Team / Enterprise** ; CLI + desktop ; pages visibles dans tout navigateur. **Privé à l'auteur par défaut**, partage org explicite, jamais public. Aucun install/flag — capacité native du harness.

**Positionnement ulk** : la vérité du repo reste le Markdown versionné (`docs/audits/*.md`, `docs/backlog/*/CARD.md`) ; l'artifact est une *vue partageable par-dessus*, jamais un remplacement. Coexistence : `visual-explainer` (HTML local offline) · skill `web-artifacts-builder`/`artifact-design` (authoring du HTML) · natif (hébergé/partagé). Publier = action sortante → confirmer avant la 1ʳᵉ publication, **jamais** de secrets/tokens/hostnames internes. Agents à livrables (ed209, sargeras, 2b3, robocop, bruce, obiwan, picsou, verify, stark, strange) le **proposent** en plus du rapport. Protocole : `framework/agents/_shared/artifacts-protocol.md`.
