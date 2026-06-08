# ulk — Dossier graphiste & Claude Design

> Direction artistique validée par Agathe (60) · 2026-06-08  
> Registre : **hermétique érudit**. Réf. : Hermès / Nous Research.

Ce dossier contient tout ce qu'il faut pour produire des assets graphiques,
maquetter des écrans, ou piloter Claude Design sur le site ulk.

---

## Fichiers

| Fichier | Pour qui | Contenu |
|---------|----------|---------|
| `BRIEF-DA.md` | Graphiste · Claude Design | Direction artistique, registre hermétique érudit, règles |
| `PALETTE.md` | Graphiste · Figma | Toutes les couleurs hex — Violet Tempest + 9 Sphères |
| `TYPOGRAPHIE.md` | Graphiste · Figma | Échelle typo Geist Sans/Mono, réglages, Figma values |
| `ILLUSTRATIONS.md` | Graphiste · Claude Design | 9 gravures CC0 sourçées (Met Museum + Gallica), URLs directes, traitement duotone |
| `ICONES.md` | Dev · Graphiste | Streamline Pixel (Iconify) — mapping 9 sphères, intégration Astro, règles d'usage |
| `COMPOSANTS.md` | Graphiste · Dev | Specs visuelles ASCII des composants (hero, god card, deity page…) |
| `CLAUDE-DESIGN-PROMPTS.md` | Claude Design | 8 prompts prêts à l'emploi par asset/écran |

---

## Résumé de la direction en 5 points

1. **Violet Tempest est la palette principale** — amethyste `#1A0033`, magenta `#FF00FF`, cyan `#00E5FF`. Pas d'orange.
2. **Gravures antiques en duotone** — une par sphère, domaine public CC0, ombres `#1A0033` → hautes lumières `#00E5FF`. Le divin vient de la gravure, pas du néon.
3. **9 Sphères mythologiques** — chaque sphère a sa couleur (pourpre, lapis, cuivre…), son mythe, sa gravure, son icône pixel.
4. **Icônes Streamline Pixel** (Iconify `streamline-pixel`) — pixel art délibéré, 24px, `currentColor`. Remplace les SVG géométriques custom.
5. **Régime strict** — néon = glow 20 % max, jamais surface. Radii = 0 partout.

---

## Source de vérité

`docs/design.md` — ne jamais contredire ce fichier.  
`site/src/styles/tokens.css` — les valeurs hex exactes y vivent.
