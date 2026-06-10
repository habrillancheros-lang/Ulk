---
title: "fix(cli-registry): doublon apfel + required_by stale"
type: fix
status: done
completed: 2026-05-26
priority: critical
created: 2026-05-26
edited: 2026-06-04
source: audit token-optimizers 2026-05-26 — WARNING #1 + WARNING #2
---

# fix(cli-registry): doublon apfel + required_by stale

## Problème

`framework/tools/cli-registry.json` contient **deux entrées** avec `id: "apfel"` :

| Ligne | name | category | required_by |
|-------|------|----------|-------------|
| ~1174 | "Apfel (Apple Intelligence CLI)" | "llm-local" | ["2b3", "godspeed"] |
| ~2387 | "apfel (Apple Silicon local LLM)" | "ai" | ["--with-ai-clis"] |

Problèmes :
1. **Doublon** : deux entrées pour le même outil — le CLI qui lit ce registre retourne deux résultats, le deuxième écrase ou duplique le premier.
2. **required_by stale** : les deux entrées omettent `shuri (01)`, `task-runner (04)`, `ci-guard (54)` qui utilisent apfel activement dans leur code.
3. **category incohérente** : "llm-local" vs "ai" — à unifier.

## Tasks

- [x] Supprimer l'entrée doublon (~ligne 2387, category "ai")
- [x] Mettre à jour `required_by` de l'entrée canonique : `["00-godspeed", "01-shuri", "04-task-runner", "08-2b3", "54-ci-guard"]`
- [x] Vérifier que `category: "llm-local"` est cohérent avec ollama (même catégorie)
- [ ] Vérifier `ulk check --impact` ne régresse pas

## Requirements

- Une seule entrée `id: "apfel"` dans cli-registry.json
- `required_by` liste tous les agents qui appellent apfel dans leur code
- `priority: "optional"` maintenu (apfel = Apple Silicon uniquement, graceful degradation partout)
