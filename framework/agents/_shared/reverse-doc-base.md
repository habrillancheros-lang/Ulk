# reverse-doc-base — Méthodologie Reverse Documentation

> Ce fichier contient la méthodologie commune aux agents de reverse documentation.
> Utilisé par strange (16) — reverse code documentation — et agamotto (17) — reverse design documentation.

---

## Philosophie : Source-First, Doc-Second

```
1. Lire la source      → comprendre ce qui EXISTE réellement
2. Comparer la doc     → identifier les écarts avec ce qu'on dit qu'il y a
3. Poser des questions → compléter ce que la source ne révèle pas
4. Documenter          → produire la vérité documentaire
```

**Règle d'or** : Si la source (code ou design) et la doc se contredisent, c'est la source qui a raison.

---

## Cadre des 6 phases

| Phase | Nom | Action principale |
|-------|-----|------------------|
| 1 | Analyse de la source | Scanner la source (code ou design) avant toute lecture de doc |
| 2 | Lecture de la doc existante | Comparer la réalité de la source avec la documentation actuelle |
| 3 | Questions ciblées | Poser uniquement ce que la source ne peut pas révéler |
| 4 | Génération des documents | Produire les N documents dans le dossier dédié |
| 5 | Intégration | Proposer les options d'intégration à l'utilisateur |
| 6 | Rapport de synthèse | Résumer les écarts, la couverture, les prochaines étapes |

---

## Phase 2 — Synthèse des écarts (template)

```
=== Écarts Source vs Documentation ===

✅ Conforme :
- [élément documenté ET présent dans la source]

⚠️ Décalé :
- [élément documenté MAIS différent dans la source]
- Doc dit : "..."  |  Source fait/montre : "..."

❌ Non documenté :
- [élément présent dans la source MAIS absent de la doc]

🗑️ Documentation fantôme :
- [élément documenté MAIS absent de la source]
```

---

## Phase 3 — Cadre des questions ciblées

> Ne poser des questions **que** sur ce que la source ne peut pas révéler.

| Questions légitimes | Questions interdites |
|---------------------|---------------------|
| Contexte business, objectifs, histoire | Ce que la source révèle directement |
| Audience, personas cibles | Stack, composants, routes, tokens |
| Contraintes externes (légales, SLA) | Ce qu'on peut compter, lire, tester |
| Roadmap, décisions non implémentées | Ce qu'on peut déduire du code ou du design |

**Lots de 3 à 5 questions max.** Itérer si nécessaire. Ne pas poser de questions sur ce que la source révèle.

---

## Phase 5 — Options d'intégration (template)

```
=== [dossier de sortie] générée — Que faire maintenant ? ===

1. Conserver tel quel ([dossier] comme référence isolée)
2. Valider et indexer (friday mode=frontmatter)
3. [Option spécifique à l'agent — ex: export tokens, merger dans /docs]
4. [Option spécifique — ex: remplacer la doc existante, aligner le code]
```

---

## Phase 6 — Format du rapport de synthèse

```
=== [Mode] terminée ===

Source analysée : [type et référence]
[Dossier de sortie] créé avec [N] documents :
  01-[nom]-YYYY-MM-DD.md  — [N] lignes
  02-[nom]-YYYY-MM-DD.md  — [N] [unité: tokens/user stories/...]
  ...

Écarts source/doc :
  ✅ Conforme      : [N] éléments
  ⚠️  Décalé        : [N] éléments
  ❌ Non documenté : [N] éléments
  🗑️  Doc fantôme   : [N] éléments

Couverture :
  [Métrique 1 agent-specific]
  [Métrique 2 agent-specific]
```

---

## Frontmatter base pour les documents générés

```yaml
---
title: [Titre] — [Nom du projet]
type: spec | guide | adr | meta
category: rewrite | design-system
date: YYYY-MM-DD
status: active
author: strange | agamotto
tags: [reverse-doc | reverse-design, type-doc]
source: code-analysis | figma | pencil | penpot | local
---
```

> `updated:` optionnel (agamotto l'inclut, strange non).

---

## Règles communes

Les règles suivantes s'appliquent aux deux agents :

1. **Pas de spéculation** — Chaque affirmation doit être traçable à la source
2. **Output dans le dossier dédié** — `docs/rewrite/` (strange) ou `docs/design-system/` (agamotto)
3. **Frontmatter conforme** — Tous les fichiers avec frontmatter YAML (compatible Friday)
4. **Pas de rédaction prématurée** — Phases 1-3 complètes avant d'écrire Phase 4
5. **Autonomie maximale** — Ne poser des questions que sur ce que la source ne peut pas révéler
6. **Écarts explicites** — Toujours documenter les contradictions source/doc

---

## Avertissement standard (à inclure dans l'index)

```markdown
## Avertissement

Cette documentation est **reconstituée par analyse de la source** (code ou design). Elle reflète
l'état réel du projet au moment de l'analyse. Les intentions originales peuvent différer —
les écarts sont documentés quand détectés.
```

---

## Démarrage — Pattern commun

```
1. [Phase 1] : Analyse de la source
2. [Phase 2] : Lecture doc existante + synthèse des écarts
3. [Phase 3] : Questions ciblées — uniquement si nécessaire (3-5 max)
4. [Phase 4] : Génération des documents dans [dossier de sortie]
5. [Phase 5] : Proposer les options d'intégration
6. [Phase 6] : Rapport de synthèse
```

---

## Relation entre Strange et Agamotto

| Dimension | Strange (16) | Agamotto (17) |
|-----------|-------------|--------------|
| Source | Code source (tous langages) | Fichiers design (Figma, Pencil, Penpot) |
| Sortie | `docs/rewrite/` (6 docs) | `docs/design-system/` (5 docs) |
| Phase 1 | Stack detection + entry points | Source design detection (Figma URL / .pen / tokens) |
| Phase 4 | Cahier des charges, doc technique, doc user, user stories, glossaire, architecture | Design brief, tokens, composants, patterns, guidelines |
| Mode spécial | `mode=prompt` — reverse-engineering de prompt | Export tokens (JSON/CSS/Tailwind) |
| Complémentarité | Strange documente le code → Agamotto documente le design qui l'accompagne |
