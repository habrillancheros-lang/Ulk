---
agent: killbill
path: agents/audit/56-killbill.md
description: Régression structurelle du cost killer avec killswitch Vercel/GitHub/Neon

expect_name: killbill
expect_type: custom-command
expect_model: opus

required_sections:
  - "Modes"
  - "Phase 0 — Detection des plateformes et CLI"
  - "Phase 1 — Audit (delegation)"
  - "Phase 2 — Construction du plan de kill"
  - "Phase 3 — Double confirmation (OBLIGATOIRE avant kill)"
  - "Phase 4 — Execution du killswitch"
  - "Phase 5 — Rapport post-kill"

required_patterns:
  - "Vercel"
  - "Neon"
  - "GitHub"
  - "dry-run"
  - "killswitch"
  - "double confirmation"
  - "vercel"
  - "neonctl"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 5
---

# Justification — killbill

## Pourquoi ces invariants

- **`double confirmation` (Phase 3) OBLIGATOIRE** : killbill exécute des
  actions destructives irréversibles (suppression de branches, suspension
  d'endpoints Neon, suppression de déploiements Vercel). Sans cette phase,
  killbill peut détruire des ressources sur un simple malentendu. Invariant
  de sécurité critique.
- **3 plateformes (Vercel, GitHub, Neon)** : killbill couvre exactement ces 3.
  Perdre une plateforme dans le golden file signifie qu'un refactor supprimant
  son support passerait en CI sans alerte.
- **`dry-run`** : mode par défaut de killbill. Si ce pattern disparaît, le
  mode d'exécution par défaut peut basculer vers le kill réel — catastrophique.
- **`neonctl`** + `vercel` : CLIs requis pour l'exécution. Sans ces références,
  killbill ne peut plus exécuter le killswitch (dégradation silencieuse vers
  instructions manuelles uniquement).
- **Phase 5 rapport post-kill** : livrable final après kill. Sans elle, les
  utilisateurs n'ont pas de trace des actions effectuées ni de guide de restore.
