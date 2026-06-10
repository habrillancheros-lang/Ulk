# Token Optimizers Protocol

> Référence canonique des leviers de réduction de consommation de tokens Claude dans ulk.
> Spec produit : `docs/spec-token-optimizers.md` · Baseline : `docs/reports/token-baseline-2026-04.md`
> Hérité par : `gandalf` (34, Phase 6) · `picsou` (56) · `context-audit` (skill)

---

## Pourquoi

Baseline avril 2026 : **258M tokens / ~$353/mois** (`docs/reports/token-baseline-2026-04.md`). Répartition :

| Poste | % budget | $/mois | Leviers |
|-------|----------|--------|---------|
| Cache write | 44% | $153 | CLAUDE.md slim, skills lazy-load, agents `extends:` modulaires |
| Cache read | 41% | $143 | Cache TTL MCP (INTG-003), session continuity |
| Output | 16% | $56 | Context Mode hook, RTK proxy, caveman, hooks de troncature |
| Input | <1% | $0.06 | (négligeable) |

**Cible post-Phase 2** : <$250/mois (-30%). **Cache write est le principal driver** — les outils qui n'attaquent que l'output (Context Mode, RTK) plafonnent à ~10% de gain.

---

## Matrice des leviers

### Leviers comportementaux (toujours actifs, gratuits)

Les **4 règles d'hygiène de contexte** (`_shared/context-hygiene-protocol.md`) :
1. `/rewind` au lieu de corriger — évite la pollution durable
2. `/clear` quand on change de tâche — nouvelle tâche = nouvelle session
3. Sub-agents pour explorations lourdes — contexte propre
4. `/compact` proactif à 50-60% — avant le compact auto

### Leviers outillés (intégrés ulk)

| Outil | Cible | Statut | Activation | Gain estimé |
|-------|-------|--------|------------|-------------|
| **Context Mode hook** | Output Bash/MCP > 8KB | ✅ Livré (INTG-001) | `--with-context-mode` | -$8 à -$24/mois |
| **Skill `/context-mode`** | Query/list/stats/purge DB | ✅ Livré (INTG-002) | `--with-context-mode` | (UX) |
| **RTK proxy** | Output verbose Bash | ✅ Base ulk (2026-04-27) | `rtk proxy <cmd>` | -60 à -90% sur la commande |
| **curl.md** | URL → Markdown agents | ✅ Required (2026-05-07) | `curl.md <url>` | -50 à -90% vs `WebFetch` brut |
| **defuddle** | HTML local / fallback URL | ✅ Recommended (2026-05-07, demoted) | `defuddle parse page.html` | (fallback de curl.md) |
| **CLI > MCP** | Cache write/read MCP | ✅ Continu | `gh`, `vercel`, `wrangler`, `gws`, `notion`, `linear.sh` | -10 à -20K tokens/turn par MCP retiré |
| **`extends:` modulaire** | Cache write agents | ✅ Sargeras sprint | Frontmatter `extends:` | Variable (extraction god-files) |
| **Apfel / Ollama local** | Délégation micro-tâches | ✅ Optionnel | godspeed (00), 2b3 (08), shuri (01), task-runner (04), ci-guard (54), sargeras (45), ed209 (52), robocop (11), blackemperor (18) | $0 sur les tâches déléguées |

### Caveman ecosystem (3 outils distincts)

> ⚠️ Le mot "caveman" désigne trois outils sans rapport entre eux — les distinguer impérativement.

| Outil | Activation | Cible | Gain |
|-------|------------|-------|------|
| **`/caveman` (skill output)** | `caveman: true` (frontmatter) ou `/caveman` (session) | Output style télégraphique per-agent | -79% tokens output rapports agents |
| **`caveman-compress` (skill CLAUDE.md)** | `--with-caveman-skill` | Compression CLAUDE.md global drop-in | -46% tokens cache write |
| **`caveman-shrink` (MCP proxy)** | `--with-caveman-shrink` | Descriptions `tools/list` MCP | -60% cache write descriptions MCP |

Règle : `caveman: true` dans le frontmatter d'un agent = **uniquement le skill output** (jamais les deux autres). Les deux autres sont des outils d'infrastructure, pas des modes d'agent.

### Leviers en attente

| Outil | Cible | Statut | Débloque |
|-------|-------|--------|----------|
| **MCP cache wrapper** | Cache read MCP | 🔜 INTG-003 (P0) | Après SPIKE-002 |
| **Skill `/symbols`** (Token Savior) | Navigation symbolique | ✅ INTG-010 livré | `--with-symbols-skill` |
| **Code Review Graph MCP** | Audit monorepos > 100K LOC | 🔜 INTG-012 (P2) | Après SPIKE-005 |

---

## Décisions ouvertes

Tracées dans `docs/todo.md` (Epic Token Optimizers) :

| Décision | Tâche | Bloquée par |
|----------|-------|-------------|
| Token Savior vs Code Review Graph | TOK-001 (P0) | SPIKE-003 + SPIKE-005 |
| TTL par défaut cache MCP | TOK-002 (P0) | SPIKE-002 |
| Caveman : flag, skill, ou les deux ? | TOK-003 (P1) | SPIKE-004 |
| Politique licences (exclure AGPL ?) | TOK-005 (P2) | ✅ décidé 2026-04-30 : AGPL exclu |

### Politique licences — TOK-005 (décision 2026-04-30)

**Règle : exclure les outils sous licence AGPL des intégrations ulk.**

Raison : AGPL impose que tout code lié à un outil AGPL soit lui-même publié sous AGPL.
Ulk est MIT — une dépendance AGPL forcerait un changement de licence ou une infrastructure de sandboxing.

| Licence | Intégration ulk |
|---------|-----------------|
| MIT · Apache 2.0 · BSD · ISC | ✅ Adopt librement |
| GPL-2.0 / GPL-3.0 (CLI externe) | ⚠️ OK si invoqué en sous-processus (ex: pandoc GPL-2+) |
| AGPL-3.0 | ❌ Exclure — contamination virale même via réseau |
| Commerciale / propriétaire | ✅ OK si usage libre autorisé (ex: Figma, Linear) |

Application : lors de l'évaluation d'un nouvel outil (spikes, registry), vérifier la licence avant adoption.

---

## Invocations standard

### Pour les agents qui produisent du verbose

```bash
# Au lieu de :
git log --oneline -100
gh pr list --json number,title,labels,reviewDecision --limit 50

# Préférer :
rtk proxy git log --oneline -100
rtk proxy gh pr list --json number,title,labels,reviewDecision --limit 50
```

### Pour les agents qui fetchent le web

```bash
# Premier réflexe : curl.md (URL → Markdown optimisé pour agents)
curl.md "https://example.com/article" > /tmp/article.md

# Sans CLI installée (CI / hooks) :
curl -fsSL "https://curl.md/https://example.com/article" > /tmp/article.md

# Fallback (curl.md down ou fichier HTML local) :
defuddle parse "https://example.com/article" --markdown > /tmp/article.md
```

Voir `_shared/curl-md-protocol.md` pour la chaîne complète (sécurité, fallback, plugin Claude).

### Pour les agents qui touchent docs/spec*/todo

Voir `_shared/obsidian-doc-protocol.md` (CLI `notesmd-cli` prioritaire, économie I/O sur les frontmatter).

### Pour les hooks de session

Activer une fois pour toutes :
```bash
./install.sh --with-context-mode    # output Bash/MCP > 8KB → SQLite + pointeur
./install.sh --with-accountability  # audit trail (consommé par picsou 56)
```

---

## Health check

Délégué à `gandalf` (34) Phase 6 — "Token Optimizers Health" — vérifie :

- Hook Context Mode actif dans `~/.claude/settings.json` ?
- DB `~/.claude/state/context-mode.sqlite` accessible + nb d'entrées ?
- `rtk` installé (`command -v rtk`) ?
- Skill `~/.claude/skills/context-mode/` présente ?
- MCP cache wrapper installé (INTG-003, à venir) ?

Output : section "🎯 TOKEN OPTIMIZERS" dans le rapport gandalf, statut ✅/⚠️/🔴.

---

## Notes

- **Ne jamais sacrifier la qualité** d'un agent pour gagner des tokens. Si caveman dégrade un rapport → ne pas activer.
- **Mesurer avant d'optimiser** : INTG-018 (re-run baseline après chaque phase) est la règle.
- **Attention au cache write** : c'est 44% du budget, mais aucun outil de cette matrice ne le réduit directement. Levier principal : `claude-md-improver` (plugin officiel) ou la skill `caveman-compress`.
