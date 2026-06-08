#!/usr/bin/env bash
# evaluate/backlog-grooming.sh — Rapport de grooming du backlog Faru ulk
#
# Scan docs/backlog/*/CARD.md, rapporte l'état des cards, vérifie les règles
# de discipline WIP et signale les cards trop anciennes.
#
# Usage:
#   ./evaluate/backlog-grooming.sh              # rapport seul (exit 0)
#   ./evaluate/backlog-grooming.sh --strict     # exit 1 si violations WIP/stale
#
# Règles (configurées dans .ulk/grooming.json si présent) :
#   - wip_limit : ≤ N cards todo/wip actives (défaut 5, sans compter les epics)
#   - stale_days : toute card todo > N jours doit être tranchée (défaut 30)

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$SCRIPT_DIR/.."
BACKLOG="$ROOT/docs/backlog"
STRICT="${1:-}"

TODAY=$(python3 -c "from datetime import date; print(date.today())")

# ── Config (defaults, overridable par .ulk/grooming.json) ────────────────────
WIP_LIMIT=5
STALE_DAYS=30
CONFIG="$ROOT/.ulk/grooming.json"
if [ -f "$CONFIG" ]; then
  WIP_LIMIT=$(python3 -c "import json; d=json.load(open('$CONFIG')); print(d.get('wip_limit', $WIP_LIMIT))" 2>/dev/null || echo $WIP_LIMIT)
  STALE_DAYS=$(python3 -c "import json; d=json.load(open('$CONFIG')); print(d.get('stale_days', $STALE_DAYS))" 2>/dev/null || echo $STALE_DAYS)
fi

# ── Analyse des cards ─────────────────────────────────────────────────────────
python3 - <<PYEOF
import os, re, glob, json
from datetime import date, timedelta

today = date.fromisoformat("$TODAY")
stale_days = int("$STALE_DAYS")
wip_limit  = int("$WIP_LIMIT")
strict     = "$STRICT" == "--strict"
backlog    = "$BACKLOG"

cards = sorted(glob.glob(os.path.join(backlog, "*/CARD.md")))

rows = []
for f in cards:
    txt = open(f).read()
    s = re.search(r'^status:\s*(.+)', txt, re.M)
    c = re.search(r'^created:\s*(.+)', txt, re.M)
    t = re.search(r'^title:\s*(.+)', txt, re.M)
    tp = re.search(r'^type:\s*(.+)', txt, re.M)
    st  = s.group(1).strip() if s else '?'
    cr  = c.group(1).strip() if c else '?'
    ti  = t.group(1).strip() if t else os.path.basename(os.path.dirname(f))
    typ = tp.group(1).strip() if tp else '?'
    try:
        created = date.fromisoformat(cr)
        age = (today - created).days
    except Exception:
        age = -1
    rows.append({'status': st, 'created': cr, 'age': age, 'title': ti, 'type': typ, 'file': f})

# ── Comptage ──────────────────────────────────────────────────────────────────
by_status = {}
for r in rows:
    by_status[r['status']] = by_status.get(r['status'], 0) + 1

total = len(rows)
print(f"\n{'='*60}")
print(f" BACKLOG GROOMING — {today}")
print(f"{'='*60}")
print(f"\n  Total cards : {total}")
for st, n in sorted(by_status.items()):
    marker = "✓" if st == "done" else ("✗" if st == "cancelled" else "·")
    print(f"  {marker} {st:12} {n:3}")

# ── Cards actives (todo/wip, hors epics) ──────────────────────────────────────
active = [r for r in rows if r['status'] in ('todo', 'wip') and r['type'] not in ('epic',)]
stale  = [r for r in active if r['age'] >= stale_days]
blocked = [r for r in rows if r['status'] == 'blocked']

print(f"\n  WIP actif (todo+wip, hors epics) : {len(active)} / limite {wip_limit}")
if len(active) > wip_limit:
    print(f"  ⚠️  DÉPASSEMENT WIP : {len(active)} > {wip_limit}")

# ── Cards actives détaillées ──────────────────────────────────────────────────
if active:
    print(f"\n  Cards actives :")
    for r in sorted(active, key=lambda x: x['age'], reverse=True):
        flag = "⚠️ " if r['age'] >= stale_days else "  "
        print(f"  {flag}{r['age']:3}j  {r['status']:8}  {r['title'][:55]}")

if blocked:
    print(f"\n  Cards bloquées :")
    for r in blocked:
        print(f"     {r['age']:3}j  blocked   {r['title'][:55]}")

# ── Stale cards ───────────────────────────────────────────────────────────────
violations = 0
if stale:
    print(f"\n  ⚠️  Cards > {stale_days}j sans mouvement (décision requise) :")
    for r in stale:
        print(f"     - {r['title'][:60]}  ({r['age']}j)")
        violations += 1

# ── Résumé ────────────────────────────────────────────────────────────────────
wip_ok = len(active) <= wip_limit
stale_ok = len(stale) == 0
print(f"\n  WIP discipline : {'✓ OK' if wip_ok else '✗ KO'}")
print(f"  Stale cards    : {'✓ Aucune' if stale_ok else f'✗ {len(stale)} à trancher'}")
print(f"\n{'='*60}\n")

if strict and (not wip_ok or not stale_ok):
    import sys
    sys.exit(1)
PYEOF
