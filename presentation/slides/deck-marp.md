---
marp: true
theme: default
paginate: true
size: 16:9
header: 'ulk · 86 agents pour Claude Code'
footer: 'math.drouet · maj 2026-05-04'
title: ulk — framework Claude Code
description: Présentation du framework ulk, 86 agents IA spécialisés
auteur: math.drouet
date: 2026-05-04
export: pptx-pdf
sources:
  - CLAUDE.md
  - framework/agents/registry.json
  - framework/agents/_shared/managed-agents-protocol.md
  - framework/agents/_shared/local-llm-protocol.md
---

<!--
Export :
  marp deck-marp.md --pptx
  marp deck-marp.md --pdf
Compatible Slidev également (frontmatter à adapter).
-->

# ulk

## 86 agents IA spécialisés pour Claude Code

math.drouet · maj 2026-05-04

---

## Plan

1. Le problème
2. Claude Code, expliqué
3. Anatomie d'ulk
4. **Présentation des 86 agents** (moment dédié)
5. 3 use cases
6. Superpouvoirs cachés
7. Vie quotidienne
8. Avantages, limites
9. Démarrer

---

## Le problème

Claude Code, livré seul, est puissant mais générique.

Sur un projet réel, on répète :

- Diagnostics (état repo, stack, tests, CI).
- Audits (sécu, a11y, dette, coûts).
- Pipelines de doc (spec → todo → README).
- Vérifications avant commit / release.
- Triage des issues entrantes.

→ contexte gaspillé · résultats variables · dépendant de la mémoire humaine.

---

## La proposition d'ulk

**Un agent par tâche.** 86 agents.

Chaque agent est :

- un fichier Markdown dans `framework/agents/`
- un protocole d'invocation (`/ulk:nom-agent` + alias langage naturel)
- une catégorie (orchestrators, audit, docs, session, frontend, …)
- une phase (define, plan, build, verify, review, ship, orchestrator)

Source : `framework/agents/registry.json` — `count: 86`

---

## Claude Code, brièvement (1/3)

Outil CLI Anthropic. Délégation de tâches de codage depuis le terminal.

Briques fondamentales :

- **contexte** (limité, à protéger, dérive après 50 %)
- **outils** (Read, Write, Edit, Bash, Glob, Grep, Task)
- **sub-agents** (contexte propre, retournent une synthèse)
- **slash-commands** (`/clear`, `/compact`, `/rewind`)

---

## Claude Code, brièvement (2/3)

- **skills** : dossiers `SKILL.md` lus avant exécution
- **plugins** : bundles installables (skills + commandes + MCP)
- **MCP** (Model Context Protocol) : Figma, Linear, Notion, Vercel, Cloudflare
- **Managed Agents** (beta) : sessions cloud Anthropic, sans machine locale (`ulk ma <agent>`)
- **LLM locaux** (apfel macOS 26+ + ollama gemma3:1b) : micro-tâches gratuites, 0 token Claude

Règle ulk : **CLI > MCP**. CLI dispo → 0 token réseau.

---

## Claude Code, brièvement (3/3)

CLIs obligatoires depuis 2026-04-29 dans ulk :

| CLI | Rôle |
|---|---|
| `notesmd-cli` | vault Obsidian headless (Yakitrak, Go MIT) |
| `defuddle` | extraction Markdown du web (kepano, MIT) |
| `pandoc` | conversions docx/pdf/rst/epub/odt/tex |
| `rtk` | compression sorties verbose (-60 à -90 % tokens) |

---

## Les 4 règles d'hygiène de contexte

| Règle | Quand |
|---|---|
| 1. `/rewind` au lieu de corriger | Claude part en dérive |
| 2. `/clear` quand on change de tâche | Nouvelle tâche = nouvelle session |
| 3. Sub-agents pour explos lourdes | Évite saturation |
| 4. `/compact` proactif à 50-60 % | Avant le compact auto à 80 % |

Source : `.claude/rules/session-practices.md` · Audit : agent gandalf (34) · Skill `/context-audit` (score 0-100).

---

## Anatomie d'ulk

```
framework/
├─ agents/              86 fichiers .md
├─ managed-agents/      5 agents portés Anthropic beta
├─ accountability/      audit trail PostToolUse
├─ packages/            core (TS), status-board
├─ schemas/             JSON Schemas partagés
├─ cheatheet/           générateur doc (zéro dép)
├─ community-skills/    Figma, Swift, Flutter, kepano, symbols, caveman
├─ cli/                 CLI Go v5 (binaire `ulk`)
├─ tests/               golden file tests
└─ tools/               cli-registry, llm-local, linear, accountability-report
install.sh              wrapper mince → exec ulk install
CLAUDE.md               instructions du repo
```

---

## Catégories d'agents

```
orchestrators · docs · audit · session · mobile
sync · routines · analyze · deploy · test · frontend · vps
```

**12 catégories. 86 agents. 7 phases.**

Phases : `define · plan · build · verify · review · ship · orchestrator`

Grille : `framework/agents/_shared/phase-grid.md`

---

# Présentation des agents

(le moment dédié)

---

## Vue d'ensemble — top 10 + nouveautés

| # | Agent | Catégorie | Rôle |
|---|---|---|---|
| 25 | Bruce | orchestrators | Orchestrateur principal (point d'entrée) |
| 00 | Godspeed | session | Diagnostic projet |
| 50 | Tony | orchestrators | Stack + archi + timing |
| 08 | 2b3 | session | Checkpoint commit |
| 45 | Sargeras | audit | Audit 10 axes |
| 01 | Shuri | docs | Pipeline doc |
| 11 | Robocop | session | Fix d'erreurs |
| 47 | Lovecraft | orchestrators | Mémoire Obsidian |
| 57 | Xavier | session | Vérif. contexte |
| 56 | Killbill | audit | Cost killer |
| **63** | **jean-claude** | **session** | **Triage Issues + Linear (NOUVEAU)** |
| **58** | **Stark** | **frontend** | **Design system** |

---

## Bruce (25) — point d'entrée

```
/ulk:bruce
```

1. Détecte l'état du projet
2. Appelle Godspeed pour diagnostic
3. Route vers les agents adaptés (Tony, Shuri, Sargeras, …)

**Origine** : second prénom du chien de l'auteur (qui s'appelle aussi *Ulk*).

→ Le seul agent à connaître pour démarrer.

---

## Godspeed (00) — diagnostic

```
/ulk:godspeed
```

Scanne stack, état (greenfield/prod), tests, CI, doc, fichiers clés, CLIs disponibles, LLM locaux.

**Origine** : groupe post-rock canadien *Godspeed You! Black Emperor*.

Sous-agent de Bruce. Cloud routine recommandée : weekly Monday matin.

---

## Tony (50) — engineer-in-chief

```
/ulk:tony
```

Brief → questionnaire → recommandation chiffrée :

- stack
- architecture
- timing (estimation phases)

Modes : from-scratch · audit stack existante.
Handoff auto vers Stark (design) puis Shuri (doc).

**Origine** : non confirmée. Note : **PAS Iron Man** (Stark 58 occupe ce namespace).

---

## Shuri (01) — pipeline doc

```
/ulk:shuri
```

- `docs/spec.md` (frontmatter Obsidian + wikilinks + callouts)
- `docs/todo.md` (plugin Obsidian Kanban)
- sync vers `CLAUDE.md` et `README.md`

**Origine** : princesse du Wakanda, génie scientifique qui documente tout (*Black Panther* Marvel).

→ doc cohérente sans effort manuel.

---

## Sargeras (45) — audit 10 axes

```
/ulk:sargeras
```

Sécurité · Performance · Archi · Tests · Doc · Code quality · CI/CD · A11y · Coûts · Conformité

Sortie : rapport Markdown avec scores 0-100 + violations + priorités.

**Origine** : Titan déchu, *Warcraft* / Blizzard.

→ Recommandé en routine cloud hebdo. Disponible aussi en Managed Agent : `ulk ma sargeras`.

---

## 2b3 (08) — checkpoint

```
/ulk:2b3
```

- typecheck strict, lint, tests, scan secrets
- `docs/todo.md` mis à jour (Kanban Obsidian)
- mémoire capturée (vault) via Lovecraft
- **message de commit via LLM local apfel/ollama → 0 token Claude**

**Origine probable** : boy band français *2 Be 3* (refrain *« Partir un jour, sans retour »*).

Avant tout `/clear`.

---

## Killbill (56) — cost killer

```
/ulk:killbill           # dry-run
/ulk:killbill --execute # killswitch réel
```

Audite Vercel + GitHub + Neon. Chiffre le gaspillage. Exécute pause/suppression.

**Origine** : *Kill Bill* (Tarantino), liste de cibles traquée chirurgicalement.

→ Audit mensuel recommandé.

---

## Xavier (57) — contexte de travail

```
/ulk:xavier
```

Vérifie : repo · comptes (GitHub, Vercel, npm) · machine · restrictions.

Hook opt-in `--with-xavier-hook` → carte contexte au démarrage de session, **0 token Claude**.

**Origine** : Professeur Charles Xavier (*X-Men* Marvel), télépathe qui lit les esprits.

---

## Lovecraft (47) — mémoire entre sessions

```
/ulk:lovecraft memory capture     # MEMORY.md → vault
/ulk:lovecraft memory distribute  # vault → CLAUDE.md
/ulk:lovecraft memory surface     # résumé read-only
```

Auto-intégré : 2b3 capture · Godspeed surface · Gandalf audite santé.

**Origine** : H.P. Lovecraft, livres interdits / vaults de connaissance.

Disponible aussi en Managed Agent : `lovecraft-memory-capture` (cron daily 8 h).

---

## Robocop (11) — fix d'erreurs

```
/ulk:robocop
```

Détective et fixer : runtime errors, compilation, test failures, lint violations.

**Origine** : *RoboCop* (Verhoeven, 1987). Sa version « brutale » est ED-209 (52, audit sécu).

Cloud routine : trigger `check_suite.completed (failed)` → auto-fix CI rouge.

---

## Strate 2026 — agents récents

| # | Agent | Strate | Rôle |
|---|---|---|---|
| 58 | **Stark** | design (génération) | Design system depuis brief/URL/codebase |
| 59 | Alex | musitech | Conseil Laravel + IA + APIs musicales |
| 60 | Agathe | design (garante) | Goût, design system, mise en page |
| 61 | mdr | produit | Senior Product Strategist (roadmap, LLM integration) |
| 62 | Frodo | UX | Audit générationnel 5 cohortes × 5 dimensions |
| 63 | **jean-claude** | support | Triage GitHub Issues + Linear |

---

## Stark (58) — designer-en-chef

```
/ulk:stark
```

Brief / URL / screenshots / codebase → design system complet via skill **Hue**.

Sortie :

- `design-model.yaml` (palette, typo, espacement, radii)
- `tokens.css`
- 6 composants prévisualisés en HTML statique
- Handoff vers Brique (01 frontend) pour implémentation

→ Démontré dans le use case `Insta → Astro` (vidéo).

---

## jean-claude (63) — support virtuel · NOUVEAU

```
/ulk:jean-claude
```

Triage et réponse aux issues entrantes depuis Claude Code :

- **GitHub Issues** via `gh issue list` / `gh issue view`
- **Linear** via `framework/tools/linear.sh` (fallback MCP)

Catégorise (bug / feature / question / support), suggère labels, propose réponses.

**Origine probable** : Jean-Claude Van Damme — le « héros prêt à intervenir ».

Idéal en cloud routine `daily 09:00` ou webhook GitHub `issues.opened`.

---

## Hors top 10 — à connaître

- **Strange (16)** — reverse doc + reverse-engineering de prompts (*Doctor Strange*)
- **Blackemperor (18)** — multi-modes (audit, legacy, release, review, ship) — *Godspeed You! Black Emperor*
- **ED-209 (52)** — audit sécu OWASP top 10 (*RoboCop*)
- **Gandalf (34)** — gardien des 4 règles d'hygiène (*Le Seigneur des Anneaux*)
- **Routine (53)** — architecte cloud routines
- **CI Guard (54)** — CI/CD auto-fix
- **Bifrost (21)** — sync Linear/Notion/GitHub (*Asgard / Thor*)
- **Rodin (46)** — méthode socratique (*Le Penseur*)
- **mdr (61)** — Senior Product Strategist
- **Frodo (62)** — auditeur générationnel UX

---

## Managed Agents · sessions cloud Anthropic

```bash
ulk install --with-managed-agents
ulk ma sargeras "Audit le repo — 10 axes, rapport dans docs/audits/"
ulk ma ed209   "Audit sécurité — OWASP top 10"
```

5 agents portés : `ed209` · `sargeras` · `2b3` · `ci-guard` · `lovecraft-memory-capture`.

Triggers : cron + webhook GitHub `check_run`.

→ Audit nocturne hebdo sans laisser une machine ouverte.

---

## LLM locaux · 0 token Claude sur les micro-tâches

| Tool | Plateforme | Usage |
|---|---|---|
| **apfel** | macOS 26+ Apple Silicon | Fichiers <4K tokens, latence ~1 s |
| **ollama gemma3:1b** | Multiplateforme | Diffs <128K ctx |

Agents bénéficiaires : 2b3, godspeed, ci-guard, shuri, task-runner.

**Gain mesuré** : ~355 à 795 output tokens/session + latence (apfel ~1 s vs Claude 2-5 s par micro-tâche).

Helpers : `framework/tools/llm-local.sh` · Spec : `_shared/local-llm-protocol.md`

---

## Use case 1 — Insta → Astro blog (1 prompt)

```
/ulk:bruce je veux construire un outil qui transforme un compte
Instagram en blog Astro déployable. Brief, archi, design system
depuis le visuel du compte, code, audit, déploiement. Tu pilotes.
```

Enchaînement automatique :

```
Bruce → Godspeed → Tony → Stark → Shuri → project-decomposer
→ implémentation → 2b3 → Sargeras → Killbill → Xavier → vercel --prod
→ Routine 53 + Managed Agents (cloud autonomes)
```

→ Vidéo de démo : ~24 min.

---

## Use case 2 — Audit projet existant

```
/ulk:bruce          # cartographie
/ulk:strange        # doc reverse depuis le code
/ulk:sargeras       # audit 10 axes (ou ulk ma sargeras)
/ulk:ed209          # audit sécu OWASP (ou ulk ma ed209)
/ulk:killbill       # audit coûts cloud (dry-run)
/context-audit      # token waste + santé contexte
/ulk:frodo          # audit générationnel UX (si front public)
/ulk:blackemperor   # synthèse audit
/ulk:shuri          # pousse les fixes dans todo.md
```

---

## Use case 3 — Workflow quotidien

**Matin (30 s, 3 commandes)**

```
/ulk:xavier
/ulk:lovecraft memory surface
/ulk:godspeed
```

**Pendant**

- 1 tâche / session
- sub-agents pour explos lourdes
- `/compact` proactif à 50-60 %
- Robocop si erreur

**Soir**

```
/ulk:2b3        # commit via ollama, 0 token Claude
/clear
```

---

## Cloud routines

Sessions autonomes sans machine locale (agent Routine 53 + Managed Agents).

| Trigger | Agent |
|---|---|
| daily 18 h | 2b3 (checkpoint) |
| weekly Mon | Godspeed + Sargeras (audit) |
| `check_suite.completed` failed | Robocop / CI Guard |
| daily 8 h | Lovecraft (surface mémoire) |
| daily 9 h | jean-claude (triage issues) |
| monthly | ED-209 (sécu) + Killbill (coûts) |

---

## Avantages chiffrés

| Levier | Gain mesuré |
|---|---|
| Context Mode (`--with-context-mode`) | -$8 à -$24/mois output tokens |
| LLM locaux (apfel + ollama) | -355 à -795 tokens/session |
| Skill `/symbols` (LSP TS) | -74 % tokens (signature de fonction) |
| Skill `/caveman` | -79 % tokens (rapports de phase) |
| `rtk proxy <cmd>` | -60 à -90 % tokens (output verbose) |

Plus : Accountability (audit trail), Knowledge Vault Loop (mémoire), 4 règles d'hygiène, vocabulaire partagé, zéro lock-in.

---

## Limites honnêtes

- Courbe d'apprentissage (86 agents, 12 catégories, 7 phases)
- Noms parfois opaques (Sargeras, 2b3 hors France)
- Dépendance à Claude Code (Anthropic)
- Coûts API Claude pas encore mesurés directement (ULK-184/185/186 backlog)
- Tests structurels uniquement (golden files)
- Communauté limitée (auteur unique)
- macOS-friendly avant tout (apfel macOS-only)

---

## Démarrer

```bash
brew install izo/tap/ulk
ulk install --audit-only        # rapport sans rien écrire
ulk install --with-managed-agents --with-accountability --with-context-mode
```

Diagnostic : `ulk doctor --fix`. Statut : `ulk status`.

Premier prompt : `/ulk:bruce` dans Claude Code.

Legacy : `git clone … && ./install.sh` (wrapper transitoire, supprimé en v5.1).

---

## Pour qui

- **Dév solo** : remplace le brain-dump quotidien par des agents reproductibles.
- **Équipe** : vocabulaire IA partagé (`/ulk:bruce`, `/ulk:sargeras`).
- **Tech lead** : audits récurrents en cloud routines + Managed Agents.
- **Création from-scratch** : Bruce → Tony → Stark → Shuri → project-decomposer.
- **Repo qui prend des issues** : jean-claude triage, propose, répond.

---

## Quand passer son chemin

- Pas Claude Code (Cursor, Copilot, Aider)
- Très débutant Claude Code (apprendre `/clear`, `/compact`, sub-agents avant)
- Code privé sensible sans politique d'usage IA externe
- Besoin de déterminisme strict (audits SOC2)
- Projet de 200 lignes (overhead non justifié)

---

## Ce qu'ulk n'est pas

- Pas un fork de Claude Code.
- Pas un produit fermé.
- Pas une dépendance lourde.
- Pas une plateforme cloud (Managed Agents = infra Anthropic).

Surcouche Markdown + binaire Go natif. Tout est dans `~/.claude/` après `ulk install`. MIT.

---

## Ressources

- Repo + doc : `https://izo.github.io/ulk/`
- Install : `brew install izo/tap/ulk`
- Registre agents : `framework/agents/registry.json`
- Skill audit contexte : `/context-audit`
- Mastery tips : `framework/agents/_shared/claude-code-mastery.md`
- 6 billets de blog complémentaires : `presentation/blog/01..06`

---

## Merci

Questions ?

`math.drouet@gmail.com`
