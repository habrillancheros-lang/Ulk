---
title: "hooks-conformance.test.mjs: mode == \"x\" en commentaire inline crée un faux positif (implementedModes)"
type: fix
status: todo
created: 2026-07-04
edited: 2026-07-04
issue: 231
description: "Carte générée depuis GH issue #231."
priority: P2
effort: M
tags: [ulk]
---

# hooks-conformance.test.mjs: mode == "x" en commentaire inline crée un faux positif (implementedModes)

## Contexte

Généré automatiquement depuis [#231](https://github.com/izo/Ulk/issues/231) par `sync-issues.sh`.

## Description

Dans `framework/tests/hooks-conformance.test.mjs` (nouveau fichier, commit `c6db92e`), la fonction `implementedModes()` ne skip que les lignes de commentaire **pur** (commençant par `#`) :

```js
hookText.split(\\n).forEach((raw, i) => {
    if (raw.trim().startsWith(#)) return; // ligne de commentaire pure
    const cmp = /\bmode\s*==\s*"(\w+)"/g;
    ...
```

Un commentaire **inline** (après du code sur la même ligne) nest pas filtré. Si une ligne contient :

```bash
mode = "remind"  # TODO: éventuellement mode == "paranoid"
```

Alors `mode == "paranoid"` dans le commentaire est détecté par la regex `\bmode\s*==\s*"(paranoid)"` et enregistre "paranoid" comme mode implémenté — un **faux positif**.

## Impact

- La conformance doc↔code perd sa fiabilité si un contributeur laisse un commentaire contenant `mode == "x"`
- Le mode "fantôme" passerait le test de conformité sans branche de décision réelle
- Risque faible aujourdhui (aucun commentaire de ce type dans les hooks actuels), mais fragilité à long terme

## Suggestion

Remplacer le skip de ligne entière par un skip de commentaire inline :

```js
// Supprimer les commentaires inline avant lanalyse
const codeOnly = raw.replace(/#.*$/, ); // bash-style
// ou
const cmp = /\bmode\s*==\s*"(\w+)"(?:\s*#|$)/g; // exiger fin de ligne ou commentaire
```

Ou, plus robuste, extraire les blocs `<!-- ulk:hook-implemented -->` du hook (comme les blocs-contrat) au lieu danalyser le code source à la regex.

## Détection

Analyse automatique du 2026-07-04 — cron audit des 36 commits des dernières 24h.

## Tâches

- [ ] Détailler le périmètre

## Definition of Done

- Issue [#231](https://github.com/izo/Ulk/issues/231) résolue et fermée
