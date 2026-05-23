# Audit interconnexions agents — ULK-263

**Date** : 2026-05-23 · **Périmètre** : 62 agents opérationnels (hors `_shared/`, `blueprints/`, `bundles/`)

---

## Résumé

| Métrique | Valeur |
|----------|--------|
| Agents analysés | 62 |
| Agents isolés (0 mention entrante + absent CLAUDE.md) | 5 |
| Agents sous-connectés (≤1 connection) | 12 |
| Hubs majeurs | Bruce (39), Minitel (9), Frodo (8), Blackemperor (7) |
| Recommandations câblage | 5 |

---

## Agents isolés (câblage urgent)

| Agent | Chemin | Problème | Fix |
|-------|--------|----------|-----|
| **svg-analyzer (05)** | `frontend/05-svg-analyzer.md` | 0 mention dans peers | → visual-auditor (03) ✅ appliqué |
| **shadcn-migrator (07)** | `frontend/07-shadcn-migrator.md` | 0 mention dans peers | → minitel (67) à câbler |
| **backoffice-auditor (04)** | `frontend/04-backoffice-auditor.md` | 0 mention dans peers | → minitel (67) ✅ appliqué |
| **context-audit (55)** | `session/55-context-audit.md` | Duplication gandalf non documentée | Clarifier rôles |
| **routine (53)** | `routines/53-routine.md` | Standalone non documenté | Acceptable — point d'entrée utilisateur |

---

## Chaînes fonctionnelles identifiées

```
Spec chain  : Tony (50) → Shuri (01) → task-runner (04) → Verify (65) → Bruce (25)
Audit chain : Frodo (62) → ed209 (52) + sargeras (45) + agathe (60)
Design      : Agathe (60) → brique (01) → visual-auditor (03) + stark (58)
Frontend    : Minitel (67) → stark (58) + brique (01) + frontend-qa (02)
Memory      : Lovecraft (47) → obsidian-vault (39) ↔ gandalf (34)
Mobile      : Steve (27) ↔ Happy (28) ↔ Fluke (48)
```

---

## Recommandations câblage (5)

### RECO 1 — svg-analyzer → visual-auditor ✅ appliqué

**visual-auditor (03)** délègue maintenant l'analyse SVG à **svg-analyzer (05)** si >5 SVG custom détectés.

### RECO 2 — backoffice-auditor → minitel ✅ appliqué

**minitel (67)** route maintenant vers **backoffice-auditor (04)** pour les projets Next.js + Shadcn (admin panels, CRUD).

### RECO 3 — project-decomposer → bruce (déjà câblé)

`25-bruce.md` lignes 812 et 913 : project-decomposer apparaît déjà dans les routing tables. Aucune action requise.

### RECO 4 — context-audit vs gandalf : clarifier rôles

**gandalf (34)** = diagnostic read-only (scan %, alertes, blockers).
**context-audit (55)** = health score 0-100 + détection token waste (MCP inutiles, CLAUDE.md bloaté).
Cascade proposée : si gandalf détecte >70% contexte → suggérer `/context-audit`.
→ **À câbler dans gandalf.md** (non fait — scope dépasserait l'effort S de cette CARD).

### RECO 5 — shadcn-migrator → minitel

Minitel peut router vers shadcn-migrator (07) si drift de version shadcn détecté lors de l'audit copy.
→ **À câbler dans un prochain ticket** (effort XS, non prioritaire).

---

## Anomalies détectées

| Anomalie | Impact |
|----------|--------|
| Collision numéro 63 : jean-claude + code-graph | Registry ambigu — vérifier `registry.json` |
| Benjamin → Tony one-way | Tony pourrait invoquer Benjamin pour 2e avis sur stacks complexes |
| bifrost (21) non connecté à brigitte (24) | Sync Notion/Linear fragmenté |

---

## Fichiers modifiés

- `framework/agents/frontend/03-visual-auditor.md` — ajout hint svg-analyzer
- `framework/agents/audit/67-minitel.md` — ajout hint backoffice-auditor
