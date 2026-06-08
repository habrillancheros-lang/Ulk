# Checkpoint — Session 2026-06-08

## Résumé de la session

Cette session a porté sur l'implémentation de la fonctionnalité CONSOLIDATION-1
de l'epic milestone-consolidation-maturite. Nous avons ajouté le flag `--dead`
à la commande `ulk agents stats` pour identifier les agents sans signal d'activité
sur une fenêtre temporelle configurable.

## État git

### Fichiers modifiés

- **`framework/cli/cmd/agents.go`** — Ajout des flags `--dead` et `--since`, des
  fonctions `parseSinceDuration`, `buildSeenSet`, `printDeadAgents`, `printDeadJSON`.
  Le fichier a grossi de 120 lignes passant de 200 à 320 lignes environ.

- **`framework/cli/cmd/agents_test.go`** — Ajout des tests unitaires pour
  `parseSinceDuration` (10 cas couvrant les formats valides et les erreurs) et
  `TestBuildSeenSet_MemoryDirs` (vérification signal mémoire locale).

- **`framework/cli/internal/registry/agents.go`** — Ajout de la méthode
  `NamesSet()` qui retourne un `map[string]bool` pour des lookups O(1) sur les
  noms d'agents normalisés en minuscules.

- **`docs/backlog/2026-06-01-FEAT-agent-usage-stats/CARD.md`** — Mise à jour du
  statut de `todo` à `done` et marquage de tous les critères d'acceptation.

- **`.claude/rules/agents-authoring.md`** — Ajout de la section "Détection des
  agents inactifs et archivage" avec la procédure complète (3 signaux, commandes
  git mv, régénération registry, golden tests).

### Fichiers créés

- **`.ulk-reports/agents-snapshot-20260608.json`** — Baseline snapshot avec les
  98 agents, le breakdown par catégorie/modèle/phase, et la liste des 64 agents
  sans signal sur les 30 derniers jours.

## Résultats des tests

```
$ go test ./cmd/ -run "TestParseSinceDuration|TestBuildSeenSet|TestDeclaredAgent|TestSorted" -v

=== RUN   TestParseSinceDuration
=== RUN   TestParseSinceDuration/7d
=== RUN   TestParseSinceDuration/30d
=== RUN   TestParseSinceDuration/2w
=== RUN   TestParseSinceDuration/1d
=== RUN   TestParseSinceDuration/0d
=== RUN   TestParseSinceDuration/d
=== RUN   TestParseSinceDuration/7
=== RUN   TestParseSinceDuration/7m
=== RUN   TestParseSinceDuration/-1d
=== RUN   TestParseSinceDuration/
--- PASS: TestParseSinceDuration (0.00s)
=== RUN   TestBuildSeenSet_MemoryDirs
--- PASS: TestBuildSeenSet_MemoryDirs (0.00s)
=== RUN   TestDeclaredAgentCount
=== RUN   TestDeclaredAgentCount/claude-md
=== RUN   TestDeclaredAgentCount/agents-md-fr
=== RUN   TestDeclaredAgentCount/registry-md
=== RUN   TestDeclaredAgentCount/agents-claude-md
=== RUN   TestDeclaredAgentCount/no-count
--- PASS: TestDeclaredAgentCount (0.00s)
=== RUN   TestDeclaredAgentCountMissingFile
--- PASS: TestDeclaredAgentCountMissingFile (0.00s)
=== RUN   TestSortedByValueDesc
--- PASS: TestSortedByValueDesc (0.00s)

PASS
ok      github.com/izo/ulk/cmd  0.123s
```

## État du backlog

### Cartes mises à jour

| Card | Ancien statut | Nouveau statut |
|------|--------------|----------------|
| CONSOLIDATION-1 (agent-usage-stats) | todo | done |
| CONSOLIDATION-2 (agent-id-automation) | todo | done |
| Managed Agents spike MA-001 | todo | cancelled |
| Managed Agents spike MA-002 | todo | cancelled |
| Managed Agents spec | todo | cancelled |
| Managed Agents bridge | todo | cancelled |
| Managed Agents cloud routines | todo | cancelled |
| Managed Agents skills | todo | cancelled |

### Progression epic consolidation-maturite

- CONSOLIDATION-1 ✅ agent-usage-stats
- CONSOLIDATION-2 ✅ agent-id-automation
- CONSOLIDATION-3 🔄 token-benchmark-harness (en cours)
- CONSOLIDATION-4 📋 ulk-init-onboarding (à faire)
- CONSOLIDATION-6 📋 dogfooding-self-optimization (à faire)
- CONSOLIDATION-8 📋 backlog-grooming-routine (à faire)

## Commit effectué

```
commit 39ff534
feat(consolidation): CONSOLIDATION-1+2 — agent-id-automation + agent-usage-stats

CONSOLIDATION-2 (agent-id-automation):
- generate-registry.cjs : extraction ID depuis préfixe filename + checkIdCollisions()
  process.exit(1) sur toute collision d'ID dans l'espace global
- agents-golden.test.mjs : describe 'registry : invariants structurels' (unicité IDs,
  agents avec name, registry lisible, ≥50 agents)
- jean-claude renommé 63→76 (résolution collision avec code-graph #63)
- agents-authoring.md : warning ⚠️ numérotation manuelle interdite, prochain # 77

CONSOLIDATION-1 (agent-usage-stats):
- ulk agents stats --dead [--since Nd|Nw] : détection agents sans signal sur fenêtre
  Trois signaux : accountability.jsonl (>5% attribution) + git log + agent-memory-local/
- ulk agents stats --usage : overlay accountability.jsonl avec attribution ratio
- NamesSet() ajouté à AgentRegistry pour lookups O(1) par nom
- parseSinceDuration, buildSeenSet, printDeadAgents, printDeadJSON
- tests : TestParseSinceDuration (10 cas), TestBuildSeenSet_MemoryDirs
- agents-authoring.md : section 'Détection des agents inactifs et archivage'
- baseline : .ulk-reports/agents-snapshot-20260608.json (98 agents, 64/98 sans signal 30d)

Backlog : 6 cartes Managed Agents → cancelled, CONSOLIDATION-1+2 → done

Co-Authored-By: Claude Sonnet 4.6 <noreply@anthropic.com>

 20 files changed, 532 insertions(+), 34 deletions(-)
 rename framework/agents/session/{63-jean-claude.md => 76-jean-claude.md} (100%)
```

## Prochaines étapes recommandées

1. Continuer avec CONSOLIDATION-3 (token-benchmark-harness) — créer le harness
   de mesure des optimisations token ulk (−79% caveman, −40-74% symbols, RTK).
2. Puis CONSOLIDATION-4 (ulk-init-onboarding) — maintenant débloqué par CONSOLIDATION-1.
3. À plus long terme : CONSOLIDATION-8 (backlog-grooming-routine) pour automatiser
   les revues hebdomadaires du backlog.
