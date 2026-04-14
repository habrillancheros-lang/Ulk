# Apfel Protocol — Delegation locale Apple Intelligence

> Protocole pour deleguer les micro-taches a Apple Intelligence via `apfel` CLI.
> Objectif : economiser des tokens Claude sur les operations mecaniques/extractives.
> macOS 26+ (Apple Silicon) uniquement. Optionnel — fallback Claude si absent.

## Principe

Certaines taches d'agent ne requierent pas le raisonnement de Claude Opus/Sonnet.
Parser du YAML, classifier un fichier, extraire des patterns, resumer un bloc court —
tout ca passe dans les 4096 tokens d'Apple Intelligence, gratuitement, localement, instantanement.

```
Tache complexe (raisonnement, multi-fichiers, orchestration) → Claude
Tache mecanique (extraction, classification, formatage)       → apfel (si disponible)
```

## Prerequis

- macOS 26 Tahoe+ avec Apple Intelligence active
- Apple Silicon (M1+)
- Installation : `brew install Arthur-Ficial/tap/apfel`
- Source : github.com/Arthur-Ficial/apfel

## Detection

```bash
command -v apfel >/dev/null 2>&1 && echo "apfel:yes" || echo "apfel:no"
```

**Regle d'or** : `apfel` est une **optimisation**, pas une dependance.
Si absent → l'agent fait le travail lui-meme (comportement actuel, aucune regression).

## Taches delegables

| Tache | Commande apfel | Agent(s) concerne(s) | Tokens economises |
|-------|---------------|---------------------|-------------------|
| Extraire YAML frontmatter | `apfel -f file.md "extract YAML frontmatter as JSON"` | godspeed (00), generate-registry | ~200/fichier |
| Classifier un fichier (stack/type) | `apfel -f file.ext "what framework and language?"` | godspeed (00) | ~500 |
| Extraire TODOs/FIXMEs | `apfel -f file.ts "list TODO and FIXME with line numbers"` | 2b3 (08) Phase 1.4 | ~800 |
| Resumer un document court | `apfel -f doc.md "summarize in 3 bullets"` | friday (09), lovecraft (47) | ~1-2K |
| Generer un message de commit | `apfel "commit message for: $(git diff --stat)"` | 2b3 (08) Phase 5 | ~500 |
| Detecter des secrets | `apfel -f file.ts "any hardcoded passwords, API keys, tokens?"` | 2b3 (08) Phase 1.4 | ~500 |
| Verifier du nommage | `apfel -f file.ts "do function names follow camelCase?"` | 2b3 (08) Phase 1.5 | ~300 |
| Decrire une structure de dossier | `apfel "describe this project: $(ls -la)"` | godspeed (00) | ~500 |

## Taches a ne PAS deleguer

| Tache | Pourquoi |
|-------|---------|
| Orchestration multi-agents | Necessite le contexte complet de la session |
| Audit de code complexe (securite, archi) | Raisonnement profond, cross-references |
| Generation de specs/plans | Comprehension globale du projet |
| Refactoring / ecriture de code | Precision critique, contexte large |
| Decisions (GO/NO-GO, scoring) | Jugement nuance, criteria multiples |
| Fichiers > 3000 tokens (~200 lignes) | Depasse la fenetre apfel (4096 total) |

## Pattern d'integration dans un agent

```markdown
### N.N — Extraction [quelque chose]

Si `command -v apfel` disponible et fichier < 200 lignes :

```bash
result=$(apfel -q -f "$file" "extract all TODO/FIXME comments as a bullet list")
```

Sinon : lire le fichier avec Read et analyser directement.
```

## Contraintes techniques

| Contrainte | Valeur |
|-----------|--------|
| Contexte max | 4096 tokens (entree + sortie) |
| Fichier max | ~200 lignes / ~3000 tokens |
| Modele | Apple Foundation Model (non-configurable) |
| Latence | ~1-3s (on-device, pas de reseau) |
| Cout | 0 (gratuit, local) |
| Plateforme | macOS 26+ Apple Silicon uniquement |
| Mode | `-q` (quiet) recommande pour capturer la sortie proprement |
| Format sortie | `-o json` si parsing structure necessaire |

## Gains estimes par session

Pour une session typique (godspeed → audit → 2b3) :

| Agent | Micro-taches delegables | Tokens economises |
|-------|------------------------|-------------------|
| godspeed (00) | Classification 10 fichiers, structure | ~3K |
| 2b3 (08) | TODOs, secrets, nommage sur 8 fichiers + commit msg | ~5K |
| friday (09) | Resume 5 docs pour context.md | ~5K |
| lovecraft (47) | Resume 20 docs pour audit Phase 1 | ~10K |
| **Total session** | | **~23K tokens** |

A $15/M tokens (Opus), ca represente ~$0.35/session economise.
Sur 100 sessions/mois : **~$35/mois**.

## Composition avec le bulk MCP

Les deux protocoles sont complementaires :

```
bulk MCP       → reduit le nombre d'appels (N fichiers en 1 requete)
apfel          → reduit le consommateur (Apple Intelligence au lieu de Claude)
bulk + apfel   → gain maximal (apfel traite le batch en local)
```

Exemple combine :
```bash
# Lire N fichiers via bulk MCP, puis classifier chacun via apfel
for file in $files; do
  type=$(apfel -q -f "$file" "what framework? reply in one word")
  echo "$file: $type"
done
```
