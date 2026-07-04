---
title: "update-cache.json : figer le schéma en contrat public versionné"
type: spec
status: todo
issue: 271
assigned: Mathieu Drouet
created: 2026-07-02
edited: 2026-07-02
description: Documenter et versionner ~/.ulk-reports/update-cache.json pour que les consommateurs externes (Grismantel, statusline) puissent en dépendre sans casse
---

# update-cache.json : figer le schéma en contrat public versionné

## Contexte

`ulk update-check` écrit `~/.ulk-reports/update-cache.json` :

```json
{ "ulk":  { "has_update": true, "current": "7.1.0", "latest": "7.2.0", "checked_at": "…" },
  "clis": { "rtk": { "has_update": true, "current": "0.36.0", "latest": "0.43.0", "checked_at": "…" },
            "faru": { "has_update": false, "current": "", "latest": "", "err": "GitHub API 404 …" }, … } }
```

Ce fichier est déjà consommé par `statusline-command.sh` (badge `↑ulk`) et va l'être par le cockpit
**Grismantel** (badge + centre de mises à jour). Il devient donc une **API de fait** — mais son schéma
n'est ni documenté ni versionné, donc tout changement de forme casse silencieusement les consommateurs.

## Spec

- Documenter le schéma (README/`docs/`) : structure `ulk` + `clis{}`, sémantique de chaque champ
  (`has_update`, `current`, `latest`, `checked_at`, `err`).
- Ajouter un champ `schema_version` (entier) en tête du fichier, incrémenté à tout changement cassant.
- Garantir la présence des champs même en erreur (cf. `faru` : `has_update:false` + `err` renseigné,
  `current`/`latest` vides mais présents) — comportement actuel à figer comme contrat.
- Statuer sur le TTL (1 h aujourd'hui) et le documenter (les consommateurs décident de rafraîchir ou non).

## Critères d'acceptation

- [ ] Schéma documenté publiquement (chemin, structure, sémantique des champs)
- [ ] `schema_version` présent et incrémenté sur changement cassant
- [ ] Tous les champs présents même en cas d'`err` (jamais de clé absente)
- [ ] TTL documenté ; note explicite « fichier destiné à la consommation par des outils tiers »

## Bénéficiaires

- Grismantel — carte `2026-07-02-feat-ulk-update-detection` (dépend de ce schéma).
- `statusline-command.sh` (déjà consommateur) — stabilité garantie.
