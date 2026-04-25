# amiral-graft-protocol — Mode Graft (Amiral)

> Protocole de transplantation de modules entre projets.
> Utilise par amiral (41) en mode=graft. Lire ce fichier au demarrage du mode graft.

---

## Mode Graft — Vue d'ensemble

> Transplanter des modules sélectionnés d'un projet source vers un projet cible.
> Exemple concret : "je veux l'admin et le CMS de project-a dans project-b."

### Sous-modes opératoires

| Commande | Projet courant | Input | Output |
|----------|---------------|-------|--------|
| `amiral graft scan` | **Cible** | — | `docs/reports/graft-scan-YYYYMMDD.md` — ce que le projet a, ce qu'il manque |
| `amiral graft match [doc]` | **Source** | doc scan OU prompt/spec/PROJECT_PROMPT | Menu de sélection → GRF-NNN |
| `amiral graft [modules] from [source]` | **Cible** | chemin git source (si dispo localement) | Plan de greffe complet |

> **Principe clé** : la source n'a pas besoin d'être un repo git accessible.
> Elle peut être n'importe quel document : graft-scan, PROJECT_PROMPT.md, spec.md, description textuelle.
> Les deux projets n'ont pas besoin d'être sur la même machine.

---

## Phase G0 : Cadrage

Via `AskUserQuestionTool` — détecter d'abord le sous-mode :

```
Comment souhaitez-vous procéder ?

1. Scanner CE projet pour préparer une greffe (amiral graft scan)
   → Génère un doc décrivant stack, modules disponibles, gaps
   → À envoyer ensuite au projet source pour matching

2. Matcher avec un doc source (amiral graft match)
   → Vous avez un graft-scan, PROJECT_PROMPT ou spec d'un autre projet
   → Je trouve les modules compatibles et vous proposez ce que vous voulez prendre

3. Greffe directe (accès aux deux repos localement)
   → Je scanne source + cible et génère le plan complet
```

**Si sous-mode 1 (scan)** → aller en Phase G0-SCAN
**Si sous-mode 2 (match)** → demander le doc/prompt source, aller en Phase G0-MATCH
**Si sous-mode 3 (direct)** → questions classiques :
- Projet source : chemin (ex: `../project-a` ou branche `amiral/project-a-clean`)
- Modules à greffer : liste libre (ex: "admin, cms, auth") — ou "tout" pour base complète
- Niveau d'adaptation : Minimal / Standard / Profond

```
Exemples d'invocation naturelle :
"greffe l'admin et le CMS de project-a dans project-b"
→ sous-mode 3, source=../project-a, modules=["admin","cms"]

"scanne ce projet pour préparer une greffe"
→ sous-mode 1, génère graft-scan-YYYYMMDD.md

"j'ai le PROJECT_PROMPT de project-a, montre-moi ce que je peux prendre"
→ sous-mode 2, input=PROJECT_PROMPT.md
```

---

## Phase G0-SCAN : Scanner la cible (sous-mode 1)

> Lancer sur le **projet cible** pour générer le doc de scan.

```bash
# Stack du projet courant
cat package.json | grep -E '"(next|nuxt|react|vue|framework|prisma|drizzle|auth)"'

# Modules existants (structure)
find src -maxdepth 3 -type d | grep -v node_modules | grep -v .git | sort

# Ce qui manque / gaps courants
find src -type d -name "admin" -o -name "cms" -o -name "dashboard" \
  -o -name "billing" -o -name "analytics" 2>/dev/null | grep -v node_modules
```

Générer `docs/reports/graft-scan-YYYYMMDD.md` :

```markdown
---
title: Graft Scan — [Nom du Projet]
date: YYYY-MM-DD
type: graft-scan
stack: [stack]
---

# Graft Scan — [Nom du Projet]

## Stack
[Stack complète : framework, DB, auth, CSS, runtime]

## Modules existants
| Module | Chemin | État |
|--------|--------|------|
| auth | src/lib/auth/ | ✅ Présent |
| api | src/app/api/ | ✅ Présent |
| admin | — | ❌ Absent |
| cms | — | ❌ Absent |

## Besoins identifiés
[Ce qui manque ou est insuffisant — basé sur la structure et les patterns manquants]

## Points d'intégration disponibles
- Auth : [système utilisé, ex: NextAuth v5 avec JWT]
- DB : [ORM + type de DB, ex: Prisma + PostgreSQL]
- UI : [composants, ex: shadcn/ui + Tailwind 4]
- Router : [ex: Next.js App Router, /src/app/]

## Contraintes
[Ce qui ne peut pas changer : DB schema figé, auth imposée, etc.]
```

Afficher :
```
⚓ AMIRAL SCAN — Terminé
Doc généré : docs/reports/graft-scan-YYYYMMDD.md

Prochaine étape :
  → Partager ce fichier au projet source
  → Sur le projet source : "amiral graft match docs/reports/graft-scan-YYYYMMDD.md"
```

---

## Phase G0-MATCH : Matcher depuis un doc (sous-mode 2)

> Lancer sur le **projet source** avec le doc scan comme input.
> Fonctionne aussi avec un PROJECT_PROMPT.md, spec.md ou description textuelle.

**Parser le doc reçu** pour extraire :
- Stack cible (framework, DB, auth, CSS)
- Modules manquants ou insuffisants
- Points d'intégration (comment le projet s'attend à recevoir les modules)
- Contraintes

**Scanner les modules disponibles dans la source** :

```bash
# Identifier les modules candidats
find src -maxdepth 3 -type d | grep -v node_modules | sort

# Pour chaque module candidat : compter les fichiers et décrire
for dir in admin cms auth dashboard billing; do
  count=$(find src -path "*$dir*" -type f | grep -v node_modules | wc -l)
  [ $count -gt 0 ] && echo "$dir: $count fichiers"
done
```

**Afficher le menu de sélection** via `AskUserQuestionTool` :

```
Modules disponibles dans [source] compatibles avec [cible] :

  ✅ COMPATIBLE DIRECTE
  □ admin      — Panel admin RBAC (23 fichiers, Next.js App Router, Prisma)
                 Auth: NextAuth v5 ← identique à cible ✅
                 DB: 3 tables (Role, Permission, AdminLog)

  □ cms        — CMS Markdown + DB (18 fichiers, MDX + Prisma)
                 Auth: utilise session → compatible ✅
                 DB: 2 tables (Page, Category)

  ⚠️  ADAPTATION REQUISE (~2h)
  □ dashboard  — Analytics (Recharts, 9 fichiers)
                 CSS: Tailwind 3 → cible utilise Tailwind 4 ⚠️
                 Adaptation: classes config

  ❌ INCOMPATIBLE (refactoring majeur)
  □ billing    — Stripe (8 fichiers)
                 Auth: Clerk → cible utilise NextAuth ❌
                 Effort estimé: 1-2 jours

Sélectionnez les modules à greffer (ex: "admin, cms") :
```

**Après sélection** → continuer en Phase G1 uniquement pour les modules choisis.

---

## Phase G1 : Cartographie de la source

### G1.1 - Localisation des modules

```bash
# Trouver les dossiers/fichiers relatifs aux modules demandés
find [source] -type d \( -name "admin" -o -name "cms" -o -name "*admin*" -o -name "*cms*" \) \
  | grep -v node_modules | grep -v .git | grep -v dist

# Routes associées
grep -rn "admin\|cms" [source]/src --include="*.ts" --include="*.vue" --include="*.tsx" \
  | grep -E "route|path|href|url" | grep -v node_modules | head -30

# Modèles DB associés
grep -rn "Admin\|Cms\|Content\|Page\|Post\|Category" [source]/prisma [source]/src/models \
  --include="*.ts" --include="*.prisma" 2>/dev/null | head -30
```

### G1.2 - Carte des fichiers du module

Produire la liste exhaustive :

```
MODULE: admin
├── Routes/Pages
│   ├── src/app/admin/         → routes Next.js admin
│   └── src/app/api/admin/     → API routes admin
├── Composants UI
│   └── src/components/admin/  → N composants
├── Logique métier
│   └── src/lib/admin/         → helpers, actions, types
├── Modèles DB
│   └── prisma/schema.prisma   → tables: User, Role, Permission
├── Middleware
│   └── src/middleware.ts      → lignes 45-78 (vérification admin)
└── Config
    └── src/config/admin.ts    → rôles, permissions, menu
```

### G1.3 - Dépendances du module

```bash
# Packages npm spécifiques au module
grep -rn "^import\|from ['\"]" [fichiers-module] \
  | grep -v "@/" | grep -v "\.\." | grep -v "^//" \
  | sed "s/.*from ['\"]//;s/['\"].*//" \
  | sort -u | grep -v "^\."

# Variables d'environnement utilisées
grep -rn "process\.env\.\|import\.meta\.env\." [fichiers-module] \
  | sed "s/.*process\.env\.//;s/.*import\.meta\.env\.//" \
  | grep -oE "^[A-Z_]+" | sort -u
```

Produire :

| Type | Identifiant | Présent dans cible ? |
|------|-------------|----------------------|
| Package npm | `@tanstack/react-query` | ✅ / ❌ / ⚠️ version diff |
| Env var | `ADMIN_SECRET` | ✅ / ❌ |
| Table DB | `User`, `Role` | ✅ / ❌ / ⚠️ schema diff |
| Shared util | `src/lib/auth.ts` | ✅ / ❌ / ⚠️ API diff |
| Middleware | `checkAdmin()` | ✅ / ❌ |

---

## Phase G2 : Analyse de la cible

### G2.1 - Stack et compatibilité

```bash
# Détecter la stack cible
cat [cible]/package.json | grep -E '"(next|nuxt|react|vue|svelte|framework)"'
ls [cible]/src/app [cible]/src/pages [cible]/pages 2>/dev/null

# Version des outils communs (compatibilité)
node -e "const p=require('[cible]/package.json'); \
  ['react','next','vue','nuxt','typescript','prisma'].forEach(k => \
  p.dependencies?.[k] && console.log(k, p.dependencies[k]))"
```

Verdict de compatibilité :

| Dimension | Source | Cible | Compatible |
|-----------|--------|-------|------------|
| Framework | Next.js 15 | Next.js 15 | ✅ |
| DB ORM | Prisma 5 | Prisma 5 | ✅ |
| Auth | NextAuth v5 | Clerk | ⚠️ Adaptation requise |
| CSS | Tailwind 3 | Tailwind 4 | ⚠️ Config diff |
| TypeScript | strict | strict | ✅ |

### G2.2 - Détection des conflits

```bash
# Conflits de routes
diff <(find [source]/src/app -name "page.*" | sed "s|[source]/src/app||") \
     <(find [cible]/src/app  -name "page.*" | sed "s|[cible]/src/app||") \
  | grep "^<" | head -20

# Conflits de noms de composants
comm -12 \
  <(grep -rn "^export.*function\|^export default" [source]/[module-files] \
    | sed "s/.*function //;s/[( {].*//" | sort) \
  <(grep -rn "^export.*function\|^export default" [cible]/src \
    | sed "s/.*function //;s/[( {].*//" | sort)

# Conflits de modèles DB
comm -12 \
  <(grep "^model " [source]/prisma/schema.prisma 2>/dev/null | awk '{print $2}' | sort) \
  <(grep "^model " [cible]/prisma/schema.prisma 2>/dev/null | awk '{print $2}' | sort)
```

---

## Phase G3 : Plan de greffe

Produire un tableau décision pour **chaque fichier** du module :

| Fichier source | Action | Destination cible | Notes |
|---------------|--------|-------------------|-------|
| `src/app/admin/page.tsx` | COPIER | `src/app/admin/page.tsx` | Adapter imports auth |
| `src/components/admin/DataTable.tsx` | COPIER | `src/components/admin/DataTable.tsx` | — |
| `src/lib/admin/actions.ts` | ADAPTER | `src/lib/admin/actions.ts` | Clerk → NextAuth refs |
| `prisma/schema.prisma` (Role, Permission) | FUSIONNER | `prisma/schema.prisma` | Merge dans schema existant |
| `src/middleware.ts` (lignes 45-78) | FUSIONNER | `src/middleware.ts` | Intégrer dans middleware existant |
| `src/config/admin.ts` | COPIER | `src/config/admin.ts` | Renommer env vars |

**Légende actions :**
- `COPIER` — fichier copié tel quel, imports ajustés
- `ADAPTER` — modifications logiques nécessaires (auth, API, nommage)
- `FUSIONNER` — contenu à intégrer dans un fichier existant (schema, middleware, config)
- `IGNORER` — déjà présent ou non nécessaire dans la cible

**Synthèse :**
```
Fichiers à COPIER   : N
Fichiers à ADAPTER  : N  (⚠️ points d'attention listés)
Fichiers à FUSIONNER: N  (sections précises identifiées)
Dépendances à ajouter : [liste packages]
Env vars à ajouter    : [liste]
Migrations DB         : [oui/non — tables concernées]
```

---

## Phase G4 : Prompts GRF-NNN

Générer des prompts actionnables, ordonnés, copiables-collables :

```markdown
## Plan de greffe — [module(s)] de [source] → [cible]
Généré le : YYYY-MM-DD
Rapport   : docs/reports/graft-[source]-to-[cible]-YYYYMMDD.md

### P0 — Prérequis (faire en premier)

#### GRF-001 : Installer les dépendances manquantes
> Prompt : "Dans le projet [cible], installe les packages suivants qui sont
> requis par les modules greffés mais absents :
> [liste exacte avec versions depuis package.json source]
> Vérifie les conflits de versions avec les packages existants avant d'installer."

#### GRF-002 : Préparer les variables d'environnement
> Prompt : "Ajoute ces variables dans .env.example de [cible] :
> [liste avec descriptions et valeurs exemples depuis source]
> Si certaines sont déjà présentes sous un autre nom, documenter l'équivalence."

### P1 — Copie et adaptation des fichiers

#### GRF-003 : Copier les fichiers du module [admin]
> Prompt : "Copie les fichiers suivants depuis [source] vers [cible] :
> [liste précise avec chemins source → destination]
> Après copie, mets à jour tous les imports relatifs pour qu'ils correspondent
> à la structure de [cible]. Ne modifier aucune logique."

#### GRF-004 : Adapter l'intégration auth
> Prompt : "[Si auth diff — ex: Clerk → NextAuth]
> Dans les fichiers copiés [liste], remplace les appels à [auth-source]
> par l'équivalent [auth-cible] :
> - [source].currentUser() → [cible].getServerSession(authOptions)
> - [source].auth() middleware → [cible].getToken() middleware
> [liste des patterns exacts trouvés en G2.1]"

#### GRF-005 : Fusionner dans prisma/schema.prisma
> Prompt : "Ajoute ces modèles Prisma dans [cible]/prisma/schema.prisma :
> [copier-coller exact des modèles depuis source]
> Vérifie : pas de conflits de noms, relations correctes avec les modèles existants.
> Génère ensuite la migration : npx prisma migrate dev --name add_[module]_models"

#### GRF-006 : Intégrer le middleware
> Prompt : "Dans [cible]/src/middleware.ts, intègre la logique admin :
> [copier-coller exact des lignes source identifiées en G1.2]
> Assure-toi que la logique existante n'est pas écrasée — utilise matcher config."

### P2 — Câblage et vérification

#### GRF-007 : Câbler la navigation
> Prompt : "Ajoute les routes admin dans la navigation de [cible] :
> [liste des liens/items de menu depuis source]
> Conditionner l'affichage selon le rôle utilisateur."

#### GRF-008 : Vérifier et corriger
> Prompt : "Lance le serveur de développement de [cible] et vérifie :
> 1. Les routes /admin/* sont accessibles (authentifié avec rôle admin)
> 2. Les routes /admin/* redirigent les non-admins
> 3. Les opérations CRUD du module fonctionnent
> Corrige les erreurs TypeScript et les imports manquants."
```

---

## Phase G5 : Rapport de greffe

Écrire `docs/reports/graft-[source]-to-[cible]-YYYYMMDD.md` :

```markdown
---
title: Rapport de Greffe — [modules] de [source] → [cible]
date: YYYY-MM-DD
source: [source] / [branche]
cible: [cible]
modules: [liste]
compatibilite: [DIRECTE / ADAPTATION / COMPLEXE]
---

# Greffe [modules] : [source] → [cible]

## Résumé
[2-3 phrases : modules greffés, niveau d'adaptation, effort estimé]

## Compatibilité stack
[Tableau G2.1]

## Conflits identifiés
[Liste avec résolutions proposées]

## Carte des fichiers
[Tableau Phase G3 complet]

## Dépendances
- Packages à ajouter : [liste]
- Env vars à ajouter : [liste]
- Migrations DB : [oui/non]

## Plan d'exécution
[Prompts GRF-NNN Phase G4]

## Estimation
| Priorité | Tâches | Effort |
|----------|--------|--------|
| P0 | N | ~X heures |
| P1 | N | ~X heures |
| P2 | N | ~X heures |
```

Résumé terminal :

```
⚓ AMIRAL GRAFT — Plan prêt

Source  : [source] ([branche/chemin])
Modules : [liste]
Cible   : [cible]

Compatibilité : [DIRECTE ✅ / ADAPTATION REQUISE ⚠️ / COMPLEXE 🔴]
Conflits      : N identifiés
Fichiers      : N à copier, N à adapter, N à fusionner

Rapport : docs/reports/graft-[source]-to-[cible]-YYYYMMDD.md

Prochaine étape :
  → Exécuter GRF-001 en premier (dépendances)
  → Ou : "task-runner graft" pour exécution guidée
```
