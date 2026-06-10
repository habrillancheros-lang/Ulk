---
title: "chore(doc): disambiguer les 3 outils 'caveman' dans la documentation"
type: chore
status: done
priority: medium
created: 2026-05-26
edited: 2026-06-04
source: audit token-optimizers 2026-05-26 — SUGGESTION #4
---

# chore(doc): disambiguer les 3 outils "caveman"

## Problème

Le terme "caveman" désigne **trois outils distincts** dans ulk, ce qui crée de la confusion dans les agents, la doc et les conversations :

| Outil | Invocation | Rôle | Gain |
|-------|-----------|------|------|
| `/caveman` (skill output) | frontmatter `caveman: true` ou `/caveman` session | Mode output télégraphique agents | -79% tokens rapports |
| `caveman-compress` (skill) | `--with-caveman-skill` | Compression CLAUDE.md drop-in | -46% tokens |
| `caveman-shrink` (MCP proxy) | `--with-caveman-shrink` | Compression descriptions tools/list MCP | -60% cache write |

## Impact actuel

- Les agents qui lisent `base-rules.md` voient "caveman" sans savoir lequel des 3.
- La section install-reference.md liste les 3 mais sans tableau récapitulatif.
- CLAUDE.md mélange les 3 dans différentes sections sans référence croisée.
- Un nouvel agent developer peut confondre caveman-output (per-agent) et caveman-compress (CLAUDE.md global).

## Tasks

- [ ] Créer une section "Caveman ecosystem" dans `token-optimizers-protocol.md` avec le tableau des 3 outils
- [ ] Ajouter des labels distincts dans `install-reference.md` : `caveman-output` · `caveman-compress` · `caveman-shrink`
- [ ] Mettre à jour `base-rules.md` — préciser `caveman: true` = skill `/caveman` (output mode), pas les deux autres
- [ ] Vérifier que les hints d'invocation dans CLAUDE.md sont distincts par outil
- [ ] Optionnel : renommer les flags install pour plus de clarté (`--with-caveman-output-skill` ← déjà clair · `--with-caveman-compress-skill` ← renommer `--with-caveman-skill`)

## Requirements

- Un lecteur de CLAUDE.md ou base-rules.md DOIT pouvoir identifier quel "caveman" est concerné sans chercher
- Aucun renommage de commande existante sans dépréciation (backward compat)
