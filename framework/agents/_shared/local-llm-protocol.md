# Local LLM Protocol — apfel + ollama gemma3:1b

> Deux options de LLM local pour déléguer les micro-tâches mécaniques.
> Toutes deux optionnelles — fallback Claude si absentes.

## Détection (une fois par agent, avant toute phase)

```bash
APFEL=$(apfel -q "ok" >/dev/null 2>&1 && echo "yes" || echo "no")
OLLAMA=$(ollama list 2>/dev/null | grep -q "gemma3:1b" && echo "yes" || echo "no")
```

## Comparatif

| | apfel | ollama gemma3:1b |
|--|-------|-----------------|
| Plateforme | macOS 26+ Apple Silicon | macOS · Linux · Windows |
| Contexte | ~4K tokens | 128K tokens |
| Taille | — (Apple Intelligence) | ~815MB |
| Vitesse | Ultra-rapide (Neural Engine) | ~2-5s |
| Installation | `brew install Arthur-Ficial/tap/apfel` | `brew install ollama && ollama pull gemma3:1b` |
| Idéal pour | Fichiers courts (< 200 lignes) | Diffs longs, commit messages |

## Règle de priorité

```
Fichier court (< 200 lignes) → apfel > ollama > Claude
Contexte long (diff, multi-fichiers) → ollama > apfel (stat seulement) > Claude
```

## Patterns d'invocation

### Fichier court — apfel prioritaire

```bash
if [ "$APFEL" = "yes" ] && [ "$(wc -l < "$file")" -lt 200 ]; then
  result=$(apfel -q -f "$file" "PROMPT")
elif [ "$OLLAMA" = "yes" ]; then
  result=$(head -200 "$file" | ollama run gemma3:1b "PROMPT" 2>/dev/null)
else
  # Lire avec Read et analyser directement
fi
```

### Diff / contexte long — ollama prioritaire

```bash
if [ "$OLLAMA" = "yes" ]; then
  result=$(git diff HEAD | ollama run gemma3:1b "PROMPT" 2>/dev/null)
elif [ "$APFEL" = "yes" ]; then
  result=$(apfel -q "PROMPT: $(git diff --stat HEAD)")
else
  # Générer avec Claude
fi
```

## Tâches et agents

| Tâche | Priorité | Agent |
|-------|----------|-------|
| Classification fichier | apfel > ollama | godspeed (00) |
| Résumé spec.md | apfel > ollama | godspeed (00) |
| TODOs/secrets sur diff | apfel > ollama | 2b3 (08) Phase 1.4 |
| Nommage camelCase | apfel > ollama | 2b3 (08) Phase 1.5 |
| Scan secrets (diff) | apfel > ollama | 2b3 (08) Phase 4.6 |
| **Commit message** | **ollama > apfel** | 2b3 (08) Phase 5 · task-runner (04) |
| **Classification erreur CI** | **apfel > ollama** | ci-guard (54) Phase 3.1 |
| **Extraction tags/effort spec** | **apfel > ollama** | shuri (01) CARD.md faru |
| **Classification TODO/FIXME** (Bug/TechDebt/Feature) | **apfel > ollama** | sargeras (45) Phase 2 |
| **Synthèse npm audit JSON** (critical:N high:N) | **apfel > ollama** | ed209 (52) Phase 2 Axe 5 |
| **Triage TP/FP finding sécurité** | **apfel > ollama** | ed209 (52) Phase 3 |
| **Classification type d'erreur** (Build/Test/Lint/Runtime…) | **apfel > ollama** | robocop (11) Phase 1 |
| **Classification sévérité erreur** (Critical/High/Medium/Low) | **apfel > ollama** | robocop (11) Phase 2 |
| **Classification exigences par type** (FUNC/TECH/UX/TEST/DOC) | **apfel > ollama** | blackemperor (18) Mode REVIEW Phase 1 |

## Contraintes

| | apfel | ollama gemma3:1b |
|--|-------|-----------------|
| Contexte max | ~4K tokens | 128K tokens |
| Fichier max | < 200 lignes | Très large |
| Modèle | Apple Foundation Model | Google Gemma 3 1B |
| Coût | Gratuit | Gratuit |
| Mode quiet | `apfel -q` | `ollama run --nowordwrap` |

## Choix du modèle ollama — pourquoi `gemma3:1b` (décision 2026-06-10)

`gemma3:1b` est le modèle canonique : les tâches déléguées sont des micro-classifications sur < 200 lignes où la latence prime sur la profondeur — un 1B répond en centaines de ms là où un 35B sature la RAM et n'apporte rien (les contextes longs sont explicitement hors périmètre, voir § Ne pas déléguer). Toute référence à `qwen3.6:35b` dans d'anciennes docs est caduque : **le code fait foi** (`framework/tools/llm-local.sh`).

## Ne pas déléguer

Orchestration, audit complexe, génération de specs, refactoring, décisions GO/NO-GO — toujours Claude.
