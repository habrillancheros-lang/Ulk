# Spécification du format Kanban étendu — Monoboard

> **Version** : 1.0 — 2026-02-21
> **Source de vérité** : `todo copie.md` (5416 lignes)
> **Objectif** : Documenter exhaustivement le format Kanban étendu pour guider l'évolution du parser `ObsidianKanbanParser`

---

## Table des matières

1. [Vue d'ensemble](#1-vue-densemble)
2. [Frontmatter YAML étendu](#2-frontmatter-yaml-étendu)
3. [Structure globale du document](#3-structure-globale-du-document)
4. [Colonnes Kanban vs sections non-Kanban](#4-colonnes-kanban-vs-sections-non-kanban)
5. [Indentation dans les colonnes](#5-indentation-dans-les-colonnes)
6. [Format des cartes — 4 variantes](#6-format-des-cartes--4-variantes)
7. [Métadonnées inline des cartes](#7-métadonnées-inline-des-cartes)
8. [Body multi-ligne des cartes](#8-body-multi-ligne-des-cartes)
9. [Sous-tâches (checklists imbriquées)](#9-sous-tâches-checklists-imbriquées)
10. [Sous-sections `###` dans les colonnes](#10-sous-sections--dans-les-colonnes)
11. [Contenu riche inter-cartes](#11-contenu-riche-inter-cartes)
12. [Bloc Settings](#12-bloc-settings)
13. [Modèles de données à étendre](#13-modèles-de-données-à-étendre)
14. [Tableau de synthèse des écarts parser](#14-tableau-de-synthèse-des-écarts-parser)

---

## 1. Vue d'ensemble

### Compatibilité Obsidian

Le format décrit ici est une **extension** du format Kanban Obsidian standard (`kanban-plugin: basic`). Il est produit et consommé par l'**Obsidian Kanban plugin** avec le type `board` (vs `basic`). La compatibilité aller-retour doit être maintenue : Monoboard doit pouvoir ouvrir et sauvegarder ces fichiers sans perte de données.

### Différences clés avec le format basic

| Aspect | Format `basic` (actuel parser) | Format `board` (étendu) |
|--------|-------------------------------|------------------------|
| `kanban-plugin:` | `basic` | `board` |
| Frontmatter | Minimal (1 clé) | Étendu (project, version, priorities, efforts, prefixes) |
| Colonnes | Uniquement `## Heading` Kanban | `##` Kanban + `##` non-Kanban coexistent |
| Cartes | Mono-ligne `- [ ]` | Mono-ligne + multi-ligne + section (`###`) |
| Métadonnées card | Tags, date, wikilinks | + ID structuré, priorité, zone, effort, status |
| Sous-tâches | Non supportées | `- [ ]` imbriquées dans le body |
| Settings JSON | Inline dans `%% %%` | Wrappé dans backticks ``` dans `%% %%` |
| `list-collapse` | Array de strings | Array de booleans |

---

## 2. Frontmatter YAML étendu

### Format

```yaml
---
kanban-plugin: board
project: HEYA MVP
version: "0.6.1"
updated: 2026-02-21
priorities:
  P0: Critique (bloquant)
  P1: Elevee (important)
  P2: Moyenne (utile)
  P3: Faible (nice-to-have)
efforts:
  XS: "< 30min"
  S: 1-2h
  M: 2-4h
  L: 4-8h
  XL: 1-2j
  XXL: 3-5j
prefixes:
  MVP: General
  AD: Admin
  SEO: SEO
  PERF: Performance
  A11Y: Accessibilite
  BO: Back Office
  FE: Frontend
  COMP: Composants
  DOC: Documentation
  DEBT: Dette technique
  ARCH: Architecture
  FT: Feature Toggles
---
```

### Clés standard (déjà parsées)

| Clé | Type | Description |
|-----|------|-------------|
| `kanban-plugin` | string | Type de plugin : `basic` ou `board` |

### Clés étendues (non parsées actuellement)

| Clé | Type YAML | Description |
|-----|-----------|-------------|
| `project` | string | Nom du projet |
| `version` | string (quoted) | Version courante du projet |
| `updated` | date (YYYY-MM-DD) | Date de dernière mise à jour |
| `priorities` | map (string → string) | Définition des niveaux de priorité P0-P3 |
| `efforts` | map (string → string) | Définition des niveaux d'effort XS-XXL |
| `prefixes` | map (string → string) | Définition des préfixes d'ID de cartes |

### Impact sur les modèles

- `BoardSettings` doit stocker `project`, `version`, `updated`
- `BoardSettings` doit stocker les dictionnaires `priorities`, `efforts`, `prefixes`
- Le `kanbanPluginType` doit accepter `"board"` (pas uniquement `"basic"`)

---

## 3. Structure globale du document

Un fichier Kanban étendu suit cette structure :

```
[Frontmatter YAML]
[Section1 ## Heading]
  [Contenu de la section : cartes, sous-sections, tables, blockquotes, code...]
[Section2 ## Heading]
  ...
[SectionN ## Heading]

%% kanban:settings
```
[JSON settings sur une ligne]
```
%%
[Contenu optionnel après le bloc settings — ignoré ou préservé]
```

**Points importants** :
- Le bloc `%% kanban:settings` peut apparaître au milieu du document (ligne 3823 sur 5416 dans `todo copie.md`), pas seulement à la fin
- Du contenu Markdown suit le bloc settings — il doit être préservé en raw
- Il n'y a pas de `# Titre` de niveau 1 dans ce fichier (le titre du board est dans le frontmatter via `project:`)

---

## 4. Colonnes Kanban vs sections non-Kanban

### Colonnes Kanban (à parser comme colonnes)

Les colonnes "standard" du Kanban sont identifiées par leur titre. Dans `todo copie.md` :

```markdown
## Backlog
## Todo
## In Progress
## Blocked
## Review
## Done
## Archive
```

### Sections non-Kanban (contenu riche à préserver)

Toutes les sections `##` ne sont pas des colonnes Kanban. Certaines sont des **sections de documentation** imbriquées dans des colonnes (visuellement indentées) ou des sections autonomes :

```markdown
## Navigation Rapide           ← table de navigation rapide
## 🎯 Code Review & Refactoring (12 fev 2026)   ← résumé d'audit
## 🎯 Vue d'Ensemble           ← tableau de bord
## Audit /hey Dashboard UI (21 fev 2026)        ← section d'audit dans ## Todo
## Audit v0.6.1 (19 fev 2026)  ← section d'audit dans ## Todo
## Megaaudit...                ← macro-section dans ## Todo
## 🔍 Inventaire des TODOs dans le Code  ← inventaire
## 📦 Projets Spéciaux         ← projets spéciaux
## ✅ Archives                  ← archives narratives (pas de cartes checkbox)
## 📚 Références                ← références
## 🔧 Commandes Utiles          ← commandes shell
## Phase 3 — Integration iOS (recap)   ← phases de développement
## Phase 3.5 — Hey Feed iOS ...
## Phase 3.6 — Feature Flags...
## Phase 3.7 — Remote Wording...
## Phase 4 — watchOS & Widgets
## Phase 5 — App Store
## Ressources iOS
## Audit v0.6.1 — Issues (19 fev 2026)  ← re-apparaît comme section dans ## Done
```

### Heuristique de distinction

Critères pour qu'un `## Heading` soit une **colonne Kanban** :
1. Il contient des cartes `- [ ]` / `- [x]` (directes ou dans ses sous-sections `###`)
2. **OU** c'est un titre de colonne connu (`Backlog`, `Todo`, `In Progress`, `Blocked`, `Review`, `Done`, `Archive`, leurs équivalents en FR/emoji)

Critères pour qu'un `## Heading` soit une **section non-Kanban** :
- Il contient uniquement des tables, blockquotes, `###` non-carte, listes normales
- **ET** son titre ne correspond pas à un nom de colonne Kanban connu

**Stratégie recommandée** : Préserver les sections non-Kanban en `rawContent` sur la colonne précédente (ou sur le board).

---

## 5. Indentation dans les colonnes

### Observation critique

Dans `todo copie.md`, les colonnes `## Todo`, `## Backlog`, etc. contiennent du contenu **indenté de 2 espaces** :

```markdown
## Todo


  ## Navigation Rapide

  | Section | Description | Priorite |
  | ------- | ----------- | -------- |
  | ...     | ...         | ...      |

  ## 🎯 Code Review & Refactoring (12 fev 2026)

  > **Audit complet** ...

  ### Resultats
  ...

  ## Audit /hey Dashboard UI (21 fev 2026)
  ...
  ### A11y (P1)

- [x] #A11Y-016 [P1] A11y: ... #zone-... #effort-xs — Done 21 fev 2026
```

**Règle** : Les sous-sections `##` et `###`, les blockquotes `>`, les tables et les paragraphes à l'intérieur d'une colonne peuvent être **indentés de 2 espaces**. Les cartes `- [ ]` / `- [x]` elles-mêmes ne sont **pas** indentées (elles commencent en colonne 0).

**Impact parser** : Le parser doit trimmer les lignes avant de tester les préfixes `## `, `### `, `> `.

---

## 6. Format des cartes — 4 variantes

### Variante A — Carte inline simple (mono-ligne)

La forme la plus compacte. Tout tient sur une ligne.

```markdown
- [x] #A11Y-016 [P1] A11y: Bouton dismiss ProfileCompletionBanner trop petit (24px < 44px WCAG 2.5.5) #zone-composants-member-profile-completion-banner #effort-xs — Done 21 fev 2026
```

```markdown
- [ ] #PERF-005 [P2] Performance: Convertir 6 images > 200KB en WebP #zone-frontend-assets #effort-s
```

**Structure** :
```
- [x|✓| ] #PREFIX-NNN [PX] Titre libre #zone-... #effort-... [— Done DATE]
```

Ordre des éléments inline (tous optionnels sauf le titre) :
1. Checkbox : `- [ ]` (ouvert) ou `- [x]` / `- [X]` (fermé)
2. ID structuré : `#PREFIX-NNN` (ex: `#MVP-007`, `#A11Y-016`, `#SEO-001`)
3. Priorité : `[P0]`, `[P1]`, `[P2]`, `[P3]`
4. Titre libre (texte)
5. Tags zone : `#zone-xxx-yyy` (un ou plusieurs)
6. Tag effort : `#effort-xs`, `#effort-s`, `#effort-m`, `#effort-l`, `#effort-xl`, `#effort-xxl`
7. Statut : `— Done DATE` ou `— Done vX.Y.Z` ou `DONE v0.6.1` (variantes)

### Variante B — Carte multi-ligne (avec body)

Une carte inline (Variante A) suivie d'un **body indenté** de 2 espaces.

```markdown
- [x] #A11Y-016 [P1] A11y: Bouton dismiss ProfileCompletionBanner trop petit (24px < 44px WCAG 2.5.5) #zone-composants-member-profile-completion-banner #effort-xs — Done 21 fev 2026

  **Zone** : `components/member/profile-completion-banner.tsx`
  **Effort** : XS (< 30min)

  Le bouton de fermeture du banner a `size="icon" className="size-6"` soit 24x24px. Le minimum WCAG 2.5.5 est 44x44px sur pointer coarse. Le `.touch-target` de globals.css (pseudo-element `::after`) ne s'applique pas automatiquement ici.

  **Checklist** :
  - [ ] Remplacer `size="icon" className="size-6"` par `size="icon" className="size-8"` (32px) ou ajouter classe `touch-target`
  - [ ] Verifier que le positionnement absolu reste correct apres agrandissement
  - [ ] Tester sur mobile (pointer coarse)
  - [ ] Valider WCAG 2.5.5
```

**Règle de délimitation du body** :
- Le body commence à la ligne suivante après la carte (ligne 1)
- Le body se termine quand on rencontre :
  - Une nouvelle carte `- [x]` / `- [ ]` (non-indentée)
  - Un séparateur `---`
  - Un heading `## ` ou `### ` (non-indenté ou indenté)
  - La fin de la section

**Structure du body** (tous éléments optionnels, dans n'importe quel ordre) :

```markdown
  **Zone** : `chemin/vers/fichier.tsx`
  **Effort** : XS (< 30min)
  **Lot** : 2
  **Source** : docs/audits/...
  **Dependances** : ...
  **Derniere mise a jour** : 2026-02-21

  [Description en prose libre, peut être multi-paragraphes]

  **Checklist** :
  - [ ] Sous-tâche 1
  - [x] Sous-tâche 2 (complétée)

  **Bugs identifies** :
  | # | Bug | Severite |
  | - | --- | -------- |
  | 1 | ... | Critique |

  **Reference** : `chemin/vers/doc.md`
```

**Champs structurés du body reconnus** :

| Champ Markdown | Sémantique |
|----------------|------------|
| `**Zone** :` | Localisation dans le code |
| `**Effort** :` | Estimation d'effort |
| `**Lot** :` | Lot de livraison |
| `**Source** :` | Référence d'audit |
| `**Dependances** :` | Dépendances |
| `**Derniere mise a jour** :` | Date de modification |
| `**Checklist** :` | Marqueur de début de sous-tâches |
| `**Bugs identifies** :` | Table de bugs |
| `**Fichiers modifies** :` | Fichiers impactés |
| `**Impact** :` | Impact métier/technique |
| `**KPI** :` | Indicateur de performance |
| `**Reference** :` | Référence externe |
| `**Erreur** :` | Message d'erreur |
| `**Verification** :` | Commande de vérification |

### Variante C — Carte section (format `###`)

Utilisée dans la section `## Archive` et dans les sections documentaires non-Kanban. La carte est représentée par un heading de niveau 3.

**Sous-variante C1 — Active** :
```markdown
### #WIDGET-004 - [P2] Lock Screen widgets (iOS 16+)

**Zone** : Widgets > Lock Screen
**Effort** : M (2-3h)

- [ ] Widget `.accessoryCircular` : badge notifications non lues
- [ ] Widget `.accessoryRectangular` : "X notifications, Y messages"
```

**Sous-variante C2 — Complétée (avec strikethrough)** :
```markdown
### ~~#A11Y-013 - [P1] aria-label absent sur la nav principale du header landing~~ DONE

**Zone** : `components/landing/landing-header.tsx`
**Effort** : XXS (15min)

- [x] Ajouter `aria-label={t('nav_label')}` sur les 2 `<nav>` du header
```

**Sous-variante C3 — Style bullet-point** :
```markdown
### #WIDGET-001 - [P1] Widget Small — DONE

**Zone** : Widgets > WidgetKit
- [x] `SmallWidgetView` dans `HeyaWidget.swift`
- [x] `TimelineEntry` avec `unreadNotifications` + `unreadMessages` + `displayName`
```

**Sous-variante C4 — Style `·` (point médian)** :
```markdown
### #P2-001 · Ajouter aria-live sur le wrapper Sonner -- CORRIGE

**Effort** : M (3-4h) | **Corrige** : 11 fev 2026
**Impact** : Accessibilité
```

**Pattern de reconnaissance** :
```
### [~~]#PREFIX-NNN[ - ][ · ][PX][text][ DONE|-- CORRIGE|-- EN COURS][~~][ DONE|-- STATUS]
```

**État de la carte section** :
- Aucun strikethrough + pas de `DONE` → active (`isCompleted = false`)
- `~~...~~` + `DONE` → complétée (`isCompleted = true`)
- `-- CORRIGE`, `-- EN COURS` → statut libre

### Variante D — Carte section style numérotée (projets spéciaux)

Utilisée dans `## 📦 Projets Spéciaux` avec des IDs personnalisés :

```markdown
#### #E001 · Tester le module Editorial en local

**Status** : ✅ Fait (2026-02-07) | **Effort** : XS (30min)

**Resultat** : 12 pages Editorial verifiees, structure complete.
```

**Pattern** : heading de niveau 4 (`####`) avec ID libre (`#E001`, `#ML001`, etc.)

---

## 7. Métadonnées inline des cartes

### ID structuré

Format : `#PREFIX-NNN`

```
#MVP-007    → préfixe MVP (General), numéro 007
#A11Y-016   → préfixe A11Y (Accessibilite), numéro 016
#SEO-001    → préfixe SEO, numéro 001
#PERF-005   → préfixe PERF (Performance), numéro 005
#FE-007     → préfixe FE (Frontend), numéro 007
#AD-041     → préfixe AD (Admin), numéro 041
#FT-001     → préfixe FT (Feature Toggles), numéro 001
#BO-001     → préfixe BO (Back Office), numéro 001
#PROP-001   → préfixe PROP (Propositions), numéro 001
#COMP-010   → préfixe COMP (Composants), numéro 010
```

**Regex** : `#([A-Z][A-Z0-9]+)-(\d+)`

**Distinction avec un tag ordinaire** : un ID structuré est un tag dont la partie avant le tiret est entièrement en majuscules et la partie après est numérique.

### Priorité

Format : `[P0]`, `[P1]`, `[P2]`, `[P3]`

```
[P0] → Critique (bloquant)
[P1] → Élevée (important)
[P2] → Moyenne (utile)
[P3] → Faible (nice-to-have)
```

**Regex** : `\[P([0-3])\]`

**Note** : dans les cartes Variante C, la priorité peut aussi apparaître dans le heading `### ... [PX] ...`

### Tag zone

Format : `#zone-xxx-yyy-zzz`

Exemples :
```
#zone-composants-member-profile-completion-banner
#zone-hey-dashboard-stats
#zone-frontend-assets
#zone-composants-sidebar
#zone-auth-global
#zone-membre-social
#zone-admin-cms
#zone-package-json
#zone-app-locale-layout-tsx-ou-metadata-globale
```

**Règle** : tag commençant par `zone-`, suivi de segments kebab-case.

### Tag effort

Format : `#effort-xs`, `#effort-s`, `#effort-m`, `#effort-l`, `#effort-xl`, `#effort-xxl`

Correspondances :
```
#effort-xs  → XS : < 30min
#effort-s   → S : 1-2h
#effort-m   → M : 2-4h
#effort-l   → L : 4-8h
#effort-xl  → XL : 1-2j
#effort-xxl → XXL : 3-5j
```

**Regex** : `#effort-(xs|s|m|l|xl|xxl)`

### Statut / Date de complétion

Formats observés (après les tags) :

```
— Done 21 fev 2026
— Done DATE
DONE v0.6.1
DONE v0.6.2
-- CORRIGE
-- EN COURS
-- PARTIEL
```

**Séparateur** : tiret em `—` (U+2014) ou tiret double `--`

**Regex statut** : `[—-]{1,2}\s*(Done|DONE|CORRIGE|EN COURS|PARTIEL|FAUX POSITIF)(\s+.+)?`

---

## 8. Body multi-ligne des cartes

### Délimitation

Le body d'une carte (Variante B) est délimité par :

**Début** : ligne vide après la ligne de la carte `- [x]`/`- [ ]`

**Fin** : une des conditions suivantes (rencontrée sans indentation ou avec indentation) :
1. Ligne `- [x]` ou `- [ ]` commençant une nouvelle carte (niveau 0)
2. Séparateur `---`
3. Heading `## ` ou `### ` (trimé) qui ouvre une nouvelle section
4. Fin du document

### Indentation du body

Le body est indenté de **2 espaces** par rapport à la colonne. Exemple :

```markdown
- [x] #MVP-007 [P2] Feed communautaire Hey #zone-membre-social #effort-xl

  **Zone** : Membre / Social
  **Effort** : XL (1+ semaine)
  **Derniere mise a jour** : 2026-02-21

  - [x] Spec technique du feed
  - [x] Schema DB : tables `heys`, `hey_likes`, `hey_shares`
  - [ ] Page `/hey/feed/share/[token]` — partage public (a faire)
```

### Sous-tâches dans le body

Les sous-tâches sont des `- [ ]` / `- [x]` **indentées dans le body**. Elles ressemblent à des cartes mais sont des items de checklist.

**Règle de distinction** :
- `- [ ]` ou `- [x]` en **colonne 0** (ou seulement avec l'indentation de 2 espaces de la colonne elle-même) → **carte**
- `- [ ]` ou `- [x]` indentées **dans le body** (après une ligne de carte) → **sous-tâche**

Exemple :
```markdown
- [x] #FT-001 [P0] Feature Toggles : `isFeatureEnabled` est du code mort

  **Phase 1 : Fix critique**

  - [x] Creer `lib/feature-gate.ts`
  - [x] Modifier `app/[locale]/(member)/layout.tsx`
  - [ ] Ajouter une page de fallback "Fonctionnalite desactivee"
```

Ici, les `- [x]` et `- [ ]` dans le body sont des **sous-tâches** de `#FT-001`.

### Body avec phases et niveaux d'imbrication

Certaines cartes ont un body très structuré avec des phases, des sous-phases et des niveaux `#####` :

```markdown
- [ ] #PROP-002 [P3] Integration Motion.dev — 3 phases, 7 animations

  Integration Motion.dev (ex-Framer Motion) pour animations fluides.

  ##### Phase 1 : Setup + Infrastructure (XS, 1h)

  - [ ] Installer `motion` dans apps/web
  - [ ] Creer `components/animations/config.ts`

  ##### Phase 2 : Landing — 4 animations (S, 2-3h)

  **Animation 1 — Hero parallax** (landing-hero.tsx)
  - [ ] Ajouter parallax scroll sur le H decoratif

  ##### Phase 3 : Member — 3 animations (M, 3-4h)
  ...
```

---

## 9. Sous-tâches (checklists imbriquées)

### Définition

Une sous-tâche est une ligne `- [ ]` ou `- [x]` qui appartient au **body** d'une carte parente, pas à la liste de cartes d'une colonne.

### Niveaux d'imbrication observés

```
Niveau 0 : carte principale         → - [x] #MVP-007 ...
Niveau 1 : sous-tâche directe       →   - [x] Schema DB
Niveau 2 : non observé systématiquement
```

### Modèle de données proposé

```swift
struct KanbanSubtask: Identifiable, Codable {
    let id: UUID
    var title: String
    var isCompleted: Bool
    var rawMarkdown: String
}

// KanbanCard étendu
struct KanbanCard {
    // ...champs existants...
    var subtasks: [KanbanSubtask]     // sous-tâches du body
    var body: String                  // body brut (hors sous-tâches)
}
```

---

## 10. Sous-sections `###` dans les colonnes

### Utilisation

Les sous-sections `###` dans une colonne Kanban servent à **grouper les cartes** thématiquement :

```markdown
## Audit /hey Dashboard UI (21 fev 2026)

  ### A11y (P1)

- [x] #A11Y-016 [P1] A11y: Bouton dismiss...
- [x] #A11Y-017 [P1] A11y: Breadcrumb...

  ### Design System / Tailwind (P2)

- [x] #FE-007 [P2] Frontend: Grille stats...
- [x] #FE-008 [P2] Frontend: Uniformiser...

  ### Propositions Features

  > **Priorite** : P3 (Proposition) | **A evaluer**
- [ ] #PROP-001 [P3] Proposition: Typage artistique...
```

### Sous-sections dans `## Archive`

Dans la colonne `## Archive`, les `###` regroupent des cartes de type Variante C :

```markdown
## Archive

### Corrections effectuees (19 fev)
- [ ] #PERF-005 ...

### Back-office (BO)

### ~~#BO-001 - [P1] Toast success manquant~~ DONE (faux positif)
...
### ~~#BO-002 - [P1] Bulk delete organisations~~ DONE (faux positif)
...
```

### Modèle de données proposé

```swift
struct KanbanGroup: Identifiable, Codable {
    let id: UUID
    var title: String              // texte du heading ###
    var cards: [KanbanCard]        // cartes dans ce groupe
    var rawContent: String         // contenu brut non-carte (blockquotes, etc.)
}

// KanbanColumn étendu
struct KanbanColumn {
    // ...champs existants...
    var groups: [KanbanGroup]      // sous-sections ###
    var ungroupedCards: [KanbanCard]  // cartes avant le premier ###
}
```

---

## 11. Contenu riche inter-cartes

### Tables Markdown

```markdown
  ## Navigation Rapide

  | Section                | Description               | Priorite    |
  | ---------------------- | ------------------------- | ----------- |
  | [Audit /hey UI (21 fev)](#audit-hey-dashboard-ui-21-fev-2026) | 10 taches CSS/shadcn/a11y | IMPORTANT   |
  | [Megaaudit](#megaaudit-post-audit-16-fev-2026) | 69 taches audit (80 issues) | URGENT |
```

```markdown
  | Milestone        | Score Cible | Delai    | Status      |
  | ---------------- | ----------- | -------- | ----------- |
  | Megaaudit Phase 1 | Quick wins | Semaine 1 | ✅ COMPLET |
```

Apparaît dans : sections `##` non-Kanban, bodies de cartes, sous-sections `###`.

### Blockquotes

```markdown
  > **Audit complet** : 84 commits des 4 derniers jours (1,862 fichiers)
  > **Rapport** : `docs/03-audits/2026-02-12-code-review-refactor.md`
  > **Status** : ✅ COMPLET - Tous les problemes critiques corriges
```

```markdown
  > **Priorite** : P3 (Proposition) | **A evaluer**
```

### Blocs de code

````markdown
  ```bash
  bun lint | grep "jsx-a11y"
  # Aucune violation trouvee
  ```
````

````markdown
  ```bash
  ANALYZE=true bun build
  find apps/web/src/app -name "loading.tsx"
  ```
````

### Séparateurs horizontaux

```markdown
---
```

Utilisés pour séparer les cartes section (Variante C) dans `## Archive`.

### Listes normales (non-checklist)

```markdown
  - Sponsors / partenaires fonctionnent bien
  - Toggle landing alternative fonctionne correctement
  - Taxonomies de base en place
```

### Texte formaté inline

| Format | Exemple | Usage |
|--------|---------|-------|
| Gras `**...**` | `**Zone** :` | Clés de métadonnées |
| Code inline `` `...` `` | `` `lib/features.ts:7` `` | Chemins fichiers, code |
| Strikethrough `~~...~~` | `~~#BO-001 - [P1]...~~` | Carte section complétée |
| Émojis | `✅`, `⏳`, `🎯`, `📦` | Statuts, icônes de section |
| Liens Markdown | `[Texte](#ancre)` | Navigation interne |

---

## 12. Bloc Settings

### Format observé dans `todo copie.md`

```
%% kanban:settings
```
{"kanban-plugin":"board","new-note-folder":"docs/02-tasks","new-note-template":"","list-collapse":[false,false,false,false,false,true,true]}
```
%%
```

**Différences avec le format basic** :

| Aspect | Format basic (parsé actuellement) | Format board (étendu) |
|--------|-----------------------------------|-----------------------|
| JSON wrapping | JSON direct dans `%% %%` | JSON wrappé dans ` ``` ` |
| `list-collapse` | Array de strings (noms de colonnes) | Array de **booleans** (un par colonne, dans l'ordre) |
| `kanban-plugin` | `"basic"` | `"board"` |
| Clés supplémentaires | Non | `new-note-folder`, `new-note-template` |

### Format complet du bloc

```
%% kanban:settings
```
{JSON_COMPACT_STRING}
```
%%
```

Note : Le JSON est sur **une seule ligne compacte** (pas de pretty-print), entouré de délimiteurs de bloc de code (triple backtick).

### `list-collapse` — deux formats

**Format basic** (array de strings = noms des colonnes collapsées) :
```json
{"list-collapse": ["Done", "Archive"]}
```

**Format board** (array de booleans, un par colonne dans l'ordre) :
```json
{"list-collapse": [false, false, false, false, false, true, true]}
```
Ici : colonnes 0-4 non collapsées, colonnes 5 et 6 (Done, Archive) collapsées.

### Nouvelles clés

| Clé JSON | Type | Exemple | Description |
|----------|------|---------|-------------|
| `new-note-folder` | string | `"docs/02-tasks"` | Dossier pour les nouvelles notes |
| `new-note-template` | string | `""` | Template pour les nouvelles notes |

### Position dans le document

Le bloc settings apparaît **au milieu** du fichier (ligne 3823/5416), suivi de contenu Markdown supplémentaire. Le contenu après `%%` doit être **préservé** en `rawContent`.

### Impact sur le parser

```swift
// Dans extractSettings(from:)
// 1. Détecter si le JSON est wrappé dans ``` ... ```
// 2. Si oui, extraire le JSON avant de parser
// 3. Gérer list-collapse comme [Bool] ou [String]

private func parseSettingsBlock(...) {
    // Détecter les backticks
    let json = block
        .replacingOccurrences(of: "```", with: "")
        .trimmingCharacters(in: .whitespacesAndNewlines)
}
```

---

## 13. Modèles de données à étendre

### `BoardSettings` — Extensions requises

```swift
struct BoardSettings: Codable, Equatable, Sendable {
    // Existant
    var kanbanPluginType: String          // "basic" | "board"
    var listCollapseStates: [String: Bool]
    var rawSettings: [String: String]

    // À ajouter
    var projectName: String?              // frontmatter: project
    var version: String?                  // frontmatter: version
    var updatedDate: Date?                // frontmatter: updated
    var priorities: [String: String]      // frontmatter: priorities (P0→..., P1→...)
    var efforts: [String: String]         // frontmatter: efforts (XS→..., S→...)
    var prefixes: [String: String]        // frontmatter: prefixes (MVP→..., AD→...)

    // Pour list-collapse en booleans
    var listCollapseByIndex: [Bool]       // format board: [false, false, true, ...]

    // Nouveaux settings JSON
    var newNoteFolder: String?            // new-note-folder
    var newNoteTemplate: String?          // new-note-template
}
```

### `KanbanCard` — Extensions requises

```swift
struct KanbanCard: Identifiable, Codable, Equatable, Sendable, Transferable {
    // Existant
    let id: UUID
    var title: String
    var isCompleted: Bool
    var tags: [String]
    var date: Date?
    var linkedNotes: [String]
    var rawMarkdown: String

    // À ajouter
    var cardId: String?                   // ex: "MVP-007", "A11Y-016"
    var cardIdPrefix: String?             // ex: "MVP", "A11Y"
    var cardIdNumber: Int?                // ex: 7, 16
    var priority: Int?                    // 0, 1, 2, 3 (extrait de [PX])
    var zone: String?                     // valeur du tag #zone-...
    var effort: String?                   // "xs", "s", "m", "l", "xl", "xxl"
    var completionStatus: String?         // "Done", "DONE v0.6.1", "CORRIGE", etc.
    var completionDate: String?           // "21 fev 2026" (texte brut)
    var body: String                      // corps brut (hors sous-tâches)
    var subtasks: [KanbanSubtask]         // sous-tâches de la checklist
    var cardVariant: CardVariant          // A (inline), B (multi-ligne), C (section ###)
}

enum CardVariant: String, Codable {
    case inlineSimple    // Variante A : - [ ] sur une ligne
    case inlineRich      // Variante B : - [ ] + body multi-ligne
    case sectionHeading  // Variante C : ### #ID - [PX] Titre
}
```

### `KanbanSubtask` — Nouveau modèle

```swift
struct KanbanSubtask: Identifiable, Codable, Equatable, Sendable {
    let id: UUID
    var title: String
    var isCompleted: Bool
    var rawMarkdown: String
}
```

### `KanbanColumn` — Extensions requises

```swift
struct KanbanColumn: Identifiable, Codable, Equatable, Sendable {
    // Existant
    let id: UUID
    var title: String
    var cards: [KanbanCard]
    var isCollapsed: Bool

    // À ajouter
    var isKanbanColumn: Bool              // true = colonne Kanban, false = section non-Kanban
    var groups: [KanbanGroup]             // groupes ### (sous-sections)
    var rawContent: String                // contenu non-carte préservé (tables, blockquotes, etc.)
}
```

### `KanbanGroup` — Nouveau modèle

```swift
struct KanbanGroup: Identifiable, Codable, Equatable, Sendable {
    let id: UUID
    var title: String
    var cards: [KanbanCard]
    var rawContent: String               // contenu brut non-carte du groupe
}
```

---

## 14. Tableau de synthèse des écarts parser

| Feature | Statut parser actuel | Impact si ignoré | Priorité |
|---------|---------------------|-----------------|----------|
| `kanban-plugin: board` | ❌ Pas géré | Type non reconnu, erreur possible | P0 |
| Frontmatter étendu (project, version, priorities, efforts, prefixes) | ❌ Pas géré | Métadonnées perdues | P1 |
| Settings JSON dans backticks | ❌ Pas géré | Settings non parsés | P0 |
| `list-collapse` comme `[Bool]` | ❌ Pas géré | États collapse perdus | P1 |
| Card ID `#PREFIX-NNN` | ❌ Traité comme tag ordinaire | ID perdu/mélangé aux tags | P1 |
| Priorité `[PX]` | ❌ Ignorée (reste dans le titre) | Priorité dans le titre | P1 |
| Tag `#zone-xxx` | ⚠️ Extrait mais non distingué | Traité comme tag générique | P2 |
| Tag `#effort-xxx` | ⚠️ Extrait mais non distingué | Traité comme tag générique | P2 |
| Statut `— Done DATE` | ❌ Reste dans le titre | Statut dans le titre | P2 |
| Body multi-ligne (Variante B) | ❌ Ignoré entièrement | Body perdu | P0 |
| Sous-tâches dans body | ❌ Traitées comme cartes | Doublon dans les colonnes | P0 |
| Cartes section `### #ID` (Variante C) | ❌ Ignorées | Cartes archives perdues | P1 |
| Sous-sections `###` comme groupes | ❌ Ignorées | Groupement perdu | P2 |
| Sections non-Kanban (`##`) | ❌ Traitées comme colonnes | Faux colonnes | P0 |
| Indentation 2 espaces dans colonnes | ❌ Cause des faux positifs | Parser rate les headings | P0 |
| Tables Markdown | ❌ Ignorées | Contenu perdu | P2 |
| Blockquotes `>` | ❌ Ignorés | Contenu perdu | P2 |
| Blocs code ` ``` ` | ❌ Ignorés | Contenu perdu | P2 |
| Séparateurs `---` | ❌ Ignorés | OK si préservé en raw | P3 |
| Settings après `%%` (contenu orphelin) | ❌ Ignoré | Contenu perdu | P2 |
| `new-note-folder`, `new-note-template` | ❌ Pas parsés | Settings perdus | P3 |

---

*Généré le 2026-02-21 à partir de l'analyse de `todo copie.md` (5416 lignes)*
