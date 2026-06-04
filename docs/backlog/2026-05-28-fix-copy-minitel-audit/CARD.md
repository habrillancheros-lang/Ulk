---
title: Corriger les findings de l'audit copy minitel
type: fix
status: done
assigned: task-runner
description: Mix FR/EN status-board, empty states sans CTA (status-board + CLI), version footer hardcodée, emojis CLI incohérents, bouton sans verbe, aria-label imprécis
created: 2026-05-28
edited: 2026-05-28
links: [docs/audits/minitel-20260528.md]
priority: medium
effort: M
tags: [ulk, copy, ux-writing, i18n, status-board, cli, site]
---

# Corriger les findings de l'audit copy minitel

**[P1]** · Source : `docs/audits/minitel-20260528.md`

Audit copy du 2026-05-28 (minitel, agent 67). Score global 6/10. Trois surfaces : site Astro, status-board TUI, CLI Go. Les correctifs sont concrets et cités `fichier:ligne` dans le rapport.

## Findings à corriger

### 🔴 Critique
- **Mix FR/EN status-board** — `framework/packages/status-board/src/renderer.js:132+` : `PROGRESSION GLOBALE` / `PAR PRIORITE` / `COLONNES KANBAN` / `PAR TAG` en FR, colonnes (`Done`/`In Progress`) en EN. Trancher tout EN. Plus `taches terminees` (l:134, sans accents).
- **Message d'erreur sans sortie** — `framework/cli/cmd/ma.go:255` : `ANTHROPIC_API_KEY not set` → ajouter l'action (`Export it: export ANTHROPIC_API_KEY=sk-ant-...`).

### 🟠 Warning
- **Empty states sans CTA** — `renderer.js:107` (`No todo.md found...`), `ma.go:263` (`(no agents provisioned)`), `ma.go:354` (`Nothing to provision.`).
- **Emojis CLI incohérents** — `ma.go:319/330/338/342/352/354` : `✓` / `✗` / `✅` / `ℹ️` mélangés sur le même écran. Choisir un registre.
- **Version footer hardcodée** — `site/src/layouts/BaseLayout.astro:104` : `ulk v4.3.0` (le projet est en v6.x). Injecter dynamiquement ou retirer.
- **Bouton sans verbe** — `site/src/pages/index.astro:262` : `Agent registry` → `Browse agents`.

### 🟡 Suggestion
- **`items` → `tasks`** — `renderer.js:170`.
- **aria-label burger imprécis** — `site/src/components/srcl/Navigation.astro:83` : `Toggle menu` → état dynamique ou `Toggle navigation menu`.
- **Terminologie agents/subagents/managed agents** — à figer dans `docs/voice.md` (lexique).

## Critères de done

- [ ] status-board : labels homogénéisés en EN (4 box titles + compteur `tasks done`)
- [ ] status-board : empty state `No todo.md found` reformulé avec CTA
- [ ] status-board : `items` → `tasks` (l:170)
- [ ] CLI : `ANTHROPIC_API_KEY not set` enrichi avec l'action corrective
- [ ] CLI : empty states `no agents provisioned` / `Nothing to provision` reformulés avec CTA
- [ ] CLI : registre emoji unifié sur l'écran de provisioning `ulk ma`
- [ ] site : version footer dynamique (depuis package.json) ou retirée
- [ ] site : bouton `Agent registry` → verbe + objet
- [ ] site : aria-label burger précisé
- [ ] tests status-board passent (`node --test framework/packages/status-board/tests/*.test.js`)
- [ ] tests CLI passent (`cd framework/cli && go test ./...`)

## Dépendance

Le finding terminologique (agents/subagents/managed agents) attend `docs/voice.md` (mode voice minitel, en cours). Ne pas corriger en aveugle — le lexique fera foi.
