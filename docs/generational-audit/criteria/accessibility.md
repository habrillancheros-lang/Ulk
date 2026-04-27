# Critère : Accessibilité

## Définition

Capacité du produit à être utilisé par tous, y compris en situation de handicap visuel, moteur, cognitif. Mesurée selon WCAG 2.2 et impact générationnel (vue, motricité, cognition évoluent avec l'âge).

## Cadre légal

- **EU** : European Accessibility Act (EAA) applicable au 28 juin 2025 pour de nombreux secteurs (e-commerce, banque, transport, ebooks)
- **France** : RGAA 4.x pour secteur public, applicable progressivement au privé via EAA
- **WCAG 2.2** : standard de référence international

## Signaux à collecter

### Côté code
- Taille de police de base (CSS, Tailwind config)
- Contrastes déclarés (couleurs design system)
- Attributs ARIA (`aria-label`, `role`, `aria-live`)
- Sémantique HTML (`<button>` vs `<div onClick>`, `<nav>`, `<main>`)
- Focus management et ordre tabulation
- Alternatives textes images (`alt`)
- Préférences réduites (`prefers-reduced-motion`)
- Internationalisation (lang, dir)

### Côté rendu
- Lecture clavier seule possible
- Lecteur d'écran fonctionnel sur les pages clés
- Audit Lighthouse / Axe (si exécutable)
- Zoom 200% sans perte de contenu

## Scoring par génération (impact accessibilité)

| Critère | Boomers | Gen X | Mill. | Gen Z | Alpha |
|---|---|---|---|---|---|
| Police corps ≥ 16px | 5 | 4 | 3 | 3 | 4 |
| Police corps 14-15px | 3 | 4 | 4 | 4 | 3 |
| Police corps < 14px | 1 | 2 | 3 | 3 | 1 |
| Contraste AAA (7:1) | 5 | 5 | 4 | 4 | 5 |
| Contraste AA (4.5:1) | 4 | 4 | 4 | 4 | 4 |
| Contraste insuffisant | 1 | 1 | 2 | 2 | 1 |
| Cibles tactiles ≥ 44px | 5 | 5 | 4 | 4 | 5 |
| Cibles tactiles < 44px | 2 | 3 | 3 | 3 | 2 |
| Navigation clavier complète | 5 | 4 | 3 | 3 | 3 |
| Lecteur d'écran supporté | 5 | 4 | 4 | 4 | 4 |
| Reduced motion respecté | 4 | 4 | 4 | 5 | 4 |
| Vidéos sous-titrées | 4 | 4 | 4 | 5 | 5 |
| Langue claire / FALC | 4 | 3 | 3 | 3 | 5 |

## Notes générationnelles

- **Vision** : DMLA et presbytie progressent dès 40-45 ans → impact direct Boomers et Gen X tardifs
- **Motricité fine** : décline avec l'âge, impact tactile précis Boomers
- **Charge cognitive** : interfaces complexes = friction transverse, mais plus pénalisante pour extrêmes (Boomers vieillissants, Alpha en apprentissage)

## Sources

- W3C WCAG 2.2 (octobre 2023)
- European Accessibility Act, Directive (UE) 2019/882
- RGAA 4.1, DINUM
- WebAIM, *Million Report* (audits annuels du top 1M sites)
- NN/g, *Accessibility Guidelines*
