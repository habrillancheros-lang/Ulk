---
title: Site Astro — remédiation perf + a11y
type: task
status: todo
assigned: agathe
description: Corriger les findings perf (PNG orphelins, fonts, iconify CDN) et a11y (contraste WCAG AA, skip-link, aria-current, focus) du site ulk (audit 2026-06-12).
created: 2026-06-12
edited: 2026-06-12
links: [docs/audits/site-perf-a11y-20260612.md]
priority: medium
effort: M
tags: [ulk, site, performance, a11y, web]
---

# Site Astro — remédiation perf + a11y

**WEB** · [P2] · perf 6.8/10 · a11y 7.2/10 (audit 2026-06-12)

## Performance

- [ ] **WEB-1** 🔴 Supprimer ~25 MB de PNG orphelins dans `site/public/illustrations/*.png` (WebP déjà servi en CSS) — quick win zéro risque
- [ ] **WEB-3** 🔴 Google Fonts bloquant → `display=swap` + self-host (`BaseLayout.astro:53-58`)
- [ ] **WEB-3** 🔴 Remplacer `iconify-icon` CDN jsdelivr par `astro-icon` inline (`BaseLayout.astro:93`)
- [ ] 🟠 Activer l'image optimization Astro + optimiser `ulk.png` 178 KB (`astro.config.mjs`)
- [ ] 🟠 Activer le prefetch navigation (`astro.config.mjs`, `defaultStrategy: 'hover'`)

## Accessibilité (WCAG 2.2)

- [ ] **WEB-2** 🔴 Corriger `--uz-text-4` (#A3A3A3 sur #FAFAFA = 2.85:1 < AA 4.5:1) — systémique ~20 fichiers (`tokens.css:18`)
- [ ] 🔴 Hero eyebrow / platform text sous le seuil de contraste (`index.astro:359-395`)
- [ ] 🟠 Skip-link `left:-9999px` → `translate(-100%)` (`BaseLayout.astro:127`)
- [ ] 🟠 `aria-current="page"` sur les liens nav actifs (`Navigation.astro:54-58`)
- [ ] 🟠 Restaurer le focus après fermeture du dialog agents (`agents/index.astro:343-360`)

## Critères de done

- [ ] Lighthouse perf + a11y re-mesurés (avant/après)
- [ ] Aucun contraste sous AA 4.5:1 sur le texte courant
- [ ] Build site OK + déploiement GitHub Pages vert
