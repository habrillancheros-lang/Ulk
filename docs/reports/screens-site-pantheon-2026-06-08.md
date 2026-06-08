# Écrans du site ulk — Panthéon
> 2026-06-08

---

## Légende

| Symbole | État |
|---------|------|
| ✅ | Existant, conforme |
| 🔧 | Existant, à refondre |
| 🆕 | À créer |
| ⏸ | Existant, pas touché dans cette refonte |

---

## Pages

### 1. Homepage `/` 🔧
**Ce qui change :**
- Remplacer le hero actuel par le **Hero cosmique** (gradient Violet Tempest + blueprint-grid)
- Ajouter la **Double porte d'entrée** (Explorer le Panthéon / Trouver un outil)
- Section teaser des 9 Sphères (glyphe + nom + count + lien)
- Retirer ou replacer la section agents plates actuelle

**États à prévoir :**
- Desktop (1440px)
- Mobile (390px)
- Dark mode

---

### 2. Catalogue Panthéon `/pantheon/` 🔧
**Existant** — créé dans cette refonte, mais non finalisé visuellement.

**Ce qui manque :**
- Illustrations de sphère dans les section headers
- God Cards avec illustrations en coin (version finale)
- Filtre de sphère (JS progressif, URL param `?sphere=x`) — logique OK, style à finir
- État "aucun résultat" si filtre actif sans match

**États à prévoir :**
- Défaut (toutes sphères)
- Filtré par sphère (1 sphère active, les autres grisées)
- Mobile (1 colonne, section headers compacts)
- Dark mode

---

### 3. Fiche divinité `/pantheon/[sphere]/[agent]` 🔧
**Existant** — 85 routes générées, structure OK, style à finaliser.

**Ce qui manque :**
- Header cosmique dark (illustration agent en fond à 40% + gradient VT)
- Badge mortalité (si `durability: compensatory`)
- Épithète propre à chaque agent (champ `epithet` absent du frontmatter — placeholder actuellement)
- Attribution illustration (footer discret)
- Section "Alliés" (liens vers agents de la même sphère ou agents liés)

**États à prévoir :**
- Agent immortel (amplifier)
- Agent mortel (compensatory + badge ⧗)
- Mobile
- Dark mode

---

### 4. Index des agents `/agents/` ⏸
Existant, liste plate des 98 agents. Pas touché dans cette refonte — cohabite avec le Panthéon.

---

### 5. Fiche agent `/agents/[slug]` ⏸
Existant, page de détail agent actuelle. Non touchée.

---

### 6. Page Install `/install` ⏸
Existant. Non touchée dans cette refonte.

---

### 7. Page CLI `/cli` ⏸
Existant. Non touchée.

---

### 8. Page Skills `/skills` ⏸
Existant. Non touchée.

---

### 9. Page IA `/ia` ⏸
Existant. Non touchée.

---

### 10. Page Crédits `/credits` ⏸
Existant. Non touchée.

---

### 11. Blog `/blog/` ⏸
Existant. Non touché.

---

### 12. Docs `/docs/` ⏸
Existant. Non touché.

---

### 13. Use Cases `/use-cases/` ⏸
Existant (index only). Non touché.

---

## Composants transversaux

### Navigation 🔧
- Ajouter `Panthéon` dans le menu principal (entre agents et skills)
- Route : `/pantheon/`

### God Card 🆕
Composant `GodCard.astro` — utilisé dans le catalogue et le teaser homepage.
3 variantes : Opus (grand, illustration), Sonnet (standard), Haiku (compact).

### Sphere Header 🆕
Composant `SphereHeader.astro` — titre de sphère dans le catalogue.
Avec : glyphe + nom + sous-titre + count + illustration de sphère en fond à 10%.

### Hero Cosmique 🆕
Section `.pn-hero` — homepage uniquement.
Gradient Violet Tempest + blueprint-grid en overlay + Double porte.

### Badge Mortalité 🆕
Composant inline. `⧗ Mortel · s'éteint quand : [condition]`

### Icônes SVG Sphères 🆕
9 fichiers `sphere-[slug].svg` — utilisés dans SphereHeader et GodCard.

---

## Récap par priorité

| Priorité | Écran / Composant | Statut |
|----------|--------------------|--------|
| P0 | God Card (composant final) | 🆕 |
| P0 | Hero Cosmique (homepage) | 🆕 |
| P0 | Double porte d'entrée | 🆕 |
| P0 | 9 icônes SVG sphères | 🆕 |
| P0 | Navigation — ajout Panthéon | 🔧 |
| P1 | Catalogue `/pantheon/` — visuel final | 🔧 |
| P1 | Fiche divinité — header cosmique dark | 🔧 |
| P1 | Badge mortalité | 🆕 |
| P1 | Sphere Header (composant) | 🆕 |
| P2 | Homepage — teaser 9 sphères | 🔧 |
| P2 | Fiche divinité — section Alliés | 🆕 |
| P3 | Use Cases `/use-cases/` — refonte | 🔧 |

---

> Référence brief complet : `docs/reports/brief-claude-design-pantheon-2026-06-08.md`  
> Card backlog : `docs/backlog/2026-06-08-FEATURE-SITE-PANTHEON-REFONTE/CARD.md`
