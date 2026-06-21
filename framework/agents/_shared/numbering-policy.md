# Numbering Policy — ulk agent IDs

> Décision v7 (2026-06-21). Référence : `docs/backlog/2026-06-14-ARCH-agents-v2/CARD.md`.

## Principes

1. **Les IDs globaux sont permanents.** Un ID attribué à un agent archivé ne sera JAMAIS réutilisé — il reste lié à cet agent dans git history, docs, et les transcripts existants.

2. **Les trous (gaps) sont intentionnels.** Ne pas combler les gaps pour rester séquentiel. La densité n'est pas un objectif.

3. **Les IDs locaux (frontend/, vps/) ont leur propre espace.** Pas de collision avec les IDs globaux grâce au `uid` namespaced (ex. `frontend-01`, `vps-03`). Ces espaces peuvent se réutiliser librement en interne.

## État actuel (post-archivage 2026-06-09)

| Plage | État |
|-------|------|
| 0–76 | En usage ou historiquement réservés |
| 77 | Premier ID libre (jamais attribué) |
| 78–79 | Buffer (ne pas attribuer) |
| **80–99** | **Réservé pour les nouveaux agents v7+** |
| 100+ | Non alloué — à valider avant usage |

## Gaps connus (ne pas réutiliser)

`07, 09, 10, 12, 13, 14, 15, 19, 20, 22, 23, 26, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 42, 43, 44, 46, 51, 55, 63, 70`

Ces IDs appartiennent à des agents archivés. Les références dans les docs, commits et transcripts existants pointent vers ces agents archivés — les réutiliser créerait une ambiguïté permanente.

## Règle de gouvernance (v7+)

> **Un nouvel agent ne peut entrer que si un agent existant sort, ou si l'usage réel prouve un manque** (`_shared/agents-authoring.md` § Règle d'or).

Avant d'attribuer un ID 80+ :
1. Vérifier que l'agent n'est pas un mode d'un agent existant
2. Vérifier `ulk agents stats --usage` pour prouver le manque
3. Identifier l'agent sortant (archivage) ou la justification de croissance nette
4. Lancer `node framework/cheatheet/generate-registry.cjs` — exit(1) si collision

## Procédure d'attribution

```bash
# Vérifier le prochain ID libre dans la plage 80-99
node -e '
const r = require("./framework/agents/registry.json");
const used = new Set(r.agents.map(a => a.id).filter(Boolean));
for (let i = 80; i < 100; i++) {
  if (!used.has(i)) { console.log("Prochain disponible:", i); break; }
}
'

# Créer le fichier agent
# Nom : framework/agents/<catégorie>/NN-nom.md
# Puis régénérer le registry
node framework/cheatheet/generate-registry.cjs
```

## Mise à jour automatique

`agents-authoring.md` contient la section "Numérotation" avec le prochain ID libre. Ce fichier fait autorité pour l'authoring quotidien ; ce document fait autorité pour la politique longue durée.
