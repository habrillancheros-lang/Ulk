---
agent: feedback-loop
path: agents/audit/69-feedback-loop.md
description: Régression structurelle de l'agent de boucle de rétroaction

expect_name: feedback-loop
expect_model: sonnet

required_sections:
  - "Phase 0 : Vérification des sources"
  - "Phase 1 : Détection des patterns d'échec"
  - "Phase 2 : Agrégation et scoring"
  - "Phase 3 : Génération de patches (mode --patch)"
  - "Phase 4 : Recommandations"
  - "Complémentarité"

required_patterns:
  - "revert"
  - "robocop"
  - "Edit loop"
  - "patch"
  - "--patch"
  - "accountability"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
---

# Justification — feedback-loop

## Pourquoi ces invariants

- **4 patterns** (reverts, robocop-after-agent, edit loops, sessions abandonnées) :
  chaque pattern détecte un mode de défaillance distinct. En supprimer un crée un
  angle mort sur un vecteur d'échec récurrent.
- **Mode --patch** : la capacité de générer des correctifs sur les prompts d'agents
  est la valeur différentielle de cet agent vs un simple rapport.
- **Référence accountability** : la source de données principale ; si la référence
  disparaît, les signaux quantitatifs tombent.
- **robocop comme signal** : invariant méthodologique — robocop invoqué après un agent
  est le signal de défaillance le plus fiable du roster.
