---
title: Politique linguistique du site ulk.regrets.app
description: Statut FR primaire, EN réservé au code et aux identifiants techniques, glossaire minimum FR/EN.
updated: 2026-05-14
phase: define
tags: [site, i18n, language-policy, fr]
status: active
related:
  - "[[CLAUDE.md]]"
---

# Politique linguistique — site ulk.regrets.app

> Note de cadrage : ulk est un projet français (équipe FR, `CLAUDE.md` FR, commits FR). Le site doit suivre.

## Statut actuel (audit 2026-05-14)

| Page | Langue | Décision |
|------|--------|----------|
| `site/src/pages/index.astro` | EN | À traduire FR — **priorité haute** (landing) |
| `site/src/pages/install.astro` | EN | À traduire FR — **priorité haute** (parcours d'install) |
| `site/src/pages/agents/index.astro` | EN | À traduire FR — priorité moyenne |
| `site/src/pages/agents/[...slug].astro` | EN | À traduire FR — contenu agent géré séparément |
| `site/src/pages/cli.astro` | FR | OK — polish seulement |
| `site/src/pages/skills.astro` | FR | OK — polish seulement |
| `site/src/pages/ia.astro` | FR | OK — polish seulement |
| `site/src/pages/credits.astro` | EN | Cas particulier — voir règle « page de crédits » |
| `site/src/pages/use-cases/index.astro` | FR | OK — polish seulement |
| `site/src/pages/blog/*` | FR | OK |

## Règle

**Français primaire** sur toutes les pages publiques.
**Anglais réservé** à :

- noms d'agents (`bruce`, `sargeras`, `ed209`, etc.) — invariants
- noms de skills (`/figma-implement-design`, `/hue`, `/context-mode`) — invariants
- noms de CLI (`gh`, `vercel`, `notesmd-cli`, `curl.md`, `mb`, `shot-scraper`, `obscura`, `rtk`, `pandoc`) — invariants
- code, commandes shell, chemins de fichiers, identifiants
- citations de doc upstream (Anthropic, GitHub, etc.) quand la traduction trahirait

## Pages à traduire (priorité)

1. **`index.astro`** — landing publique, premier contact. **Priorité absolue.** Doit être en FR.
2. **`install.astro`** — parcours utilisateur clé (install). **Priorité absolue.**
3. **`agents/index.astro`** + **`agents/[...slug].astro`** — pages techniques, second tour.
4. **`credits.astro`** — cas particulier : la page recense des projets upstream tous en anglais. **Recommandation** : traduire le texte de cadrage (intro, principes, contact) mais conserver les descriptions techniques d'origine en anglais (elles paraphrasent les README upstream). Compromis pragmatique.

> [!NOTE]
> La traduction se fera dans une session dédiée — pas dans la session courante. Cette note pose le cadre.

## Glossaire minimum FR ↔ EN

| EN | FR | Note |
|----|----|----|
| agent | agent | invariant ulk |
| skill | skill | invariant Claude Code |
| workflow | workflow | invariant (équivalent FR « processus » trop générique) |
| pipeline | pipeline | OK en FR |
| hook | hook | invariant technique |
| setup | installation | « setup » à éviter |
| checker / to check | vérifier / vérification | pas de « checker » |
| to fix | corriger / résoudre | pas de « fixer » |
| feature | fonctionnalité | OK |
| budget | budget | OK |
| baseline | référence / base de mesure | « baseline » toléré en jargon technique |
| token | token | invariant LLM |
| context | contexte | toujours traduit |
| rule | règle | toujours traduit |
| frontmatter | frontmatter | invariant Markdown/Obsidian |
| wikilink | wikilink | invariant Obsidian |
| callout | callout | invariant Obsidian |
| sandbox | sandbox | OK en FR technique |
| sub-agent | sous-agent | toujours traduit |
| sub-issue | sous-issue | toujours traduit |
| dry-run | dry-run | invariant CLI |
| repo / repository | dépôt | « repo » toléré à l'oral / informel |
| commit | commit | invariant Git |
| review | revue / review | les deux acceptés, préférer « revue » en titre |
| audit | audit | OK (mot français) |
| diagnostic | diagnostic | OK (mot français) |
| checkpoint | checkpoint | invariant ulk |
| memory loop | boucle mémoire | toujours traduit |
| design system | design system | invariant métier |
| design language | langage design | OK en FR |
| state | état | toujours traduit |
| logs | logs / journaux | « logs » toléré |
| webhook | webhook | invariant |
| cron | cron | invariant |

## Ton — tu/vous

- **Doc publique** (site, README, guides) → **vous** (formel, neutre).
- **Contextes internes** (CLAUDE.md, agents, commentaires de code) → **tu** ou impersonnel selon l'auteur (cohérence par fichier).
- Ne jamais **mélanger tu/vous dans une même page**. Si une page actuelle mixe, harmoniser sur **vous**.

## Cohérence

- Accents complets (`être`, `é`, `à`, `où`) — pas d'ASCII tronqué.
- Guillemets français `« »` dans la prose, guillemets droits dans le code.
- Espace insécable avant `:` `;` `!` `?` en typographie soignée (non bloquant — à arbitrer par Agathe (60) si on tient).
- Ponctuation : pas de double espace, points en fin de phrase systématiques dans la doc.

## Référence

- Audit page-par-page : `docs/13-guides/site-polish-suggestions.md`
- Règle agents équivalente : `framework/agents/_shared/base-rules.md`
