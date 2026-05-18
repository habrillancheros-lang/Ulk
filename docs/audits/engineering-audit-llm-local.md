---
agent: tony
date: 2026-05-01
mode: audit
focus: apfel + ollama usage
verdict: DRIFT MAJEUR
---

# Audit ingénierie — apfel + ollama gemma3:1b

> Tony en mode audit ciblé. Cohérence interne du protocole LLM-local
> (apfel Apple Intelligence + ollama gemma3:1b) sur 98 agents.

## TL;DR

| Indicateur | Valeur |
|------------|--------|
| Agents qui invoquent réellement apfel/ollama | **2** (godspeed 00, 2b3 08) |
| Agents qui le détectent sans l'invoquer | 1 (gandalf 34, audit only) |
| Agents qui le mentionnent en passing | 1 (alex 59, ligne CLI optionnelle) |
| Mention README ("10 agents") | **8 faux** sur 10 |
| Mention CLAUDE.md ("godspeed et 2b3 uniquement") | **Conforme à la réalité** |
| Protocoles `_shared` séparés | 2 (`apfel-protocol.md` + `local-llm-protocol.md`) — duplication |
| Fichier `docs/apfel-report.md` | **N'existe pas** dans ce repo |
| Verdict global | **DRIFT MAJEUR** entre README et code |

---

## 1. Inventaire (où sont-ils utilisés ?)

| Agent | Fichier | Phase | Tâche déléguée | Fallback documenté ? | Type |
|-------|---------|-------|----------------|----------------------|------|
| **godspeed (00)** | `framework/agents/session/00-godspeed.md` | Phase 1 (scan) | (a) résumé `docs/spec.md` en 3 lignes ; (b) description structure `ls -la` | Oui : `apfel > ollama > Read direct` | invocation réelle |
| **2b3 (08)** | `framework/agents/session/08-2b3.md` | Phase 1.4 (TODO/secrets), 1.5 (camelCase), 4.6 (scan secrets), 5 (commit msg) | TODO/FIXME, secrets, naming, message commit conventionnel | Oui : `apfel > ollama > Claude` (sauf commit msg : `ollama > apfel > Claude`) | invocation réelle |
| gandalf (34) | `framework/agents/session/34-gandalf.md` | Audit env | **Détection seule** : `command -v apfel`/`ollama list` pour reporter "LLM local : ✅/❌" | n/a (audit) | détection only |
| alex (59) | `framework/agents/audit/59-alex.md:296` | Recommandation CLI | Mention dans une **table de CLIs optionnelles** ("classification rapide de fichiers courts en local") | n/a (recommandation) | mention only |
| installateur (16) VPS | `framework/agents/vps/16-installateur.md` | n/a | **Faux positif** : "ollama" = service Docker à déployer sur VPS, pas LLM-local pour micro-tâches | n/a | hors scope |

**Pattern d'invocation observé (godspeed + 2b3)** : identique, copié-collé du protocole.

```bash
APFEL=$(apfel -q "ok" >/dev/null 2>&1 && echo "yes" || echo "no")
OLLAMA=$(ollama list 2>/dev/null | grep -q "gemma3:1b" && echo "yes" || echo "no")
```

Conditionnel d'usage : `[ "$APFEL" = "yes" ] && [ "$(wc -l < "$file")" -lt 200 ]` — homogène entre les deux agents.

---

## 2. Protocole vs réalité

### Ce que dit `framework/agents/_shared/local-llm-protocol.md`

- **Plateformes** : apfel (macOS 26+ Apple Silicon, ctx 4K), ollama gemma3:1b (multi-OS, ctx 128K).
- **Détection** : 2 lignes bash standardisées (cf. ci-dessus).
- **Règle de priorité** :
  - Fichier court (<200 lignes) → `apfel > ollama > Claude`
  - Diff/contexte long → `ollama > apfel (stat seul) > Claude`
- **Tâches autorisées** : classification fichier, résumé spec, TODO/secrets sur diff, naming camelCase, scan secrets, commit message.
- **Tâches interdites** : orchestration, audit complexe, génération de specs, refactoring, GO/NO-GO.
- **Agents prévus** (table § "Tâches et agents") : **godspeed (00), 2b3 (08) uniquement**.
- **Limite** : ~4K tokens (apfel), 128K (ollama). Fichier <200 lignes pour apfel.

### Ce que font réellement les agents

| Règle protocole | godspeed | 2b3 | Conformité |
|-----------------|----------|-----|------------|
| Détection 2 lignes bash | ✅ ligne 56-57 | ✅ ligne 70-71 | OK |
| Cap < 200 lignes pour apfel sur fichier | ⚠️ utilise `head -200` pour ollama mais pas de `wc -l` côté apfel | ⚠️ idem | partiel |
| Priorité fichier court : `apfel > ollama > Claude` | ✅ | ✅ | OK |
| Priorité commit msg : `ollama > apfel > Claude` | n/a | ✅ ligne 540-545 | OK |
| Fallback Read/Claude documenté | ✅ | ✅ | OK |
| Log invocations dans `docs/apfel-report.md` | ✅ Phase 3.1 | ✅ Token Ledger Phase finale | OK (mais fichier inexistant — créé à la volée) |

**Conclusion 2** : protocole et code des **deux** agents qui l'implémentent sont alignés. Le protocole `local-llm-protocol.md` est **propre, court (80 lignes), et fidèle** à la réalité. Le souci n'est pas dans le protocole — il est dans la communication externe (README) et la duplication (apfel-protocol.md).

---

## 3. Incohérences

### 3.1 README vs réalité — **majeur**

`README.md:127` affirme :

> "10 agents l'utilisent automatiquement si présent : godspeed, 2b3, vision, robocop, shuri, friday, strange, lovecraft, sargeras, ed209."

**Vérification** :

| Agent annoncé | Mention `apfel`/`ollama` dans son fichier ? | Verdict |
|---------------|--------------------------------------------|---------|
| godspeed (00) | ✅ invocation réelle | OK |
| 2b3 (08) | ✅ invocation réelle | OK |
| vision (05) | ❌ aucune | **FAUX** |
| robocop (11) | ❌ aucune | **FAUX** |
| shuri (01) | ❌ aucune | **FAUX** |
| friday (09) | ❌ aucune | **FAUX** |
| strange (16) | ❌ aucune | **FAUX** |
| lovecraft (47) | ❌ aucune | **FAUX** |
| sargeras (45) | ❌ aucune | **FAUX** |
| ed209 (52) | ❌ aucune | **FAUX** |

→ **8 faux positifs sur 10**. Le README sur-vend de 5×.

### 3.2 README vs CLAUDE.md — contradiction directe

- `README.md:127` : "10 agents l'utilisent automatiquement"
- `CLAUDE.md:44` : "Utilisé par godspeed (00) et 2b3 (08) uniquement"

Les deux sources canoniques ne disent pas la même chose. **CLAUDE.md a raison.**

### 3.3 Duplication de protocole — `apfel-protocol.md` ≠ `local-llm-protocol.md`

Deux fichiers `_shared/` couvrent le même sujet :

- `apfel-protocol.md` (53 lignes) — **désuet** (n'évoque pas ollama, table d'agents incomplète : godspeed Phase 1 + 2b3 Phases 0.5/5 — alors que 2b3 a Phases 1.4, 1.5, 4.6, 5).
- `local-llm-protocol.md` (80 lignes) — protocole unifié actuel, exact.

`apfel-protocol.md` se contente de pointer vers `local-llm-protocol.md` mais reste un doublon obsolète. Il est référencé depuis `cli-tools-protocol.md:54`.

### 3.4 `docs/apfel-report.md` — fichier fantôme

Le rapport central de logging des invocations (cité par godspeed Phase 3.1, par 2b3 "Token Ledger", par CLAUDE.md ligne ~50, par README ligne 127) **n'existe pas** dans ce repo. Pas de bénéfice cumulatif observable, pas de stats par agent, pas d'estimation tokens économisés. Le mécanisme de log est **opt-in à l'exécution** (créé si absent) — donc tant qu'aucun de ces deux agents n'a tourné en local sur ce projet, le rapport reste vide.

### 3.5 Incohérence numéraire

`framework/agents/CLAUDE.md` annonce "84 agents" — `find` en compte **98** fichiers `.md` sous `framework/agents/` (hors `_shared`, `README`, `CLAUDE.md`). Ce n'est pas le sujet de cet audit, mais c'est un drift de catalogue connexe à signaler.

---

## 4. Opportunités

### 4.1 Agents candidats à l'extension

Si l'on respecte la règle protocole ("micro-tâches mécaniques sur fichiers <200 lignes"), les agents suivants effectuent **régulièrement** ce type de tâche **sans** déléguer :

| Agent | Tâche éligible | Économie estimée par invocation |
|-------|----------------|----------------------------------|
| **shuri (01)** mode=spec | Extraction frontmatter, classification de sections | ~150 tokens |
| **task-runner (04)** | Génération commit message après chaque tâche | ~200 tokens |
| **ci-guard (54)** | Classification d'erreur CI (build/lint/test) | ~100 tokens |
| **robocop (11)** | Triage initial d'une stack trace courte (avant analyse) | ~150 tokens |
| **friday (09)** | Résumé `docs/context.md` (15K chars max) | ~300 tokens |
| **lovecraft (47)** capture | Classification MEMORY.md → catégorie | ~120 tokens |
| **strange (16)** | Détection de pattern stack sur fichier court | ~150 tokens |

**Estimation cumulée** : si ces 7 agents délèguent en moyenne 3 invocations/session × 175 tokens, on parle de **~3 700 tokens/session économisés**. Sur 5 sessions/jour pour un user actif → **~18K tokens/jour** ≈ **$0.20-0.40/jour** côté output Claude (sonnet/opus mix).

À méditer face au coût d'extension : ~30 lignes de bash conditionnel par agent.

### 4.2 Tâches répétitives codées en dur ailleurs

- **commit message** : actuellement seul 2b3 délègue. Tout agent qui commit (task-runner, ci-guard, blackemperor mode=ship, vision après fix, robocop après fix) génère le message via Claude.
- **classification fichier/extension** : godspeed le fait, mais tony, shuri, strange, frodo (62) le refont à chaque scan via Claude.

### 4.3 Centralisation possible

Une fonction shell partagée `framework/tools/llm-local.sh` (avec helpers `llm_local_classify`, `llm_local_commit_msg`, `llm_local_secrets_scan`) éviterait la **réimplémentation** dans chaque agent et garantirait la cohérence des prompts. Aujourd'hui les prompts varient légèrement entre godspeed et 2b3 (différents wording).

---

## 5. Risques

| Risque | Sévérité | État |
|--------|----------|------|
| **Communication trompeuse** : README annonce 10 agents, réalité = 2. Crédibilité du toolkit. | 🔴 majeur | actif |
| **Duplication protocole** : `apfel-protocol.md` désuet vs `local-llm-protocol.md` à jour. | 🟡 mineur | actif |
| **Pas de log centralisé** : `docs/apfel-report.md` fantôme — impossible de vérifier le ROI réel. | 🟡 mineur | actif |
| **Pas de telemetry** : `cli-report.sh` track apfel (poids 400) mais pas ollama → biais. | 🟡 mineur | actif (`framework/tools/hooks/log-cli-usage.sh:9` liste apfel mais pas ollama) |
| **macOS 26+ restriction** : si user macOS <26, fallback ollama doit être clair. ✅ Documenté dans le protocole. | 🟢 OK | mitigé |
| **Code dupliqué** entre godspeed et 2b3 (mêmes 2 lignes de détection, mêmes patterns conditionnels). Pas centralisé. | 🟡 mineur | actif |
| **Cap <200 lignes** appliqué via `head -200` côté ollama mais pas de `wc -l` côté apfel dans certains blocs. | 🟢 mineur | partiel |

---

## 6. Recommandations chiffrées

Trois actions, ordonnées par ROI.

### R1 — Aligner le README sur la réalité (effort : 5 min, impact : crédibilité)

Modifier `README.md:127` :

```diff
- 10 agents l'utilisent automatiquement si present : godspeed, 2b3, vision,
- robocop, shuri, friday, strange, lovecraft, sargeras, ed209.
+ 2 agents l'utilisent automatiquement : godspeed (00) et 2b3 (08).
+ Détecté (sans invocation) par gandalf (34). Roadmap : extension à shuri,
+ task-runner, friday (cf. docs/engineering-audit-llm-local.md § Opportunités).
```

ROI : élimine la sur-promesse. **5 min de travail.**

### R2 — Supprimer `apfel-protocol.md` et pointer vers `local-llm-protocol.md` (effort : 15 min, impact : -1 source de vérité)

`framework/agents/_shared/apfel-protocol.md` est obsolète (table d'agents fausse, n'évoque pas ollama). Le supprimer et mettre à jour le seul referrer (`cli-tools-protocol.md:54`) pour pointer vers `local-llm-protocol.md`.

ROI : -53 lignes de doublon, garantit qu'il n'y a qu'**une** source de vérité. **15 min.**

### R3 — Étendre la délégation à 3 agents prioritaires + centraliser dans `tools/llm-local.sh` (effort : 2-3h, impact : -3 700 tok/session)

Cibles à fort ROI :

1. **task-runner (04)** — commit message après chaque tâche complétée (~200 tok/inv × 3-5 inv/session).
2. **ci-guard (54)** — classification erreur CI (~100 tok/inv × 1-2 inv/session).
3. **shuri (01) mode=spec** — extraction frontmatter et classification sections (~150 tok/inv × 2-3 inv/session).

Avec un helper `framework/tools/llm-local.sh` exposant `llm_local_commit_msg()`, `llm_local_classify()`, `llm_local_secrets_scan()`, on évite la re-duplication des 30 lignes de bash par agent.

ROI : ~3 700 tok/session économisés × N sessions × N users. **Test sur 1 sprint avant généralisation.**

---

## 7. Verdict

**DRIFT MAJEUR** — entre la communication (README) et l'implémentation réelle.

| Plan | État |
|------|------|
| Protocole canonique (`local-llm-protocol.md`) | ✅ propre, court, fidèle au code |
| Implémentation (godspeed + 2b3) | ✅ conforme au protocole |
| Communication externe (README) | ❌ annonce 10 agents au lieu de 2 |
| Documentation interne (CLAUDE.md) | ✅ conforme à la réalité |
| Source de vérité unique | ❌ duplication `apfel-protocol.md` désuet |
| Logging/telemetry | ⚠️ `docs/apfel-report.md` fantôme, ollama non tracké |

Le code est sain. Le marketing est faux. Trois corrections ciblées (R1+R2+R3) ramènent le tout à CONFORME et débloquent ~3 700 tokens/session.

---

## Annexe — fichiers inspectés

- `framework/agents/_shared/local-llm-protocol.md` (80 lignes — référence)
- `framework/agents/_shared/apfel-protocol.md` (53 lignes — désuet)
- `framework/agents/_shared/cli-tools-protocol.md:54` (mention apfel)
- `framework/agents/session/00-godspeed.md` (lignes 56-57, 111-125, 275-293)
- `framework/agents/session/08-2b3.md` (lignes 37-38, 70-71, 181-183, 254-256, 462-464, 540-545, 586, 601-619)
- `framework/agents/session/34-gandalf.md` (lignes 603-634, détection seule)
- `framework/agents/audit/59-alex.md:296` (mention CLI)
- `framework/agents/vps/16-installateur.md` (faux positif — Docker service)
- `framework/tools/cli-registry.json` (entrées 1183-1225 et 2363-2401, doublons internes)
- `framework/tools/cli-report.sh:40` (apfel poids 400, pas d'ollama)
- `framework/tools/hooks/log-cli-usage.sh:9` (KNOWN_CLIS inclut apfel, pas ollama)
- `install.sh` (lignes 259, 304, 955-970, 1017-1026)
- `README.md:120-127` (claim "10 agents")
- `CLAUDE.md:44` (claim "godspeed et 2b3 uniquement")
