# Politique de sélection de modèle

## Système d'alias

Les agents ulk utilisent des **alias relatifs** dans leur frontmatter :

```yaml
model: opus    # → dernier Claude Opus disponible (actuellement claude-opus-4-7)
model: sonnet  # → dernier Claude Sonnet disponible (actuellement claude-sonnet-4-6)
```

**Avantage** : les agents bénéficient automatiquement des nouveaux modèles sans modification des fichiers.
Ne jamais hardcoder une version (`claude-opus-4-5`, `claude-sonnet-4-6`) — utiliser uniquement l'alias.

---

## Critères de décision

### `model: opus` — quand ?

Réserver opus aux agents qui nécessitent réellement un raisonnement long ou complexe :

| Critère | Exemple |
|---------|---------|
| Orchestration multi-agents (>3 sous-agents) | bruce, blackemperor, lovecraft |
| Analyse exhaustive multi-fichiers | strange, sargeras, ed209 |
| Génération de specs/architectures complètes | tony, happy |
| Raisonnement socratique / argumentation | rodin |
| Débogage multi-fichiers profond | robocop |
| Reverse-engineering complet (design system, code) | agamotto |
| Orchestration native mobile (App Store / Play Store) | steve, fluke |

### `model: sonnet` — quand ?

Toutes les autres tâches : structurées, focalisées, répétables.

| Type de tâche | Agents |
|---------------|--------|
| Checkpoint, commit, sync | 2b3, shuri, friday |
| Diagnostic rapide | godspeed, gandalf |
| Audits spécialisés (a11y, perf, SEO) | 06, 07, 32, vision |
| Frontend (UI, QA, migration) | brique, ranma, frontend/* |
| Déploiement automatisé | deploy/*, test/* |
| Analyse de stack | analyze/* |
| Communication / sync externe | brigitte, bifrost |

---

## Attribution actuelle

### Agents `model: opus` (13)

| Agent | Fichier | Justification |
|-------|---------|---------------|
| robocop | `session/11-robocop.md` | Débogage multi-fichiers, root cause analysis |
| strange | `docs/16-strange.md` | Reverse doc exhaustif, analyse codebase entière |
| agamotto | `docs/17-agamotto.md` | Reverse design system complet (Figma + tokens) |
| blackemperor | `orchestrators/18-blackemperor.md` | Orchestrateur unifié, 4 modes, parallélisme |
| bruce | `orchestrators/25-bruce.md` | Point d'entrée principal, routage multi-agents |
| steve | `mobile/27-steve.md` | Orchestrateur Apple, multi-plateforme, App Store |
| sargeras | `audit/45-sargeras.md` | Audit omniscient, 10 axes, métriques quantitatives |
| rodin | `specials/46-rodin.md` | Interlocuteur socratique, raisonnement profond |
| lovecraft | `orchestrators/47-lovecraft.md` | Super-agent docs, orchestration vault + mémoire |
| fluke | `mobile/48-fluke.md` | Orchestrateur Android, Flutter/Kotlin, Google Play |
| happy | `mobile/49-happy.md` | Architecte API exhaustif, OpenAPI 3.1 |
| tony | `specials/50-tony.md` | Ingénieur en chef, brief → stack + archi |
| ed209 | `audit/52-ed209.md` | Audit sécurité, 10 axes, taint analysis, CWE/OWASP |

### Agents `model: sonnet` (tous les autres)

Tous les agents non listés ci-dessus : session/, docs/ (sauf 16/17), audit/ (sauf 45/52), frontend/*, analyze/*, deploy/*, test/*, vps/*, sync/, routines/, specials/ (sauf 46/50).

---

## Règles de gouvernance

1. **Toute nouvelle attribution opus** doit être justifiée dans ce fichier et dans `agents/CLAUDE.md` (section Model Distribution).
2. **Revue semestrielle** : vérifier que les agents opus justifient toujours leur coût (un agent peu utilisé peut descendre en sonnet).
3. **Pas de dérogation** pour les agents de tâches répétables/structurées — sonnet suffit et coûte moins cher.
4. **Mise à jour** : quand un nouveau modèle sort, mettre à jour le commentaire `# → dernier Claude Opus` ci-dessus uniquement (pas les fichiers agents).
