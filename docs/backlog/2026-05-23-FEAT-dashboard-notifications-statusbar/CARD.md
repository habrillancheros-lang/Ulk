---
title: "ulk dashboard — Notifications terminal + intégration statusbar"
type: feature
status: done
priority: medium
assigned: izo
created: 2026-05-23
edited: 2026-06-04
parent: "[[2026-05-23-SPEC-ulk-dashboard-companion-v1]]"
description: Alertes visuelles hors-dashboard (statusbar ulk `--with-statusline`) quand des mises à jour sont disponibles — pont entre le TUI et la session Claude Code permanente.
---

# ulk dashboard — Notifications et statusbar

## Contexte

Le dashboard est interactif mais on ne le garde pas ouvert en permanence. Les mises à jour disponibles doivent être visibles dans la statusbar ulk (déjà intégrée à Claude Code via `--with-statusline`) sans avoir à lancer `ulk dashboard`.

---

## Fonctionnalités

### N1 — Badge update dans statusbar ulk

La statusbar affiche actuellement : `cwd · modèle · ctx% · P0 Kanban · git hash`

Ajouter un indicateur `↑` (ou `[UPD]`) si le cache `~/.ulk-reports/update-cache.json` contient des mises à jour disponibles.

**Implémentation** : le script `statusline-command.sh` lit le cache JSON et appende le badge si `has_update: true` sur ulk ou une CLI required. Pas d'appel réseau dans le script statusline (trop lent) — il lit uniquement le cache écrit par `ulk dashboard`.

```bash
# Dans statusline-command.sh
UPD_BADGE=""
if [ -f "$HOME/.ulk-reports/update-cache.json" ]; then
    HAS_UPDATE=$(jq -r '.ulk.has_update // false' "$HOME/.ulk-reports/update-cache.json" 2>/dev/null)
    if [ "$HAS_UPDATE" = "true" ]; then
        UPD_BADGE=" ↑ulk"
    fi
fi
```

### N2 — Commande `ulk update-check`

Commande CLI standalone qui :
1. Vérifie les mises à jour (en ignorant le cache TTL)
2. Écrit le cache
3. Affiche un résumé lisible

```bash
ulk update-check
# ulk: v6.2.1 → v6.3.0 ↑
# rtk: 0.4.2 (up to date)
# gh: 2.49.0 → 2.50.0 ↑
# 2 updates available. Run: ulk dashboard
```

Utilisable en CI, dans un hook SessionStart, ou en cron.

### N3 — Hook SessionStart (opt-in)

Exemple de hook à documenter dans `.claude/hooks-examples/update-check.json` :

```json
{
  "hooks": {
    "SessionStart": [{
      "matcher": "",
      "hooks": [{
        "type": "command",
        "command": "ulk update-check --quiet --write-cache && echo '[ulk] $(cat ~/.ulk-reports/update-cache.json | jq -r \".ulk | if .has_update then \\\"Update available: \" + .current + \" → \" + .latest else empty end\")' || true"
      }]
    }]
  }
}
```

`--quiet` : n'affiche rien si tout est à jour. Affiche uniquement le résumé si update dispo.

---

## Critères de done

- [x] `statusline-command.sh` lit update-cache.json et appende badge `↑ulk` si update
- [x] `ulk update-check` commande standalone (ignore TTL, écrit cache, affiche résumé)
- [x] Flag `--quiet` sur `ulk update-check` (silencieux si tout à jour)
- [x] Exemple de hook SessionStart documenté dans `.claude/hooks-examples/`
- [x] Section dans `ulk dashboard --help` documentant l'intégration statusbar

## Note produit

Cette feature est P2 car elle dépend de :
1. La détection de mises à jour (P0) — [[2026-05-23-FEAT-dashboard-update-detection]]
2. La statusbar étant installée (`--with-statusline`)

Ne pas bloquer P0 sur cette feature.

## Changelog

- 2026-05-23 · mathieu (61) · création
- 2026-06-04 · impl · done — statusline badge ↑ulk + ulk update-check (--quiet/--force) + RunUpdateCheck() + 2 tests + hook-example + dashboard --help
