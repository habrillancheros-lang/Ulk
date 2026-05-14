---
title: Auto Dream — consolidation REM-style du vault mémoire
description: Cycle automatique qui merge les doublons, normalise les horodatages et reconstruit le MOC du vault `docs/_memory/`.
updated: 2026-05-14
phase: orchestrator
agent: lovecraft (47)
tags: [memory, optimization, hook, lovecraft, auto-dream]
status: active
related:
  - "[[CLAUDE.md]]"
  - "[[memory-protocol]]"
  - "[[context-mode]]"
  - "[[managed-agents]]"
---

# Auto Dream — consolidation REM-style

> Cycle de nettoyage du vault mémoire `docs/_memory/`, inspiré du sommeil REM et du papier *Sleep-time Compute* (UC Berkeley).
> Quatrième étape de la boucle mémoire ulk : `capture` → `distribute` → `surface` → **`dream`**.
> Protocole canonique : `framework/agents/_shared/auto-dream-protocol.md`.

## TL;DR

- Hook `SessionStart` déclenche un cycle en arrière-plan dès que **24 h** se sont écoulées **et** que **≥ 5 sessions** ont passé depuis le dernier dream.
- Le cycle **merge les doublons**, **normalise les horodatages relatifs**, **archive les entrées obsolètes (> 90 j)**, **reconstruit `00-MOC.md`** — sandbox d'écriture stricte.
- Capture écrit, dream nettoie. Aucune création d'entrée, transformation seule.

## Pourquoi

Au fil des sessions, `docs/_memory/` accumule :

- du **bruit** — détails de session qui n'ont jamais resservi ;
- des **contradictions** — un pattern adopté il y a deux mois, abandonné depuis sans archivage ;
- des **doublons** — similarité titre normalisé ≥ 0.85 que `curate` a signalés mais que personne n'a fusionnés ;
- des **horodatages relatifs périmés** — « il y a 3 jours » dans une entrée vieille de quatre mois ;
- un **index pourri** — `00-MOC.md` qui ne reflète plus la structure du vault.

Sans nettoyage, ces incohérences finissent par perturber Claude : il lit du contenu désuet et prend des décisions sur cette base. Le vault est partagé par les 85 agents — un nettoyage propage le bénéfice partout (effet multiplicateur).

> [!NOTE]
> `dream` est indépendant du feature flag *Auto-dream* d'Anthropic (server-gated). ulk l'implémente côté projet, sur le vault projet, sans dépendance externe.

## Architecture

```
Session active
   │
   └── Fin de session
              │
              ▼
       lovecraft memory capture        (étape 1 — écriture)
              │
              ▼
       lovecraft memory distribute     (étape 2 — projection CLAUDE.md)
              │
              ▼
       Session suivante
              │
              ├── godspeed Phase 1.5
              │     └── lovecraft memory surface  (étape 3 — lecture)
              │
              └── (hook SessionStart, conditions remplies)
                          │
                          ▼
                  lovecraft memory dream  (étape 4 — consolidation)
                          │
                          └── merge · normalise · archive · rebuild MOC
```

**Composants :**

| Composant | Rôle |
|-----------|------|
| `framework/tools/hooks/auto-dream.sh` | Script bash exécuté par le hook `SessionStart` — incrémente le compteur, vérifie les conditions, fork en background |
| `.claude/hooks-examples/auto-dream.json` | Recette de hook à fusionner manuellement dans `~/.claude/settings.json` |
| `.claude/state/auto-dream.json` | État persistant — `last_run_at`, `sessions_since_last_dream`, `total_dreams` |
| `.claude/state/auto-dream.lock` | Lock multi-instances (`flock` ou `mkdir` atomique, TTL 30 min) |
| `.ulk-reports/auto-dream-<ts>.json` | Rapport machine de chaque cycle |
| `47-lovecraft` (mode `dream`) | Agent qui orchestre le pipeline D1-D6 |

## Activation

```bash
./install.sh --with-auto-dream
```

Cette commande :

1. Copie `framework/tools/hooks/auto-dream.sh` → `~/.claude/hooks/auto-dream.sh`
2. Copie `.claude/hooks-examples/auto-dream.json` → `~/.claude/hooks-examples/auto-dream.json`
3. **Ne modifie pas** `~/.claude/settings.json` (par design — `settings.json` n'est jamais modifié automatiquement par ulk)

**Étape manuelle obligatoire** : fusionner le bloc `hooks` du fichier exemple dans `~/.claude/settings.json` :

```json
{
  "hooks": {
    "SessionStart": [
      { "command": "~/.claude/hooks/auto-dream.sh tick" }
    ]
  }
}
```

**Vérifier l'installation :**

```bash
ls ~/.claude/hooks/auto-dream.sh
cat ~/.claude/state/auto-dream.json 2>/dev/null || echo "premier tick à venir"
```

## Configuration

Toutes les variables ont un défaut sensé — n'overrider que si besoin.

| Variable | Défaut | Effet |
|----------|--------|-------|
| `AUTO_DREAM_MIN_HOURS` | `24` | Heures minimum entre deux cycles |
| `AUTO_DREAM_MIN_SESSIONS` | `5` | Sessions minimum entre deux cycles |
| `AUTO_DREAM_LOCK_TTL_MIN` | `30` | TTL du lock (dead-lock cleanup) |

Les deux conditions (heures + sessions) doivent être vraies. Si l'une manque → skip silencieux.

> [!CAUTION]
> **Sandbox d'écriture stricte** — pendant un cycle, l'agent ne peut écrire que dans :
> - `docs/_memory/**` (vault mémoire — cible principale)
> - `docs/_memory/archive/**` (entrées obsolètes déplacées)
> - `.claude/memory-archive/**` (archives `MEMORY.md` historiques)
> - `.ulk-reports/auto-dream-<ts>.json` (rapport machine)
> - bloc `<!-- vault:begin -->...<!-- vault:end -->` de `CLAUDE.md` uniquement
>
> Toute écriture hors scope déclenche un `🚨 SCOPE VIOLATION` dans le rapport et un revert manuel est suggéré. L'enforcement est triple : `permissions: scoped-write` dans le frontmatter, pré-flight script, post-flight diff.

## Usage

**Déclenchement automatique** (hook) : aucune action — le cycle tourne en arrière-plan dès que les conditions sont remplies.

**Déclenchement manuel :**

```bash
lovecraft memory dream                 # conditions vérifiées
lovecraft memory dream --force         # ignore les conditions (test, audit)
lovecraft memory dream --dry-run       # simule, n'écrit rien
```

**Alias naturel** dans le chat : « consolidate my memory files » route vers `lovecraft memory dream`.

**Consulter le dernier rapport :**

```bash
ls -t .ulk-reports/auto-dream-*.json | head -1 | xargs cat | jq
```

Exemple de rapport :

```json
{
  "ts": "2026-05-14T03:14:00Z",
  "duration_ms": 1842,
  "trigger": "auto",
  "scanned": 47,
  "merged": 3,
  "archived": 5,
  "promoted": 1,
  "contradictions_flagged": 2,
  "wikilinks_dead": 4,
  "timestamps_normalized": 12,
  "moc_rebuilt": true,
  "scope_violations": []
}
```

## Pipeline (D1-D6)

| Phase | Action |
|-------|--------|
| D1 — Scan | `find docs/_memory/ -name "*.md" -not -path "*/archive/*"` + parse frontmatter |
| D2 — Détection | Doublons (≥ 0.85), contradictions, obsolètes (> 90 j), horodatages relatifs, wikilinks morts |
| D3 — Promotion | `pattern` référencé ≥ 3 fois dans CLAUDE.md (60 j) → promu en `rule` |
| D4 — Index | Reconstruit `docs/_memory/00-MOC.md` (catégorisé, top severity, compteurs) |
| D5 — Rapport | Écrit `.ulk-reports/auto-dream-<ts>.json` |
| D6 — State | Met à jour `.claude/state/auto-dream.json`, reset compteur sessions |

## Garde-fous et pièges

- **Aucune création d'entrée.** `dream` ne fabrique pas de nouvelle leçon, pattern, ou erreur. C'est le rôle de `capture`. La séparation est nette.
- **Exécution non-bloquante.** Le hook fork via `& disown`, la session courante n'est jamais ralentie.
- **Concurrence multi-instances.** Le lock `flock -n` (fallback `mkdir` atomique) empêche deux cycles parallèles sur le même projet. Exit silencieux si lock déjà détenu.
- **Coût hook : 0 token.** Le check de conditions est pur shell. Le coût LLM n'apparaît que quand un cycle est effectivement lancé (~1× par semaine sur un projet actif).
- **Piège : oublier de merger le hook.** `./install.sh --with-auto-dream` copie les fichiers mais ne touche pas `settings.json`. Sans le merge manuel, le hook ne se déclenche jamais. Vérifier avec `grep auto-dream ~/.claude/settings.json`.
- **Piège : confondre avec `curate`.** `curate` détecte (manuel, lecture seule). `dream` corrige (auto, écrit avec sandbox). Les deux coexistent.

## Différence avec `curate`

| Axe | `curate` | `dream` |
|-----|----------|---------|
| Déclenchement | Manuel uniquement | Automatique (hook) ou manuel |
| Périmètre | Scoring + liste pour humain | Pipeline complet, exécute les corrections |
| Granularité | Une catégorie (`--threshold-days N`) | Vault entier en un cycle |
| Output | Rapport humain (review nécessaire) | Vault corrigé + rapport machine |

## Référence

- Protocole : `framework/agents/_shared/auto-dream-protocol.md`
- Script hook : `framework/tools/hooks/auto-dream.sh`
- Recette hook : `.claude/hooks-examples/auto-dream.json`
- Agent : `framework/agents/orchestrators/47-lovecraft.md` (mode `dream`)
- Boucle mémoire : `framework/agents/_shared/memory-protocol.md`
- État : `.claude/state/auto-dream.json` · `.claude/state/auto-dream.lock`
- Rapports : `.ulk-reports/auto-dream-<ts>.json`
- ULK-AUTODREAM-001 (2026-05-07)
