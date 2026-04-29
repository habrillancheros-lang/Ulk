#!/usr/bin/env bash
# linear.sh — Wrapper CLI Linear via GraphQL (ULK-226)
# Factualise les 6 ops courantes : list-teams, list-issues, get-issue,
# create-issue, add-comment, list-projects, list-cycles.
#
# Usage : ./framework/tools/linear.sh <command> [options]
# Auth  : export LINEAR_API_KEY="lin_api_..."
#
# Voir : framework/agents/_shared/linear-protocol.md

set -euo pipefail

LINEAR_API="https://api.linear.app/graphql"
SCRIPT_NAME="$(basename "$0")"

# --- Guards ---

if [ -z "${LINEAR_API_KEY:-}" ]; then
  echo "❌ LINEAR_API_KEY non défini" >&2
  echo "   export LINEAR_API_KEY=\"lin_api_...\"" >&2
  exit 1
fi

if ! command -v jq >/dev/null 2>&1; then
  echo "❌ jq requis — brew install jq" >&2
  exit 1
fi

if ! command -v curl >/dev/null 2>&1; then
  echo "❌ curl requis" >&2
  exit 1
fi

# --- GraphQL helper ---

_gql() {
  local query="$1"
  local vars="${2:-null}"
  local resp
  resp=$(curl -sf -X POST "$LINEAR_API" \
    -H "Authorization: $LINEAR_API_KEY" \
    -H "Content-Type: application/json" \
    --data "$(jq -cn --arg q "$query" --argjson v "$vars" '{query: $q, variables: $v}')")

  if jq -e '.errors' <<< "$resp" >/dev/null 2>&1; then
    jq -r '.errors[].message' <<< "$resp" >&2
    exit 1
  fi
  echo "$resp"
}

# --- Commands ---

cmd_list_teams() {
  _gql '{ teams { nodes { id name key } } }' \
    | jq -r '.data.teams.nodes[] | [.key, .name, .id] | @tsv' \
    | column -t -s $'\t'
}

cmd_list_issues() {
  local team="" state="" limit=25 raw=false
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --team)  team="$2"; shift 2 ;;
      --state) state="$2"; shift 2 ;;
      --limit) limit="$2"; shift 2 ;;
      --json)  raw=true; shift ;;
      *)       shift ;;
    esac
  done

  local q vars
  if [ -n "$team" ] && [ -n "$state" ]; then
    q='query($t: String!, $s: String!, $n: Int) {
      issues(filter: {team: {key: {eq: $t}}, state: {name: {eq: $s}}}, first: $n) {
        nodes { identifier title state { name } priority assignee { name } } } }'
    vars=$(jq -cn --arg t "$team" --arg s "$state" --argjson n "$limit" '{t:$t, s:$s, n:$n}')
  elif [ -n "$team" ]; then
    q='query($t: String!, $n: Int) {
      issues(filter: {team: {key: {eq: $t}}}, first: $n) {
        nodes { identifier title state { name } priority assignee { name } } } }'
    vars=$(jq -cn --arg t "$team" --argjson n "$limit" '{t:$t, n:$n}')
  else
    q='query($n: Int) {
      issues(first: $n) {
        nodes { identifier title state { name } priority assignee { name } } } }'
    vars=$(jq -cn --argjson n "$limit" '{n:$n}')
  fi

  local resp
  resp=$(_gql "$q" "$vars")
  if $raw; then
    echo "$resp" | jq '.data.issues.nodes'
    return
  fi
  echo "$resp" | jq -r '.data.issues.nodes[] |
    [ .identifier,
      .state.name,
      (if .priority == 1 then "Urgent"
       elif .priority == 2 then "High"
       elif .priority == 3 then "Medium"
       elif .priority == 4 then "Low"
       else "-" end),
      .title[0:60],
      (.assignee.name // "-")
    ] | @tsv' | column -t -s $'\t'
}

cmd_get_issue() {
  local id="${1:-}"
  [ -z "$id" ] && { echo "Usage: $SCRIPT_NAME get-issue <IDENTIFIER>" >&2; exit 1; }

  local q='query($id: String!) {
    issue(id: $id) {
      identifier title description state { name } priority
      assignee { name } team { name } createdAt updatedAt url
    } }'
  local vars
  vars=$(jq -cn --arg id "$id" '{id:$id}')
  _gql "$q" "$vars" | jq -r '
    .data.issue |
    "ID         : \(.identifier)",
    "Title      : \(.title)",
    "State      : \(.state.name)",
    "Priority   : \(.priority)",
    "Team       : \(.team.name)",
    "Assignee   : \(.assignee.name // "-")",
    "URL        : \(.url)",
    "",
    "Description:",
    (.description // "(none)")'
}

cmd_create_issue() {
  local team_key="" title="" desc="" priority=0
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --team)        team_key="$2"; shift 2 ;;
      --title)       title="$2"; shift 2 ;;
      --description) desc="$2"; shift 2 ;;
      --priority)    priority="$2"; shift 2 ;;
      *)             shift ;;
    esac
  done
  [ -z "$team_key" ] && { echo "❌ --team requis" >&2; exit 1; }
  [ -z "$title" ]    && { echo "❌ --title requis" >&2; exit 1; }

  # Résoudre team key → team id
  local team_id
  team_id=$(_gql '{ teams { nodes { id key } } }' | jq -r --arg k "$team_key" '.data.teams.nodes[] | select(.key == $k) | .id')
  if [ -z "$team_id" ]; then
    echo "❌ Team '${team_key}' introuvable (vérifier avec : $SCRIPT_NAME list-teams)" >&2
    exit 1
  fi

  local q='mutation($input: IssueCreateInput!) {
    issueCreate(input: $input) {
      success
      issue { identifier title url }
    } }'
  local vars
  vars=$(jq -cn \
    --arg tid "$team_id" \
    --arg t "$title" \
    --arg d "$desc" \
    --argjson p "$priority" \
    '{input: {teamId: $tid, title: $t, description: $d, priority: $p}}')

  _gql "$q" "$vars" | jq -r '
    .data.issueCreate |
    if .success then
      "✅ Issue créée : \(.issue.identifier) — \(.issue.title)\n   \(.issue.url)"
    else "❌ Échec de création" end'
}

cmd_add_comment() {
  local issue_id="" body=""
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --issue) issue_id="$2"; shift 2 ;;
      --body)  body="$2"; shift 2 ;;
      *)       shift ;;
    esac
  done
  [ -z "$issue_id" ] && { echo "❌ --issue requis" >&2; exit 1; }
  [ -z "$body" ]     && { echo "❌ --body requis" >&2; exit 1; }

  # Résoudre identifier (ex: ENG-42) → uuid si nécessaire
  local resolved_id="$issue_id"
  if [[ "$issue_id" =~ ^[A-Z]+-[0-9]+$ ]]; then
    resolved_id=$(_gql '{ issues(filter: {identifier: {eq: "'"$issue_id"'"}}) { nodes { id } } }' \
      | jq -r '.data.issues.nodes[0].id // empty')
    [ -z "$resolved_id" ] && { echo "❌ Issue '${issue_id}' introuvable" >&2; exit 1; }
  fi

  local q='mutation($input: CommentCreateInput!) {
    commentCreate(input: $input) {
      success
      comment { id body createdAt }
    } }'
  local vars
  vars=$(jq -cn --arg iid "$resolved_id" --arg b "$body" '{input: {issueId: $iid, body: $b}}')

  _gql "$q" "$vars" | jq -r '
    .data.commentCreate |
    if .success then "✅ Commentaire ajouté (\(.comment.id))"
    else "❌ Échec" end'
}

cmd_list_projects() {
  local limit=50 raw=false
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --limit) limit="$2"; shift 2 ;;
      --json)  raw=true; shift ;;
      *)       shift ;;
    esac
  done

  local q='query($n: Int) { projects(first: $n) { nodes { id name state slugId } } }'
  local vars
  vars=$(jq -cn --argjson n "$limit" '{n:$n}')
  local resp
  resp=$(_gql "$q" "$vars")
  if $raw; then
    echo "$resp" | jq '.data.projects.nodes'; return
  fi
  echo "$resp" | jq -r '.data.projects.nodes[] | [.slugId, .state, .name] | @tsv' \
    | column -t -s $'\t'
}

cmd_list_cycles() {
  local team="" active_only=false
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --team)   team="$2"; shift 2 ;;
      --active) active_only=true; shift ;;
      *)        shift ;;
    esac
  done

  local q vars
  if [ -n "$team" ]; then
    q='query($t: String!) {
      cycles(filter: {team: {key: {eq: $t}}}) {
        nodes { id number name startsAt endsAt completedAt team { name } } } }'
    vars=$(jq -cn --arg t "$team" '{t:$t}')
  else
    q='{ cycles { nodes { id number name startsAt endsAt completedAt team { name } } } }'
    vars='null'
  fi

  local resp
  resp=$(_gql "$q" "$vars")

  if $active_only; then
    local now
    now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
    resp=$(echo "$resp" | jq --arg now "$now" '
      .data.cycles.nodes |= map(select(.completedAt == null and .startsAt <= $now and .endsAt >= $now))')
  fi

  echo "$resp" | jq -r '(.data.cycles.nodes // .nodes // .)[] |
    [.team.name, ("#\(.number)"), (.name // "-"), .startsAt[0:10], .endsAt[0:10]] | @tsv' \
    | column -t -s $'\t'
}

# --- Dispatch ---

usage() {
  cat <<EOF
Usage: $SCRIPT_NAME <command> [options]

Commands:
  list-teams                               Lister les équipes
  list-issues  [--team KEY] [--state S] [--limit N] [--json]
  get-issue    <IDENTIFIER>                Ex: ENG-42
  create-issue --team KEY --title TITLE [--description TEXT] [--priority 0-4]
               Priority: 0=none 1=urgent 2=high 3=medium 4=low
  add-comment  --issue IDENTIFIER --body TEXT
  list-projects [--limit N] [--json]
  list-cycles  [--team KEY] [--active]

Auth: export LINEAR_API_KEY="lin_api_..."
Fallback: MCP mcp__claude_ai_Linear__* si LINEAR_API_KEY absent
EOF
}

CMD="${1:-}"
shift || true

case "$CMD" in
  list-teams)    cmd_list_teams "$@" ;;
  list-issues)   cmd_list_issues "$@" ;;
  get-issue)     cmd_get_issue "$@" ;;
  create-issue)  cmd_create_issue "$@" ;;
  add-comment)   cmd_add_comment "$@" ;;
  list-projects) cmd_list_projects "$@" ;;
  list-cycles)   cmd_list_cycles "$@" ;;
  help|--help|-h) usage ;;
  "") usage; exit 0 ;;
  *) echo "❌ Commande inconnue : $CMD" >&2; usage >&2; exit 1 ;;
esac
