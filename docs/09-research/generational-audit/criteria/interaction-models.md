# Critère : Interaction Models

## Définition

Modèles d'interaction : clavier vs souris vs tactile vs voix, gestes, recherche, raccourcis, formulaires.

## Signaux à collecter

### Côté code
- Gestion clavier (`onKeyDown`, focus management, tabindex)
- Composants tactiles (swipe, drag, long-press)
- Recherche (composant search, autocomplete, fuzzy match)
- Voix (Web Speech API, intégrations vocales)
- Formulaires : nombre d'étapes, validation, autofill
- Raccourcis clavier (cmd+K, etc.)
- SSO providers (Apple, Google, Microsoft)

### Côté rendu
- Présence et qualité de la recherche
- Onboarding : nombre d'étapes, possibilité de skip
- Modes d'authentification proposés
- Modes de paiement visibles

## Scoring par génération

| Modalité | Boomers | Gen X | Mill. | Gen Z | Alpha |
|---|---|---|---|---|---|
| Clavier + souris primaire | 5 | 5 | 4 | 3 | 2 |
| Tactile primaire | 3 | 4 | 5 | 5 | 5 |
| Recherche centrale type cmd+K | 2 | 4 | 5 | 5 | 3 |
| Recherche visuelle / par image | 2 | 3 | 4 | 5 | 5 |
| Voix (commandes vocales) | 4 | 3 | 4 | 4 | 5 |
| Formulaire long > 5 champs | 3 | 3 | 2 | 1 | 1 |
| Formulaire en steps courts | 4 | 4 | 4 | 4 | 4 |
| Magic link / passwordless | 3 | 4 | 5 | 5 | 4 |
| SSO Google/Apple | 3 | 4 | 5 | 5 | 4 |
| Mot de passe classique seul | 4 | 4 | 3 | 2 | 2 |
| 2FA SMS | 4 | 4 | 4 | 3 | 3 |
| 2FA app authenticator | 2 | 3 | 4 | 4 | 3 |
| Apple Pay / Google Pay | 3 | 4 | 5 | 5 | n/a |
| BNPL (Klarna, Alma) | 2 | 3 | 4 | 5 | n/a |
| Cookies banner intrusif | 2 | 2 | 1 | 0 | n/a |
| Cookies consent clair et minimal | 4 | 4 | 5 | 5 | n/a |

## Sources

- W3C, *Web Content Accessibility Guidelines (WCAG) 2.2*
- Baymard Institute, *Checkout Usability* (études récurrentes)
- Stripe, *State of European Checkout*
- CNIL, *Recommandation Cookies et traceurs*
