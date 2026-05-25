---
title: Audit contenu site ulk.regrets.app
date: 2026-05-14
auditor: claude (audit-content-documentation branch)
scope: site/src/pages/**
related:
  - "[[CLAUDE.md]]"
  - "[[install-reference]]"
tags: [audit, docs, site]
---

# Audit contenu — site ulk.regrets.app (2026-05-14)

## Synthèse exécutive

Le site ulk affiche **74 agents sur les 87 annoncés** dans CLAUDE.md (les 13 manquants sont des agents VPS opt-in regroupés en section dédiée — la promesse est cohérente). L'audit identifie **2 bugs de configuration bloquants** (blog et use-cases : 7 + 39 = **46 contenus écrits mais invisibles**), **5 gaps majeurs** (protocoles `mb` / `curl.md` / `obscura` / `shot-scraper` absents du `/cli`, agents phare récents non listés en majeurs, concepts Auto Dream / Context Mode / Managed Agents jamais expliqués) et **~10 gaps mineurs** (skill morte « Addy Osmani », champ `tools` vide sur 90 % des cartes, etc.).

**Priorité immédiate** : les 2 fixes regex / path (4 lignes au total) débloquent 46 documents existants — l'effort le plus rentable du site.

---

## Tableau récapitulatif

| Page | Statut | Gravité | Action |
|------|--------|---------|--------|
| `index.astro` (756 L) | 🟡 OK | mineur | Mettre à jour pipeline majeur (Stark + Agathe + Mathieu) |
| `install.astro` (207 L) | 🟢 BON | mineur | Lien vers doc CLI Go complète |
| `cli.astro` (320 L) | 🟡 OK | majeur | Ajouter section « Web extraction & Protocols » |
| `skills.astro` (323 L) | 🟢 BON | mineur | Retirer section Addy Osmani vide ; ajouter `/tech-debt-audit`, `/context-mode` |
| `ia.astro` (506 L) | 🟢 BON | majeur | Documenter Auto Dream / Context Mode / Managed Agents |
| `credits.astro` (225 L) | 🟢 BON | — | OK |
| `agents/index.astro` (697 L) | 🟡 OK | majeur | Ajouter 6 agents à `MAJOR_AGENTS` |
| `use-cases/index.astro` (519 L) | 🔴 BLOQUÉ | **critique** | Fix regex `^guides/use-cases/` → matche aussi `13-guides/use-cases/` |
| `blog/index.astro` (157 L) | 🔴 BLOQUÉ | **critique** | Fix `content.config.ts:61` base path |
| `docs/index.astro` (179 L) | 🟢 BON | — | OK |

---

## Gaps critiques

### C1 — Blog : collection configurée sur un dossier qui n'existe pas

- **Fichier** : `site/src/content.config.ts:61`
- **Config actuelle** : `base: '../presentation/blog'`
- **Réalité** : les 7 articles existent à `docs/presentation/blog/` (00-resume.md → 06-avantages-inconvenients.md)
- **Conséquence** : `/blog` rend 0 article malgré 7 fichiers écrits
- **Fix (1 ligne)** : `base: '../docs/presentation/blog'`

### C2 — Use-cases : regex préfixe désactualisé

- **Fichier** : `site/src/pages/use-cases/index.astro:16`
- **Filtre actuel** : `/^guides\/use-cases\/\d{2}-/`
- **Réalité** : les 39 use-cases vivent à `docs/13-guides/use-cases/` → leur `id` Astro commence par `13-guides/use-cases/`
- **Conséquence** : `/use-cases` rend 0 carte malgré 39 fiches écrites et structurées (sections Orchestration, Frontend, Mobile, Audit, Mémoire, etc. déjà définies lignes 37-47)
- **Fix (1 ligne)** : `/^\d{2}-guides\/use-cases\/\d{2}-/` (ou `(?:\d{2}-)?guides\/use-cases\/` pour rétrocompatibilité)
- **Bonus** : corriger aussi le commentaire `index.astro:4` et `index.astro:76` qui citent `docs/guides/use-cases/`

---

## Gaps majeurs

### M1 — Page `/cli` : 4 protocoles obligatoires récents absents

`cli.astro` couvre les classiques (gh, vercel, neonctl, gws, resend) mais **omet les 4 outils déclarés obligatoires** dans CLAUDE.md depuis 2026-05-06 :

| Outil | Adopté | Rôle | Protocole source |
|-------|--------|------|------------------|
| `mb` (mini-browser) | 2026-05-14 | navigateur stateful primaire | `framework/agents/_shared/mini-browser-protocol.md` |
| `curl.md` | 2026-05-07 | URL → Markdown (premier réflexe) | `framework/agents/_shared/curl-md-protocol.md` |
| `obscura` | 2026-05-07 | scraping Rust JS-rendered | `framework/agents/_shared/obscura-protocol.md` |
| `shot-scraper` | 2026-05-06 | screenshots / PDF / a11y | `framework/agents/_shared/shot-scraper-protocol.md` |
| `rtk` | 2026-04-27 | proxy compression -60 à -90 % tokens | (mentionné dans `base-rules.md`) |
| `defuddle` | 2026-05-07 (fallback) | HTML local / fallback curl.md | bundlé via skill `kepano-defuddle` |
| `notesmd-cli` | 2026-04-29 | vault Obsidian sans app | `framework/agents/_shared/obsidian-doc-protocol.md` |
| `pandoc` | 2026-04-29 | conversions de formats | idem |

**Action** : créer un groupe « Web extraction & token economy » sur `/cli` listant ces 8 outils avec leur règle de routage (texte → `curl.md`, interaction → `mb`, visuel → `shot-scraper`, scraping parallèle → `obscura`).

### M2 — Page `/agents` : 6 agents phare absents de `MAJOR_AGENTS`

`agents/index.astro:39-51` liste 11 agents majeurs mais ignore les 6 agents introduits/promus en avril-mai 2026 :

| # | Agent | Fichier | Rôle |
|---|-------|---------|------|
| 58 | stark | `frontend/58-stark.md` | designer en chef (brief → design system) |
| 60 | agathe | `audit/60-agathe.md` | DA garante design system |
| 61 | mathieu | `orchestrators/61-mathieu.md` | Senior Product Strategist |
| 62 | frodo | `audit/62-frodo.md` | audit générationnel (5 cohortes × 5 dimensions) |
| 63 | jean-claude | `session/63-jean-claude.md` | triage GitHub Issues + Linear |
| 64 | benjamin | `analyze/64-benjamin.md` | devil's advocate / DD lens |

**Action** : ajouter ces 6 noms dans le tableau `MAJOR_AGENTS` (ordre suggéré : insérer après `tony` pour respecter la grille de phases).

### M3 — Concepts CLAUDE.md jamais expliqués sur le site

Trois piliers sont **uniquement mentionnés en flag d'installation** mais jamais documentés :

| Concept | Mention site | Source non exposée |
|---------|--------------|--------------------|
| **Auto Dream** (memory consolidation REM-style, sandbox stricte, lock multi-instances) | flag `--with-auto-dream` seulement | `framework/agents/_shared/auto-dream-protocol.md` |
| **Context Mode** (SQLite hook, -8 à -24 $/mois en output tokens) | flag `--with-context-mode` seulement | `docs/research/spike-context-mode.md` |
| **Managed Agents** (sessions cloud Anthropic, `ulk ma <agent>`) | flag `--with-managed-agents` seulement | `framework/agents/_shared/managed-agents-protocol.md` |

**Action** : créer une section « Mémoire & sessions cloud » sur `/ia.astro` ou trois fiches dédiées sous `/docs/13-guides/`.

### M4 — Page `/skills` : skills bundlées manquantes ou mortes

- **Bundlées non listées** : `/tech-debt-audit` (`--with-tech-debt-skill`), `/context-mode` (livrée avec `--with-context-mode`)
- **Section morte** : « Addy Osmani » lignes 131-139 affiche `count: 0` + lien externe → dead-end UX
- **Ambiguïté** : `kepano-defuddle` listé sous Obsidian alors que c'est un outil d'extraction Web (à clarifier)

### M5 — Page d'accueil : pipeline visuel pas aligné

`index.astro` mentionne les phases (DEFINE → PLAN → BUILD → VERIFY → REVIEW → SHIP) mais le pipeline visuel ne fait pas apparaître les nouveaux pilotes phase :

- DEFINE : **Tony** + **Stark** (Stark manquant)
- REVIEW : **Sargeras** + **Agathe** (Agathe manquante)
- PRODUCT STRATEGY : **Mathieu** (absent du flow)

**Action** : ajouter une carte « Stark » dans DEFINE et « Agathe » dans REVIEW (réutilise le composant pipeline existant).

---

## Gaps mineurs

- `index.astro:86` — exemple `/ulk:bruce` correct mais aucun exemple pour Stark / Agathe / Mathieu
- `cli.astro` — la table « Utilisé par » liste les agents historiques ; les agents récents (Mathieu, Frodo, Benjamin, Jean-Claude) ne sont jamais reliés à un CLI
- `skills.astro:131-139` — section « Addy Osmani (opt-in) » `count: 0` à supprimer ou remplir
- `install.astro` — flags `--with-*` listés mais aucun lien vers la doc canonique `.claude/rules/install-reference.md` (qui est checked-in, donc publiable)
- `ia.astro:106-141` — tableau « Quand utiliser quoi » ne mentionne pas `mb` / `curl.md` / `obscura`
- `agents/index.astro` — le modal d'agent expose `tools` mais 90 % des agents n'ont pas ce champ → 90 % de tirets `—`
- `use-cases/index.astro:67` — la page annonce « 38 scenarios » alors que le dossier en contient **39** (regression dès qu'on fixe la regex)
- `credits.astro` — pas de mention des contributeurs récents (kepano, wevm, runablehq, h4ckf0r0day, ksimback, ulk team) — à enrichir
- `blog/index.astro` — une fois la collection fixée, vérifier que les frontmatters (`titre`, `auteur`, `duree_lecture`) sont remplis sur les 7 articles
- Discrepancy **« 87 agents »** : 74 numérotés + 17 VPS = 91 → soit le chiffre 87 du landing est obsolète, soit certains agents VPS sont en double comptage. À recompter via `node framework/cheatheet/generate-registry.cjs` et synchroniser

---

## Top 5 priorités

| # | Action | Effort | Impact |
|---|--------|--------|--------|
| **1** | Fix `content.config.ts:61` (blog) + `use-cases/index.astro:16` (regex) | 4 lignes | Débloque 46 contenus existants |
| **2** | Ajouter les 6 agents à `MAJOR_AGENTS` (`agents/index.astro:39-51`) | 6 lignes | Aligne le catalogue avec l'état réel du framework |
| **3** | Créer section « Web extraction & token economy » sur `/cli.astro` (mb, curl.md, obscura, shot-scraper, rtk, defuddle) | ~80 lignes | Documente 4 outils obligatoires invisibles |
| **4** | Documenter Auto Dream + Context Mode + Managed Agents sur `/ia.astro` ou nouvelles fiches `/docs/13-guides/` | ~200 lignes | Expose 3 piliers du framework |
| **5** | Nettoyer `/skills.astro` (supprimer Addy mort, ajouter `/tech-debt-audit` + `/context-mode`) ; aligner pipeline `index.astro` (Stark, Agathe, Mathieu) | ~50 lignes | Cohérence UX |

---

## Annexe — Sources vérifiées

- `framework/agents/_shared/` : 60+ protocoles partagés (mini-browser, curl-md, obscura, shot-scraper, auto-dream, context-manifest, managed-agents, design-source, obsidian-doc, etc.)
- `docs/13-guides/use-cases/` : 39 fiches numérotées 01 → 39 + README
- `docs/presentation/blog/` : 7 articles 00 → 06
- `framework/agents/{orchestrators,frontend,audit,session,analyze}/` : agents 58, 60, 61, 62, 63, 64 confirmés présents avec frontmatter `name:` aligné
- `.claude/rules/install-reference.md` : référence canonique des flags `install.sh`
- `CLAUDE.md` : source de vérité projet (relu intégralement)
