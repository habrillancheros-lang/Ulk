---
name: design-source-protocol
type: shared-protocol
description: |
  Source de vérité unique du design d'un projet ulk : `docs/design.md` (mémoire
  graphique) + `docs/design-wireframe/<slug>/CARD.md` (décomposition page par
  page / composant par composant, format inspiré de faru). Tout agent qui
  touche au design DOIT lire et mettre à jour ces fichiers.
since: 2026-05-05
canonical_for:
  - agathe (60)
  - stark (58)
  - agamotto (17)
  - brique (01)
  - visual-auditor (03)
related:
  - _shared/obsidian-doc-protocol.md
  - _shared/design-system-template.md
  - _shared/figma-protocol.md
  - _shared/update-protocol.md
---

# Design Source of Truth Protocol

> **Principe** : un seul endroit où le design vit, n'importe quel agent peut le
> charger sans relire 6 dossiers, n'importe quel humain peut faire évoluer le
> design en éditant **un fichier** (et propager via les agents).

> [!note] Périmètre prescriptif
> Ce protocole décrit la convention pour les **projets utilisateurs** gérés avec ulk.
> Le repo ulk lui-même stocke ses artefacts design dans `docs/design-system/`
> (généré, régénérable) — `docs/design-wireframe/` n'existe pas dans ulk.

## 1. Les deux artefacts canoniques

| Artefact | Rôle | Owner principal |
|----------|------|-----------------|
| `docs/design.md` | Mémoire graphique racine. Tokens, palette, typo, échelle, philosophie, anti-patterns. **Source unique.** | Agathe (60) — coordonne · Stark (58) génère · Agamotto (17) reverse |
| `docs/design-wireframe/` | Dossier de **cartes** (faru-style). Une carte par page, layout ou composant. Wireframe + ancrage tokens. | Agathe oriente · Stark + Agamotto remplissent · Brique enrichit après build |

### 1.1 — `docs/design.md` (fichier unique, racine)

Format **Obsidian** (frontmatter YAML + wikilinks + callouts), cohérent avec
`_shared/obsidian-doc-protocol.md`. Une seule longueur cible : **300-800 lignes**
(au-delà → extraire dans `docs/design-system/` et garder `design.md` comme index).

```yaml
---
title: Design — <project>
project: <project>
tags: [design, source-of-truth, ulk]
updated: YYYY-MM-DD
owner: agathe (60)
contributors: [stark, agamotto, brique, visual-auditor]
direction: <nom-direction>          # ex. "éditoriale stricte"
philosophy_falsifiable: true        # cf. design-system-template.md
brand_type: ui-rich | content-rich
modes: [light, dark]
a11y_target: AA | AAA
---
```

Sections **obligatoires** :

```markdown
## Philosophie
> [!info] Tension design
> 2-4 phrases falsifiables (cf. design-system-template.md)

## Tokens

### Couleur (light)
- `--bg` `#…` · `--surface-1` `#…` · `--text-1` `#…` · `--accent` `#…` · …

### Couleur (dark)
- (idem)

### Typographie
- Display: <font>, fallback, échelle (ratio)
- Body: <font>, line-height 1.5, …
- Mono: <font>

### Spacing
- 4 / 8 / 12 / 16 / 24 / 32 / 48 / 64 (px)

### Radius
- cards · buttons · inputs · pills

### Motion
- duration · easing · réduction motion

## Composants (index)
- [[design-wireframe/component-button|Button]]
- [[design-wireframe/component-card|Card]]
- (wikilinks vers les cartes — pas de duplication)

## Pages (index)
- [[design-wireframe/page-landing|Landing]]
- [[design-wireframe/page-dashboard|Dashboard]]

## Anti-patterns
- 8-12 interdictions précises (cf. design-system-template.md)

## Audit findings (rolling)
> [!warning] Visual-auditor — YYYY-MM-DD
> Contraste primary < 4.5:1 → patch token `--accent` proposé.

## Changelog
- YYYY-MM-DD · <agent> · <one-line>
```

### 1.2 — `docs/design-wireframe/<slug>/CARD.md` (cartes faru-style)

**Structure dossier** :

```
docs/design-wireframe/
├── _index.md                              MOC : liste toutes les cartes
├── page-landing/
│   ├── CARD.md                            la fiche
│   └── (assets : screenshots, exports)
├── page-dashboard/
│   └── CARD.md
├── component-button/
│   └── CARD.md
├── component-card/
│   └── CARD.md
└── layout-shell/
    └── CARD.md
```

**Convention de slug** : `<type>-<kebab-slug>` où `type ∈ {page, component, layout, flow}`.

**Format `CARD.md`** (template court — viser 60-200 lignes max) :

```yaml
---
title: <Nom lisible>
slug: <type>-<slug>
type: page | component | layout | flow
status: draft | implemented | audited | deprecated
parents: []                       # wikilinks vers cartes parentes
children: [component-button]      # cartes utilisées
tokens_used: [--accent, --radius-card]
implemented_in: src/components/Button.tsx     # optionnel
figma_node: 123:456                            # optionnel
updated: YYYY-MM-DD
owner: <agent>
---
```

```markdown
## Intention
1-3 phrases : à quoi sert ce composant/page, pour qui, dans quel parcours.

## Wireframe ASCII
┌─────────────────────────────────────┐
│  [logo]              [nav] [cta]    │
├─────────────────────────────────────┤
│  H1 — accroche                      │
│  P  — sous-titre                    │
│  [primary CTA]  [secondary]         │
└─────────────────────────────────────┘

## Anatomie
- Header : `[[component-nav|Nav]]` + logo
- Hero : H1 (display/4xl) + P (body/lg) + 2 boutons
- États : default, loading, empty, error
- Breakpoints : mobile (375), tablet (768), desktop (1440)

## Tokens utilisés
- `--bg`, `--text-1`, `--accent`, `--radius-card`, `--space-lg`

## Variantes
- primary / secondary / ghost
- (par variante : tokens overrides + use case)

## Règles
- Ne jamais mettre 2 CTA primary visibles en même temps
- Hauteur min 44px (touch target)

## Notes design (Agathe)
> [!quote] Agathe
> "Hiérarchie tient. Espace lg entre H1 et CTA — vérifier 32px réel sur mobile."

## Liens
- Implémentation : `src/components/Button.tsx:1-80`
- Figma : `figma.com/design/.../?node-id=123-456`
- Audit visuel : [[../../audits/audit-visual-2026-05-04]]
```

### 1.3 — `docs/design-wireframe/_index.md` (MOC)

```yaml
---
title: Design Wireframe — Index
type: moc
updated: YYYY-MM-DD
---
```

```markdown
## Pages
- [[page-landing/CARD|Landing]] · status: implemented
- [[page-dashboard/CARD|Dashboard]] · status: draft

## Composants
- [[component-button/CARD|Button]] · 3 variantes
- [[component-card/CARD|Card]] · 2 variantes

## Layouts
- [[layout-shell/CARD|App Shell]]

## Flows
- [[flow-onboarding/CARD|Onboarding]]
```

## 2. Règle d'or — MAJ obligatoire

**Tout agent qui modifie un élément visuel (token, composant, layout, palette,
typo, spacing, motion) DOIT** :

1. **Lire** `docs/design.md` AVANT toute génération/modification
2. **Mettre à jour** `docs/design.md` ET la(les) carte(s) concernée(s) APRÈS la
   modification (incrémental, jamais réécriture totale — cf. `update-protocol.md`)
3. **Logger** dans la section `## Changelog` : `YYYY-MM-DD · <agent> · <one-line>`

Si la modification ne touche **aucun** token / pattern partagé (édition
strictement locale) → préciser dans le commit `[design:local-only]` et ne pas
toucher `design.md`.

## 3. Bootstrap — quand `docs/design.md` est absent

| Agent | Comportement |
|-------|--------------|
| **Brique (01)** | **BLOQUE** la génération, invoque Agamotto (si Figma) ou Stark (si brief). Économie de tokens : ne pas générer du code qui sera réécrit. |
| **Stark (58)** | Crée `docs/design.md` + cartes initiales (au minimum `_index.md`) à la fin de la phase 3. |
| **Agamotto (17)** | Crée `docs/design.md` + une carte par composant Figma extrait. |
| **Visual-Auditor (03)** | Si absent : findings écrits dans `docs/audits/...` uniquement, propose de lancer Agamotto. |
| **Agathe (60)** | Détecte l'absence en Phase 1, oriente vers Stark (from-scratch) ou Agamotto (Figma existe). |

## 4. Token economy — règles de chargement

Pour éviter le bloat de contexte, chaque agent design déclare dans son frontmatter :

```yaml
loads_files: docs/design.md, docs/design-wireframe/_index.md
context_budget: 8000
mcp_cap_strategy: summarize
mcp_cap_threshold: 4000
```

**Règle de lecture sélective** :
- Phase d'orientation → lire `design.md` + `_index.md` uniquement
- Phase d'édition d'un composant → lire la carte concernée + `design.md` (tokens)
- Ne **jamais** charger l'intégralité de `docs/design-wireframe/` en bloc

**Outils canoniques** (CLIs `required`) :
- Lecture/écriture des cartes → `notesmd-cli` (vault Obsidian sans app desktop)
  - `notesmd-cli print name="docs/design"` · `notesmd-cli search-content query="--accent"`
  - Création carte : `notesmd-cli create name="docs/design-wireframe/component-foo/CARD" content=-`
  - Front-matter atomique : `notesmd-cli frontmatter set path=… key=status value=implemented`
- Audit / web → `curl.md <url>` puis `notesmd-cli create` (fallback : `defuddle parse <url> --markdown`)
- Conversion .docx/.pdf → `pandoc -f <fmt> -t markdown`

## 5. Orchestration — Agathe (60) chef d'orchestre

Agathe est la **garante de cohérence** du design. Mode `orchestrate` (en plus de
`review` / `conseil` / `garante`) :

```
Agathe orchestrate
  ├─ Phase 1 — Lit docs/design.md + _index.md
  ├─ Phase 2 — Décide qui fait quoi :
  │   ├─ design.md absent + Figma fourni → Agamotto (17)
  │   ├─ design.md absent + brief/marque → Stark (58)
  │   ├─ design.md présent + composant à coder → Brique (01)
  │   ├─ design.md présent + audit visuel → Visual-Auditor (03)
  │   └─ design.md présent + audit subjectif → mode review interne
  ├─ Phase 3 — Injecte CONTEXTE PROJET avec :
  │   - chemin docs/design.md (lu)
  │   - tokens primaires (extrait de la section Tokens)
  │   - cartes concernées (slugs)
  │   - règle MAJ obligatoire (rappel)
  └─ Phase 4 — Vérifie post-MAJ :
      - design.md changelog enrichi ?
      - cartes concernées mises à jour ?
      - cohérence tokens entre design.md et cartes ?
```

**Frontmatter Agathe (extension)** :
```yaml
permissions: scoped-write
permissions_scope:
  - "docs/design.md"
  - "docs/design-wireframe/**"
  - "docs/audits/**"
  - "docs/conseil-da-*.md"
```

(Agathe peut écrire sur `docs/design.md` pour orchestrer + logger Changelog,
mais l'édition profonde des tokens reste le rôle de Stark/Agamotto.)

## 5bis. Skill prioritaire — `hallmark` (depuis 2026-05-27)

> **Règle de routage design** : pour **produire, auditer ou refondre une interface
> web réelle (HTML+CSS)**, la skill `hallmark` (Nutlope, Together AI, MIT) est le
> **premier réflexe** de tout agent design ulk. Elle prime sur la génération
> manuelle de markup et sur les autres skills design *pour cette étape précise*.

`hallmark` existe pour une seule raison : produire du design web qui **n'a pas
l'air AI-generated** (anti-slop). Elle embarque 22 thèmes, 65+ tests anti-pattern
exécutés avant sortie, et un mécanisme de self-critique qui refuse les défauts
typiques des LLM (Inter/violet/gradient text/cards centrées uniformes…).

**4 verbes** (le déclencheur choisit le mode) :

| Verbe | Quand | Sortie |
|-------|-------|--------|
| **build** | nouvelle UI à générer | page HTML+CSS self-contained |
| **audit** | UI existante à critiquer | findings anti-pattern + corrections |
| **redesign** | refonte avec structure différente | nouvelle direction structurelle |
| **study** | extraire le « DNA » d'un design admiré | macrostructure + typo + palette (sans pixel-clone) |

**Quand passer par hallmark vs les autres skills design** :

| Besoin | Skill | Rôle |
|--------|-------|------|
| **Générer / auditer / refondre l'UI web réelle** | **`hallmark`** ⭐ | **priorité — markup anti-slop** |
| Générer un design *language* / tokens (design-model.yaml) | `hue` | **amont** de hallmark (Stark l'orchestre) |
| Pont design ↔ code avec Figma | `figma-*` | quand la source est un fichier Figma |
| Conseil UX précis (forms, tables, hiérarchie) | `ux-movement-design` | corpus advisory, complète hallmark |
| Audit contre les 30 Laws of UX | `laws-of-ux-design` | audit structuré, complète hallmark |

**Ordre de chargement** : `hallmark` est déclaré **en tête** du `loads_skills`
de chaque agent canonique (stark, agathe, brique, visual-auditor, agamotto).

**Installation** (registry, pas de flag dédié) :

```bash
ulk skills update                                   # fetch toutes les skills externes
npx skills add nutlope/hallmark                     # ou ciblé
```

Si `hallmark` n'est pas installée → dégradation gracieuse : l'agent applique les
principes anti-slop documentés ici et dans `design-system-template.md`, puis
recommande l'install. La priorité reste : **hallmark d'abord, fallback manuel
ensuite** — jamais l'inverse.

## 6. Coexistence avec `docs/design-system/`

`docs/design-system/<name>/` (Stark + Agamotto) reste pour les **artefacts
détaillés** : `design-model.yaml`, `SKILL.md`, previews HTML, references/. Ce
dossier est **généré**, le `design.md` racine est **lu et édité quotidiennement**.

```
docs/
├── design.md                          ← source de vérité (édité main)
├── design-wireframe/                  ← cartes (édité main)
└── design-system/<name>/              ← artefacts générés (régénérables)
    ├── design-model.yaml
    ├── <name>-design/SKILL.md
    └── *.html
```

## 7. Changelog protocole

- **2026-05-27** — §5bis : `hallmark` (Nutlope) déclarée skill design prioritaire (build/audit/redesign/study, anti-slop) — première en `loads_skills` des 5 agents canoniques.
- **2026-05-05** — Création (Agathe orchestrator + design.md + design-wireframe/)
