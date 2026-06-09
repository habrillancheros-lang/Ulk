# Claude Design Brief — Ulk Panthéon
> Direction artistique : **Arcana** · Agathe (60) · 2026-06-08
> À copier-coller directement dans Claude Design

---

## Contexte produit

**Ulk** est un panthéon de 98 agents IA pour Claude Code, organisé en 9 sphères de pouvoir. C'est un outil open source pour développeurs. La métaphore choisie : **un jeu de tarot nordique** — chaque agent est une arcane numérotée, illustrée par une gravure CC0 (Met Museum), porteuse d'un office.

Site : `ulk.regrets.app` · Astro + Tailwind

---

## Direction artistique

**Arcana** — tarot nordique sur interface moderne.

- 98 agents = 98 arcanes majeures
- 9 sphères = 9 familles de cartes
- 9 gravures CC0 (Met Museum + BnF) = visuels des cartes
- Le grandiose vient des **gravures** et de la **retenue**, jamais d'un glow CSS

Références visuelles : `hermes-agent.nousresearch.com` · tarot de Marseille · catalogues musée

---

## Palette — Violet Tempest adaptée

### Mode clair (défaut)
| Token | Hex | Rôle |
|-------|-----|------|
| `--ar-paper` | `#F4F0FB` | Fond de page (papier améthyste teinté) |
| `--ar-surface` | `#FFFFFF` | Cartes, panels |
| `--ar-surface-2` | `#EBE3F7` | Surfaces surélevées |
| `--ar-line` | `#E0D5F0` | Bordure standard |
| `--ar-line-strong` | `#CBB8E6` | Bordure forte |
| `--ar-ink` | `#1A0033` | Encre — texte primaire (Dark Amethyst) |
| `--ar-ink-2` | `#3D2159` | Texte secondaire |
| `--ar-ink-3` | `#7A6A92` | Texte tertiaire / muted |
| `--ar-magenta-ink` | `#A4128F` | Accent texte/lien/numéro |
| `--ar-magenta` | `#FF00FF` | Glow / bordure décor uniquement |
| `--ar-aqua-ink` | `#0E7490` | Accent secondaire (runes, hover) |
| `--ar-aqua` | `#00E5FF` | Glow froid uniquement |

### Mode sombre
| Token | Hex | Rôle |
|-------|-----|------|
| `--ar-paper` | `#0D0019` | Fond (nuit améthyste profonde) |
| `--ar-surface` | `#160028` | Cartes, panels |
| `--ar-surface-2` | `#200035` | Surfaces surélevées |
| `--ar-line` | `#2E1456` | Bordure standard |
| `--ar-line-strong` | `#4A2080` | Bordure forte |
| `--ar-ink` | `#F0E8FF` | Givre — texte primaire |
| `--ar-ink-2` | `#C9B8E8` | Texte secondaire |
| `--ar-ink-3` | `#8B76A8` | Texte tertiaire / muted |
| `--ar-magenta-ink` | `#E040CA` | Accent texte (AA 5.1:1) |
| `--ar-magenta` | `#FF00FF` | Glow vivide (autorisé sur nuit) |
| `--ar-aqua-ink` | `#22D3EE` | Accent secondaire (AAA 11.2:1) |
| `--ar-aqua` | `#00E5FF` | Glow froid vivide |

---

## Typographie

| Rôle | Fonte | Règle |
|------|-------|-------|
| Titres / noms d'arcanes / wordmark | **Jacquard 24** (Google Fonts) | **Toujours casse mixte — JAMAIS full caps** |
| Corps / descriptions / lore | **EB Garamond** (Google Fonts) | Italic pour les descriptifs, regular pour le corps |
| UI / labels / données / badges | **Inter** (Google Fonts) | 10–13px, tracking +0.04em minimum |

Échelle typographique (ratio 1.25) :
- Hero : clamp(40px, 5vw, 66px) — Jacquard 24
- Titre section : 32–40px — Jacquard 24
- Nom d'agent sur carte : 21–26px — Jacquard 24
- Corps : 16–19px — EB Garamond, line-height 1.6
- Label/badge : 8–11px — Inter, tracking +0.15–0.3em, uppercase

---

## Les 9 sphères avec agents réels

| N° | Sphère | Gravure | Agents | Rune |
|----|--------|---------|--------|------|
| I | **Les Souverains** — Orchestration | `souverains.jpg` | Bruce, Blackemperor, Thor, Loki, Lovecraft, Project-Decomposer | ᛞ |
| II | **Les Oracles** — Stratégie & conseil | `oracles.jpg` | Obiwan, Tony, Rodin, Benjamin, Astride | ᚨ |
| III | **Les Forgerons** — Build & création | `forgerons.jpg` | Steve, Fluke, Happy, Stark, Brique, Ranma, Georges, Svg-Analyzer, Pencil-Generator | ᚠ |
| IV | **Les Juges** — Audit & sécurité | `juges.jpg` | Sargeras, Ed209, Harper, Harvey, Agathe, Frodo, Vision, A11y-Auditor, Perf-Auditor, Seo-Auditor, Minitel, Amiral, Alex, Claude-Md-Optimizer, Hardcode, Feedback-Loop, Skills-Radar, Frontend-Qa, Visual-Auditor, Backoffice-Auditor, Shadcn-Migrator | ᛏ |
| V | **Les Scribes** — Documentation | `scribes.jpg` | Shuri, Strange, Friday, Agamotto, Obsidian-Vault, Marketing-Maestro, Doc-Reset | ᚱ |
| VI | **Les Gardiens** — Contexte & hygiène | `gardiens.png` | Gandalf, Godspeed, Xavier, 2b3, Robocop, Verify, Ci-Guard, Context-Audit, Tools-Checker, Code-Graph, Task-Runner, Sensei | ᛉ |
| VII | **Les Messagers** — Sync & déploiement | `messagers.jpg` | Bifrost, Brigitte, Routine, Jean-Claude | ᛗ |
| VIII | **Les Intendants** — Infrastructure VPS | `intendants.jpg` | Orchestrateur-Vps, Audit-Vps, Securite-Vps, Reseau-Vps, Docker-Vps, Deploiement-Vps, Cicd-Vps, Monitoring-Vps, Backups-Vps, Couts-Ressources-Vps, Incidents-Vps, Migration-Vps, Documentation-Vps, Compliance-Vps, Cleanup-Vps, Environnements-Vps, Installateur-Vps | ᛜ |
| IX | **Les Économes** — Coûts & trésor | `economes.jpg` | Picsou, Killbill, Cutkiller | ⦿ |

---

## Modèles (badges sur les cartes)

| Modèle | Couleur badge | Agents |
|--------|---------------|--------|
| **Opus** | `--ar-magenta-ink` bg soft | Bruce, Blackemperor, Thor, Loki, Lovecraft, Obiwan, Tony, Rodin, Benjamin, Sargeras, Ed209, Harper, Harvey, Agathe, Frodo, Killbill, Robocop, Stark, Fluke, Steve, Happy, Agamotto |
| **Haiku** | `--ar-aqua-ink` bg soft | Gandalf, Godspeed, Tools-Checker |
| **Sonnet** | `--ar-ink-3` bg muted | tous les autres |

---

## Composants à concevoir

### 1. Carte sphère (tarot, format portrait .62)
- Ratio : largeur × 1/0.62 = hauteur
- Gravure CC0 en grayscale, duotone léger, fondu vers le fond en bas
- Numéro romain en Jacquard 24 (en haut, centré) — `--ar-magenta-ink`
- Cadre intérieur inset (bordure fine, `--ar-line-strong`)
- Nom de la sphère en Jacquard 24 (en bas)
- Sous-titre sphère en Inter 10px
- Badge count agents (coins bas gauche) — Inter bold, `--ar-magenta-ink`
- Rune (coin bas droit) — `--ar-aqua-ink`
- Hover : translateY(-8px) + glow magenta bordure

### 2. Carte agent (format fiche)
- En-tête : numéro en Jacquard 24 + badge modèle (Opus/Sonnet/Haiku)
- Corps : nom agent en Jacquard 24, sphère en Inter uppercase, description en EB Garamond italic
- Rune en bas à droite
- Coins radius 8px
- Hover : border-color magenta-ink

### 3. Navbar
- Sticky, glassmorphism (backdrop-blur 10px)
- Brand "Ulk" en Jacquard 24 28px
- Nav items en Inter 12px 500
- CTA "Installer" — filled `--ar-ink`, hover magenta
- Mode clair : `rgba(255,255,255,.72)` · Mode sombre : `rgba(13,0,25,.78)`

### 4. Hero section
- Grid 1fr 1fr
- Kicker en Inter uppercase tracking+0.28em `--ar-magenta-ink`
- Titre en Jacquard 24 avec mot-clé en `--ar-magenta-ink`
- Lede en EB Garamond 19px 1.6
- CTA primary (filled `--ar-ink`) + ghost
- Spread 3 cartes en éventail (rotation ±13deg, carte centrale z-index+2)
- Fond : radial glows magenta + aqua très faibles (8–10% opacité sur clair, 14–16% sur sombre)

### 5. Logo mark
- Carte tarot miniature portrait (90×130px)
- Lettre "U" en Jacquard 24 42px
- "XCVIII" en Inter 8px tracking+0.2em (en haut)
- Rune ᛟ en bas
- Double cadre (border + inset border)

---

## Règles absolues (NE JAMAIS transgresser)

1. **PAS D'ORANGE** — `#FF6B1F` et toute variante orange sont bannis
2. **Jacquard 24 jamais en full caps** — toujours casse mixte ou bas-de-casse
3. **Magenta `#FF00FF` et Aqua `#00E5FF` ne remplissent aucune surface** — glow/bordure décorative uniquement (sauf fond sombre où le glow est autorisé)
4. **Radii 0** sur éléments lapidaires (titres, séparateurs, badges texte). Radius 6–10px sur cartes uniquement
5. **Runes elder futhark** (`ᛟ ᚨ ᛗ ᚠ ᛞ ᛏ ᚱ ᛉ ᛗ ᛜ`) en `--ar-aqua-ink` uniquement — jamais en texte courant, toujours discret

---

## Gravures disponibles

Toutes en `site/public/illustrations/raw/` + versions duotone WebP dans `site/public/illustrations/`.
Traitement : grayscale + contrast(1.05) + brightness(1.03 clair / 1.22 sombre) — fondu bas vers le fond de carte.

| Fichier | Sphère | Description |
|---------|--------|-------------|
| `souverains.jpg` | I — Souverains | Scène de souverains, figures en majesté |
| `oracles.jpg` | II — Oracles | Figures oraculaires, gestes prophétiques |
| `forgerons.jpg` | III — Forgerons | Scène de forge, feu et métal |
| `juges.jpg` | IV — Juges | Scène de tribunal, balance de la justice |
| `scribes.jpg` | V — Scribes | Scribes au travail, parchemins |
| `gardiens.png` | VI — Gardiens | Figures de garde, protection |
| `messagers.jpg` | VII — Messagers | Messagers en mouvement |
| `intendants.jpg` | VIII — Intendants | Intendants, gestion, ordres |
| `economes.jpg` | IX — Économes | Scène de trésor, comptage |

---

## Pages à concevoir (priorité décroissante)

1. **`/pantheon/`** — index des 9 sphères (grille 9 cartes tarot)
2. **`/pantheon/[sphere]/`** — détail sphère (hero gravure + liste agents individuels)
3. **`/pantheon/[agent]/`** — fiche agent (carte géante + métadonnées + sphère alliés)
4. **Page d'accueil `ulk.regrets.app`** — hero + teaser 3 sphères

---

## Mockup de référence

`site/public/mockups/pantheon-arcana.html` — ouvrir en local avec `python3 -m http.server 8777 --directory site/public` puis `http://localhost:8777/mockups/pantheon-arcana.html`

Toggle clair/sombre intégré dans la page.
