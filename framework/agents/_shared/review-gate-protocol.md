# Review & Simplify Gate — Protocole partagé

> Source de vérité **unique** pour rendre la revue de code et la simplification
> *systématiques* (et non plus opt-in par phase). Tout agent qui touche du code
> réfère à ce fichier — il ne redéfinit pas la table de profondeur localement.
>
> **Agents concernés** : task-runner (04, gate dur), 2b3 (08, backstop checkpoint),
> bruce (25, orchestration). Convention héritée par **tous** les agents via
> `base-rules.md` (couvre l'édition ad-hoc hors workflow).

## Pourquoi ce protocole

La revue + simplification existaient déjà à trois endroits — mais uniquement au
**checkpoint** (2b3, fin de session) ou pour les **grosses tâches** (`/feature-dev`,
seuil M/L/XL). Deux angles morts subsistaient :

1. **Petites tâches** (XS/S/M en direct) → `verify` seul, ni review ni simplify.
2. **Édition ad-hoc** dans une session qui ne finit jamais par 2b3 → aucune revue.

« Systématique » = combler ces deux trous en **réutilisant** les mécanismes
existants (`/simplify`, `feature-dev:code-reviewer`, `/pr-review-toolkit:review-pr`,
`/feature-dev`), pas en ajoutant un quatrième système.

## Loi

`AUCUNE TRANSITION wip → done SANS UN PASSAGE REVIEW + SIMPLIFY SUR LE DIFF.`

La gate s'exécute **après** le verify gate (spec ↔ code, cf. `verify-protocol.md`)
et **avant** la mise à jour du statut / le commit. Elle est scopée au **diff**
(fichiers modifiés depuis le dernier commit), jamais au repo entier.

## Profondeur adaptative — coût à l'enjeu

La profondeur de review suit la taille de la tâche (`effort:` de la carte). Simplify
tourne toujours ; seule la review escalade.

| Taille | Simplify | Review | Mécanisme |
|--------|----------|--------|-----------|
| **XS / S** (< 2h) | `/simplify` (scope diff) | **1×** `feature-dev:code-reviewer` (scope diff) | Léger, single-agent |
| **M** (2-4h) | `/simplify` | `/pr-review-toolkit:review-pr code errors` | code-reviewer + silent-failure-hunter |
| **L / XL** (> 4h) | *(inclus dans `/feature-dev`)* | `/feature-dev` Quality Review (3× code-reviewer //) | Déjà câblé — ne pas doubler |

> **Anti-doublon** : si la tâche a été implémentée *via* `/feature-dev`, la Quality
> Review (phase 6) a déjà couvert review + simplification. Ne pas relancer — logger
> `review: via /feature-dev` et passer directement à la transition.

## Simplify — non bloquant, rollback sur casse

Passe `/simplify` sur le scope du diff (reuse · quality · efficiency). Voir
`simplify-principles.md`. Si les tests cassent après simplification →
`git checkout` sur les fichiers simplifiés (rollback), continuer. Simplify ne
bloque **jamais** la transition — c'est une amélioration opportuniste.

## Review — bloquant sur findings à forte confiance

Le verdict de review juge le **diff**, jamais le récit du code ni le rationale du
plan (cf. `verify-protocol.md` § *Ne pas faire confiance au rapport* — un travail
ne se note pas lui-même ; un rationale énoncé ne baisse pas la sévérité d'un finding).

| Sévérité du finding | Action |
|---------------------|--------|
| 🔴 bug / faille sécurité, confiance ≥ high | **Blocage** — présenter, fix ou override motivé |
| 🟠 qualité / maintenabilité | Signaler, fix recommandé, non bloquant |
| 🟡 style / suggestion | Logger, ne pas bloquer |

**Si blocage** :

```
🔴 Review gate — N finding(s) bloquant(s) sur ce diff

[fichier:ligne — description + fix proposé]

Options :
1. Fix maintenant — je résous puis on remarque done
2. Voir le rapport complet
3. Marquer done quand même (override, motif requis)
```

Si l'utilisateur choisit `3`, ajouter au commit message :

```
trailer: review-overridden: <slug>
trailer: review-override-reason: <motif>
```

## Red Flags — rationalisations qui sautent le gate

| Rationalisation | Réalité |
|-----------------|---------|
| « c'est trop petit pour une review » | XS/S ne coûte qu'**un** reviewer sur le diff — c'est précisément là que les régressions triviales passent |
| « les tests passent, pas besoin de review » | Les tests prouvent le comportement attendu, pas l'absence de faille ni la dette de lecture |
| « je review à la fin, au checkpoint » | 2b3 est un *backstop*, pas le premier filet — la review au plus près du diff est la moins chère à corriger |
| « le rapport du reviewer dit OK » | Le rapport est une allégation ; sur un finding bloquant, relire le diff soi-même |

> **Engagement** : un agent qui se surprend à formuler une de ces phrases exécute
> le gate **avant** de conclure. La systématicité ne se négocie pas sous la pression
> du « ça irait plus vite sans ».

## Filet mécanique (opt-in) — hook Stop `review-gate`

Couche d'enforcement hors-agent, sur le modèle de `sentinel.sh` : à l'arrêt de
session (`Stop`), si `git status` contient des changements sur **tout fichier
versionné sauf la doc** (exclut `*.md` et `docs/` ; code, tests et config sont
couverts) sans marqueur de review récent (`.ulk/review-cleared`, TTL 30 min) ni
trailer `review-overridden` dans le dernier commit → rappel non bloquant d'exécuter
`/code-review` ou `/simplify`. Pur shell, 0 token Claude. Bypass : `REVIEW_GATE_BYPASS=1`.
Installé via `./install.sh --with-review-gate`. Le marqueur est posé automatiquement
par task-runner (Phase 3.1.6) et 2b3 (Phase 4.5) une fois le gate passé.
