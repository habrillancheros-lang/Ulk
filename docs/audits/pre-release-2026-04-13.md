---
title: "Pre-release report — ulk v4.1.0"
date: 2026-04-13
type: report
agent: blackemperor
mode: release
verdict: GO
---

# Pre-release Report — ulk v4.1.0

> Généré le 2026-04-13 par blackemperor (mode release)

---

## Scores

| Axe | Score | Verdict |
|-----|-------|---------|
| Code | 7.8/10 | ATTENTION |
| Performance | 7.5/10 | ATTENTION |
| Accessibilité | 6.5/10 | ATTENTION |
| **Global** | **7.3/10** | **GO (amélioré)** |

---

## Issues corrigées pendant la release

| # | Issue | Statut |
|---|-------|--------|
| A11y-I5 | Pas de `<h1>` sur index.astro | ✅ Corrigé (sr-only h1) |
| A11y-I1 | AsciiLogo sans `role="img"` | ✅ Corrigé |
| Code-#4 | Uninstall manque `addy-*` et `kepano-*` | ✅ Corrigé |
| Code-#10 | `--check` manque `figma-*` et `kepano-*` | ✅ Corrigé |
| Perf-#1 | Fonts : 15 subsets → 3 (latin uniquement) | ✅ Corrigé |
| Code-fix | `_install_figma_skills` : double-préfixe `figma-figma-*` | ✅ Corrigé |
| Code-fix | `cmd_uninstall` manque bloc Figma skills | ✅ Corrigé |
| Docs | CHANGELOG manque entrée v4.1.0 | ✅ Ajouté |
| Docs | `docs/spec.md` encore en v4.0.0 | ✅ Mis à jour |

---

## Issues à corriger post-release (P1)

### Code
- **#1** : `--no-color` flag inopérant (appel de `setup_colors` après le reset)
- **#3** : `inArray` dead code dans `spec-parser.ts` — arrays frontmatter silencieusement ignorés

### Accessibilité
- **C1** : Bouton default — contraste 3.50:1 (échec WCAG AA 4.5:1) sur dark et light themes
  - Fix : éclaircir `--theme-btn-label-text` en dark, assombrir en light
- **C2** : Hotkeys nav — contraste 3.20:1 en light theme
  - Fix : assombrir `--theme-btn-hotkey` dans `:root[data-theme='light']`
- **C3** : Pas de focus visible explicite sur les liens de navigation

### Performance
- **#8** : URL canonique : `astro.config.mjs` pointe vers `ulk.regrets.app` mais GitHub Pages sert `izo.github.io/ulk` — ajouter CNAME ou corriger la config

---

## Issues à corriger post-release (P2/P3)

| Issue | Priorité |
|-------|---------|
| Code-#5 : install non-atomique (rm+cp sans rollback) | P2 |
| A11y-I2 : `aria-label=" "` (espace) sur th icon table agents | P2 |
| A11y-I4 : Card sans heading h3 | P3 |
| Perf-#3 : Pas de prefetch Astro hover | P3 |
| Perf-#6 : Page 404 custom | P3 |
| Perf-#7 : OG image manquante | P3 |
| Perf-#5 : Pas de sitemap/robots.txt | P3 |

---

## Checklist pre-release

- [x] Build site : OK (86 pages en 1.89s)
- [x] Pas de secrets hardcodés
- [x] Registry : 72 agents indexés
- [x] CHANGELOG : entrée v4.1.0 ajoutée
- [x] `docs/spec.md` version alignée (4.1.0)
- [x] `package.json` version : 4.1.0
- [x] `README.md` version : 4.1.0
- [x] Community skills Figma : 45 fichiers vendorisés
- [x] install.sh : Figma skills installés correctement
- [x] install.sh : uninstall complet (figma + addy + kepano)
- [x] Pas de tâches P0 bloquantes dans todo.md

---

## VERDICT : ✅ GO

**La release v4.1.0 peut être publiée.**

Aucun bloquant critique. Les issues corrigées in-situ améliorent le score. Les issues P1 restantes (contraste boutons, no-color flag) seront adressées en v4.1.1.
