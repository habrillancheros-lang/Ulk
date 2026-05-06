---
name: shot-scraper-protocol
type: protocol
description: Protocole partagé shot-scraper CLI — capture web, JS execution, accessibilité. Remplace Chrome DevTools MCP pour tous les agents ulk.
---

# Shot-Scraper Protocol

> Source : https://github.com/simonw/shot-scraper (Simon Willison, MIT)
> CLI Python/Playwright pour screenshots, JS execution, arbre d'accessibilité.

## Principe

**CLI-first** : shot-scraper est la CLI standard pour toute capture web dans ulk.
**Remplace** `mcp__chrome-devtools__*` pour tous les agents.

## Installation

```bash
pip install shot-scraper
shot-scraper install   # télécharge le navigateur Playwright (Chromium)
shot-scraper --version  # vérifier
```

## Commandes Clés

### Screenshot

```bash
# URL → PNG
shot-scraper https://example.com -o screenshot.png

# Viewport spécifique
shot-scraper https://example.com -o desktop.png --width 1440 --height 900

# Mobile
shot-scraper https://example.com -o mobile.png --width 375 --height 812

# Full page (hauteur auto)
shot-scraper https://example.com -o fullpage.png --full-page

# Attendre un sélecteur CSS
shot-scraper https://example.com -o out.png --wait-for "#main-content"

# Attendre N millisecondes
shot-scraper https://example.com -o out.png --wait 2000

# Crop sur un sélecteur CSS
shot-scraper https://example.com -o hero.png --selector ".hero-section"
```

### Batch multi-shots (YAML)

```yaml
# shots.yml
- url: https://example.com/
  output: screenshots/desktop/home.png
  width: 1440
  height: 900
- url: https://example.com/
  output: screenshots/mobile/home.png
  width: 375
  height: 812
- url: https://example.com/about
  output: screenshots/desktop/about.png
  width: 1440
  height: 900
```

```bash
shot-scraper multi shots.yml
```

### Exécution JavaScript

```bash
# Valeur simple
shot-scraper javascript https://example.com "document.title"

# Extraction DOM structurée
shot-scraper javascript https://example.com "JSON.stringify({
  title: document.title,
  h1: [...document.querySelectorAll('h1')].map(h => h.textContent),
  wordCount: document.body.innerText.split(/\s+/).length,
  description: document.querySelector('meta[name=description]')?.content
})"

# Performance timing
shot-scraper javascript https://example.com "JSON.stringify(
  performance.getEntriesByType('navigation').map(e => ({
    domInteractive: Math.round(e.domInteractive),
    loadEventEnd: Math.round(e.loadEventEnd),
    ttfb: Math.round(e.responseStart - e.requestStart)
  }))
)"

# Images sans alt
shot-scraper javascript https://example.com "JSON.stringify(
  [...document.querySelectorAll('img')]
    .filter(i => !i.alt)
    .map(i => i.src)
)"
```

### Arbre d'accessibilité

```bash
# JSON sémantique (roles, labels, valeurs) — équivalent snapshot DOM
shot-scraper accessibility https://example.com > accessibility.json

# Sous-arbre d'un sélecteur
shot-scraper accessibility https://example.com --selector "main"
```

### PDF

```bash
shot-scraper pdf https://example.com output.pdf
```

### Auth (pages protégées)

```bash
# 1. Enregistrer l'auth (ouvre un navigateur interactif)
shot-scraper auth https://example.com auth.json

# 2. Réutiliser l'auth pour les captures suivantes
shot-scraper https://example.com/dashboard -o dashboard.png --auth auth.json
```

---

## Correspondance avec Chrome DevTools MCP

| Chrome DevTools MCP | Équivalent shot-scraper |
|--------------------|------------------------|
| `take_screenshot()` | `shot-scraper URL -o file.png` |
| `navigate_page(url)` | _(intégré dans chaque commande)_ |
| `resize_page(w, h)` | `--width W --height H` |
| `take_snapshot()` | `shot-scraper accessibility URL` |
| `evaluate_script(js)` | `shot-scraper javascript URL "js"` |
| `list_pages()` | _(non applicable — shot-scraper est stateless)_ |
| `list_console_messages()` | JS post-load : `window.onerror` injection |
| `list_network_requests()` | ⚠️ Non disponible — utiliser Lighthouse |
| `performance_start/stop_trace()` | `npx lighthouse URL --output json` |
| `wait_for(selector)` | `--wait-for "selector"` |
| `wait_for(networkidle)` | `--wait 2000` (approximation) |

---

## Limitations

- **Réseau** : pas de monitoring temps réel des requêtes HTTP. Utiliser `npx lighthouse URL --output json` pour les métriques réseau et Core Web Vitals (LCP/CLS/FCP/TBT).
- **Console** : pas de capture des messages console au chargement. Injection JS post-load pour les erreurs persistantes.
- **Stateless** : pas de navigation séquentielle dans une session ouverte. Pour des flows multi-pages, utiliser `shot-scraper multi` (YAML).

---

## Règle agents ulk

Tout agent qui avait `mcp__chrome-devtools__*` dans ses `tools:` **doit** :
1. Retirer `mcp__chrome-devtools__*` du frontmatter
2. Ajouter `Bash` dans les tools (pour lancer `shot-scraper` CLI)
3. Ajouter `extends: _shared/shot-scraper-protocol.md`
4. Remplacer les appels MCP par les commandes shot-scraper équivalentes
