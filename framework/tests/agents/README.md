# framework/tests/agents/

Golden files de régression structurelle pour les agents pivots de ulk.

## Pourquoi

Les agents sont des prompts markdown. Une modif silencieuse sur `25-bruce.md` peut
casser le routing sans qu'aucun test n'échoue. Ces fichiers définissent des
**invariants structurels** (sections requises, patterns d'invocation, frontmatter)
qui doivent rester stables d'une version à l'autre.

## Format

Chaque fichier `<agent>.golden.md` contient :

```yaml
---
agent: <nom>
path: agents/<dossier>/<fichier>.md     # relatif à framework/
description: ...

# Frontmatter attendu (égalité stricte, vide = ignoré)
expect_name: <nom>
expect_type: custom-command
expect_model: opus | sonnet

# Sections H2 obligatoires (sans le "## ")
required_sections:
  - "Mission"
  - "Phase 1"

# Substrings qui doivent être présents dans le corps
required_patterns:
  - "Task tool"
  - "subagent_type"

# Substrings qui doivent être absents (markers TODO oubliés, etc.)
forbidden_patterns:
  - "TODO:"
  - "XXX:"

# Volume minimum de lignes de tableau (proxy table d'intentions)
min_table_rows: 50
---

# Justification

Pourquoi ces assertions, quels comportements elles protègent.
```

## Runner

`framework/tests/agents-golden.test.mjs` (node:test, zéro dépendance) découvre
tous les `*.golden.md`, parse le frontmatter, et valide les assertions contre
l'agent référencé.

```bash
node --test framework/tests/agents-golden.test.mjs
```

## Quand mettre à jour un golden file

- **Refactor légitime** : si une section est renommée intentionnellement
  (ex. "Phase 1 : Scan" → "Phase 1 : Reconnaissance"), mettre à jour
  `required_sections` dans le golden file dans le même commit.
- **Suppression de pattern** : si on retire volontairement une feature
  (ex. on supprime le mode `convert` de Shuri), retirer le pattern.

## Quand un test échoue

Lire l'erreur :
- `section manquante` → soit refactor non documenté, soit suppression accidentelle
- `pattern requis manquant` → un comportement clé a été retiré
- `frontmatter.X attendu Y, obtenu Z` → frontmatter modifié (model downgrade,
  changement de type, etc.)

Le fix correct dépend de l'intention : si le changement est voulu, mettre à
jour le golden file ; sinon, restaurer l'agent.

## Périmètre

5 agents pivots couverts (les plus critiques au routing) :

- `bruce` (orchestrators/25) — point d'entrée principal
- `shuri` (docs/01) — pipeline spec/todo/sync
- `godspeed` (session/00) — diagnostic appelé par tous les orchestrateurs
- `2b3` (session/08) — checkpoint fin de session
- `task-runner` (session/04) — exécution des tâches

Extension à 10 agents prévue : ULK-183 (vision, sargeras, robocop, ed209, killbill).
