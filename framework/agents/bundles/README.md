# Agent Bundles

Les bundles regroupent des agents complémentaires par domaine pour réduire la charge cognitive. Chaque bundle couvre un cycle de travail cohérent.

## Bundles disponibles

| Bundle | ID | Agents | Description |
|--------|----|--------|-------------|
| [Frontend](./frontend.md) | ULK-023 | brique · frontend-qa · visual-auditor | Design → composant → audit → validation visuelle |
| [Backend](./backend.md) | ULK-024 | vision · robocop · sargeras (axe perf) | Audit code → correction erreurs → optimisation performance |
| [Mobile](./mobile.md) | ULK-025 | agamotto · isaac · bill | Design system → API → starter kit iOS + Android |

## Utilisation

Les bundles sont documentationnels — ils décrivent des groupes d'agents et leurs workflows combinés. Invoquer chaque agent individuellement via son invocation (`/ulk:nom`).

## Installation

```bash
./install.sh    # Installe tous les agents ulk globalement
```
