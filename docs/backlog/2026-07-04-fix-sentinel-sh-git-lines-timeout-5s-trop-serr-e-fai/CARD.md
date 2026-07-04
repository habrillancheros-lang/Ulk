---
title: "sentinel.sh: _git_lines() timeout 5s trop serré — fail-open silencieux retire verify de la cascade"
type: fix
status: todo
created: 2026-07-04
edited: 2026-07-04
issue: 230
description: "Carte générée depuis GH issue #230."
priority: P2
effort: M
tags: [ulk]
---

# sentinel.sh: _git_lines() timeout 5s trop serré — fail-open silencieux retire verify de la cascade

## Contexte

Généré automatiquement depuis [#230](https://github.com/izo/Ulk/issues/230) par `sync-issues.sh`.

## Description

Dans `framework/tools/hooks/sentinel.sh` (modifié dans le commit `c6db92e`), la fonction `_git_lines()` utilise un timeout de **5 secondes** pour tous les appels git :

```python
def _git_lines(args):
    try:
        out = subprocess.run(["git"] + args, capture_output=True, text=True, timeout=5)
        return out.stdout.splitlines() if out.returncode == 0 else []
    except Exception:
        return []
```

## Impact

Sur timeout (`subprocess.TimeoutExpired`), la fonction retourne silencieusement `[]`. Cela impacte `_pushed_cards()` qui est utilisée pour déterminer si `verify` (agent 65) doit être ajouté à la cascade pre-push :

```python
if trigger == "pre-push" and Path("docs/backlog").is_dir():
    verify_cards = _pushed_cards()
    if verify_cards:
        cascade = cascade + ["verify"]
```

Si `git diff --name-only` sur l**`ensemble du push range**` dépasse 5s (repo volumineux, fsnotify sur NFS, range large après une longue absence), `verify_cards` sera vide et `verify` silencieusement retiré de la cascade.

## Détail

La doc mentionne un fail-open intentionnel (« Detection failures fail OPEN here »), mais largument présuppose un échec **exceptionnel** (subprocess crash, git corrompu). Avec un timeout de 5s, un project comme Ulk lui-même (600+ fichiers, 34 cartes dans un push) peut frôler ou dépasser cette limite sur des workloads normaux (ex: filesystem lent, CI chargé).

## Suggestion

- `timeout=15` au minimum, ou
- Rendre le timeout configurable via `.ulk/config.json`, ou
- Logger un avertissement stderr sur timeout pour que lutilisateur sache que verify a été court-circuité.

## Détection

Analyse automatique du 2026-07-04 — cron audit des 36 commits des dernières 24h.

## Tâches

- [ ] Détailler le périmètre

## Definition of Done

- Issue [#230](https://github.com/izo/Ulk/issues/230) résolue et fermée
