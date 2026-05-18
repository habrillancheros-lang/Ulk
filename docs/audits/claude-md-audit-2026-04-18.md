---
title: Audit CLAUDE.md — ulk
date: 2026-04-18
agent: 42-claude-md-optimizer
scope: /CLAUDE.md + /agents/CLAUDE.md
grading: /claude-md-improver (100pts, A-F)
---

# Audit CLAUDE.md — 2026-04-18

Audit conduit selon la grille officielle `/claude-md-improver` (Commands 20 · Architecture 20 · Non-obvious 15 · Conciseness 15 · Currency 15 · Actionability 15) + métriques ulk (taille, rules/, imports, drift).

## 1. `/CLAUDE.md` (racine)

**Taille** : 173 lignes · ~1 950 tokens estimés · 6 sections H2 principales.

### Scoring /100

| Catégorie | Note | Commentaire |
|-----------|-----:|-------------|
| Commands (20) | 17 | Blocs bash exacts (install.sh + cheatheet generators). Manque : `node --test` sur packages (voir `.claude/rules/packages.md`). |
| Architecture (20) | 17 | Layout monorepo listé L9-14. Manque mention explicite de `agents/{orchestrators,docs,audit,session,mobile,sync,routines,frontend,analyze,deploy,test,vps,specials}` alors que ces dossiers existent. |
| Non-obvious (15) | 12 | Bonne capture : apfel (L60), CLI>MCP (L57), ulk.png optim (L169), `ULK-020 done` (L169). |
| Conciseness (15) | 11 | Tables plugins/figma/routines/skills lisibles mais **3 blocs verbeux** (L46-53 Community Skills paragraphe dense, L60 apfel sur 1 ligne géante, L152-160 Routines table). |
| Currency (15) | 9 | **Drift** : L7 "45+ agents" alors que `agents/**/*.md` = 56 agents. L73 "prochain: 56" désynchro avec rule `.claude/rules/agents-authoring.md` L84 "Prochain disponible: **53**". |
| Actionability (15) | 13 | Références path-specific claires (L99-106). |

**Score total : 79/100 — Grade B**

### Drift vs code

- **L7** — `45+ specialized AI agents` : réel = 56 (comptage `find agents -name '*.md'` = 130 fichiers, 56 agents uniques). Le site/README mentionne 45 aussi mais le registry.json est l'autorité.
- **L73** — `prochain: **56**` contredit `.claude/rules/agents-authoring.md:84` → `Prochain disponible: **53**`. Ce dernier n'a pas été mis à jour après l'ajout de 53-routine, 54-ci-guard, 55-context-audit (voir `agents/session/` + `agents/audit/`).
- **L69** — Liste "Context Audit (55)" présente ici, mais **absente de `agents/CLAUDE.md` tableau L32-67**.
- **L71** — Liste `specials/ (quarantaine, vide)` : vérifié, dossier présent. OK.
- **L169** — `ULK-020 done` = fix one-shot déjà appliqué → à retirer (guideline officielle "Ne PAS ajouter : Fixes one-shot déjà appliqués").

### Redondances avec `.claude/rules/*`

- **L18-29 commandes** : `node cheatheet/generate-unified-docs.js` dupliqué dans `.claude/rules/cheatheet.md:14`. Candidat extraction → laisser juste `cheatheet/` dans le bullet L13.
- **L16-44** (Essential Commands + Options install.sh) : OK pour le root CLAUDE.md, mais les commandes packages (ex: `node --test packages/status-board/tests/*.test.js`) présentes uniquement dans `.claude/rules/packages.md` — cohérent, pas de doublon sur ce point.
- **L127-143 Skills Figma** : table redondante avec `agents/_shared/figma-protocol.md` (ligne 130 pointe déjà vers ce fichier). → candidat @import ou suppression table.

### Candidats @imports

| Bloc actuel | Remplacer par |
|-------------|---------------|
| L46-53 Community Skills paragraphe | `@agents/_shared/skills-bundles.md` (à créer) ou simple bullet + lien |
| L108-125 Plugins Officiels (table 9 lignes) | `@agents/_shared/plugins-protocol.md` (déjà référencé L111) |
| L127-143 Skills Figma table | `@agents/_shared/figma-protocol.md` (déjà référencé L130) |
| L145-164 Cloud Routines table | `@agents/_shared/routines-protocol.md` (déjà référencé L148) |

→ Potentiel de réduction : **~60 lignes** (173 → ~115), restant sous le seuil 200.

### Top 5 actions

1. **Fixer drift count agents** (L7 + L73) : remplacer "45+" par "55+" et mettre `prochain: 56` dans rules/agents-authoring.md:84 (ou inverse, source unique de vérité).
2. **Retirer `ULK-020 done`** (L169) : fix one-shot terminé, ne doit pas rester.
3. **Convertir 3 tables en @imports** : Plugins (L113-123), Figma (L132-140), Routines (L152-160) → économie ~45 lignes.
4. **Condenser apfel L60** : ligne de 370+ caractères illisible → 2-3 bullets concis + lien protocole.
5. **Ajouter ligne "Agent numbering source of truth"** : pointer vers `agents/registry.json` pour éviter les doublons prochain-numéro avec rules/.

## 2. `/agents/CLAUDE.md`

**Taille** : 756 lignes · ~8 400 tokens estimés · 13 sections H2, 30+ H3.

### Scoring /100

| Catégorie | Note | Commentaire |
|-----------|-----:|-------------|
| Commands (20) | 10 | Pas de commandes bash exactes — c'est un répertoire d'agents. OK pour la nature du fichier mais faible sur la grille. |
| Architecture (20) | 14 | Tableaux détaillés (L32-67, L72-78, L86-90, L102-106, L118-120, L130-135). Très verbeux. |
| Non-obvious (15) | 11 | Bonne couverture Agent Teams (L188-238), separation shuri/brigitte/bifrost (L644-665), context protocol (L161-174). |
| Conciseness (15) | 3 | **756 lignes, 3,8x le seuil ulk de 200**. Énormes doublons avec registry.md (auto-généré) et agents-authoring.md. |
| Currency (15) | 5 | **Drift massif** (voir section dédiée). |
| Actionability (15) | 11 | Workflow patterns L248-461 utiles et actionnables. |

**Score total : 54/100 — Grade D**

### Drift vs code

- **L40** — `08-2b3.md` : réel = `agents/session/08-2b3.md`. Tous les paths du tableau L32-67 sont FAUX (sauf `audit/52-ed209.md` L64 qui est correct).
- **L42** — `11-robocop.md` : réel = `agents/session/11-robocop.md` (confirmé par rules/agents-authoring.md:90).
- **Agents manquants** du tableau "Available Agents" L32-67 :
  - **35-project-decomposer** (présent `agents/specials/35-project-decomposer.md`)
  - **36-marketing-maestro** (présent `agents/docs/36-marketing-maestro.md`)
  - **51-cutkiller** (présent `agents/audit/51-cutkiller.md`)
  - **53-routine** (présent `agents/routines/53-routine.md`)
  - **54-ci-guard** (présent `agents/routines/54-ci-guard.md`)
  - **55-context-audit** (présent `agents/audit/55-context-audit.md`)
- **L7** — `lightweight monorepo of 45+ specialized AI agents` : répété drift root. Réel = 56.
- **L607-615 MCP Servers** — exemple `enabledMcpjsonServers: ["shadcn"]` : à vérifier vs `.claude/settings.local.json` actuel (probable drift).
- **L711** — `opus (13 agents)` : liste L712-725 contient 14 entrées → incohérence.
- **L28** — `Référence complète et auto-générée : agents/registry.md` — cette ligne reconnaît que le tableau L32-67 est doublon du registry auto-généré.

### Redondances avec `.claude/rules/*`

- **L568-604 "Creating New Agents"** ⇔ `.claude/rules/agents-authoring.md` entier (qui est plus à jour + path-specific sur `agents/**/*.md`). → **Supprimer L568-604**, remplacer par `Voir .claude/rules/agents-authoring.md`.
- **L463-481 Stack Detection patterns** ⇔ `agents/_shared/stack-detection.md` (référencé en passant). → remplacer par `@agents/_shared/stack-detection.md`.
- **L161-174 Context Protocol** ⇔ `agents/_shared/context-protocol.md`. → @import.
- **L188-238 Agent Teams** ⇔ `agents/_shared/agent-teams.md` (référencé L238). → @import, garder 2-3 lignes de résumé.
- **L139-159 Shared Architecture table** ⇔ listing auto-lisible dans `agents/_shared/`. → candidat suppression.
- **L485-553 "Key Agent Capabilities"** ⇔ chaque agent documente déjà ses modes dans sa propre description/body. → candidat suppression.

### Sections @imports recommandées

| Section (lignes) | Remplacer par |
|------------------|---------------|
| L32-137 Available Agents (6 tableaux) | `@agents/registry.md` (déjà auto-généré) |
| L139-238 Shared Architecture + Context + Teams | `@agents/_shared/README.md` (à créer) |
| L248-461 Agent Workflow Patterns | `@agents/_shared/workflows.md` (à créer) |
| L463-481 Stack Detection | `@agents/_shared/stack-detection.md` |
| L485-553 Key Agent Capabilities | supprimer (duplique les fichiers agents) |
| L568-604 Creating New Agents | `@.claude/rules/agents-authoring.md` |

→ Potentiel de réduction : **756 → ~120 lignes** (-84%).

### Top 5 actions

1. **Drift paths critique** (L32-67, L72-78, L86-90, L102-106) : tous les `NN-name.md` sont obsolètes (subfolders). → remplacer tout le bloc par `Voir agents/registry.md (auto-généré)`.
2. **Ajouter les 6 agents manquants** ou mieux supprimer le tableau et pointer registry.md (auto-cohérent via `generate-registry.cjs`).
3. **Extraire "Creating New Agents" (L568-604)** : doublon pur de `.claude/rules/agents-authoring.md` → supprimer + pointer.
4. **Déplacer workflow patterns (L248-461)** vers `agents/_shared/workflows.md` : 213 lignes extraites, garder 10 lignes de TL;DR.
5. **Convertir en fichier < 200 lignes** : le seuil ulk est dépassé 3,8×, ce qui consomme ~8,4K tokens à chaque session pour un contenu largement redondant avec registry.md + rules/ + _shared/.

## Synthèse

| Fichier | Lignes | Tokens est. | Score | Grade | Priorité |
|---------|-------:|------------:|------:|:-----:|----------|
| `/CLAUDE.md` | 173 | ~1 950 | 79/100 | B | Polish |
| `/agents/CLAUDE.md` | 756 | ~8 400 | 54/100 | D | Refonte |

**Action globale prioritaire** : `agents/CLAUDE.md` doit passer de D à B via extraction vers `registry.md` + `_shared/` + `rules/`. Gain estimé : -6 400 tokens par session Claude Code ouverte dans `agents/**`.

**Prochaine exécution** : après extraction + regen registry (`node cheatheet/generate-registry.cjs`).
