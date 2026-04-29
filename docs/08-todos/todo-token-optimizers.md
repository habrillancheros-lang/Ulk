---
kanban-plugin: board
project: ulk — Token Optimizers
version: "0.1.0"
updated: 2026-04-26
generated-by: shuri (manual)
spec: docs/spec-token-optimizers.md
priorities:
  P0: Critique — bloquant pour la phase
  P1: Élevée — valeur forte, intégration directe
  P2: Moyenne — à faire après P0/P1
  P3: Basse — nice to have / observation
efforts:
  XS: < 30min
  S: 1-2h
  M: 4-8h
  L: 1-2 jours
  XL: > 2 jours
prefixes:
  TOK: Token Optimizers (général)
  SPIKE: Spike d'évaluation
  INTG: Intégration / livrable
---

## Backlog

### Phase 1 — Spikes (validation des gains annoncés)

- [ ] #SPIKE-001 [P0] Spike Context Mode (2.4) — installer, intercepter `gh pr view` + 1 appel MCP GitHub, mesurer tokens avant/après sur projet ulk ; livrable : note `docs/research/spike-context-mode.md` (gain mesuré, install steps, blockers) #tokens #spike #effort-M
- [ ] #SPIKE-002 [P0] Spike Token Optimizer MCP (2.7) — wrapper sur MCP `mcp__github__list_pull_requests` ; mesurer hit rate cache sur 10 invocations agents (sargeras, godspeed) ; livrable : `docs/research/spike-mcp-cache.md` #tokens #spike #mcp #effort-M
- [ ] #SPIKE-003 [P1] Spike Token Savior (2.10) — installer, indexer `framework/packages/core/`, comparer "lire fichier entier" vs "naviguer par symbole" sur 3 tâches type ; livrable : `docs/research/spike-token-savior.md` #tokens #spike #effort-M
- [ ] #SPIKE-004 [P1] Spike Caveman Claude (2.1) — appliquer le system prompt à 2b3 (08) en mode checkpoint ; mesurer output tokens sur 5 checkpoints ; vérifier lisibilité PR comments générées #tokens #spike #effort-S
- [ ] #SPIKE-005 [P2] Spike Code Review Graph (2.3) — indexer monorepo ulk avec Tree-sitter ; mesurer tokens sargeras avant/après ; comparer avec Token Savior #tokens #spike #effort-L
- [x] #SPIKE-006 [P2] Spike RTK (2.2) vs bash wrapper — ~~comparer avec wrapper bash naïf~~ tranché 2026-04-27 : RTK adopté en base sans spike (validation mainteneur, ROI évident vs maintenance d'un wrapper interne) #tokens #spike #effort-S <!--done:2026-04-27-->
- [ ] #SPIKE-007 [P3] Bench Claude Token Optimizer (2.5) vs claude-md-improver — appliquer aux mêmes 3 CLAUDE.md ; valider décision reject ou réviser #tokens #spike #effort-S

### Phase 2 — Intégration P0

- [ ] #INTG-001 [P0] Hook Context Mode `framework/hooks-examples/context-mode.sh` — PostToolUse matcher=Bash + MCP github ; intercepte stdout > 2K tokens, stocke dans `.claude/state/context-mode.sqlite`, renvoie pointeur `[context-mode#<id>]` #tokens #hooks #effort-M
- [ ] #INTG-002 [P0] Skill `/context-mode` — `~/.claude/skills/context-mode/` : commandes `query <id>`, `list`, `purge`, `stats` ; lit la SQLite, renvoie l'output ciblé à la demande #tokens #skill #effort-M
- [ ] #INTG-003 [P0] Wrapper MCP cache `framework/tools/mcp-cache/` — proxy MCP léger (TS) avec TTL configurable par serveur, key = SHA(tool+args), store in-memory + JSON snapshot ; flag `--with-mcp-cache` dans `install.sh` #tokens #mcp #effort-L
- [ ] #INTG-004 [P0] Doc `framework/agents/_shared/token-optimizers-protocol.md` — référence canonique : matrice outils, décisions, invocations ; héritée par gandalf, killbill, context-audit #tokens #docs #effort-S
- [ ] #INTG-005 [P0] Mise à jour `gandalf` (34) — Phase 6 "Token Optimizers Health" : vérifier hooks Context Mode actif, cache MCP actif, skills installées #tokens #agent #effort-S

### Phase 3 — Intégration P1

- [ ] #INTG-006 [P1] Skill `/caveman` — `~/.claude/skills/caveman/` : system prompt opt-in style télégraphique ; invocation manuelle ou via flag agent `caveman: true` dans frontmatter #tokens #skill #effort-S
- [ ] #INTG-007 [P1] Frontmatter `caveman: true` supporté — parseur agents (`framework/packages/core`) ; quand actif, injecte le system prompt caveman au début ; tests unitaires #tokens #core #effort-M
- [ ] #INTG-008 [P1] Extension `/context-audit` ghost tokens — détecter whitespace excessif, fichiers binaires accidentels, blocks invisibles ; ajouter section "Ghost tokens" au score #tokens #skill #effort-M
- [ ] #INTG-009 [P1] Update `CLAUDE.md` projet — bloc concision étendu (heuristiques Claude Token Efficient) ; bloc identique propagé dans `framework/agents/_shared/base-rules.md` #tokens #docs #effort-S
- [ ] #INTG-010 [P1] Skill `/symbols` (Token Savior wrapper) — `~/.claude/skills/symbols/` : commandes `list <fichier>`, `view <symbole>`, `find <name>` ; backend LSP local #tokens #skill #effort-L
- [ ] #INTG-011 [P1] Hint d'invocation `/symbols` dans agents code-heavy — vision (05), sargeras (45), robocop (11), simplify ; encourager navigation symbolique avant lecture fichier #tokens #agents #effort-S

### Phase 4 — Intégration P2

- [ ] #INTG-012 [P2] MCP Code Review Graph (optionnel) — flag `--with-code-graph` ; doc d'install Tree-sitter + indexation initiale ; benchmark inclus dans la doc #tokens #mcp #effort-L
- [ ] #INTG-013 [P2] Agent `code-graph` (numéro 61) — `framework/agents/audit/code-graph.md` ; navigateur AST monorepo ; invocable par sargeras et ed209 pour audits ciblés #tokens #agent #effort-L
- [x] #INTG-014 [P2] Décision RTK — RTK retenu : ajouté à `cli-registry.json` priority `required`, doc d'install dans `install-reference.md`, agents invoquent `rtk proxy <cmd>` pour les commandes verbose ; hook PostToolUse de réécriture transparente : suivi (limites du protocole hooks Claude Code actuel) #tokens #hooks #effort-S <!--done:2026-04-27-->

### Phase 5 — Documentation & métriques

- [ ] #INTG-015 [P1] Guide `docs/guides/token-optimization.md` — recense tous les leviers ulk (les 4 règles + outils retenus + invocations) ; cible : devs ulk + utilisateurs externes #tokens #docs #effort-M
- [ ] #INTG-016 [P1] Guide `docs/guides/large-codebase.md` — option Claude Context (Zilliz) documentée comme avancée pour monorepos > 100K LOC ; non intégré au core #tokens #docs #effort-S
- [ ] #INTG-017 [P0] Baseline tokens — run `killbill api-budget` avant intégration ; capturer dans `docs/reports/token-baseline-2026-04.md` #tokens #metrics #effort-XS
- [ ] #INTG-018 [P1] Mesure post-intégration — re-run `killbill api-budget` après Phase 2 et après Phase 3 ; mettre à jour `docs/reports/token-progress.md` #tokens #metrics #effort-XS
- [ ] #INTG-019 [P2] Section spec principale — ajouter référence à `spec-token-optimizers.md` dans `docs/spec.md` § Phase 4 (Maturité & Stabilité) #tokens #docs #effort-XS

### Décisions ouvertes (à trancher avant Phase 1)

- [ ] #TOK-001 [P0] Décision : Token Savior **vs** Code Review Graph — un seul agent ou complémentaires ? Décider après SPIKE-003 et SPIKE-005 #tokens #decision #effort-XS
- [ ] #TOK-002 [P0] Décision : TTL par défaut cache MCP — suggestion 5 min lecture, 0 écriture ; valider sur SPIKE-002 #tokens #decision #effort-XS
- [ ] #TOK-003 [P1] Décision : Caveman mode — invocation par flag frontmatter, skill globale, ou les deux ? #tokens #decision #effort-XS
- [x] #TOK-004 [P2] Décision : Spike RTK — caduc, RTK adopté en base le 2026-04-27 sans spike préalable (validation mainteneur) #tokens #decision #effort-XS <!--done:2026-04-27-->
- [ ] #TOK-005 [P2] Décision : politique licences — exclure AGPL ; documenter dans `framework/agents/_shared/token-optimizers-protocol.md` #tokens #decision #effort-XS

## Todo

## In Progress

## Done

- [x] #SPIKE-006 [P2] Spike RTK vs bash wrapper — RTK adopté sans spike (mainteneur) <!--done:2026-04-27-->
- [x] #INTG-014 [P2] Décision RTK — adopté en base : `cli-registry.json` priority `required` + `rtk proxy <cmd>` <!--done:2026-04-27-->
- [x] #TOK-004 [P2] Décision Spike RTK — caduc <!--done:2026-04-27-->
