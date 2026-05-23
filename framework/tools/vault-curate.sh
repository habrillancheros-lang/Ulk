#!/usr/bin/env bash
# vault-curate.sh — Curation du vault mémoire ulk (docs/_memory/)
#
# Usage :
#   ./framework/tools/vault-curate.sh [--execute] [--threshold-days N] [--category CAT] [--verbose]
#
# Par défaut : mode --dry-run (simulation, aucune écriture).
# Passer --execute pour effectuer les modifications.
#
# Ce script est complémentaire à `lovecraft memory dream` (consolidation LLM).
# Il effectue les opérations mécaniques (archivage par date, déduplication par titre)
# sans LLM, utilisable en CI ou hook post-session.

set -euo pipefail

VAULT="${VAULT_DIR:-docs/_memory}"
ARCHIVE_DIR="${VAULT}/05-archive"
THRESHOLD_DAYS=90
DRY_RUN=true
VERBOSE=false
FILTER_CATEGORY=""
ARCHIVED=0
SKIPPED=0
TOTAL=0

# ─── Parsing args ────────────────────────────────────────────────────────────

for arg in "$@"; do
  case "$arg" in
    --execute)         DRY_RUN=false ;;
    --dry-run)         DRY_RUN=true ;;
    --verbose)         VERBOSE=true ;;
    --threshold-days=*) THRESHOLD_DAYS="${arg#*=}" ;;
    --category=*)      FILTER_CATEGORY="${arg#*=}" ;;
    --help|-h)
      sed -n '1,12p' "$0" | grep '^#' | sed 's/^# //'
      exit 0 ;;
  esac
done

# ─── Helpers ─────────────────────────────────────────────────────────────────

log() { echo "$@"; }
verbose() { $VERBOSE && echo "  $*" || true; }

dry_prefix() {
  $DRY_RUN && echo "[dry-run] " || echo ""
}

# Extraire un champ frontmatter YAML d'un fichier Markdown
frontmatter_get() {
  local file="$1" key="$2"
  # Chercher entre les deux --- du frontmatter
  awk '/^---$/{f++} f==1 && /^'"$key"':/{sub(/^'"$key"':[[:space:]]*/,""); print; exit} f==2{exit}' "$file" 2>/dev/null
}

# Calculer l'âge d'un fichier depuis sa date frontmatter (ou mtime si absent)
file_age_days() {
  local file="$1"
  local date_str
  date_str=$(frontmatter_get "$file" "date" 2>/dev/null || true)

  if [ -n "$date_str" ]; then
    # Calculer la différence en jours
    local file_epoch now_epoch
    if date -j -f "%Y-%m-%d" "$date_str" +%s >/dev/null 2>&1; then
      # macOS
      file_epoch=$(date -j -f "%Y-%m-%d" "$date_str" +%s 2>/dev/null)
    else
      # Linux
      file_epoch=$(date -d "$date_str" +%s 2>/dev/null || echo 0)
    fi
    now_epoch=$(date +%s)
    echo $(( (now_epoch - file_epoch) / 86400 ))
  else
    # Fallback : mtime du fichier
    if stat -f "%m" "$file" >/dev/null 2>&1; then
      # macOS
      local mtime
      mtime=$(stat -f "%m" "$file")
      echo $(( ($(date +%s) - mtime) / 86400 ))
    else
      # Linux
      echo $(( ($(date +%s) - $(stat -c "%Y" "$file")) / 86400 ))
    fi
  fi
}

# ─── Phase 1 : Validation ─────────────────────────────────────────────────────

if [ ! -d "$VAULT" ]; then
  echo "❌ Vault absent : $VAULT"
  echo "   Initialiser : lovecraft memory capture"
  exit 1
fi

mkdir -p "$ARCHIVE_DIR"
TODAY=$(date +%Y-%m-%d)

log ""
log "🗄️  vault-curate.sh — $TODAY"
log "   Vault    : $VAULT"
log "   Seuil    : $THRESHOLD_DAYS jours"
log "   Mode     : $($DRY_RUN && echo 'dry-run (simulation)' || echo 'EXECUTE')"
[ -n "$FILTER_CATEGORY" ] && log "   Catégorie: $FILTER_CATEGORY"
log ""

# ─── Phase 2 : Scan des catégories ───────────────────────────────────────────

CATEGORIES=(
  "01-rules"
  "03-lessons"
  "04-patterns"
  "07-mistakes"
  "08-insights"
  "09-research"
  "10-agents"
  "11-decisions"
  "12-spikes"
  "13-ops"
)

# Créer les catégories ulk manquantes
for cat in "${CATEGORIES[@]}"; do
  dir="$VAULT/$cat"
  if [ ! -d "$dir" ]; then
    if $DRY_RUN; then
      verbose "$(dry_prefix)mkdir -p $dir"
    else
      mkdir -p "$dir"
      verbose "✅ Créé : $dir"
    fi
  fi
done

# ─── Phase 3 : Archivage des entrées obsolètes ───────────────────────────────

log "📦 Phase 3 : Archivage (entrées > $THRESHOLD_DAYS jours)"
log ""

for cat_dir in "$VAULT"/*/; do
  cat_name=$(basename "$cat_dir")
  [ "$cat_name" = "05-archive" ] && continue
  [ -n "$FILTER_CATEGORY" ] && [ "$cat_name" != "$FILTER_CATEGORY" ] && continue

  for file in "$cat_dir"*.md "$cat_dir"*.yaml; do
    [ -f "$file" ] || continue
    [ "$(basename "$file")" = "00-MOC.md" ] && continue

    TOTAL=$((TOTAL + 1))
    age=$(file_age_days "$file")
    confidence=$(frontmatter_get "$file" "confidence" 2>/dev/null || echo "50")
    title=$(frontmatter_get "$file" "title" 2>/dev/null || basename "$file")

    verbose "  $cat_name/$(basename "$file") — ${age}j — confidence:${confidence:-?}"

    # Archiver si : âge > seuil ET confidence ≤ 20 (floor du decay)
    should_archive=false
    if [ "$age" -gt "$THRESHOLD_DAYS" ] && [ "${confidence:-50}" -le 20 ]; then
      should_archive=true
    fi

    # Archiver aussi si : âge > 2× seuil (indépendamment du confidence)
    if [ "$age" -gt $((THRESHOLD_DAYS * 2)) ]; then
      should_archive=true
    fi

    if $should_archive; then
      dest="$ARCHIVE_DIR/${TODAY}-$(basename "$file")"
      if $DRY_RUN; then
        log "  $(dry_prefix)archiver : $cat_name/$(basename "$file") → 05-archive/ [${age}j, conf:${confidence:-?}]"
      else
        cp "$file" "$dest"
        rm "$file"
        log "  ✅ Archivé : $(basename "$file") → 05-archive/"
      fi
      ARCHIVED=$((ARCHIVED + 1))
    else
      SKIPPED=$((SKIPPED + 1))
    fi
  done
done

# ─── Phase 4 : Déduplication par titre ───────────────────────────────────────

log ""
log "🔍 Phase 4 : Déduplication (titres identiques)"
log ""

SEEN_TITLES=()
DUPLICATES=0

for cat_dir in "$VAULT"/*/; do
  cat_name=$(basename "$cat_dir")
  [ "$cat_name" = "05-archive" ] && continue

  for file in "$cat_dir"*.md; do
    [ -f "$file" ] || continue
    [ "$(basename "$file")" = "00-MOC.md" ] && continue

    title=$(frontmatter_get "$file" "title" 2>/dev/null | tr '[:upper:]' '[:lower:]' | tr -s ' ' | xargs)
    [ -z "$title" ] && continue

    # Vérifier si déjà vu
    is_dup=false
    for seen in "${SEEN_TITLES[@]:-}"; do
      [ "$seen" = "$title" ] && is_dup=true && break
    done

    if $is_dup; then
      DUPLICATES=$((DUPLICATES + 1))
      if $DRY_RUN; then
        log "  $(dry_prefix)doublon détecté : $cat_name/$(basename "$file") [\"$title\"]"
      else
        dest="$ARCHIVE_DIR/${TODAY}-dup-$(basename "$file")"
        cp "$file" "$dest"
        rm "$file"
        log "  ✅ Doublon archivé : $(basename "$file")"
      fi
    else
      SEEN_TITLES+=("$title")
    fi
  done
done

# ─── Phase 5 : Rebuild MOC ───────────────────────────────────────────────────

log ""
log "📋 Phase 5 : Reconstruction 00-MOC.md"

MOC_FILE="$VAULT/00-MOC.md"
ENTRY_COUNT=0

if $DRY_RUN; then
  log "  $(dry_prefix)réécrire $MOC_FILE"
else
  {
    echo "---"
    echo "title: Memory Vault — ulk"
    echo "type: meta"
    echo "category: meta"
    echo "date: $TODAY"
    echo "tags: [moc, memory]"
    echo "---"
    echo ""
    echo "# Memory Vault — ulk"
    echo ""
    echo "> Mis à jour : $TODAY via vault-curate.sh"
    echo ""
    echo "## Navigation"
    echo ""

    # Catégories avec descriptions
    declare -A CAT_LABELS
    CAT_LABELS=(
      ["01-rules"]="Règles — conventions et contraintes strictes"
      ["03-lessons"]="Lessons — apprentissages post-implémentation"
      ["04-patterns"]="Patterns — patterns récurrents recommandés"
      ["07-mistakes"]="Mistakes — erreurs à éviter / anti-patterns"
      ["08-insights"]="Insights — insights techniques et produit"
      ["09-research"]="Research — explorations, benchmarks, spikes"
      ["10-agents"]="Agents — learnings spécifiques aux agents ulk"
      ["11-decisions"]="Decisions — décisions architecturales et produit"
      ["12-spikes"]="Spikes — résultats de spikes de recherche ulk"
      ["13-ops"]="Ops — apprentissages opérationnels"
    )

    for cat in "${!CAT_LABELS[@]}"; do
      dir="$VAULT/$cat"
      [ -d "$dir" ] || continue
      count=0; for f in "$dir"/*.md "$dir"/*.yaml; do [[ "$f" == *"00-MOC"* ]] && continue; [ -f "$f" ] && ((count++)) || true; done
      [ "$count" -gt 0 ] && echo "- [[$cat|${CAT_LABELS[$cat]}]] ($count entrées)"
    done

    echo ""
    echo "## Statistiques"
    echo ""

    total_entries=$(find "$VAULT" -name "*.md" -not -name "00-MOC.md" -not -path "*/05-archive/*" 2>/dev/null | wc -l | tr -d ' ')
    echo "Stats : Total $total_entries · Curé le $TODAY · Seuil ${THRESHOLD_DAYS}j"
    echo ""
    echo "## Entrées récentes"
    echo ""

    # Lister les 10 entrées les plus récentes
    find "$VAULT" -name "*.md" -not -name "00-MOC.md" -not -path "*/05-archive/*" 2>/dev/null \
      | while read -r f; do
          date_str=$(frontmatter_get "$f" "date" 2>/dev/null || echo "0000-00-00")
          title_str=$(frontmatter_get "$f" "title" 2>/dev/null || basename "$f" .md)
          cat_str=$(dirname "$f" | xargs basename)
          echo "$date_str|$cat_str|$title_str|$f"
        done \
      | sort -r | head -10 \
      | while IFS="|" read -r d c t f; do
          slug=$(basename "$f" .md)
          echo "- [[$c/$slug|$t]] — $d"
          ENTRY_COUNT=$((ENTRY_COUNT + 1))
        done

    echo ""
    echo "## Usage"
    echo ""
    echo '```'
    echo "lovecraft memory capture      # MEMORY.md → vault"
    echo "lovecraft memory surface      # résumé lecture seule"
    echo "lovecraft memory dream        # consolidation LLM (REM-style)"
    echo "./framework/tools/vault-curate.sh --execute  # curation Bash (sans LLM)"
    echo '```'
  } > "$MOC_FILE"
  log "  ✅ 00-MOC.md reconstruit"
fi

# ─── Rapport final ────────────────────────────────────────────────────────────

log ""
log "✅ vault-curate — $($DRY_RUN && echo 'simulation' || echo 'exécuté')"
log "   Analysés  : $TOTAL"
log "   Archivés  : $ARCHIVED"
log "   Doublons  : $DUPLICATES"
log "   Ignorés   : $SKIPPED"
log ""
$DRY_RUN && log "   → Relancer avec --execute pour appliquer les changements."
