---
title: "feat(agents): standardiser le pattern apfel dans l'écosystème ulk"
type: feature
status: done
priority: high
created: 2026-05-26
edited: 2026-06-04
source: audit token-optimizers 2026-05-26 — analyse intégration apfel
---

# feat(agents): standardiser le pattern apfel dans l'écosystème ulk

## Contexte

Apfel est un LLM local Apple Silicon (micro-tâches gratuites, < 4K tokens, 0 latence réseau). Actuellement utilisé par 5 agents (`00`, `01`, `04`, `08`, `54`) mais avec des patterns d'intégration différents et aucun standard documenté.

**Budget** : chaque appel apfel = $0 (local). La substitution apfel évite ~$0.002–$0.01/appel Claude (estimation micro-tâches).

## Pattern standard apfel (à officialiser)

```bash
# Sonde unique en début de phase (pas de re-sonde à chaque micro-tâche)
APFEL_OK=$(apfel -q "ok" >/dev/null 2>&1 && echo "yes" || echo "no")

# Invocation gardée (double guard : présence + seuil taille)
if [ "$APFEL_OK" = "yes" ] && [ ${#INPUT} -lt 4000 ]; then
  RESULT=$(echo "$INPUT" | apfel "$PROMPT" 2>/dev/null)
else
  # fallback : ollama qwen3.6:35b-a3b-mlx-bf16 si disponible, sinon Claude
  RESULT=$(ollama run qwen3.6:35b-a3b-mlx-bf16 "$PROMPT" 2>/dev/null || echo "FALLBACK_TO_CLAUDE")
fi
```

## Agents cibles (micro-tâches delegables)

| Agent | Micro-tâche | Tokens économisés |
|-------|-------------|------------------|
| `45-sargeras` | Résumé one-liner par axe d'audit | ~200/axe × 10 = 2000 |
| `52-ed209` | Classif sévérité (critical/high/medium/low) par finding | ~150/finding |
| `11-robocop` | Identification du type d'erreur (build/lint/test/type) | ~100/erreur |
| `18-blackemperor` | Routing décision (quel sous-agent activer) | ~200/route |
| `16-strange` | Extraction de noms de composants depuis AST | ~50/fichier |
| `34-gandalf` | Score numérique 0-100 depuis règles d'hygiène | déjà présent |
| `50-tony` | Classif subdomain (Core/Supporting/Generic) | ~100/module |
| `46-rodin` | Reformulation question socratique | ~150/question |

## Tasks

- [x] Documenter le **pattern standard apfel** dans `_shared/local-llm-protocol.md` (sonde unique + double guard + fallback cascade) ✓ 2026-05-26
- [~] ~~Ajouter `loads_skills: apfel` au frontmatter des agents~~ **NON-APPLICABLE** (décision 2026-05-26) — apfel est une CLI locale invoquée via Bash, **pas** une skill Claude Code. `loads_skills` ajoute la taille de la skill au budget calculé par Bruce (`context-manifest-protocol.md` ligne 71) ; la déclarer là serait sémantiquement faux ET gonflerait artificiellement le budget, à rebours de l'intention (apfel *réduit* le coût Claude). L'usage apfel par agent est tracé au bon endroit : tableau Tâches/agents de `local-llm-protocol.md`.
- [x] Implémenter le pattern dans `45-sargeras` (classif TODO/FIXME Phase 2) ✓ 2026-05-26
- [x] Implémenter le pattern dans `52-ed209` (synthèse npm audit Phase 2 Axe 5 + triage TP/FP Phase 3) ✓ 2026-05-26
- [x] Implémenter le pattern dans `11-robocop` (type d'erreur Phase 1 + sévérité Phase 2) ✓ 2026-05-26
- [x] Implémenter le pattern dans `18-blackemperor` (sonde Phase 0 + classif exigences Mode REVIEW Phase 1) ✓ 2026-05-26
- [x] Ajouter la sonde apfel dans `_shared/base-rules.md` (§ Concision → Délégation micro-tâches LLM local) comme best practice ✓ 2026-05-26
- [x] Mettre à jour le tableau token-optimizers-protocol.md avec les agents qui utilisent apfel ✓ 2026-05-26

## Requirements

- Pattern identique dans tous les agents : sonde une fois, guard double, fallback cascade (apfel → ollama → Claude)
- Seuil taille : < 4000 chars OU < 200 lignes (cohérent avec godspeed/2b3)
- Graceful degradation obligatoire : apfel absent → comportement identique sans apfel, pas d'erreur
- Pas de sonde apfel dans les phases critiques (sécurité, decisions irréversibles) → Claude uniquement
