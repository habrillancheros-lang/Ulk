# Managed Agents Protocol

> Protocole de portage des agents ulk vers Managed Agents Anthropic (beta).
> Référence pour : tout agent qui veut être exécutable en cloud session sans machine locale.
> Beta header requis : `anthropic-beta: managed-agents-2026-04-01`

---

## 1. Quand porter un agent en Managed Agent ?

Un agent est candidat au portage si **toutes** ces conditions sont remplies :

| Critère | Explication |
|---------|-------------|
| **Stateless** | Pas de mémoire locale nécessaire entre les sessions (ou mémoire externalisable via custom tool) |
| **Déclenchable sans humain** | Fonctionne sur cron ou webhook GitHub sans intervention manuelle |
| **Pas de filesystem local requis** | Le repo est monté dans `/mnt/repo/` — pas d'accès à `~/.claude/` ou aux paths host |
| **Phase longue > 10 min** | Sessions autonomes longues (audit, checkpoint quotidien, mémoire) |
| **Output persistable** | Le rapport est écrit dans `/mnt/session/outputs/` ou via custom tool host-side |

**Agents portés** : `2b3` (checkpoint quotidien), `sargeras` (audit 10 axes), `ed209` (audit sécu), `ci-guard` (CI auto-fix), `lovecraft` (memory capture), `thor` (pipeline overnight), `loki` (dream mode exploration).

Agents **non portables** sans refactoring : agents interactifs (`AskUserQuestionTool`), agents avec mémoire locale non externalisable, agents qui lisent `~/.claude/`.

---

## 2. Checklist de portage

### 2.1 Frontmatter `managed-agents:`

> **Pinning volontaire** : le champ `model:` du manifest managed pinne une version exacte (ex. `claude-sonnet-4-6`), par exception à la règle alias-only de `model-policy.md` — reproductibilité des runs autonomes. Le bump des pins fait partie de la checklist de sortie de modèle (kata durabilité).

Ajouter un bloc `managed-agents:` dans le frontmatter YAML de l'agent source (`framework/agents/<category>/<name>.md`).

**Champs disponibles :**

```yaml
managed-agents:
  model: claude-sonnet-4-6          # Toujours sonnet en MA (override opus local)
  environment: ulk-audit            # ulk-audit | ulk-dev | ulk-ci
  tools: [bash, computer, web_fetch] # (audit/read-only uniquement)
  custom_tools: [git_commit, git_push] # (dev/write uniquement)
  trigger: cron-daily-18h           # ou webhook-check_suite.completed
  task_budget: 200000               # Tokens max (beta — max 200 000)
  output_path: /mnt/session/outputs/ed209-{ts}.md
  memory_store: true                # (lovecraft uniquement)
  sync_target: docs/_memory/        # (lovecraft uniquement)
  mode: memory-capture              # (lovecraft uniquement)
```

**Exemples réels par agent :**

```yaml
# ed209 — audit read-only
managed-agents:
  model: claude-sonnet-4-6
  environment: ulk-audit
  tools: [bash, computer, web_fetch]
  output_path: /mnt/session/outputs/ed209-{ts}.md

# sargeras — audit read-only + budget token
managed-agents:
  model: claude-sonnet-4-6
  environment: ulk-audit
  tools: [bash, computer, web_fetch]
  task_budget: 200000
  output_path: /mnt/session/outputs/sargeras-{ts}.md

# 2b3 — checkpoint dev avec git
managed-agents:
  model: claude-sonnet-4-6
  environment: ulk-dev
  custom_tools: [git_commit, git_push]
  trigger: cron-daily-18h
  output_path: /mnt/session/outputs/2b3-{ts}.md

# ci-guard — webhook CI
managed-agents:
  model: claude-sonnet-4-6
  environment: ulk-ci
  custom_tools: [gh_pr_create]
  trigger: webhook-check_suite.completed
  output_path: /mnt/session/outputs/ci-guard-{ts}.md

# lovecraft — memory capture
managed-agents:
  model: claude-sonnet-4-6
  environment: ulk-dev
  mode: memory-capture
  memory_store: true
  output_path: /mnt/memory/{store}/
  sync_target: docs/_memory/

# thor — pipeline overnight autonome
managed-agents:
  model: claude-sonnet-4-6
  environment: ulk-dev
  custom_tools: [git_commit, git_push, gh_pr_create, resend_email]
  trigger: on-demand
  task_budget: 200000
  output_path: /mnt/session/outputs/thor-{ts}.md

# loki — exploration overnight (dream mode)
managed-agents:
  model: claude-sonnet-4-6
  environment: ulk-audit
  tools: [bash, computer, web_fetch]
  trigger: on-demand
  task_budget: 100000
  output_path: /mnt/session/outputs/loki-{ts}.md
```

**Règle modèle** : `model: opus` dans le frontmatter local → `model: claude-sonnet-4-6` dans `managed-agents:`. Le bloc `managed-agents:` prend toujours le dessus sur le champ `model:` racine.

### 2.2 Environnements — choisir le bon

Trois environnements prédéfinis dans `framework/managed-agents/_shared/environments/` :

| Environnement | Agents | File access | Bash | Réseau | Custom tools |
|---------------|--------|-------------|------|--------|--------------|
| `ulk-audit` | ed209, sargeras | `/mnt/repo/**` read-only | grep, find, cat, git log/diff/show | web_fetch + web_search | aucun |
| `ulk-dev` | 2b3, lovecraft | `/mnt/repo/**` + `/mnt/session/outputs/**` read-write | + git add/commit, npm, npx tsc | désactivé | git_push, gh_pr_create, memory_sync_write |
| `ulk-ci` | ci-guard | `/mnt/repo/**` read-only | grep, find, cat, git log/diff | désactivé | gh_pr_create |

**Variables d'environnement runtime** (passées par l'orchestrateur, jamais dans le sandbox) :

| Variable | Requis | Description |
|----------|--------|-------------|
| `ANTHROPIC_API_KEY` | Toujours | Clé API Anthropic |
| `ULK_IDS_JSON` | Triggers Vercel/Lambda | Contenu de `.ulk/managed-agents/ids.json` (JSON ou base64) |
| `GITHUB_WEBHOOK_SECRET` | webhook-github.ts | Secret HMAC pour valider la signature GitHub |
| `GH_TOKEN` | Orchestrateurs avec gh_pr_create | Token GitHub — côté host uniquement, jamais dans le sandbox |
| `MEMORY_STORE_ID` | lovecraft-memory-capture | ID du memory store Anthropic |
| `RUN_URL` | ci-guard standalone | URL du run CI échoué |

### 2.3 Custom Tools (Pattern 9)

Les custom tools permettent à l'agent cloud d'exécuter des actions sur la machine hôte (git, gh CLI) sans exposer de secrets dans le sandbox.

**Règles impératives :**

1. **`execFileSync` avec tableau d'args** — ne jamais interpoler les inputs utilisateur dans une chaîne de commande shell (risque d'injection). Utiliser le tableau `["commit", "-m", message]`.
2. **Secrets côté host uniquement** — le `GH_TOKEN` et autres secrets ne transitent jamais dans le prompt ni dans le payload du custom tool.
3. **Validation path traversal** pour les outils d'écriture — vérifier `absPath.startsWith(baseDir)` avant toute écriture (voir `lovecraft-memory-capture.ts`).
4. **Inputs typés** — caster avec `String(input.field ?? "default")` avant usage.
5. **Résultat JSON** — retourner `{ success: boolean, ... }` — le SDK serialise en JSON automatiquement.

**Pattern type (extrait de `2b3.ts`) :**

```typescript
function handleGitCommit(input: Record<string, unknown>) {
  const message = String(input.message ?? "chore(2b3): checkpoint automatique");
  const files   = (input.files as string[]) ?? ["."];
  execFileSync("git", ["add", ...files]);           // args tableau — sécurisé
  execFileSync("git", ["commit", "-m", message]);
  return { success: true, hash: "..." };
}
```

**Pattern anti-traversal (extrait de `lovecraft-memory-capture.ts`) :**

```typescript
const absPath = path.resolve(baseDir, relPath);
if (!absPath.startsWith(baseDir)) continue; // block path traversal
```

### 2.4 Golden tests `.golden.md`

Un golden test documente les invariants du portage. Il vit dans `framework/tests/managed-agents/<name>.golden.md`.

**Structure standard :**

```markdown
# Golden Test — <Nom> Managed Agents Portage

## Invariants frontmatter (<source>.md)
(tableau champ / valeur attendue)

## Invariants du générateur (generate-managed-agents.cjs)
(commande --dry-run + résultat attendu)

## Invariants orchestrateur (orchestrators/<name>.ts)
(liste des propriétés vérifiables du .ts)

## Invariants du flux / rapport de sortie
(checklist des sections ou étapes obligatoires)

## Patterns interdits
(liste de ce qui ne doit JAMAIS apparaître)
```

**Créer un golden test :**

1. Copier un `.golden.md` existant comme base
2. Compléter avec les invariants réels de l'agent
3. Vérifier manuellement avec `node framework/cheatheet/generate-managed-agents.cjs --agent <name> --dry-run`

Les golden tests servent de spec de non-régression — ils ne sont pas exécutés automatiquement pour l'instant, mais sont relus lors des PRs qui modifient le générateur.

### 2.5 Orchestrateur TypeScript

Un orchestrateur TypeScript est requis pour tout agent avec **custom tools** ou **comportement complexe** (reconnexion, gestion du task budget, lecture de fichiers locaux avant le kickoff).

Pour les agents simples (audit read-only, pas de custom tools), l'orchestrateur minimal suffit via `ulk ma <name> "<prompt>"`.

**Quand créer un orchestrateur `.ts` dédié :**

- Custom tools requis (`git_commit`, `git_push`, `gh_pr_create`, `memory_sync_write`)
- Lecture de fichier local avant le kickoff (ex: `MEMORY.md` pour lovecraft)
- Output local à écrire après l'exécution (`docs/audits/<name>-YYYY-MM-DD.md`)
- Trigger webhook avec validation de signature (ci-guard)

**Template de base :** `framework/managed-agents/_shared/orchestrator-template.ts`

Structure d'un orchestrateur :

```typescript
import { runAgent } from "../_shared/orchestrator-template.js";

// 1. loadAgentId(name) — lit .ulk/managed-agents/ids.json
// 2. handleCustomTool(input) — execFileSync avec tableau d'args
// 3. buildKickoffPrompt() — prompt de démarrage
// 4. main() → runAgent({ agentId, kickoffPrompt, onText, onCustomTool })
```

Patterns implémentés dans `orchestrator-template.ts` :
- **Pattern 1** — Reconnect avec dedup (`last_event_id`) — max 3 tentatives, backoff exponentiel
- **Pattern 5** — Terminaison propre sur `agent.stop`
- **Pattern 9** — Custom tool host-side

---

## 3. Commandes

```bash
# Générer tous les YAML managed-agents depuis les frontmatter
node framework/cheatheet/generate-managed-agents.cjs

# Générer pour un seul agent (dry-run)
node framework/cheatheet/generate-managed-agents.cjs --agent ed209 --dry-run
node framework/cheatheet/generate-managed-agents.cjs --agent sargeras --dry-run

# Lancer un agent cloud (CLI ulk)
ulk ma sargeras "Audit le repo ulk — 10 axes, rapport dans docs/audits/"
ulk ma ed209 "Audit sécurité framework/agents/ — OWASP top 10"

# Lancer via orchestrateur TypeScript
ANTHROPIC_API_KEY=sk-... node -r ts-node/register framework/managed-agents/orchestrators/ed209.ts
ANTHROPIC_API_KEY=sk-... node -r ts-node/register framework/managed-agents/orchestrators/2b3.ts

# Activer le support Managed Agents (génère les YAMLs + copie les templates)
./install.sh --with-managed-agents

# Audit pré-install avec MA (sans écrire dans ~/.claude)
ulk install --audit-only --with-managed-agents   # → .ulk-reports/ma-audit-<ts>.json
```

**IDs agents** : `.ulk/managed-agents/ids.json` — format `{ "agents": { "ed209": "agt_xxx", ... } }`. Ce fichier est gitignored. Les IDs sont provisionnés via l'API Anthropic lors du déploiement.

---

## 3bis. Runs longs — règles (Fable 5)

Les sessions managed sont des runs autonomes de longue durée (tours de plusieurs **minutes à heures**). Trois règles, héritées de `model-policy.md` § *Adaptation des prompts à Fable 5* :

1. **Claim-audit** — chaque affirmation du rapport de sortie doit tracer vers un résultat d'outil réel (sortie de commande, diff, test exécuté). Pas de preuve d'exécution → pas de claim.
2. **Autonomie explicite** — le prompt système des orchestrateurs (`orchestrators/<name>.ts`) inclut le rappel : *« tu opères en autonomie, ne demande pas de permission »*. Sans lui, l'agent peut bloquer le run sur une question sans humain pour répondre.
3. **Timeouts clients longs** — configurer les timeouts côté client (ant CLI, orchestrateur TS) pour des tours de minutes à heures ; un timeout court tue silencieusement un run sain.

## 4. Anti-patterns

### 4.1 — `model: opus` dans le YAML généré

Le bloc `managed-agents:` doit toujours overrider avec `claude-sonnet-4-6`. La bêta Managed Agents est testée sur sonnet. Un `model: opus` dans le YAML généré est une erreur de portage.

Vérifier avec : `grep "model:" framework/managed-agents/audit/ed209.agent.yaml` — doit afficher `claude-sonnet-4-6`.

### 4.2 — Secrets dans le prompt ou le rapport

`GH_TOKEN`, `ANTHROPIC_API_KEY` et autres secrets ne doivent jamais être injectés dans le `kickoffPrompt` ni apparaître dans le rapport de sortie. Les custom tools ont accès au token côté host — pas besoin de le transmettre au sandbox.

### 4.3 — Interpolation shell dans les custom tools

Ne jamais construire une commande shell par concaténation de chaînes avec des inputs utilisateur. Utiliser `execFileSync` avec un tableau d'arguments — le tableau isole chaque argument et empêche toute injection.

Exemple incorrect : passer une string interpolée à une fonction shell.
Exemple correct : `execFileSync("git", ["commit", "-m", message])` — args séparés.

### 4.4 — `git push` direct dans le sandbox

L'agent cloud ne doit jamais faire `git push` directement. Le push doit passer par le custom tool `git_push` (host-side), qui seul a accès au token GitHub. Idem pour `gh pr merge` — toujours `--draft` uniquement via `gh_pr_create`.

### 4.5 — Écriture hors des paths autorisés

L'agent ne peut écrire que dans `/mnt/session/outputs/` et, pour `ulk-dev`, dans `/mnt/repo/**`. Tout write vers `/mnt/memory/` doit passer par le custom tool `memory_sync_write` (avec validation anti-traversal). Ne jamais passer un path absolu non validé à une fonction d'écriture filesystem.

---

## 5. Mapping rapide

| Agent | Numéro | MA ID (ids.json) | Environnement | Trigger recommandé | Custom tools |
|-------|--------|-----------------|---------------|--------------------|--------------|
| `2b3` | 08 | `agents.2b3` | `ulk-dev` | cron daily 18h | `git_commit`, `git_push` |
| `sargeras` | 45 | `agents.sargeras` | `ulk-audit` | cron weekly Monday | — |
| `ed209` | 52 | `agents.ed209` | `ulk-audit` | cron monthly / manuel | — |
| `ci-guard` | 54 | `agents.ci-guard` | `ulk-ci` | `check_suite.completed` (failure) | `gh_pr_create` |
| `lovecraft` | 47 | `agents.lovecraft` | `ulk-dev` | cron daily 8h | `memory_sync_write` |

**Sources :**
- Agents sources : `framework/agents/<category>/<numero>-<name>.md` (bloc `managed-agents:`)
- YAMLs générés : `framework/managed-agents/<category>/<name>.agent.yaml`
- Orchestrateurs : `framework/managed-agents/orchestrators/<name>.ts`
- Environments : `framework/managed-agents/_shared/environments/`
- Triggers : `framework/managed-agents/triggers/` (`cron-daily.ts` · `webhook-github.ts`)
- Golden tests : `framework/tests/managed-agents/<name>.golden.md`
- IDs runtime : `.ulk/managed-agents/ids.json` (gitignored)
