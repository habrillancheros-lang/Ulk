# Landing page `releases.regrets.app` — migrée

> ✅ **Migration effectuée le 2026-07-04** (issue #236,
> `docs/backlog/2026-07-02-OPS-migrate-releases-page-to-regrets-app/CARD.md`).
> La source de la page, ses assets et son déploiement vivent désormais dans le
> repo **`regrets.app`** (`~/Dev/Astro/regrets-app`, dossier `releases/`).

## Où est quoi désormais

| Élément | Emplacement |
|---------|-------------|
| Template HTML | `regrets.app/releases/index.template.html` |
| Versions par produit | `regrets.app/releases/versions.env` |
| Police wordmark | `regrets.app/releases/assets/geist-pixel.woff2` |
| Déploiement | `regrets.app/releases/deploy.sh` (idempotent, `--dry-run`) |
| Documentation | `regrets.app/releases/README.md` |

## Ce que fait encore ulk

`scripts/release.sh` pousse **uniquement les binaires** ulk sous
`/data/ulk-releases/<version>/` (VPS, conteneur `ulk-releases-server`).
Il ne régénère plus `index.html` ni ne déploie la police.

**Après chaque release ulk** : bumper `ULK_VERSION` dans
`regrets.app/releases/versions.env` puis `./deploy.sh` (le script de release
l'affiche en rappel de fin de run).
