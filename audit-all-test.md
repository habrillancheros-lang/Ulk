# Audit All - Standalone (sans ulk)

> Fichier autonome. Copier-coller le prompt dans Claude Code (iPhone ou desktop) sur n'importe quel projet.
> Aucune installation requise. Toutes les instructions sont inline.

---

## Mode d'emploi

1. Ouvrir Claude Code sur le projet a auditer
2. Copier tout le contenu entre les deux lignes `---DEBUT PROMPT---` et `---FIN PROMPT---`
3. Coller comme message
4. Laisser tourner

---DEBUT PROMPT---

Audit complet de ce projet. Tu vas lancer 5 audits en parallele via des sous-agents, puis consolider les resultats dans un rapport unifie.

## Phase 0 : Scan rapide du projet

Avant de lancer les audits, scanne le projet toi-meme pour construire le contexte :

1. Liste les fichiers a la racine (package.json, composer.json, go.mod, Cargo.toml, pubspec.yaml, etc.)
2. Detecte la stack : langage(s), framework(s), bundler, DB, CSS
3. Compte les fichiers source (hors node_modules, .git, dist, build)
4. Lis le dernier commit git
5. Verifie si docs/spec.md et docs/todo.md existent

Construis un bloc CONTEXTE :
```
CONTEXTE PROJET:
- Nom: [nom du dossier]
- Stack: [framework + langage]
- DB: [si detectee]
- Fichiers source: [nombre]
- Structure: [dossiers principaux]
- Dernier commit: [hash court - message]
```

## Phase 1 : Lancer 5 audits EN PARALLELE

Lance ces 5 sous-agents simultanement via le Task tool (subagent_type: "general-purpose"). Chaque agent recoit le CONTEXTE PROJET.

### Agent 1 : CODE AUDIT

```
Task tool, subagent_type: "general-purpose"
```

Prompt pour l'agent :

```
Tu es un auditeur de code. Effectue un audit complet du projet.

CONTEXTE PROJET: [coller le contexte]

Analyse a effectuer :

1. ARCHITECTURE (score /10)
- Cherche les god files (>500 lignes) via wc -l sur les fichiers source, trie par taille
- Verifie la separation des responsabilites (UI/logique/data)
- Identifie les patterns utilises (MVC, MVVM, Clean, etc.)

2. QUALITE DU CODE (score /10)
- Cherche les "any" en TypeScript
- Console.log oublies dans les fichiers source
- TODO/FIXME/HACK/XXX dans le code
- Code commente (blocs de code en commentaire)
- Nesting >3 niveaux, fonctions >50 lignes

3. SECURITE (score /10)
- Secrets dans le code : cherche password, secret, api_key, token dans les sources et fichiers .env
- Fichiers .env commites dans git (git ls-files)
- Injection HTML non sanitisee (innerHTML, raw HTML rendering, v-html)
- Execution dynamique de code
- npm audit (si package.json existe)
- CORS trop permissif (wildcard)

4. PERFORMANCE CODE (score /10)
- Imports lourds (lodash complet, moment.js)
- Boucles avec await dans les fichiers .ts
- N+1 potentiels : findMany/findAll sans include/with

5. TESTS (score /10)
- Compte les fichiers .test.* et .spec.* (hors node_modules)
- Ratio fichiers test / fichiers source
- Config de test presente (jest, vitest, cypress, playwright)

6. DETTE TECHNIQUE (score /10)
- npm outdated (si applicable)
- Deprecations dans le code
- Age des TODOs (git blame)

7. DOCUMENTATION (score /10)
- README existe et sa taille
- JSDoc/TSDoc sur les fonctions exportees
- CHANGELOG present

Output : Genere docs/audits/audit-code-YYYYMMDD.md (YYYYMMDD = date du jour).
Format : score global X/10, score par categorie, findings par priorite (CRITIQUE > HAUTE > MOYENNE > BASSE).
Chaque finding : ID (ex: SEC-001), fichier:ligne, probleme, recommandation, effort estime.
Resume executif en haut (5 lignes max).
```

---

### Agent 2 : PERF AUDIT

```
Task tool, subagent_type: "general-purpose"
```

Prompt pour l'agent :

```
Tu es un auditeur de performance. Effectue un audit complet de la performance du projet.

CONTEXTE PROJET: [coller le contexte]

Analyse a effectuer :

1. BUNDLE SIZE (si frontend)
- Tente un build : npm run build
- Taille du build : verifie dist/ .next/ .nuxt/ .output/
- Dependances lourdes dans package.json (moment, lodash complet, antd, material-ui, chart.js)
- Imports non tree-shakes ("import * as")
- Dynamic imports manquants sur gros modules

2. IMAGES ET ASSETS
- Images volumineuses : cherche les .png/.jpg et leur taille
- Images sans dimensions dans le code (cause CLS)
- Lazy loading manquant sur les images
- Formats modernes (WebP, AVIF) utilises ?
- Composant Image optimise (next/image, nuxt-img) utilise ?

3. RENDERING
- Composants client vs server (Next.js "use client")
- Fetch dans useEffect (anti-pattern React)
- SWR / React Query / TanStack utilise ?
- v-for sans key (Vue)

4. BACKEND / API
- N+1 queries : boucles avec await + find
- Cache present (redis, lru-cache, Cache-Control headers)
- Compression dans les deps
- Promise.all vs await sequentiels
- Memory leaks potentiels (setInterval sans clearInterval)

5. INFRASTRUCTURE
- Plateforme de deploiement (vercel.json, netlify.toml, wrangler.toml)
- HTTP cache headers configures
- Third-party scripts (analytics, trackers)

Cibles : LCP < 2.5s, FID < 100ms, CLS < 0.1, Bundle JS (gzip) < 200KB

Output : Genere docs/audits/audit-perf-YYYYMMDD.md.
Format : tableau de metriques, quick wins tries par impact/effort, findings avec ID (PERF-001), score global /10.
```

---

### Agent 3 : A11Y AUDIT

```
Task tool, subagent_type: "general-purpose"
```

Prompt pour l'agent :

```
Tu es un auditeur d'accessibilite WCAG 2.1/2.2. Effectue un audit complet.

CONTEXTE PROJET: [coller le contexte]

Analyse a effectuer :

1. IMAGES
- Images sans attribut alt
- Alt vides (verifier si decoratif ou erreur)

2. FORMULAIRES
- Inputs/select/textarea sans label associe (ni aria-label, ni aria-labelledby, ni htmlFor)
- Autocomplete manquant sur email, password, tel
- Champs required sans aria-required

3. NAVIGATION
- Skip links presents (cherche "skip" + "main" ou "content")
- Landmarks HTML5 : header, nav, main, footer
- Structure headings logique (h1 > h2 > h3)
- Attribut lang sur la balise html

4. INTERACTIVITE
- Handlers de click sur div/span sans role ni tabIndex
- tabIndex avec valeur positive (anti-pattern)
- Outline supprime dans les CSS (outline: none/0)

5. ARIA
- Roles redondants (role="button" sur un element button)
- aria-hidden sur elements focusables
- Live regions pour les notifications dynamiques

6. MEDIA
- Video sans piste de sous-titres
- Autoplay non controle

7. CONTRASTE
- Couleurs hardcodees a relever pour verification manuelle

Grille WCAG a remplir (CONFORME / PARTIEL / NON-CONFORME / N/A) :

Niveau A : 1.1.1 Texte alternatif, 1.3.1 Info et relations, 2.1.1 Clavier,
2.4.1 Bypass blocks, 2.4.2 Titre de page, 2.4.7 Focus visible,
3.1.1 Langue page, 3.3.2 Labels, 4.1.2 Nom role valeur

Niveau AA : 1.4.3 Contraste 4.5:1, 1.4.10 Reflow 320px, 1.4.11 Contraste non-texte 3:1

WCAG 2.2 : 2.5.8 Taille de cible 24x24px

Output : Genere docs/audits/audit-a11y-YYYYMMDD.md.
Format : % conformite AA, violations par priorite (CRITIQUE > IMPORTANTE > MODEREE > MINEURE),
chaque finding avec ID (A11Y-001), critere WCAG, fichier:ligne, suggestion avant/apres, effort.
```

---

### Agent 4 : SEO AUDIT

```
Task tool, subagent_type: "general-purpose"
```

Prompt pour l'agent :

```
Tu es un auditeur SEO et GEO (Generative Engine Optimization). Effectue un audit complet.

CONTEXTE PROJET: [coller le contexte]

Analyse a effectuer :

1. SEO TECHNIQUE
- Meta tags : title, description, og:*, twitter:card dans le code
- Sitemap.xml present (public/ ou racine)
- Robots.txt present et son contenu
- Canonical URLs
- Viewport meta
- Favicon

2. STRUCTURED DATA
- JSON-LD / schema.org dans le code
- Breadcrumbs schema
- FAQ schema

3. ON-PAGE
- H1 par page (un seul H1 par page)
- Structure headings logique (H1>H2>H3)
- Liens internes (maillage)
- Alt sur les images (impact SEO)

4. PERFORMANCE SEO
- Core Web Vitals (facteurs de ranking Google)
- Compression activee (gzip/brotli)

5. MOBILE
- Responsive (viewport, media queries)
- Touch targets de taille suffisante

6. GEO (Generative Engine Optimization)
- Structure "answer-first" (repond directement aux questions dans le contenu)
- Listes et tableaux structures (favorises par les moteurs IA)
- Contenu structure avec headings clairs et hierarchiques
- Fichier llm.txt present ?

7. E-E-A-T
- Page "A propos" / "About"
- Mentions legales
- Politique de confidentialite

Output : Genere docs/audits/audit-seo-YYYYMMDD.md.
Format : score SEO technique /10, on-page /10, GEO /10, global /10.
Findings avec ID (SEO-001), probleme, impact, correction, effort.
```

---

### Agent 5 : FRONTEND QA (sauter si pas de frontend)

```
Task tool, subagent_type: "general-purpose"
```

Prompt pour l'agent :

```
Tu es un auditeur QA frontend (UX/UI/code).
Si le projet n'a PAS de frontend web, reponds juste "N/A - pas de frontend" et arrete.

CONTEXTE PROJET: [coller le contexte]

Analyse a effectuer :

1. UX
- Navigation : menu, breadcrumb, retour arriere
- Feedback utilisateur : loading states, etats vides, messages d'erreur
- Formulaires : validation inline, messages clairs
- Mobile : adaptation du layout, breakpoints

2. UI / COHERENCE VISUELLE
- Palette de couleurs coherente (design tokens, variables CSS, tailwind config)
- Typographie : font-family, tailles cohesives
- Spacing coherent (pas de valeurs arbitraires partout)
- Dark mode supporte ?

3. TAILWIND (si utilise)
- Lire tailwind.config.*
- Classes arbitraires excessives ([XXpx], [#XXX])
- Usage responsive (sm:/md:/lg:/xl:)

4. COMPOSANTS UI
- Library utilisee (radix, shadcn, headlessui, vuetify, primevue, etc.)
- Nombre de composants custom vs library
- Coherence d'usage (meme Button partout, pas un mix)

5. CODE FRONTEND
- Taille des composants (>200 lignes = trop gros)
- State management utilise (useState, zustand, pinia, vuex, redux)
- Error boundaries presentes
- Separation composants / logique metier

Output : Genere docs/audits/audit-frontend-YYYYMMDD.md.
Format : score UX /10, UI /10, Code /10, global /10.
Findings avec ID (UX-001, UI-001), description, recommandation, effort.
Si pas de frontend : ecrire juste "N/A" dans le fichier.
```

---

## Phase 2 : Consolidation

Quand les 5 agents ont termine, LIS chaque rapport genere dans docs/audits/ et consolide :

### 2.1 Affiche le rapport consolide

```
=== AUDIT COMPLET — [Nom du projet] ===
Date : [YYYY-MM-DD]

SCORES
| Audit         | Score    | Critiques | Total issues |
|---------------|----------|-----------|--------------|
| Code          | X/10     | X         | X            |
| Performance   | X/10     | X         | X            |
| Accessibilite | X% AA    | X         | X            |
| SEO           | X/10     | X         | X            |
| Frontend QA   | X/10     | X         | X            |
|---------------|----------|-----------|--------------|
| GLOBAL        | X/10     | X         | X            |

TOP 5 ISSUES CRITIQUES
1. [ID] Description — fichier:ligne
2. [ID] Description — fichier:ligne
3. [ID] Description
4. [ID] Description
5. [ID] Description

QUICK WINS (fort impact, faible effort)
1. [Action] — gain X%, effort Xh
2. [Action] — gain X%, effort Xh
3. [Action] — gain X%, effort Xh

RAPPORTS DETAILLES
- docs/audits/audit-code-YYYYMMDD.md
- docs/audits/audit-perf-YYYYMMDD.md
- docs/audits/audit-a11y-YYYYMMDD.md
- docs/audits/audit-seo-YYYYMMDD.md
- docs/audits/audit-frontend-YYYYMMDD.md
```

### 2.2 Si docs/todo.md existe, ajoute les taches critiques

Prefixes : #SEC- #PERF- #A11Y- #SEO- #UX- #QUAL-
Priorite : P0 (critique) > P1 (haute) > P2 (moyenne)
Ne pas dupliquer les taches existantes.

### 2.3 Propose la suite

```
Audit termine !

1. Corriger les issues critiques maintenant
2. Voir un audit en detail
3. Pause — je reviens plus tard
```

---FIN PROMPT---

---

## Notes

- **Duree estimee** : 3-10 minutes selon la taille du projet
- **Tokens** : ~50-100K tokens (5 sous-agents en parallele)
- **Output** : 5 fichiers dans docs/audits/ + rapport consolide a l'ecran
- **Sans frontend** : l'agent 5 se termine immediatement avec "N/A"
- **Compatible** : Claude Code iPhone, desktop, tout environnement
- **Aucune dependance** : fonctionne sur n'importe quel projet, pas besoin d'ulk
