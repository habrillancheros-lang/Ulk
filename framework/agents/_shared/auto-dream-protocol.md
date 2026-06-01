# Auto Dream Protocol — Memory Consolidation Cycle

> Cycle de **consolidation mémoire** inspiré du sommeil REM humain.
> Étape 4 de la boucle mémoire ulk : `capture` → `distribute` → `surface` → **`dream`**.
> Source : Anthropic *Auto Dream* (Claude Code v2.1.83+) · base académique « Sleep-time Compute » (UC Berkeley).
>
> Lu par : `47-lovecraft`, `00-godspeed`, `34-gandalf`, `08-2b3`, `framework/tools/hooks/auto-dream.sh`.

---

## 1. Pourquoi

Le vault `docs/_memory/` accumule au fil des sessions :
- **du bruit** — détails de session qui n'ont jamais resservi
- **des contradictions** — un pattern adopté il y a 2 mois, abandonné depuis sans archivage
- **des doublons** — similarité > 0.85 que `curate` a signalés mais que personne n'a fusionnés
- **des horodatages relatifs périmés** — « il y a 3 jours » dans une entrée vieille de 4 mois
- **des index pourris** — `00-MOC.md` qui ne reflète plus la structure réelle

Sans nettoyage, ces incohérences finissent par **perturber le modèle** : Claude lit du contenu désuet ou contradictoire et prend des décisions sur cette base.

**`capture` écrit. `dream` nettoie.** Les deux étapes sont complémentaires.

---

## 2. Position dans la boucle

```
Session active
   │
   ├── Claude écrit → MEMORY.md
   │
   └── Fin de session
              │
              ▼
       lovecraft memory capture        ← écriture (étape 1)
              │
              ▼
       lovecraft memory distribute     ← projection vers docs/_memory/VAULT-DIGEST.md (étape 2)
              │
              ▼
       Session suivante
              │
              ├── godspeed Phase 1.5
              │     └── lovecraft memory surface  ← lecture (étape 3)
              │
              └── (en arrière-plan, conditions remplies)
                          │
                          ▼
                  lovecraft memory dream  ← consolidation (étape 4)
                          │
                          └── nettoie, fusionne, normalise, rebâtit l'index
```

`dream` ne crée jamais de nouvelles entrées. Il **transforme l'existant** : merge, archive, normalise, réécrit l'index.

---

## 3. Conditions de déclenchement

Par défaut (alignées sur la spec Anthropic) :

| Condition | Valeur défaut | Variable d'env |
|-----------|---------------|----------------|
| Temps écoulé depuis le dernier dream | ≥ 24 h | `AUTO_DREAM_MIN_HOURS` |
| Sessions écoulées depuis le dernier dream | ≥ 5 | `AUTO_DREAM_MIN_SESSIONS` |

**Les deux conditions doivent être vraies.** Si l'une manque → skip silencieux.

Override manuel : `lovecraft memory dream --force` ignore les conditions (utile pour tester ou forcer un nettoyage avant un audit).

Le compteur de sessions est incrémenté par le hook `SessionStart` (voir §6). Il est remis à zéro à la fin de chaque cycle dream.

---

## 4. Garde-fous (non négociables)

### 4.1 Sandbox d'écriture

Pendant un cycle dream, l'agent ne peut écrire **que dans** :

- `docs/_memory/**` — vault de mémoire (cible principale)
- `docs/_memory/00-MOC.md` — index reconstruit
- `docs/_memory/archive/**` — entrées obsolètes déplacées
- `.claude/memory-archive/**` — archives MEMORY.md historiques (purge éventuelle)
- `.ulk-reports/auto-dream-<ts>.json` — rapport de cycle
- `~/.claude/skills/auto-*/SKILL.md` — skills auto-générées (Phase D3.5, opt-in uniquement)
- `~/.claude/skills/_pending/*/SKILL.md` — mode review opt-in (Phase D3.5)
- `.ulk-reports/auto-dream-skills-<ts>.json` — rapport promotions skills (Phase D3.5)

**Interdit** : code source, configuration, tests, `CLAUDE.md`, specs, fichiers projet hors `docs/_memory/`. Le bloc `<!-- vault:begin -->` vit désormais dans `docs/_memory/VAULT-DIGEST.md` (donc déjà dans la sandbox autorisée).

L'enforcement est triple :
1. **Frontmatter `permissions: scoped-write` + `permissions_scope:`** sur l'invocation lovecraft mode=dream
2. **Pré-flight script** dans `framework/tools/hooks/auto-dream.sh` qui vérifie la liste avant de lancer Claude
3. **Post-flight diff** : si le cycle a touché un fichier hors scope, le rapport flagge `🚨 SCOPE VIOLATION` et un revert manuel est suggéré

### 4.2 Lock file (concurrence multi-instances)

`.claude/state/auto-dream.lock` créé via `flock -n` avant tout cycle. Si déjà détenu par une autre instance Claude Code ouverte sur le même projet → exit 0 silencieux.

Mécanisme : `flock` Linux/macOS · fallback `mkdir` atomique si `flock` indisponible. PID + timestamp écrits dans le fichier pour debug. Lock libéré explicitement à la fin OU expiré après 30 minutes (TTL mort).

### 4.3 Exécution non-bloquante

Le hook `SessionStart` ne lance jamais le cycle synchronous. Il fork un processus en arrière-plan (`& disown`) et rend la main immédiatement. La session courante n'est jamais ralentie. Si le cycle plante, la session continue normalement.

### 4.4 Aucune création d'entrée

`dream` est strictement transformatif. Il ne fabrique pas de nouvelle leçon, pattern, mistake. Il ne déduit rien à partir de la transcription de session courante (c'est le rôle de `capture`).

---

## 5. Pipeline du cycle

### Phase D1 — Scan
```bash
find docs/_memory/ -name "*.md" -not -path "*/archive/*"
```
Pour chaque fichier : parser frontmatter (`title`, `category`, `date`, `tags`, `severity`, `status`).

### Phase D2 — Détection des incohérences

| Type | Détection | Action |
|------|-----------|--------|
| **Doublon** | similarité titre normalisé ≥ 0.85 dans la même catégorie | merge (ajoute contenu en bas, garde le plus ancien comme canonique, archive l'autre) |
| **Contradiction** | deux entrées même catégorie/sujet avec verdict opposé (`use X` vs `avoid X`) | flag dans rapport, pas de merge auto, status `contradicts: <slug>` ajouté aux deux |
| **Obsolète** | `date > 90 j` ET `severity != critical` ET pas référencée par VAULT-DIGEST.md depuis 30 j | `status: archived` + déplace vers `docs/_memory/archive/` |
| **Horodatage relatif** | regex `\b(hier|il y a \d+ (jour|semaine|mois)|recently|last week)\b` | remplace par date absolue calculée depuis `frontmatter.date` |
| **Wikilink mort** | `[[...]]` pointant vers fichier inexistant | flag dans rapport (pas de fix auto) |

### Phase D3 — Promotion

Si un `pattern` a été référencé ≥ 3 fois dans `VAULT-DIGEST.md` distribute sur une fenêtre de 60 jours → promotion en `rule` avec `enforcement: advisory`.

### Phase D3.5 — Auto-skill generation (opt-in)

> Activé uniquement si `auto_skill_enabled: true` dans `.claude/state/auto-dream.json` (réglé par `--with-auto-skill-review` ou manuellement).
> **Désactivé automatiquement** si vault < 20 entrées (vault trop petit pour détecter des patterns fiables).

```bash
node framework/tools/auto-skill-detect.cjs --vault docs/_memory --json
```

Si des candidats sont retournés (`candidates.length > 0`) :

Pour chaque candidat avec `confidence ≥ 0.75` :

```bash
framework/tools/auto-skill-generate.sh \
  --slug  <candidat.slug>        \
  --keywords <candidat.keywords> \
  --entries  <candidat.entries>  \
  --confidence <candidat.confidence> \
  [--pending]   # si mode review opt-in
```

**Sandbox étendue** pour cette phase uniquement :
- `~/.claude/skills/auto-*/SKILL.md`
- `~/.claude/skills/_pending/*/SKILL.md` (mode review)
- `.ulk-reports/auto-dream-skills-<ts>.json`

Toute écriture hors sandbox → `🚨 SCOPE VIOLATION` + abandon promotion + log.

**Plafond** : `auto_skill_max_promotions_per_cycle` (défaut 5). Au-delà → skip les candidats suivants, log.

Rapport intermédiaire `.ulk-reports/auto-dream-skills-<ts>.json` :
```json
{
  "cycle_id": "...",
  "promotions": [{"slug":"auto-<x>","confidence":0.87,"skill_path":"...","tokens_consumed":412}],
  "rejected": [{"slug":"auto-<y>","reason":"below_confidence_threshold","confidence":0.62}],
  "scope_violations": []
}
```

### Phase D4 — Reconstruction de l'index

Régénère `docs/_memory/00-MOC.md` :
- Liste catégorisée par `category`
- Top 10 entrées par `severity: critical` puis recency
- Compteurs par catégorie
- Date de dernière consolidation

### Phase D5 — Rapport

Écrit `.ulk-reports/auto-dream-<YYYY-MM-DD-HHmm>.json` :

```json
{
  "ts": "2026-05-07T03:14:00Z",
  "duration_ms": 1842,
  "trigger": "auto" | "manual" | "force",
  "scanned": 47,
  "merged": 3,
  "archived": 5,
  "promoted": 1,
  "contradictions_flagged": 2,
  "wikilinks_dead": 4,
  "timestamps_normalized": 12,
  "moc_rebuilt": true,
  "scope_violations": [],
  "files_touched": ["docs/_memory/00-MOC.md", "docs/_memory/03-lessons/...", "..."]
}
```

### Phase D6 — Mise à jour state

Écrit `.claude/state/auto-dream.json` :
```json
{
  "last_run_at": "2026-05-07T03:14:00Z",
  "sessions_since_last_dream": 0,
  "total_dreams": 7,
  "first_session_at": "2026-04-12T08:30:00Z"
}
```

---

## 6. Hook `SessionStart`

Installé via `./install.sh --with-auto-dream`. Recette dans `.claude/hooks-examples/auto-dream.json` (l'utilisateur merge manuellement dans `~/.claude/settings.json` — pas de modification automatique des settings).

Le hook lance `framework/tools/hooks/auto-dream.sh tick` qui :

1. Incrémente `sessions_since_last_dream` dans `.claude/state/auto-dream.json`
2. Vérifie les conditions (24 h + 5 sessions)
3. Si remplies → fork en arrière-plan : `claude --headless --no-interactive 'lovecraft memory dream' &`
4. Sinon → exit 0 silencieux

Le coût hook côté tokens : **0** (le check est pur shell, sans LLM).

---

## 7. Invocation manuelle

Sans hook, l'utilisateur peut déclencher un cycle :

```bash
# Via Claude Code
"consolidate my memory files"          # alias naturel
"lovecraft memory dream"               # commande directe
"lovecraft memory dream --force"       # ignore les conditions
"lovecraft memory dream --dry-run"     # simulation, n'écrit rien
```

Sans la commande `/dream` officielle d'Anthropic (statut feature flag), c'est l'invocation textuelle qui pilote le cycle dans ulk.

---

## 8. Intégration agents

| Agent | Phase | Action |
|-------|-------|--------|
| `47-lovecraft` | mode `dream` | Pipeline D1-D6 ci-dessus |
| `00-godspeed` | Phase 1.5 (surface) | Si `last_run_at` > 7 jours → flag « vault non consolidé » dans le diagnostic |
| `34-gandalf` | Phase 5 (vault health) | Lit `.claude/state/auto-dream.json` ; alerte si conditions remplies depuis > 48 h sans cycle (= hook désactivé ou cassé) |
| `08-2b3` | Phase 5.7 | Inchangé. Capture seule. Le checkpoint ne déclenche pas dream (séparation des responsabilités). |

---

## 9. Différence avec `curate`

`curate` et `dream` partagent une partie de leur logique mais diffèrent sur trois axes :

| Axe | `curate` | `dream` |
|-----|----------|---------|
| **Déclenchement** | Manuel uniquement | Automatique (hook) ou manuel |
| **Périmètre** | Scoring + détection doublons → liste pour humain | Pipeline complet, exécute les corrections (merge, normalise, rebuild MOC) |
| **Granularité** | Une catégorie à la fois (`--threshold-days N`) | Vault entier en un cycle |
| **Output** | Rapport humain (review nécessaire) | Vault corrigé + rapport machine (`.ulk-reports/auto-dream-*.json`) |

`curate` reste utile pour des nettoyages ciblés. `dream` est pensé pour tourner sans supervision.

---

## 10. Statut et déploiement

- **Spec ulk** : actif depuis 2026-05-07 (cette implémentation).
- **Spec Anthropic** : feature flag côté serveur, déploiement progressif. Tous les utilisateurs Claude Code n'ont pas accès au toggle `/memory` *Auto-dream: on*.
- **Indépendance** : ulk implémente Auto Dream **côté projet** (vault `docs/_memory/`, hook local, état dans `.claude/state/`). Aucune dépendance au feature flag Anthropic. Le jour où Claude Code déploie nativement, les deux mécanismes coexistent (le notre opère sur le vault projet ulk, le natif sur la mémoire utilisateur Anthropic).

---

## 11. Références

- `_shared/memory-protocol.md` — boucle mémoire (capture/distribute/surface/curate)
- `47-lovecraft.md` — orchestrateur, mode `dream`
- `framework/tools/hooks/auto-dream.sh` — trigger script
- `.claude/hooks-examples/auto-dream.json` — recette hook
- Anthropic feature : tessl.io · claudefa.st · zenvanriel.com · antoniocortes.com · wmedia.es
- Académique : « Sleep-time Compute », UC Berkeley

> Protocole défini le 2026-05-07. ULK-AUTODREAM-001.
