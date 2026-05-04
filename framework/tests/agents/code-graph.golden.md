---
agent: code-graph
path: agents/audit/63-code-graph.md
description: Régression structurelle du navigateur AST monorepo code-graph

expect_name: code-graph
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Mission"
  - "Phase 0 — Vérification prérequis"
  - "Phase 1 — Query AST"
  - "Phase 2 — Ciblage et filtrage"
  - "Phase 3 — Rapport compact"
  - "Phase 3B — Fallback (MCP absent ou en erreur)"
  - "Limites connues"
  - "Installation (prérequis)"
  - "Intégration"
  - "Règles impératives"

required_patterns:
  - "get_file_overview"
  - "get_function_body"
  - "get_call_graph"
  - "fichier:ligne:symbole"
  - "--with-code-graph"
  - "Python 3.10+"
  - "Tree-sitter"
  - "sargeras"
  - "ed209"
  - "fallback"
  - "50 lignes"
  - "ADOPT-CONDITIONAL"
  - "−8.2×"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "read-write"
  - "write:*"

min_table_rows: 5
---

# Justification — code-graph

## Pourquoi ces invariants

- **Phase 0 prérequis obligatoire** : code-graph DOIT vérifier que Python 3.10+ et l'index Tree-sitter sont disponibles. Si cette phase disparaît, l'agent peut lancer des requêtes MCP sans index et silencieusement retourner des résultats vides sans diagnostic.

- **4 outils MCP clés** (get_file_overview, get_function_body, get_call_graph, find_symbol) : ce sont les 22 outils du MCP code-review-graph — les 3 principaux doivent être présents. En supprimer un réduit la couverture des cas d'usage et force inutilement le fallback.

- **Format compact `fichier:ligne:symbole`** : c'est le contrat de sortie vers sargeras et ed209. Si ce format change, les parseurs en aval cassent.

- **Seuil 50 lignes** : règle critique anti-overhead. Si elle disparaît, l'agent lance des requêtes MCP coûteuses sur des fichiers triviaux (gain négatif : 0.7× mesuré dans le spike ULK-213).

- **Fallback Phase 3B** : le MCP a 66 bugs actifs (mai 2026). Sans fallback explicite, l'agent bloque silencieusement. La Phase 3B garantit la dégradation gracieuse.

- **Références sargeras + ed209** : code-graph est un sous-agent de ces deux auditeurs. Si les références disparaissent, le contexte d'intégration est perdu et les orchestrateurs ne savent plus quand déléguer.

- **ADOPT-CONDITIONAL et −8.2×** : le verdict du spike doit rester visible dans l'agent pour que les consommateurs comprennent les conditions d'utilisation et ne surestiment pas le gain.

- **permissions: read-only** : code-graph ne doit jamais écrire. C'est un agent de navigation pur. Le frontmatter doit le refléter explicitement.

## Volume tableaux ≥ 5

code-graph a une table de limites (5 lignes minimum) et une table de distinction outils. 5 est un plancher minimal qui détecte une amputation grossière de la section Limites.
