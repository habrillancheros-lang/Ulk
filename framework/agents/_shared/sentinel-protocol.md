# Sentinel Protocol — ULK-243

> Orchestrateur de la triade de protection ulk.
> Déclenche Xavier + ED-209 avant push, Picsou + ED-209 avant deploy prod,
> et rappelle Gandalf au seuil de contexte.

---

## Principe

Les 4 agents de protection (Xavier, ED-209, Picsou, Gandalf) vivaient en silos.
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
Xavier    Picsou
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
3. **Verify** (65) — *conditionnel* (W2) : conformité spec↔code des cartes poussées

> **Extension verify (W2)** — le hook ajoute **verify** à la cascade pre-push
> **uniquement si** : (a) le projet est faru (`docs/backlog/` présent) **et** (b) au
> moins une `docs/backlog/**/CARD.md` fait partie de ce qui est poussé (range `@{u}..HEAD`
> ou staged). Sinon → verify n'est pas requis (skip silencieux) : pas de gate spec sur un
> push de doc/config. En `mode: gate`, verify doit alors émettre une preuve `pass`
> (exit 0 = zéro CRITICAL) ; un finding CRITICAL (exit 1 → `fail`) bloque le push. En
> `log`/`remind`, verify est seulement listé (informe, ne bloque pas au-delà du flag).
> La détection git échoue **fail-open** (verify non requis) — le gate xavier+ed209 tient.

### pre-deploy (Picsou → ED-209)

Déclenché sur :
- `vercel` (toute invocation) · `vercel deploy` · `npx vercel`
- `fly deploy` · `railway up` · `render deploy`
- `gh workflow run` (CI/CD manuel)

**Cascade** :
1. **Picsou** `audit` — vérifier coûts, drift de ressources, killswitch éventuels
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
    1. xavier
    2. ed209 mode=quick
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
| `remind` | Bloque avec les instructions ; le flag `.ulk/sentinel-cleared` suffit à déverrouiller (défaut) |
| `gate` | Bloque ; le flag **ne suffit pas** — exige une **preuve fraîche** (`result: pass`) dans `sentinel-log.jsonl` pour **chaque** agent de la cascade |

En `remind`, le flag `.ulk/sentinel-cleared` (créé par `touch`) débloque : simple,
mais falsifiable (le même agent qui devait lancer les checks peut créer le flag sans
les lancer). En `gate`, le flag est **ignoré** — seule une preuve de travail émise par
chaque agent de la cascade autorise le passage. C'est le mode *tamper-evident*.

### Contrat machine-lisible (W3)

Ce bloc est la **source de vérité** des modes exposés, vérifiée contre le code par
`framework/tests/hooks-conformance.test.mjs` : tout mode listé ici doit avoir une branche
de décision dans le hook, et tout mode branché dans le hook doit être listé ici. Il aurait
attrapé la divergence `mode: gate` documenté-mais-absent (pré-W1). Tenir la table ci-dessus
et ce bloc synchronisés.

<!-- ulk:hook-contract
hook: framework/tools/hooks/sentinel.sh
modes: log, remind, gate, off
-->

---

## Lignes de preuve (mode `gate`)

En `gate`, chaque agent de la cascade **écrit une ligne de preuve** dans
`sentinel-log.jsonl` en fin de run. Le hook exige, pour laisser passer, une preuve
`result: pass` **par agent** de la cascade, **fraîche** (`ts` dans la fenêtre
`cleared_ttl_seconds`, défaut 1800 s).

**Schéma de la ligne de preuve :**

```json
{ "ts": "2026-07-04T18:00:00Z", "agent": "ed209", "result": "pass", "trigger": "pre-push" }
```

| Champ | Requis | Valeur |
|-------|--------|--------|
| `ts` | ✅ | horodatage UTC `%Y-%m-%dT%H:%M:%SZ` (sans fraction de seconde) |
| `agent` | ✅ | `xavier` · `ed209` · `picsou` (nom de l'agent de la cascade) |
| `result` | ✅ | `pass` (autorise) · `fail` (n'autorise pas — bloque) |
| `trigger` | recommandé | `pre-push` · `pre-deploy` (contexte, non vérifié par le hook) |

**Écriture (fin de run de l'agent), append-only :**

```bash
printf '%s\n' "$(python3 -c 'import json,time; print(json.dumps({
  "ts": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
  "agent": "ed209", "result": "pass", "trigger": "pre-push"}))')" \
  >> .ulk-reports/sentinel-log.jsonl
```

> **Cascade complète requise** : `pre-push` exige `xavier`+`ed209`, `pre-deploy`
> exige `picsou`+`ed209`. Une preuve manquante ou périmée → le hook nomme le check
> absent et bloque. Un `result: fail` ne débloque jamais.
>
> **Fraîcheur bornée des deux côtés** : une preuve compte si `0 ≤ (now − ts) < ttl`.
> La borne basse neutralise un `ts` dans le futur (forgé ou horloge en avance) qui
> resterait « frais » indéfiniment.
>
> **Isolation de cascade** : le hook exige que le champ `trigger` de la preuve
> corresponde au contexte courant. Une preuve `ed209 pre-deploy` ne satisfait **pas**
> un `pre-push` — chaque check doit avoir tourné dans son contexte.
>
> **Fail-closed sur log illisible** : un `sentinel-log.jsonl` corrompu (non décodable)
> ⇒ aucune preuve prouvable ⇒ **bloque** (le gate ne s'ouvre pas sur un log abîmé).
> Seul un crash du code du hook lui-même déclenche le fail-safe `exit 0` — « pas de
> preuve » et « bug du hook » ne sont jamais confondus.
>
> **Tamper-evident, pas tamper-proof** : rien n'empêche techniquement un `echo` d'une
> fausse preuve, mais la triche devient une ligne explicite et auditable dans le log —
> l'objectif du principe #2 de l'epic anti-entropie (rendre la divergence *coûteuse et
> visible*, pas impossible).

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
Task → picsou audit → ED-209 mode=quick → puis continuer
```

Extrait Bruce (Phase 6) :

```
Avant de pousser :
1. Lancer la cascade Sentinel : xavier puis ed209 mode=quick
2. Ensuite : touch .ulk/sentinel-cleared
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
| Picsou (56) | Audit coûts avant deploy prod |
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
