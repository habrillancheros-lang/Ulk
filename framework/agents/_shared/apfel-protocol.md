# Apfel Protocol — Délégation locale Apple Intelligence

> LLM local gratuit pour micro-tâches mécaniques. Optionnel — fallback Claude si absent.
> macOS 26+ Apple Silicon uniquement. Commande : `brew install Arthur-Ficial/tap/apfel`.
>
> **Voir aussi** : `_shared/local-llm-protocol.md` — protocole unifié apfel + ollama gemma3:1b.

## Prérequis

macOS 26 Tahoe+ · Apple Silicon (M1+) · Apple Intelligence activée.

## Détection (une fois par agent)

```bash
APFEL=$(apfel -q "ok" >/dev/null 2>&1 && echo "yes" || echo "no")
```

## Agents qui l'utilisent (Option 2 — cas prouvés uniquement)

| Agent | Phase | Usage |
|-------|-------|-------|
| **godspeed (00)** | Phase 1 — Scan | Classification fichiers du projet |
| **2b3 (08)** | Phase 0.5 — Scan diff | TODOs/FIXMEs + secrets sur fichiers modifiés |
| **2b3 (08)** | Phase 5 — Commit | Génération message de commit |

## Contraintes

| | Valeur |
|--|--------|
| Contexte max | 4096 tokens |
| Fichier max | < 200 lignes |
| Modèle | Apple Foundation Model (non-configurable) |
| Latence | ~1-3s (on-device) |
| Coût | Gratuit |
| Plateforme | macOS 26+ Apple Silicon uniquement |

## Invocation standard

```bash
# Fichier
result=$(apfel -q -f "$file" "prompt...")

# Sans fichier (ex: commit message)
result=$(apfel -q "prompt...")
```

Toujours vérifier `wc -l < "$file"` < 200 avant d'invoquer sur un fichier.
Si absent → lire avec Read et analyser directement (aucune régression).

## Tâches non déléguables

Orchestration, audit de code complexe, génération de specs, refactoring, décisions GO/NO-GO — toujours Claude.
