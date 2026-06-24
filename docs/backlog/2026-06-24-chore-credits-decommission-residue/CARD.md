---
title: Nettoyer le résidu décommissionnement dans crédits et attributions
type: chore
status: done
assigned: blackemperor
created: 2026-06-24
edited: 2026-06-24
completed: 2026-06-24
description: credits-manual.json et plusieurs READMEs gardent des références au site Astro supprimé (regenerate note, crédits Astro/Iconify/Sacred-Computer, pointeurs site/credits.md, homepage ulk.regrets.app).
priority: P1
effort: S
tags: [ulk, hygiene, credits, decommission, docs]
---

# Nettoyer le résidu décommissionnement dans crédits et attributions

## Contexte

Audit Black Emperor du 2026-06-24 (`docs/reports/audit-summary-2026-06-24.md`, findings **H1** 🟠 + pointeurs 🟡 + homepage 🟡).

Le décommissionnement du site (PR #212) a laissé des références mortes dans les fichiers de crédits/attribution, qui se propagent dans `CREDITS.md` régénéré.

## Tâches

- [ ] `framework/credits/credits-manual.json:2` — retirer la mention « + `site/src/data/credits.json` » de la note `_note` (le générateur ne produit plus ce fichier)
- [ ] `framework/credits/credits-manual.json:138,145,159` — requalifier ou retirer les crédits Astro / Iconify-astro-icon / Sacred Computer (attribuaient le site mort) ; décider s'ils restent comme inspirations historiques ou sont retirés
- [ ] Régénérer : `node framework/cheatheet/generate-credits.cjs` → vérifier `CREDITS.md` (lignes ~177-185, 424 nettoyées)
- [ ] `.claude/hooks-examples/README.md:60`, `.claude/hooks-examples/simplify-ignore.json:4`, `framework/agents/_shared/checklists/README.md:37` — repointer les attributions de `site/credits.md` (supprimé) vers `CREDITS.md`
- [ ] `framework/cli/.goreleaser.yaml`, `.goreleaser.yml`, `dist/homebrew/Formula/ulk.rb`, `dist/config.yaml` — statuer sur `homepage: ulk.regrets.app` (page potentiellement morte) : conserver, rediriger, ou pointer le repo GitHub

## Hors périmètre (à ne PAS toucher)

- `CHANGELOG.md` — historique append-only, les refs à `site/` y sont légitimes
- Patterns génériques dans les agents (stark/tony/agathe/gandalf) — `site/**` y désigne des projets tiers (Kirby, scan générique), pas le site ulk

## Definition of Done

- `CREDITS.md` régénéré sans référence au site décommissionné
- Aucun pointeur d'attribution dangling vers `site/credits.md`
- Décision tracée sur le devenir de `ulk.regrets.app` dans les configs de packaging
