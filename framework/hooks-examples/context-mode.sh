#!/usr/bin/env bash
# context-mode.sh — PostToolUse hook (INTG-001 POC)
#
# Intercepte les outputs > THRESHOLD tokens (Bash + MCP github),
# les stocke dans SQLite, et retourne un pointeur [context-mode#<id>].
# Permet de réduire les tokens output sans perdre l'information.
#
# Activation (dans ~/.claude/settings.json) :
#   "PostToolUse": [{
#     "matcher": "Bash|mcp__github__*",
#     "hooks": [{ "type": "command",
#                 "command": "/path/to/framework/hooks-examples/context-mode.sh" }]
#   }]
#
# Query via skill (INTG-002, à créer) :
#   /context-mode query <id>
#   /context-mode list
#   /context-mode stats
#
# Voir : framework/hooks-examples/context-mode-settings.json (fragment settings)

set -euo pipefail

THRESHOLD=${CONTEXT_MODE_THRESHOLD:-8000}   # bytes — ~2K tokens
DB="${HOME}/.claude/state/context-mode.sqlite"
mkdir -p "$(dirname "$DB")"

# Init schema si absent
sqlite3 "$DB" "CREATE TABLE IF NOT EXISTS entries (
  id TEXT PRIMARY KEY,
  tool TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  byte_size INTEGER NOT NULL,
  content TEXT NOT NULL
);" 2>/dev/null || true

# Lire l'input JSON depuis stdin
INPUT=$(cat)

# Extraire tool_name et tool_response via Python (jq non garanti partout)
read -r TOOL CONTENT < <(python3 - <<PYEOF
import json, sys
try:
    d = json.loads('''$INPUT'''.replace("'", "\\'"))
    tool = d.get('tool_name', 'unknown')
    resp = d.get('tool_response', '')
    # Flatten si response est un dict/list
    if not isinstance(resp, str):
        resp = json.dumps(resp)
    print(tool, end='\x00')
    print(resp, end='')
except Exception as e:
    print('unknown', end='\x00')
    print('', end='')
PYEOF
) || { echo "$INPUT"; exit 0; }

BYTES=${#CONTENT}

if [ "$BYTES" -gt "$THRESHOLD" ]; then
  python3 - <<PYEOF
import sqlite3, uuid, time, os, sys

db_path = os.path.expanduser('~/.claude/state/context-mode.sqlite')
db = sqlite3.connect(db_path)
eid = str(uuid.uuid4())[:8]
ts = int(time.time())
content = open('/dev/stdin').read() if False else r"""${CONTENT}"""
db.execute('INSERT OR REPLACE INTO entries VALUES (?,?,?,?,?)',
           (eid, '${TOOL}', ts, ${BYTES}, content))
db.commit()
db.close()
print(f'[context-mode#{eid}] {${BYTES}} bytes (~{${BYTES}//4} tokens) stockés.')
print(f'  Outil : ${TOOL}')
print(f'  Pour accéder : /context-mode query {eid}')
PYEOF
else
  echo "$CONTENT"
fi
