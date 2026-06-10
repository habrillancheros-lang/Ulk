---
title: "ulk dashboard — Filtrage et recherche dans les onglets"
type: feature
status: done
priority: high
assigned: izo
created: 2026-05-23
edited: 2026-06-04
parent: "[[2026-05-23-SPEC-ulk-dashboard-companion-v1]]"
description: Filtrage texte temps réel (touche /) dans les onglets CLIs, Skills et Agents — indispensable quand les listes dépassent 20 items (93 agents, 15 CLIs, 20+ skills).
---

# ulk dashboard — Filtrage et recherche

## Contexte

Avec 93 agents, 20+ skills et 15 CLIs, les onglets deviennent difficiles à naviguer au clavier. Le filtrage temps réel est la feature UX minimale pour garder l'outil utilisable à mesure que l'écosystème ulk grandit.

---

## UX

**Activation** : touche `/` dans n'importe quel onglet supporté (CLIs, Skills, Agents)

**Comportement** :
- Affiche une barre de saisie en bas de l'onglet (au-dessus de la help bar)
- Saisie en temps réel filtre la liste (substring case-insensitive)
- `Esc` vide le filtre et revient à la liste complète
- `Enter` sélectionne le premier item filtré (ou valide si un seul résultat)
- `↑↓` navigue dans les résultats filtrés

**Barre de filtrage** :

```
  / rtk_                          [3 résultats]
```

Style : `cBlue` pour le prompt `/`, `cText` pour la saisie, `cMuted` pour le compteur.

---

## Implémentation

### Modèle

```go
type filterState struct {
    active  bool
    query   string
    results []int  // index dans la liste source
}

type Model struct {
    // ... existant ...
    filter filterState
}
```

### Filtrage

Appliqué sur : `Name`, `Cmd`, `Description` (selon l'onglet).

```go
func filterEntries(query string, entries []string) []int {
    q := strings.ToLower(query)
    var results []int
    for i, e := range entries {
        if strings.Contains(strings.ToLower(e), q) {
            results = append(results, i)
        }
    }
    return results
}
```

### Onglets supportés

| Onglet | Champs filtrés |
|--------|----------------|
| CLIs | cmd + name (ex: "rtk", "Rust Token Killer") |
| Skills | slug + description (depuis SKILL.md frontmatter si disponible) |
| Agents | name + description + invocation + category |

---

## Critères de done

- [x] Touche `/` active la barre de filtrage dans CLIs, Skills, Agents
- [x] Filtre substring case-insensitive temps réel
- [x] `Esc` vide et désactive le filtre
- [x] Compteur de résultats affiché
- [x] Navigation ↑↓ dans les résultats filtrés
- [x] La barre de filtrage n'interfère pas avec les autres touches (absorb en mode filtre)
- [x] Filtre persistant lors du scroll mais réinitialisé au changement d'onglet

## Changelog

- 2026-05-23 · mathieu (61) · création
- 2026-06-04 · bruce · done — drift de tracking : les 7 critères étaient déjà couverts par le code (filterState/updateFilter/filteredX) + tests TestFiltering & TestFilterStateKeyHandling
