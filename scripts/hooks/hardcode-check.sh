#!/usr/bin/env bash
# hardcode-check — détecte les données hardcodées avant commit (mode strict)
# Bypass ligne : # nocheck  ou  # hardcode-ok  en fin de ligne
# Aucune dépendance externe — shell POSIX pur

RED='\033[0;31m'; BOLD='\033[1m'; NC='\033[0m'

STAGED=$(git diff --staged --name-only --diff-filter=ACMRT 2>/dev/null)
[ -z "$STAGED" ] && exit 0

ISSUES=0

# Extensions analysées (fichiers texte uniquement)
TEXT_EXT='\.(ts|tsx|js|jsx|mjs|cjs|py|go|rs|rb|java|kt|swift|c|cpp|h|sh|env|yaml|yml|json|toml|ini|cfg|conf|xml|html|sql|svelte|vue|php|cs|dart)$'

flag() {
  printf "${RED}🔴 %-7s${NC} %s:%s\n    %s\n" "$1" "$2" "$3" "$4"
  ISSUES=$((ISSUES + 1))
}

check_file() {
  local file="$1"
  echo "$file" | grep -qE "$TEXT_EXT" || return 0
  [ -f "$file" ] || return 0
  # Fichiers registre/données légitimes : URLs intentionnelles, pas des configs hardcodées
  echo "$file" | grep -qE '(site/src/data/credits\.json|framework/credits/credits-manual\.json|framework/skills-sources\.json|framework/tools/cli-registry\.json|framework/cli/internal/installer/catalog\.go|biome\.json)' && return 0
  # Fichiers exemples/hooks : métadonnées upstream (_upstream, _credit), pas des configs opérationnelles
  echo "$file" | grep -qE '\.claude/hooks-examples/' && return 0
  # Fichiers vendeur/tiers : plugins Obsidian, exports multi-LLM (.gemini, .vibe)
  echo "$file" | grep -qE '(docs/\.obsidian/plugins/|framework/cli/\.gemini/|framework/cli/\.vibe/)' && return 0

  local lineno=0
  while IFS= read -r line; do
    lineno=$((lineno + 1))

    # Bypass pragma : # nocheck  ou  # hardcode-ok  ou  // nocheck  (Go/JS)
    echo "$line" | grep -qiE '(#|//)\s*(nocheck|hardcode-ok)' && continue

    # Déclaration JSON Schema (`"$schema": "http://json-schema.org/..."`) :
    # URL de spec normative, jamais une config/secret hardcodé.
    echo "$line" | grep -qE '"\$schema"\s*:' && continue

    # --- SECRETS : mot-clé + valeur non-vide entre quotes ---
    if echo "$line" | grep -qiE \
      '(password|passwd|pwd|secret|api_key|apikey|api_secret|access_token|auth_token|private_key|client_secret|bearer)\s*[:=]\s*["\x27][^"\x27 ]{6,}["\x27]'; then
      flag "SECRET" "$file" "$lineno" "$(echo "$line" | sed 's/["\x27][^"\x27]*["\x27]/[REDACTED]/g')"

    # --- TOKENS : patterns connus (OpenAI, GitHub, AWS, Google) ---
    elif echo "$line" | grep -qE \
      '(sk-[a-zA-Z0-9]{20,}|ghp_[a-zA-Z0-9]{36,}|ghs_[a-zA-Z0-9]{36,}|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{35})'; then
      flag "TOKEN" "$file" "$lineno" "$(echo "$line" | sed 's/[a-zA-Z0-9_-]\{20,\}/[REDACTED]/g')"

    # --- CLÉ PRIVÉE PEM ---
    elif echo "$line" | grep -q 'BEGIN.*PRIVATE KEY'; then # nocheck
      flag "PRIVKEY" "$file" "$lineno" "[clé privée détectée]"

    # --- CONFIG ENV : URLs hardcodées (hors localhost / exemples) ---
    # Tester si la ligne est un commentaire pur (commence par // ou #)
    elif echo "$line" | grep -qE 'https?://[a-z0-9.-]+\.[a-z]{2,}[/"\x27 ]'; then
      echo "$line" | grep -qiE '^\s*(//|#|--|\*)' && continue
      echo "$line" | grep -qiE \
        '(localhost|127\.0\.0\.1|example\.(com|org|net)|placeholder|docs\.|readme)' && continue
      flag "URL" "$file" "$lineno" "$(echo "$line" | head -c 120)"

    # --- CONFIG ENV : IP publiques hardcodées ---
    elif echo "$line" | grep -qE '\b([0-9]{1,3}\.){3}[0-9]{1,3}\b'; then
      echo "$line" | grep -qiE '^\s*(//|#|--|\*)' && continue
      echo "$line" | grep -qE \
        '(127\.0\.0\.1|0\.0\.0\.0|255\.255\.255|192\.168\.|^10\.|172\.(1[6-9]|2[0-9]|3[0-1])\.)' && continue
      flag "IP" "$file" "$lineno" "$(echo "$line" | head -c 120)"

    # --- PII / FAKE DATA : emails réels (hors placeholders) ---
    elif echo "$line" | grep -qE '[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}'; then
      echo "$line" | grep -qiE '^\s*(//|#|--|\*)' && continue
      echo "$line" | grep -qiE \
        '(example\.(com|org)|@test\.|placeholder|noreply@|@anthropic|@domain|user@example|admin@example)' && continue
      flag "PII" "$file" "$lineno" "$(echo "$line" | head -c 120)"

    # --- MAGIC NUMBERS : assignation directe > 999 (hors constantes nommées courantes) ---
    elif echo "$line" | grep -qE '=\s*[0-9]{4,}[^0-9.]'; then
      echo "$line" | grep -qiE '^\s*(//|#|--|\*)' && continue
      echo "$line" | grep -qiE \
        '(version|(19|20)[0-9]{2}|[0-9]{4}-[0-9]{2}|port\s*=\s*(80|443|3000|3001|4000|5000|5432|6379|8080|8443|27017|9200)|(timeout|delay|limit|max|min|size|count|ttl|rate)\s*=\s*(1000|3000|5000|10000|60000|86400|3600|1800))' && continue
      flag "MAGIC" "$file" "$lineno" "$(echo "$line" | head -c 120)"
    fi

  done < "$file"
}

printf "\n${BOLD}hardcode-check${NC} — scan pré-commit...\n"

for f in $STAGED; do
  check_file "$f"
done

if [ "$ISSUES" -gt 0 ]; then
  printf "\n${RED}${BOLD}✖ %d valeur(s) hardcodée(s) détectée(s)${NC}\n" "$ISSUES"
  printf "  → Déplacer dans .env / constantes, ou ajouter ${BOLD}# nocheck${NC} en fin de ligne.\n\n"
  exit 1
fi

printf "✔ Aucune donnée hardcodée\n\n"
exit 0
