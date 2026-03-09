# Audit de pertinence des agents ulk vs Claude Code natif

**Date** : 9 mars 2026
**Contexte** : Claude Code v2.1.x — incluant `/simplify`, `/batch`, `/debug`, subagents natifs, Agent Teams, skills system, `/review`, `/security-review`, Plan mode, et output styles (`/output-style learning`).

---

## Résumé exécutif

Sur les ~40 agents ulk analysés, **11 ont un chevauchement significatif** avec des fonctionnalités désormais natives dans Claude Code. 6 d'entre eux sont potentiellement **redondants**, 5 sont **partiellement redondants** (ajoutent de la valeur au-delà du natif). Les ~29 agents restants restent **pertinents** car ils couvrent des cas métier ou des workflows spécifiques que Claude Code natif n'adresse pas.

---

## Légende

| Statut | Signification |
|--------|--------------|
| 🔴 REDONDANT | La fonctionnalité native Claude Code couvre ≥80% du cas d'usage |
| 🟡 PARTIEL | Chevauchement significatif mais l'agent ajoute une valeur différenciante |
| 🟢 PERTINENT | Pas d'équivalent natif, l'agent reste indispensable |

---

## Analyse détaillée

### 🔴 Agents potentiellement REDONDANTS

#### 1. `17-code-simplifier` → remplacé par `/simplify`

Le bundled skill `/simplify` natif fait exactement la même chose : il lance 3 subagents parallèles (code reuse, quality, efficiency) sur les fichiers récemment modifiés et applique les correctifs. Il supporte même un argument optionnel pour focaliser l'analyse.

**Recommandation** : Supprimer ou convertir en wrapper qui appelle `/simplify` avec des paramètres spécifiques au projet.

#### 2. `34-gandalf` (context guardian) → remplacé par `/context` + `/compact` + auto-compaction

Claude Code gère désormais nativement : visualisation du contexte (`/context`), compaction automatique à ~95% (configurable via `CLAUDE_AUTOCOMPACT_PCT_OVERRIDE`), et task list persistante (`Ctrl+T`). La règle des 50% que Gandalf enforce est maintenant documentée dans les bonnes pratiques Claude Code.

**Recommandation** : Supprimer. Les pratiques peuvent être documentées dans CLAUDE.md directement.

#### 3. `09-context-generator` (llm.txt) → remplacé par `/init` + CLAUDE.md + auto-memory

Le système de mémoire automatique de Claude Code (février 2026) crée et met à jour CLAUDE.md automatiquement. `/init` génère un fichier de démarrage. Le concept de llm.txt est obsolète au profit de CLAUDE.md, ce que le CLAUDE.md du projet reconnaît déjà.

**Recommandation** : Supprimer (déjà marqué "deprecated" dans le CLAUDE.md).

#### 4. `38-sensei` (mode apprentissage) → remplacé par `/output-style learning`

Le output style "Learning" natif fait exactement ça : il pause l'exécution pour demander à l'utilisateur d'écrire du code comme exercice pratique. Le style "Explanatory" ajoute des explications éducatives. Sensei apporte les diagrammes ASCII/HTML en plus, mais c'est un différenciateur marginal.

**Recommandation** : Supprimer ou réduire à un skill léger centré uniquement sur la génération de visualisations.

#### 5. `05-code-auditor` → largement couvert par `/simplify` + `/security-review`

`/simplify` couvre la qualité de code, `/security-review` analyse les vulnérabilités sur le diff courant. Ensemble, ils couvrent la majorité de ce que code-auditor fait.

**Recommandation** : Conserver uniquement si l'agent couvre des aspects spécifiques (architecture, dette technique) au-delà du code review standard. Sinon, supprimer.

#### 6. `03-sync-local` (synchronise CLAUDE.md/README/spec) → remplacé par auto-memory

L'auto-memory met à jour CLAUDE.md automatiquement. La synchronisation README/spec reste pertinente, mais c'est un cas simple qu'un hook `Stop` ou `PostToolUse` pourrait gérer.

**Recommandation** : Remplacer par un hook Claude Code natif.

#### ~~7. `08-2b3` (checkpoint fin de session)~~ → RECLASSÉ 🟢 PERTINENT

Analyse initiale trop hâtive. 2b3 enchaîne **5 phases agentiques complètes** (vérification code avec typecheck/lint/tests/scan secrets, documentation incrémentale vs diff, mise à jour todo.md avec croisement diff/tâches, simplification légère avec rollback, commit conventionnel avec staging intelligent). Un hook `Stop` ne peut exécuter qu'un script shell sans jugement LLM — il ne peut pas comparer un diff avec un todo.md ni décider quelles sections de docs mettre à jour. Seule la Phase 4 (simplification) chevauche `/simplify` natif.

**Recommandation** : Conserver tel quel. Envisager d'appeler `/simplify` depuis la Phase 4 au lieu du code custom.

---

### 🟡 Agents PARTIELLEMENT redondants (valeur ajoutée résiduelle)

#### 8. `11-robocop` (detective & fixer) → chevauchement avec `/debug` natif

`/debug` lit les logs de session et diagnostique les problèmes. Cependant, Robocop va plus loin : il lit les GitHub Issues, marque les tâches en cours dans todo.md, crée des cartes Kanban après fix, et fonctionne sur tous types d'erreurs (pas seulement les erreurs de session Claude Code).

**Recommandation** : Conserver, mais retirer la partie "debug de session Claude Code" qui est maintenant native. Recentrer sur l'intégration GitHub Issues → todo.md.

#### 9. `18-blackemperor` mode=review → chevauchement avec `/review` natif

`/review` native fait un code review de PR (qualité, correctness, sécurité, test coverage). Mais Blackemperor mode=review fait un review de **complétude vs spec/prompt**, ce qui est différent — il vérifie qu'on a bien implémenté tout ce qui était demandé.

**Recommandation** : Conserver le mode=review (complétude). Supprimer ou simplifier les aspects code review pur qui sont maintenant dans `/review`.

#### 10. `06-a11y-auditor` et `07-perf-auditor` → partiellement couverts par subagents natifs

Claude Code permet de créer des subagents spécialisés avec la même logique. Cependant, les agents ulk embarquent des checklists WCAG 2.1/2.2 très détaillées et des scripts Lighthouse/bundle-analysis spécifiques qui ne sont pas dans Claude Code natif.

**Recommandation** : Conserver comme skills avec supporting files (checklists). Migrer du format agent markdown vers le format SKILL.md natif.

#### 11. `32-seo-auditor` → pas d'équivalent natif mais proche d'un subagent custom

Aucun bundled skill SEO n'existe. Cependant, la logique pourrait être implémentée comme un subagent natif `.claude/agents/seo-auditor.md` avec le même frontmatter.

**Recommandation** : Migrer vers le format subagent natif (`.claude/agents/`).

#### 12. `35-project-decomposer` → chevauchement avec Plan mode + `/batch`

Plan mode fait de la planification, `/batch` décompose un changement en unités parallèles. Mais project-decomposer génère des prompts Claude Code stockés dans docs/prompt/, ce qui est un workflow différent (persistent, réutilisable).

**Recommandation** : Conserver, mais documenter la complémentarité avec `/batch`.

---

### 🟢 Agents qui restent PERTINENTS (pas d'équivalent natif)

| Agent | Raison de la pertinence |
|-------|------------------------|
| `00-godspeed` | Diagnostic structuré avec détection de stack et rapport → pas d'équivalent natif |
| `01-spec-writer` | Génération de spec.md structurée → pas de bundled skill |
| `02-todo-generator` | Format Monoboard Kanban spécifique → pas d'équivalent |
| `04-task-runner` | Exécution séquentielle de tâches depuis todo.md → workflow custom |
| `08-2b3` | Pipeline 5 phases agentique (verify→docs→todo→simplify→commit) → aucun équivalent natif |
| `13-documentalist` | Gestion /docs (organisation, frontmatter) → pas d'équivalent |
| `21-notion-importer` | Import Notion récursif → requiert MCP Notion spécifique |
| `24-brigitte` | Sync bidirectionnel Notion/Linear → intégration custom |
| `25-bruce` | Orchestrateur principal avec routing intelligent → architecture custom |
| `26-picsou` | Estimation coûts hébergement → pas d'équivalent |
| `27-steve` | API design + SwiftUI generation → niche technique |
| `31-ranma` | Plan de migration technologique → pas d'équivalent |
| `33-kanban-converter` | Conversion format todo → Monoboard → workflow custom |
| `36-marketing-maestro` | CRO et marketing pour sites vitrines → pas d'équivalent |
| `37-beetlejuice` | Markdown → Notion enrichi → workflow custom |
| `39-obsidian-vault` | Génération vault Obsidian → pas d'équivalent |
| `40-astride` | Tone & personnalité (humour) → unique |
| **15-frontend/*** | Les 7 agents frontend (brique, QA, visual, backoffice, SVG, pencil, shadcn-migrator) → spécialisations très pointues sans équivalent |
| **10-analyze/*** | Les 5 analyseurs de stack → spécialisations techniques profondes |
| **11-deploy/*** | Les 5 agents de déploiement → orchestration spécifique par provider |
| **12-test/*** | Tests E2E et unitaires avec config CI → plus spécifique que natif |
| **agents-vps/*** | Les 17 agents VPS → domaine ops/infra sans équivalent |

---

## Recommandations de migration

### Priorité 1 — Supprimer (effort minimal, valeur immédiate)

1. **Supprimer `17-code-simplifier`** — `/simplify` natif est strictement supérieur
2. **Supprimer `34-gandalf`** — les bonnes pratiques sont documentables dans CLAUDE.md
3. **Supprimer `09-context-generator`** — déjà deprecated, auto-memory le remplace
4. **Supprimer `38-sensei`** — `/output-style learning` couvre le cas principal

### Priorité 2 — Convertir en format natif (effort moyen)

5. **Convertir `03-sync-local` en hook `PostToolUse`** — se déclenche automatiquement après les éditions
6. **Migrer les agents pertinents vers `.claude/agents/`** — le format subagent natif supporte tout ce dont les agents ulk ont besoin (frontmatter YAML, tools, model, hooks, memory, skills)

### Priorité 3 — Enrichir les agents restants avec les features natives

8. **Ajouter `context: fork` aux agents read-only** (godspeed, spec-writer, analyzers) pour les isoler du contexte principal
9. **Ajouter `memory: project`** aux agents qui accumulent du savoir (code-auditor, task-runner)
10. **Utiliser `skills` dans les subagents** pour précharger les checklists (a11y, perf, frontend QA)
11. **Ajouter des hooks `PreToolUse`** pour valider les commandes dans les agents VPS (sécurité)

### Priorité 4 — Moderniser l'architecture

12. **Migrer de `.claude/commands/` vers `.claude/skills/`** — le système de skills est le successeur officiel des custom commands (les commands continuent de fonctionner mais skills ajoute supporting files, invocation control, subagent execution)
13. **Utiliser `/batch` dans blackemperor** mode=audit pour paralléliser les audits via git worktrees isolés
14. **Adopter les bundled skills comme dépendances** — par exemple, blackemperor mode=ship pourrait invoquer `/simplify` puis `/security-review` comme étapes de son pipeline

---

## Matrice de compatibilité format

| Feature ulk actuel | Équivalent natif Claude Code | Migration |
|--------------------|-----------------------------|-----------|
| Frontmatter `tools:` | Frontmatter `tools:` dans `.claude/agents/` | ✅ Compatible |
| Frontmatter `model:` | Frontmatter `model:` | ✅ Compatible |
| Frontmatter `description:` | Frontmatter `description:` | ✅ Compatible |
| Instructions markdown | Body markdown du subagent | ✅ Compatible |
| `AskUserQuestionTool` | Supporté dans subagents foreground | ✅ Compatible |
| Orchestration (bruce) | Subagent avec `Agent(type1, type2)` dans tools | ✅ Compatible |
| Pattern detection (stack) | Via instructions dans le body | ✅ Compatible |
| Supporting files (checklists) | `SKILL.md` + fichiers annexes | 🔄 À migrer |
| Installation globale (`install.sh`) | `~/.claude/agents/` ou `~/.claude/skills/` | 🔄 À simplifier |
| Agent Teams coordination | Agent Teams natif (experimental) | ✅ Compatible |

---

## Conclusion

Le projet ulk a été construit avant que Claude Code ne propose beaucoup de ces fonctionnalités nativement. Environ **15% des agents sont maintenant redondants** (6/40), **12% sont partiellement redondants** (5/40), et **73% restent pleinement pertinents** (29/40).

La migration la plus impactante est de passer du format custom commands (`.claude/commands/`) vers le format natif skills/agents (`.claude/skills/` et `.claude/agents/`), ce qui permettrait de profiter des supporting files, du contrôle d'invocation, de l'exécution en subagent, et de la distribution via plugins.

Les agents les plus à risque de devenir redondants dans les prochains mois sont ceux liés au **code review** et au **debugging**, car Claude Code continue d'enrichir `/review`, `/simplify`, `/debug` et `/security-review`.
