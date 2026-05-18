#!/usr/bin/env python3
"""
Validateur de rapport d'audit générationnel.
Usage: python validate.py <chemin_vers_rapport.json>
"""

import json
import sys
from pathlib import Path

try:
    from jsonschema import validate, ValidationError
except ImportError:
    print("Dépendance manquante: pip install jsonschema", file=sys.stderr)
    sys.exit(2)


def main() -> int:
    if len(sys.argv) != 2:
        print("Usage: python validate.py <rapport.json>", file=sys.stderr)
        return 2

    report_path = Path(sys.argv[1])
    if not report_path.exists():
        print(f"Fichier introuvable: {report_path}", file=sys.stderr)
        return 2

    schema_path = Path(__file__).parent.parent / "templates" / "audit-schema.json"
    schema = json.loads(schema_path.read_text(encoding="utf-8"))
    report = json.loads(report_path.read_text(encoding="utf-8"))

    try:
        validate(instance=report, schema=schema)
    except ValidationError as e:
        print(f"INVALID: {e.message}", file=sys.stderr)
        print(f"Chemin: {' -> '.join(str(p) for p in e.absolute_path)}", file=sys.stderr)
        return 1

    print("VALID")
    return 0


if __name__ == "__main__":
    sys.exit(main())
