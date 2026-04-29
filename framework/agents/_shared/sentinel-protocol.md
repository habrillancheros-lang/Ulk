# Sentinel Protocol — ULK-243

> Orchestrateur de la triade de protection ulk.
> Déclenche Xavier + ED-209 avant push, Killbill + ED-209 avant deploy prod,
> et rappelle Gandalf au seuil de contexte.

---

## Principe

Les 4 agents de protection (Xavier, ED-209, Killbill, Gandalf) vivaient en silos.
Sentinel est la colle : il définit **quand** déclencher **qui**, et dans **quel ordre**.

```
Action sensible détectée
        │
        ▼
 Hook sentinel.sh  ──→  classifier (pre-push | pre-deploy | context)
        │
   ┌────┴────┐
   │         │
pre-push  pre-deploy
   │         │
Xavier    Killbill
   │         │
ED-209    ED-209
   │         │
   └────┬────┘
        │
    cleared? ──yes──→ laisser passer (log)
        │ no
        ▼
   mode: log   → log + passer
   mode: remind → bloquer + instructions
   mode: gate   → bloquer + preuves requises
```

---

## Triggers

### pre-push (Xavier → ED-209)

Déclenché sur toute commande Bash contenant :
- `git push` (toute forme)
- `gh pr create` · `gh pr merge`

**Cascade** :
1. **Xavier** `check` — valider projet + comptes (bon git remote, bon email, bon scope)
2. **ED-209** `mode=quick` — scan de sécurité rapide (< 5 min, axes 1-3 : secrets, injection, auth)

### pre-deploy (Killbill → ED-209)

Déclenché sur :
- `vercel` (toute invocation) · `vercel deploy` · `npx vercel`
- `fly deploy` · `railway up` · `render deploy`
- `gh workflow run` (CI/CD manuel)

**Cascade** :
1. **Killbill** `audit` — vérifier coûts, drift de ressources, killswitch éventuels
2. **ED-209** `mode=quick` — contrôle sécurité pré-mise en production

### context-50% (Gandalf)

Déclenché quand le contexte de session dépasse ~50%.
Implémenté par les **orchestrateurs** (Bruce, Blackemperor) et en documentaire par les agents session.

> Le hook `sentinel.sh` ne peut pas lire le % de contexte nativement — cette règle est appliquée par les agents via `_shared/context-hygiene-protocol.md`.

---

## Mécanisme de déverrouillage (Cleared Flag)

Le hook bloque l'action et explique les étapes. Une fois les checks effectués, l'utilisateur crée un flag de clearance :

```bash
touch .ulk/sentinel-cleared
```

Ce flag est valide **30 minutes** (time-based). Après 30 min, les checks sont à refaire.
Le flag est gitignored (`.ulk/` exclu par `.gitignore`).

### Flux utilisateur

```
$ git push origin main
🛡️  Sentinel [pre-push] — vérifications requises :
    1. /ulk:xavier check
    2. /ulk:ed209 mode=quick
    Ensuite : touch .ulk/sentinel-cleared
    (valide 30 min)

→ l'utilisateur lance xavier + ed209
→ touch .ulk/sentinel-cleared
$ git push origin main   # → passe
```

---

## Modes

Configuré dans `.ulk/config.json` sous la clé `sentinel` :

```json
{
  "sentinel": {
    "mode": "remind",
    "cleared_ttl_seconds": 1800,
    "log_file": ".ulk-reports/sentinel-log.jsonl"
  }
}
```

| Mode | Comportement |
|------|-------------|
| `log` | Log l'événement, laisse passer sans interrompre |
| `remind` | Bloque avec les instructions (défaut) |
| `gate` | Bloque ; le flag seul ne suffit pas — exige une entrée dans `sentinel-log.jsonl` prouvant que les checks ont tourné |

---

## Override

- `SENTINEL_BYPASS=1` env var → bypass session complet (logged)
- `[BYPASS: raison]` en préfixe de la commande → one-shot (logged)
- `sentinel_mode: off` dans `.ulk/config.json` → désactive entièrement

---

## Invocation Manuelle (orchestrateurs)

Bruce et Blackemperor déclenchent la cascade manuellement via Task :

```
# Cascade pre-push
Task → xavier check → ED-209 mode=quick → puis continuer

# Cascade pre-deploy
Task → killbill audit → ED-209 mode=quick → puis continuer
```

Extrait Bruce (Phase 6) :

```
Avant de pousser :
1. Lancer la cascade Sentinel : /ulk:sentinel pre-push
   (Xavier check + ED-209 quick scan)
2. Ou manuellement : xavier puis ed209
```

---

## Log Format

Chaque trigger est journalisé dans `.ulk-reports/sentinel-log.jsonl` :

```json
{
  "ts": "2026-04-29T18:00:00Z",
  "trigger": "pre-push",
  "command": "git push origin main",
  "mode": "remind",
  "action": "blocked",
  "cleared": false,
  "cascade": ["xavier", "ed209"]
}
```

---

## Installation

```bash
./install.sh --with-sentinel
```

Active le hook `~/.claude/hooks/sentinel.sh` (PreToolUse) via `~/.claude/settings.json`.
Sème `.ulk/config.json` avec la clé `sentinel` si absente.

---

## Agents concernés

| Agent | Rôle dans Sentinel |
|-------|--------------------|
| Xavier (57) | Check contexte/comptes avant push |
| ED-209 (52) | Audit sécurité rapide avant push/deploy |
| Killbill (56) | Audit coûts avant deploy prod |
| Gandalf (34) | Health check contexte à 50% (déclenché par orchestrateurs) |

---

## Relation avec ULK-241/242

Sentinel est le **3e pilier** de la triade de gouvernance :

| ULK | Mécanisme | Quand |
|-----|----------|-------|
| 241 | `refuses:` blocklist | Outil interdit → bloquer |
| 242 | `permissions:` allowlist | Fichier hors périmètre → bloquer |
| 243 | Sentinel cascade | Action sensible (push/deploy) → vérifier |

Les trois partagent le même hook PreToolUse (`refusal-scope.sh` + `sentinel.sh`),
le même log directory (`.ulk-reports/`), et les mêmes mécanismes d'override.
