---
paths:
  - "framework/agents/**/*.md"
  - "framework/commands/**/*.md"
  - ".claude/agents/*.md"
---

# Agent Authoring Rules

## Frontmatter obligatoire

```yaml
---
name: agent-name                    # Identifiant court (pas d'espaces)
type: custom-command                # Toujours custom-command pour les agents/
description: <Verbe> <quoi> — <détails>. Use for '<trigger1>' / '<trigger2>'. Not for <exclusion>.
tools: Read, Glob, Grep, Bash, Write, Task, AskUserQuestionTool
model: opus                         # opus = orchestrateurs/analyse complexe, sonnet = tâches focalisées
effort: xhigh                       # optionnel — override le niveau d'effort de la session (voir model-policy.md)
phase: review                       # define | plan | build | verify | review | ship | orchestrator
invocation: /ulk:name or "name" or "trigger phrase"
---
```

### Critères de qualité de la description (cible ≥ 7/10)

La `description:` est le **seul signal** d'auto-routing de Claude Code.
Référence complète : `_shared/discovery-protocol.md` § *Critères ULK-FDESC*.

| Critère | Règle | Pts |
|---------|-------|-----|
| Verbe d'action au début | `Use`, `Fix`, `Audit`, `Generate`, `Review`, `Check`, `Run`, `Scan`, `Build`, `Deploy`, `Sync`, `Monitor`, `Extract`, `Migrate`, `Create`, `Verify`, `Plan`… | 0–2 |
| Mots-clés déclencheurs | ≥ 5 mots significatifs distincts couvrant les use cases | 0–2 |
| Synonymes ` / ` ou ` OR ` | Au moins un séparateur entre termes équivalents | 0–1 |
| Exclusions "Not for …" | Redirige vers l'agent alternatif approprié | 0–1 |
| Longueur 80–200 chars | Hors plage = 0pt ; 50–79 ou 201–350 = 1pt | 0–2 |
| Responsabilité unique | ≤ 2 conjonctions, ≤ 2 verbes secondaires | 0–2 |

**Vérifier** : `python3 framework/tools/description-audit.py` → score dans `docs/audits/agent-descriptions-<ts>.md`

**Champs optionnels :**
- `effort: xhigh|low` — override le niveau d'effort de la session pour ce sous-agent. Règle ulk : `xhigh` sur tous les agents `model: opus`, `low` sur les agents `model: haiku`. Absent = défaut du modèle (`high` pour sonnet **et** opus 4.8 — `xhigh` sur opus est donc une surcharge délibérée, voir `_shared/model-policy.md`). Ne pas utiliser `max` (session-only, prone to overthinking).
- `durability: amplifier|compensatory|mixed` — classe de durabilité face à l'amélioration du modèle (voir `_shared/model-policy.md` § Durabilité). `amplifier` = gagne de la valeur quand le modèle progresse ; `compensatory` = contourne une limite actuelle, dette transitoire ; `mixed` = les deux. Agrégé dans `registry.json`.
- `sunset_when: "<condition>"` — **obligatoire si `durability: compensatory`** : la condition d'invalidation qui rend l'agent inutile (ex : `"Opus ≥ 5 compresse nativement la sortie"`). Sans elle, la dette entre non-tracée → un nouvel agent compensateur ne doit PAS être mergé sans `sunset_when`. Vérifié par le kata `2026-06-05-kata-agent-durability-audit`.
- `memory: local` — uniquement pour les subagents `.claude/agents/` (persistent memory)
- `isolation: worktree` — si l'agent doit travailler en worktree isolé (CC 2.1.49+). Bénéfices : contexte propre, pas de pollution main thread, branche dédiée pour review. **Piège** : les rapports écrits en chemin relatif disparaissent à la cleanup du worktree → toujours résoudre `MAIN_REPO=$(cd "$(git rev-parse --git-common-dir)/.." && pwd)` et écrire en absolu. Voir `_shared/worktree-protocol.md`. Agents concernés : vision (05), sargeras (45), ed209 (52), robocop (11)
- `extends:` — liste des fichiers `_shared/` dont l'agent hérite (convention documentaire, voir ci-dessous)
- `refuses:` — liste de patterns `outil:glob` interdits, enforced par le hook PreToolUse `--with-refusal-scope` (ULK-241). Ex : `refuses: ["bash:git push --force*", "edit:.env*"]`. Voir `_shared/refusal-scope-protocol.md`.
- `refuses_mode: log|warn|strict` — surcharge locale du mode global (`.ulk/config.json`). `off` désactive l'enforcement pour cet agent.
- `permissions: read-only | scoped-write | full` — périmètre d'écriture allowlist (ULK-242). Évalué après `refuses:` dans le même hook. `read-only` bloque tout Edit/Write/MultiEdit ; `scoped-write` restreint aux chemins listés dans `permissions_scope:` ; `full` = pas de restriction (défaut implicite). Voir `_shared/permissions-protocol.md`.
- `permissions_scope:` — liste de globs Unix (requis si `permissions: scoped-write`). Ex : `["docs/**", "CLAUDE.md"]`. Appliqué sur le `file_path` de l'outil.

## Convention `extends:` (documentaire)

Le champ `extends:` dans le frontmatter documente de quels fichiers `_shared/` l'agent hérite ses règles et protocoles. Il est **purement documentaire** — Claude Code ne le traite pas nativement, mais il permet :

1. **Lisibilité** : savoir rapidement quels protocoles un agent applique
2. **Audit** : détecter les agents qui n'importent pas `_shared/base-rules.md` alors qu'ils le devraient
3. **Outillage futur** : le générateur de registre peut créer une carte de dépendances

```yaml
---
name: my-agent
extends:
  - _shared/base-rules.md           # Règles communes, formats, scoring (inclut hygiène contexte)
  - _shared/context-hygiene-protocol.md  # 4 règles obligatoires (orchestrateurs/session)
  - _shared/update-protocol.md      # Mises à jour incrémentales spec/todo
  - _shared/stack-detection.md      # Détection de stack (si applicable)
  - _shared/context-protocol.md     # Passage de contexte inter-agents (orchestrateurs)
  - _shared/cli-tools-protocol.md   # Priorité CLI > MCP (agents avec outils externes)
  - _shared/auditor-base.md         # Template de rapport d'audit (agents d'audit)
---
```

**Quand utiliser quoi :**

| `_shared/` file | Agents concernés |
|----------------|-----------------|
| `base-rules.md` | Tous les agents (référence implicitement `context-hygiene-protocol.md` et `pacing-protocol.md`) |
| `context-hygiene-protocol.md` | Orchestrateurs, agents session, audit (déclarer explicitement) |
| `pacing-protocol.md` | Orchestrateurs et agents session/interaction longue (bruce, task-runner, 2b3, gandalf) — respecter l'énergie de l'utilisateur (anti boom-bust, points d'arrêt, signal `pacing:`) |
| `update-protocol.md` | Agents qui modifient spec.md/todo.md |
| `stack-detection.md` | Agents qui analysent des projets |
| `context-protocol.md` | Orchestrateurs et sous-agents recevant un contexte |
| `cli-tools-protocol.md` | Agents avec outils CLI/MCP externes |
| `auditor-base.md` | Agents qui produisent des rapports d'audit scorés |
| `agent-teams.md` | Orchestrateurs supportant Agent Teams |
| `memory-protocol.md` | Agents avec mémoire persistante |
| `simplify-principles.md` | Agents avec mode simplification |
| `obsidian-doc-protocol.md` | Agents qui touchent `docs/spec*`, `docs/todo.md`, `docs/_memory/**` (Shuri 01, Task Runner 04, Bruce 25, 2b3 08, Lovecraft 47, Godspeed 00, …) — format Obsidian + CLIs `notesmd-cli` / `curl.md` / `defuddle` / `pandoc` |
| `curl-md-protocol.md` | Agents qui consultent / extraient une URL (Strange 16, Shuri 01, Obi-Wan 61, Tony 50, Stark 58, Agathe 60, Jean-Claude 63, …) — `curl.md` est le premier réflexe ; remplace `WebFetch` et `defuddle parse <url>` |
| `faru-protocol.md` | Agents qui gèrent specs/tasks en mode faru (Shuri 01, Task Runner 04, 2b3 08) — détection `DOC_MODE`, branches `docs/backlog/` vs `docs/todo.md` |

## Phase (champ obligatoire)

Indique dans quelle phase du cycle de développement l'agent opère. Référence : `agents/_shared/phase-grid.md`.

| Phase | Usage |
|-------|-------|
| `define` | Ideation, spec, cadrage (tony, benjamin, shuri mode=spec) |
| `plan` | Décomposition, roadmap (shuri mode=todo, bruce Phase 2) |
| `build` | Implémentation, génération (task-runner, brique, happy, isaac, andreide) |
| `verify` | Tests, validation visuelle (test-unit, test-e2e, visual-auditor) |
| `review` | Audits, qualité, diagnostic (sargeras, vision, godspeed, a11y/perf/seo) |
| `ship` | Déploiement, communication, checkpoint (2b3, deploy-*, brigitte) |
| `orchestrator` | Multi-phase (bruce, blackemperor, lovecraft, frontend-orchestrateur) |

**Multi-phase** : `phase: define, plan` (max 3, première = primaire). Au-delà → `orchestrator`.

## Conventions

- **Golden test obligatoire** : à la création de tout nouvel agent, créer
  `framework/tests/agents/<name>.golden.md`. Ce fichier définit les invariants
  structurels (frontmatter attendu, sections requises, patterns clés, patterns
  interdits). Sans golden test, une régression silencieuse peut supprimer une
  section critique lors d'un refactor. Voir `framework/tests/agents/bruce.golden.md`
  comme référence de format.

- **Accélérateur d'authoring de skills** : [getskillify.dev](https://getskillify.dev) — outil browser statique (Jina AI, aucun backend) qui génère un `SKILL.md` complet (frontmatter + patterns + pitfalls) depuis une URL. Utile pour bootstrapper une nouvelle skill communautaire. Verdict ulk : **ADOPT-CONDITIONAL** — outil manuel complémentaire, pas de CLI, pas d'intégration install.sh. À utiliser comme point de départ, puis adapter au format ulk (`framework/community-skills/`).

- **Garde-fou CLAUDE.md** : un nouvel agent s'enregistre dans `registry.json` via `generate-registry.cjs`. **Ne JAMAIS ajouter de description d'agent en prose dans CLAUDE.md** — l'index racine est borné aux agents pivots (≤ 20 lignes) et se régénère depuis `registry.md`. Tout ajout dans CLAUDE.md fait grossir le contexte de toutes les sessions.

- **Numérotation** : séquence `agents/NN-nom.md`. **Plage v7+ : 80–99** (premier libre = 81 ; 80 = vinci). Les IDs 77–79 sont un buffer non alloué.
  Trous historiques (ne pas réutiliser) : 07, 09, 10, 12-15, 19-20, 22-23, 26, 28-33, 35-39, 42-44, 46, 51, 55, 63, 70. Voir `_shared/numbering-policy.md` pour la justification complète.
  > ⚠️ **Ne jamais attribuer un numéro manuellement** — `generate-registry.cjs` détecte les collisions et échoue en exit(1). Le golden test `agents-golden.test.mjs` valide l'unicité des IDs globaux en CI (CONSOLIDATION-2).
- **Sous-dossiers collections** (préfixes de groupe, namespace distinct des fichiers racine) :
  `agents/analyze/` (analyseurs stack), `agents/deploy/` (déploiement),
  `agents/test/` (tests), `agents/frontend/` (frontend)
  > ⚠️ robocop (11) est maintenant dans `agents/session/11-robocop.md` — plus de collision avec deploy/.

- **Politique `specials/`** (ULK-072) : dossier de quarantaine pour les agents sans catégorie évidente.
  Un agent peut entrer dans `specials/` mais **ne doit pas y rester plus de 2 versions**.
  À chaque ajout d'agent ou revue de sprint :
  1. L'agent appartient-il à une catégorie existante ? → déplacer immédiatement
  2. Plusieurs agents `specials/` partagent-ils un thème ? → créer la catégorie
  3. L'agent reste vraiment unique ? → le laisser, mais le noter dans le backlog
  Catégories actuelles : `docs/` · `audit/` · `session/` · `mobile/` · `sync/` · `orchestrators/` · `frontend/` · `analyze/` · `deploy/` · `test/` · `vps/` · `routines/` · `specials/` (quarantaine)

- **Phases** : annoncer clairement ("Phase 1 : Exploration", "Phase 2 : Questions", etc.)
- **Ne jamais générer** de contenu sans collecte d'information suffisante
- **Pattern detection** (Swift, Nuxt, Next.js, SPIP…) doit driver le comportement
- **AskUserQuestionTool** pour la collecte interactive

## Modèle à choisir

Référence complète : `agents/_shared/model-policy.md`

| `model: opus` | `model: sonnet` |
|---------------|----------------|
| Orchestrateurs (bruce, blackemperor, lovecraft) | Tâches focalisées (2b3, godspeed) |
| Analyse complexe multi-fichiers (strange, agamotto) | Checkpoint, diagnostic rapide |
| Génération de specs/architectures (tony, happy) | Lint, type-check, commit |

Ne jamais hardcoder de version de modèle — utiliser uniquement les alias `opus` / `sonnet`.

**`model: fable`** (Claude Fable 5, tier au-dessus d'opus, 2× prix) : **pas d'attribution frontmatter par défaut** — usage session-only via `/model fable`. Toute attribution frontmatter exige une justification mesurée coût/gain dans `_shared/model-policy.md` § fable.

## Agents avec mémoire persistante (`.claude/agents/`)

9 agents utilisent `memory: local` — état inter-sessions dans `~/.claude/agent-memory-local/<agent>/` :

| Agent | Clé mémoire | Persiste |
|-------|-------------|---------|
| **bruce** | `bruce_project_state` | État projet, stack, dernière/prochaine tâche, préférences |
| **godspeed** | `godspeed_cache` | Cache diagnostic (expire au prochain commit) |
| **gandalf** | `gandalf_last_check` | Contexte %, alertes, zone, recommandations |
| **task-runner** | `taskrunner_metrics` | Vélocité, ajustements catégorie, blocages récurrents |
| **2b3** | `checkpoint_patterns` | Issues récurrentes, taux succès simplification |
| **isaac** | `isaac_project_state` | Décisions API, plateformes cibles, signing, phases |
| **alex** | `alex_user_preferences` + `alex_project_history` | Préférences musitech, sources fiables, historique projets conseillés |
| **tony** | `tony_user_preferences` + `tony_project_history` | Stacks préférées, tech évitées, niveau d'expérience, historique projets conseillés |
| **agathe** | `agathe_user_aesthetic` + `agathe_project_history` | Goût DA, état design system, historique projets |

## Protocoles partagés (`agents/_shared/`)

- `base-rules.md` — conventions de base, formats, scoring (référence l'hygiène de contexte)
- `context-hygiene-protocol.md` — **4 règles obligatoires** : `/rewind`, `/clear`, sub-agents, `/compact` proactif
- `pacing-protocol.md` — **pacing (rythme énergétique)** : respecter l'énergie de l'utilisateur (5 règles, anti boom-bust, signal `pacing:`) — pendant humain de l'hygiène de contexte
- `update-protocol.md` — mises à jour incrémentales (jamais de réécriture complète)
- `context-protocol.md` — passage de contexte inter-agents (économise 3-10K tokens)
- `agent-teams.md` — coordination parallèle
- `cli-tools-protocol.md` — priorité CLI > MCP (mentionne notesmd-cli, curl.md, defuddle, pandoc)
- `curl-md-protocol.md` — **URL → Markdown** : `curl.md` premier réflexe (depuis 2026-05-07), remplace `WebFetch` et `defuddle parse <url>`
- `obsidian-doc-protocol.md` — **format canonique** spec/todo/mémoire (Obsidian) + CLIs (notesmd-cli, curl.md, defuddle, pandoc)
- `tdd-protocol.md` — **RED-GREEN-REFACTOR** (classe Rigid) : loi de fer test-first, TDD Evidence obligatoire, Red Flags. Hérité par task-runner (04). Résout ULK-049.

## Format todo.md (Obsidian Kanban plugin)

> **Source de vérité (depuis 2026-04-29)** : `framework/agents/_shared/obsidian-doc-protocol.md`.
> Le format ci-dessous reste le squelette canonique (déjà aligné sur le plugin
> mgmeyers/obsidian-kanban) ; toute évolution se fait dans le protocole.

```markdown
---
kanban-plugin: board
project: Nom du Projet
title: Todo — <projet>
tags: [todo, ulk]
---

## Backlog
- [ ] #PREFIX-NNN [P1] Description #tag #effort-S

## Todo
## In Progress
## Blocked
## Done

%% kanban:settings
{"kanban-plugin": "board", "monoboard-background-gradient": "retroFuture"}
%%
```

Priorités : P0 (critique), P1 (élevée), P2 (moyenne), P3 (faible).
Efforts : XS (<30min), S (1-2h), M (2-4h), L (4-8h), XL (1-2j), XXL (3-5j).

**Outils canoniques** (CLIs `required`, voir `framework/tools/cli-registry.json`) :
- Lecture/écriture du board → `notesmd-cli` (Yakitrak — pas besoin d'Obsidian app)
  - `notesmd-cli print name="docs/todo"` · `notesmd-cli search-content query="P0"`
  - Manipulation atomique : `notesmd-cli frontmatter set …` · `notesmd-cli move from=… to=…`
- Recherche web → spec/note → `curl.md <url> | notesmd-cli create name=… content=-` (fallback : `defuddle parse <url> --markdown` si curl.md HS)
- Conversion `.docx`/`.pdf`/`.rst` → Markdown → `pandoc` (jamais de parser ad-hoc)
- Spec agrégée → `docs/spec.base` (Obsidian Base, skill `kepano-obsidian-bases`)

## Détection des agents inactifs et archivage (CONSOLIDATION-1)

`ulk agents stats --dead [--since Nd|Nw]` — identifie les agents sans signal d'activité
sur la fenêtre demandée (défaut : 30 jours).

**Trois signaux combinés :**
1. `accountability.jsonl` — mutations avec agent attribué (seuil : attribution > 5%)
2. `git log --since=…` — mention du nom d'agent dans les messages de commit
3. `~/.claude/agent-memory-local/<name>/` — répertoire de mémoire persistante

**Procédure d'archivage :**

```bash
# 1. Générer le rapport
ulk agents stats --dead --since 90d --source . > /tmp/dead-agents-$(date +%Y%m%d).txt

# 2. Vérifier les transcripts pour les agents signalés (les signaux sont incomplets)
#    grep -r "<agent-name>" ~/.claude/projects/*/

# 3. Archiver l'agent confirmé inactif
#    a. Déplacer le fichier dans agents/archive/
git mv framework/agents/<category>/<NN>-<name>.md framework/agents/archive/
#    b. Mettre à jour registry.json
node framework/cheatheet/generate-registry.cjs
#    c. Retirer les références dans CLAUDE.md, README, _shared/
grep -r "<agent-name>" framework/agents/ CLAUDE.md framework/cheatheet/

# 4. Vérifier les golden tests
node --test framework/tests/agents-golden.test.mjs
```

> ⚠️ **Règle absolue** : aucun signal ≠ agent inutilisé. Les signaux sont incomplets par design
> (accountability.jsonl à 0% d'attribution tant que le protocole v1.2 n'est pas déployé).
> Toujours croiser avec les transcripts avant d'archiver.

**Options utiles :**
- `--since 7d` — fenêtre courte (agents de sprint)
- `--since 90d` — fenêtre large (agents de niche potentiellement obsolètes)
- `--json` — sortie JSON pour scripts ou reporting
- `--usage` — overlay accountability.jsonl (attribution ratio affiché)

## Rédiger un gate qui résiste à la dérive (persuasion)

> Source : `persuasion-principles.md` (obra/superpowers, MIT), citant Meincke et al.
> (2025, N=28 000) : les techniques de persuasion font passer la conformité d'un agent
> de **33 % à 72 %**. Un gate (verification, TDD, hard-gate spec) n'est efficace que s'il
> est *rédigé* pour tenir sous la pression du « ça irait plus vite sans ».

Quand on écrit une règle bloquante ou une discipline non négociable (dans un protocole
`_shared/`, une phase d'agent, un gate), appliquer ces trois leviers :

| Levier | Technique de rédaction | Exemple (W1-W3) |
|--------|------------------------|-----------------|
| **Authority** | Énoncer la loi en majuscules + citer la source qui la fonde (étude, repo, incident chiffré) | `AUCUN CODE DE PRODUCTION SANS UN TEST QUI ÉCHOUE D'ABORD` + provenance Superpowers |
| **Commitment** | Un bloc *Engagement* qui nomme l'action que l'agent s'engage à faire face au signal de dérive | « un agent qui se surprend à formuler une de ces phrases revient à RED » |
| **Red-Flags** | Une table des rationalisations typiques *verbatim*, en face de leur réalité | « Juste cette fois, c'est trivial » → « trivial est exactement là où les régressions se cachent » |

**Pourquoi verbatim** : nommer la rationalisation exacte que l'agent va se formuler
(« je teste après ») la neutralise au moment où elle surgit. Une table de Red Flags
générique (« ne soyez pas paresseux ») n'a aucun effet ; la phrase précise, si.

**Ne pas confondre persuasion et agressivité** : ulk n'importe **pas** le CLAUDE.md
anti-slop féroce de Superpowers (lié à leur exposition OSS, 94 % de rejet de PR). Le ton
reste celui d'ulk — ferme sur la discipline, courtois sur la forme.

## Règle d'or — gouvernance du roster (epic consolidation-maturité v7)

> **Un nouvel agent ne peut entrer que si un agent existant sort, ou si l'usage
> réel (mesuré par `ulk agents stats`) prouve un manque.**

C'est la discipline d'une brigade de cuisine étoilée : on n'ajoute pas un commis
à chaque service ; on optimise la brigade existante jusqu'à ce qu'un poste manque
*vraiment*. Depuis l'epic consolidation-maturité, l'expansion n'est plus le mode
par défaut — la **soustraction** l'est.

Avant de créer un agent, répondre à ces trois questions (sinon : ne pas créer) :

1. **Recouvrement** — un agent existant couvre-t-il déjà 70%+ du besoin ? Si oui,
   étendre l'agent existant (mode supplémentaire) plutôt que d'en créer un.
2. **Preuve du manque** — l'usage réel (`ulk agents stats --usage`) ou une demande
   utilisateur répétée prouve-t-il le besoin ? Une intuition ne suffit pas.
3. **Contrepartie** — quel agent sort (archivage) en échange ? Si aucun ne sort,
   l'usage doit prouver une croissance nette justifiée.

Applicable aussi aux **systèmes** (formats, protocoles, orchestrateurs), pas
seulement aux agents : cf. la décision DEFER de `SPEC-declarative-workflows`
(refus d'un 3ᵉ système de workflows nommés alors que blackemperor + thor + le tool
`Workflow` natif couvrent déjà le besoin).
