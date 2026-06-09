---
title: Justifications d'archivage — agent par agent (2026-06-09)
type: governance
status: final
author: bruce (25)
date: 2026-06-09
epic: 2026-06-01-milestone-consolidation-maturite
---

# Justifications d'archivage — 21 agents (révisé après remarques mainteneur)

> Chaque agent archivé est déplacé dans `framework/agents/_archived/`, conservé dans git.
> La réactivation est toujours possible : `git mv framework/agents/_archived/<file> framework/agents/<folder>/`

## Décisions du mainteneur (2026-06-09) — révision du plan initial

Le plan initial proposait 24 archivages. Après revue, **6 décisions** l'ont modifié :

| Agent | Décision | Statut final |
|-------|----------|--------------|
| **minitel (67)** | Transformé en **UX writing + audit UX** (parcours, friction) | ✅ ACTIF (élargi) |
| **hardcode (72)** | Conservé — vérifie données **mockées/hardcodées** (≠ secrets ed209) | ✅ ACTIF |
| **brigitte (24)** | Agent **persona** (cat. à part) — persona étoffé + comms externes | ✅ ACTIF (élargi) |
| **picsou (26) + killbill (56)** | **Fusionnés** en picsou (56) — agent coût unique | ✅ picsou (56) ACTIF |
| **rodin (46)** | Archivé, mais capacités socratiques **greffées sur benjamin (64)** | 📦 ARCHIVÉ (valeur transférée) |
| **alex (59), georges (71), astride (40)** | **Catégorie persona** — ne tombe pas sous la règle de doublon | ✅ ACTIFS |

> **Catégorie "agent persona"** (décision mainteneur) : alex, astride, agathe, brigitte (et cie)
> sont des agents à identité humaine forte. Ils constituent une **catégorie à part** qui
> n'est PAS soumise à la règle d'archivage par doublon fonctionnel. Leur valeur tient au
> persona, pas à la seule fonction.

**Résultat : 77 agents actifs** (98 − 21 archivés). Persona préservés, valeur de rodin et
killbill conservée par fusion. Voir [[archivage-roster-2026-06-09]] pour la répartition.

---

## Groupe C1 — Compensatoires (3 agents)

Ces agents corrigent une limite du modèle ou de la plateforme actuelle.
Classifiés `compensatory` dans l'audit de durabilité — leur obsolescence est garantie.

---

### `43-tools-checker` · tools-checker

**Rôle déclaré** : Vérifie l'état des CLI et Skills ulk installés sur la machine.

**Raison d'archivage** : La commande `ulk check` couvre exactement ce besoin depuis la CLI Go. Le hook `update-check.sh` (daily) remplace la partie "signaler les manquants". L'agent lui-même était un wrapper de `ulk check` — 0 logique propre. Classifiction `compensatory` dans durability-2026-06-09.md.

**Réactivation** : si `ulk check` est retiré ou si la CLI Go ne couvre plus les skills.

OK

---

### `55-context-audit` · context-audit

**Rôle déclaré** : Audite la configuration Claude Code pour détecter le token waste (MCP inutiles, CLAUDE.md bloaté, skills surdimensionnées).

**Raison d'archivage** : La skill `/context-audit` (bundlée par défaut) couvre exactement ce besoin — même logique, même output, sans l'overhead d'un agent. L'agent était un wrapper de la skill. Classifié `compensatory`. Gandalf (34) assure le monitoring de contexte en temps réel.

**Réactivation** : si la skill est retirée du bundle.

OK

---

### `63-code-graph` · code-graph

**Rôle déclaré** : "Navigate AST monorepo via Code Review Graph MCP — reduces token usage by −8.2×".

**Raison d'archivage** : Dépendance dure sur le MCP `code-review-graph` (optionnel, `--with-code-graph`). L'agent ne fonctionne pas sans le MCP installé. Dans une installation standard, il est silencieusement inutile. Vision (05) + les outils LSP couvrent la navigation AST. Classifié `compensatory`.

**Réactivation** : si code-review-graph devient une dépendance standard.

OK

---

## Groupe C2 — Doublons exacts (11 agents)

Ces agents ont un rôle entièrement absorbé par un agent du Tier A.

---

### `07-perf-auditor` · perf-auditor

**Rôle déclaré** : Audit complet de performance frontend et backend. Analyse bundle size, Core Web Vitals, requêtes DB.

**Doublon de** : Sargeras (45) — axe "Performance & scalabilité" inclus dans son audit 10 axes.

**Raison d'archivage** : Sargeras audit la perf dans le même pipeline que sécurité, architecture, dette tech — un audit isolé perf n'a de sens que si on veut un rapport perf seul. Dans ce cas, harper (66) mode adversarial ou un prompt direct sur sargeras couvre le besoin. Perf-auditor ne faisait rien que sargeras ne couvre.

OK

---

### `26-picsou` · picsou

**Rôle déclaré** : Estime les coûts d'hébergement et compare les providers (Vercel / Netlify / Fly / Neon / Supabase / AWS).

**Doublon de** : Killbill (56) — même périmètre cloud cost, avec en plus l'action "kill waste".

**Raison d'archivage** : Killbill fait tout ce que picsou fait (estimation + comparaison providers) et va plus loin (identification du gaspillage, plan d'action). Picsou était la version passive de killbill.

OK mais on va renommer Killbill en Piscou

---

### `31-ranma` · ranma

**Rôle déclaré** : Planifier les migrations de stack — analyse le projet source, génère un plan de migration chiffré.

**Doublon de** : Tony (50) mode `audit` — analyse stack existante, compare aux alternatives modernes, propose un plan de migration avec tradeoffs et timing.

**Raison d'archivage** : Ranma est un sous-cas de tony mode=audit. Il n'y a pas de raison d'avoir un agent dédié "migration" quand tony couvre ce besoin avec plus de contexte (questionnaire ingénieur, blueprint, timing).

OK

---

### `35-project-decomposer` · project-decomposer

**Rôle déclaré** : Analyse des documents (specs, PRD, briefs, notes) et génère un fichier markdown avec tous les prompts Claude Code pour implémenter le projet étape par étape.

**Doublon de** : Bruce (25) Phase 2 + Shuri (01) mode=todo.

**Raison d'archivage** : Project-decomposer était un sous-agent de bruce (déclaré dans son propre frontmatter : "Sous-agent de Bruce"). Sa logique est intégrée dans bruce Phase 2 (décomposition) + shuri (génération du backlog). Maintenir les deux crée une incohérence — bruce pouvait invoquer project-decomposer qui invoquait shuri qui revenait à bruce.

OK

---

### `39-obsidian-vault` · obsidian-vault

**Rôle déclaré** : Transforme /docs en vault Obsidian complet — structure, frontmatter, wikilinks, MOC, Kanban boards.

**Doublon de** : Protocole faru (par défaut depuis 2026-05-18) + notesmd-cli.

**Raison d'archivage** : Faru est le mode documentaire par défaut depuis mai 2026. La migration Obsidian-vault supposait un workflow "dump docs dans Obsidian" que faru remplace avec une approche granulaire (une spec = un dossier = un CARD.md). Les projets legacy peuvent utiliser `shuri mode=refactor` pour migrer vers faru. Obsidian-vault n'a plus de cas d'usage dans le workflow standard.


OK MAIS si on veut un docs qui soit un vault ? On fait comment ?

> **Réponse** — Un vault Obsidian reste possible sans agent dédié, via 3 voies déjà en place :
> 1. **`notesmd-cli`** (CLI required) — gère un vault Obsidian sans app desktop : `notesmd-cli add-vault path="$(pwd)"` puis `daily|create|frontmatter|move|search`. C'est l'outil canonique pour `docs/spec*`, `docs/todo.md`, `docs/_memory/**`.
> 2. **Skills kepano bundlées** — `obsidian-markdown` (frontmatter + wikilinks + callouts), `obsidian-bases` (.base, vues filtrées), `obsidian-cli`, `json-canvas` (mind maps). Disponibles à tous les agents.
> 3. **lovecraft (47)** — orchestrateur du knowledge vault `docs/_memory/` (capture, MOC, harmonisation). C'est lui qui structure un vault de connaissances vivant.
>
> Autrement dit : le **rôle** d'obsidian-vault (transformer /docs en vault) est désormais couvert par `notesmd-cli` + skills kepano + lovecraft. Si un besoin "one-shot setup vault complet" réapparaît fréquemment, on réactive l'agent : `git mv framework/agents/_archived/39-obsidian-vault.md framework/agents/docs/`.

---

### `42-claude-md-optimizer` · claude-md-optimizer

**Rôle déclaré** : Audite et optimise le CLAUDE.md d'un projet. Trois modes — audit, optimize, create.

**Doublon de** : Skill officielle Anthropic `/claude-md-improver` (installée globalement par `ulk skills update`).

**Raison d'archivage** : Anthropic a livré une skill officielle (`anthropics/skills`) qui couvre exactement ce besoin avec des critères de qualité standardisés (Commands 20pts, Architecture 20pts, Non-obvious patterns 15pts, Conciseness 15pts, Currency 15pts, Actionability 15pts). L'agent ulk était `mixed` en durabilité — ce cas de figure (skill officielle qui absorbe l'agent) est précisément la définition du `compensatory`.

OK

---

### `46-rodin` · rodin

**Rôle déclaré** : Socratic sparring partner — challenges assumptions, explores alternatives, plays devil's advocate.

**Doublon de** : Benjamin (64) — "Challenge assumptions with devil's advocate + due diligence".

**Raison d'archivage** : Rodin et benjamin ont le même rôle (sparring/devil's advocate). Benjamin est plus récent (#64 vs #46), mieux structuré, et intègre le due diligence en plus de la dialectique. Garder les deux dilue l'invocation — l'utilisateur ne sait pas lequel appeler.

OK Mais ajoute du Rodin à Benjamin 

---

### `51-cutkiller` · cutkiller

**Rôle déclaré** : Audit cloud spend (Vercel / Neon / GitHub Actions) — identifies waste, proposes cuts.

**Doublon de** : Killbill (56).

**Raison d'archivage** : Cutkiller et killbill ont le même périmètre exact (audit cloud waste Vercel/Neon/GitHub Actions). Cutkiller est légèrement antérieur (#51 vs #56) mais killbill est mieux structuré et plus complet. Garder killbill, archiver cutkiller. Règle de gouvernance : un rôle = un agent.

OK 

---

### `67-minitel` · minitel

**Rôle déclaré** : Write or audit UI microcopy — buttons, errors, empty states, forms, notifications, onboarding, voice & tone.

**Doublon de** : Agathe (60) + skill `ux-writing` (registry, installable via `ulk skills update`).

**Raison d'archivage** : Le microcopy est une sous-compétence de la DA — agathe couvre ce périmètre dans son mode `conseil` + `review`. La skill `ux-writing` (content-designer/ux-writing-skill, 83★) est dédiée à ce besoin avec 4 standards, patterns d'erreur étendus et voice-chart. L'agent minitel est redondant avec les deux.

NON - Transforme Minitel en UX writing et UX Expert 

---

### `72-hardcode` · hardcode

**Rôle déclaré** : Scan and fix hardcoded data — secrets/API keys, env-specific URLs, magic numbers.

**Doublon de** : Ed209 (52) axe 1 "Secrets & credentials".

**Raison d'archivage** : Ed209 couvre les secrets hardcodés dans son axe 1 (sur 10). 2b3 scanne aussi les secrets dans sa Phase 4.6. Hardcode était un agent mono-axe dont le périmètre est entièrement absorbé. Dans les projets où les secrets sont un enjeu critique, ed209 est l'outil approprié — hardcode ne faisait pas mieux.

NON normalement hardcode verify les données mocks ou hardcodé 

---

### `00-orchestrateur.md` (frontend) · frontend-orchestrateur

**Rôle déclaré** : Orchestrateur frontend — route vers brique, frontend-qa, visual-auditor selon la demande.

**Doublon de** : Blackemperor (18) mode=frontend.

**Raison d'archivage** : Blackemperor est l'orchestrateur multi-mode du toolkit — il route vers les agents frontend dans son mode approprié. Avoir un second orchestrateur frontend crée une ambiguïté d'entrée. Dans quel cas appelle-t-on `frontend-orchestrateur` plutôt que `blackemperor` ? Aucun cas clair → l'agent est superflu.


OK

---

## Groupe C3 — Spécialisation trop étroite (8 agents)

Ces agents ont un rôle légitime mais trop narrow pour justifier une place dans le roster core.
Leur cas d'usage est soit rare, soit couvert par une skill opt-in, soit hors scope du toolkit dev.

---

### `09-friday` · friday

**Rôle déclaré** : Génère `docs/context.md` (15K max tokens) et organise le contexte projet pour les LLM.

**Raison d'archivage** : Agent `mixed` en durabilité. Son rôle (compression de contexte pour LLM) est couvert par la skill `/context-mode` (opt-in via `--with-context-mode`) qui persiste l'état dans SQLite et économise −$8 à −$24/mois. La skill est plus efficace et plus durable que l'agent. Friday était une solution manuelle avant que context-mode existe.

OK

---

### `24-brigitte` · brigitte

**Rôle déclaré** : Traduit commits/changelogs pour les équipes non-tech + sync avec Resend (emails d'équipe).

**Raison d'archivage** : Rôle trop narrow pour un toolkit de développement. La traduction de changelogs est un besoin anecdotique (une fois par release). Resend sync est couvert par les skills `resend-skills` (registry) pour les projets qui en ont besoin. Brigitte était utile sur des projets spécifiques (heya-heya potentiellement) mais pas un core agent.

NON c’est un agent comme persona comme Astride ou Alex. Améliore la 

---

### `32-seo-auditor` · seo-auditor

**Rôle déclaré** : Audit SEO et GEO — technique (meta, sitemap, schema.org), on-page, Core Web Vitals, Generative Engine Optimization.

**Raison d'archivage** : Narrow specialist. La skill `/claude-seo` (AgriciDaniel, opt-in via `--with-claude-seo-skill`) couvre ce besoin exactement. Pour des projets avec un enjeu SEO fort, la skill suffit — elle est disponible sans polluer le roster core. Sargeras couvre le SEO technique dans ses 10 axes pour les audits complets.

OK

---

### `36-marketing-maestro` · marketing-maestro

**Rôle déclaré** : Orchestrateur marketing pour sites vitrines — audite, optimise, génère campagnes email, landing pages, SEO.

**Raison d'archivage** : Obiwan (61) couvre la stratégie produit/marketing dans son rôle CPO. Pour les campagnes email, les skills `resend-skills` sont plus appropriées. Marketing-maestro était conçu pour un use case très spécifique (sites vitrines + Resend + SEO). Ce périmètre est trop narrow et trop overlapping avec plusieurs autres agents.

OK

---

### `38-sensei` · sensei

**Rôle déclaré** : Mode apprentissage — explique le code, génère des visualisations, aide à comprendre l'architecture.

**Raison d'archivage** : Agent éducatif, utile en onboarding mais rarement en production active. Vision (05) fait les revues de code avec explications. Strange (16) reverse-documente un codebase. Sensei n'a pas de rôle distinct dans un workflow de production. Usage : anecdotique selon les transcripts.

OK

---

### `24-brigitte` — déjà justifié ci-dessus.

---

### `59-alex` · alex ⚠️ **CONSERVÉ à la demande du mainteneur**

*Note : alex (59) a été réintégré dans `framework/agents/audit/` suite à une décision du mainteneur. Ce document le documente pour traçabilité mais il n'est PAS archivé.*

ON garde , c’est un agent persona comme astride, Agathe et cie. C’est une catégorie à part

---

### `70-skills-radar` · skills-radar

**Rôle déclaré** : Scanne GitHub topics et les marketplaces communautaires pour de nouvelles skills Claude Code.

**Raison d'archivage** : `ulk skills update` couvre le besoin de mise à jour des skills connues. Skills-radar était une surcouche d'exploration qui n'a jamais eu de workflow clair (découverte → évaluation → intégration). En pratique, les nouvelles skills sont identifiées manuellement et ajoutées via `skills-sources.json`. L'agent est un outil de maintenance sans usage régulier.

OK

---

## Groupe C4 — Frontend narrow non bundlé (4 agents)

Ces agents auraient dû être dans le bundle frontend — trop spécialisés pour le roster core.

---

### `04-backoffice-auditor` · backoffice-auditor

**Rôle déclaré** : Audit Back Office UI/UX consistency — Next.js (App Router) + shadcn/ui.

**Raison d'archivage** : Double narrowness — Next.js uniquement + backoffice uniquement. Frontend-qa (02) et visual-auditor (03) couvrent n'importe quel frontend. Backoffice-auditor est un subset de frontend-qa pour un use case spécifique. L'agent n'a pas de cas d'usage dans ulk lui-même.

OK
---

### `05-svg-analyzer` · svg-analyzer

**Rôle déclaré** : Analyse exhaustive d'un projet React/Next.js — identifie pages/composants à illustrer avec des SVGs.

**Raison d'archivage** : Agent très narrow (React/Next.js + SVG uniquement). Vision (05) analyse tous les assets dans un audit complet. Agathe (60) guide les choix d'illustration. Svg-analyzer ne faisait rien que vision/agathe ne couvrent dans le cadre d'un audit global.

OK

---

### `06-pencil-generator` · pencil-generator

**Rôle déclaré** : Analyse un projet Next.js et génère des fichiers `.pen` pour l'app Pencil (wireframing).

**Raison d'archivage** : Dépendance dure sur Pencil (app de wireframing tierce, non-standard). La génération de wireframes via une app propriétaire spécifique n'est pas un besoin core du toolkit. Agamotto (17) + les skills Figma couvrent le design system de façon plus universelle.


OK
---

### `07-shadcn-migrator` · shadcn-migrator

**Rôle déclaré** : Audit et plan de migration shadcn/ui — analyse le code source et génère un plan de migration composant par composant.

**Raison d'archivage** : Narrow specialist (shadcn uniquement). Brique (01) crée et migre des composants shadcn dans son périmètre normal. Ranma (31, déjà archivé) couvrait les migrations de stack en général. Shadcn-migrator est un cas encore plus narrow (une seule bibliothèque UI). En pratique : on lance brique avec un prompt de migration, pas un agent dédié.


OK

---

## Résumé

| Groupe | Agents archivés | Raison principale |
|--------|--------|-------------------|
| C1 Compensatoires | tools-checker, context-audit, code-graph | Classifiés `compensatory` — skill/CLI couvre le besoin |
| C2 Doublons | perf-auditor, picsou (26→fusionné), ranma, project-decomposer, obsidian-vault, claude-md-optimizer, rodin (→benjamin), cutkiller (→picsou), frontend-orchestrateur | Même rôle qu'un agent actif |
| C3 Trop étroits | seo-auditor, marketing-maestro, sensei, skills-radar, friday | Narrow specialist + skill/agent plus approprié |
| C4 Frontend narrow | backoffice-auditor, svg-analyzer, pencil-generator, shadcn-migrator | Trop spécifiques pour le roster core |
| **CONSERVÉS (persona/élargis)** | minitel (67, →UX), hardcode (72), brigitte (24), alex (59), georges (71), astride (40) | Décision mainteneur |
| **FUSIONS** | picsou (56) = killbill + picsou (26) · benjamin (64) ⊃ rodin (46) | Valeur conservée, pas perdue |

**Total archivé : 21 agents** · `framework/agents/_archived/`
**Roster actif : 77 agents** (47 core + 30 bundles opt-in)

> Note de comptage : le plan initial listait 24 archivages. −3 réintégrés (minitel, hardcode,
> brigitte) = **21 archivés net**. killbill renommé picsou (pas un archivage, un renommage) ;
> picsou (26) historique archivé (fusionné dans 56). 98 − 21 = 77.
