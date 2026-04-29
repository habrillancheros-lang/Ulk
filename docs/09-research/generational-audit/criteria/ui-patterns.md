# Critère : UI Patterns

## Définition

Patterns visuels et de navigation : structure des pages, hiérarchie, menus, mode sombre, densité visuelle, conventions iconographiques.

## Signaux à collecter

### Côté code
- Framework UI (Tailwind, shadcn, MUI, Bootstrap, custom)
- Tokens de design (couleurs, espacements, radii)
- Présence dark mode (`dark:` classes, `prefers-color-scheme`, theme provider)
- Système d'icônes (lucide, fluent, heroicons, fontawesome, custom SVG)
- Layout principal (sidebar, top nav, hamburger)
- Breakpoints responsive

### Côté rendu
- Hiérarchie visuelle des titres
- Densité d'information par viewport
- Présence et clarté du menu
- Cohérence iconographique (avec ou sans labels)
- Mode clair/sombre disponible

## Scoring par génération

| Pattern observé | Boomers | Gen X | Mill. | Gen Z | Alpha |
|---|---|---|---|---|---|
| Navigation explicite avec labels | 5 | 5 | 4 | 3 | 4 |
| Hamburger menu sans label | 1 | 3 | 4 | 4 | 3 |
| Dark mode disponible (toggle) | 3 | 4 | 5 | 5 | 4 |
| Dark mode par défaut | 1 | 3 | 4 | 5 | 4 |
| Densité élevée (info dense) | 4 | 4 | 3 | 3 | 2 |
| Densité faible / aéré | 3 | 3 | 4 | 5 | 4 |
| Iconographie sans labels | 1 | 3 | 4 | 4 | 3 |
| Layout mobile-first responsive | 3 | 4 | 5 | 5 | 5 |
| Layout desktop porté sur mobile | 3 | 2 | 1 | 0 | 0 |
| Gestes (swipe, pull-to-refresh) | 1 | 3 | 4 | 5 | 5 |
| Animations subtiles | 3 | 4 | 4 | 5 | 5 |
| Animations excessives | 2 | 2 | 2 | 3 | 4 |

## Méthode de scoring

1. Identifier les 3-5 patterns dominants observés
2. Pour chaque génération, faire la moyenne des scores des patterns identifiés
3. Pondérer si un pattern est central (ex : navigation principale = poids x2)

## Sources

- NN/g, *Top 10 UI Design Mistakes* (mises à jour régulières)
- Material Design Guidelines, Google
- Apple Human Interface Guidelines
- Baymard Institute, *E-commerce UX*
