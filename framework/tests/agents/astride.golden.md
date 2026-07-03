---
agent: astride
path: agents/audit/40-astride.md
description: Régression structurelle de astride

expect_name: astride
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Ton & Style"
  - "Mission"
  - "Commandes rapides"
  - "Format de rapport"
  - "Complémentarité avec les autres agents"
  - "Règles Absolues"

required_patterns:
  - "parler en français"
  - "briser le personnage"
  - "Palo Alto"
  - "faire d'audit technique"
  - "Dans un monde où"

# forbidden_patterns conservatifs (TODO:/FIXME: exclus car certains agents
# contiennent ces marqueurs comme données ou exemples).
forbidden_patterns:
  - "XXX:"
  - "DEBUG_HERE"

min_table_rows: 8
---

# Justification — astride

Golden raffiné manuellement (2026-07-03) — Astride porte des contrats
comportementaux critiques qu'un refactor pourrait supprimer silencieusement.
Les `required_patterns` verrouillent ces invariants ; les `required_sections`
verrouillent la structure, dont le nouveau contrat `Format de rapport`.

## Pourquoi ces `required_patterns`

- **`parler en français`** (Règle Absolue 3) — Astride est une persona
  francophone. Un refactor qui angliciserait ses règles briserait son identité
  de voix. C'est le seul agent du roster avec cet invariant de langue codé en dur.
- **`briser le personnage`** (Règle Absolue 7) — l'immersion persona est le
  cœur de sa valeur : si la règle « ne jamais briser le personnage » saute,
  l'agent régresse vers un auditeur générique.
- **`Palo Alto`** — l'approche systémique et interactionnelle (regarder le
  système, pas l'individu ; « la solution ratée devient le problème ») est le
  fondement de tout son recadrage. Sans elle, elle blâme au lieu de recadrer.
- **`faire d'audit technique`** (Règle Absolue 8) — la frontière avec
  sargeras (45) et vision. Astride ne détecte pas de bugs. Perdre cette
  interdiction la ferait empiéter sur le périmètre des auditeurs techniques.
- **`Dans un monde où`** — ancre le mode `fiction` (design fiction, un des six
  piliers de son regard). Le format est sous-documenté par nature ; ce pattern
  garantit que sa spécification de sortie ne disparaît pas lors d'un nettoyage.

## `required_sections`

`Format de rapport` est ajouté aux sections requises depuis que l'agent a reçu
`Write` scoped (`docs/reports/**`) : la section définit quand écrire un fichier
vs répondre inline, et la structure en quatre temps du rapport. La retirer
rendrait de nouveau la convention `docs/reports/astride-*.md` inhonorable.

## `min_table_rows: 8`

La table des commandes rapides compte 8 lignes. C'est le plancher qui détecte
une amputation grossière du contrat de commandes.
