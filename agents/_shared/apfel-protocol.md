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

## Paradoxe CONTEXTE PROJET — Pattern Phase 0.5

### Le problème

Quand Bruce (ou un orchestrateur) injecte un `CONTEXTE PROJET:`, les agents sautent leur Phase 1 (reconnaissance). Or, c'est précisément en Phase 1 que la plupart des invocations apfel sont configurées. Résultat : apfel est installé, mais jamais déclenché dans les sessions orchestrées.

```
Sans CONTEXTE PROJET  →  Phase 1 exécutée  →  apfel invoqué  →  re-scan (redondant avec godspeed)
Avec CONTEXTE PROJET  →  Phase 1 sautée   →  apfel jamais invoqué  →  tokens non économisés
```

### La solution : Phase 0.5 (indépendante du contexte fourni)

Introduire une **Phase 0.5** distincte de Phase 1, qui s'exécute **même quand le contexte est fourni**. Elle opère sur les fichiers fraîchement modifiés — information absente du CONTEXTE PROJET (qui reflète l'état au moment du scan godspeed).

**Cas d'usage Phase 0.5 :**
- Extraire TODO/FIXME des fichiers modifiés depuis le dernier commit
- Détecter des secrets dans les fichiers du diff courant
- Résumer les fichiers individuels récemment modifiés

**Pattern Phase 0.5 :**

```bash
# Phase 0.5 — Scan rapide fichiers modifiés (même avec CONTEXTE PROJET fourni)
# Les fichiers modifiés depuis HEAD ne sont PAS dans le contexte pré-calculé.
if [ "$APFEL" = "yes" ]; then
  MODIFIED=$(git diff --name-only HEAD 2>/dev/null | head -10)
  if [ -n "$MODIFIED" ]; then
    echo "🍏 Phase 0.5 — scan $(echo "$MODIFIED" | wc -l | tr -d ' ') fichiers modifiés"
    while IFS= read -r file; do
      [ -f "$file" ] && [ $(wc -l < "$file") -lt 200 ] || continue
      result=$(apfel -q -f "$file" "list TODO, FIXME, HACK, hardcoded secrets. Format: LINE:TYPE:TEXT. None if empty.")
      [ "$result" != "None" ] && echo "  $file: $result"
    done <<< "$MODIFIED"
  fi
fi
```

**Règle** : Phase 0.5 est légère (< 5 fichiers idéalement, max 10). Elle n'est pas un audit — c'est un scan de surface rapide.

## Pattern Standard

### Détection (une seule fois par agent, avant toute phase)

```bash
APFEL=$(apfel -q "ok" >/dev/null 2>&1 && echo "yes" || echo "no")
```

Utiliser une validation réelle (pas seulement `command -v`) pour s'assurer qu'apfel fonctionne effectivement, pas seulement qu'il est installé. Déclarer `APFEL` une seule fois. Toutes les phases suivantes lisent cette variable.

### Invocation conditionnelle

```bash
if [ "$APFEL" = "yes" ]; then
  echo "🍏 → [description]${file:+ ($file)}"
  result=$(apfel -q -f "$file" "prompt...")
  # Mémoriser pour le rapport : tâche|fichier|~tokens_estimés
else
  # Lire et analyser avec Claude directement (comportement actuel)
fi
```

**Règle** : `$file` peut être omis pour les prompts sans fichier (ex : commit message depuis git diff — utiliser `apfel -q "prompt..."`).
**Règle** : Toujours vérifier que le fichier < 200 lignes avant d'invoquer apfel sur un fichier.

### Rapport inline (fin de chaque agent)

Ajouter cette section au rapport final de l'agent. Si aucune invocation → ne pas afficher.

```
🍏 Apfel — N invocations (~N tokens économisés)
  • tâche 1 (fichier ou "—")
  • tâche 2 (fichier ou "—")
  → Log : docs/apfel-report.md
```

Si apfel non disponible → afficher une seule fois en début d'agent (pas dans chaque phase) :
```
ℹ️ Apfel non disponible — analyses effectuées par Claude (macOS 26+ requis)
```

### Log cumulatif `docs/apfel-report.md`

Après chaque session où apfel a été invoqué, **appender** au log. Règles :
- Append uniquement — jamais de réécriture complète
- Section `## YYYY-MM-DD` créée si absente, réutilisée si présente
- Stats JSON mises à jour à chaque écriture

Format du bloc agent à appender :

```markdown
### agent-name (NN) — HH:MM
| Tâche | Fichier | Tokens économisés |
|-------|---------|-------------------|
| résumé spec | docs/spec.md | ~200 |
| classification stack | package.json | ~500 |
**Total session : ~700 tokens**
```

Format complet du fichier `docs/apfel-report.md` (à créer si absent) :

```markdown
# Apfel Usage Report

> Log cumulatif des invocations Apple Intelligence via `apfel` CLI.
> Mis à jour automatiquement par les agents ulk.

<!-- apfel:stats
{
  "total_calls": 0,
  "total_tokens_saved": 0,
  "by_agent": {}
}
-->

---

## YYYY-MM-DD

### agent-name (NN) — HH:MM
| Tâche | Fichier | Tokens économisés |
|-------|---------|-------------------|
| résumé spec | docs/spec.md | ~200 |
**Total session : ~200 tokens**
```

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
