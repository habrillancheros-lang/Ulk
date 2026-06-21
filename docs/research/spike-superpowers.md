# Spike — Analyse `obra/superpowers` & enseignements pour ulk

> **Date** : 2026-06-21 · **Auteur** : analyse Claude Code · **Statut** : record canonique
> **Wave backlog associée** : [[2026-06-21-milestone-superpowers-import]]

## Résumé

[Superpowers](https://github.com/obra/superpowers) (Jesse Vincent / Prime Radiant, MIT,
v6.0.3) est une **méthodologie de développement agent-first** packagée en plugin
*zéro-dépendance*, installable sur ~12 harnesses (Claude Code, Codex, Cursor, Gemini CLI,
Copilot CLI, Kimi, OpenCode, Antigravity, Pi, Factory Droid…).

C'est un **cousin conceptuel direct d'ulk**, avec une philosophie de contrôle opposée :

| | Superpowers | ulk |
|---|---|---|
| Surface | 14 skills universels | 77 agents + skills (riche : design, sécu, produit, Apple/Android) |
| Contrôle | **forcing functions** (gates durs, langage coercitif) | orchestration + guidance |
| Déclenchement | **auto-injecté** au SessionStart | **100 % manuel** (l'utilisateur tape le nom) |
| Tests | **comportementaux** (RED-GREEN adversarial + harnais drill) | **structurels** (golden frontmatter/sections) |
| Économie token | implicite | obsession centrale (caveman, rtk, context-mode, session lock) |
| Durabilité / multi-LLM / mémoire | absents | nettement plus riches |

**Thèse** : ulk a plus de surface fonctionnelle ; Superpowers a plus de *garantie
d'exécution*. Les améliorations ci-dessous importent les garanties sans renier la
philosophie d'ulk.

## Architecture Superpowers (3 pièces)

1. **Hook `SessionStart`** (`hooks/session-start`, bash pur) — s'exécute au
   démarrage / `clear` / `compact`. Lit le skill `using-superpowers` et l'**injecte
   dans le contexte** via `additionalContext`. Détecte la plateforme (Cursor /
   Claude Code / Copilot) et émet le bon format JSON de hook. Sans ce bootstrap, les
   skills sont « du poids mort sur le disque ».

2. **Skill bootstrap `using-superpowers`** — injecté à chaque session. Sa mission :
   forcer l'agent à *vérifier l'existence d'un skill avant TOUTE réponse, même une
   question de clarification* (« 1 % de chance qu'un skill s'applique → tu DOIS
   l'invoquer »). Table de **Red Flags** nommant les rationalisations typiques.

3. **14 skills composables** (`skills/*/SKILL.md`, namespace plat) formant le pipeline
   *brainstorming → worktree → writing-plans → subagent-driven-development / TDD →
   code-review → finishing-a-development-branch*.

## Mécanismes distinctifs (les pépites)

### A. TDD comme loi de fer
`test-driven-development/SKILL.md` : `NO PRODUCTION CODE WITHOUT A FAILING TEST FIRST`.
Code écrit avant le test → **supprimé** (« Don't keep it as reference, don't adapt it,
don't look at it. Delete means delete »). RED-GREEN-REFACTOR strict.

### B. Verification-before-completion
Skill entier : *« Claiming work is complete without verification is dishonesty »*.
**Gate function** : identify la commande → run → read full output → verify → *only then
claim*. Table de Red Flags : « should », « probably », « Great! », « Done! » = stop.
Loi : `NO COMPLETION CLAIMS WITHOUT FRESH VERIFICATION EVIDENCE`.

### C. Review anti auto-notation (« Do Not Trust the Report »)
Le reviewer traite le rapport de l'implémenteur comme des **allégations non vérifiées**
jugées contre le diff. *« a stated rationale never downgrades a finding's severity »* ·
*« the plan's authorship does not grade its own work; the human decides »*. Deux étages :
gate par tâche (spec compliance + code quality, sévérités Critical/Important/Minor) puis
review large de branche à la fin.

### D. Isolation de contexte des sous-agents *par fichiers*
SDD fait transiter briefs de tâche, diffs et rapports par des fichiers
(`.superpowers/sdd/`, scripts `task-brief` / `review-package` / `sdd-workspace`) **qui
n'entrent jamais dans le contexte du contrôleur**. Détail : écrit hors de `.git/` car
Claude Code protège ce chemin (les sous-agents ne peuvent y écrire). Aligné directement
avec l'obsession token d'ulk.

### E. Sélection de modèle obligatoire au dispatch
Chaque prompt de sous-agent : modèle **REQUIS** car *« an omitted model silently inherits
the session's most expensive one »*. Contrôle de coût.

### F. HARD-GATE spec→code
`brainstorming/SKILL.md` : `<HARD-GATE>` interdit *toute* action d'implémentation avant
approbation du design, *même pour un todo-list* (« Every project goes through this
process »).

### G. Skills testés comportementalement
`writing-skills` applique le TDD *à la documentation* : scénarios de pression
adversariaux → observer l'agent échouer sans le skill (RED) → noter les rationalisations
verbatim → écrire le skill (GREEN) → boucher les failles (REFACTOR). Harnais `drill`
(superpowers-evals) : sessions tmux réelles jugées par un LLM verifier.

### H. Ingénierie de persuasion assumée
`persuasion-principles.md` cite Meincke et al. (2025, N=28 000) : les techniques de
persuasion font passer la conformité de 33 % à 72 %. Les gates sont *conçus* avec
Authority / Commitment / Red-Flags tables pour résister à la dérive sous pression.

## Gaps d'ulk (état des lieux factuel)

Inventaire vérifié dans le repo :

| Aspect | ulk | Référence |
|---|---|---|
| Discipline TDD (RED-GREEN-REFACTOR) | ❌ absent (reconnu ULK-049) | `_shared/checklists/testing-patterns.md` |
| Verification gate anti-auto-mensonge | ❌ absent | `_shared/base-rules.md` |
| Review « ne pas faire confiance au rapport » | ❌ implicite via outils | `_shared/verify-protocol.md`, 2b3 §4.5/4.7 |
| HARD-GATE spec→code | ❌ guidance, verify non-bloquant | bruce §5.0, 2b3 §4.7 |
| Handoff sous-agents par fichiers | ❌ non documenté | Dynamic Workflows / Agent Teams |
| Modèle obligatoire au dispatch | ⚠️ politique sans garde | `_shared/model-policy.md` |
| Tests comportementaux des agents | ❌ structurels seulement | `framework/tests/agents-golden.test.mjs` |
| Forcing function / auto-découverte agents | ❌ invocation 100 % manuelle | hooks xavier/handoff (état seulement) |

## Ce qu'il ne faut PAS copier

- **Durabilité, économie token, multi-LLM export, mémoire persistante, hooks
  handoff/auto-dream** : ulk est déjà plus riche.
- **CLAUDE.md anti-slop féroce** de Superpowers : lié à leur exposition OSS (94 % de
  rejet de PR), non pertinent pour ulk.
- **Catalogue minimaliste (14 skills)** : choix, pas supériorité. ulk couvre
  délibérément des domaines que Superpowers renvoie en plugins séparés.

## Recommandation (ratio impact/effort)

1. `verification-before-completion` → 1 paragraphe dans `base-rules.md` (0 token, fiabilité)
2. anti-self-grading dans verify (65) (1 ligne)
3. protocole TDD (résout ULK-049, gros effet qualité)
4. handoff sous-agents par fichiers (aligné token)
5. evals comportementaux (le plus structurant)

→ Décliné en wave : [[2026-06-21-milestone-superpowers-import]].

## Sources

- Repo cloné/analysé : `github.com/obra/superpowers` @ v6.0.3 (MIT)
- Fichiers clés lus : `CLAUDE.md`, `hooks/session-start`, `skills/using-superpowers`,
  `test-driven-development`, `brainstorming`, `subagent-driven-development`
  (+ `implementer-prompt.md`, `task-reviewer-prompt.md`, scripts `sdd-workspace` /
  `task-brief` / `review-package`), `requesting-code-review/code-reviewer.md`,
  `verification-before-completion`, `systematic-debugging`, `writing-skills`
  (+ `testing-skills-with-subagents.md`, `persuasion-principles.md`).
