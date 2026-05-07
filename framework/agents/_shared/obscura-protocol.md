---
name: obscura-protocol
type: protocol
description: Protocole partagé Obscura CLI — headless browser Rust pour scraping JS-rendered, JS eval, parallel multi-URL et CDP. Coexiste avec shot-scraper (qui garde screenshots/PDF/a11y).
---

# Obscura Protocol

> Source : https://github.com/h4ckf0r0day/obscura (Apache-2.0)
> Headless browser engine en Rust — alternative légère à Chrome headless.
> 30 MB RAM (vs 200+ MB Chrome) · binaire 70 MB (vs 300+ MB) · 85 ms page load (vs ~500 ms).
> V8 + Chrome DevTools Protocol (CDP) · compatible Puppeteer/Playwright · stealth mode.

## Principe

**CLI-first** : Obscura est la CLI standard pour le **scraping**, **JS eval**, **multi-URL parallèle** et les scénarios **CDP** dans ulk.
**Coexiste avec shot-scraper** : shot-scraper reste la CLI canonique pour les **screenshots**, **PDF** et l'**arbre d'accessibilité**.

### Décision Obscura vs shot-scraper

| Use case | Outil | Raison |
|---------|-------|--------|
| Screenshot PNG/JPEG (single ou multi-viewport) | **shot-scraper** | API dédiée, presets viewport, `multi shots.yml` |
| PDF d'une page | **shot-scraper** | `shot-scraper pdf URL output.pdf` |
| Arbre d'accessibilité (rôles, labels, JSON sémantique) | **shot-scraper** | `shot-scraper accessibility URL` — Obscura n'a pas d'équivalent |
| Auth interactive enregistrée (cookies/session) | **shot-scraper** | `shot-scraper auth URL auth.json` |
| **JS eval / extraction DOM** (titre, h1, meta, listes, computed styles) | **Obscura** | `obscura fetch URL --eval "…"` — démarrage 4-6× plus rapide, RAM /6 |
| **Scraping multi-URL parallèle** (>5 URLs avec extraction) | **Obscura** | `obscura scrape urls.txt --concurrency N --eval "…"` — workers natifs |
| **CDP serveur** (client Puppeteer/Playwright se connecte) | **Obscura** | `obscura serve --port 9222 --stealth` |
| **Scraping JS-rendered protégé** (anti-bot léger, fingerprint) | **Obscura** | `--stealth` actif par défaut côté Obscura |
| **Page navigation + extraction** (un seul flow) | **Obscura** | `obscura fetch --selector --eval --wait-until networkidle` |

> Règle simple : **shot-scraper pour ce qui est visuel, Obscura pour ce qui est donnée**.

## Installation

```bash
# macOS Apple Silicon
curl -fsSL -o /tmp/obscura.tar.gz \
  https://github.com/h4ckf0r0day/obscura/releases/latest/download/obscura-aarch64-macos.tar.gz
tar -xzf /tmp/obscura.tar.gz -C /tmp && sudo mv /tmp/obscura /usr/local/bin/

# Linux x86_64
curl -fsSL -o /tmp/obscura.tar.gz \
  https://github.com/h4ckf0r0day/obscura/releases/latest/download/obscura-x86_64-linux.tar.gz
tar -xzf /tmp/obscura.tar.gz -C /tmp && sudo mv /tmp/obscura /usr/local/bin/

# Source (Rust 1.75+)
cargo install --git https://github.com/h4ckf0r0day/obscura

# Vérifier
obscura --version
```

Activation ulk : `./install.sh --with-obscura` (ou installé automatiquement en base — voir `priority: required`).

## Commandes Clés

### `obscura fetch` — page unique

```bash
# Page brute (HTML après rendu JS)
obscura fetch https://example.com

# Extraction JS (résultat sur stdout)
obscura fetch https://example.com --eval "document.title"

# Extraction structurée (JSON multi-champs)
obscura fetch https://example.com --eval "JSON.stringify({
  title: document.title,
  h1: [...document.querySelectorAll('h1')].map(h => h.textContent.trim()),
  description: document.querySelector('meta[name=description]')?.content,
  canonical: document.querySelector('link[rel=canonical]')?.href,
  wordCount: document.body.innerText.split(/\s+/).filter(Boolean).length
})"

# Dump du DOM rendu d'un sélecteur (article, .content, etc.)
obscura fetch https://example.com --selector ".article" --dump

# Attendre networkidle puis extraire
obscura fetch https://example.com --wait-until networkidle --timeout 10000 \
  --eval "document.querySelectorAll('a').length"

# Stealth (anti-fingerprinting)
obscura fetch https://example.com --stealth --eval "navigator.webdriver"
```

### `obscura scrape` — multi-URL parallèle

```bash
# urls.txt = une URL par ligne
obscura scrape urls.txt \
  --concurrency 8 \
  --eval "JSON.stringify({ url: location.href, title: document.title, h1: document.querySelector('h1')?.textContent })" \
  --format json > results.json

# CSV pour ingestion tableur
obscura scrape urls.txt --concurrency 4 --eval "document.title" --format csv > titles.csv
```

> Avantage net sur `shot-scraper multi` : workers Rust natifs (`obscura-worker`), pas de fork Python par URL → débit 5-10× supérieur sur des batches > 20 URLs.

### `obscura serve` — serveur CDP

```bash
# Démarrer le serveur CDP (port 9222 par défaut)
obscura serve --port 9222 --stealth --workers 4

# Avec proxy upstream
obscura serve --port 9222 --proxy http://127.0.0.1:8080
```

Un client Puppeteer/Playwright peut alors se connecter via CDP :
```javascript
const browser = await puppeteer.connect({ browserURL: 'http://localhost:9222' });
```

---

## Patterns ulk fréquents

### Audit SEO (titres, descriptions, canonicals)
```bash
obscura fetch "$URL" --eval "JSON.stringify({
  title: document.title,
  description: document.querySelector('meta[name=description]')?.content,
  canonical: document.querySelector('link[rel=canonical]')?.href,
  ogTitle: document.querySelector('meta[property=\"og:title\"]')?.content,
  ogImage: document.querySelector('meta[property=\"og:image\"]')?.content,
  jsonLd: [...document.querySelectorAll('script[type=\"application/ld+json\"]')].map(s => s.textContent)
})" > "docs/audits/seo-$DATE.json"
```

### Audit images sans alt
```bash
obscura fetch "$URL" --eval "JSON.stringify(
  [...document.querySelectorAll('img')]
    .filter(i => !i.alt || i.alt.trim() === '')
    .map(i => ({ src: i.src, parent: i.parentElement?.tagName }))
)"
```

### Liens cassés (extraction + check externe)
```bash
obscura fetch "$URL" --eval "JSON.stringify(
  [...document.querySelectorAll('a[href]')].map(a => a.href)
)" | jq -r '.[]' | sort -u | xargs -P 8 -I {} curl -sI -o /dev/null -w "%{http_code} {}\n" {}
```

### Crawl + extraction (visual-auditor URL list)
```bash
# 1. Extraire les URLs internes depuis sitemap
obscura fetch "$BASE/sitemap.xml" --eval "[...document.querySelectorAll('loc')].map(l => l.textContent).join('\n')" > urls.txt

# 2. Scraper en parallèle
obscura scrape urls.txt --concurrency 8 \
  --eval "JSON.stringify({ url: location.href, title: document.title })" \
  --format json > pages.json
```

---

## Limitations

- **Screenshots** : Obscura sait rendre la page (V8) mais shot-scraper reste la voie canonique pour les fichiers PNG/PDF (workflow + presets viewport éprouvés).
- **Arbre d'accessibilité** : pas d'équivalent à `shot-scraper accessibility` — utiliser shot-scraper.
- **Console / Network monitoring** : pas de capture native. Utiliser `obscura serve` + client CDP pour un contrôle fin, ou Lighthouse pour les Core Web Vitals.
- **Auth interactive** : pas d'équivalent direct à `shot-scraper auth`. Workaround : démarrer `obscura serve --stealth` et piloter via Puppeteer/Playwright.

---

## Règle agents ulk

Tout agent qui faisait `shot-scraper javascript URL "…"`, `shot-scraper multi shots.yml` (sans screenshots) ou avait besoin d'un serveur CDP **doit** :

1. Garder `Bash` dans `tools:`
2. Ajouter `extends: _shared/obscura-protocol.md` (en plus de `shot-scraper-protocol.md` si screenshots conservés)
3. Remplacer :
   - `shot-scraper javascript URL "JS"` → `obscura fetch URL --eval "JS"`
   - `shot-scraper multi shots.yml` (sans screenshots) → `obscura scrape urls.txt --eval "JS"`
4. **Conserver** `shot-scraper` pour : screenshots, PDF, accessibility tree, auth.

Agents directement concernés : **visual-auditor (03)**, **frontend-qa (02)**, **seo-auditor (32)**, **agamotto (17)**.

## Fallback si Obscura absent

Si `obscura` n'est pas dans le `PATH`, l'agent doit tomber sur shot-scraper avec un avertissement explicite :

```bash
if command -v obscura >/dev/null 2>&1; then
  obscura fetch "$URL" --eval "$JS"
else
  echo "⚠️  obscura absent — fallback shot-scraper (4-6× plus lent sur multi-URL)" >&2
  shot-scraper javascript "$URL" "$JS"
fi
```
