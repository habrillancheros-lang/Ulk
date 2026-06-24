---
title: Supprimer le Dockerfile orphelin du site décommissionné
type: fix
status: done
assigned: blackemperor
created: 2026-06-24
edited: 2026-06-24
completed: 2026-06-24
description: Le Dockerfile build encore le workspace @ulk/site supprimé → tout docker build échoue. Résidu du décommissionnement site/ (PR #212).
priority: P0
effort: XS
tags: [ulk, hygiene, docker, decommission, blocker]
---

# Supprimer le Dockerfile orphelin du site décommissionné

## Contexte

Audit Black Emperor du 2026-06-24 (`docs/reports/audit-summary-2026-06-24.md`, finding **C1**, 🔴 CRITICAL).

Le site doc Astro (`@ulk/site`) a été décommissionné (PR #212). Le `Dockerfile` racine n'avait qu'un seul objet : bâtir ce site puis le servir via nginx. Les deux stages le référencent :

- `Dockerfile:8` — `RUN npm install --ignore-scripts`
- `Dockerfile:9` — `RUN npm run build -w @ulk/site` → **workspace inexistant → échec dur**
- `Dockerfile:13` — `COPY --from=builder /app/site/dist /usr/share/nginx/html`

Impact : tout `docker build` de la racine échoue. Le Docker image n'a plus aucune raison d'être.

## ⚠️ Pré-requis bloquant

Confirmer qu'**aucun déploiement Coolify/VPS actif** ne consomme ce Dockerfile pour servir `ulk.regrets.app`. La mémoire projet mentionne une infra Coolify (`releases.regrets.app` = portail releases, distinct ; à vérifier que le site doc n'a pas un service Coolify séparé encore branché sur ce Dockerfile).

## Tâches

- [ ] Vérifier l'absence de service Coolify/VPS pointant sur `Dockerfile` (dashboard Coolify, webhooks GitHub)
- [ ] Supprimer `Dockerfile`
- [ ] Supprimer `.dockerignore`
- [ ] Vérifier qu'aucune CI/workflow ne référence un build docker (le seul workflow CI `deploy-site.yml` a déjà été supprimé en PR #212)

## Definition of Done

- `Dockerfile` et `.dockerignore` absents du repo
- Aucune référence résiduelle à un build/déploiement docker du site
- Déploiement externe (Coolify) confirmé décommissionné ou non concerné
