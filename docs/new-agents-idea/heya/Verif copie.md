Lis CLAUDE.md et HEYA-DESIGN-SYSTEM.md avant de commencer.

## Mission

Audit complet de conformité design system sur toutes les pages `/hey/` et les composants HEYA. Tu dois vérifier chaque fichier, reporter les violations, et corriger automatiquement ce qui peut l'être.

## Phase 1 — Audit automatisé (scripts existants)

Lance ces commandes et reporte les résultats :
```bash
# 1. Design token checker
node .claude/scripts/check-design-tokens.js apps/web/src/ --fix

# 2. Imports interdits
echo "=== lucide-react ==="
grep -rn 'lucide-react' apps/web/src/ --include="*.tsx" --include="*.ts" || echo "OK"

echo "=== @fluentui/react-icons ==="
grep -rn '@fluentui/react-icons' apps/web/src/ --include="*.tsx" --include="*.ts" || echo "OK"

echo "=== @tabler ==="
grep -rn '@tabler' apps/web/src/ --include="*.tsx" --include="*.ts" || echo "OK"

echo "=== heroicons ==="
grep -rn 'heroicons' apps/web/src/ --include="*.tsx" --include="*.ts" || echo "OK"

echo "=== phosphor ==="
grep -rn 'phosphor' apps/web/src/ --include="*.tsx" --include="*.ts" || echo "OK"

# 3. Hex hardcodés dans les composants HEYA/member
echo "=== Hex hardcodés ==="
grep -rn '#[0-9a-fA-F]\{6\}' apps/web/src/components/heya/ apps/web/src/components/member/ apps/web/src/app/\[locale\]/\(member\)/ --include="*.tsx" || echo "OK"

# 4. Radix direct imports
echo "=== @radix-ui direct ==="
grep -rn "from '@radix-ui/" apps/web/src/ --include="*.tsx" --include="*.ts" | grep -v 'node_modules' | grep -v 'components/ui/' || echo "OK"

# 5. React.forwardRef (interdit en React 19)
echo "=== forwardRef ==="
grep -rn 'forwardRef' apps/web/src/components/heya/ apps/web/src/components/member/ --include="*.tsx" || echo "OK"

# 6. Tailwind v3 patterns interdits
echo "=== @tailwind directive ==="
grep -rn '@tailwind' apps/web/src/ --include="*.css" || echo "OK"

echo "=== @layer custom ==="
grep -rn '@layer utilities' apps/web/src/ --include="*.css" | grep -v '@import' || echo "OK"

echo "=== @apply dans TSX ==="
grep -rn '@apply' apps/web/src/ --include="*.tsx" || echo "OK"

echo "=== !important ancienne syntaxe ==="
grep -rn '!bg-\|!text-\|!border-\|!p-\|!m-' apps/web/src/ --include="*.tsx" || echo "OK"

echo "=== bg-opacity ancienne syntaxe ==="
grep -rn 'bg-opacity-\|text-opacity-' apps/web/src/ --include="*.tsx" || echo "OK"

# 7. TypeScript any
echo "=== any types ==="
grep -rn ': any' apps/web/src/components/heya/ apps/web/src/components/member/ --include="*.tsx" --include="*.ts" || echo "OK"

# 8. Composants UI custom dans le mauvais dossier
echo "=== Composants metier dans components/ui/ ==="
ls apps/web/src/components/ui/ | grep -v -E '^(accordion|alert|avatar|badge|breadcrumb|button|calendar|card|carousel|chart|checkbox|collapsible|command|context-menu|data-table|dialog|drawer|dropdown-menu|form|hover-card|input|label|menubar|navigation-menu|pagination|popover|progress|radio-group|resizable|scroll-area|select|separator|sheet|sidebar|skeleton|slider|sonner|switch|table|tabs|textarea|toggle|toggle-group|tooltip)' || echo "OK"
```

## Phase 2 — Audit visuel page par page

Pour chaque page `/hey/`, vérifie visuellement en comparant avec les specs :

### Checklist par page

Parcours chaque fichier dans `apps/web/src/app/[locale]/(member)/hey/` :
```bash
find apps/web/src/app/\[locale\]/\(member\)/hey/ -name "page.tsx" -o -name "layout.tsx" | sort
```

Pour chaque page trouvée, vérifie :

- [ ] **Layout** : Utilise le layout commun avec sidebar HEYA (305px) ?
- [ ] **Background** : `var(--heya-beige)` ou équivalent ? Pas de `bg-white` ou `bg-gray-*`
- [ ] **Cards** : `rounded-[15px]`, fond semi-transparent beige, border peach ?
- [ ] **Boutons** : Utilisent `HeyaButton` / `HeyaOutlineButton` / `ProfileAddButton` / `ProfileEditButton` ? Pas de `<button>` nu ou shadcn `Button` sans style HEYA ?
- [ ] **Inputs** : Utilisent `HeyaInput` ? `rounded-[10px]` ?
- [ ] **Icônes** : Que des `~icons/fluent/*` ou `@iconify/react` ? Taille 20px par défaut ?
- [ ] **Typo** : Google Sans Flex ? Pas de `font-sans` générique sans override ?
- [ ] **Couleurs** : Que des CSS variables (`var(--heya-green)`, `var(--heya-peach)`, etc.) ? Pas de hex inline ?
- [ ] **Spacing** : Cohérent avec le design system ? `gap-4` / `gap-5` / `space-y-4` ?
- [ ] **États vides** : Icône 64px + texte + bouton d'action ? Pas juste un texte brut ?
- [ ] **Tabs** : Utilisent `ProfileTabsV2` ou composant tabs avec `rounded-[5px]` ?
- [ ] **Titres** : H3 Bold 20px `var(--heya-green)` ?

### Pages attendues

Vérifie que ces routes existent et sont stylées :

| Route | Fichier attendu | Sidebar active |
|-------|----------------|----------------|
| `/hey/dashboard` ou racine | `hey/page.tsx` ou `hey/dashboard/page.tsx` | Accueil |
| `/hey/profile` | `hey/profile/page.tsx` | Mon profil |
| `/hey/projects` | `hey/projects/page.tsx` | Mes projets |
| `/hey/media` | `hey/media/page.tsx` | Médiathèque |
| `/hey/feed` | `hey/feed/page.tsx` | Fil communautaire |
| `/hey/discover` | `hey/discover/page.tsx` | Découverte |
| `/hey/network` | `hey/network/page.tsx` | Réseau |
| `/hey/collaborations` | `hey/collaborations/page.tsx` | Collaborations |
| `/hey/benefits` | `hey/benefits/page.tsx` | Avantages |
| `/hey/legal-help` | `hey/legal-help/page.tsx` | Aide juridique |
| `/hey/equipment` | `hey/equipment/page.tsx` | Matériel |
| `/hey/offers` | `hey/offers/page.tsx` | Les offres |
| `/hey/complete-profile` | `hey/complete-profile/page.tsx` | À compléter |
| `/hey/notifications` | `hey/notifications/page.tsx` | Notifications |
| `/hey/messages` | `hey/messages/page.tsx` | Messages |
| `/hey/settings` | `hey/settings/page.tsx` | Paramètres |

## Phase 3 — Audit des composants HEYA
```bash
ls -la apps/web/src/components/heya/
ls -la apps/web/src/components/member/
```

Pour chaque composant dans `components/heya/` et `components/member/`, vérifie :

- [ ] Pas de hex hardcodé — uniquement des CSS variables ou classes Tailwind sémantiques
- [ ] Pas d'import lucide-react / tabler / heroicons / @fluentui
- [ ] Pas de `React.forwardRef` (React 19 : `ref` comme prop)
- [ ] Pas d'import direct `@radix-ui/*` (passer par `components/ui/`)
- [ ] Utilise les border-radius corrects : `rounded-[15px]` pour cards/boutons, `rounded-[10px]` pour inputs
- [ ] Les props sont typées (pas de `any`)
- [ ] Le composant est dans le bon dossier (`components/heya/` pour les composants design system, `components/member/` pour les composants métier profil)

## Phase 4 — Cohérence de la sidebar

Vérifie que le composant sidebar :
```bash
find apps/web/src/ -name "*sidebar*" -o -name "*side-nav*" -o -name "*sidenav*" | grep -v node_modules
```

- [ ] Contient TOUS les items de navigation listés dans HEYA-DESIGN-SYSTEM.md section 6.4
- [ ] Les icônes correspondent au mapping (ex: Découverte = `lightbulb-person-48-filled`, pas un autre)
- [ ] Les labels de section ("Mon espace", "Communauté", "Ressources", "Actions rapides") sont en `var(--heya-peach)`, 14px Medium
- [ ] Les items sont en `var(--heya-green)`, 14px Medium
- [ ] L'item actif a un fond `rgba(251,249,227,0.5)` avec `rounded-[15px]`
- [ ] Le champ recherche est en fond `var(--heya-green)`, `rounded-[15px]`, placeholder beige
- [ ] Le fond sidebar est un dégradé : `linear-gradient(235.83deg, #FCD9BA 29.3%, #FBF9E3 86.45%)` (via `bg-heya-gradient-warm` ou variable CSS)
- [ ] La card feedback en bas utilise le dégradé dark teal
- [ ] L'avatar user est en bas avec les dots menu

## Phase 5 — globals.css et theme
```bash
cat apps/web/src/app/globals.css
```

Vérifie :

- [ ] `@import "tailwindcss"` (pas `@tailwind base/components/utilities`)
- [ ] Les variables `--heya-green`, `--heya-peach`, `--heya-beige`, `--heya-beige-warm`, `--heya-black` sont définies
- [ ] Les aliases `--primary`, `--secondary`, `--background` pointent vers les bonnes variables HEYA dans `.member-theme`
- [ ] Pas de `tailwind.config.ts` / `tailwind.config.js` à la racine (INTERDIT en Tailwind v4)
- [ ] Google Sans Flex est chargée (via `@font-face` ou `next/font`)
- [ ] Les utilities custom utilisent `@utility` (pas `@layer utilities`)

## Phase 6 — Rapport final

Produis un rapport structuré :