---
title: "ulk dashboard — Détection mises à jour (ulk + CLIs + skills)"
type: feature
status: done
completed: 2026-05-23
priority: critical
assigned: izo
created: 2026-05-23
edited: 2026-06-04
parent: "[[2026-05-23-SPEC-ulk-dashboard-companion-v1]]"
description: Détection et affichage des mises à jour disponibles pour ulk lui-même, les CLIs installées et les skills — avec cache TTL 1h et mode async non-bloquant.
---

# ulk dashboard — Détection mises à jour

## Contexte

Le dashboard montre l'état installé mais ne sait pas si cet état est à jour. Un utilisateur peut tourner avec une version d'ulk vieille de 3 semaines sans le savoir. Idem pour `rtk`, `notesmd-cli`, `shot-scraper`, etc.

---

## Périmètre

### Quoi checker

| Cible | Méthode | Source de vérité |
|-------|---------|-----------------|
| **ulk CLI** | `git fetch --tags` dans le repo ulk + compare tag actuel vs latest tag | `git describe --tags --abbrev=0` vs `git ls-remote --tags` latest |
| **CLIs required/recommended** | GitHub Releases API (`api.github.com/repos/<owner>/<repo>/releases/latest`) pour les outils avec un repo connu | Mapping `cmd → repo` dans `cli-registry.json` (champ `github` à ajouter) |
| **Skills externes** | `git fetch` dans le chemin de la skill si clonée, sinon `npm info <pkg> version` | `framework/skills-sources.json` (champ `source`) |

### Ce qu'on n'essaie PAS de versionner

- Skills bundlées dans `framework/community-skills/` : elles suivent ulk, pas de check séparé
- MCPs : versions gérées par le serveur MCP, hors périmètre

---

## Architecture

### Cache

Fichier `~/.ulk-reports/update-cache.json` :

```json
{
  "checked_at": "2026-05-23T14:30:00Z",
  "ttl_seconds": 3600,
  "ulk": { "current": "v6.2.1", "latest": "v6.3.0", "has_update": true },
  "clis": {
    "rtk": { "current": "0.4.2", "latest": "0.4.2", "has_update": false, "checked_at": "..." },
    "gh": { "current": "2.49.0", "latest": "2.50.0", "has_update": true, "checked_at": "..." }
  },
  "skills": {
    "ux-writing": { "current_sha": "abc123", "latest_sha": "def456", "has_update": true }
  }
}
```

TTL : 1h par entrée (pas global). Si une entrée est périmée, on la re-check de façon async.

### Flow au démarrage du dashboard

```
New() → Init() → loadSnapshot()
                    → loadUpdateCache()    ← synchrone, lit fichier cache
                    → scheduleUpdateCheck() ← async goroutine, tea.Cmd
                         → pour chaque entrée périmée : fetch latest version
                         → écrire cache
                         → envoyer UpdatesMsg au modèle BubbleTea
```

**Principe clé** : le dashboard ne bloque PAS au démarrage sur les checks réseau. Il affiche le cache si disponible, puis met à jour quand les checks reviennent.

### Modèle de données

```go
type updateStatus struct {
    HasUpdate  bool
    Current    string
    Latest     string
    CheckedAt  time.Time
    Err        string  // erreur réseau / parse
}

// Ajout au Snapshot existant
type Snapshot struct {
    // ... existant ...
    UlkUpdate    *updateStatus
    CLIUpdates   map[string]*updateStatus  // clé = cmd (ex: "rtk")
    SkillUpdates map[string]*updateStatus  // clé = slug
}

// Message BubbleTea émis par le check async
type updatesCheckedMsg struct {
    ulk    *updateStatus
    clis   map[string]*updateStatus
    skills map[string]*updateStatus
}
```

---

## UX — Affichage

### Overview tab — badge ulk

Si `snap.UlkUpdate.HasUpdate` :

```
  Agents  91       Skills  23       Commands  95       Version  v6.2.1 ↑ v6.3.0
                                                                 [update available]
```

Badge en `cPeach` (#fab387), clignotement discret (`blink` Lipgloss animé — opt-in, pas si `NO_COLOR`).

Touche `u` depuis l'Overview → lance `git pull` (confirmation dialog d'abord).

### CLIs tab — indicateur par ligne

```
  ✓  gh           2.49.0  ↑ 2.50.0   required
  ✓  rtk          0.4.2              required
  ✗  notesmd-cli  not found          required
```

Symbole `↑` en `cPeach` si update dispo. Touche `u` sur la ligne sélectionnée → mise à jour (si la CLI supporte `<cmd> upgrade` ou via brew).

### Skills tab — indicateur

```
  ✓  ux-writing              ↑ update available
  ✓  figma-use
  ✓  swift-swiftui-pro
```

Touche `u` sur la ligne → `ulk skills update --skill <slug>` (si disponible).

---

## GitHub API — mapping CLI → repo

Champ `github` à ajouter dans `framework/tools/cli-registry.json` :

```json
{
  "cmd": "rtk",
  "github": "rtk-ai/rtk",
  "version_cmd": "--version"
}
```

Check : `curl -s "https://api.github.com/repos/rtk-ai/rtk/releases/latest" | jq -r '.tag_name'`

Rate limit : 60 req/h sans auth — avec le cache 1h et ~10 CLIs, on consomme max 10 req/check → safe.

---

## Flags CLI

```bash
ulk dashboard --no-update-check    # skip checks réseau (utile en CI / offline)
ulk dashboard --force-update-check # ignore cache TTL, force re-check
```

---

## Critères de done

- [ ] `updateStatus` struct dans le data model
- [ ] Cache `~/.ulk-reports/update-cache.json` lecture + écriture
- [ ] Check ulk async (git tags) avec TTL 1h
- [ ] Check 5 CLIs required via GitHub API (gh, rtk, notesmd-cli, pandoc, shot-scraper)
- [ ] Champ `github` ajouté à `cli-registry.json` pour ces 5 CLIs
- [ ] Badge `↑` dans Overview si ulk update dispo
- [ ] Colonne `↑` dans onglet CLIs
- [ ] Flag `--no-update-check`
- [ ] Tests : cache TTL, parse GitHub API response, fallback si réseau KO

## Changelog

- 2026-05-23 · mathieu (61) · création
