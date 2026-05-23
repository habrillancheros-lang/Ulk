# CI Guard — Patterns d'auto-fix

> Référence des patterns d'erreur détectables et auto-fixables par ci-guard (54).
> Classés par catégorie. Mise à jour : 2026-05-23.

---

## Catégorie : Build

| ID | Signal d'erreur | Fix automatique | Confiance |
|----|-----------------|-----------------|-----------|
| BUILD-001 | `error TS<NNN>: Cannot find module '…'` | Ajouter l'import manquant ou `npm install <pkg>` | haute |
| BUILD-002 | `error TS2345: Argument of type '…' is not assignable` | Corriger l'annotation de type ou le cast | haute |
| BUILD-003 | `SyntaxError: Unexpected token` | Corriger la syntaxe sur la ligne indiquée | haute |
| BUILD-004 | `Cannot find name '…'` | Ajouter l'import ou déclarer la variable | haute |
| BUILD-005 | `Module not found: Error: Can't resolve '…'` | `npm install <pkg>` ou corriger le chemin | haute |

## Catégorie : Tests

| ID | Signal d'erreur | Fix automatique | Confiance |
|----|-----------------|-----------------|-----------|
| TEST-001 | `expect(received).toBe(expected)` — assertion simple | Corriger la valeur attendue si évidente | faible |
| TEST-002 | `Cannot find module '…' from '…test…'` | Créer le mock ou corriger le chemin d'import | haute |
| TEST-003 | `Snapshot written` (premier run échoue) | Supprimer le snapshot obsolète (`--updateSnapshot`) | haute |
| TEST-004 | `Timeout - Async callback was not invoked within 5000ms` | Augmenter le timeout ou fixer l'async | faible |
| TEST-005 | `TypeError: <fn> is not a function` (mock manquant) | Ajouter le mock correspondant | haute |

## Catégorie : Lint

| ID | Signal d'erreur | Fix automatique | Confiance |
|----|-----------------|-----------------|-----------|
| LINT-001 | `no-unused-vars: '…' is defined but never used` | Supprimer la variable ou la préfixer `_` | haute |
| LINT-002 | `Trailing spaces` / `eol-last` | Corriger les espaces trailing, ajouter newline finale | haute |
| LINT-003 | `import/order` — mauvais ordre d'imports | Réordonner les imports selon la règle | haute |
| LINT-004 | `no-console` — `console.log` non autorisé | Supprimer le `console.log` | haute |
| LINT-005 | `prettier/prettier` — formatage incorrect | Lancer `npx prettier --write <fichier>` | haute |

## Catégorie : Deps (nouveaux — ULK-247)

| ID | Signal d'erreur | Fix automatique | Confiance |
|----|-----------------|-----------------|-----------|
| DEPS-001 | `npm ERR! ERESOLVE unable to resolve dependency tree` | Inspecter le lock file, proposer `--legacy-peer-deps` | faible |
| DEPS-002 | `lockfile conflict: …` (git merge sur lock file) | Régénérer le lock file (`npm install`, `yarn install`) | haute |
| DEPS-003 | `peer dep missing: <pkg>@<version>` | Ajouter la peer dep manquante | haute |
| DEPS-004 | `ENOENT: no such file or directory, open 'package-lock.json'` | Lancer `npm install` pour générer le lock file | haute |
| DEPS-005 | `[WARNING] Unresolved dependency: go get needed` | Lancer `go mod tidy` | haute |

## Catégorie : Config (nouveaux — ULK-247)

| ID | Signal d'erreur | Fix automatique | Confiance |
|----|-----------------|-----------------|-----------|
| CONFIG-001 | `Error: Input required and not supplied: <var>` (GH Actions) | Ajouter la variable manquante au workflow | faible |
| CONFIG-002 | `env variable <NAME> is not set` | Documenter dans `.env.example`, créer le secret GH si listé | faible |
| CONFIG-003 | `Error: ENOENT: no such file or directory, open '.env'` | Copier `.env.example` → `.env` dans le workflow | haute |
| CONFIG-004 | `Invalid workflow file: …` (YAML parse error) | Corriger la syntaxe YAML du workflow | haute |
| CONFIG-005 | `Permission denied` sur script shell | Ajouter `chmod +x <script>` dans le workflow | haute |

## Catégorie : Infra (non auto-fixable — log only)

| ID | Signal d'erreur | Action | Note |
|----|-----------------|--------|------|
| INFRA-001 | `Connection refused` / `ETIMEDOUT` | Logger "infra-transitoire" | Retry au prochain push |
| INFRA-002 | `rate limit exceeded` (npm, GitHub, etc.) | Logger "infra-rate-limit" | Attendre 1h |
| INFRA-003 | `Runner has run out of disk space` | Logger "infra-runner" | Contacter ops |
| INFRA-004 | `No runner matching` / `queued > 20min` | Logger "infra-runner-availability" | — |

---

## Multi-CI — Signaux spécifiques par plateforme (ULK-247)

### CircleCI

```
# Fichier config : .circleci/config.yml
# Logs : https://circleci.com/gh/<org>/<repo>/<build_id>
Signaux spécifiques :
  - "Error: No such config key" → erreur YAML orb/config
  - "OOM killer" → ajuster resource_class
  - "Cannot checkout: …" → problème de SSH key dans les settings CircleCI
```

### Netlify CI

```
# Fichier config : netlify.toml
# Logs : via interface web ou netlify CLI (netlify logs:deploy)
Signaux spécifiques :
  - "Build script returned non-zero exit code" → erreur dans [build] command
  - "Deploy failed: functions directory not found" → vérifier [functions] dans netlify.toml
  - "Missing required environment variable" → ajouter dans Netlify Dashboard > Environment
```

### Vercel CI

```
# Fichier config : vercel.json
# Logs : via gh ou vercel CLI (vercel logs <deployment-url>)
Signaux spécifiques :
  - "Function size too large" → optimiser les bundles serverless
  - "Build timeout" → simplifier le build ou passer au plan Pro
  - "DEPLOYMENT_NOT_FOUND" → vérifier le project ID dans vercel.json
```

### GitHub Actions

```
# Fichiers config : .github/workflows/*.yml
# Logs : gh run view <id> --log-failed
Signaux spécifiques :
  - "Resource not accessible by integration" → permissions manquantes dans le workflow
  - "Could not find ref: …" → branche de base introuvable
  - "The process '/usr/bin/git' failed with exit code 128" → problème de checkout
```
