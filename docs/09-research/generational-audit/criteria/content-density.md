# Critère : Content Density

## Définition

Quantité et nature du contenu par écran : ratio texte/visuel, longueur des blocs, scannabilité, formats (texte, image, vidéo, audio).

## Signaux à collecter

### Côté code
- Composants article/blog (long-form)
- Composants vidéo embed
- Composants carrousel / stories
- Tailles d'images optimisées
- Lazy loading

### Côté rendu
- Mots par page d'accueil
- Ratio texte / visuel
- Format dominant (texte, image, vidéo)
- Longueur moyenne des paragraphes
- Présence de scan-aids (titres, listes, bold, citations)

## Scoring par génération

| Format dominant | Boomers | Gen X | Mill. | Gen Z | Alpha |
|---|---|---|---|---|---|
| Texte long-form (>1000 mots) | 4 | 4 | 3 | 2 | 1 |
| Texte court structuré (300-800 mots) | 4 | 5 | 5 | 4 | 3 |
| Visuel + courte description | 3 | 4 | 5 | 5 | 5 |
| Vidéo horizontale (YouTube) | 4 | 4 | 4 | 3 | 4 |
| Vidéo verticale courte (Reels/TikTok) | 1 | 2 | 4 | 5 | 5 |
| Audio (podcast, voix off) | 3 | 4 | 4 | 4 | 5 |
| Stories / éphémère | 1 | 2 | 3 | 5 | 4 |
| Listes / bullet points | 5 | 5 | 4 | 4 | 4 |
| Tableaux comparatifs | 5 | 5 | 4 | 3 | 2 |
| Infographies | 5 | 5 | 4 | 4 | 4 |
| Wall of text non structuré | 1 | 2 | 1 | 0 | 0 |

## Méthode

1. Mesurer densité textuelle de la page principale (ordre de grandeur du nombre de mots)
2. Identifier le format dominant
3. Évaluer la scannabilité (titres, hiérarchie, espaces)
4. Scorer la combinaison contre la matrice

## Sources

- NN/g, *How Users Read on the Web* (étude fondatrice 1997, mises à jour régulières)
- NN/g, *F-Pattern / Layer-Cake / Spotted Reading Patterns*
- Pew Research, *Digital News Consumption by Generation*
- Reuters Institute, *Digital News Report* (annuel)
