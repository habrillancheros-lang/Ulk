# Worktree Isolation Protocol

> Référence pour les agents qui déclarent `isolation: worktree` dans leur frontmatter (Claude Code 2.1.49+).

## Principe

`isolation: worktree` indique à Claude Code de créer un **git worktree temporaire** pour exécuter l'agent. Bénéfices :

- Le contexte de l'agent reste propre (pas de pollution du main thread)
- Les changements sont isolés sur une branche dédiée — review/merge à part
- Si l'agent ne produit aucun changement → worktree auto-supprimé
- Sinon → chemin + branche retournés à l'orchestrateur

## Piège : les rapports d'audit

Les agents d'audit (vision, sargeras, ed209) écrivent leurs rapports dans `docs/audits/` ou `docs/reports/`. Si l'agent tourne dans un worktree :

- Le `docs/audits/` du worktree n'est **pas** celui du repo principal
- Au cleanup du worktree (aucun changement de code), le rapport disparaît

**Règle** : tout rapport destiné à être consulté par l'utilisateur doit être écrit dans le **repo principal**, pas dans le worktree courant.

## Détection du repo principal

Toujours résoudre le chemin du repo principal avant d'écrire un rapport :

```bash
# Fonctionne dans le main repo ET dans un worktree lié
MAIN_REPO=$(cd "$(git rev-parse --git-common-dir)/.." && pwd)
```

Comportement :
- **Main repo** : `git-common-dir` = `.git` → `MAIN_REPO` = repo root
- **Worktree lié** : `git-common-dir` = chemin absolu vers le `.git` du main → `MAIN_REPO` = main repo root

## Pattern d'écriture de rapport

```bash
MAIN_REPO=$(cd "$(git rev-parse --git-common-dir)/.." && pwd)
REPORT_DIR="$MAIN_REPO/docs/audits"
mkdir -p "$REPORT_DIR"

# Écrire avec le tool Write en utilisant le chemin absolu
# Exemple pour Claude :
#   Write file_path="$REPORT_DIR/sargeras-2026-04-28.md" content=...
```

Pour Claude (qui appelle `Write`), le chemin doit être **absolu** :
```
$MAIN_REPO/docs/audits/<nom-rapport>.md
```

## Quand l'isolation s'applique

Définie dans le frontmatter :
```yaml
isolation: worktree
```

L'orchestrateur (bruce, blackemperor) qui invoque l'agent via le `Task tool` doit passer `isolation: "worktree"` :

```
Agent({
  description: "Audit sécurité ED-209",
  subagent_type: "general-purpose",
  isolation: "worktree",
  prompt: "Read agents/audit/52-ed209.md then follow its instructions..."
})
```

> Si l'orchestrateur oublie le paramètre, l'agent tourne dans le main thread — son frontmatter est purement documentaire.

## Agents concernés

| Agent | Fichier | Justification |
|-------|---------|---------------|
| vision (05) | `audit/05-vision.md` | Audit code/simplify lourd, peut lire des centaines de fichiers |
| sargeras (45) | `audit/45-sargeras.md` | Audit omniscient — explorations massives |
| ed209 (52) | `audit/52-ed209.md` | Audit sécurité — 10 axes, scan exhaustif |
| robocop (11) | `session/11-robocop.md` | Fix errors — modifications de code, branche dédiée pour review |

## Exception : robocop

Robocop ne produit pas de rapport — il modifie du code. Dans un worktree, ses fixes restent sur la branche du worktree. L'utilisateur récupère :
- Le chemin du worktree
- La branche associée
- Possibilité de `git merge` / `git diff` / abandonner

Pas de paths à corriger dans robocop : son output normal est le code modifié, pas un rapport.
