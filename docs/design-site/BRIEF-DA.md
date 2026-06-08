# Brief Direction Artistique — ulk Panthéon

> Agathe (60) · 2026-06-08  
> Registre validé : **hermétique érudit**

---

## 1. Projet

**ulk** est un framework de 98 agents IA spécialisés pour Claude Code.  
Le site présente ces agents comme un **Panthéon divin** : 9 Sphères mythologiques,
des divinités classées par rang (Dieux majeurs / Divinités / Messagers), une mythologie
interne cohérente.

**Cible** : product builders autonomes — pas des développeurs, des bâtisseurs de produits.  
**Ton** : expert, érudit, légèrement secret. Pas de marketing. Pas de friendly UI.

---

## 2. Registre — Hermétique érudit

### La référence directrice

`https://hermes-agent.nousresearch.com/`

Ce site fait juste : **une seule teinte** (bleu outremer), une **gravure mythologique en filigrane**
traitée en monochrome à 8 %, **typo serif éditoriale en capitales**, grille à filets imprimerie.
Le divin ne vient pas de la couleur saturée — il vient de la gravure et de la rigueur typographique.

### Ce qu'on retient de la référence

- La gravure antiquaire en fond, pas en décoration
- Le monochrome assumé — le néon n'est qu'un halo, jamais une surface
- La grille de filets fins à l'imprimerie (1px, `var(--uz-border)`)
- L'austérité comme signe de savoir — pas de friendly, pas de rounded corners

### Ce qu'on adapte

- La palette est Violet Tempest — violet/cyan, pas d'orange
- La typographie reste sans-serif (Geist), pas de serif — le projet est technique, pas littéraire
- Les 9 Sphères ajoutent une couleur propre à chacune (pourpre, lapis, cuivre…) mais toujours sobre

---

## 3. Le système Violet Tempest — palette principale

**"Violet Tempest"** est la palette principale du site, pas une couche dark-only.

Trois couleurs fondamentales — amethyste profonde `#1A0033`, magenta `#FF00FF`, cyan électrique `#00E5FF` —
mais le magenta et le cyan ne sont **jamais des surfaces**. Ce sont des glows (halo, 15–20 % opacité)
et des hautes lumières sur gravures duotone.

**L'orange est absent.** Pas de `#FF6B1F`, pas d'accent orange. La couleur d'accent est le cyan `#00E5FF`
(liens, CTA, focus ring) ou le magenta `#FF00FF` (accents second niveau). Sur fond clair,
on utilise un violet sobre `#7C3AED` comme accent primaire.

Fond clair : `#FAFAFA` (papier). Fond cosmique : `#1A0033`. Les deux coexistent — l'un n'écrase pas l'autre.
Violet Tempest s'exprime différemment selon le fond, mais il est présent partout.

---

## 4. Identité graphique — règles non négociables

| Règle | Valeur |
|-------|--------|
| Radii | **0 partout** — aucun arrondi, sans exception |
| Accent primaire | `#7C3AED` (violet) sur fond clair · `#00E5FF` (cyan) sur fond cosmique |
| Pas d'orange | `#FF6B1F` est banni — Violet Tempest partout |
| Fond de page (light) | `#FAFAFA` |
| Fond de page (dark) | `#0A0A0A` |
| Fond cosmique hero | `#1A0033` (Violet Tempest deep) |
| Familles typo | Geist Sans + Geist Mono uniquement — jamais de serif |
| Nombre de fontes | 2 (Geist Sans / Geist Mono) — jamais plus |
| Grille | 24px snap — tout s'aligne |
| Joints de grille | 1px border — style imprimerie catalogue |
| Glow cosmique | max 20 % opacité — halo, jamais surface |

---

## 5. Les 9 Sphères — couleurs et mythes

Chaque sphère a une couleur symbolique, un rôle dans le panthéon, et une gravure antique dédiée.

| Sphère | Couleur light | Couleur dark | Mythe | Gravure cible |
|--------|--------------|-------------|-------|---------------|
| Les Souverains | `#7C3AED` pourpre impérial | `#A78BFA` | Orchestration, commandement | Couronne, sceptre, Zeus trônant |
| Les Oracles | `#1D6FA4` lapis-lazuli | `#60A5FA` | Stratégie, conseil, vision | Pythie de Delphes, trépied, laurier |
| Les Forgerons | `#C2410C` cuivre ardent | `#FB923C` | Build, création, outillage | Héphaïstos à l'enclume |
| Les Juges | `#991B1B` écarlate du verdict | `#F87171` | Audit, sécurité, vérité | Balance de la justice, glaive |
| Les Scribes | `#78350F` encre de sépia | `#D97706` | Documentation, mémoire, récit | Scribe égyptien, volumen, calame |
| Les Gardiens | `#15803D` vert de jade | `#4ADE80` | Contexte, hygiène, protection | Janus bifrons, porte, bouclier |
| Les Messagers | `#4B5563` argent vif | `#9CA3AF` | Sync, déploiement, communication | Hermès aux sandales ailées, caducée |
| Les Intendants | `#1E40AF` bleu acier | `#93C5FD` | Infrastructure, serveurs, ordre | Architecte romain, colonne, compas |
| Les Économes | `#B45309` or de trésor | `#FCD34D` | Coûts, trésor, sobriété | Coffre, balance monétaire, Plutus |

---

## 6. Hiérarchie divine — 3 rangs

| Rang | Modèle sous-jacent | Traitement visuel |
|------|-------------------|-------------------|
| **Dieu majeur** | Claude Opus | Nom 20px / 700 / tracking −0.012em · bordure 2px · card plus imposante |
| **Divinité** | Claude Sonnet | Nom 16px / 600 / tracking −0.008em · bordure 1px |
| **Messager** | Claude Haiku | Nom 13px / 500 / tracking 0 · bordure 1px |

---

## 7. Mortalité — agents compensatoires

4 agents sont mortels (durabilité conditionnelle). Traitement graphique :
- Corps de card : `opacity: 0.60`
- Nom : `opacity: 0.80`
- Badge `⧗` mono 11px, fond gris pâle
- Fond diagonales quasi-invisibles (pattern CSS, pas couleur alerte)
- Jamais de rouge, jamais d'alarme — ton **descriptif uniquement**

---

## 8. Ce qu'on ne fait pas

- ❌ Arrondir quoi que ce soit
- ❌ Utiliser magenta ou cyan comme couleur de surface (fond, texte courant)
- ❌ Orange sous quelque forme que ce soit — Violet Tempest est la palette, pas ulk-zed-orange
- ❌ Gravure antique en couleurs sépia d'origine — toujours duotone
- ❌ Plus de 2 familles typographiques
- ❌ Ombres portées (shadows) — la profondeur vient de la grille et des bordures
- ❌ Animations d'entrée sur les cards — hover uniquement
- ❌ Éléments flottants, cartes qui "lévitent" — tout reste plat, ancré dans la grille
- ❌ Neon dominant — le glow accompagne, il ne remplace pas la structure
