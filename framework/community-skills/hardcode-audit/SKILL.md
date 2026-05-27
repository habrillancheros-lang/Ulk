---
name: hardcode-audit
description: Scan any codebase for hardcoded data — secrets, env-specific config, magic numbers, PII/fake data. Two modes: report (list file:line) and fix (AI-powered migration to .env / constants). Run /hardcode-audit for a full scan or /hardcode-audit:fix to auto-correct.
context: fork
---

# Hardcode Audit

Détecte et corrige les données hardcodées dans n'importe quel projet.

---

## `/hardcode-audit` — Audit complet

### Phase 0 — Scope

```bash
# Stack detection
ls package.json pyproject.toml Cargo.toml go.mod go.sum 2>/dev/null | head -5
git ls-files | grep -cE '\.(ts|tsx|js|jsx|py|go|rs|rb|java|kt|swift)$' 2>/dev/null
```

Dossiers exclus : `node_modules/`, `.git/`, `dist/`, `build/`, `*.lock`, `*.min.js`.

### Phase 1 — Scan des 4 types

Pour chaque fichier texte du projet :

**1.1 Secrets** (critique)
```bash
grep -rn --include='*.{ts,tsx,js,jsx,mjs,py,go,rs,rb,java,kt,swift,sh,env,yaml,yml,toml,json}' \
  -E '(password|passwd|secret|api_key|apikey|access_token|auth_token|private_key|client_secret|bearer)\s*[:=]\s*["\x27][^"\x27 ]{6,}["\x27]' \
  --exclude-dir={node_modules,.git,dist,build} . 2>/dev/null | grep -v '# nocheck'
```

**1.2 Config env-specific** (URLs, IPs, ports non-locaux)
```bash
grep -rn --include='*.{ts,tsx,js,jsx,py,go,yaml,yml,toml}' \
  -E 'https?://[a-z0-9.-]+\.[a-z]{2,}' \
  --exclude-dir={node_modules,.git,dist,build} . 2>/dev/null \
  | grep -viE '(localhost|127\.0\.0\.1|example\.(com|org)|placeholder)' \
  | grep -v '# nocheck'
```

**1.3 Magic numbers** (constantes anonymes ≥ 1000)
```bash
grep -rn --include='*.{ts,tsx,js,jsx,py,go,rs,java,kt}' \
  -E '=\s*[0-9]{4,}[^0-9.]' \
  --exclude-dir={node_modules,.git,dist,build} . 2>/dev/null \
  | grep -viE '(year|(19|20)[0-9]{2}|port\s*=\s*(80|443|3000|8080|5432)|timeout|version|[0-9]{4}-[0-9]{2})' \
  | grep -v '# nocheck'
```

**1.4 PII / fake data** (emails, numéros)
```bash
grep -rn --include='*.{ts,tsx,js,jsx,py,go,sql,json,yaml}' \
  -E '[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}' \
  --exclude-dir={node_modules,.git,dist,build} . 2>/dev/null \
  | grep -viE '(example\.(com|org)|@test\.|placeholder|noreply@|@domain)' \
  | grep -v '# nocheck'
```

### Phase 2 — Rapport

Grouper par type et sévérité :

```
HARDCODE AUDIT — <projet> — <date>
==================================

🔴 SECRETS (N)
  src/config.ts:42  — api_key = "sk-abc..."
  .env.example:8    — DATABASE_URL = "postgres://..."

🔴 CONFIG ENV (N)
  src/api/client.ts:15 — baseUrl = "https://api.prod.example.com"

🔴 MAGIC NUMBERS (N)
  src/auth/session.ts:7 — const SESSION_TTL = 86400

🔴 PII (N)
  tests/fixtures.ts:23 — email: "john.doe@company.com"

TOTAL : N issues dans N fichiers
Bypass disponible : ajouter "# nocheck" en fin de ligne
Pour corriger : /hardcode-audit:fix
```

---

## `/hardcode-audit:fix` — Correction AI-powered

Pour chaque issue détectée :

### Secrets et config → migrer vers .env

1. Lire le fichier `.env`, `.env.example`, `.env.local` existant (ou le créer)
2. Extraire la valeur vers une variable d'environnement nommée
3. Remplacer dans le code source par `process.env.VAR_NAME` (JS/TS), `os.environ['VAR_NAME']` (Python), `os.Getenv("VAR_NAME")` (Go), etc.
4. Ajouter la clé dans `.env.example` avec une valeur de placeholder
5. Vérifier que `.env` est dans `.gitignore`

**Exemple JS/TS :**
```
AVANT : const apiKey = "sk-abc123..."
APRÈS : const apiKey = process.env.API_KEY ?? (() => { throw new Error("API_KEY manquante") })()
.env.example : API_KEY=sk-xxxxxxxx
```

### Magic numbers → constantes nommées

Créer ou enrichir un fichier `constants.ts` / `config.py` / `const.go` :
```
AVANT : const ttl = 86400
APRÈS : import { SESSION_TTL_SECONDS } from './constants'
        // constants.ts : export const SESSION_TTL_SECONDS = 86400 // 24h
```

### PII / fake data → fixtures propres

Remplacer par des générateurs ou des placeholders :
```
AVANT : email: "john.doe@company.com"
APRÈS : email: "user@example.com"   // ou faker.email() si faker est disponible
```

### Validation finale

```bash
# Re-lancer le scan — doit retourner 0 issues
/hardcode-audit
```

---

## `/hardcode-audit:install` — Installer le hook pre-commit

Installe `hardcode-check.sh` comme hook pre-commit dans le projet courant.

```bash
# Chercher le hook dans ulk ou le télécharger
HOOK_SRC="${ULK_PATH:-$HOME/.claude}/scripts/hooks/hardcode-check.sh"
if [ ! -f "$HOOK_SRC" ]; then
  echo "⚠️  Hook source non trouvé. Télécharger depuis ulk ou copier manuellement."
  exit 1
fi

cp "$HOOK_SRC" .git/hooks/hardcode-check.sh
chmod +x .git/hooks/hardcode-check.sh

# Intégrer dans le pre-commit existant ou créer
if [ -f .git/hooks/pre-commit ]; then
  echo 'sh "$(git rev-parse --show-toplevel)/.git/hooks/hardcode-check.sh"' >> .git/hooks/pre-commit
else
  cp "$HOOK_SRC" .git/hooks/pre-commit
  chmod +x .git/hooks/pre-commit
fi

echo "✔ Hook hardcode-check installé dans .git/hooks/"
```

---

## Fichiers exclus par défaut

- `*.lock`, `*.min.js`, `*.min.css`
- `node_modules/`, `.git/`, `dist/`, `build/`, `coverage/`
- `*.test.*`, `*.spec.*` — les tests peuvent contenir des données fictives avec `# nocheck`
- `.env.example` — fichier de template attendu, valeurs placeholder

## Pragma bypass

Ajouter en fin de ligne pour bypasser une règle :
```
const MAX_RETRIES = 5000 // limite réseau # nocheck
```
