#!/usr/bin/env bash
# caveman-shrink-wrap.sh — wrap/revert MCP servers in ~/.claude/mcp.json
# with the caveman-shrink stdio proxy.
#
# Cible le cache write : compresse les `description` dans tools/list,
# prompts/list, resources/list — gain ~-60% sur les descriptions MCP.
#
# Spec : docs/09-research/spike-caveman-shrink.md
# Upstream : https://github.com/JuliusBrussee/caveman (npm: caveman-shrink, MIT)

set -euo pipefail

MCP_FILE="${CLAUDE_MCP_FILE:-$HOME/.claude/mcp.json}"
BACKUP_FILE="${MCP_FILE}.bak"
SHRINK_BIN="caveman-shrink"

usage() {
  cat <<EOF
Usage: caveman-shrink-wrap.sh <command> [options]

Commands:
  apply [--server NAME]   Wrap all MCP servers (or one) with caveman-shrink
  revert                  Restore the previous mcp.json from backup
  status                  List which servers are wrapped vs raw
  --help                  Show this help

Environment:
  CLAUDE_MCP_FILE         Override MCP config path (default: ~/.claude/mcp.json)

Notes:
  - Requires \`jq\` (https://jqlang.github.io/jq) and \`caveman-shrink\` (npm install -g caveman-shrink).
  - A backup is written to \${MCP_FILE}.bak on every \`apply\`.
  - Idempotent: a server already wrapped is skipped.
EOF
}

require() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "✗ '$1' is required but not found. $2" >&2
    exit 1
  }
}

ensure_prereqs() {
  require jq "Install: brew install jq · apt install jq"
  require "$SHRINK_BIN" "Install: npm install -g caveman-shrink — see _shared/caveman-shrink-protocol.md"
  if [ ! -f "$MCP_FILE" ]; then
    echo "✗ MCP config not found: $MCP_FILE" >&2
    echo "   No MCP servers registered — nothing to wrap." >&2
    exit 1
  fi
}

cmd_status() {
  ensure_prereqs
  echo "MCP file: $MCP_FILE"
  echo
  jq -r '
    (.mcpServers // .servers // {}) as $s
    | $s | to_entries[]
    | "\(.key)\t\(if (.value.command == "caveman-shrink") or ((.value.args // []) | index("caveman-shrink")) then "✅ wrapped" else "—  raw" end)"
  ' "$MCP_FILE" | awk -F'\t' '{ printf "  %-30s %s\n", $1, $2 }'
}

is_wrapped() {
  local entry="$1"
  echo "$entry" | jq -e '
    (.command == "caveman-shrink") or ((.args // []) | index("caveman-shrink") != null)
  ' >/dev/null 2>&1
}

wrap_one() {
  # stdin: server entry JSON; stdout: wrapped entry
  jq '
    if (.command == "caveman-shrink") or ((.args // []) | index("caveman-shrink") != null) then
      .
    else
      {
        command: "caveman-shrink",
        args: ([.command] + (.args // [])),
        env: (.env // {})
      }
    end
  '
}

cmd_apply() {
  ensure_prereqs
  local target="${1:-}"

  if [ ! -f "$BACKUP_FILE" ]; then
    cp "$MCP_FILE" "$BACKUP_FILE"
    echo "📦 Backup written → $BACKUP_FILE"
  else
    echo "📦 Backup already exists at $BACKUP_FILE (preserving original) — delete it manually to force re-snapshot"
  fi

  local key=".mcpServers"
  if ! jq -e '.mcpServers' "$MCP_FILE" >/dev/null 2>&1; then
    if jq -e '.servers' "$MCP_FILE" >/dev/null 2>&1; then
      key=".servers"
    else
      echo "✗ No '.mcpServers' or '.servers' object found in $MCP_FILE" >&2
      exit 1
    fi
  fi

  local tmp
  tmp="$(mktemp)"
  if [ -n "$target" ]; then
    jq --arg name "$target" --argjson wrapped 'null' "
      $key |= (
        if has(\$name) then
          .[\$name] |= (
            if (.command == \"caveman-shrink\") or ((.args // []) | index(\"caveman-shrink\") != null) then
              .
            else
              { command: \"caveman-shrink\", args: ([.command] + (.args // [])), env: (.env // {}) }
            end
          )
        else . end
      )
    " "$MCP_FILE" > "$tmp"
    mv "$tmp" "$MCP_FILE"
    echo "✅ Wrapped: $target"
  else
    jq "
      $key |= (
        with_entries(
          .value |= (
            if (.command == \"caveman-shrink\") or ((.args // []) | index(\"caveman-shrink\") != null) then
              .
            else
              { command: \"caveman-shrink\", args: ([.command] + (.args // [])), env: (.env // {}) }
            end
          )
        )
      )
    " "$MCP_FILE" > "$tmp"
    mv "$tmp" "$MCP_FILE"
    echo "✅ All MCP servers wrapped with caveman-shrink"
  fi

  echo
  echo "Next: /restart Claude Code to pick up the new MCP wrappers."
  echo "Revert anytime with: $0 revert"
}

cmd_revert() {
  if [ ! -f "$BACKUP_FILE" ]; then
    echo "✗ No backup found at $BACKUP_FILE" >&2
    exit 1
  fi
  cp "$BACKUP_FILE" "$MCP_FILE"
  echo "✅ Restored $MCP_FILE from backup"
}

case "${1:-}" in
  apply)
    shift
    server=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --server) server="${2:-}"; shift 2 ;;
        *) echo "Unknown option: $1" >&2; usage; exit 1 ;;
      esac
    done
    cmd_apply "$server"
    ;;
  revert) cmd_revert ;;
  status) cmd_status ;;
  --help|-h|help|"") usage ;;
  *) echo "Unknown command: $1" >&2; usage; exit 1 ;;
esac
