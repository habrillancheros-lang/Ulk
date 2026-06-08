---
name: session-defaults
description: |
  Writes recommended token-economy env vars to ~/.claude/settings.json:
  CLAUDE_CODE_DISABLE_1M_CONTEXT=1 (forces 200K context on Opus 4.7/4.8, cheaper + earlier compact)
  CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80 (proactive compact at 80% vs overflow).
  Run once at setup. Idempotent — safe to re-run.
  Invoke with /session-defaults or "session defaults".
license: MIT
durability: compensatory
metadata:
  author: ulk
  version: "1.0.0"
  maintainer: izo
---

# /session-defaults — Optimisation token economy

Applique les variables d'environnement recommandées pour réduire le coût des sessions Claude Code longues (Opus 4.7/4.8 notamment).

## Pourquoi

Deux leviers indépendants, effet immédiat :

| Variable | Défaut | Avec session-defaults | Gain |
|----------|--------|----------------------|------|
| `CLAUDE_CODE_DISABLE_1M_CONTEXT` | `0` (1M actif sur Opus 4.7/4.8) | `1` (force 200K) | Compact auto à ~155K au lieu de ~820K — sessions plus courtes, cache prefix plus stable |
| `CLAUDE_AUTOCOMPACT_PCT_OVERRIDE` | `95`+ | `80` | Compact proactif avant la dérive, préserve la qualité des réponses |

Source : [Paweł Huryn — Claude Code's Limits Are Generous](https://x.com/PawelHuryn/status/2048170309396926577) · Boris Cherny (Anthropic).

## Étape 1 — Lire l'état actuel

```bash
SETTINGS="$HOME/.claude/settings.json"
if [ -f "$SETTINGS" ]; then
  echo "=== settings.json actuel ==="
  cat "$SETTINGS"
else
  echo "settings.json absent — sera créé"
fi
```

## Étape 2 — Appliquer les variables

Utiliser `python3` pour merger les variables dans `settings.json` de façon non-destructive (préserve toutes les clés existantes) :

```bash
SETTINGS="$HOME/.claude/settings.json"

python3 - <<'EOF'
import json, os, sys

settings_path = os.path.expanduser("~/.claude/settings.json")

# Lire l'existant ou partir d'un objet vide
if os.path.exists(settings_path):
    with open(settings_path, "r") as f:
        data = json.load(f)
else:
    data = {}

# S'assurer que la clé "env" existe
if "env" not in data:
    data["env"] = {}

# Variables à appliquer
vars_to_set = {
    "CLAUDE_CODE_DISABLE_1M_CONTEXT": "1",
    "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80"
}

changed = []
for key, value in vars_to_set.items():
    if data["env"].get(key) != value:
        data["env"][key] = value
        changed.append(f"  {key} = {value}")

# Écrire si changement
if changed:
    with open(settings_path, "w") as f:
        json.dump(data, f, indent=2)
        f.write("\n")
    print("✅ settings.json mis à jour :")
    for line in changed:
        print(line)
else:
    print("✅ Aucun changement — variables déjà configurées")

EOF
```

## Étape 3 — Vérifier

```bash
echo "=== settings.json après application ==="
cat "$HOME/.claude/settings.json" | python3 -m json.tool
```

## Étape 4 — Informer

Afficher le résumé suivant à l'utilisateur :

```
✅ session-defaults appliqué

Variables actives :
  CLAUDE_CODE_DISABLE_1M_CONTEXT = 1
    → Opus (4.7/4.8) : contexte 1M désactivé, force 200K
    → Compact auto se déclenche à ~155K (~80% de 200K)
    → Préfixe de cache plus stable, sessions moins coûteuses

  CLAUDE_AUTOCOMPACT_PCT_OVERRIDE = 80
    → Compact proactif à 80% (au lieu de l'overflow)
    → Préserve la qualité des réponses en fin de session

Ces paramètres s'appliquent à toutes les sessions Claude Code.
Redémarrer Claude Code pour les activer.

Recommandation complémentaire (Règle 5) :
  Geler outils et modèle au démarrage de session.
  Ne jamais ajouter/retirer un MCP ou utiliser /model mid-session
  → invalide le préfixe de cache (cache miss = 10× plus cher qu'un hit).
```

## Notes

- **Idempotent** : relancer la skill ne casse rien, elle merge.
- **Non-destructif** : toutes les autres clés de `settings.json` sont préservées.
- **Pas de restart automatique** : Claude Code doit être redémarré pour lire les nouvelles variables.
- **Désactiver** : retirer les deux clés de `settings.json` → `"env": {}`.
