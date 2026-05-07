---
name: curl-md-protocol
type: protocol
description: Protocole partagé curl.md — URL → Markdown optimisé pour agents. Premier réflexe pour toute consultation / extraction d'une page web. Remplace WebFetch et defuddle (qui devient fallback).
---

# curl.md Protocol

> Source : https://github.com/wevm/curl.md (MIT, wevm)
> Service public gratuit — `https://curl.md/<URL>` renvoie la page transformée en Markdown propre, optimisé pour LLMs (token-savings 50-90 % vs HTML brut).
> Adopté en base ulk depuis 2026-05-07 (priority `required` dans `framework/tools/cli-registry.json`).

## Principe

**curl.md est le premier réflexe** dès qu'un agent doit consulter, citer, extraire ou indexer le contenu textuel d'une URL. Il **remplace** :

| Outil historique | Nouveau réflexe |
|------------------|-----------------|
| `WebFetch` (URL → HTML rendu côté Claude) | `curl https://curl.md/<URL>` |
| `defuddle parse <url>` (extraction Markdown distante) | `curl.md <URL>` |
| `curl <URL> \| html2text` (parser ad-hoc) | `curl.md <URL>` |

**Coexiste avec** :

- **`shot-scraper`** — visuel (screenshots, PDF, arbre d'accessibilité, auth interactive). curl.md ne capture pas d'image.
- **`obscura`** — JS-rendered scraping, JS eval (`--eval`), multi-URL parallèle, serveur CDP. curl.md exécute le JS côté serveur curl.md mais n'expose pas d'API d'évaluation arbitraire.
- **`defuddle`** — fallback URL→Markdown si curl.md est down + extraction depuis fichier HTML local.

> Règle simple : *curl.md pour consulter / extraire le texte d'une URL ; shot-scraper pour le visuel ; obscura pour le scraping de données structurées.*

## Installation

```bash
# Recommandé (script officiel)
curl -fsSL https://curl.md/install.sh | bash

# Alternatives
npm install -g curl.md
bun add -g curl.md

# Vérifier
curl.md --version
```

Activation ulk : `./install.sh --with-curl-md` (activé par défaut depuis 2026-05-07).

> **Pas d'install obligatoire** : curl.md est aussi utilisable sans CLI via `curl https://curl.md/<URL>` — pratique en CI / hooks Git / cloud routines.

## Usages

### CLI installée

```bash
# 1-shot : URL → Markdown sur stdout
curl.md https://example.com/article

# Vers un fichier
curl.md https://example.com/article > /tmp/article.md

# Pipe vers notesmd-cli (chaînage doc canonique)
curl.md https://example.com/article | \
  notesmd-cli create name="docs/research/example-article" content=-
```

### Sans install (fallback / CI)

```bash
# Préfixage curl.md/<URL>
curl https://curl.md/https://example.com/article

# Stdout direct vers fichier
curl -fsSL https://curl.md/https://example.com/article > /tmp/article.md
```

### Browser

Préfixer une URL dans la barre d'adresse :
```
https://curl.md/https://news.ycombinator.com
```
→ rend la page en Markdown affiché tel quel par le navigateur.

## Patterns ulk fréquents

### Spec / brief depuis un article public
```bash
URL="https://example.com/blog/post"
curl.md "$URL" | notesmd-cli create name="docs/research/$(basename $URL)" content=-
```

### Recherche cumulative (plusieurs sources → 1 note)
```bash
{
  echo "# Sources collectées — $(date +%F)"
  for u in $(cat sources.txt); do
    echo "## $u"
    curl.md "$u"
    echo
  done
} > docs/research/cumul-$(date +%F).md
```

### Audit SEO rapide (titres + sections d'une URL)
```bash
curl.md "https://example.com" | grep -E '^#{1,3} '
```

### Brief reverse depuis un site de référence (Strange / Mathieu)
```bash
curl.md "https://competitor.example.com/pricing" > docs/audits/competitor-pricing.md
```

## Authentification & quotas

- **Gratuit, pas d'API key obligatoire** au lancement (rate limit généreux).
- Connexion sur https://curl.md/login → quotas plus élevés.
- Crédits prépayés disponibles pour skip rate-limit (workflow CI lourd).

> Aucune variable d'environnement n'est requise. Si l'usage devient massif, configurer un token via le mécanisme de la CLI (cf. `curl.md --help`) — protocole à mettre à jour le jour où on l'active.

## Plugin Claude officiel

curl.md publie un plugin Claude Code : https://curl.md/docs/plugins/claude.

```bash
# Installer le plugin (marketplace Claude Code)
/plugin marketplace add wevm/curl.md
```

> Le plugin n'est **pas** bundlé par défaut dans ulk — la CLI suffit pour 100 % des cas d'usage agents. Le plugin expose des MCP tools dédiés ; à activer projet par projet si on veut court-circuiter le shell.

## Règle agents ulk

Tout agent qui faisait **`WebFetch <URL> "<prompt>"`** ou **`defuddle parse <URL> --markdown`** **doit** :

1. Garder `Bash` dans `tools:`
2. Ajouter `extends: _shared/curl-md-protocol.md`
3. Remplacer :
   - `WebFetch <URL>` → `curl.md <URL>` (ou `curl https://curl.md/<URL>` si CLI absente)
   - `defuddle parse <URL> --markdown` → `curl.md <URL>`
4. **Conserver** `defuddle` uniquement pour les **fichiers HTML locaux** (`defuddle parse page.html`) ou en fallback si curl.md est indisponible.
5. **Conserver** `shot-scraper` pour le visuel (screenshots, PDF, a11y, auth).
6. **Conserver** `obscura` pour le scraping JS-rendered, le JS eval, le multi-URL parallèle et le CDP.

Agents directement concernés (consultation / extraction web) : **strange (16)**, **shuri (01)**, **mathieu (61)**, **tony (50)**, **stark (58)**, **agathe (60)**, **jean-claude (63)**, **seo-auditor (32)**, **frontend-qa (02)**, **agamotto (17)**, **2b3 (08)** quand il documente un brief externe, **bruce (25)** lors d'un cadrage initial sur URL publique.

## Fallback si curl.md est down / réseau bloqué

Si `curl.md` retourne une erreur (5xx, timeout, host non joignable), basculer **dans cet ordre** :

```bash
fetch_md() {
  local url="$1"
  if curl -fsSL --max-time 10 "https://curl.md/$url" 2>/dev/null; then
    return 0
  fi
  echo "⚠️  curl.md indisponible — fallback defuddle" >&2
  if command -v defuddle >/dev/null 2>&1; then
    defuddle parse "$url" --markdown && return 0
  fi
  echo "⚠️  defuddle absent — dernier fallback : WebFetch (qualité moindre)" >&2
  return 1   # l'agent utilise WebFetch via son tool
}
```

Le fallback n'est **jamais silencieux** : l'agent loggue `⚠️ curl.md down — fallback X` dans son rapport pour traçabilité.

## Limitations connues

- **Pas de JS arbitraire** — pour exécuter du JS dans la page, utiliser `obscura fetch <URL> --eval "<js>"`.
- **Pas de screenshots / PDF** — utiliser `shot-scraper`.
- **Pas d'auth** — pour les pages derrière login, utiliser `shot-scraper auth` (cookies Playwright) puis curl avec ces cookies, ou un MCP authentifié.
- **Service distant** — la requête transite par les serveurs curl.md ; ne **jamais** y passer une URL contenant un secret en query string. Pour les sites internes / privés, `defuddle` reste obligatoire.

## Sécurité / privacy

- ✅ Sites publics, articles, docs OSS, blog posts → curl.md OK.
- ❌ URLs contenant des tokens (`?key=…&signature=…`), pages d'admin, intranet → **ne pas** passer par curl.md. Utiliser `defuddle` local.
- Ne jamais loguer le résultat de curl.md dans un rapport public si l'URL d'origine est privée — privilégier le résumé.
