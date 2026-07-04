#!/usr/bin/env bash
# sync-issues.sh — réconciliation bidirectionnelle cartes Faru ↔ GitHub issues
#
# Invariant garanti (les deux sens) :
#   1. MONTANT     — toute carte todo/wip a une issue GH ouverte (crée l'issue manquante,
#                    écrit `issue: N` dans le frontmatter).
#   2. DESCENDANT  — toute issue GH ouverte pertinente a une carte (crée la carte manquante).
#
# Idempotent : lien matérialisé par `issue: N` (carte) + `<!-- ulk:card:<slug> -->` (corps issue).
# Deux exécutions successives = no-op.
#
# Usage :
#   framework/tools/sync-issues.sh              # DRY-RUN (plan, aucune mutation)
#   framework/tools/sync-issues.sh --apply      # applique (crée issues + cartes + liens)
#
# Options :
#   --apply                 exécute réellement (défaut : dry-run)
#   --statuses "a b"        statuts de cartes considérés « actifs » (défaut : "todo wip doing in-progress")
#   --exclude-labels "a b"  labels d'issues à ignorer (défaut : dependencies wontfix duplicate invalid question)
#   --no-up                 désactive le sens carte→issue
#   --no-down               désactive le sens issue→carte
#
# Dépendances : gh (authentifié), git. Aucune dépendance jq système (gh --jq intégré).

set -euo pipefail

# ── Configuration ───────────────────────────────────────────────────────────
BACKLOG="docs/backlog"
APPLY=0
DO_UP=1
DO_DOWN=1
ACTIVE_STATUSES="todo wip doing in-progress"
EXCLUDE_LABELS="dependencies wontfix duplicate invalid question"
EXCLUDE_AUTHORS="dependabot renovate github-actions [bot]"  # filtré en bash (sous-chaîne, insensible casse)
TODAY="$(date +%F)"

while [ $# -gt 0 ]; do
  case "$1" in
    --apply)          APPLY=1 ;;
    --dry-run)        APPLY=0 ;;
    --no-up)          DO_UP=0 ;;
    --no-down)        DO_DOWN=0 ;;
    --statuses)       ACTIVE_STATUSES="$2"; shift ;;
    --exclude-labels) EXCLUDE_LABELS="$2"; shift ;;
    -h|--help)        sed -n '2,30p' "$0"; exit 0 ;;
    *) echo "Option inconnue : $1" >&2; exit 2 ;;
  esac
  shift
done

# ── Garde-fous ──────────────────────────────────────────────────────────────
command -v gh >/dev/null 2>&1 || { echo "❌ gh introuvable — installe GitHub CLI." >&2; exit 1; }
gh auth status >/dev/null 2>&1 || { echo "❌ gh non authentifié — 'gh auth login'." >&2; exit 1; }
[ -d "$BACKLOG" ] || { echo "❌ $BACKLOG absent — pas un projet Faru." >&2; exit 1; }
REPO="$(gh repo view --json nameWithOwner -q .nameWithOwner 2>/dev/null)" || {
  echo "❌ Aucun remote GitHub détecté." >&2; exit 1; }

MODE_LABEL="DRY-RUN (aucune mutation)"; [ "$APPLY" -eq 1 ] && MODE_LABEL="APPLY"
echo "🔗 sync-issues · repo=$REPO · mode=$MODE_LABEL"
echo

# ── Helpers ─────────────────────────────────────────────────────────────────

# fm FILE FIELD — valeur d'un champ du premier bloc frontmatter (guillemets ôtés).
fm() {
  awk -v f="$2" '
    /^---[[:space:]]*$/ { d++; if (d==2) exit; next }
    d==1 && $0 ~ "^"f":" {
      sub("^"f":[[:space:]]*",""); gsub(/^["'\'']|["'\'']$/,""); print; exit
    }' "$1"
}

# slugify TEXT — kebab-case ASCII, tronqué à 48 car.
# iconv peut sortir en code ≠ 0 sur un caractère non translittérable (ex. « — » sur macOS) ;
# le fallback `cat` neutralise pipefail (sed retire de toute façon le non-alphanum).
slugify() {
  printf '%s' "$1" \
    | { iconv -f UTF-8 -t ASCII//TRANSLIT 2>/dev/null || cat; } \
    | tr '[:upper:]' '[:lower:]' \
    | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//' \
    | cut -c1-48 | sed -E 's/-+$//'
}

# card_type_from_labels — mappe les labels GH vers un type de carte Faru.
type_from_labels() {
  case " $1 " in
    *" bug "*)          echo "fix" ;;
    *" enhancement "*)  echo "feat" ;;
    *) echo "task" ;;
  esac
}

# label_for_type — label GH existant pour un type de carte (vide si aucun).
label_for_type() {
  case "$1" in
    fix)          echo "bug" ;;
    feat|feature) echo "enhancement" ;;
    *) echo "" ;;
  esac
}

# insert `issue: N` juste après la ligne status: du frontmatter.
add_issue_field() {
  local file="$1" num="$2"
  awk -v n="$num" 'BEGIN{done=0}
    /^status:/ && !done { print; print "issue: " n; done=1; next }
    {print}' "$file" > "$file.tmp" && mv "$file.tmp" "$file"
}

# ── Index des liens existants (idempotence) ─────────────────────────────────
# Numéros d'issue déjà référencés par une carte (via `issue: N`), en chaîne
# délimitée par des espaces — compatible bash 3.2 (pas d'array associatif).
LINKED=" "
is_linked() { case "$LINKED" in *" $1 "*) return 0 ;; *) return 1 ;; esac; }
while IFS= read -r card; do
  n="$(fm "$card" issue)"
  [ -n "$n" ] && LINKED="$LINKED$n "
done < <(find "$BACKLOG" -name CARD.md -not -path "*/archive*")

created_issues=0; linked_cards=0; created_cards=0; skipped=0

# ════════════════════════════════════════════════════════════════════════════
# SENS 1 — MONTANT : carte todo/wip → issue GH
# ════════════════════════════════════════════════════════════════════════════
if [ "$DO_UP" -eq 1 ]; then
  echo "── MONTANT · cartes ${ACTIVE_STATUSES// /\/} sans issue ──"

  # Index des marqueurs `ulk:card:<slug>` déjà posés — UN seul appel API (au lieu de N).
  # Sert de filet quand une carte porte le marqueur côté issue mais pas encore `issue:` en frontmatter.
  MARKED_MAP="$(gh issue list --state open --limit 200 --search 'ulk:card: in:body' \
      --json number,body \
      --jq '.[] | select((.body // "") | test("ulk:card:")) | "\((.body | capture("ulk:card:(?<s>[a-z0-9-]+)").s))=\(.number)"' \
      2>/dev/null || true)"
  marked_num() { printf '%s\n' "$MARKED_MAP" | awk -F= -v s="$1" '$1==s{print $2; exit}'; }

  while IFS= read -r card; do
    status="$(fm "$card" status)"
    case " $ACTIVE_STATUSES " in *" $status "*) : ;; *) continue ;; esac
    [ -n "$(fm "$card" issue)" ] && continue   # déjà liée

    slug="$(basename "$(dirname "$card")")"
    title="$(fm "$card" title)"; [ -n "$title" ] || title="$slug"
    desc="$(fm "$card" description)"
    ctype="$(fm "$card" type)"
    lbl="$(label_for_type "$ctype")"

    # Idempotence descendante : une issue ouverte porte-t-elle déjà notre marqueur ?
    existing="$(marked_num "$slug")"
    if [ -n "$existing" ] && [ "$existing" != "null" ]; then
      echo "  ↩︎  #$existing existe déjà pour '$slug' → backfill issue: $existing"
      if [ "$APPLY" -eq 1 ]; then add_issue_field "$card" "$existing"; fi
      linked_cards=$((linked_cards+1)); continue
    fi

    body="$desc

---
Carte : \`$card\`
<!-- ulk:card:$slug -->"

    if [ "$APPLY" -eq 1 ]; then
      args=(--repo "$REPO" --title "$title" --body "$body")
      [ -n "$lbl" ] && args+=(--label "$lbl")
      url="$(gh issue create "${args[@]}")"
      num="${url##*/}"
      add_issue_field "$card" "$num"
      echo "  ✅ créée #$num ← $slug"
    else
      echo "  ➕ créerait une issue ← $slug (type=$ctype, label=${lbl:-—})"
    fi
    created_issues=$((created_issues+1))
    [ -n "${num:-}" ] && LINKED="$LINKED$num "
  done < <(find "$BACKLOG" -name CARD.md -not -path "*/archive*")
  echo
fi

# ════════════════════════════════════════════════════════════════════════════
# SENS 2 — DESCENDANT : issue GH ouverte → carte Faru
# ════════════════════════════════════════════════════════════════════════════
if [ "$DO_DOWN" -eq 1 ]; then
  echo "── DESCENDANT · issues ouvertes sans carte ──"
  # Issues ouvertes (number + login) ; filtre bots en bash (évite l'échappement jq).
  while IFS="$(printf '\t')" read -r num login; do
    [ -n "$num" ] || continue
    low="$(printf '%s' "$login" | tr '[:upper:]' '[:lower:]')"
    case "$low" in *dependabot*|*renovate*|*github-actions*|*'[bot]'*)
      continue ;;
    esac
    is_linked "$num" && continue   # déjà liée à une carte

    IFS="$(printf '\t')" read -r title labels_csv url < <(
      gh issue view "$num" --json title,labels,url \
        --jq '[.title, ([.labels[].name]|join(",")), .url] | @tsv'
    ) || true
    body="$(gh issue view "$num" --json body --jq '.body')"

    # Marqueur déjà présent → considérée liée (rattrapage si frontmatter absent).
    case "$body" in *"ulk:card:"*) continue ;; esac

    # Filtre labels d'exclusion.
    excluded=0
    for l in ${labels_csv//,/ }; do
      case " $EXCLUDE_LABELS " in *" $l "*) excluded=1 ;; esac
    done
    if [ "$excluded" -eq 1 ]; then
      echo "  ⤫ #$num ignorée (label exclu : $labels_csv)"
      skipped=$((skipped+1)); continue
    fi

    ctype="$(type_from_labels "$labels_csv")"
    slug="$(slugify "$title")"; [ -n "$slug" ] || slug="issue-$num"
    dir="$BACKLOG/$TODAY-$ctype-$slug"
    card="$dir/CARD.md"

    if [ "$APPLY" -eq 1 ]; then
      mkdir -p "$dir"
      # title échappé pour YAML (guillemets).
      ytitle="${title//\"/\\\"}"
      cat > "$card" <<EOF
---
title: "$ytitle"
type: $ctype
status: todo
created: $TODAY
edited: $TODAY
issue: $num
description: "Carte générée depuis GH issue #$num."
priority: P2
effort: M
tags: [ulk]
---

# $title

## Contexte

Généré automatiquement depuis [#$num]($url) par \`sync-issues.sh\`.

$body

## Tâches

- [ ] Détailler le périmètre

## Definition of Done

- Issue [#$num]($url) résolue et fermée
EOF
      # Marqueur descendant dans le corps de l'issue (idempotence).
      newbody="$body

---
Carte : \`$card\`
<!-- ulk:card:$slug -->"
      gh issue edit "$num" --repo "$REPO" --body "$newbody" >/dev/null
      echo "  ✅ carte créée ← #$num : $dir"
    else
      echo "  ➕ créerait $TODAY-$ctype-$slug/CARD.md ← #$num ($title)"
    fi
    created_cards=$((created_cards+1))
  done < <(gh issue list --state open --limit 200 --json number,author \
      --jq '.[] | "\(.number)\t\(.author.login)"')
  echo
fi

# ── Rapport ─────────────────────────────────────────────────────────────────
echo "── Bilan ($MODE_LABEL) ──"
echo "  issues créées (montant) : $created_issues"
echo "  cartes backfillées      : $linked_cards"
echo "  cartes créées (descend.): $created_cards"
echo "  issues ignorées         : $skipped"
[ "$APPLY" -eq 0 ] && echo && echo "ℹ️  Dry-run — relance avec --apply pour appliquer."
