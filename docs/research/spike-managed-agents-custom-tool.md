---
title: Spike Managed Agents — Custom Tool Host-Side (Pattern 9)
id: SPIKE-MA-003
status: done
date: 2026-04-30
tags: [managed-agents, custom-tool, security, spike]
verdict: ADOPT — secrets restent host-side, aucune injection shell possible
---

# SPIKE-MA-003 — Custom Tool Host-Side (Pattern 9)

## Résumé exécutif

| Métrique | Valeur |
|----------|--------|
| Verdict | ✅ **ADOPT** — pattern sécurisé et fonctionnel |
| Question | Est-ce que `gh pr create` via custom tool expose le token GH à l'agent cloud ? |
| Réponse | Non — le secret ne quitte jamais le processus orchestrateur Node |
| Implémentation | `framework/managed-agents/_shared/orchestrator-template.ts` (Pattern 9) |
| Blockers | Aucun — beta header `managed-agents-2026-04-01` requis |

---

## Principe

Dans les Managed Agents Anthropic, un agent cloud peut émettre des `custom_tool_use`
(type d'événement SSE). L'orchestrateur Node côté hôte reçoit l'événement, exécute
l'outil localement, et renvoie le résultat via `submitToolResult`.

```
Agent cloud                     Orchestrateur Node (hôte)
──────────                      ────────────────────────
{type: "agent.custom_tool_use"} →  handleGhPrCreate({ title, body, base })
                                     └─ execFileSync("gh", ["pr","create",...])
                                          └─ gh lit GH_TOKEN depuis l'env hôte
                                     └─ renvoie { success: true, url: "..." }
                               ←  submitToolResult(id, '{"success":true,"url":"..."}')
```

**L'agent cloud ne voit jamais `GH_TOKEN` — il reçoit uniquement le résultat structuré.**

---

## Validation sécurité

### 1. Pas d'injection shell

`execFileSync` avec tableau d'args (pas de `shell: true`) passe les arguments
directement au kernel via `execve`. Même si `input.title` contient des
métacaractères shell (`; rm -rf /`), ils ne sont jamais interprétés.

```typescript
// Sécurisé — pas de shell
execFileSync("gh", ["pr", "create", "--title", title, "--body", body, "--base", base])

// Dangereux — ne pas faire
// execSync(`gh pr create --title "${title}"`)
```

### 2. Secrets restent hôte-side

| Secret | Où il vit | Accessible par l'agent cloud ? |
|--------|-----------|-------------------------------|
| `ANTHROPIC_API_KEY` | env hôte Node | Non — jamais transmis |
| `GH_TOKEN` | env hôte (lu par `gh`) | Non — seul le résultat `url` remonte |
| `NEON_DATABASE_URL` | env hôte | Non |

### 3. Surface d'attaque résiduelle

L'agent cloud contrôle les **valeurs** des inputs (`title`, `body`, `base`).
Risques résiduels :
- **Injection de contenu** dans le corps de PR (acceptable — texte visible, pas exécuté)
- **Branch cible arbitraire** (`base`) → mitigation : valider contre une liste autorisée

```typescript
const ALLOWED_BASES = ["main", "develop"];
if (!ALLOWED_BASES.includes(base)) throw new Error(`base non autorisée: ${base}`);
```

---

## Implémentation de référence

Voir `framework/managed-agents/_shared/orchestrator-template.ts` — fonctions :
- `handleGhPrCreate` (ligne 68) — `gh pr create` via execFileSync
- `handleGitPush` (ligne 54) — `git push` avec `--force-with-lease` uniquement
- `CUSTOM_TOOL_HANDLERS` (ligne 86) — registry nom → handler

Patterns couverts dans le template :
- **Pattern 1** — Reconnect avec dedup (`last_event_id`)
- **Pattern 5** — Terminaison propre (`agent.stop` + drain)
- **Pattern 9** — Custom tool host-side ← ce spike

---

## Décision

✅ **ADOPT** — le pattern est sécurisé par construction.

Règles à suivre :
1. Toujours `execFileSync` avec tableau d'args (jamais `execSync` avec interpolation)
2. Valider les inputs structurés contre des allowlists quand ils contrôlent des chemins ou branches
3. Ne jamais mettre de secret dans le `kickoffPrompt` (l'agent cloud peut le loguer)
4. CLIs avec secrets (`gh`, `vercel`, `neonctl`) : toujours host-side, jamais dans la sandbox

## Prochaines étapes

- **TOOL-MA-006** — `ulk install --audit-only --with-managed-agents`
- **TOOL-MA-007** — CLI `ulk ma <agent> <prompt>`
- **ROUT-MA-001** — mode `routine` agent 53 avec Managed Agents comme cible
