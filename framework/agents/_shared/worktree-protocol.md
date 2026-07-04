# Worktree Isolation Protocol

> Référence pour les agents qui déclarent `isolation: worktree` dans leur frontmatter (Claude Code 2.1.49+),
> et pour l'isolation des **sessions interactives** (`ulk wt`, #228).

## Sessions interactives — 1 session = 1 worktree (#228)

Plusieurs sessions Claude sur le **même working tree** se marchent dessus :
un `checkout` concurrent bascule la branche de *tout* l'arbre (git est
mono-branche par arbre), un `git add -A` embarque le travail non committé
d'une autre session, un `npm run prepare` concurrent écrase `.git/hooks/`.

**Règle** : sur un repo travaillé par plusieurs sessions, chaque session
interactive démarre dans son propre worktree.

```bash
ulk wt new issue-228            # crée ../<repo>-wt-issue-228 (branche wt/issue-228)
ulk wt new issue-228 --launch   # idem, puis lance claude dedans
ulk wt list                     # worktrees du repo courant
ulk wt done issue-228           # supprime le worktree une fois le travail committé
```

Politique `wt done` : on protège le **travail**, pas la branche — un worktree
sale (fichiers non committés) bloque la suppression (`--force` pour passer
outre) ; une branche non mergée survit (`git branch -d` fail-safe, signalé).

Alternatives équivalentes : l'outil natif `EnterWorktree` (la session s'isole
elle-même, worktree sous `.claude/worktrees/`) ou `git worktree add` manuel
(voir `claude-code-mastery.md` §1).

**Filet de détection** (opt-in `--with-worktree-guard`) : hook SessionStart
`worktree-guard.sh` — lockfiles `.ulk/sessions/<session_id>` dans le repo
principal, purge par PID mort ou âge > 24h, avertissement propose-only si une
autre session vivante partage l'arbre. 0 token hors collision. Une session déjà
dans un worktree lié ne locke pas et n'est jamais avertie.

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
