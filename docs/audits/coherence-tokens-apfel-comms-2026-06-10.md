---
title: Audit 4 axes — cohérence roster · tokens · apfel · communication inter-agents
type: audit
date: 2026-06-10
method: "4 sous-agents Explore parallèles + contre-vérification des findings contestés en session principale"
scope: "framework/agents/ (77 agents), CLAUDE.md + @-imports, framework/tools/, _shared/"
---

# Audit 4 axes — 2026-06-10

## Conclusion transverse

**Cause racine de la majorité des 🔴 : l'archivage du 2026-06-09 (21 agents) a été propagé dans le registry et les rapports, mais PAS dans les corps des agents actifs ni dans les docs de référence.** Résultat : 9 arêtes de handoff mortes (dont 2 marquées OBLIGATOIRE), des tables de routing orphelines et des comptes stale. Tout le reste (apfel, mémoire, verify, conformité frontmatter) est en bon état.

## Chiffres de référence (contre-vérifiés en session)

| Métrique | Valeur |
|----------|--------|
| Entrées registry | **77** = 64 agents numérotés + 13 utilitaires sans ID (analyze-\*, deploy-\*, test-\*) |
| Modèles | opus **22** · sonnet **53** · haiku **2** |
| Durabilité (numérotés) | 61 amplifier · 2 mixed · 1 compensatory |
| Max numéro | 76 (jean-claude) — « prochain # : 77 » dans CLAUDE.md ✅ cohérent |
| CLAUDE.md « 74/2/1 sur 77 » | ✅ cohérent avec le registry (les 13 sans-ID sont amplifier) |

---

## Axe 1 — Cohérence du roster

### 🔴 Handoffs OBLIGATOIRES vers agents archivés

| Source | Cible morte | Évidence |
|--------|-------------|----------|
| tony (50) | **ranma (31)** | `orchestrators/50-tony.md:586,672,684-685` — « Ranma (31) OBLIGATOIRE » sur toute migration détectée |
| stark (58) | **ranma (31)** | `frontend/58-stark.md:367,403` — « HANDOFF → Ranma (31) [OBLIGATOIRE] » |
| lovecraft (47) | **friday (09)** | `orchestrators/47-lovecraft.md:173,182-184` — délégation organize/context |
| lovecraft (47) | **obsidian-vault (39)** | `orchestrators/47-lovecraft.md:204-205,257-258` — Phases Vault Transform/Create |
| loki (75) | **cutkiller (51)** | `orchestrators/75-loki.md:61,80` — axe `cost` routé vers un archivé (capacité absorbée par picsou 56) |

Impact : un utilisateur en contexte migration (tony/stark) ou un run lovecraft/loki invoque un agent inexistant — échec ou skip silencieux.

### 🟠 Arêtes mortes secondaires + docs stale

- blackemperor (18) → perf-auditor (07) `:124,514` et claude-md-optimizer (42) `:127,521` · tony → picsou (26) `:687` · 2b3 → obsidian-vault (39) `:688` · obiwan (61) → marketing-maestro (36) `:314`.
- Blueprints opérationnels : `blueprints/legacy-revival.md:14,59` invoque `/ulk:ranma`.
- `framework/agents/CLAUDE.md` : « opus (20 agents) » (réel : 22) · « haiku (3) » citant tools-checker archivé (réel : 2) · catalogue outputs cite cutkiller `:121,136`.
- `.claude/rules/install-reference.md` : ~18 hints vers seo-auditor (32), 5 vers marketing-maestro (36) — archivés.

### 🟡 Frontmatter

- 5 versions hardcodées `claude-sonnet-4-6` dans les sections `managed-agents:` (sargeras:25, ed209:15, 2b3:27, ci-guard:18, lovecraft:25) — contraire à la règle alias-only. À arbitrer : les manifests managed peuvent exiger un ID pinné (si oui, documenter l'exception dans model-policy).
- Politique effort respectée par ailleurs (opus→xhigh, haiku→low, sonnet→sans champ).

---

## Axe 2 — Consommation de tokens

> Corrections apportées au rapport du sous-agent : `_shared/` ≈ **140K tokens** (560K chars ÷ 4 — le « 756K » du rapport brut est une erreur) ; coût de base par session recalculé hors `framework/agents/CLAUDE.md` (chargé seulement en travaillant dans ce dossier).

### 🔴 Le @-import `install-reference.md` explose le budget session

| Composant | Tokens estimés |
|-----------|----------------|
| CLAUDE.md racine seul | ~2 170 — ✅ sous le budget 2 500 |
| @-import `.claude/rules/install-reference.md` | **+5 940** |
| @-import `.claude/rules/session-practices.md` | +1 190 |
| **Base réelle par session** | **≈ 9 300 (3,7× le budget)** |

Le budget « < 2 500 hors @-imports » est respecté à la lettre mais contourné en pratique : 76 % du coût vient des imports. Gisement n°1 : scinder install-reference en core (~10K chars, flags essentiels) + catalogue lazy-load (skill ou référence non importée) → **−4 à 5K tokens/session**.

### 🟠 Agents lourds & manifests non adoptés

- Top 3 : bruce ~9 900 tokens (1 095 L) · picsou ~8 600 (1 163 L) · shuri ~7 000 (1 145 L).
- `context_budget:` déclaré par 25/64 agents (39 %), `loads_skills:` 15/64 — le Context Manifest (ULK-CM1) est spécifié mais minoritaire. Rendre obligatoire sur les orchestrateurs ou déprécier.
- Duplication CLAUDE.md ↔ install-reference sur les CLIs (~150-200 tokens) — mineure.

### 🟡 Divers

`_shared/` : 68 fichiers, ~140K tokens cumulés (chargés à la demande — pas un coût direct, mais top 5 > 3K tokens chacun : design-system-template 5K, memory-protocol 3,4K, model-policy 3,2K). `registry.json` 83K chars (machine-only, OK).

---

## Axe 3 — Intégration apfel

**Verdict : réellement câblée, pas déclarative.** 9 agents (godspeed, shuri, task-runner, 2b3, robocop, blackemperor, sargeras, ed209, ci-guard), 23 appels en phase d'exécution, tous avec sonde unique + double guard (présence + taille) + cascade apfel → ollama → Claude. Registry propre (doublon résolu, `required_by` complet, priorité `optional` cohérente). Les 2 cartes backlog (feat + fix du 2026-05-26) sont tenues.

### 🟠 Discordance de modèle ollama

- **Déclaré** : CLAUDE.md:73 et carte feat-apfel → `ollama qwen3.6:35b-a3b-mlx-bf16`
- **Code réel** : `local-llm-protocol.md`, `framework/tools/llm-local.sh:20-80`, tous les agents → `ollama run gemma3:1b`

Impact : une machine provisionnée avec qwen (suivant CLAUDE.md) fait fallback Claude sur 100 % des appels — l'économie locale est silencieusement perdue. Trancher le modèle canonique et aligner.

### 🟡 Suggestions

- Helper `framework/tools/llm-local.sh` existant mais réimplémenté inline par la plupart des 9 agents (maintenance).
- Table du protocole (13 tâches) cite des agents qui n'appellent pas apfel (gandalf, tony, strange, rodin-archivé) — état futur non implémenté, à resynchroniser sur les 9 réels.
- Log d'usage `docs/apfel-report.md` documenté mais jamais exécuté.

---

## Axe 4 — Communication inter-agents

Graphe : ~40 arêtes explicites, hubs = bruce, lovecraft, blackemperor, tony. **9 arêtes mortes (23 %)** — détail en Axe 1 (même cause racine).

### 🟠 bruce n'invoque pas verify automatiquement — **invalidé à l'exécution (2026-06-10) : faux positif.** La boucle `for card_path in $COMPLETED_CARDS; do /ulk:verify…` (`25-bruce.md:655-661`) est inconditionnelle ; le menu cité est le choix de remédiation post-findings.

Le câblage verify déclaré (CLAUDE.md, verify-protocol) : 2b3 Phase 4.7 ✅ (`08-2b3.md:493,522-526`, auto) · task-runner Phase 3.1.5 ✅ (`04-task-runner.md:319,328`, auto + bloquant) · **bruce Phase 5.0 🟠** (`25-bruce.md:639,656-662`) : la phase existe et bloque sur CRITICAL, mais **propose un menu au lieu de lancer `/ulk:verify`** comme les deux autres. Écart de design à trancher : intentionnel (bruce = interactif) ou à aligner.

### 🟠 CONTEXTE PROJET : 100 % injecté, 39 % accepté

Les 5 orchestrateurs documentent l'injection (bruce:783, blackemperor:410, tony:358, lovecraft:240, obiwan:195) mais seuls 25/64 agents documentent la réception du bloc (`context-protocol.md:111-124`). Les 39 restants risquent de re-scanner le projet — l'économie de 3-10K tokens/agent promise par le protocole n'est réalisée que sur 39 % de la population.

### 🟡 Mémoire & teams

- Boucle mémoire fermée côté écriture (session → MEMORY.md → lovecraft capture → vault → shuri distribute → VAULT-DIGEST) ; la consommation par godspeed/gandalf est réelle mais peu documentée dans leurs corps.
- Agent Teams : adoption limitée à bruce + blackemperor, optionnel, expérimental — conforme au statut déclaré.

---

## Plan de remédiation recommandé (par levier)

| # | Action | Sévérité traitée | Effort |
|---|--------|------------------|--------|
| 1 | **Propager l'archivage dans les corps d'agents** : tony + stark (ranma → procédure inline ou benjamin ?), lovecraft (friday/obsidian-vault → shuri mode=sync / notesmd-cli), loki (`cost` → picsou 56), blackemperor, 2b3, obiwan, blueprints | 🔴 ×5, 🟠 ×5 | M |
| 2 | **Scinder install-reference.md** (core importé / catalogue lazy) | 🔴 budget session | M |
| 3 | **Trancher le modèle ollama canonique** (gemma3:1b probable) et aligner CLAUDE.md:73 | 🟠 apfel | S |
| 4 | **Trancher bruce Phase 5.0** (auto-invoke verify ou documenter l'exception interactive) | 🟠 verify | S |
| 5 | Rafraîchir les comptes de `framework/agents/CLAUDE.md` (opus 22, haiku 2, retirer cutkiller) + hints install-reference (seo-auditor, marketing-maestro) | 🟠 docs | S |
| 6 | Arbitrer Context Manifest (obligatoire sur orchestrateurs ou déprécié) + section « accepte CONTEXTE PROJET » dans les agents fréquemment orchestrés | 🟠 comms/tokens | M |
| 7 | managed-agents : documenter l'exception de pinning ou passer aux alias | 🟡 | S |

> **Solutions décidées (2026-06-10)** : chaque action ci-dessus a une solution conçue et documentée dans `docs/backlog/2026-06-10-task-remediation-audit-4-axes/CARD.md` (lots A-H, remplacements ancrés sur la table d'absorption officielle de l'archivage, ordre d'exécution G→A→B1→C/D/F→E→B2→H).

**Garde-fou systémique** : ajouter au protocole d'archivage (kata durabilité / 2b3) une étape « grep du nom archivé dans framework/agents + .claude/rules + blueprints » — c'est l'absence de cette étape qui a produit les 9 arêtes mortes.
