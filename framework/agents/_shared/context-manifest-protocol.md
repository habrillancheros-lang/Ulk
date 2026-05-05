# Context Manifest Protocol — ULK-CM1

> Spec du frontmatter étendu pour déclarer les **dépendances** et le **budget de contexte** d'un agent. Permet à Bruce de calculer un coût avant routing, et de prévenir le context rot.

---

## Pourquoi

Avec 69+ agents, certains chargent 4-5 skills + 3 MCPs + 8 fichiers `_shared/` au démarrage. Sur des MCPs verbeux (Linear avec 80 tickets, GitHub avec 200 PRs), une seule réponse peut bouffer 30K tokens. Le résultat : **context rot dès le premier appel**, tous les agents avals en pâtissent.

Ce protocole formalise une déclaration de **manifest** par agent, parsée par `generate-registry.cjs` et exploitable par Bruce pour :

1. **Refuser un routing** dont la somme des budgets dépasse le budget de session
2. **Prévenir l'utilisateur** avant un appel coûteux
3. **Capper les sorties MCP** au-delà du seuil déclaré
4. **Auditer** les agents les plus coûteux (alimentation Sargeras axe `coût` et Killbill 56)

---

## Frontmatter — Champs ajoutés

```yaml
---
name: agent-name
type: custom-command
description: ...
tools: ...
model: opus | sonnet
phase: review

# Existants (rappel) — ULK-044
triggers: ...
inputs: ...
outputs: ...
stack: ...
cost: low | medium | high

# NOUVEAUX — ULK-CM1 (tous optionnels, défaut sécurisé)
context_budget: 12000              # Budget d'entrée souhaité, en tokens
loads_skills: skill1, skill2       # Skills attendues chargées (CSV)
loads_mcps: github, linear         # MCPs sollicités (CSV)
loads_files: docs/spec.md          # Fichiers projet lus systématiquement (CSV)
mcp_cap_strategy: truncate         # truncate | summarize | paginate | none
mcp_cap_threshold: 4000            # Seuil tokens par réponse MCP
---
```

### Conventions de nommage

Le protocole utilise des **clés plates** (`loads_skills` plutôt que `loads.skills`) parce que le parser frontmatter de `generate-registry.cjs` est zero-dep et ne supporte pas l'imbrication YAML. Logiquement on parle d'un namespace `loads.*`, mais physiquement le YAML reste plat. À l'avenir, si le parser est étendu, ces champs pourront être migrés vers une forme imbriquée sans casser le contrat sémantique.

### Valeurs par défaut

| Champ | Défaut implicite | Quand le déclarer |
|-------|------------------|-------------------|
| `context_budget` | 8000 | Toujours pour les orchestrateurs et agents `review`/`audit` |
| `loads_skills` | `[]` | Si l'agent invoque explicitement une skill |
| `loads_mcps` | `[]` | Si l'agent appelle un serveur MCP (Linear, Notion, GitHub, Figma…) |
| `loads_files` | `[]` | Si l'agent lit toujours certains fichiers (spec.md, todo.md…) |
| `mcp_cap_strategy` | `truncate` | Si l'agent fait des appels MCP réputés verbeux |
| `mcp_cap_threshold` | 4000 | Idem |

---

## Calcul du budget total estimé

```
total_estimé(agent) =
    context_budget                         # déclaré par l'agent
  + Σ taille(fichier) for fichier in loads_files
  + Σ taille(skill_definition) for skill in loads_skills
  + Σ mcp_cap_threshold for mcp in loads_mcps   # plafond, pas mesure réelle
```

Bruce calcule cette somme **avant** d'invoquer l'agent. Si elle dépasse 60% du budget de session restant, il :
1. Demande confirmation à l'utilisateur
2. Suggère un agent alternatif moins coûteux si présent
3. Propose un `/compact` proactif (cf. `_shared/context-hygiene-protocol.md` règle 4)

---

## Stratégies de capping MCP

Quand un appel MCP retourne plus que `mcp_cap_threshold` tokens estimés :

| Stratégie | Comportement | Quand l'utiliser |
|-----------|--------------|-----------------|
| `truncate` | Garde les N premiers tokens, suffixe `[…tronqué]` | Listes triées par pertinence (search, recent) |
| `summarize` | Délègue à un LLM local (apfel/ollama) ou Claude pour résumer | Réponses denses (tickets, issues longues) |
| `paginate` | Force un re-call avec `cursor` ou `page` | MCPs supportant la pagination native |
| `none` | Aucun capping (à éviter, justifier en commentaire) | Cas où l'intégralité est nécessaire |

L'outil de référence pour mesurer/tronquer : `framework/tools/mcp-budget-check.sh`.

---

## Audit des manifests

```bash
# Lister les agents sans context_budget déclaré
node -e '
const r = require("./framework/agents/registry.json");
console.log(r.agents.filter(a => !a.context_budget).map(a => a.name).join("\n"));
'

# Top 10 agents les plus coûteux (budget déclaré)
node -e '
const r = require("./framework/agents/registry.json");
r.agents
  .filter(a => a.context_budget)
  .sort((a,b) => b.context_budget - a.context_budget)
  .slice(0, 10)
  .forEach(a => console.log(a.context_budget.toString().padStart(6), a.name));
'
```

À intégrer dans Sargeras (45) sous l'axe `coût` et dans Killbill (56) au prochain refresh.

---

## Roll-out plan

### Phase 1 — Pilotage (cette PR)

3 agents-pilotes représentatifs :

| Agent | Justification |
|-------|---------------|
| `bruce` (25) | Orchestrateur principal, le plus chargé en `extends:` |
| `sargeras` (45) | Audit 10-axes, exemple typique de chargement lourd |
| `task-runner` (04) | Boucle d'exécution, sensibilité contexte critique |

### Phase 2 — Propagation (PR ultérieures)

- Tous les orchestrateurs (bruce, blackemperor, lovecraft, project-decomposer, mathieu, tony)
- Tous les agents avec MCPs déclarés (brigitte, bifrost, friday)
- Tous les agents `audit/` (10 agents)

### Phase 3 — Enforcement

- Bruce refuse de router vers un agent sans `context_budget` (warning seul d'abord, hard refus après 1 cycle)
- Sargeras axe `coût` calcule un score sur les budgets déclarés
- Killbill (56) intègre le budget cumulé dans son rapport de cost-killing

---

## Lien avec les autres protocoles

- `_shared/context-hygiene-protocol.md` — règles 1-4 (rewind/clear/sub-agents/compact). Le manifest aide à respecter la **règle des 50%**.
- `_shared/discovery-protocol.md` — frontmatter étendu, dont ce protocole est une extension thématique.
- `_shared/cli-tools-protocol.md` — priorité CLI > MCP. Quand un CLI existe (ex: `gh` au lieu de `mcp__github__`), le MCP n'a pas à être déclaré.
- `_shared/local-llm-protocol.md` — la stratégie `summarize` peut déléguer à apfel/ollama gratuitement.

---

*Spec ULK-CM1 — context manifest pour prévenir le context rot et alimenter le calcul de coût pré-routing.*
