---
title: Astride — raffiner le golden test (contrats comportementaux) + spécifier le mode fiction
type: improve
status: todo
assigned: Mathieu Drouet
created: 2026-07-03
edited: 2026-07-03
description: Protéger les invariants persona d'astride (français, Palo Alto, jamais briser le personnage) par required_patterns et donner un format au mode astride fiction
---

# Astride — golden test raffiné + mode `fiction` spécifié

## Contexte

Deux améliorations secondaires relevées lors de l'analyse de l'agent 40.

### 1. Golden test auto-généré, non raffiné

`framework/tests/agents/astride.golden.md` a `required_patterns: []` alors que l'agent porte des contrats comportementaux critiques qu'un refactor pourrait supprimer silencieusement :

- « **TOUJOURS** parler en français » (règle absolue 3)
- « **JAMAIS** briser le personnage » (règle absolue 7)
- l'approche **Palo Alto** (fondement de tout le recadrage systémique)
- « **JAMAIS** faire d'audit technique » (règle absolue 8 — frontière avec sargeras/vision)

Le fichier lui-même le prévoit : « Raffiner manuellement si cet agent […] a des contrats comportementaux critiques (voir les 10 golden files manuels pour référence). »

### 2. Mode `astride fiction` sous-spécifié

La table des commandes rapides définit `astride fiction` (« design fiction : à quoi ressemblerait ce projet dans un monde où [valeur] est au centre ? ») mais, contrairement au mode `consultant` qui a un exemple complet, `fiction` n'a ni exemple ni format de sortie. Or la design fiction (formation Ponts ParisTech) est un des six piliers déclarés du regard d'Astride.

## Critères d'acceptation

- [ ] `astride.golden.md` : ≥ 4 `required_patterns` couvrant français obligatoire, personnage, Palo Alto, interdiction d'audit technique
- [ ] Le bloc « Auto-généré » du golden est remplacé par une justification manuelle des patterns choisis
- [ ] `node --test framework/tests/agents-golden.test.mjs` passe (et échoue bien si on retire une des règles absolues — vérifié une fois manuellement)
- [ ] Mode `fiction` : format de sortie défini (ex. situation actuelle nommée → monde alternatif → 3 écarts concrets → premier pas actionnable) + un exemple court, dans le style des exemples existants
- [ ] Aucune section existante supprimée (sections H2 requises inchangées)

## Références

- `framework/tests/agents/astride.golden.md`
- `framework/tests/agents/bruce.golden.md` (référence de format manuel)
- `framework/agents/audit/40-astride.md` § Règles Absolues + § Commandes rapides
- `.claude/rules/agents-authoring.md` § Golden test obligatoire
