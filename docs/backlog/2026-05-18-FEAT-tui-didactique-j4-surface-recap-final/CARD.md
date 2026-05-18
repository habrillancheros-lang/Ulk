---
title: J4 — Surface récap final
type: task
status: done
assigned: task-runner
description: Section « Ce que vous venez de débloquer » dans le récap d'install — 3 familles (Orchestration/Audits/Outils), section « À noter » pour les échecs, pédagogie ajoutée au JSON --audit-only
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-milestone-tui-didactique]]"
  - "[[2026-05-18-FEAT-tui-didactique-j3-surface-progression]]"
  - "[[2026-05-18-FEAT-tui-didactique-j5-surface-wizard-drilldown]]"
priority: medium
effort: M
tags: [ulk, cli-go, tui, pedagogy, recap]
---

# J4 — Surface récap final

**TUI-DIDACTIQUE-J4** · [P1]

Quatrième jalon du chantier didactique (epic
[[2026-05-18-milestone-tui-didactique]]). À la fin d'une install, montrer à
l'utilisateur **ce qu'il vient de débloquer** plutôt qu'une simple liste de
modules cochés.

**Dépend de** : [[2026-05-18-FEAT-tui-didactique-j3-surface-progression]] (le câblage `pedagogy` et `buildPedagogyMap()` doit exister).

## Pourquoi

Le récap final est le dernier écran vu. C'est le moment de transformer
« 7 modules installés » en « voici les workflows que vous pouvez maintenant
lancer » — et de pointer les 3 premiers pas concrets.

## Quoi faire

### 1. Type `ModuleOutcome` + champ sur `DoneResult`

- Nouveau type `ModuleOutcome{Key, Label, Pedagogy}`.
- `DoneResult` gagne un champ `Modules []ModuleOutcome`.

### 2. Construction de la liste — `framework/cli/cmd/install.go`

`install.go` construit la liste `Modules` depuis `state.Modules` (modules
**activés**) joint à `installer.All`.

### 3. Rendu — `framework/cli/tui/screens.go`

`PrintDone` rend une section **« Ce que vous venez de débloquer »** :

- Groupée en **3 familles** : Orchestration · Audits · Outils réels.
- Une phrase par famille.
- Puis **3 pas pour démarrer** : `cd` → `claude` → taper « bruce ».

### 4. Section « À noter » — échecs jamais cachés

Les échecs `⊘ skip` et `✗ fail` sont remontés dans une section **« À noter »**
en couleur **Peach** (palette Catppuccin existante). Jamais masqués.

### 5. JSON `--audit-only`

Décision actée : ajouter `pedagogy` à l'entrée JSON `auditModuleEntry`
(sortie `--audit-only`). Mettre à jour `json_contract_test.go` en conséquence.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/cli/tui/screens.go` | Type `ModuleOutcome`, section « débloqué » 3 familles, section « À noter » |
| `framework/cli/cmd/install.go` | Construire `DoneResult.Modules` depuis `state.Modules` ∩ `installer.All` ; `pedagogy` dans `auditModuleEntry` |
| `framework/cli/tui/screens_test.go` | Étendre |
| `framework/cli/...json_contract_test.go` | Mettre à jour le contrat JSON `--audit-only` |

## Critères de done

- [ ] Type `ModuleOutcome{Key, Label, Pedagogy}` défini
- [ ] `DoneResult.Modules []ModuleOutcome` ajouté et peuplé depuis `state.Modules`
- [ ] `PrintDone` affiche « Ce que vous venez de débloquer » en 3 familles (Orchestration / Audits / Outils réels)
- [ ] 3 pas de démarrage affichés (cd / claude / « bruce »)
- [ ] Échecs `⊘ skip` / `✗ fail` dans une section « À noter » couleur Peach, jamais cachés
- [ ] `pedagogy` ajouté à `auditModuleEntry` (JSON `--audit-only`)
- [ ] `json_contract_test.go` mis à jour et vert
- [ ] `screens_test.go` étendu et vert
- [ ] `go test ./...` vert

## Suite

→ [[2026-05-18-FEAT-tui-didactique-j5-surface-wizard-drilldown]] (wizard + drill-down — jalon le plus risqué)
