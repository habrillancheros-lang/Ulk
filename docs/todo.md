---
kanban-plugin: board
project: ulk — AI Development Toolkit
version: "3.0.1"
updated: 2026-04-09
enriched: 2026-04-03
generated-by: shuri (mode=todo)
spec: docs/spec.md
---

## Backlog

- [ ] #ULK-048 [P2] Intégrer addyosmani/agent-skills — flag `./install.sh --with-addy-skills` (pattern community-skills existant, pas de vendoring), cartographie des 19 skills vs agents ulk via subagent Explore (table skill→agent→gap) dans `docs/analysis/addyosmani-skills-eval-2026-04.md`. Pillage ciblé en 3 PR indépendantes : (1) importer `references/` checklists (testing/security/perf/a11y) dans `agents/_shared/checklists/` pour Sargeras (45) + `15-frontend/`, (2) adopter grille 6-phases Define→Plan→Build→Verify→Review→Ship dans `site/` + champ `phase:` frontmatter agents (converge avec ULK-044 Registry), (3) enrichir skill natif `simplify` avec heuristiques Addy (dead code / over-abstraction / premature optim). Licence MIT, créditer Addy Osmani dans `site/credits.md`. NE PAS remplacer Bruce/Monoboard/Knowledge Vault Loop. NE PAS adopter ses slashs comme entrée principale. Branche: `claude/addyosmani-skills-integration` #skills #integration #effort-M
- [ ] #ULK-047 [P2] Intégrer kepano/obsidian-skills — flag `./install.sh --with-obsidian-skills` (pattern community-skills existant), ship `obsidian-markdown` + `defuddle` par défaut, refactor agent 39 (obsidian-vault) pour déléguer formatting wiki/frontmatter aux skills kepano, brancher `defuddle` dans shuri (01) et strange (16), PoC `obsidian-bases` gated derrière flag pour lovecraft (47) memory loop, guide `docs/guides/obsidian-skills-integration.md`. NE PAS remplacer Monoboard Kanban (phase 2 ultérieure). Licence MIT, créditer kepano dans site/. Branche: `claude/review-obsidian-skills-G5TQY` #skills #obsidian #integration #effort-L
- [ ] #ULK-046 [P3] Monoboard event-driven — hooks PostToolUse + tools/monoboard-watcher.js + .events.jsonl + règles webhook (CI/VPS). Inspiré agenthub event-bus, zero broker (filesystem only) #hooks #experimental #effort-L
- [ ] #ULK-045 [P2] Boilerplate audit `_shared/` — détecter n-grams dupliqués ≥10 lignes/≥3 agents, extraire memory-protocol/todo-board-protocol/git-safety/sub-agent-handoff, convention `extends:` dans frontmatter. Inspiré agenthub (380→29 lignes) #refactor #agents #effort-M

## Todo

- [ ] #ULK-044 [P1] Agent Registry auto-généré — frontmatter étendu (triggers/inputs/outputs/phase/stack/cost), `cheatheet/generate-registry.js` → `agents/registry.json` + `registry.md`, discovery protocol LLM-based dans `_shared/discovery-protocol.md`, refonte Bruce (1252 → ~400 lignes). Inspiré agenthub auto-discovery #agents #bruce #effort-L
- [ ] #ULK-041 [P3] Bridge JS↔Swift finalisé — schemas + implémentation #native #effort-XXL

## In Progress


## Blocked

- [ ] #ULK-042 [P3] Nested Agent Teams — bloqué sur limitation Claude Code (teammates cannot spawn teammates) #experimental #effort-L
- [ ] #ULK-041b [P3] App macOS SwiftUI (34 fichiers Swift) — bloqué sur bridge JS↔Swift (ULK-041) #native #effort-XXL

## Done

- [x] #ULK-043 [P3] Dashboard local status-board v2 — section AGENTS, @ulk/sdk integration #packages #effort-XL <!--done:2026-04-04-->
- [x] #ULK-040 [P3] SDK agents custom compatibles ulk #sdk #effort-XL <!--done:2026-04-03-->
- [x] #ULK-030 [P2] CLI registry v2 — 28 outils, noms agents alignés, +bundletool +pngquant <!--done:2026-04-03-->
- [x] #ULK-029 [P2] ulk.png sur site GitHub Pages — auto via raw.githubusercontent.com <!--done:2026-04-03-->
- [x] #ULK-028 [P2] Blueprint Legacy Revival — agents/blueprints/legacy-revival.md <!--done:2026-04-03-->
- [x] #ULK-027 [P2] Blueprint Mobile — agents/blueprints/mobile.md <!--done:2026-04-03-->
- [x] #ULK-026 [P2] Blueprint SaaS — agents/blueprints/saas.md <!--done:2026-04-03-->
- [x] #ULK-022 [P2] Compléter couverture de tests (>80% sur packages/core) #tests #effort-M <!--done:2026-04-03-->
- [x] #ULK-021 [P2] Finaliser packages/status-board — dashboard local de suivi projet #packages #effort-XL <!--done:2026-04-03-->
- [x] #ULK-023 [P2] Bundle Frontend — agents/bundles/frontend.md <!--done:2026-04-03-->
- [x] #ULK-024 [P2] Bundle Backend — agents/bundles/backend.md <!--done:2026-04-03-->
- [x] #ULK-025 [P2] Bundle Mobile — agents/bundles/mobile.md <!--done:2026-04-03-->
- [x] #ULK-014 [P1] Traiter update-ulk.md — intégré dans docs/analysis/update-ulk-2026-04.md <!--done:2026-04-03-->
- [x] #ULK-011 [P1] Finaliser packages/core — TypeScript parser, types, GitHub client #packages #effort-L <!--done:2026-04-03-->
- [x] #ULK-D01 [P0] Créer docs/spec.md v3.0.1 via Shuri #docs
- [x] #ULK-D02 [P0] Ajouter agent Rodin (46) — interlocuteur socratique #agents
- [x] #ULK-D03 [P0] Ajouter agent Sargeras (45) — audit omniscient 10 axes #agents
- [x] #ULK-002 [P0] Générer docs/todo.md Monoboard Kanban depuis docs/spec.md <!--done:2026-04-03-->
- [x] #ULK-001 [P0] Merger fix/update-agent-invocation-paths → main — commit 97e0947 <!--done:2026-04-03-->
- [x] #ULK-000 [P0] Stabiliser branche fix/update-agent-invocation-paths <!--done:2026-04-03-->
- [x] #ULK-D04 [P1] Fix chemins invocation agents /ulk:agents:* → /ulk:* #agents
- [x] #ULK-D05 [P1] Installer agents au niveau root (suppression field skills) #agents
- [x] #ULK-D06 [P2] Registre CLI v1 — 33 outils référencés #tools
- [x] #ULK-D07 [P2] 12+ skills CLI custom installés (ulk-*/) #skills
- [x] #ULK-D08 [P2] 7 subagents persistants .claude/agents/ avec memory: local #agents
- [x] #ULK-D09 [P2] Protocoles partagés — 8 fichiers _shared/ #agents
- [x] #ULK-D10 [P2] Site GitHub Pages avec référence des commandes #site
- [x] #ULK-D11 [P3] Générateur de documentation cheatheet/ (Node.js, zéro dépendance) #docs
- [x] #ULK-D12 [P3] Agent Obsidian-vault (39) — docs → vault Obsidian #agents
- [x] #ULK-013 [P1] Vérifier cohérence numérotation agents — trous documentés, prochain: 47 <!--done:2026-04-03-->
- [x] #ULK-013b [P1] Corriger cohérence agents — bruce refondé (13 refs obsolètes), trous corrigés (12≠gap), collision 11 documentée <!--done:2026-04-03-->
- [x] #ULK-012 [P1] Documenter conventions agents-authoring.md — frontmatter, modèles, mémoire <!--done:2026-04-03-->
- [x] #ULK-010 [P1] Réduire CLAUDE.md (222 → 68 lignes) via claude-md-optimizer <!--done:2026-04-03-->
- [x] #ULK-020 [P2] Compresser ulk.png (748K → 179K) via pngquant <!--done:2026-04-03-->

%% kanban:settings
{
  "kanban-plugin": "board",
  "monoboard-background-gradient": "retroFuture"
}
%%
