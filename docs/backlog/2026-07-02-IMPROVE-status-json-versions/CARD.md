---
title: "status --json : exposer la triade de versions (binaire / contenu / installé)"
type: improve
status: todo
issue: 257
assigned: Mathieu Drouet
created: 2026-07-02
edited: 2026-07-02
description: Ajouter binaryVersion + contentVersion à `ulk status --json` pour que les cockpits externes (Grismantel) désambiguïsent les versions
---

# status --json : exposer la triade de versions (binaire / contenu / installé)

## Contexte

Un consommateur externe (le cockpit macOS **Grismantel**) intègre ulk et veut afficher clairement
l'état de version. Or trois versions coexistent et ne sont pas toutes lisibles en machine :

- **binaire** = `7.1.0` (`ulk --version`)
- **contenu installé** (agents/skills, state.json) = `7.0.0` (`ulk status`, texte) — décroche du binaire
- **dispo** = `7.2.0` (déjà dans `~/.ulk-reports/update-cache.json`)

`ulk status --json` renvoie aujourd'hui `agents`, `commands`, `installed`, `modules{}` — **mais pas
de champ de version structuré**. Le consommateur doit donc croiser `ulk --version` (binaire) et un
regex sur `ulk status` (contenu), ce qui est fragile.

## Amélioration demandée

Ajouter au payload `ulk status --json` :

```json
{
  "binaryVersion":  "7.1.0",   // version de l'exécutable
  "contentVersion": "7.0.0",   // version des agents/skills installés (state.json)
  "installed": true,
  "agents": 11, "commands": 3,
  "modules": { … }
}
```

`latest` reste porté par `update-cache.json` (ne pas dupliquer d'appel réseau dans `status`).

## Critères d'acceptation

- [ ] `ulk status --json` inclut `binaryVersion` et `contentVersion` distincts
- [ ] Cas où contenu == binaire : les deux champs présents et égaux (pas d'omission)
- [ ] Rétrocompat : les champs existants (`agents`, `commands`, `installed`, `modules`) inchangés
- [ ] `ulk status` (texte) affiche aussi le décrochage éventuel binaire↔contenu (aide au diagnostic)

## Bénéficiaire

Grismantel — carte `2026-07-02-feat-ulk-update-detection` (désambiguïsation de la triade dans le dashboard).
