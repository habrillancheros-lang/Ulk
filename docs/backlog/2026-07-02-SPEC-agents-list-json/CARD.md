---
title: "ulk agents list --json : registre d'agents lisible par les cockpits externes"
type: spec
status: todo
issue: 251
assigned: Mathieu Drouet
created: 2026-07-02
edited: 2026-07-02
description: Exposer le registre canonique d'agents en JSON (ou installer registry.json dans ~/.claude) pour que Grismantel arrête de coder le catalogue en dur
---

# ulk agents list --json : registre d'agents lisible par les cockpits externes

## Contexte

Le cockpit **Grismantel** affiche une palette d'agents ulk. Faute de surface machine, il **code
19 agents en dur** — et le catalogue **dérive déjà** (`perf-auditor` et `fluke` n'existent plus ;
c'est `sargeras` pour la perf, `andreide` pour Android).

La source de vérité est `framework/agents/registry.json` (consommée par `ulk export`), mais elle
**n'est pas installée dans `~/.claude`** et n'est exposée par aucune commande list machine :
`ulk agents` n'offre que `stats` (composition/réconciliation), pas de liste structurée.

## Spec

Exposer le registre d'agents en JSON pour consommation externe. Deux options (au choix) :

1. **`ulk agents list --json`** — sortie stdout, une entrée par agent :
   ```json
   [{ "id": "sargeras", "name": "Sargeras", "category": "audit",
      "slash": "/ulk:agents:sargeras", "description": "Audit omniscient 10 axes",
      "featured": true }, … ]
   ```
2. **Installer `registry.json` dans `~/.claude`** lors d'`ulk install`/`update`, à un chemin stable
   documenté, pour lecture directe par les consommateurs.

Champs minimaux attendus : `id`, `name`, `category`, `slash` (commande d'invocation), `description`,
`featured` (bool). Idéalement aussi `managed` (bool : disponible via `ulk ma`).

## Critères d'acceptation

- [ ] Une surface JSON stable listant tous les agents avec `id`/`name`/`category`/`slash`/`description`
- [ ] La commande d'invocation exacte (`/ulk:…`) est dans le payload (pas à reconstruire côté client)
- [ ] Champ `featured` pour piloter la mise en avant sans liste séparée en dur côté client
- [ ] Chemin/commande documenté comme contrat public (versionné, cf. carte update-cache-contract)
- [ ] Rétrocompat : `ulk agents stats` inchangé

## Bénéficiaire

Grismantel — carte `2026-07-02-feat-ulk-registry-dynamic` (palette pilotée par le registre, fin de la dérive).
