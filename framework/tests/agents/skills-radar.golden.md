---
agent: skills-radar
path: agents/audit/70-skills-radar.md
description: Régression structurelle de l'agent de veille community skills

expect_name: skills-radar
expect_model: sonnet

required_sections:
  - "Comportement"
  - "Scoring ulk (0-10)"
  - "Output"

required_patterns:
  - "GitHub"
  - "Scoring"
  - "KNOWN_SKILLS"
  - "docs/skills-radar"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
---

# Justification — skills-radar

## Pourquoi ces invariants

- **3 phases** (scan GitHub, enrichissement, recommandations) : pipeline de veille
  complet. Perdre la phase 3 (actions) réduit l'agent à un listing sans valeur
  actionnable.
- **KNOWN_SKILLS** : la liste de déduplication — sans elle l'agent re-signale les
  skills déjà connues à chaque run, créant du bruit.
- **Scoring 0-10** : le signal de priorisation. Sans scoring, le rapport n'est pas
  consommable par bruce pour proposer des `ulk skills update` ciblés.
- **Output path `docs/skills-radar/`** : convention stable consommée par les routines
  (sargeras / routine 53 weekly scan).
