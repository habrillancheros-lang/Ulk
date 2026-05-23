#!/usr/bin/env bash
# skills-radar-fetch.sh — Veille hebdomadaire des skills/plugins community Claude Code
#
# Usage :
#   ./framework/tools/skills-radar-fetch.sh [--since YYYY-MM-DD] [--output FILE] [--json]
#
# Prérequis : gh CLI (required), curl.md ou defuddle (recommandé)
# Sortie    : docs/skills-radar/YYYY-MM-DD-weekly.md (+ --json pour format machine)
#
# Scoring ulk (0-10) :
#   ≥50 stars OU activité <30j → +2 | MIT/Apache → +1 | EN/FR README → +1
#   Catégorie alignée → +3 | Pas doublon ulk → +2 | Auteur connu → +1

set -euo pipefail
TODAY=$(date +%Y-%m-%d)
SINCE="${SINCE:-$(date -v-7d +%Y-%m-%d 2>/dev/null || date -d '7 days ago' +%Y-%m-%d)}"
OUTPUT_DIR="docs/skills-radar"
OUTPUT_FILE="${OUTPUT_DIR}/${TODAY}-weekly.md"
VERBOSE=false

for arg in "$@"; do
  case "$arg" in
    --since=*)     SINCE="${arg#*=}" ;;
    --output=*)    OUTPUT_FILE="${arg#*=}" ;;
    --verbose)     VERBOSE=true ;;
    --help|-h)     sed -n '1,12p' "$0" | grep '^#' | sed 's/^# //'; exit 0 ;;
  esac
done

mkdir -p "$OUTPUT_DIR"

log()     { echo "$@"; }
verbose() { $VERBOSE && echo "  $*" || true; }

# ─── Vérifications ───────────────────────────────────────────────────────────

if ! command -v gh >/dev/null 2>&1; then
  echo "❌ gh CLI requis (brew install gh)"
  exit 1
fi

if ! gh auth status >/dev/null 2>&1; then
  echo "❌ gh non authentifié — gh auth login"
  exit 1
fi

log "🔍 skills-radar-fetch — période : $SINCE → $TODAY"
log ""

# ─── Agents/skills ulk existants (pour déduplication) ────────────────────────

KNOWN_SKILLS=(
  "figma" "swift" "flutter" "kepano" "obsidian"
  "ux-writing" "platform-design" "web-design-guidelines" "hue"
  "caveman" "tech-debt" "visual-explainer" "architecture-diagram"
  "context-audit" "symbols" "json-canvas" "defuddle"
  "kami" "logo-generator" "cwb-app-icon" "caveman-shrink"
  "laws-of-ux" "ux-movement" "lang-game" "shadcn"
  "neon-postgres" "docker-expert" "code-review-graph"
)

is_known() {
  local name
  name=$(echo "$1" | tr '[:upper:]' '[:lower:]')
  for k in "${KNOWN_SKILLS[@]}"; do
    [[ "$name" == *"$k"* ]] && return 0
  done
  return 1
}

# ─── Auteurs connus (bonus scoring) ──────────────────────────────────────────

KNOWN_AUTHORS=("kepano" "addyosmani" "anthropics" "anthropic" "vercel-labs"
               "vercel" "nicobailon" "content-designer" "ehmo" "coreyhaines31"
               "dominikmartn" "rogertinch" "ksimback" "simonw" "tw93" "jakedahn")

is_known_author() {
  local author
  author=$(echo "$1" | tr '[:upper:]' '[:lower:]')
  for a in "${KNOWN_AUTHORS[@]}"; do
    [[ "$author" == "$a" ]] && return 0
  done
  return 1
}

# ─── Catégories alignées ulk (bonus scoring) ─────────────────────────────────

ULK_CATEGORIES=("audit" "security" "token" "frontend" "docs" "design" "test"
                "deploy" "database" "monitoring" "ai" "llm" "claude" "skill")

is_aligned_category() {
  local desc
  desc=$(echo "$1 $2" | tr '[:upper:]' '[:lower:]')
  for cat in "${ULK_CATEGORIES[@]}"; do
    [[ "$desc" == *"$cat"* ]] && return 0
  done
  return 1
}

# ─── Scoring ─────────────────────────────────────────────────────────────────

score_repo() {
  local name="$1" stars="$2" updated="$3" license="$4" description="$5" owner="$6"

  local score=0

  # ≥50 stars OU activité < 30j
  local days_old=999
  if [ -n "$updated" ]; then
    local updated_epoch
    if date -j -f "%Y-%m-%dT%H:%M:%SZ" "$updated" +%s >/dev/null 2>&1; then
      updated_epoch=$(date -j -f "%Y-%m-%dT%H:%M:%SZ" "$updated" +%s 2>/dev/null)
    else
      updated_epoch=$(date -d "$updated" +%s 2>/dev/null || echo 0)
    fi
    days_old=$(( ($(date +%s) - updated_epoch) / 86400 ))
  fi
  [ "$stars" -ge 50 ] 2>/dev/null && score=$((score + 2)) || [ "$days_old" -lt 30 ] && score=$((score + 2)) || true

  # License
  local license_lc
  license_lc=$(echo "$license" | tr '[:upper:]' '[:lower:]')
  [[ "$license_lc" == "mit" || "$license_lc" == "apache"* ]] && score=$((score + 1)) || true

  # Langue (heuristique : si description en EN/FR → +1)
  [ -n "$description" ] && score=$((score + 1)) || true

  # Catégorie alignée ulk
  is_aligned_category "$name" "$description" && score=$((score + 3)) || true

  # Pas doublon
  is_known "$name" || score=$((score + 2))

  # Auteur connu
  is_known_author "$owner" && score=$((score + 1)) || true

  echo "$score"
}

# ─── Fetch GitHub topics ──────────────────────────────────────────────────────

TOPICS=("claude-code-skill" "claude-skill" "claude-agent" "claude-code-plugin")

log "📡 Fetching GitHub topics..."

for topic in "${TOPICS[@]}"; do
  verbose "  topic: $topic"
  raw=$(gh search repos --topic="$topic" --sort=updated --limit=20 \
    --json fullName,stargazersCount,updatedAt,description,owner 2>/dev/null || echo "[]")

  echo "$raw" | python3 -c "
import json, sys
repos = json.load(sys.stdin)
for r in repos:
    name = r.get('fullName','')
    stars = r.get('stargazersCount', 0)
    updated = r.get('updatedAt','')
    desc = (r.get('description') or '').replace('|','/')
    owner = r.get('owner',{}).get('login','')
    print(f'{name}|{stars}|{updated}||{desc}|{owner}')
" 2>/dev/null | while IFS='|' read -r name stars updated license desc owner; do
    [ -z "$name" ] && continue
    score=$(score_repo "$name" "$stars" "$updated" "$license" "$desc" "$owner")
    [ "$score" -ge 6 ] 2>/dev/null || continue
    echo "${name}|${stars}|${updated}|${license}|${desc}|${owner}|${score}|${topic}"
  done >> /tmp/skills-radar-$$.txt 2>/dev/null || true
done

# ─── Déduplication et tri ────────────────────────────────────────────────────

if [ -f "/tmp/skills-radar-$$.txt" ]; then
  # Dédupliquer par fullName, garder le score le plus haut
  sort -t'|' -k1,1 -k7,7rn /tmp/skills-radar-$$.txt | awk -F'|' '!seen[$1]++' | sort -t'|' -k7,7rn > /tmp/skills-radar-dedup-$$.txt
  rm -f /tmp/skills-radar-$$.txt
else
  touch /tmp/skills-radar-dedup-$$.txt
fi

CANDIDATE_COUNT=$(wc -l < /tmp/skills-radar-dedup-$$.txt | tr -d ' ')
log "  → $CANDIDATE_COUNT candidats score ≥ 6"
log ""

# ─── Génération du rapport ───────────────────────────────────────────────────

log "📝 Génération du rapport : $OUTPUT_FILE"

{
  echo "---"
  echo "type: skills-radar-report"
  echo "period: $SINCE → $TODAY"
  echo "candidates: $CANDIDATE_COUNT"
  echo "generated: $TODAY"
  echo "topics: ${TOPICS[*]}"
  echo "---"
  echo ""
  echo "# Skills-radar — semaine du $SINCE"
  echo ""
  echo "> Généré par \`framework/tools/skills-radar-fetch.sh\` · $TODAY"
  echo ""

  if [ "$CANDIDATE_COUNT" -eq 0 ]; then
    echo "Aucun candidat score ≥ 6 cette semaine."
    echo ""
    echo "---"
    echo "*Prochain scan recommandé : $(date -v+7d +%Y-%m-%d 2>/dev/null || date -d '+7 days' +%Y-%m-%d)*"
  else
    TOP3=$(head -3 /tmp/skills-radar-dedup-$$.txt)
    MENTIONS=$(sed -n '4,10p' /tmp/skills-radar-dedup-$$.txt)

    if [ -n "$TOP3" ]; then
      echo "## TOP candidats (à investiguer)"
      echo ""
      echo "$TOP3" | while IFS='|' read -r name stars updated license desc owner score topics; do
        echo "### \`$name\`"
        echo ""
        echo "- **Stars** : $stars"
        echo "- **Mise à jour** : ${updated:0:10}"
        echo "- **License** : ${license:-inconnue}"
        echo "- **Score ulk** : $score/10"
        echo "- **Topics** : $topics"
        echo "- **Description** : $desc"
        echo "- **Verdict** : SPIKE — vérifier manuellement"
        echo "- **Lien** : https://github.com/$name"
        echo ""
      done
    fi

    if [ -n "$MENTIONS" ]; then
      echo "## Mentions (score 6-7)"
      echo ""
      echo "$MENTIONS" | while IFS='|' read -r name stars _ _ desc _ score _; do
        echo "- [\`$name\`](https://github.com/$name) — $desc (${stars}★, ${score}/10)"
      done
      echo ""
    fi

    echo "## Actions recommandées"
    echo ""
    echo "1. Créer un ticket spike pour chaque TOP candidat non-connu"
    echo "2. Lancer \`/ulk:spike <repo>\` pour évaluation approfondie"
    echo "3. Si ADOPT : ajouter dans \`framework/skills-sources.json\` via \`ulk skills update\`"
    echo ""
    echo "---"
    echo ""
    echo "*Prochain scan : $(date -v+7d +%Y-%m-%d 2>/dev/null || date -d '+7 days' +%Y-%m-%d) · \`./framework/tools/skills-radar-fetch.sh\`*"
  fi
} > "$OUTPUT_FILE"

rm -f /tmp/skills-radar-dedup-$$.txt

log "✅ Rapport : $OUTPUT_FILE"
log ""

$VERBOSE && cat "$OUTPUT_FILE"
