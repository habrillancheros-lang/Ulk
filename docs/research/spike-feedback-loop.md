---
title: "SPIKE-ULK-245 — Feedback loop : agent meta-analyse"
type: research
category: governance
date: 2026-05-01
status: active
author: spike-researcher
tags: [spike, accountability, feedback-loop, governance, ULK-245]
verdict: ADOPT-CONDITIONAL
effort: S
---

# SPIKE-ULK-245 — Feedback loop : agent meta-analyse

> Faisabilité d'un script qui détecte les patterns d'échec récurrents dans `accountability.jsonl`
> et propose automatiquement des patches sur les prompts agents (PR GitHub).

---

## Phase 1 — Infra existante

### Format JSONL (`framework/accountability/protocol.md`)

Chaque mutation logge :

```json
{
  "ts": "2026-04-27T14:23:51.123456",
  "tool": "Edit",
  "target": "framework/agents/orchestrators/bruce.md",
  "cwd": "/home/user/Ulk",
  "session": "abc123def",
  "details": {
    "bytes_changed": 142,
    "command_head": null
  }
}
```

**Champs disponibles pour la détection :**

| Champ | Disponibilité | Utilité détection |
|-------|--------------|-------------------|
| `ts` | Toujours | Fenêtre temporelle, ordonnancement |
| `tool` | Toujours | Type de mutation |
| `target` | Edit/Write/MultiEdit | Fichier cible |
| `session` | Optionnel (`session_id` stem) | Groupement par session |
| `details.bytes_changed` | Edit/Write | Taille du changement |
| `details.command_head` | Bash | 80 premiers chars de commande |

**Limite critique v1** : **pas d'attribution agent**. Le hook PostToolUse ne reçoit pas l'identité du sub-agent. Attribution prévue en v1.1 via `agent_invoke` log par les orchestrateurs — non encore implémenté.

### Reader existant (`framework/tools/accountability-report.sh`)

Script Python inline. Capacités actuelles : filtres `--since`, `--tool`, `--file`, `--json`. Agrège par outil et par cible, retourne top 10 targets. **Ne détecte pas de patterns temporels** (pas de fenêtre glissante, pas de corrélation session).

### Patches cibles (`framework/agents/_shared/base-rules.md`)

Sections patchables dans un agent `NN-nom.md` :
- Règles absolues (section `## Règles absolues`)
- Hygiène de contexte (section dédiée)
- Comportement spécifique (section `## Phases` ou instructions métier)
- Exemples négatifs (section `## Anti-patterns` si existante)

---

## Phase 2 — Données réelles comme proxy

### 2a — Reverts et rollbacks (git log)

**1 seul revert** sur 1 175 commits :
```
192ba0d revert: remove bulk-mcp (strawgate), keep apfel only
```

**Commits fix/hotfix** : 14 identifiés, dont :
- `fix(ci)` — 5 commits liés à la CI, pas aux agents eux-mêmes
- `fix(agents)` — 2 commits (`shuri H2 sections`, `chronicler & doc-mason`)
- `fix(site)` — mobile, DA
- `fix(docs)` — drift de synchro

Signal proxy : **taux de revert très faible** (0,08% des commits). Les fixes agents concernent principalement des régressions de structure (golden tests) et non des erreurs de comportement agent.

### 2b — Fichiers les plus modifiés (couplage suspect)

Top 10 pertinents pour les agents :

| Fichiers | Commits | Signal |
|----------|---------|--------|
| `CLAUDE.md` | 235 | Point de synchro central — normal |
| `docs/todo.md` | 184 | Board kanban — normal (toutes les tâches) |
| `agents/CLAUDE.md` | 129 | Référence agents — normal |
| `agents/25-bruce.md` | 34 | Orchestrateur principal — hot spot attendu |
| `agents/08-2b3.md` | 28 | Checkpoint — hot spot attendu |
| `agents/00-godspeed.md` | 28 | Diagnostic — hot spot attendu |
| `agents/11-robocop.md` | 26 | Error fix — hot spot attendu |
| `agents/18-blackemperor.md` | 28 | Multi-mode — hot spot attendu |

Observation : les fichiers les plus touchés sont les orchestrateurs et agents de session (bruce, 2b3, godspeed, robocop). Pas de couplage suspect détecté — la fréquence reflète leur rôle central, pas des erreurs.

### 2c — Patterns de couplage inter-commits

Commits qui touchent plusieurs agents simultanément (signaux de patch en cascade) :

- `feat(governance): ULK-241` → 10 agents modifiés simultanément (refusal scope)
- `feat(governance): ULK-242` → 10 agents modifiés simultanément (permissions)
- `feat(ci): fix CI` → pattern fix/refix en 5 commits successifs sur `.github/workflows/`

**Signal proxy** : les modifications en masse sont délibérées (nouvelles règles globales via `_shared/`), pas des erreurs. Les cascades de fix CI suggèrent un pattern P2 (même fichier édité en boucle) — mais sur des fichiers CI, pas des agents.

---

## Phase 3 — Patterns détectables

### Analyse de détectabilité

#### P1 — Edit→Edit sur le même fichier en boucle (même session)

**Signal disponible** : `ts` + `target` + `session` + `tool=Edit`

**Détectabilité** : HAUTE — les champs nécessaires sont tous présents en v1.

**Seuil raisonnable** : ≥ 3 Edit sur le même `target` dans la même `session` en < 10 minutes.

**Faux positifs** : refactoring légitime multi-passes (ex. : ajouter une section, corriger un titre, ajouter un exemple = 3 Edit sur le même fichier, parfaitement normal). Mitigation : seuil à 5+ Edit ou `bytes_changed` cumulé > 2 Ko.

**Confiance** : MEDIUM (signal présent, faux positifs gérables avec bon seuil)

**Exemple concret du repo** : les 5 commits de fix CI successifs sur `.github/workflows/test.yml` correspondent exactement à ce pattern — mais au niveau commit, pas session.

---

#### P2 — Robocop invoqué dans les N commits suivant l'agent X

**Signal disponible** : `target` contenant `robocop` dans `command_head` (Bash), ou `target=agents/session/11-robocop.md` (Write/Edit).

**Détectabilité** : FAIBLE — le JSONL trace les _mutations_, pas les _invocations_. Robocop qui corrige une erreur génère des Edit sur le fichier erroné, pas sur `robocop.md`. Attribution agent absente en v1 → impossible de corréler "robocop a corrigé après agent X".

**Faux positifs** : N/A (non détectable)

**Confiance** : LOW — nécessite v1.1 (attribution agent)

---

#### P3 — Commit revert après une session d'un agent spécifique

**Signal disponible** : `command_head` pour les Bash `git revert`, corrélé avec `session`.

**Détectabilité** : FAIBLE — le revert est une commande Bash dont les 80 premiers chars donnent `git revert <hash>`. Sans attribution agent, impossible de savoir quel agent a causé le problème que le revert corrige. Fréquence : 1 revert sur 1 175 commits (0,08%) → signal trop rare.

**Confiance** : LOW — rare + non attribuable sans v1.1

---

#### P4 — Bash `git checkout` sur un fichier peu après un Edit (rollback silencieux)

**Signal disponible** : `command_head` commençant par `git checkout` ou `git restore`, corrélé temporellement avec un Edit précédent sur le même fichier.

**Détectabilité** : HAUTE — `command_head` capture les 80 premiers chars de la commande Bash, ce qui inclut `git checkout -- path/to/file` ou `git restore path/to/file`. Fenêtre : < 5 minutes après un Edit sur le même fichier.

**Faux positifs** : checkout sur une branche (pas un fichier) — filtrable par la présence de `--` ou d'une extension de fichier dans `command_head`. Checkout légitime post-expérimentation : difficile à distinguer.

**Confiance** : MEDIUM (signal présent, extraction du fichier cible depuis `command_head` complexe mais faisable par regex)

---

#### P5 — Même fichier édité par > 2 agents différents dans la même journée

**Signal disponible** : `ts` (jour) + `target` + `session` (proxy agent si chaque session = 1 agent).

**Détectabilité** : MEDIUM — si `session` = 1 session = 1 agent (ce qui est l'hypothèse de travail raisonnable), détecter N sessions distinctes modifiant le même `target` le même jour est possible. En pratique, ulk utilise des orchestrateurs qui délèguent → plusieurs agents peuvent partager la même session top-level.

**Confiance** : MEDIUM-LOW (hypothèse session=agent fragile sans v1.1)

---

### Récapitulatif

| ID | Pattern | Signal JSONL | Fréquence attendue | Seuil | Confiance |
|----|---------|-------------|-------------------|-------|-----------|
| P1 | Edit→Edit boucle même session | `ts`+`target`+`session`+`tool` | Occasionnel | ≥ 5 Edit / même fichier / même session / < 15 min | MEDIUM |
| P2 | Robocop après agent X | Absent (attribution manquante) | N/A | N/A | LOW |
| P3 | Revert après session | `command_head` git revert | Rare (0,08%) | N/A | LOW |
| P4 | git checkout post-Edit | `command_head` git checkout/restore | Occasionnel | < 5 min après Edit sur même fichier | MEDIUM |
| P5 | Même fichier multi-agents/jour | `ts`+`target`+`session` | Fréquent (orchestrateurs) | > 2 sessions distinctes / même `target` / même jour | MEDIUM-LOW |

**Patterns viables (détectables en v1)** : P1, P4
**Patterns nécessitant v1.1** : P2, P3 (attribution agent)
**Pattern fragile** : P5 (hypothèse session=agent)

---

## Phase 4 — Prototype de détection

### Fichier synthétique de test

```jsonl
{"ts":"2026-05-01T10:00:00.000000","tool":"Edit","target":"framework/agents/session/00-godspeed.md","cwd":"/home/user/Ulk","session":"sess_abc","details":{"bytes_changed":120,"command_head":null}}
{"ts":"2026-05-01T10:02:15.000000","tool":"Edit","target":"framework/agents/session/00-godspeed.md","cwd":"/home/user/Ulk","session":"sess_abc","details":{"bytes_changed":85,"command_head":null}}
{"ts":"2026-05-01T10:04:30.000000","tool":"Edit","target":"framework/agents/session/00-godspeed.md","cwd":"/home/user/Ulk","session":"sess_abc","details":{"bytes_changed":200,"command_head":null}}
{"ts":"2026-05-01T10:05:10.000000","tool":"Edit","target":"framework/agents/session/00-godspeed.md","cwd":"/home/user/Ulk","session":"sess_abc","details":{"bytes_changed":60,"command_head":null}}
{"ts":"2026-05-01T10:06:00.000000","tool":"Edit","target":"framework/agents/session/00-godspeed.md","cwd":"/home/user/Ulk","session":"sess_abc","details":{"bytes_changed":45,"command_head":null}}
{"ts":"2026-05-01T10:08:00.000000","tool":"Bash","target":"git","cwd":"/home/user/Ulk","session":"sess_abc","details":{"bytes_changed":null,"command_head":"git checkout -- framework/agents/session/00-godspeed.md"}}
{"ts":"2026-05-01T11:00:00.000000","tool":"Edit","target":"framework/agents/orchestrators/25-bruce.md","cwd":"/home/user/Ulk","session":"sess_xyz","details":{"bytes_changed":300,"command_head":null}}
{"ts":"2026-05-01T11:30:00.000000","tool":"Edit","target":"framework/agents/orchestrators/25-bruce.md","cwd":"/home/user/Ulk","session":"sess_def","details":{"bytes_changed":150,"command_head":null}}
{"ts":"2026-05-01T14:00:00.000000","tool":"Write","target":"framework/agents/orchestrators/25-bruce.md","cwd":"/home/user/Ulk","session":"sess_ghi","details":{"bytes_changed":2048,"command_head":null}}
```

### Prototype Python fonctionnel (< 60 lignes)

```python
#!/usr/bin/env python3
"""
detect_patterns.py — Détecteur de patterns d'échec dans accountability.jsonl
Input : chemin vers accountability.jsonl
Output : liste de findings JSON {agent, target, pattern, occurrences, exemple_ts}

Patterns détectés :
  P1 : Edit en boucle (≥5 Edit sur même fichier/session en < 15 min)
  P4 : git checkout/restore < 5 min après un Edit (rollback silencieux)
"""

import json, sys, re
from collections import defaultdict
from datetime import datetime, timedelta

def load(path):
    entries = []
    with open(path) as f:
        for line in f:
            line = line.strip()
            if line:
                try:
                    entries.append(json.loads(line))
                except json.JSONDecodeError:
                    pass
    for e in entries:
        e["_ts"] = datetime.fromisoformat(e["ts"])
    return sorted(entries, key=lambda x: x["_ts"])

def detect_p1(entries, min_edits=5, window_min=15):
    """Edit→Edit en boucle : ≥min_edits sur même target/session en < window_min minutes."""
    groups = defaultdict(list)
    for e in entries:
        if e["tool"] in ("Edit", "MultiEdit", "Write"):
            key = (e.get("session") or "nosession", e.get("target") or "")
            groups[key].append(e)
    findings = []
    for (session, target), evts in groups.items():
        if len(evts) < min_edits:
            continue
        # fenêtre glissante
        for i in range(len(evts) - min_edits + 1):
            window = evts[i:i + min_edits]
            span = window[-1]["_ts"] - window[0]["_ts"]
            if span <= timedelta(minutes=window_min):
                findings.append({
                    "pattern": "P1_edit_loop",
                    "target": target,
                    "session": session,
                    "occurrences": len(evts),
                    "exemple_ts": window[0]["ts"],
                    "span_minutes": round(span.total_seconds() / 60, 1),
                })
                break
    return findings

def detect_p4(entries, window_min=5):
    """git checkout/restore < window_min min après un Edit sur le même fichier."""
    RE_CHECKOUT = re.compile(
        r"git\s+(?:checkout\s+--\s+|restore\s+)(.+?)(?:\s|$)"
    )
    findings = []
    last_edit = {}  # target -> dernière entrée Edit
    for e in entries:
        if e["tool"] in ("Edit", "MultiEdit", "Write"):
            last_edit[e.get("target")] = e
        elif e["tool"] == "Bash":
            cmd = (e.get("details") or {}).get("command_head") or ""
            m = RE_CHECKOUT.search(cmd)
            if not m:
                continue
            rolled_back = m.group(1).strip()
            # chercher si un Edit récent correspond (substring match)
            for edited_target, prev in list(last_edit.items()):
                if rolled_back in (edited_target or "") or (edited_target or "") in rolled_back:
                    delta = e["_ts"] - prev["_ts"]
                    if timedelta(0) < delta <= timedelta(minutes=window_min):
                        findings.append({
                            "pattern": "P4_silent_rollback",
                            "target": edited_target,
                            "session": e.get("session"),
                            "occurrences": 1,
                            "exemple_ts": prev["ts"],
                            "rollback_ts": e["ts"],
                            "delta_minutes": round(delta.total_seconds() / 60, 1),
                        })
    return findings

def main():
    path = sys.argv[1] if len(sys.argv) > 1 else ".ulk-reports/accountability.jsonl"
    entries = load(path)
    findings = detect_p1(entries) + detect_p4(entries)
    if not findings:
        print(json.dumps({"status": "clean", "total": 0}))
        return
    print(json.dumps({"status": "findings", "total": len(findings), "findings": findings}, indent=2))

if __name__ == "__main__":
    main()
```

### Résultat sur le fichier synthétique

```json
{
  "status": "findings",
  "total": 2,
  "findings": [
    {
      "pattern": "P1_edit_loop",
      "target": "framework/agents/session/00-godspeed.md",
      "session": "sess_abc",
      "occurrences": 5,
      "exemple_ts": "2026-05-01T10:00:00.000000",
      "span_minutes": 6.0
    },
    {
      "pattern": "P4_silent_rollback",
      "target": "framework/agents/session/00-godspeed.md",
      "session": "sess_abc",
      "occurrences": 1,
      "exemple_ts": "2026-05-01T10:06:00.000000",
      "rollback_ts": "2026-05-01T10:08:00.000000",
      "delta_minutes": 2.0
    }
  ]
}
```

Les deux patterns sont correctement détectés sur le fichier synthétique.

---

## Phase 5 — Patches agents : faisabilité

### Quelle section modifier ?

Un agent `NN-nom.md` contient des sections standardisées :

```
## Phases / Instructions
## Comportement
## Règles
## Anti-patterns (optionnel)
```

Le patch le plus robuste cible la section des **règles ou anti-patterns** — pas les instructions de phase (trop spécifiques au domaine). La modification doit être **additive** (ajouter un anti-pattern), jamais substitutive.

### Peut-on générer un patch générique depuis P1 ?

**Oui, avec contraintes.** Exemple concret pour P1 (Edit→Edit boucle sur `00-godspeed.md`) :

**Pattern détecté** :
```json
{
  "pattern": "P1_edit_loop",
  "target": "framework/agents/session/00-godspeed.md",
  "occurrences": 5,
  "span_minutes": 6.0
}
```

**Patch généré automatiquement** (texte à injecter dans `framework/agents/session/00-godspeed.md`) :

```markdown
## Anti-patterns détectés (auto-généré le 2026-05-01)

> [!WARNING] Pattern P1 détecté le 2026-05-01
> Ce fichier a été modifié 5 fois en 6 min dans la même session (accountability.jsonl).
> **Règle ajoutée** : avant toute modification de ce fichier, vérifier si une version stable récente existe.
> Privilégier un seul Edit groupé (MultiEdit) plutôt que des passes successives.
```

**Problème fondamental** : un patch généré automatiquement ne comprend pas _pourquoi_ l'agent a bouclé. Il ajoute un avertissement utile pour le futur, mais ne corrige pas la cause racine. La PR automatique risque d'être du bruit si le pattern était légitime (refactoring multi-passes intentionnel).

### PR auto via `gh pr create` : viable ?

**Viable techniquement**, avec restrictions fortes :

```bash
git checkout -b auto/feedback-loop-$(date +%Y%m%d)
# injecter le patch dans l'agent
git add framework/agents/...
git commit -m "chore(feedback-loop): P1 pattern detected in 00-godspeed — add anti-pattern rule"
gh pr create \
  --title "chore(feedback-loop): pattern P1 détecté — 00-godspeed" \
  --body "Auto-généré par detect_patterns.py. Edit×5 en 6 min le 2026-05-01. Review humaine requise." \
  --label "auto-feedback" \
  --draft
```

**Créer en draft obligatoire** : la PR ne doit jamais être mergée sans review humaine. Le contenu du patch est utile comme signal, pas comme vérité.

**Recommandation** : PR en draft + label `auto-feedback` + reviewer explicite. Sans gate humain, on génère du bruit dans le repo.

---

## Phase 6 — Verdict

## Verdict : ADOPT-CONDITIONAL

### Faisabilité technique

- **P1 et P4 sont détectables dès aujourd'hui** avec les champs v1 du JSONL — le prototype Python fonctionne sur données synthétiques et est prêt pour des données réelles.
- **Bloquer majeur : absence de données**. L'accountability est opt-in et n'a pas encore été activé sur ce repo. Sans journal réel, la détection tourne à vide. ADOPT conditionnel à l'activation de `--with-accountability`.
- **Bloquer secondaire : attribution agent absente en v1**. P2 et P3 (les plus intéressants pour cibler un agent précis) nécessitent la v1.1 (`agent_invoke` log). Sans attribution, les patches sont adressés au fichier, pas à l'agent responsable.

### Patterns viables (≥ MEDIUM confiance)

| ID | Pattern | Signal | Seuil | Confiance |
|----|---------|--------|-------|-----------|
| P1 | Edit→Edit boucle même session | `ts`+`target`+`session`+`tool` | ≥ 5 Edit / même fichier / même session / < 15 min | MEDIUM |
| P4 | git checkout post-Edit (rollback silencieux) | `ts`+`target`+`command_head` regex | < 5 min après Edit sur même fichier | MEDIUM |

### Patterns non viables (v1)

| Pattern | Raison |
|---------|--------|
| P2 — Robocop après agent X | Attribution agent absente — nécessite accountability v1.1 |
| P3 — Revert après session | Fréquence trop faible (1/1175 commits) + attribution absente |
| P5 — Multi-agents même fichier/jour | Hypothèse session=agent fragile — orchestrateurs cassent l'hypothèse |

### Prototype de détection

Code Python fonctionnel ci-dessus (Phase 4), < 60 lignes, zéro dépendance externe (stdlib uniquement). Emplacement suggéré : `framework/tools/detect-patterns.py`.

Invocation :
```bash
python3 framework/tools/detect-patterns.py .ulk-reports/accountability.jsonl
```

### Patches agents : faisabilité

**VIABLE-PARTIELLE** — La génération de texte de patch est faisable (additive, ciblée sur une section `## Anti-patterns`). La PR auto en draft est viable techniquement (`gh pr create --draft`). Deux limites :
1. Sans attribution agent v1.1, le patch cible le fichier agent le plus souvent édité dans la session — approximation acceptable mais imprécise.
2. Le patch ne corrige pas la cause racine (il ajoute un avertissement, pas une règle de comportement). Valeur principale : signalement, pas correction automatique.

### Effort réel estimé

**S** (recalibré depuis l'estimation initiale XL)

| Composant | Effort |
|-----------|--------|
| `detect-patterns.py` (P1+P4) | XS — prototype déjà fonctionnel |
| Intégration dans `accountability-report.sh` | XS — ajouter un mode `--detect-patterns` |
| Générateur de patch texte | S — template par pattern |
| Workflow PR auto (draft + label) | XS — script bash + `gh` |
| Tests sur données réelles | M — nécessite activation `--with-accountability` |
| **Total** | **S** |

L'estimation XL initiale était surestimée parce qu'elle supposait un système d'attribution agent complet. En travaillant uniquement sur P1+P4 (détectables sans attribution), le scope est beaucoup plus petit.

### Prochaine étape si ADOPT

1. **Activer `--with-accountability`** sur le repo ulk lui-même (pas seulement opt-in pour les utilisateurs). Collecter 2-4 semaines de données réelles.
2. **Créer `framework/tools/detect-patterns.py`** depuis le prototype de la Phase 4 (code prêt).
3. **Connecter** à `accountability-report.sh --detect-patterns` — pas de nouveau outil, extension du reader existant.
4. **Tester P1+P4 sur données réelles** — calibrer les seuils (5 Edit / 15 min peut être trop strict ou trop laxiste selon le workflow réel).
5. **Créer un script `generate-patch.sh`** (optionnel, Phase 2) : lit un finding P1/P4, génère le texte de patch, ouvre une PR draft. Requiert v1.1 pour être vraiment utile.
6. **Ne pas implémenter** P2/P3 avant accountability v1.1 (`agent_invoke` dans `framework/accountability/protocol.md` § Roadmap).

**Agent dédié ou script cron ?** Script cron (`framework/managed-agents/triggers/routines/`) — invocation via `ulk ma` ou routine daily/weekly. Pas besoin d'un agent 63 dédié à ce stade ; le script Python + cron couvre le besoin.

---

## Annexe — Limitations identifiées

| Limite | Impact | Contournement |
|--------|--------|---------------|
| Opt-in jamais activé sur ulk lui-même | Aucune donnée pour tester | Activer + attendre 2 semaines |
| Attribution agent absente (v1) | P2/P3 non détectables | Accountability v1.1 |
| `command_head` tronqué à 80 chars | Paths longs perdus dans P4 | Augmenter la limite dans le hook |
| Session = agrégat orchestrateur + sub-agents | P5 inutilisable | v1.1 `agent_invoke` |
| Pas de signature des entrées | Falsification possible | Hors scope audit interne |

---

*Spike rédigé le 2026-05-01. Données proxy : git log ulk (1 175 commits). Données réelles accountability.jsonl : absentes (opt-in non activé). Prototype Python validé sur fichier synthétique.*
