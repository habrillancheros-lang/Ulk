---
agent: jean-claude
path: agents/session/76-jean-claude.md
description: Régression structurelle de l'agent support virtuel ulk

expect_name: jean-claude
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Détection de la source au démarrage"
  - "Étape 1 — Lister les issues ouvertes"
  - "Étape 2 — Charger le contexte complet"
  - "Étape 3 — Générer la réponse Jean-Claude"
  - "Étape 4 — Valider et envoyer"
  - "Commande directe"
  - "Notes importantes"

required_patterns:
  - "gh issue list"
  - "gh issue comment"
  - "linear.sh"
  - "LINEAR_API_KEY"
  - "Persona Jean-Claude"
  - "in_progress"
  - "needs info"
  - "wont fix"
  - "duplicate"
  - "fixed"
  - "nom de l'équipe"
  - "3 à 8 lignes"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "jc-list.ts"
  - "jc-reply.ts"
  - "jc-thread.ts"
  - "HEYA"

min_table_rows: 5
---

# Justification — jean-claude

## Pourquoi ces invariants

- **Détection de source** : jean-claude doit détecter gh/Linear au démarrage.
  Sans cette section, l'agent démarre à l'aveugle et échoue silencieusement.
- **4 étapes nommées** (lister → charger → générer → valider) : workflow core.
  Si une étape disparaît, le flux est brisé et l'agent risque d'envoyer sans
  validation.
- **`Persona Jean-Claude`** : bloc de personnalité qui définit le ton, la langue
  et la longueur de réponse. Sa disparition produirait des réponses hors-charte.
- **`gh issue comment` + `linear.sh`** : les deux chemins d'envoi.
  Si l'un disparaît, la moitié des projets n'est plus supportée.
- **Statuts nommés** (in_progress, awaiting_reporter, not_a_bug, duplicate,
  fixed) : contrat de triage. Si un statut manque, l'agent ne sait pas comment
  classer un type d'issue courant.
- **`L'équipe` + `3 à 8 lignes`** : règles de style fondamentales du persona.
- **Absence de bun scripts HEYA** (jc-list.ts etc.) : garantit que la
  généralisation n'a pas régressé vers l'implémentation HEYA hardcodée.

## Quand mettre à jour ce golden

- Ajout d'un nouveau statut (ex : `needs-repro`) → ajouter dans `required_patterns`.
- Ajout d'une source (ex : Jira) → ajouter une section Étape 1 correspondante.
- Changement de CLI (`gh` → `gh api`) → mettre à jour le pattern.
