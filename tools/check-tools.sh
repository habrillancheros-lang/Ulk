#!/bin/bash
# ulk — CLI Tools & Skills diagnostic (wrapper)
# Usage: ./tools/check-tools.sh [--no-color]
exec "$(dirname "$(cd "$(dirname "$0")" && pwd)")/install.sh" --check "$@"
