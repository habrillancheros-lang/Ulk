---
title: "Rapport Astride — Audit install.sh & processus environnants"
type: report
category: install
date: 2026-04-15
tags: [astride, install, audit]
agent: "astride (40)"
status: active
---

# Rapport Astride — Audit install.sh & processus environnants
> 2026-04-15 · Mode : consultant sarcastique & lucide

---

## Verdict de première ligne

L'installation d'ulk fonctionne. Dans le sens où une Twingo de 2003 démarre encore.
Elle vous amène à destination — à condition de ne pas regarder sous le capot.

J'ai regardé sous le capot.

---

## 1. Le Monolithe (install.sh, 1002 lignes)

Ah. Mille deux lignes pour un script shell.

C'est pas un installateur, c'est un roman. Un roman avec cinq personnages —
install, uninstall, check, verify, help — qui cohabitent dans un appartement
bien trop petit et partagent les mêmes meubles.

**Le constat** : Le fichier fait cinq choses distinctes, toutes dans le même fichier,
toutes entremêlées. Une fonction de wizard de 150 lignes. Des helpers d'install
de skills en inline. La détection d'environnement en gum. La désinstallation.
Le tout dans le même `case "$MODE"`.

**Mon conseil** : Cinq commandes = cinq fichiers. `lib/install.sh`, `lib/uninstall.sh`,
`lib/wizard.sh`, `lib/verify.sh`, `lib/check.sh`. Un `install.sh` racine de
30 lignes qui dispatch. Lisible par un humain. Maintenable. Actuel.

**La chute** : Pour un toolkit qui se targue de bonnes pratiques de développement,
l'installateur ressemble à ce que le toolkit est censé prévenir. On peut apprécier l'ironie.
On peut.

---

## 2. `_has_explicit_opts()` — Le Chef-d'Œuvre Fragile

```bash
[ "$OPT_VPS$OPT_TEAMS$OPT_ADDY$OPT_A11Y$OPT_MEMORY$OPT_OBSIDIAN$OPT_FIGMA_MCP$OPT_NOTHING" \
  != "falsefalsefalsefalsefalsefalsefalsefalse" ]
```

Permettez. Je dois m'arrêter un instant.

Quelqu'un a décidé — délibérément, en pleine conscience — de concaténer
huit chaînes "false" et de les comparer à "falsefalsefalsefalsefalsefalsefalsefalse".
Huit "false". Collées. Sans espace. Sans séparateur. Juste... collées.

**Fragilité documentée** : Si l'on ajoute un neuvième flag (par exemple `OPT_PROFILES` pour ULK-081),
il faut penser à ajouter un neuvième "false" à la chaîne magique.
Ce n'est pas du code, c'est un piège à mainteneurs.

**Mon conseil** :
```bash
_has_explicit_opts() {
  [ "$OPT_VPS" = true ] || [ "$OPT_TEAMS" = true ] || [ "$OPT_ADDY" = true ] ||
  [ "$OPT_A11Y" = true ] || [ "$OPT_MEMORY" = true ] || [ "$OPT_OBSIDIAN" = true ] ||
  [ "$OPT_FIGMA_MCP" = true ] || [ "$OPT_NOTHING" = true ]
}
```

Court. Lisible. Extensible. Gratuit.

**La chute** : Cela fonctionne. Évidemment cela fonctionne. Le kebab aussi c'est mangeable.
On mérite mieux.

---

## 3. `install-remote.sh` — L'Optimiste Sans Filet

```bash
BRANCH="main"
curl -sL "https://github.com/$REPO/archive/$BRANCH.tar.gz" | tar xz -C "$TMP_DIR"
```

Toujours `main`. Pas de version. Pas de hash. Pas de vérification d'intégrité.

**Le problème** : Si je pousse un commit cassé sur main un mardi à 14h,
tous ceux qui feront `curl ... | bash` à 14h01 obtiennent une installation brisée.
Sans message d'erreur utile. Sans possibilité de rollback. Juste le chaos.

**Deuxième problème** : `set -e` uniquement. `install.sh` utilise `set -euo pipefail`.
`install-remote.sh` s'arrête moins proprement sur les variables non définies.
C'est une incohérence de contrat.

**Mon conseil** :
1. Passer un tag de version en paramètre optionnel : `VERSION="${1:-$(curl -s api.github.com/.../latest | jq -r .tag_name)}"` puis `BRANCH="refs/tags/v${VERSION}"`
2. Ajouter `set -euo pipefail` en cohérence avec install.sh

**La chute** : Le script qui expose ulk au monde extérieur est le moins rigoureux.
C'est comme mettre le maître d'hôtel débutant à l'accueil et garder le chef en cuisine.

---

## 4. `cmd_uninstall()` — Le Nettoyeur Partiel

L'uninstall supprime 9 catégories de fichiers. C'est très bien.
Il en oublie 3. C'est moins bien.

### Bug 1 : `context-audit` n'est jamais désinstallé

L'install place la skill dans `$SKILLS_DIR/context-audit` (sans préfixe).
L'uninstall cherche des patterns : `ulk-*`, `swift-*`, `flutter-*`, `figma-*`,
`addy-*`, `nothing-*`, `kepano-*`, `a11y-*`.

`context-audit` ne correspond à aucun de ces patterns.
Il reste sur le disque après désinstallation.
Pour toujours.

### Bug 2 : Memory loop hooks non supprimés

`_enable_memory_loop()` copie `.claude/hooks-examples/memory-loop.json`
vers `~/.claude/hooks/memory-loop.json`. L'uninstall n'y touche pas.

### Bug 3 : Agent Teams non nettoyé

`_enable_teams()` écrit dans `~/.claude/settings.local.json`.
L'uninstall ne retire pas la clé `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS`.

**Mon conseil** : Trois lignes dans `cmd_uninstall()` :

```bash
# context-audit (sans préfixe)
[ -d "$SKILLS_DIR/context-audit" ] && run rm -rf "$SKILLS_DIR/context-audit"

# Memory loop
[ -f "$CLAUDE_DIR/hooks/memory-loop.json" ] && run rm -f "$CLAUDE_DIR/hooks/memory-loop.json"

# Agent Teams (via python3 — symétrique à _enable_teams)
```

**La chute** : "Clean uninstall" est écrit nulle part, certes. Mais laisser des fichiers orphelins
après désinstallation, c'est la signature d'un script qui n'a été testé qu'à l'install.

---

## 5. `cmd_verify()` — L'Audit de 6 Points

```
✓ Commands dir
✓ bruce.md
✓ godspeed.md
✓ Subagents (N memory agents)
✓ Skills (N skills)
✓ Version
```

Six vérifications pour une installation qui installe 17+ skill folders,
configure optionnellement Figma MCP, Agent Teams, et des hooks.

**Le problème 1** : `n_skills=$(ls -d "$SKILLS_DIR"/ulk-*/ ...)` compte uniquement les skills
préfixées `ulk-`. Les 7 Figma (préfixe `figma-`), 7 Swift (`swift-`), 2 Flutter (`flutter-`),
et `context-audit` ne sont **pas comptés**. L'affichage `"3 skills"` est techniquement juste
et pratiquement mensonger.

**Le problème 2** : Figma MCP, Agent Teams, Memory loop — aucun vérifié.
Si vous avez installé avec `--with-figma-mcp` et que ça a échoué silencieusement,
`--verify` vous dira que tout va bien.

**Le problème 3** : Node.js et Claude CLI ne sont pas vérifiés.
Ce sont les deux dépendances marquées `[requis]` dans le wizard.
Un `--verify` sans vérifier les prérequis, c'est contrôler le gilet de sauvetage
sans vérifier le parachute.

**Mon conseil** : Ajouter 6 vérifications supplémentaires :
- Community skills count (figma + swift + flutter + context-audit)
- Figma MCP configured (si présent dans settings)
- Agent Teams flag (si présent)
- Memory loop hooks (si présent)
- Node.js available
- Claude CLI available

**La chute** : `--verify` devrait être la commande qu'on peut lancer pour être *sûr*
que tout fonctionne. Actuellement c'est la commande qu'on lance pour se *rassurer*.
Ce n'est pas la même chose.

---

## 6. Memory Loop — La Friction Assumée

```bash
printf "  ${OK}  %-14s ${D}hooks installed (merge into settings.json manually)${NC}\n" "Memory loop"
```

"Merge into settings.json manually."

Donc l'utilisateur lance `./install.sh --with-memory-loop`, voit un `✓ Memory loop — hooks installed`,
pense que c'est fini... et la fonctionnalité ne marche pas jusqu'à ce qu'il ouvre manuellement
deux fichiers JSON et fasse un merge à la main.

C'est un `✓` menteur. Il installe le fichier source. Pas la fonctionnalité.

**Mon conseil** : Soit `_enable_teams()` mais pour les hooks — parser et merger `settings.json`
avec python3 (déjà utilisé pour Teams). Soit changer le `✓` en `○` et le message en
`"hook file installed — manual merge required (see docs/guides/memory-loop.md)"`.

La vérité, même inconfortable, est préférable à la fausse victoire.

---

## 7. Bundling par Défaut — La Question Rhétorique

17 skills installées par défaut :
- 7 Figma (design → code)
- 7 Swift (iOS/macOS development)
- 2 Flutter (mobile cross-platform)
- 1 context-audit

Pour un développeur Python qui fait du FastAPI.

**Le constat** : L'audience principale d'ulk est le développeur web moderne.
Les 7 skills Swift représentent 38,986 lignes vendored pour une minorité d'utilisateurs.
Elles sont bundlées. Les 4 skills a11y (RAWeb/RAAM) qui pourraient servir à beaucoup plus
sont opt-in.

C'est un paradoxe de priorisation documenté (ULK-085, en backlog P3).

**Mon conseil** : L'ULK-081 (profils d'installation `--profile web|ios|mobile|full`)
mérite de monter en priorité. `--profile web` par défaut. `--profile ios` pour les
développeurs Apple. Obvious. Longtemps attendu.

**La chute** : Chacun ses 17 skills par défaut. C'est généreux. Dans un sens ethnographique.

---

## 8. Ce Qui Fonctionne Bien (Oui, Ça Arrive)

Je ne suis pas injuste. Contrairement aux apparences.

- **`set -euo pipefail`** — Correct. Rigoureux. Rare dans les scripts shell amateurs.
- **`gum spin + fichier temp`** — La correction ULK-061 (double exécution éliminée) est propre.
- **`_gum_ok()`** — Vérifie la disponibilité de gum ET la connexion à un TTY. Intelligent.
- **`warn()`** — Non-fatal, loggé proprement. Pas de `|| true` aveugle.
- **`run()`** — Abstraction dry-run impeccable. Simple. Efficace.
- **`_configure_figma_mcp()`** — Vérifie si déjà configuré avant d'agir. Idempotent.
- **`exec bash "$SOURCE_DIR/install.sh" "$@"`** dans install-remote.sh — Le `exec` transmet correctement les arguments. C'est bien.

Voilà. C'était inconfortable. On continue.

---

## Scorecard

| Composant | Note | Verdict |
|-----------|------|---------|
| install.sh structure | 5/10 | Monolithe fonctionnel |
| `_has_explicit_opts()` | 3/10 | Fragile par conception |
| install-remote.sh | 4/10 | Sans version pinning |
| cmd_uninstall() | 6/10 | 3 orphelins oubliés |
| cmd_verify() | 4/10 | Comptage trompeur |
| Memory loop UX | 5/10 | Fausse confirmation |
| Bundling policy | 5/10 | Paradoxe non résolu |
| Qualité shell globale | 7/10 | `set -euo pipefail`, helpers propres |

**Score global : 5.5/10**

C'est passable. Dans le sens scolaire du terme — on n'est pas renvoyé de l'école.
Mais on ne mérite pas les félicitations du jury.

---

## Actions Recommandées (par priorité)

### Critiques (bugs)
1. **Fixer `cmd_uninstall()`** — Ajouter suppression de `context-audit`, memory-loop hooks, et clé Teams dans settings.local.json
2. **Fixer `cmd_verify()` skills count** — Compter toutes les familles de skills, pas seulement `ulk-*`

### Importantes
3. **Remplacer `_has_explicit_opts()`** — 8 conditions `||` au lieu de concaténation magique
4. **Memory loop** — Soit merger automatiquement, soit avertissement honnête sans faux `✓`
5. **install-remote.sh** — Ajouter version pinning + `set -euo pipefail`

### À planifier
6. **ULK-081** — Profils d'installation (`--profile web|ios|mobile|full`) — remonter de P3 à P2
7. **cmd_verify()** amélioré — Vérifier dépendances requises (Node, Claude CLI) + optionelles configurées
8. **Décomposition install.sh** — `lib/*.sh` + dispatcher de 30 lignes (refacto P3, à faire lors d'une prochaine session)

---

*Rapport Astride · Analyse install.sh & processus d'installation ulk*
*"Un installateur est la première impression qu'un outil donne de lui-même.*
*La première impression d'ulk, c'est un monolithe de 1002 lignes avec une concaténation de 'false'.*
*Heureusement, ce n'est pas la dernière impression."*
