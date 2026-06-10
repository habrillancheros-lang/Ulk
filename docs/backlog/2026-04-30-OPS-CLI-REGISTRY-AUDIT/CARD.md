---
title: CLI Registry Audit — Bundle optional CLIs
type: ops
status: done
priority: medium
completed: 2026-05-23
assigned: Mathieu Drouet
created: 2026-04-30
edited: 2026-04-30
description: Auditer et documenter les CLIs optionnelles (cloud, DB, sécurité, notifications) dans le registry
---

# CLI Registry Audit — Bundle optional CLIs

## Contexte

Les tickets ULK-235 à ULK-240 couvrent l'intégration de plusieurs CLIs optionnelles dans `framework/tools/cli-registry.json`. Ces outils sont utilisés en pratique mais pas encore déclarés formellement, ce qui génère des incohérences dans les diagnostics godspeed/check-tools.

## Périmètre (ULK-235 → ULK-240)

| Ticket | Catégorie | Exemples |
|--------|-----------|---------|
| ULK-235 | Cloud | `gws`, `vercel`, `fly` |
| ULK-236 | Database | `neonctl`, `psql`, `sqlite3` |
| ULK-237 | Sécurité | `gh secret`, `1password-cli` |
| ULK-238 | Notifications | `resend`, `ntfy` |
| ULK-239 | Monitoring | `rtk` |
| ULK-240 | Documentation | `pandoc`, `defuddle` |

## Critères d'acceptation

- [ ] Toutes les CLIs optionnelles déclarées avec `priority: optional` dans `cli-registry.json`
- [ ] `framework/tools/check-tools.sh` liste les optionnelles séparément
- [ ] CLAUDE.md § "CLI Tools" mis à jour avec les nouvelles entrées
- [ ] `install.sh --check` affiche un tableau complet (required / optional)
