#!/usr/bin/env bash
# ai-adoption — measure AI authorship in a git repo from commit signals.
# ulk-native (MIT). Detection grid ported from StephanSchmidt/loupe (MIT),
# plus ulk's own `claude.ai/code` trailer which upstream loupe does NOT match.
#
# Usage: ai-adoption.sh [--since <git-date>] [--repo <path>]
# Output: a single JSON object on stdout (machine-readable). No API calls.
set -euo pipefail

since=""
repo="."
while [ $# -gt 0 ]; do
  case "$1" in
    --since) since="${2:-}"; shift 2 ;;
    --repo)  repo="${2:-}";  shift 2 ;;
    -h|--help) grep '^#' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

cd "$repo"
git rev-parse --is-inside-work-tree >/dev/null 2>&1 || { echo '{"error":"not a git repository"}'; exit 2; }

repo_name="$(basename "$(git rev-parse --show-toplevel)")"
log_args=(log --no-merges --date=format:'%G-W%V'
  --pretty=format:'%ad%x1f%an%x1f%ae%x1f%B%x1e')
[ -n "$since" ] && log_args+=(--since="$since")

# ── Pass 1: classify every commit → TSV "week<TAB>aiflag<TAB>source" ──────────
# RS = record separator (0x1e), FS = unit separator (0x1f). Substring matching
# on lowercased fields keeps it portable across BWK awk (macOS) and gawk (Linux).
classify='
function botsrc(e, n) {
  if (index(e,"+copilot-swe-agent[bot]@") || index(n,"copilot-swe-agent")) return "copilot"
  if (index(e,"+copilot[bot]@")           || index(n,"copilot[bot]"))      return "copilot"
  if (index(e,"+devin-ai-integration[bot]@") || index(n,"devin-ai-integration")) return "devin"
  if (index(e,"+devin-ai[bot]@")          || index(n,"devin-ai["))         return "devin"
  if (index(e,"+gemini-code-assist[bot]@") || index(n,"gemini-code-assist")) return "gemini"
  if (index(e,"+google-labs-jules[bot]@") || index(n,"google-labs-jules")) return "jules"
  if (index(e,"+jules[bot]@")             || index(n,"jules[bot]"))         return "jules"
  return ""
}
function coauth(l) {
  if (index(l,"anthropic.com") || index(l,"claude")) return "claude"
  if (index(l,"aider"))              return "aider"
  if (index(l,"copilot"))            return "copilot"
  if (index(l,"cursor"))             return "cursor"
  if (index(l,"devin-ai"))           return "devin"
  if (index(l,"gemini-code-assist")) return "gemini"
  if (index(l,"google-labs-jules") || index(l,"jules[bot]")) return "jules"
  if (index(l,"opencode"))           return "opencode"
  return ""
}
BEGIN { RS="\x1e"; FS="\x1f" }
NF < 4 { next }
{
  week=$1; gsub(/[^0-9A-Za-z-]/, "", week)   # git joins records with \n → strip it
  name=tolower($2); email=tolower($3); body=$4
  if (week == "") next
  src=botsrc(email, name)
  if (src == "") {
    n=split(body, L, "\n")
    for (i=1; i<=n && src==""; i++) {
      line=tolower(L[i])
      if (index(line,"generated with claude code") || index(line,"generated with [claude code]")) { src="claude"; break }
      if (index(line,"generated with opencode")    || index(line,"generated with [opencode]"))    { src="opencode"; break }
      if (index(line,"claude.ai/code") || index(line,"claude.com/claude-code"))                    { src="claude"; break }
      if (index(line,"co-authored-by:")) { s=coauth(line); if (s!="") { src=s; break } }
    }
  }
  if (src == "") printf "%s\t0\thuman\n", week
  else           printf "%s\t1\t%s\n",   week, src
}'

tsv="$(git "${log_args[@]}" | awk "$classify" | LC_ALL=C sort -t$'\t' -k1,1)"

# ── Pass 2: aggregate TSV → JSON ─────────────────────────────────────────────
agg='
BEGIN { FS="\t" }
{
  total++
  if ($2==1) { ai++; src[$3]++ }
  if (!(($1) in seen)) { seen[$1]=1; order[++nw]=$1 }
  wt[$1]++; if ($2==1) wa[$1]++
}
END {
  human = total - ai
  pct = (total>0) ? (ai*100.0/total) : 0
  printf "  \"totals\": {\"commits\": %d, \"ai\": %d, \"human\": %d, \"adoption_pct\": %.1f},\n", total, ai, human, pct
  printf "  \"by_source\": {"
  first=1
  for (s in src) { printf "%s\"%s\": %d", (first?"":", "), s, src[s]; first=0 }
  printf "},\n"
  printf "  \"weekly\": ["
  for (i=1; i<=nw; i++) {
    w=order[i]; t=wt[w]+0; a=wa[w]+0
    wpct=(t>0)?(a*100.0/t):0
    printf "%s{\"week\": \"%s\", \"total\": %d, \"ai\": %d, \"human\": %d, \"adoption_pct\": %.1f}", (i>1?", ":""), w, t, a, t-a, wpct
  }
  printf "],\n"
}'

# accountability ground truth (ulk-native; loupe must infer this — we know it)
acct_file=".ulk-reports/accountability.jsonl"
if [ -f "$acct_file" ]; then
  acct_records="$(wc -l < "$acct_file" | tr -d ' ')"
  acct_json="{\"present\": true, \"records\": ${acct_records}, \"path\": \"${acct_file}\"}"
else
  acct_json="{\"present\": false}"
fi

printf '{\n'
printf '  "repo": "%s",\n' "$repo_name"
printf '  "generated": "%s",\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
printf '  "since": "%s",\n' "${since:-all}"
if [ -z "$tsv" ]; then
  printf '  "totals": {"commits": 0, "ai": 0, "human": 0, "adoption_pct": 0.0},\n'
  printf '  "by_source": {},\n'
  printf '  "weekly": [],\n'
else
  printf '%s' "$tsv" | awk "$agg"
fi
printf '  "accountability": %s\n' "$acct_json"
printf '}\n'
