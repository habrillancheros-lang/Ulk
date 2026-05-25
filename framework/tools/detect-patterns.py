#!/usr/bin/env python3
"""
detect-patterns.py — Détecteur de patterns d'échec dans accountability.jsonl
Input  : chemin vers accountability.jsonl (argument CLI, défaut .ulk-reports/accountability.jsonl)
Output : JSON { status, total, findings: [...] }

Patterns détectés :
  P1 : Edit en boucle — ≥5 Edit/MultiEdit/Write sur même fichier+session en < 15 min
  P4 : Rollback silencieux — git checkout/restore < 5 min après un Edit sur le même fichier

Usage :
  python3 framework/tools/detect-patterns.py [path/to/accountability.jsonl]

Basé sur : docs/09-research/spike-feedback-loop.md — Phase 4
"""

import json
import re
import sys
from collections import defaultdict
from datetime import datetime, timedelta


def load(path):
    entries = []
    with open(path) as f:
        for line in f:
            line = line.strip()
            if line:
                try:
                    entries.append(json.loads(line))
                except json.JSONDecodeError:
                    pass
    valid = []
    for e in entries:
        try:
            e["_ts"] = datetime.fromisoformat(e["ts"])
            valid.append(e)
        except (KeyError, ValueError):
            pass
    return sorted(valid, key=lambda x: x["_ts"])


def detect_p1(entries, min_edits=5, window_min=15):
    """Edit→Edit en boucle : ≥min_edits sur même target/session en < window_min minutes."""
    groups = defaultdict(list)
    for e in entries:
        if e["tool"] in ("Edit", "MultiEdit", "Write"):
            key = (e.get("session") or "nosession", e.get("target") or "")
            groups[key].append(e)

    findings = []
    for (session, target), evts in groups.items():
        if len(evts) < min_edits:
            continue
        for i in range(len(evts) - min_edits + 1):
            window = evts[i : i + min_edits]
            span = window[-1]["_ts"] - window[0]["_ts"]
            if span <= timedelta(minutes=window_min):
                findings.append({
                    "pattern": "P1_edit_loop",
                    "target": target,
                    "session": session,
                    "occurrences": len(evts),
                    "first_ts": window[0]["ts"],
                    "last_ts": window[-1]["ts"],
                    "span_minutes": round(span.total_seconds() / 60, 1),
                })
                break
    return findings


def detect_p4(entries, window_min=5):
    """git checkout/restore < window_min min après un Edit sur le même fichier."""
    RE_CHECKOUT = re.compile(
        r"git\s+(?:checkout\s+(?:-{1,2}\s+)?|restore\s+(?:--source=\S+\s+)?)(\S+)"
    )

    findings = []
    last_edit: dict[str, dict] = {}

    for e in entries:
        if e["tool"] in ("Edit", "MultiEdit", "Write"):
            target = e.get("target") or ""
            if target:
                last_edit[target] = e
        elif e["tool"] == "Bash":
            cmd = (e.get("details") or {}).get("command_head") or ""
            m = RE_CHECKOUT.search(cmd)
            if not m:
                continue
            rolled_back = m.group(1).strip()
            # substring match: path may be truncated at 80 chars
            for edited_target, prev in list(last_edit.items()):
                if rolled_back in edited_target or edited_target in rolled_back:
                    delta = e["_ts"] - prev["_ts"]
                    if timedelta(0) < delta <= timedelta(minutes=window_min):
                        findings.append({
                            "pattern": "P4_silent_rollback",
                            "target": edited_target,
                            "session": e.get("session"),
                            "occurrences": 1,
                            "first_ts": prev["ts"],
                            "last_ts": e["ts"],
                            "delta_minutes": round(delta.total_seconds() / 60, 1),
                        })
    return findings


def main():
    path = sys.argv[1] if len(sys.argv) > 1 else ".ulk-reports/accountability.jsonl"

    try:
        entries = load(path)
    except FileNotFoundError:
        print(json.dumps({
            "status": "error",
            "message": f"Fichier introuvable : {path}",
            "hint": "Activer l'accountability : ./install.sh --with-accountability",
        }, indent=2))
        sys.exit(1)

    findings = detect_p1(entries) + detect_p4(entries)

    result = {
        "status": "clean" if not findings else "findings",
        "entries_analyzed": len(entries),
        "total": len(findings),
    }
    if findings:
        result["findings"] = findings

    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
