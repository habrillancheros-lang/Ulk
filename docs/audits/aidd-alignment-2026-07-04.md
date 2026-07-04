---
title: Audit de conformité au Manifeste AIDD (AI-Driven Development)
date: 2026-07-04
type: audit
issue: 232
verdict_global: aligné — 13/16 iso, 3 partiels, 0 gap
---

# Audit AIDD — alignement d'ulk sur le manifeste (4 valeurs + 12 principes)

> Méthode : chaque item est jugé sur des mécanismes **câblés et actifs par défaut** (🟢),
> **existants mais opt-in / partiels** (🟠) ou **absents/contradictoires** (🔴).
> Un 🟢 exige ≥ 2 preuves `fichier:ligne` vérifiées à la source. Les contre-preuves
> examinées sont listées item par item. Commandes directes uniquement (pas de rtk proxy
> pour les assertions).

## Synthèse exécutive

**Score : 13 🟢 / 3 🟠 / 0 🔴.**

ulk n'est pas seulement *compatible* avec le manifeste AIDD — sur la moitié des items,
il en est une implémentation outillée : la chaîne spec → plan → tests → review → release
est câblée dans les agents par défaut (task-runner 3.1.5/3.1.6, 2b3 Phases 4→5, pre-push
installé), le Markdown est testé comme du logiciel (golden tests + hooks-conformance en
pre-push), et la doctrine « method over model » est littéralement instrumentée
(frontmatter `durability:`, audit rejoué à chaque sortie de modèle, export multi-LLM).
Les trois faiblesses sont cohérentes entre elles : l'**attribution/ownership par commit**
(V2), la **boucle business outcome** (V4) et la **boucle automatique d'apprentissage des
échecs IA** (P11) reposent sur des mécanismes opt-in (`--with-accountability`,
`--with-sentinel`, invocation manuelle d'obiwan/feedback-loop) — présents et actifs sur
la machine de référence, mais pas dans les défauts d'installation du toolkit.

---

## V1 — Method over Model 🟢

> *« Bet on the method, not the model — every LLM release will fade. Your method endures
> and standardizes your team's practices across models, vendors, and versions. »*

**Mécanismes vérifiés :**

- **Interdiction de hardcoder un modèle** — `framework/agents/CLAUDE.md:109` : « Never
  hardcode model versions — use aliases `fable` / `opus` / `sonnet` / `haiku` only ». Le
  frontmatter des 78 agents n'utilise que des alias.
- **Doctrine de durabilité instrumentée** — `framework/agents/_shared/model-policy.md:173` :
  à chaque sortie de modèle, « rejouer l'audit durabilité » — « une sortie de modèle est
  l'événement d'invalidation réel de la dette compensatoire ». Champs frontmatter
  `durability:` + `sunset_when:` (`model-policy.md:214-219`), présents dans 100 fichiers
  agents (grep `durability:` sur `framework/agents/`). Audits effectivement rejoués :
  `docs/audits/durability-2026-06-05.md`, `-06-09.md`, `-06-10.md`, `-06-14.md` (4 runs).
- **Méthode portable entre vendors** — `framework/agents/_shared/multi-provider-protocol.md:61-71` :
  table de mapping des alias vers Codex/Gemini/Mistral, avec fallback documenté pour
  `fable`. Implémentation réelle : `framework/cli/cmd/export.go:107` (`exportCodex`),
  `:122` (`exportGemini`), `:177` (`exportMistral`), `:222` (`exportVertex`).

**Contre-preuves examinées :** la ventilation 5-scores de durabilité date du roster
pré-archivage — mais c'est signalé explicitement avec instruction de rejouer le kata
(`model-policy.md:222`). Aucune contradiction trouvée.

---

## V2 — Ownership over Delegation 🟠

> *« You own what you ship — even what the AI wrote. Every commit is signed by a human;
> the AI accelerates, you decide. »*

**Mécanismes trouvés :**

- **Journal d'accountability** — `framework/tools/hooks/log-accountability.sh` trace toute
  mutation (Edit/Write/Bash) avec attribution d'agent (`log-accountability.sh:26`,
  `:33-45`) vers `.ulk-reports/accountability.jsonl`.
- **Sentinel pre-push/pre-deploy** — `framework/tools/hooks/sentinel.sh:2-7` : cascade
  Xavier + ED-209 avant `git push` / `gh pr create`, mode par défaut `remind` (bloque avec
  instructions — `_shared/sentinel-protocol.md:127`).
- **Hygiène de commit côté 2b3** — `framework/agents/session/08-2b3.md:630` (« Ne jamais
  utiliser `git add .` ») et `:639` (vérification fichiers sensibles avant commit).
- **Skill `/ai-adoption`** — mesure la part de code IA via les trailers `Co-Authored-By`
  (`.claude/rules/install-reference.md:48`).

**Contre-preuves (décisives pour le verdict) :**

- Les deux mécanismes d'ownership traçable sont **opt-in** :
  `log-accountability.sh:3` (« Installed … by install.sh **--with-accountability** ») et
  `sentinel.sh:3` (« Installed … by install.sh **--with-sentinel** »). `/ai-adoption`
  aussi (`--with-ai-adoption-skill`).
- Le trailer `Co-Authored-By: Claude` est une convention du harness Claude Code, **pas un
  mécanisme ulk** : aucune occurrence dans `base-rules.md`, `08-2b3.md` ni les hooks
  (grep repo — seules occurrences : exports Gemini générés et la skill ai-adoption).
- 2b3 committe de façon **non-interactive** (description frontmatter `08-2b3.md:4` +
  Phase 5.2 `/commit` automatique `:641-654`) ; le mode `/batch` enchaîne les commits en
  autonomie (validation humaine uniquement à l'entrée du mode,
  `25-bruce.md:630-646`).

**Verdict : 🟠 partiel.** L'humain décide aux points de gate (cf. P07), mais la signature
et l'audit-trail par commit ne sont garantis par aucun mécanisme actif par défaut.

**Action :** activer `--with-accountability` et sentinel (mode `remind`) par défaut dans
`ulk install` (opt-out plutôt qu'opt-in) — effort **S**.

---

## V3 — Understanding over Acceptance 🟢

> *« Don't accept what you don't understand. The AI is your collaborator — not your
> replacement. »*

**Mécanismes vérifiés :**

- **Verification Gate (défaut, hérité par tous les agents)** —
  `framework/agents/_shared/base-rules.md:124-140` : « AUCUN CLAIM DE COMPLÉTION SANS
  PREUVE DE VÉRIFICATION FRAÎCHE », gate function IDENTIFY→RUN→READ→VERIFY→CLAIM, +
  table de Red Flags `:142-152` (« les tests passent » sans run = mensonge potentiel).
- **Le rapport d'un sous-agent est une allégation, pas une preuve** —
  `base-rules.md:150` et `_shared/verify-protocol.md:78` (« Ne pas faire confiance au
  rapport ») ; répercuté dans 2b3 (`08-2b3.md:397` : « le verdict de review juge le
  **diff**, pas le récit … un travail ne se note pas lui-même »).
- **Standard Banner de bruce** — `framework/agents/orchestrators/25-bruce.md:103`
  (« lecture critique, pas validation aveugle ») et `:106-115` : 4 vérifications
  systématiques sur chaque livrable de sous-agent, « Pas de validation par défaut ».
- **Review & Simplify Gate sur le diff** — `base-rules.md:156-177`, y compris pour
  l'édition ad-hoc hors workflow (`:174-177`).

**Contre-preuves examinées :** le gate ad-hoc de `base-rules.md` est une convention
(pas un hook) — mais il est doublé de gates durs câblés (task-runner 3.1.6, 2b3 4.5) et
d'un filet hook Stop opt-in (`--with-review-gate`). Verdict maintenu.

---

## V4 — Outcome over Output 🟠

> *« Writing code is easy. Building product is not. Ship small, iterate fast, short
> feedback loops — avoid vanity metrics. The only number that serves is the business. »*

**Mécanismes trouvés :**

- **obiwan (61), CPO** — `framework/agents/orchestrators/61-obiwan.md:254` : « Privilégier
  une **roadmap par outcomes** (résultats visés) plutôt qu'une liste de livrables » ;
  `:172` : métrique nord = « 1 chiffre, 2 garde-fous » ; `:168-169` : hypothèses
  testables ce sprint (skills cohort/ab-test).
- **picsou (56)** — coûts réels cloud + budget tokens (`framework/agents/audit/56-picsou.md:4`).
- **Ship small** : sizing d'effort XS→XXL sur les cartes faru + décomposition task-runner —
  couvre le « ship small, iterate fast » mécaniquement.

**Contre-preuves (décisives) :**

- obiwan et picsou sont des agents **sur invocation** : aucun point de passage business
  n'est câblé dans le flux par défaut (bruce Phase 5-7, 2b3) — rien ne relie un incrément
  shippé à un résultat business.
- La seule métrique suivie automatiquement par le pipeline est la **vélocité** de
  task-runner (`framework/agents/session/04-task-runner.md:753-759`) — une métrique
  d'output, précisément le travers que la valeur dénonce.
- Aucune occurrence de garde-fou « vanity metrics » dans les protocoles du flux de build.

**Verdict : 🟠 partiel.** La pensée outcome existe (obiwan est un amplificateur fort),
mais elle n'est pas câblée dans la boucle de livraison.

**Action :** ajouter un champ `outcome:` (métrique de succès business) au template de
carte spec faru + un checkpoint obiwan optionnel dans bruce Phase Ship — effort **M**.

---

## P01 — Ship in verified increments 🟢

> *« Working software is the output of spec, plan, tests, review, and release. »*

**Mécanismes vérifiés (la chaîne complète est câblée) :**

- **Spec** : cartes faru par défaut (cf. P02). **Plan** : task-runner Étape B (cf. P03).
- **Tests** : TDD « classe Rigid » obligatoire avec TDD Evidence —
  `framework/agents/session/04-task-runner.md:292-304` (RED-GREEN-REFACTOR, « Code écrit
  avant son test → supprimé »).
- **Review** : gate dur wip→done — `04-task-runner.md:406-408` (« AUCUNE TRANSITION
  wip → done SANS UN PASSAGE REVIEW + SIMPLIFY SUR LE DIFF ») ; verify gate spec↔code
  `:363-374` (blocage sur findings CRITICAL).
- **Release** : 2b3 checkpoint (typecheck→lint→tests→review→scan sécu→commit,
  `08-2b3.md:126-654`) + **pre-push réellement installé** : `.git/hooks/pre-push`
  exécute `go test ./...`, deadcode, `agents-golden`, `check-doc-counts`, tests TS
  (source : `scripts/hooks/pre-push:14-56`).

**Contre-preuve trouvée (n'inverse pas le verdict, mais à corriger) :** le hook installé
`.git/hooks/pre-push` est **périmé** par rapport à `scripts/hooks/pre-push` — il lui
manque `hooks-conformance.test.mjs` et `sentinel-hook.test.mjs` (vérifié :
`grep -c "hooks-conformance" .git/hooks/pre-push` → 0, présents dans
`scripts/hooks/pre-push:46-47`). Action XS en table finale.

---

## P02 — Start from a clear spec 🟢 *(avec réserve documentée)*

> *« A story, PRD, or spec gives AI work a contract humans can inspect. »*

**Mécanismes vérifiés :**

- **Faru est le mode documentaire par défaut** — `_shared/faru-protocol.md:57-79` :
  détection `DOC_MODE`, « Nouveau projet → faru par défaut » (`:74-75`). Une spec = une
  carte `CARD.md` inspectable avec **Critères de done** (`faru-protocol.md:165`) et
  **Critères d'acceptation** + Risques & questions ouvertes (`:202-207`).
- **Le flux bruce commence par la spec** — `25-bruce.md:557-572` (Phase 2 Spécification
  via shuri, validation utilisateur) avant Phase 3 Planification et Phase 4
  Implémentation.
- **task-runner part de la CARD** — `04-task-runner.md:250-260` : lecture de la CARD,
  hypothèses explicites, `AskUserQuestion` sur toute interprétation forte.

**Contre-preuve examinée (l'hypothèse préliminaire la signalait comme gap candidat) :**
le HARD-GATE spec→code est **opt-in, défaut OFF** — `faru-protocol.md:474-478` (« ce gate
est **opt-in** et **par défaut désactivé** ») et `:525-526` (« Défaut = off … le flux
rapide spec-recommandée-mais-non-bloquante reste le comportement par défaut »).

**Arbitrage :** le principe demande que le travail IA *parte* d'un contrat inspectable —
c'est le cas par défaut dans le pipeline (faru + bruce Phase 2 + task-runner sur CARD +
verify spec↔code par défaut en 3.1.5). Le HARD-GATE est une couche de *durcissement*
au-delà du principe, et son caractère opt-in est un choix documenté (rapidité). Verdict
🟢, réserve : l'édition ad-hoc hors pipeline échappe à toute spec (couverte seulement par
le review gate de `base-rules.md:156-177`).

---

## P03 — Plan before generation 🟢

> *« The plan is the handoff between human judgment and agent execution. »*

**Mécanismes vérifiés :**

- **Plan vérifiable obligatoire avant de coder** — `04-task-runner.md:262-273` : Étape B,
  chaque étape porte un critère `verify:` explicite ; « Ce plan est la **référence
  d'autonomie** » — exactement le handoff jugement humain → exécution agent.
- **Phase Planification dédiée** — `25-bruce.md:574-595` (shuri mode=todo, présentation
  P0/P1/P2/P3, l'utilisateur arbitre avant l'implémentation).
- **Triple questionnement pré-phase** — `_shared/triple-questioning.md:1-24` : 3 questions
  (pourquoi maintenant / risques / impact aval), « pause obligatoire » si l'une reste sans
  réponse. Utilisé par Bruce, Tony, Sargeras, Blackemperor.
- **fable-mode (plan étagé écrit, vérification failable par étape)** — porteurs canoniques
  déclarés : bruce, obiwan, blackemperor, thor, loki (`_shared/fable-mode-protocol.md:100`).

**Contre-preuves examinées :** aucune — le plan-first est redondant (task-runner,
bruce, fable-mode, triple-questioning), tous câblés par `extends:`/phases par défaut.

---

## P04 — Decompose until delegable 🟢

> *« Small tasks survive async work, model changes, and team handoffs. »*

**Mécanismes vérifiés :**

- **Décomposition = mission n°2 de l'orchestrateur** — `25-bruce.md:100` : « **Décompose**
  ce qu'on lui demande en sous-problèmes traçables, avec dépendances explicites ».
- **Étapes atomiques avec critère de succès** — `04-task-runner.md:264-273`.
- **Sizing systématique** des tâches XS(<30min)→XXL sur cartes et todo
  (`.claude/rules/agents-authoring.md`, § Format todo.md — « Efforts : XS (<30min)… ») ;
  le review gate adapte sa profondeur à cette taille (`04-task-runner.md:415-421`).
- **Handoff async outillé** — `_shared/subagent-handoff-protocol.md` (brief/diff/rapport
  par fichiers, cf. `framework/agents/CLAUDE.md` table _shared) ; 3ᵉ palier de
  parallélisme : `_shared/dynamic-workflows-protocol.md`.

**Contre-preuves examinées :** aucune. Le roster lui-même (78 agents mono-responsabilité,
règle « Responsabilité unique » du scoring de description, `agents-authoring.md:33-34`)
matérialise le principe.

---

## P05 — Craft context with the care we give code 🟢

> *« Specs, markdown, rules, skills, and memory deserve the same quality bar as software. »*

**Mécanismes vérifiés (le point le plus fort de l'audit) :**

- **Les agents Markdown ont des tests de régression en pre-push** —
  `scripts/hooks/pre-push:44` (`agents-golden.test.mjs`) ; golden test **obligatoire à la
  création de tout agent** (`.claude/rules/agents-authoring.md:112`) ; 78 fichiers golden
  dans `framework/tests/agents/`.
- **Anti-dérive des counts en prose** — `scripts/hooks/pre-push:45`
  (`check-doc-counts.test.mjs`) : chaque nombre d'agents dans la prose est encadré d'un
  marqueur `ulk:count:*` vérifié contre le registry.
- **Test de divergence doc↔code** — `framework/tests/hooks-conformance.test.mjs` (câblé
  `scripts/hooks/pre-push:46`).
- **Budget de contexte** — `CLAUDE.md:264` : « Budget cible CLAUDE.md : < 2 500 tokens » ;
  frontmatter `context_budget` + somme calculée par bruce avant routing
  (`_shared/context-manifest-protocol.md:69-75`).
- **Qualité mesurée des descriptions** — score ULK-FDESC ≥ 7/10 avec audit outillé
  (`agents-authoring.md:20-36`, `description-audit.py`).

**Contre-preuve :** le `.git/hooks/pre-push` installé est en retard de 2 gates sur la
source (cf. P01) — le test anti-divergence doc↔code ne tourne donc pas actuellement sur
cette machine. Verdict maintenu (mécanisme câblé dans la source versionnée), action XS.

---

## P06 — Capture learning for reuse 🟢

> *« Each lesson becomes memory, a rule, a decision, or a skill others can use. »*

**Mécanismes vérifiés :**

- **Capture câblée dans le checkpoint par défaut** — `08-2b3.md:771-786` : Phase 5.8
  Memory Capture (MEMORY.md → `docs/_memory/` via lovecraft, commit dédié
  `docs(memory): capture session learnings`).
- **Invariant « une leçon = un fichier vault »** — `_shared/memory-protocol.md:37-42` :
  staging MEMORY.md → vault Obsidian (source de vérité) → VAULT-DIGEST distribué aux
  sessions suivantes ; consolidation REM (auto-dream) merge doublons/archive obsolètes.
- **Leçon → skill** : Auto Dream Phase D4.5 génère des skills candidates depuis les
  patterns du vault (`.claude/rules/install-reference.md:23`, `--with-auto-skill-review`).
- **Leçon → règle** : boucle behavioral-eval — la rationalisation capturée en RED devient
  une ligne de la table de Red Flags (`_shared/behavioral-eval-protocol.md:20-31`).

**Contre-preuves examinées :** auto-dream (`--with-auto-dream`) et auto-skill-review sont
opt-in — mais la capture elle-même (2b3 5.8) et la doctrine leçon→vault sont par défaut,
et `lovecraft memory dream` reste invocable manuellement. Verdict 🟢.

---

## P07 — Own every shipped change 🟢

> *« AI may produce it; humans approve, merge, and maintain it. »*

**Mécanismes vérifiés :**

- **Toute transition bloquante repasse par une décision humaine** —
  `04-task-runner.md:384-395` (verify CRITICAL : « Options : 1. Fix … 3. Marquer done
  quand même (override, motif requis) ») et `:436-449` (review gate, idem).
- **Les overrides humains sont tracés dans le commit** — `04-task-runner.md:397-402`
  (trailers `verify-overridden:` + `verify-override-reason:`) et `:449`
  (`review-overridden:`).
- **Jamais d'auto-sélection sur ambiguïté** — `base-rules.md:26` (règle absolue n°9) +
  `:31` (§ Sélection ambiguë, `AskUserQuestion` obligatoire).
- **Sentinel** verrouille push/PR/deploy derrière une cascade de vérification
  (`sentinel.sh:5-7`, mode `remind` par défaut `_shared/sentinel-protocol.md:127`).

**Contre-preuves examinées :** sentinel est opt-in à l'install (actif sur la machine de
référence via `~/.claude/settings.json`, PreToolUse) ; pas de flux PR imposé (push direct
sur main). Les gates par défaut (verify + review + AskUserQuestion) suffisent au 🟢 ; le
durcissement sentinel-par-défaut est repris dans l'action V2.

---

## P08 — Do not delegate what you cannot evaluate 🟢

> *« Use AI where you can judge tradeoffs, read the output, and prove behavior. »*

**Mécanismes vérifiés :**

- **Prove behavior** : TDD Evidence exigée par sous-tâche (commande RED + sortie d'échec,
  commande GREEN + succès — `04-task-runner.md:304-307`) ; Verification Gate
  (`base-rules.md:124-140`).
- **Read the output** : le rapport de sous-agent est une allégation
  (`base-rules.md:150`, `verify-protocol.md:78`) ; bruce relit chaque livrable
  (`25-bruce.md:103`, `:108-115`).
- **Périmètre de délégation borné et auditable** : frontmatter `refuses:` /
  `permissions: read-only|scoped-write` enforced par hook PreToolUse
  (`agents-authoring.md:46-51` ; exemple réel : lovecraft `permissions: scoped-write`,
  `orchestrators/47-lovecraft.md:23-31`) ; piste d'audit des dispatchs
  (`_shared/subagent-ledger-protocol.md` — qui a dispatché quoi, quel modèle, quel
  résultat).
- **Routing par niveau de jugement** — `_shared/context-hygiene-protocol.md:119` (model
  routing des sub-agents) ; haiku réservé au diagnostic structuré read-only
  (`framework/agents/CLAUDE.md:104-106`).

**Contre-preuves examinées :** le ledger dépend d'un script à sourcer (convention) ;
l'essentiel (gates de preuve + permissions hook) est câblé. Verdict 🟢.

---

## P09 — Improve the system before forcing the model 🟢

> *« When output degrades, clarify boundaries, names, tests, and context before asking
> harder. »*

**Mécanismes vérifiés :**

- **Règle 1 `/rewind` au lieu de corriger** (héritée par tous les agents) —
  `base-rules.md:189` + `_shared/context-hygiene-protocol.md:17-45` : ne pas empiler des
  messages correctifs, reculer et reformuler.
- **RED-GREEN sur la documentation** — `_shared/behavioral-eval-protocol.md:20-31` :
  quand un agent cède sous pression, on **réécrit sa règle** (et on capture la
  rationalisation verbatim), on ne « pousse » pas le modèle.
- **Rédiger un gate qui résiste à la dérive** — `.claude/rules/agents-authoring.md:266` :
  Authority/Commitment/Red-Flags — l'amélioration porte sur le *système de prompts*.
- **feedback-loop (69)** — patchs ciblés sur les prompts des agents défaillants
  (`framework/agents/audit/69-feedback-loop.md:19`, `:27` mode `--patch`).
- **Doctrine durabilité « See, Act, Correct »** — `model-policy.md:202-219` : quand le
  modèle progresse, c'est l'échafaudage qu'on retire, pas le modèle qu'on surprompte.

**Contre-preuves examinées :** feedback-loop dépend d'accountability (opt-in) — mais les
trois autres mécanismes sont des conventions par défaut (base-rules, authoring rules,
protocole d'eval). Verdict 🟢.

---

## P10 — Rebuild context when coherence drops 🟢

> *« Reset from memory, docs, rules, and the current plan instead of improvising. »*

**Mécanismes vérifiés :**

- **5 règles d'hygiène de contexte obligatoires** —
  `_shared/context-hygiene-protocol.md:17` (Règle 1 `/rewind`), `:47` (Règle 2 `/clear`),
  `:84` (Règle 3 sub-agents), `:155` (Règle 4 `/compact` proactif), `:198` (Règle 5 lock
  the prefix) ; héritées par tous les agents via `base-rules.md:181-194`.
- **Le reset part de l'état persisté, pas de l'improvisation** — checklist avant `/clear`
  (`context-hygiene-protocol.md:67` : commit, todo, prochaines étapes, état externe) ;
  table de détection des signaux de dérive (`.claude/rules/session-practices.md`,
  § « Détection du moment où il faut basculer » : « Réponses qui deviennent génériques →
  `/compact` immédiat »).
- **Gardien dédié** — gandalf (34), haiku+low, mémoire persistante
  (`framework/agents/session/34-gandalf.md`, frontmatter) ; skill `/context-audit`
  (score 0-100).
- **Reconstruction inter-sessions** — `docs/_memory/VAULT-DIGEST.md` resurfacé par
  godspeed (`_shared/memory-protocol.md:28-39`) + snapshot `/ulk:handoff`
  (`08-2b3.md:794-816`, opt-in).

**Contre-preuves examinées :** handoff est opt-in — mais c'est un raffinement ; le cœur
(5 règles + vault digest + gandalf) est par défaut. Verdict 🟢.

---

## P11 — Treat AI failure as a signal 🟠

> *« When the model stalls, inspect scope, context, assumptions, and tests before pushing
> harder. »*

**Mécanismes trouvés :**

- **feedback-loop (69)** — agent dédié aux patterns d'échec : commits revertés, « robocop
  après agent », edit loops, sessions abandonnées (`69-feedback-loop.md:45-125`), avec
  patchs de prompts en sortie.
- **Behavioral evals** — 3 scénarios de pression réels
  (`framework/tests/agents-behavioral/scenarios/` : 2b3-verification-gate,
  task-runner-tdd-protocol, verify-anti-self-grading) + runner.
- **robocop (11)** — debug multi-hypothèses concurrentes plutôt que d'insister
  (`framework/agents/session/11-robocop.md:119-130`).
- **Règle 1 `/rewind`** (par défaut, cf. P09/P10) — ne pas pousser plus fort, reculer.

**Contre-preuves (décisives) :**

- feedback-loop **s'arrête net sans accountability** : `69-feedback-loop.md:36`
  (`test -f "$LOG" || { echo "❌ … Activer : ./install.sh --with-accountability"; exit 1; }`)
  — la boucle échec→signal→patch dépend d'un flag opt-in, sans dégradation gracieuse
  (les patterns 1 et 4 n'ont pourtant besoin que de git).
- Les evals comportementaux en mode live sont **manuels** et hors gate :
  `model-policy.md:255` (`ULK_BEHAVIORAL_LIVE=1 node --test …` « à chaque génération
  majeure ») — absents du pre-push (vérifié : `scripts/hooks/pre-push` ne les lance pas).
- Le debug multi-hypothèses de robocop requiert Agent Teams expérimental
  (`11-robocop.md:116` : `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`).

**Verdict : 🟠 partiel.** La posture « l'échec est un signal » existe en doctrine par
défaut (/rewind), mais la boucle *systémique* (détection → patch) est opt-in ou manuelle.

**Actions :** (1) dégrader feedback-loop gracieusement sans `accountability.jsonl`
(patterns git-only) et le câbler en routine planifiée mensuelle (`routine 53`) — effort
**S**. (2) Ajouter le run mock des behavioral evals au pre-push — effort **S**.

---

## P12 — Make the practice transferable 🟢

> *« A shared method lets different people produce the same quality of code across tools. »*

**Mécanismes vérifiés :**

- **Export multi-LLM implémenté et testé** — `framework/cli/cmd/export.go:59`
  (`runExport`), `:107/:122/:177/:222` (Codex/Gemini/Mistral/Vertex) + `export_test.go` ;
  invariants de portage documentés (`_shared/multi-provider-protocol.md:121` : « Invariants
  à préserver lors du portage ») et mapping de modèles `:61-71`.
- **Méthode installable et reproductible** — `install.sh` → `ulk install` (CLI Go typée,
  audit pré-install, modules) ; registry machine-readable
  (`framework/agents/registry.json`) garantissant le même roster partout ; golden tests
  qui verrouillent la structure des agents entre machines/versions
  (`scripts/hooks/pre-push:44`).
- **Transfert entre projets** — amiral (41) mode `graft`/`base` : transplantation de
  modules et de la méthode d'un projet à l'autre (`framework/agents/audit/41-amiral.md:4-9`).
- **Exécution sans machine locale** — managed agents (`ulk ma`,
  `_shared/managed-agents-protocol.md`).

**Contre-preuves examinées :** limitations connues par plateforme documentées
(`multi-provider-protocol.md:136-155`) — assumées, pas masquées. Verdict 🟢.

---

## Gaps priorisés

| # | Priorité | Item AIDD | Action | Effort |
|---|----------|-----------|--------|--------|
| 1 | Sécurité | V2 / P07 | Passer `--with-accountability` + sentinel (mode `remind`) en défaut d'install (opt-out `--without-*`) pour garantir l'audit-trail des mutations IA et le gate pre-push sur toute installation | S |
| 2 | Qualité | P01 / P05 | Resynchroniser `.git/hooks/pre-push` avec `scripts/hooks/pre-push` (il manque `hooks-conformance.test.mjs` + `sentinel-hook.test.mjs`) et automatiser le resync (hook d'install ou check 2b3) — le test anti-divergence doc↔code ne tourne pas actuellement | XS |
| 3 | Qualité | P11 | Dégradation gracieuse de feedback-loop sans `accountability.jsonl` (patterns 1 & 4 = git-only) + câblage en routine planifiée mensuelle | S |
| 4 | Qualité | P11 | Ajouter le run **mock** des behavioral evals (`agents-behavioral/eval-runner.test.mjs`) au pre-push ; le live reste manuel à chaque sortie de modèle | S |
| 5 | Qualité | V4 | Ajouter un champ `outcome:` (métrique de succès business + comment la lire) au template de carte spec faru, et un checkpoint obiwan optionnel en Phase Ship de bruce | M |
| 6 | Style | P02 | Documenter dans le CLAUDE.md généré des nouveaux projets *quand* activer `gate: spec-required` (projets critiques, équipes > 1) | XS |

## Looks bad but actually fine

- **HARD-GATE spec→code off par défaut** (`faru-protocol.md:525-526`) — ressemble à un
  gap P02, mais la spec reste l'artefact par défaut du pipeline (faru + bruce Phase 2 +
  verify 3.1.5) ; le gate est un durcissement opt-in dont le défaut OFF est un arbitrage
  vitesse/rigueur explicitement documenté avec deux niveaux d'activation.
- **2b3 non-interactif qui committe seul** — ce n'est pas une perte d'ownership : le
  checkpoint est déclenché par l'humain, borné par les gates review/verify/sécurité
  (Phases 4.5-4.7) et par le staging ciblé + check secrets (`08-2b3.md:630,639`).
  L'autonomie est un contrat explicite, pas une absence de contrôle.
- **Hooks V2 opt-in mais absents du verdict machine** — sur la machine de référence,
  accountability, sentinel, refusal-scope, auto-dream et handoff sont réellement actifs
  (`~/.claude/settings.json`, sections PreToolUse/PostToolUse/SessionStart). Le 🟠 de V2
  porte sur les *défauts d'installation du toolkit*, pas sur la pratique réelle observée.
- **Ventilation durabilité 5-scores datée (98 agents pré-archivage)** — signalée comme
  telle dans `model-policy.md:222` avec instruction de rejouer le kata ; les counts
  vivants sont dérivés du registry via les marqueurs `ulk:count:*` testés en pre-push.
- **`extends:` purement documentaire** (`agents-authoring.md:55-60`) — pas d'enforcement
  runtime de l'héritage des protocoles, mais les invariants critiques sont couverts par
  ailleurs : golden tests (structure), hook refusal-scope (`refuses:`/`permissions:`),
  behavioral evals (discipline sous pression).
- **Un seul agent `compensatory` sur 78** — pourrait sembler complaisant, mais l'audit de
  durabilité a été rejoué 4 fois en un mois (durability-2026-06-05/09/10/14) et a produit
  un archivage réel de 21 agents (2026-06-09) : la classe est vécue, pas décorative.
