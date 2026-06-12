---
title: Site Astro — remédiation perf + a11y
type: task
status: done
completed: 2026-06-12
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

## Réalisé (2026-06-12)

- **WEB-1** : 9 PNG duotone orphelins supprimés (24.3 MB) — webp jumeau confirmé présent + 0 référence (vérif grep avant suppression). `-thumb.webp`, favicons, og conservés.
- **WEB-3 fonts** : déjà conforme (`preconnect` ×2 + `&display=swap` présents) — aucune action.
- **WEB-3 iconify** : `astro-icon` déjà inline au build, mais le web component `<iconify-icon>` reste requis pour un cas **runtime** (`agents/index.astro` `setAttribute('icon', …)` à l'ouverture du dialog) → script CDN `defer` gardé + documenté. *Note résiduelle : SRI non posé (tag `@2` mouvant — exigerait une version figée ; à traiter séparément).*
- **WEB-4** : `prefetch: { defaultStrategy: 'hover' }` ajouté (`astro.config.mjs`). Image optimization Astro non activée (assets hors `astro:assets`, sans effet — justifié).
- **WEB-2 contraste** : `--uz-text-4` `#A3A3A3`→`#737373` (`tokens.css:19`) — **2.42:1 → 4.54:1** sur `--uz-bg`. Override dark-mode `#525252` intact.
- **WEB-6 hero** : eyebrow/platform sur gradient (couleurs locales, pas `--uz-text-4`) — opacité relevée (.55→.92, .35→.88) + `text-shadow` scrim pour garantir AA sur les stops cyan/magenta.
- **WEB-7 skip-link** : `left:-9999px` → `transform: translateY()` (visible au focus) + garde `prefers-reduced-motion`.
- **WEB-8** : `aria-current="page"` sur les liens nav actifs (`Navigation.astro`, 4 blocs).
- **WEB-9** : focus restauré sur le trigger après fermeture du dialog agents (bouton/Escape/clic extérieur).

## Critères de done

- [x] Contraste AA : `--uz-text-4` à 4.54:1, hero eyebrow/platform au-dessus du seuil (opacité + scrim)
- [x] Aucun contraste sous AA 4.5:1 sur le texte courant systémique
- [x] Build site OK (`npm run build` → 254 pages, 0 erreur)
- [ ] *Suivi* : Lighthouse avant/après à re-mesurer post-déploiement ; SRI iconify (version figée) en backlog séparé
