---
title: "Audit d'adaptabilité — Framework ULK → Hermes Agent"
date: 2026-06-28
tags: [hermes, ulk, transposition, adaptation, architecture, audit]
status: active
supersedes: ../../../brucinator-hermes/archives/transposition-ulk-hermes.md
---

# 🔄 Audit d'adaptabilité — Framework ULK → Hermes Agent

> **Objet** : déterminer si (et comment) le framework ULK (78 agents Claude Code) est adaptable à **Hermes Agent**, l'agent autonome qui opère sur le vault Obsidian `mdr-vault`.
> **Commande** : `bruce — analyse le framework pour voir si on peut l'adapter à hermes ; génère les cards et l'audit`.
> **Remplace** : `brucinator-hermes/archives/transposition-ulk-hermes.md` (2026-05-31, rédigé par DeepSeek V4 Flash, basé sur « 84 agents » — roster obsolète, mapping superficiel).

---

## 1. Verdict

**Oui, adaptable — mais en sélection, pas en copie 1:1.**

ULK et Hermes ne partagent pas le même modèle d'exécution. ULK orchestre des **agents** (fichiers Markdown invocables) via un pipeline `DEFINE → PLAN → BUILD → VERIFY → REVIEW → SHIP` piloté par Bruce, le tout installé par un CLI Go. Hermes est un **agent autonome** qui charge des **skills** (`SKILL.md`), délègue via `delegate_task`, et s'auto-déclenche par `cron`, en opérant sur un vault Obsidian (structure PARA).

Ce qui se transpose : **l'ossature d'orchestration** (pipeline, routeur, task-runner, checkpoint) et la **mémoire-vault** (où Hermes a même un avantage natif). Ce qui ne se transpose pas : tout ce qui suppose un projet logiciel web/mobile à builder/déployer (frontend, deploy, mobile Android, tests E2E).

**Sur 78 agents ULK** : **27** donnent lieu à un card d'adaptation (par port, adaptation, ou fusion), **51** sont écartés (hors domaine vault/dev-perso). Détail en §4.

---

## 2. Les deux modèles, primitive par primitive

| Primitive ULK | Équivalent Hermes | Traduction |
|---|---|---|
| **Agent** (`agents/NN-nom.md`, frontmatter `name/description/tools/model/phase`) | **Skill** (`SKILL.md`, frontmatter `name/description/version/platforms/metadata.hermes.tags`) | 1 agent → 1 skill. La `description` ULK (signal d'auto-routing) devient `description` + `metadata.hermes.tags`. |
| **Bruce** (orchestrateur entry-point, route 77 agents) | **Skill router** + `delegate_task` | Détection d'intention → chargement du sous-ensemble de skills pertinent. |
| **Pipeline** (6 phases) | **Séquence de skills** chargée dans l'ordre | Une phase = un bundle de skills + un modèle cible. |
| **Task tool** (spawn sous-agent) | **`delegate_task`** | Délégation concurrente native Hermes. |
| **`/schedule` / routine (53)** | **`cron`** | Hermes a déjà le cron natif — port quasi gratuit. |
| **Mémoire persistante** (`~/.claude/agent-memory-local/<agent>/MEMORY.md`) | **Vault PARA** (`07_Hermes`, `.remember/`) | Hermes écrit dans le vault Obsidian — *avantage natif* sur ULK. |
| **CARD.md / docs/backlog** (Faru) | **Notes Markdown frontmatter** (`mdr-vault`) | Format quasi identique (frontmatter YAML + corps Markdown). |
| **CLI Go (`ulk install`)** | **Skill curator** (`skills/.curator_state`, `.bundled_manifest`) | Hermes a déjà un système de curation de skills. |
| **Modèles** (opus/sonnet/haiku) | Modèle de session Hermes | ⚠️ orchestration + task-runner exigent Sonnet 4+/Opus. DeepSeek V4 Flash insuffisant (cf. transposition 2026-05-31). |

`★ Insight ─────────────────────────────────────`
La mémoire est le point où Hermes **dépasse** ULK plutôt que de le rattraper : ULK simule une mémoire de vault (fichiers `MEMORY.md` plats par agent) ; Hermes *vit dans* un vault Obsidian structuré. Le skill `vault-memory` (ex-lovecraft) n'est donc pas un portage défensif mais une amplification — d'où sa priorité P0.
`─────────────────────────────────────────────────`

---

## 3. Traductions architecturales clés

1. **Agent → Skill.** Chaque agent ULK retenu devient un `SKILL.md` rangé dans une catégorie `skills/<cat>/`. Le frontmatter ULK (`phase`, `model`, `tools`) se replie sur `metadata.hermes` (`tags`, `related_skills`, modèle conseillé en commentaire).

2. **Orchestrateur → Router.** Bruce (et les 5 modes de blackemperor) deviennent un skill `orchestrator-router` qui : détecte l'intention, charge le bon bundle de skills, séquence les phases via `delegate_task`. Pas de menu interactif — Hermes est autonome.

3. **Pipeline → bundles de phases.** `DEFINE→SHIP` devient une table de bundles (`define: [spec-writer, engineering-advisor]`, `build: [task-runner]`, `verify: [checkpoint, verify-conformance]`…), chargés en séquence.

4. **Persistance → vault.** Tout état (progression task-runner, patterns checkpoint, diagnostics) s'écrit en notes Markdown dans `07_Hermes/`, pas dans des fichiers cachés — diffable, requêtable par Obsidian Bases.

5. **`/schedule` → cron.** Les routines ULK (checkpoint daily, audit weekly) deviennent des cronjobs Hermes — primitive déjà présente, ports les moins chers.

---

## 4. Classification des 78 agents

Légende : **PORT** = port quasi tel quel · **ADAPT** = concept transposable, réécriture skill/vault · **MERGE** = plusieurs agents → 1 skill · **SKIP** = hors domaine Hermes (pas de card).

### Orchestrators (7)
| Agent ULK | Verdict | Skill Hermes cible | Note |
|---|---|---|---|
| bruce (25) | ADAPT | `orchestrator-router` | Routeur d'intention + delegate_task |
| blackemperor (18) | MERGE | `orchestrator-router` | Ses 5 modes deviennent des presets du router |
| lovecraft (47) | ADAPT | `vault-memory` | **Fit natif** vault Obsidian |
| tony (50) | ADAPT | `engineering-advisor` | Conseil stack/archi |
| thor (74) | MERGE | `overnight-exec` | delegate_task + cron |
| loki (75) | MERGE | `overnight-exec` | delegate_task + cron |
| obiwan (61) | SKIP | — | CPO/stratégie produit — hors vault (optionnel indiebuilder) |

### Documentation (4)
| Agent | Verdict | Skill | Note |
|---|---|---|---|
| shuri (01) | ADAPT | `spec-writer` | Spec/todo → notes vault |
| strange (16) | ADAPT | `reverse-doc` | Reconstitue doc depuis code |
| agamotto (17) | SKIP | — | Design system Figma — pas de design vault |
| georges (71) | SKIP | — | Production vidéo — niche |

### Audit & Quality (15)
| Agent | Verdict | Skill | Note |
|---|---|---|---|
| sargeras (45) | ADAPT | `project-audit` | Audit 10 axes |
| vision (05) | ADAPT | `code-audit` | Audit code étendu |
| ed209 (52) | ADAPT | `security-audit` | OWASP, secrets |
| harper (38) | MERGE | `adversarial-review` | Review adversariale |
| harvey | MERGE | `adversarial-review` | Jury 2 juges |
| benjamin (64) | PORT | `devils-advocate` | Raisonnement pur, aucun code |
| hardcode | PORT | `hardcode-scan` | Scan secrets/magic values |
| picsou (56) | ADAPT | `cost-audit` | Hermes a un VPS Hostinger |
| feedback-loop | SKIP | — | Nécessite infra session ULK |
| a11y-auditor (06) | SKIP | — | A11y web |
| agathe (60) | SKIP | — | DA / design system |
| alex (59) | SKIP | — | Musitech Laravel |
| amiral (41) | SKIP | — | Généralisabilité open-source |
| astride (40) | SKIP | — | Dynamiques d'équipe / roast |
| frodo (62) | SKIP | — | Audit UX générationnel |
| minitel (67) | SKIP | — | UX writing (optionnel produit) |

### Session Workflow (9)
| Agent | Verdict | Skill | Note |
|---|---|---|---|
| task-runner (04) | ADAPT | `task-runner` | **Gap historique #1** |
| 2b3 (08) | ADAPT | `checkpoint` | **Gap historique #2** |
| robocop (11) | ADAPT | `fix-errors` | **Gap historique #3** |
| godspeed (00) | PORT | `diagnostic` | Scan read-only |
| gandalf (34) | ADAPT | `context-hygiene` | Hygiène contexte |
| verify (65) | ADAPT | `verify-conformance` | Spec ↔ code |
| doc-reset | ADAPT | `doc-repair` | Réparation doc |
| ci-guard (54)¹ | ADAPT | `ci-fix` | **Gap #4** (Hermes a skill github) |
| jean-claude (76) | SKIP | — | Triage issues (Hermes a déjà github skill) |
| xavier (57) | SKIP | — | Vérif comptes — mineur |

### Mobile (3)
| Agent | Verdict | Skill | Note |
|---|---|---|---|
| isaac (27) | MERGE | `apple-dev` | **Mathieu code en Swift** |
| happy (49) | MERGE | `apple-dev` | Design d'API |
| andreide (48) | SKIP | — | Android/Flutter — pas la stack Mathieu |

### Sync (3)
| Agent | Verdict | Skill | Note |
|---|---|---|---|
| bifrost (21) | MERGE | `sync-external` | Notion |
| brigitte (24) | MERGE | `sync-external` | Comms/changelog |
| vinci | SKIP | — | Claude Design files |

### Stack Analyzers (6) → 1 skill
| Agents | Verdict | Skill | Note |
|---|---|---|---|
| analyze-astro/next/nuxt/spip/swiftui | MERGE | `stack-analyze` | Détection composants multi-stack |

### Routines (2)
| Agent | Verdict | Skill | Note |
|---|---|---|---|
| routine (53) | PORT | `routine-builder` | **Cron natif Hermes** — port quasi gratuit |
| ci-guard (54)¹ | ADAPT | `ci-fix` | (compté en Session Workflow) |

### Deploy (6), Tests (2), Frontend (4), VPS (17)
| Bloc | Verdict | Skill | Note |
|---|---|---|---|
| deploy-* (6) | SKIP | — | Aucun déploiement d'app web dans le vault |
| test-e2e / test-unit (2) | SKIP | — | Aucune app sous test (optionnel projets dev) |
| brique / khadgar / stark / visual-auditor (4) | SKIP | — | UI web — hors domaine |
| vps-* (17) | MERGE | `vps-pipeline` | **1 skill pour 17** — Hermes a déjà `hostinger-vps-optimizer` (~80%) |

> ¹ ci-guard apparaît dans deux catégories du registry ; compté une seule fois (skill `ci-fix`).

**Récapitulatif** : 27 cards (5×P0, 6×P1, 10×P2, 6×P3) couvrant les agents PORT/ADAPT/MERGE. 51 agents SKIP, dont les fusions absorbent 17 (VPS) + 6 (analyze) + 2 (sync) + 2 (mobile) + 2 (overnight) + 2 (adversarial) — **aucun agent adaptable n'est silencieusement coupé** (règle ULK : pas de cap silencieux).

---

## 5. Gaps de la transposition 2026-05-31 — comblés

Le document d'origine listait 6 gaps « sans équivalent Hermes ». Statut après cet audit :

| Gap 2026-05-31 | Card 2026-06-28 | Priorité |
|---|---|---|
| Task-Runner complet | `task-runner` | **P0** |
| Robocop (fix multi-errors) | `fix-errors` | P1 |
| CI-Guard | `ci-fix` | P2 |
| Lovecraft (mémoire vault) | `vault-memory` | **P0** |
| Marketing-Maestro | *(absorbé)* `sync-external` | P3 |
| Brique (Figma→shadcn) | SKIP | — (hors domaine) |

---

## 6. Roadmap phasée — index des 27 cards

Toutes dans `docs/backlog/2026-06-28-SPEC-HERMES-<SLUG>/CARD.md`, rattachées à l'épic
`docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md`.

### P0 — Ossature (à faire en premier)
| Slug | Source ULK | Effort |
|---|---|---|
| `PIPELINE` | concept pipeline + bruce phases | L |
| `ORCHESTRATOR-ROUTER` | bruce (25) + blackemperor (18) | L |
| `TASK-RUNNER` | task-runner (04) | M |
| `CHECKPOINT` | 2b3 (08) | M |
| `VAULT-MEMORY` | lovecraft (47) | L |

### P1 — Cœur opérationnel
| Slug | Source | Effort |
|---|---|---|
| `DIAGNOSTIC` | godspeed (00) | S |
| `FIX-ERRORS` | robocop (11) | M |
| `SPEC-WRITER` | shuri (01) | M |
| `PROJECT-AUDIT` | sargeras (45) | M |
| `ROUTINE-BUILDER` | routine (53) | S |
| `VPS-PIPELINE` | 17 agents VPS | M |

### P2 — Qualité & extension
| Slug | Source | Effort |
|---|---|---|
| `CONTEXT-HYGIENE` | gandalf (34) | S |
| `CI-FIX` | ci-guard (54) | M |
| `VERIFY-CONFORMANCE` | verify (65) | M |
| `CODE-AUDIT` | vision (05) | M |
| `SECURITY-AUDIT` | ed209 (52) | M |
| `ADVERSARIAL-REVIEW` | harper (38) + harvey | M |
| `DEVILS-ADVOCATE` | benjamin (64) | S |
| `ENGINEERING-ADVISOR` | tony (50) | M |
| `APPLE-DEV` | isaac (27) + happy (49) | L |
| `OVERNIGHT-EXEC` | thor (74) + loki (75) | M |

### P3 — Confort & niche
| Slug | Source | Effort |
|---|---|---|
| `DOC-REPAIR` | doc-reset | S |
| `HARDCODE-SCAN` | hardcode | S |
| `COST-AUDIT` | picsou (56) | S |
| `REVERSE-DOC` | strange (16) | M |
| `STACK-ANALYZE` | analyze/* (6) | M |
| `SYNC-EXTERNAL` | bifrost (21) + brigitte (24) | M |

---

## 7. Risques & recommandations

1. **Modèle.** L'orchestration et le task-runner exigent **Sonnet 4+ ou Opus**. DeepSeek V4 Flash convient aux routines simples (checkpoint, diagnostic, monitoring) mais pas au raisonnement multi-étapes. Router par tâche (cf. policy modèle ULK : haiku=scan, sonnet=audit ciblé, opus=orchestration ouverte).

2. **Ordre d'implémentation conseillé** : `vault-memory` + `task-runner` + `checkpoint` (le triptyque qui rend Hermes immédiatement plus utile au quotidien), puis `orchestrator-router` + `pipeline` (l'ossature), puis le reste par priorité.

3. **Ne pas sur-porter.** Résister à la tentation de cloner les 78 agents. La règle d'or ULK (« un nouvel agent n'entre que si un manque est prouvé ») s'applique à Hermes : chaque skill ajoutée doit gagner sa place par un usage réel. Les 51 SKIP sont un choix, pas un oubli.

4. **Format vault.** Réutiliser le format CARD.md/frontmatter Obsidian côté Hermes (état task-runner, rapports checkpoint) — diffable, requêtable, cohérent avec `mdr-vault`.

5. **Cron-first.** Les ports les moins chers (`routine-builder`, `diagnostic`, `checkpoint`) exploitent le cron natif Hermes : prioriser ces quick wins pour valider l'approche avant l'ossature lourde.

---

*Audit produit par Bruce (ULK) — 2026-06-28. Cards générées dans `docs/backlog/`.*
