---
title: Diagnostic repo 2026-06-22 — hygiene docs, slugs Astro, tests Go sandbox
type: task
status: done
assigned: godspeed
created: 2026-06-22
edited: 2026-06-24
description: Documenter et traiter les constats du diagnostic local du 2026-06-22 : repo buildable, warnings Astro, drift README/package, comptages agents incoherents et test Go bloque par sandbox reseau.
priority: medium
effort: S
tags: [ulk, diagnostic, docs, astro, go, backlog]
---

# Diagnostic repo 2026-06-22 — hygiene docs et build

## Contexte

Diagnostic local demande le 2026-06-22 sur `/Users/izo/Dev/Docs/Ulk`.

Le depot est un monorepo `ulk` compose de :

- `site/` — site Astro 6 + TypeScript 6.
- `framework/cli/` — CLI Go `ulk`.
- `framework/agents/` — catalogue agents, prompts, protocoles partages.
- `framework/packages/` — packages Node `@ulk/core`, `@ulk/status-board`, `@ulk/sdk`.
- `docs/backlog/` — backlog Faru, une carte = un dossier + `CARD.md`.

Etat Git au moment du diagnostic :

- Branche `main`.
- `AGENTS.md` modifie avant intervention : ajout de `## Imported Claude Cowork project instructions`.
- `.codex/` non suivi.
- Aucun fichier suivi modifie par le build execute pendant le diagnostic.

## Resultats des controles

- [x] `npm run lint` — OK, `biome check framework/packages framework/cheatheet`, 42 fichiers, 0 warning.
- [x] `npm run build --workspaces --if-present` — OK, site Astro construit, 254 pages.
- [x] `go test ./...` dans `framework/cli` — **relance hors sandbox reseau le 2026-06-24 : 358 tests OK sur 7 packages.** Le blocage `bind: operation not permitted` etait bien un artefact du sandbox local (`httptest` sur `[::1]:0`), pas une regression.

## Findings

### P1 — Slugs Astro dupliques

Le build passe mais Astro signale deux ids dupliques :

- `intro-ulk` : `docs/presentation/blog/01-intro-ulk.md` et `docs/presentation/blog/en/01-intro-ulk-en.md`.
- `use-cases` : `docs/presentation/blog/05-use-cases.md` et `docs/presentation/blog/en/05-use-cases-en.md`.

Impact : Astro indique que le dernier contenu charge peut ecraser le precedent. Risque de page EN/FR incorrecte ou de contenu invisible dans les collections.

Recommandation : rendre les slugs uniques par locale (`intro-ulk-en`, `use-cases-en`) ou ajuster la collection Astro pour namespace les contenus par langue.

### P2 — Drift version README/package

`package.json` annonce `6.1.0`, tandis que le badge du `README.md` indique encore `6.0.2`.

Impact : signal public incoherent pour la release courante.

Recommandation : deriver le badge depuis la version package ou ajouter un check de reconciliation equivalent aux checks deja utilises pour les comptes d'agents.

### P2 — Comptages agents incoherents selon les surfaces

Constats du diagnostic :

- 196 fichiers Markdown sous `framework/agents`.
- 74 fichiers sous `_shared`.
- 21 fichiers archives sous `_archived`.
- 93 fichiers actifs hors `_shared`, `_archived`, `blueprints`, `bundles`.
- Les docs mentionnent encore selon les endroits 77, 90 ou davantage d'agents.

Impact : risque de regression recurrente deja identifiee par les audits precedents : les surfaces manuelles divergent du registry.

Recommandation : clarifier les categories publiees (`agents actifs`, `fichiers agents`, `protocoles partages`, `archives`) et faire deriver les chiffres publics de `registry.json`.

### P3 — Backlog Faru presque coherent

Constats :

- 105 dossiers directs dans `docs/backlog`.
- 104 fichiers `CARD.md`.
- L'ecart semble venir d'un dossier technique `.ulk-reports`.

Impact : faible. Pas d'anomalie fonctionnelle detectee.

Recommandation : exclure explicitement `.ulk-reports` des compteurs backlog si un check automatise existe.

## Definition of done

- [x] Les slugs Astro EN/FR ne produisent plus de warning au build.
- [x] `README.md` et `package.json` affichent la meme version publique, avec garde-fou si possible.
- [x] Les comptes d'agents publics distinguent clairement les perimetres et ne contredisent pas le registry.
- [x] `go test ./...` est relance hors sandbox reseau, ou les tests `httptest` sont isoles/documentes pour les environnements restreints.
- [x] `npm run lint` et `npm run build --workspaces --if-present` restent verts.

## Resolution 2026-06-24

Traitement de la carte par Bruce (PM). Etat reel reverifie avant chaque correction
(le diagnostic datait du 22-06, la release v7.0.0 est passee depuis).

### P1 — Slugs Astro (corrige)

Cause racine identifiee : ce n'etait PAS une collision `blog`/`blogEn` (collections
separees) mais la collection **`docs`** dont le glob `{...,presentation/blog}/**/*.md`
ratisse aussi `presentation/blog/en/`. FR et EN partageant le meme `slug:` frontmatter
(qui devient l'`id` Astro), ils collisionnaient dans `docs`.

Fix : `slug: intro-ulk` → `intro-ulk-en` et `slug: use-cases` → `use-cases-en` dans les
deux fichiers EN (`docs/presentation/blog/en/`). Aucun lien interne en dur vers les
anciennes URLs EN (verifie). Build propre : 0 warning, 256 pages (vs 254 — les pages EN
ne s'ecrasent plus). NB : un build incremental local garde l'ancien id en cache
(`node_modules/.astro/data-store.json`) et peut re-emettre le warning ; purger le cache
ou se fier au build CI propre.

### P2 — Drift version (corrige + garde-fou)

Drift triple, pas double : `package.json` 6.1.0 · README badge 6.0.2 · dernier tag git
**v7.0.0** (release courante). Aligne les deux surfaces manuelles sur **7.0.0**.
Garde-fou ajoute dans `scripts/release.sh` (zone *Full release guards*) : refuse de
release si `package.json` ou le badge README divergent du tag cible, avec les commandes
de correction. Equivalent du check de comptage d'agents derive de `registry.json`.

### P2 — Comptages agents (deja coherent, pas de reecriture)

Les surfaces **canoniques** sont deja a 77 : `registry.json` (`count: 77`), `README.md`,
`CLAUDE.md`, `AGENTS.md`. Le finding confondait *fichiers* (196 markdown, 93 actifs hors
`_shared`, 74 `_shared`, 21 archives) et *agents publies* (77 partout).
Les divergences 80/86/87/90/93 restantes sont du **contenu editorial date** :
`docs/presentation/blog/*` + `script-demo-complete.md` (articles/scripts du 23-05) et
`credits.json` (descriptions de changelog historiques, ex. « spec v4.1→v4.2 … 82 agents »).
Les reecrire a 77 falsifierait de l'historique — laisse en l'etat, volontairement.

### P3 — `.ulk-reports` dans le backlog (aucune action)

Aucun compteur backlog automatise dans le code (CLI Go / generators) ne compte les
dossiers `docs/backlog/`. Impact nul confirme. `.ulk-reports/` ne contient qu'un artefact
runtime (`accountability.jsonl`). Rien a exclure.

## Commandes de verification observees

```bash
npm run lint
npm run build --workspaces --if-present
go test ./...
git status --short
```

## Notes

Ce diagnostic est documentaire. Aucune correction code/contenu n'a encore ete appliquee dans cette carte.
