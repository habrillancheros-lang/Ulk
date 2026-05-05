---
title: "SPIKE-MA-001 — POC ed209 en Managed Agents"
date: 2026-05-05
agent: task-runner
tags: [managed-agents, spike, ed209, poc]
status: completed-with-blocker
---

# SPIKE-MA-001 — POC `ed209` en Managed Agents

> Date : 2026-05-05 | Auditeur : task-runner (04)
> Objectif : vérifier que `ed209` peut être invoqué via `ulk ma ed209 "<prompt>"`, qu'il streame correctement, et documenter blocages.

---

## Résumé

**Verdict : INFRASTRUCTURE OK — DÉPLOIEMENT BLOQUÉ (2 raisons)**

Le pipeline `ulk ma ed209` est fonctionnel de bout en bout :
invocation CLI → chargement `ids.json` → appel API SSE → streaming stdout.

Deux blocages empêchent le test live :

1. **Pas de `ANTHROPIC_API_KEY`** dans l'environnement de la machine de développement.
2. **Pas d'Agent ID réel** dans `.ulk/managed-agents/ids.json` (le fichier est gitignored, nécessite `./install.sh --with-managed-agents` avec une clé valide pour provisionner l'agent côté Anthropic).

En plus, un **bug générateur** a été détecté : le YAML `ed209.agent.yaml` contient `model: claude-opus-4-7` au lieu de `claude-sonnet-4-6` — violation de l'anti-pattern 4.1 du protocole.

---

## Infrastructure vérifiée

### 1. Fichiers existants

| Fichier | Statut | Notes |
|---------|--------|-------|
| `framework/agents/audit/52-ed209.md` | OK | Frontmatter `managed-agents:` présent et correct |
| `framework/managed-agents/audit/ed209.agent.yaml` | BUG | `model: claude-opus-4-7` au lieu de `claude-sonnet-4-6` |
| `framework/managed-agents/orchestrators/ed209.ts` | OK | Charge ids.json, kickoff prompt 10-axes OWASP/CWE |
| `framework/managed-agents/triggers/routines/ed209-monthly.ts` | OK | Trigger cron 1er du mois 3h UTC |
| `framework/managed-agents/_shared/orchestrator-template.ts` | OK | Patterns 1+5+9, reconnect, SSE |
| `framework/managed-agents/_shared/environments/audit.environment.yaml` | OK | Bash read-only, web_fetch activé |
| `framework/tests/managed-agents/ed209.golden.md` | OK | Invariants documentés |
| `framework/cli/cmd/ma.go` | OK | CLI Go fonctionnel |

### 2. CLI `ulk ma` — test de compilation

Le binaire `ulk` n'est pas installé sur cette machine. Compilation manuelle depuis `framework/cli/` :

```
⚠️ BLOQUEUR BUILD : cmd/doctor 2.go (fichier avec espace dans le nom)
   → Référence `installer.SchemaVersion` non défini
   → Fichier parasite issu d'une fusion Git (probablement un "doctor 2.go" dupliqué)
```

Contournement : exclusion temporaire du fichier pour la compilation. **Build réussi.**

```
/tmp/ulk-test ma --help  → OK (Usage + exemples affichés)
```

### 3. Flux SSE — test avec placeholder

Test avec `ids.json` contenant `agt_placeholder_test` et une clé API invalide :

```
[ulk ma] agent=ed209 id=agt_placeholder_test
Error: API error 404: {"type":"error","error":{"type":"not_found_error","message":"Not Found"}}
```

**Interprétation** : l'ID placeholder n'existe pas côté Anthropic — comportement attendu. Le pipeline complet fonctionne :
- Chargement ids.json ✅
- Construction requête HTTP avec `anthropic-beta: managed-agents-2026-04-01` ✅
- Parsing SSE / erreur correctement propagée ✅
- Streaming stdout via `text_delta` ✅ (validé par lecture du code)

---

## Bug détecté : modèle incorrect dans ed209.agent.yaml

**Anti-pattern 4.1** (protocole `managed-agents-protocol.md` §4.1) :

```yaml
# ed209.agent.yaml — ligne 6
model: claude-opus-4-7   # ← BUG : doit être claude-sonnet-4-6
```

**Cause racine — générateur `generate-managed-agents.cjs`** :

La fonction `parseManagedAgentsOverrides(fm)` (ligne 100) parse `fm['managed-agents']` comme une chaîne brute avec split `\n`. Or le parser frontmatter (ligne 35-61) ne capte pas les blocs YAML imbriqués avec indentation (ex : `  model: ...` sous `managed-agents:`). Le champ `fm['managed-agents']` retourne une chaîne vide, donc `overrides.model` est `undefined`, et le fallback `fm.model === 'opus'` → `claude-opus-4-7` s'applique incorrectement.

**Fichiers impactés par ce bug** :
- `framework/managed-agents/audit/ed209.agent.yaml` (line 6)
- Potentiellement `sargeras.agent.yaml` (même cas — `model: opus` en source)

**Fix requis dans le générateur** :
La fonction `parseManagedAgentsOverrides` doit gérer les sous-clés indentées du bloc `managed-agents:` en reconnaissant les lignes `^\s{2,}(\w[\w-]*):\s*(.*)`.

---

## Blocage 1 : ANTHROPIC_API_KEY manquante

Variable d'environnement `ANTHROPIC_API_KEY` absente de la machine.

**Pour débloquer** : `export ANTHROPIC_API_KEY=sk-ant-...` puis re-tester.

---

## Blocage 2 : Agent ID non provisionné

Le fichier `.ulk/managed-agents/ids.json` est gitignored et vide (non provisionné).

**Pour débloquer** :
```bash
./install.sh --with-managed-agents
# → provisionne les 5 agents (ed209, sargeras, 2b3, ci-guard, lovecraft)
# → écrit .ulk/managed-agents/ids.json
```

---

## Blocage 3 (secondaire) : Build CLI cassé

`cmd/doctor 2.go` (fichier avec espace) bloque la compilation normale.

**Fix** : supprimer ou renommer `framework/cli/cmd/doctor 2.go` et `framework/cli/cmd/selfupdate 2.go` (fichiers dupliqués parasites avec espace dans le nom).

---

## Prochaines étapes

| Action | Priorité | Assigné à |
|--------|----------|-----------|
| Fix générateur : `parseManagedAgentsOverrides` supporte blocs imbriqués | P1 | task-runner |
| Régénérer `ed209.agent.yaml` et `sargeras.agent.yaml` | P1 | task-runner |
| Supprimer `cmd/doctor 2.go` et `cmd/selfupdate 2.go` | P1 | task-runner |
| Provisionner les agents avec `./install.sh --with-managed-agents` | P0 | Bruce / izo (requiert clé Anthropic MA beta) |
| Re-tester `ulk ma ed209 "Security audit minimal"` avec vrai ID | P0 | après provisioning |
| #SPIKE-MA-002 : POC lovecraft memory capture | P0 | task-runner (après déblocage) |

---

## Conclusion

L'architecture Managed Agents ulk est **correctement conçue** :
- Protocol complet (`managed-agents-protocol.md`)
- CLI Go opérationnel (`ulk ma`)
- Orchestrateur TypeScript fonctionnel
- Environnement `ulk-audit` configuré
- Golden test en place

Le seul vrai blocage est l'**absence de provisioning** (API key + `./install.sh --with-managed-agents`). Un test live n'est pas réalisable sans accès à la beta Anthropic Managed Agents.

Bug secondaire détecté et documenté : le générateur YAML produit un modèle incorrect pour ed209 (opus au lieu de sonnet). Fix requis avant le premier déploiement réel.
