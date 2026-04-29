# Refusal Scope Protocol — ULK-241

> Mécanisme de déclaration explicite du périmètre interdit pour chaque agent.
> Enforcement via PreToolUse hook opt-in (`--with-refusal-scope`).

---

## Principe

Un agent qui ne peut pas nuire par accident est plus sûr qu'un agent qui "fait attention".
Le champ `refuses:` transforme les intentions implicites ("Stark ne devrait pas écrire de business logic")
en contrats explicites vérifiés à l'exécution.

---

## Frontmatter — Champ `refuses:`

```yaml
refuses:                          # Liste de patterns outil:cible
  - "bash:git push --force*"      # Interdit les force-push
  - "edit:.env*"                  # Interdit d'éditer les .env
  - "write:.env*"                 # Interdit de créer des .env
  - "bash:rm -rf*"                # Interdit les rm récursifs
  - "edit:*"                      # Interdit toute édition (agent read-only)

refuses_mode: log | warn | strict  # Défaut global : voir .ulk/config.json
                                   # Surcharge locale par agent si nécessaire
```

### Syntaxe d'un pattern

```
<outil>:<glob>

Outils reconnus :
  edit      → Edit tool (modification de fichier existant)
  write     → Write tool (création/réécriture de fichier)
  bash      → Bash tool (toute commande shell)
  multiedit → MultiEdit tool

Glob :
  Standard Unix glob — * (tout sauf /), ** (tout y compris /), ? (un caractère)
  Appliqué sur :
    - edit/write    → chemin du fichier cible (file_path)
    - bash          → la commande complète (command string)

Exemples :
  "edit:.env*"           → bloque Edit sur .env, .env.local, .env.production
  "write:src/**/*.test*" → bloque Write sur tout fichier test dans src/
  "bash:rm*"             → bloque toute commande débutant par rm
  "bash:git push*"       → bloque git push (toutes variantes)
  "edit:*"               → agent read-only complet (aucune édition)
```

---

## Mode d'enforcement (`refuses_mode:`)

Trois niveaux, configurables globalement ou par agent :

| Mode | Comportement | Quand l'utiliser |
|------|-------------|------------------|
| `log` | Laisse passer, enregistre dans `.ulk-reports/refusal-log.jsonl` | **Déploiement initial** — observer les patterns sans bloquer |
| `warn` | Bloque + affiche warning + propose override `[BYPASS: raison]` | **Rodage** — valider les patterns pendant 1-2 semaines |
| `strict` | Bloque sans appel, log dans refusal-log | **Production** — défaut cible |

### Config globale (`.ulk/config.json`)

```json
{
  "refusal_scope": {
    "mode": "log",
    "bypass_env": "ULK_REFUSAL_BYPASS",
    "log_file": ".ulk-reports/refusal-log.jsonl"
  }
}
```

---

## Mécanismes d'override (par ordre de priorité)

### 1. Override session (env var)
```bash
ULK_REFUSAL_BYPASS=1 claude
```
Désactive tous les refusals pour la session courante. Chaque bypass est loggé dans refusal-log avec `reason: env_bypass`.

### 2. Override one-shot (annotation dans le prompt)
```
[BYPASS: migration urgente - .env staging uniquement] edit .env.staging
```
L'annotation est détectée par le hook, l'action passe, la raison est consignée.

### 3. Override permanent par agent (frontmatter)
```yaml
refuses_mode: off    # Désactive l'enforcement pour cet agent
```
Réservé aux agents de migration/bootstrap qui ont légitimement besoin d'écrire partout.

---

## Performance

Le hook PreToolUse est conçu pour être négligeable :

| Étape | Coût |
|-------|------|
| Cache hit (même agent, même session) | < 1 ms |
| Cache miss (première invocation de l'agent) | < 20 ms (lecture + parse frontmatter) |
| Agent sans `refuses:` | 0 ms (early exit immédiat) |

**Implémentation** : cache dans `$TMPDIR/ulk-refusal-<PID>-<agent_name>.json`, invalidé
à chaque modification du fichier agent (mtime check).

---

## Format du log (`.ulk-reports/refusal-log.jsonl`)

```jsonl
{"ts":"2026-04-29T14:32:00Z","agent":"vision","tool":"Bash","command":"rm -rf dist/","pattern":"bash:rm*","mode":"strict","action":"blocked"}
{"ts":"2026-04-29T14:33:10Z","agent":"stark","tool":"Edit","file":".env.local","pattern":"edit:.env*","mode":"warn","action":"bypassed","reason":"env_bypass"}
```

Lecture : `./framework/tools/refusal-report.sh [--agent X] [--since YYYY-MM-DD] [--blocked] [--bypassed]`

---

## Catalogue de patterns par catégorie d'agent

### Agents read-only stricts (audit/review)
```yaml
refuses:
  - "edit:*"
  - "write:*"
  - "bash:git commit*"
  - "bash:git push*"
```
Agents concernés : `astride`, `agathe`, `frodo`, `alex`, `vision mode=audit`, `sargeras mode=audit`

### Agents core (orchestrateurs)
```yaml
refuses:
  - "bash:git push --force*"
  - "edit:.env*"
  - "write:.env*"
  - "bash:rm -rf*"
```
Agents concernés : `bruce`, `blackemperor`, `tony`, `shuri`

### Agents sécurité (ED-209, Killbill)
```yaml
refuses:
  - "bash:git push --force*"   # Jamais de force-push depuis un audit sécu
  - "write:framework/**"       # Ne modifient pas le framework lui-même
```

### Agents build/deploy
```yaml
refuses:
  - "bash:rm -rf /*"           # rm récursif depuis la racine
  - "edit:*.lock"              # Jamais les lockfiles
```

---

## Intégration avec ULK-242 (permissions:)

`refuses:` et `permissions:` sont complémentaires :

| Mécanisme | Déclare | Enforce |
|-----------|---------|---------|
| `refuses:` | Ce que l'agent **ne fait jamais** | Bloque les actions interdites |
| `permissions:` | Ce que l'agent **peut faire** | Bloque les actions hors scope autorisé |

Un agent peut avoir les deux. `refuses:` est évalué **avant** `permissions:`.

---

## Agents concernés — Lot A (déploiement initial)

10 agents critiques à traiter en premier :

| Agent | Fichier | Refusals prioritaires |
|-------|---------|----------------------|
| godspeed (00) | `agents/00-godspeed.md` | `edit:*`, `write:*` (diagnostic pur) |
| shuri (01) | `agents/01-shuri.md` | `bash:git push*`, `edit:.env*` |
| vision (05) | `agents/05-vision.md` | `bash:rm -rf*`, `bash:git push*` |
| ed209 (52) | `agents/audit/52-ed209.md` | `bash:git push*`, `write:framework/**` |
| killbill (56) | `agents/session/56-killbill.md` | `bash:rm -rf*`, `bash:git push --force*` |
| tony (50) | `agents/50-tony.md` | `bash:git push*`, `edit:.env*` |
| sargeras (45) | `agents/audit/45-sargeras.md` | `edit:*`, `write:*` |
| frodo (62) | `agents/audit/62-frodo.md` | `edit:*`, `write:*` |
| agathe (60) | `agents/60-agathe.md` | `edit:*`, `write:*` |
| stark (58) | `agents/58-stark.md` | `bash:git push*`, `edit:src/**/*.ts` |

---

## Mise à jour `agents-authoring.md`

Ajouter dans la section **Champs optionnels** :

```yaml
refuses:                          # Patterns interdits (ULK-241)
  - "bash:git push --force*"
  - "edit:.env*"
refuses_mode: log | warn | strict # Défaut : hérité de .ulk/config.json
```

Et dans la section **Convention `extends:`** :
- `refusal-scope-protocol.md` → agents avec `refuses:` déclarés
