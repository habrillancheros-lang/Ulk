# Spike : ICM (Infinite Context Memory) — Intégration ulk

**Date** : 2026-04-27
**Branche** : `claude/investigate-icm-integration-QyZk4`
**Source** : https://github.com/rtk-ai/icm
**Contexte** : Évaluation d'ICM comme backend complémentaire au Knowledge Vault Loop (lovecraft 47 + obsidian-vault 39 + shuri 01)

---

## Verdict

**ADOPT — comme couche optionnelle, complémentaire (pas remplacement).**

Vault Markdown reste **la source canonique** (git-friendly, human-readable, distribué dans CLAUDE.md). ICM s'ajoute comme **index sémantique + pont MCP cross-tool** activé via `./install.sh --with-icm`.

### Pourquoi pas remplacement

- Vault Markdown = commitable, reviewable, lisible hors-Claude → on garde.
- ICM = SQLite binaire, opaque pour Git, mais offre ce que le vault ne sait pas faire :
  - Recherche hybride FTS5 + vectorielle (70/30) sur 100+ langues
  - Mémoire épisodique avec décroissance par importance
  - Knowledge graphs typés (`depends_on`, `contradicts`, `superseded_by`)
  - Feedback loop (corrections enregistrées → recherchables)
  - Partage cross-tool via MCP (Cursor, Copilot, Claude Code, etc.)

---

## Ce qu'est ICM

- Binaire **Rust + SQLite + FTS5**, zéro dépendance, install via Homebrew (`brew install rtk-ai/tap/icm`) ou cargo.
- **27 outils MCP** (9 mémoires épisodiques · 10 mémoirs/graphes · 3 feedback · 5 transcripts).
- DB locale unique :
  - macOS : `~/Library/Application Support/dev.icm.icm/memories.db`
  - Linux : `~/.local/share/dev.icm.icm/memories.db`
- `icm init --mode mcp` configure automatiquement Claude Code (`~/.claude.json`, transport stdio, `icm serve`).
- CLI complète : `icm store/recall/forget/consolidate/topics/stats`, `icm memoir <create|add-concept|link|search|export>`, `icm feedback <record|search>`, `icm transcript <...>`, `icm dashboard` (TUI).

---

## Trois points de jonction avec ulk

Tous **non-bloquants** : si `icm` absent, le loop Markdown actuel continue de fonctionner.

### 1. Capture — `lovecraft memory capture`

`framework/agents/_shared/memory-protocol.md` (capture) → `obsidian-vault (39)` écrit `docs/_memory/<category>/*.md`.

**Avec ICM** : après l'écriture Markdown, miroir vers ICM en parallèle.

```bash
# Pseudo-flow ajouté à obsidian-vault (39) si icm disponible
icm store -t "<category>" -c "<content>" -i <severity_to_importance> -k "<tags>"
# Pour les patterns/decisions liés (architecture), créer un memoir + concept
icm memoir add-concept -m "ulk-architecture" -n "<title>" -d "<summary>" -l "<labels>"
```

Markdown reste source de vérité. ICM = index dérivé. Désync acceptable (rebuild via `lovecraft memory sync-icm`).

### 2. Surface — `lovecraft memory surface` + `godspeed (00)` Phase 1.5

Aujourd'hui : grep des `.md` récents/critiques dans `docs/_memory/`.

**Avec ICM** : `icm recall --topic <project> --limit 20` → résultats triés par pertinence sémantique (vs grep keyword). Particulièrement utile pour godspeed qui n'a pas le contexte projet en mémoire au démarrage.

```bash
# godspeed (00) Phase 1.5 — variante ICM
icm recall "$(basename "$PWD")" --limit 10
# Fallback si icm absent : lovecraft memory surface (comportement actuel)
```

### 3. Health — `gandalf (34)` Phase 5

Aujourd'hui : check mtime des fichiers + taille `MEMORY.md`.

**Avec ICM** : `icm stats` + `icm memory_health` → diagnostic plus riche (entries staleness, consolidation needs, embedding coverage).

---

## Plan d'intégration (proposé)

### Phase 1 — Registry & install (S)

1. Ajouter `icm` à `framework/tools/cli-registry.json` (catégorie `memory`, priorité `optional`).
2. Ajouter `--with-icm` à `install.sh` (modèle `--with-memory-loop`) :
   - Installe le binaire si absent (`brew install rtk-ai/tap/icm` macOS / `cargo install icm` Linux).
   - Lance `icm init --mode mcp` (auto-config Claude Code).
   - Documente les variables `ICM_CONFIG` et le path DB.
3. Documenter dans `.claude/rules/install-reference.md` (section "Options install.sh").

### Phase 2 — Protocole & agents (M)

4. Étendre `framework/agents/_shared/memory-protocol.md` avec une section **"Backend ICM (optionnel)"** : invariants, fallbacks, mapping severity↔importance, mapping tags↔keywords.
5. Patcher `obsidian-vault (39)` : après écriture Markdown, miroir ICM si `command -v icm`.
6. Patcher `lovecraft (47)` : nouvelle commande `lovecraft memory sync-icm` (rebuild full DB depuis `docs/_memory/`).
7. Patcher `godspeed (00)` Phase 1.5 et `gandalf (34)` Phase 5 pour utiliser `icm recall`/`icm stats` quand disponible.

### Phase 3 — Memoirs (architecture knowledge graph) (M)

8. Créer un memoir `ulk-architecture` au premier `--with-icm` install via `icm memoir create -n ulk-architecture`.
9. `shuri (01)` mode=spec : à chaque update de `docs/06-architecture.md`, ajouter/refine les concepts dans le memoir (relations `depends_on`/`replaces`).
10. Exposer `icm memoir export -m ulk-architecture -f ai` comme contexte pour Tony (50), Stark (58), Sargeras (45).

### Phase 4 — Feedback loop (S)

11. `2b3 (08)` Phase 5.7 : si la session contient une correction (détection via patterns "actually", "not X but Y", "rewind"), appeler `icm feedback record`.
12. `robocop (11)` au début : `icm feedback search` sur l'erreur courante avant de proposer un fix.

### Phase 5 — Transcripts (optionnel, opt-in séparé) (L)

13. `--with-icm-transcripts` : hook Stop qui appelle `icm transcript record`.
14. Volumétrie à valider — risque de gonfler la DB. Probablement opt-in séparé.

**Estimations grossières** : Phase 1 = 2h · Phase 2 = 4-6h · Phase 3 = 4h · Phase 4 = 2h · Phase 5 = 4h.

---

## Risques & mitigations

| Risque | Mitigation |
|---|---|
| Désync vault MD ↔ ICM | `lovecraft memory sync-icm` idempotent, rebuild full from MD (vérité = MD) |
| Binaire Rust = barrière install | Optionnel (`--with-icm`), fallback transparent au loop actuel |
| DB locale = pas de partage équipe | OK pour mémoire perso ; partage équipe reste via vault Git |
| Lock-in MCP rtk-ai/icm | Faible : MD reste source canonique, ICM est un index dérivé jetable |
| Coût tokens MCP (27 outils exposés) | Utiliser `icm serve --compact` ; ne pas activer par défaut |
| Conflit avec MCP Claude Code natif (memory tool) | À vérifier avant Phase 1 — doc Anthropic Managed Agents (cf. `docs/spec-managed-agents.md`) |

---

## Décisions à valider avec le user

1. **Opt-in séparé** pour transcripts (Phase 5) ? Recommandé : oui, volumétrie imprévisible.
2. **Memoirs ulk-architecture** : auto-populé par shuri ou import manuel one-shot depuis `06-architecture.md` ?
3. **Compatibilité MCP memory natif** Claude Code 2.x : ICM remplace ou cohabite ? À investiguer.
4. **Distribution CLAUDE.md** : on continue d'injecter le bloc `<!-- vault:begin -->` depuis MD (oui), ou aussi depuis `icm recall` ? Reco : on garde MD seul (idempotence + diffabilité).

---

## Prochaines étapes

- [ ] Valider verdict ADOPT avec user
- [ ] Implémenter Phase 1 (registry + `--with-icm`) sur cette branche
- [ ] Ouvrir tickets `ULK-ICM-1..N` dans `docs/todo.md`
- [ ] Documenter dans CLAUDE.md section "Memory" (sous-section ICM optionnel)

---

**Fichiers de référence** :
- `framework/agents/_shared/memory-protocol.md` (protocole canonique)
- `framework/agents/orchestrators/47-lovecraft.md` (orchestrateur)
- `framework/agents/docs/39-obsidian-vault.md` (writer MD)
- `framework/agents/session/00-godspeed.md:147-181` (surface hook)
- `framework/agents/session/08-2b3.md:631-652` (capture hook)
- `framework/agents/session/34-gandalf.md:355-422` (health audit)
- `.claude/hooks-examples/memory-loop.json` (hooks opt-in)
- `framework/tools/cli-registry.json` (registry CLI)
- `install.sh` (~ligne 100, options `--with-*`)
