# Discovery Protocol — ULK-044

> Spec du frontmatter étendu et du mécanisme d'auto-discovery des agents ulk.
> Généré par : `cheatheet/generate-registry.cjs` → `agents/registry.json`

## Principe

Chaque agent est auto-descriptif via son frontmatter YAML. Le générateur
parse ces champs pour construire `agents/registry.json` — source de vérité
machine-readable utilisée par Bruce et les orchestrateurs.

**Règle d'or** : le frontmatter *est* la documentation. Pas de registre manuel.

---

## Frontmatter — Champs obligatoires

```yaml
---
name: agent-name              # Identifiant court (pas d'espaces)
type: custom-command          # Toujours custom-command pour agents/
description: |                # Description complète — utilisée par Claude Code
  Ce que fait l'agent, quand l'invoquer, mots-clés de détection.
tools: Read, Glob, Grep, Bash, Write, Task, AskUserQuestionTool
model: opus | sonnet
phase: review                 # define | plan | build | verify | review | ship | orchestrator
invocation: /ulk:name or "keyword" or "trigger phrase"
---
```

## Frontmatter — Champs optionnels (étendus, ULK-044)

Ces champs enrichissent le registre et permettent le routing dynamique.
Les ajouter progressivement — un agent sans ces champs reste valide.

```yaml
triggers:                     # Mots-clés naturels déclencheurs (array ou CSV)
  - "audit performance"
  - "perf"
  - "Core Web Vitals"

inputs:                       # Ce que l'agent attend en entrée
  - "docs/spec.md"            # Fichier existant requis
  - "CONTEXTE PROJET: block"  # Bloc de contexte inter-agents

outputs:                      # Fichiers/artefacts produits
  - "docs/audits/audit-perf-YYYYMMDD.md"
  - "docs/todo.md (enrichi)"

stack:                        # Stacks supportées (ou "all")
  - "Next.js"
  - "Nuxt"
  - "all"

cost: low | medium | high     # Estimation consommation tokens
```

---

## Skills frontmatter (`community-skills/**/*.md`)

Les skills ont leur propre frontmatter, distinct des agents custom-commands.

```yaml
---
name: skill-name              # Identifiant (utilisé dans /skill-name)
description: |                # Description courte — affichée dans le catalogue
  Ce que fait la skill.
context: fork                 # (CC 2.1.0+, opt-in) — exécute la skill dans un
                              # contexte forké : les appels d'outils ne polluent
                              # pas le contexte de la session principale.
                              # Recommandé pour les skills d'audit (lecture intensive).
                              # ⚠️  Champ ignoré silencieusement si la version CC
                              # ne le supporte pas — aucun risque à l'ajouter.
---
```

### Skills qui bénéficient de `context: fork`

| Skill | Raison |
|-------|--------|
| `context-audit` | Lit de nombreux fichiers de config + settings |
| `raweb-audit` | Audit WCAG intensif en lecture |
| `raam-audit` | Audit mobile intensif en lecture |

> **Analogie agents** : `context: fork` (skills) ≡ `isolation: worktree` (agents).
> Pour les agents, voir `_shared/worktree-protocol.md`.

---

## Phases du cycle de développement

| Phase | Emoji | Agents typiques |
|-------|-------|-----------------|
| `define` | 💡 | tony, rodin, sensei, astride |
| `plan` | 📋 | shuri (mode=todo), ranma, project-decomposer, picsou |
| `build` | 🔨 | task-runner, brique, happy, steve, fluke |
| `verify` | ✅ | test-unit, test-e2e, visual-auditor |
| `review` | 🔍 | sargeras, vision, godspeed, a11y/perf/seo-auditor, robocop |
| `ship` | 🚀 | 2b3, deploy-*, brigitte, friday |
| `orchestrator` | 🎭 | bruce, blackemperor, lovecraft, frontend-orchestrateur |

Multi-phase : `phase: define, plan` (max 3, première = primaire).

---

## Pattern d'invocation générique

Tous les agents s'invoquent via le même pattern — Bruce et les orchestrateurs
n'ont plus besoin de documenter chaque agent individuellement :

```
Task tool → subagent_type: "general-purpose"
Prompt: "Read [agent.file] then follow its instructions.
        Mode: [mode si applicable]
        CONTEXTE PROJET: [bloc contexte]
        [paramètres spécifiques si nécessaire]"
```

**Variables :**
- `[agent.file]` : chemin depuis `agents/registry.json` (champ `file`)
- `[mode]` : optionnel, cf. description de l'agent
- `CONTEXTE PROJET:` : bloc context-protocol.md (économise 3-10K tokens)

---

## Registry — Utilisation par les orchestrateurs

```
# Lookup d'un agent par nom
registry = agents/registry.json
agent = registry.agents.find(a => a.name === "vision")
# → agent.file = "agents/05-vision.md"
# → agent.phase = "review"
# → agent.cost = "medium"

# Listing par phase
auditors = registry.agents.filter(a => a.phase === "review")

# Routing dynamique (Bruce)
candidates = registry.agents.filter(a =>
  a.triggers && a.triggers.some(t => userMessage.includes(t))
)
```

---

## Mise à jour du registre

```bash
node cheatheet/generate-registry.cjs   # depuis la racine du projet
```

À lancer après :
- Ajout d'un nouvel agent
- Modification du frontmatter d'un agent existant
- Changement de phase ou de modèle

Le fichier `agents/registry.json` est commité dans le dépôt — il sert
de snapshot pour les outils offline et les CI.

---

*Spec ULK-044 — convergence avec le champ `phase:` (ULK-048 PR#2)*
