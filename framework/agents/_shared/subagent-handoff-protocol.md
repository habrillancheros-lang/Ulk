# Subagent Handoff Protocol — échange par fichiers (hors-contexte)

> Importé du SDD (subagent-driven-development) d'obra/superpowers (MIT), adapté ulk.
> **Aligné avec l'obsession token d'ulk** : les briefs de tâche, diffs et rapports
> transitent par des **fichiers** qui n'entrent jamais dans le contexte du contrôleur.
> Le diff complet va au reviewer via un fichier, pas via le chat → moins de tokens.

---

## Le principe

Quand un contrôleur (task-runner, blackemperor, un Workflow, un lead Agent Teams)
dispatche un sous-agent, trois flux coûteux en tokens transitent habituellement par le
chat du contrôleur :

1. le **brief** de la tâche (extrait de plan / CARD),
2. le **diff** à reviewer,
3. le **rapport** détaillé du sous-agent.

Ce protocole les fait passer par des **fichiers** dans un workspace dédié. Le contrôleur
ne garde en contexte que des **chemins** et un résumé ≤ 15 lignes.

```
Contrôleur                  Workspace (.ulk/handoff/)              Sous-agent
   │                                                                  │
   │── task-brief.sh ──▶  brief-<task>.md  ───── lit en 1 appel ────▶ │
   │                                                                  │ (implémente)
   │                      report-<task>.md ◀──── écrit le rapport ────│
   │◀── ≤15 lignes (status + SHAs + 1 ligne tests + chemin) ──────────│
   │                                                                  │
   │── review-package.sh ▶ review-<range>.md ── lit le diff complet ─▶│ (reviewer)
```

---

## Workspace — hors `.git/`, self-ignoring

| Règle | Pourquoi |
|-------|----------|
| Emplacement : `$MAIN_REPO/.ulk/handoff/` | **PAS sous `.git/`** — Claude Code protège ce chemin et refuse l'écriture des sous-agents |
| Self-ignoring (`printf '*\n' > .ulk/handoff/.gitignore`) | Le workspace n'apparaît jamais dans `git status` (universel, même si le projet ne gitignore pas `.ulk/`) |
| Résolution worktree-safe : `MAIN_REPO=$(cd "$(git rev-parse --git-common-dir)/.." && pwd)` | Cohabite avec `worktree-protocol.md` — toujours écrire en chemin absolu |

Les 3 scripts vivent dans `framework/tools/subagent-handoff/` :

| Script | Rôle |
|--------|------|
| `workspace.sh` | Crée/résout le workspace, le rend self-ignoring, imprime son chemin absolu |
| `task-brief.sh <slug> [< texte]` | Écrit `brief-<slug>.md` (stdin ou fichier) → imprime le chemin |
| `review-package.sh <base>..<head> [slug]` | Écrit `review-<slug>.md` : commit list + `--stat` + diff complet → imprime le chemin |

---

## Brief de tâche

Le contrôleur extrait le texte de tâche (section de plan, CARD.md) et l'écrit via
`task-brief.sh`. Le sous-agent lit le fichier en **un appel** ; le texte ne traverse
jamais le contrôleur.

```bash
WS=$(framework/tools/subagent-handoff/workspace.sh)
BRIEF=$(sed -n '/## Tâche 3/,/## Tâche 4/p' docs/plan.md \
  | framework/tools/subagent-handoff/task-brief.sh task-3)
# dispatch : "Lis $BRIEF puis implémente. Modèle: sonnet."  (model: obligatoire — W6)
```

---

## Review package

Pour une review, le contrôleur génère un paquet unique par range de commits. Le reviewer
lit le **diff complet via le fichier** — pas via le chat.

```bash
PKG=$(framework/tools/subagent-handoff/review-package.sh main..HEAD billing)
# dispatch reviewer : "Review le diff dans $PKG. Modèle: sonnet."
```

Re-review après fix → nouveau range → **fichier distinct** (`review-billing-2.md`),
jamais d'écrasement (audit trail).

---

## Rapport du sous-agent (≤ 15 lignes au contrôleur)

Le sous-agent écrit son rapport **détaillé** dans `report-<slug>.md` (dans le workspace)
et ne renvoie au contrôleur qu'un résumé compact :

```
status: done | blocked | partial
commits: <sha1> <sha2>
tests: 12 passed / 0 failed        # preuve fraîche — cf. base-rules.md § Verification Gate
concerns: <≤ 2 lignes ou "aucun">
report: .ulk/handoff/report-<slug>.md
```

Le contrôleur lit ce résumé ; s'il a besoin du détail, il lit le fichier — il ne le
charge pas par défaut. **Ne pas faire confiance au résumé** (cf. `verify-protocol.md`) :
si le résumé affirme « tests verts », le diff et les tests restent vérifiables dans le
package.

À la réception de ce résumé, le contrôleur **logge le dispatch** dans la piste d'audit
des sous-agents (1 appel local, 0 token) — il en extrait `status`, `tests`, `commits`,
`report` :

```bash
framework/tools/subagent-handoff/ledger.sh \
  --agent "$AGENT" --model "$MODEL" --slug "$SLUG" --status "$STATUS" \
  --tests "$TESTS" --report "$REPORT" --commits "$COMMITS"
```

C'est le pendant *gouvernance* du handoff : le handoff sort le **contenu** du contexte,
le ledger enregistre le **fait** du dispatch et son issue. Voir
`subagent-ledger-protocol.md`.

---

## Câblage

| Fichier | Rôle |
|---------|------|
| `dynamic-workflows-protocol.md` | Les `agent()` d'un Workflow échangent brief/diff/rapport via ce protocole (renvoi) |
| `subagent-ledger-protocol.md` | Le contrôleur logge chaque dispatch (`ledger.sh`) — piste d'audit, 0 token (renvoi) |
| `agent-teams.md` | Les teammates écrivent leurs rapports en fichiers ; le lead lit les résumés (renvoi) |
| `task-runner (04)` | Hint au dispatch direct (Phase 2.0) : préférer le handoff par fichiers pour les gros diffs |
| `worktree-protocol.md` | Même discipline `MAIN_REPO` absolu ; le workspace cohabite avec les worktrees |

---

## Gain token (mesure indicative)

Sur un dispatch de review d'un diff de ~400 lignes :

| Voie | Tokens contrôleur (ordre de grandeur) |
|------|---------------------------------------|
| Diff complet dans le chat du contrôleur | ~3 000–5 000 (le diff transite 2× : envoi + écho) |
| Handoff par fichier (chemin + résumé ≤ 15 lignes) | ~150–300 |

Le gain croît linéairement avec la taille du diff et le nombre de sous-agents : c'est le
levier décrit par Superpowers, directement aligné sur la cible token d'ulk.
