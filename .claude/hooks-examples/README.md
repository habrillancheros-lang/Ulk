# Hooks Examples

> Recettes de hooks Claude Code prêtes à copier dans `~/.claude/settings.json`.
> Ces fichiers ne sont **jamais activés automatiquement** — c'est intentionnel.

## Nouvelles fonctionnalités hooks (CC v2.1.85–89)

### Hooks conditionnels `if` (v2.1.85)

Conditionne un hook à une variable d'environnement ou une valeur. Évite des scripts
bash `if [ ... ]` dans la commande elle-même :

```json
{
  "hooks": {
    "PreToolUse": [{
      "matcher": "Bash",
      "if": "env:CI",
      "hooks": [{ "type": "command", "command": "echo 'CI context detected'" }]
    }]
  }
}
```

Syntaxes supportées : `"if": "env:VAR"` (variable définie), `"if": "env:VAR=value"` (valeur exacte).
Voir `conditional-hooks.json` pour un exemple complet.

### `defer` pour PreToolUse (v2.1.89)

Dans les sessions headless (`--headless`), un hook peut retourner `{"action": "defer"}`
pour **pauser la session** jusqu'à ce qu'un humain soit disponible, au lieu de bloquer ou échouer.
Utile pour les agents de nuit qui peuvent demander confirmation avant des actions critiques.

```json
{
  "type": "command",
  "command": "echo '{\"action\": \"defer\"}' # pause headless session"
}
```

### Nouvel event `PermissionDenied` (v2.1.89)

Se déclenche quand Claude Code refuse automatiquement une action (mode auto, permission
refusée). Permet de **logger ou alerter** les refus sans intervention manuelle :

```json
{
  "hooks": {
    "PermissionDenied": [{
      "matcher": "*",
      "hooks": [{
        "type": "command",
        "command": "echo \"[DENIED] $(date -u +%FT%TZ) tool=$CLAUDE_TOOL_NAME\" >> ~/.claude/denied.log"
      }]
    }]
  }
}
```

---

## Pourquoi des exemples et pas des hooks installés ?

Les hooks modifient le comportement de Claude Code à chaque session. Les installer
silencieusement serait intrusif. À la place, ulk fournit des recettes que tu copies
manuellement après les avoir lues.

## Hooks disponibles

| Fichier | Sujet | Quand l'utiliser |
|---|---|---|
| `memory-loop.json` | Boucle de mémoire automatique (vault Obsidian) | Tu utilises lovecraft (47) et tu veux que la capture/distribution se fasse automatiquement en début/fin de session |
| `simplify-ignore.json` + `simplify-ignore.sh` | Protection bloc-par-bloc contre `/simplify` (perf-critical, crypto, code manuellement optimisé) | Tu as du code qui ne doit jamais être touché par vision (05) ou 2b3 (08) Phase 4 |
| `conditional-hooks.json` | Exemples hooks conditionnels (`if`), `defer` headless, `PermissionDenied` | Tu veux utiliser les fonctionnalités hooks de CC v2.1.85+ |

## Installation

### Méthode 1 : copie via install.sh

```bash
./install.sh --with-memory-loop      # Memory loop (vault Obsidian)
./install.sh --with-simplify-hook    # Protection simplify-ignore
```

Cette commande copie les fichiers dans `~/.claude/hooks-examples/` (si tu n'es
pas en mode symlink). **Elle ne touche PAS à `~/.claude/settings.json`** — c'est à toi
de fusionner le bloc `hooks` dans tes settings.

### Méthode 2 : copie manuelle

1. Lire `memory-loop.json`
2. Comprendre ce que fait chaque hook (lis le `_comment`)
3. Copier le bloc `hooks` (sans le `_comment` ni `_install`) dans `~/.claude/settings.json`
4. Si tu as déjà un bloc `hooks`, fusionner les arrays par event (`SessionStart`, `Stop`, `PostToolUse`)

Exemple de fusion :

```json
{
  "hooks": {
    "SessionStart": [
      { "matcher": "*", "hooks": [ /* ton hook existant */ ] },
      { "matcher": "*", "hooks": [ /* hook ulk memory-loop */ ] }
    ]
  }
}
```

## Désactiver

Supprimer le bloc correspondant de `~/.claude/settings.json`. Aucun nettoyage ulk requis.

---

## `simplify-ignore` — Protection bloc contre `/simplify`

> Imported verbatim from [addyosmani/agent-skills](https://github.com/addyosmani/agent-skills) (MIT, ULK-048). Voir `agents/_shared/simplify-principles.md` pour la philosophie sous-jacente et `site/credits.md` pour l'attribution.

### Pourquoi

Le skill natif `/simplify` est puissant mais générique. Certains blocs de code **ne doivent jamais être simplifiés** :

- Code perf-critical manuellement tuné (unrolled loops, SIMD intrinsics)
- Crypto / compression / hashing (ordre d'opérations crucial)
- Workarounds contre des bugs plateforme (safari/IE11/node quirks)
- Code généré par un tool (protobuf, graphql codegen)
- Intentional verbosity (onboarding docs, step-by-step examples)

Le hook `simplify-ignore` permet de marquer ces blocs avec des annotations, et ils deviennent **invisibles au modèle** pendant que `/simplify` opère.

### Annotation syntax

```js
/* simplify-ignore-start: perf-critical */
// manually unrolled XOR — 3x faster than a loop
result[0] = buf[0] ^ key[0];
result[1] = buf[1] ^ key[1];
result[2] = buf[2] ^ key[2];
result[3] = buf[3] ^ key[3];
/* simplify-ignore-end */
```

Tous les styles de commentaires fonctionnent (`//`, `/*`, `#`, `<!--`). Multi-blocs par fichier OK. Les placeholders préservent la syntaxe du langage (ex: `# BLOCK_xxx` pour Python, `<!-- BLOCK_xxx -->` pour HTML).

### Comment ça marche

| Event | Action |
|---|---|
| `PreToolUse Read` | Backup du fichier, remplace les blocs avec `BLOCK_<hash>` in-place |
| `PostToolUse Edit\|Write` | Expand les placeholders, sauve la version avec les changes du model, re-filtre |
| `Stop` | Restore tous les fichiers depuis le backup |

Chaque bloc est content-hashed (8 hex chars via `shasum`/`sha1sum`). Cache projet-scoped dans `.claude/.simplify-ignore-cache/`.

### Installation

```bash
./install.sh --with-simplify-hook
```

Puis merger manuellement le bloc `hooks` de `simplify-ignore.json` dans `~/.claude/settings.json`.

**Important : ajouter `.claude/.simplify-ignore-cache/` à ton `.gitignore`** (ulk le fait pour toi si tu utilises `./install.sh --with-simplify-hook`).

### Crash recovery

Si Claude Code crashe sans déclencher le Stop hook, les fichiers sur disque peuvent garder des `BLOCK_<hash>`. Pour restaurer :

```bash
echo '{}' | bash .claude/hooks-examples/simplify-ignore.sh
```

Backups dans `.claude/.simplify-ignore-cache/` du projet.

### Limitations connues

- **Single-line blocks cachent la ligne entière.** Si `simplify-ignore-start` et `simplify-ignore-end` sont sur la même ligne que d'autre code, toute la ligne est cachée. Utiliser des lignes dédiées.
- **Comment suffix detection** : couvre `*/` et `-->` uniquement. ERB `%>`, Blade `--}}` non supportés. Utiliser `#` ou `//` dans ce cas.
- **Fallback expansion progressif, pas exact** : si le modèle altère le formatting d'un placeholder, le hook tente des matches progressivement simples (full → prefix+hash+suffix → hash-only). Le fallback hash-only peut laisser du cosmetic debris. Warning sur stderr.
- **File renaming** : si le modèle renomme un fichier via shell command, le nouveau fichier garde les placeholders. Backup sauvé comme `<old-filename>.recovered` au Stop.

### Dependencies

- `jq` (requis)
- `shasum` ou `sha1sum` (auto-détecté)
- Bash 3.2+

Vérifier via : `./tools/check-tools.sh`

## Référence

- Memory loop : `agents/_shared/memory-protocol.md`
- Simplify principles : `agents/_shared/simplify-principles.md`
- ULK-048 eval : `docs/analysis/addyosmani-skills-eval-2026-04.md`
