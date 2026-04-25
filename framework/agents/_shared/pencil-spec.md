# Pencil Spec — Format `.pen`

> Ce fichier contient la spécification du format `.pen` pour l'outil Pencil (prototypage UI).
> Utilisé par pencil-generator (frontend/06) et agamotto (17).

---

## Syntaxe de base

### Tokens (`_tokens.pen`)

Premier fichier à créer — contient tous les design tokens extraits de `globals.css` :

```pen
// Design Tokens - Généré depuis globals.css
// Ne pas éditer manuellement - utiliser sync-tokens pour mettre à jour

@tokens {
  // Couleurs
  colors {
    background: hsl(var(--background))
    foreground: hsl(var(--foreground))

    primary: hsl(var(--primary))
    primary-foreground: hsl(var(--primary-foreground))

    secondary: hsl(var(--secondary))
    secondary-foreground: hsl(var(--secondary-foreground))

    muted: hsl(var(--muted))
    muted-foreground: hsl(var(--muted-foreground))

    accent: hsl(var(--accent))
    accent-foreground: hsl(var(--accent-foreground))

    destructive: hsl(var(--destructive))
    destructive-foreground: hsl(var(--destructive-foreground))

    border: hsl(var(--border))
    input: hsl(var(--input))
    ring: hsl(var(--ring))
  }

  // Espacements (basés sur Tailwind)
  spacing {
    0: 0
    1: 0.25rem
    2: 0.5rem
    3: 0.75rem
    4: 1rem
    5: 1.25rem
    6: 1.5rem
    8: 2rem
    10: 2.5rem
    12: 3rem
    16: 4rem
  }

  // Rayons de bordure
  radii {
    none: 0
    sm: calc(var(--radius) - 4px)
    md: calc(var(--radius) - 2px)
    lg: var(--radius)
    xl: calc(var(--radius) + 4px)
    full: 9999px
  }

  // Typographie
  fonts {
    sans: var(--font-sans)
    mono: var(--font-mono)
  }

  fontSizes {
    xs: 0.75rem
    sm: 0.875rem
    base: 1rem
    lg: 1.125rem
    xl: 1.25rem
    2xl: 1.5rem
    3xl: 1.875rem
    4xl: 2.25rem
  }
}
```

### Composants réutilisables (`_layouts/`)

```pen
// Root Layout - app/layout.tsx
@import "../_tokens.pen"

@component RootLayout {
  @slot children

  <html lang="fr">
    <body class="min-h-screen bg-background font-sans antialiased">
      {children}
    </body>
  </html>
}
```

```pen
// Dashboard Layout - app/dashboard/layout.tsx
@import "../_tokens.pen"

@component DashboardLayout {
  @slot children

  <div class="flex min-h-screen">
    <aside class="w-64 border-r bg-muted/40">
      <nav class="flex flex-col gap-2 p-4">
        <Button variant="ghost">Dashboard</Button>
        <Button variant="ghost">Settings</Button>
      </nav>
    </aside>
    <main class="flex-1 p-6">
      {children}
    </main>
  </div>
}
```

### Pages (`@page`)

```pen
// Home Page - app/page.tsx
@import "_tokens.pen"
@import "_layouts/root.pen"

@page Home {
  @layout RootLayout

  <section class="container mx-auto px-4 py-16">
    <div class="flex flex-col items-center text-center gap-6">
      <h1 class="text-4xl font-bold tracking-tight">Titre principal</h1>
      <p class="text-xl text-muted-foreground max-w-2xl">Description.</p>
      <div class="flex gap-4">
        <Button size="lg">Commencer</Button>
        <Button variant="outline" size="lg">En savoir plus</Button>
      </div>
    </div>
  </section>

  <section class="container mx-auto px-4 py-16">
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <Card>
        <CardHeader>
          <CardTitle>Feature 1</CardTitle>
          <CardDescription>Description</CardDescription>
        </CardHeader>
        <CardContent>Contenu.</CardContent>
      </Card>
    </div>
  </section>
}
```

### Routes dynamiques

```pen
// Product Detail - app/products/[id]/page.tsx
@import "_tokens.pen"

@page ProductDetail {
  @param id: string

  <div class="container mx-auto px-4 py-8">
    <h1 class="text-3xl font-bold">Produit #{id}</h1>
  </div>
}
```

```pen
// Docs Page - app/docs/[...slug]/page.tsx
@import "_tokens.pen"

@page DocsPage {
  @param slug: string[]

  <div class="flex">
    <aside class="w-64"><!-- Navigation docs --></aside>
    <main class="flex-1 prose"><!-- Contenu basé sur {slug} --></main>
  </div>
}
```

### Groupes de routes `(group)`

```pen
// app/(marketing)/about/page.tsx → Route: /about (pas de /marketing dans l'URL)
@import "_tokens.pen"
@import "_layouts/marketing.pen"

@page About {
  @layout MarketingLayout
  // Contenu
}
```

---

## Composants shadcn/ui supportés

| Composant | Sous-composants | Props principales |
|-----------|-----------------|-------------------|
| Button | — | variant, size, asChild |
| Card | CardHeader, CardTitle, CardDescription, CardContent, CardFooter | — |
| Input | — | type, placeholder, disabled |
| Textarea | — | placeholder, rows |
| Label | — | htmlFor |
| Badge | — | variant |
| Alert | AlertTitle, AlertDescription | variant |
| Tabs | TabsList, TabsTrigger, TabsContent | defaultValue |
| Table | TableHeader, TableBody, TableRow, TableHead, TableCell | — |
| Dialog | DialogTrigger, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter | — |
| Sheet | SheetTrigger, SheetContent, SheetHeader, SheetTitle, SheetDescription | side |
| Select | SelectTrigger, SelectValue, SelectContent, SelectItem | — |
| Checkbox | — | checked, onCheckedChange |
| Switch | — | checked, onCheckedChange |
| Avatar | AvatarImage, AvatarFallback | — |
| Separator | — | orientation |
| Skeleton | — | className |
| Progress | — | value |
| Accordion | AccordionItem, AccordionTrigger, AccordionContent | type |
| DropdownMenu | DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem | — |
| NavigationMenu | NavigationMenuList, NavigationMenuItem, NavigationMenuTrigger, NavigationMenuContent | — |
| Breadcrumb | BreadcrumbList, BreadcrumbItem, BreadcrumbLink, BreadcrumbSeparator | — |
| Form | FormField, FormItem, FormLabel, FormControl, FormDescription, FormMessage | — |

---

## Conventions de nommage

### Fichiers `.pen`

| Route | Fichier .pen |
|-------|--------------|
| `/` | `home.pen` |
| `/about` | `about.pen` |
| `/dashboard` | `dashboard.pen` |
| `/dashboard/settings` | `dashboard-settings.pen` |
| `/dashboard/[id]` | `dashboard-id.pen` |
| `/blog/[...slug]` | `blog-slug.pen` |
| `/(marketing)/pricing` | `pricing.pen` (sans le groupe) |

### Structure de sortie standard

```
project/
├── design/
│   ├── _tokens.pen          ← Design tokens (extraits de globals.css)
│   ├── _layouts/
│   │   ├── root.pen         ← Layout racine
│   │   └── dashboard.pen    ← Layouts spécifiques
│   ├── home.pen             ← Page /
│   ├── dashboard.pen        ← Page /dashboard
│   └── settings.pen         ← Page /settings
```

### Cas particuliers

- **Parallel Routes** (`@modal/`) : générer comme `@component` importable
- **Intercepting Routes** (`(.)photo/[id]`) : documenter l'interception en commentaire
- **API Routes** (`route.ts`) : **ne jamais générer** de `.pen`
- **Logique JavaScript** : **jamais** dans les fichiers `.pen` (structure uniquement)

---

## Exemple complet

Pour un projet Next.js avec cette structure :

```
src/app/
├── globals.css
├── layout.tsx
├── page.tsx
├── (marketing)/
│   ├── layout.tsx
│   ├── about/page.tsx
│   └── pricing/page.tsx
└── dashboard/
    ├── layout.tsx
    ├── page.tsx
    └── settings/page.tsx
```

Jean-Marie génère :

```
design/
├── _tokens.pen              ← Extrait de globals.css
├── _layouts/
│   ├── root.pen             ← app/layout.tsx
│   ├── marketing.pen        ← app/(marketing)/layout.tsx
│   └── dashboard.pen        ← app/dashboard/layout.tsx
├── home.pen                 ← app/page.tsx
├── about.pen                ← app/(marketing)/about/page.tsx
├── pricing.pen              ← app/(marketing)/pricing/page.tsx
├── dashboard.pen            ← app/dashboard/page.tsx
└── dashboard-settings.pen   ← app/dashboard/settings/page.tsx
```
