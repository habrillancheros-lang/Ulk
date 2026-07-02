# Landing page `releases.regrets.app`

Documentation du process de la page de téléchargement des binaires self-hosted.

> ⚠️ **Migration prévue** : cette page multi-produits sera déplacée vers un repo dédié `regrets.app`.
> Voir `docs/backlog/2026-07-02-OPS-migrate-releases-page-to-regrets-app/CARD.md`. En attendant, la
> source de vérité est ici.

## Source de vérité

| Élément | Chemin |
|---------|--------|
| Source HTML | `scripts/releases-index.html` (dans **ce** repo) |
| Asset police | `scripts/releases-assets/geist-pixel.woff2` |
| Déploiement | `scripts/release.sh` § « Upload to VPS » |

**Ne jamais éditer directement `/data/ulk-releases/index.html` sur le VPS** : c'est un artefact
régénéré à chaque `ulk release` depuis `scripts/releases-index.html` — toute édition directe est
écrasée. Éditer la source, puis déployer.

## Hébergement

- VPS `vps` (alias SSH), dossier `/data/ulk-releases/` en bind-mount.
- Servi par le conteneur Docker `ulk-releases-server` (`nginx:stable-alpine`), **hors Coolify**.
- `https://releases.regrets.app/` → `/data/ulk-releases/index.html`.

## Déploiement

Automatique dans `scripts/release.sh` (à chaque `ulk release`) :

1. `sed "s/__VERSION__/$VERSION/g" scripts/releases-index.html | ssh vps "cat > /data/ulk-releases/index.html"`
   — `__VERSION__` est le placeholder de la **carte ulk** (badge + liens `/__VERSION__/…`), templaté
   avec la version ulk courante.
2. `rsync` de `geist-pixel.woff2` → `/data/ulk-releases/fonts/` (police du wordmark, self-hosted,
   pas de dépendance Google au runtime).

Déploiement manuel de la seule page (sans release ulk) :

```bash
sed "s/__VERSION__/vX.Y.Z/g" scripts/releases-index.html | ssh vps "cat > /data/ulk-releases/index.html && chmod 644 /data/ulk-releases/index.html"
```

## Ajouter / mettre à jour un produit (ex. Grismantel)

Chaque produit est une `<section class="project">`. La carte **ulk** utilise `__VERSION__` (templaté) ;
les **autres produits** portent une version **codée en dur** — à bumper à la main dans
`scripts/releases-index.html` :

- Grismantel : `<span class="project-version">v1.1.0</span>` + lien `/grismantel/Grismantel-1.1.0.dmg`.
- Les binaires du produit doivent être uploadés séparément sous leur préfixe (ex. `/grismantel/`) —
  côté Grismantel, c'est `scripts/release.sh` du repo Grismantel (SUFeedURL Sparkle = ce feed).

## Design

- Tokens monochromes (accent = foreground ; light-first, dark dérivé). Pas d'orange.
- Typo : Geist Sans / Geist Mono (fontsource CDN) ; wordmark en **Geist Pixel** (self-hosted woff2).
